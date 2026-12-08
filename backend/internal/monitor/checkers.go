// Package monitor contains the polling engine and protocol checkers.
package monitor

import (
	"context"
	"database/sql"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/gosnmp/gosnmp"
	"ping-eye/internal/models"
)

// CheckHTTP performs an HTTP or HTTPS availability check.
func CheckHTTP(ctx context.Context, target string, defaultScheme string, timeoutSec int) models.CheckResult {
	target = strings.TrimSpace(target)
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}
	start := time.Now()

	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		if defaultScheme == "" {
			defaultScheme = "http"
		}
		target = defaultScheme + "://" + target
	}

	reqCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		Transport: &http.Transport{
			TLSHandshakeTimeout: time.Duration(timeoutSec) * time.Second,
			DisableKeepAlives:   true,
			TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	// Try HEAD first, fall back to GET if server doesn't support HEAD
	var resp *http.Response
	var err error
	if req, reqErr := http.NewRequestWithContext(reqCtx, http.MethodHead, target, nil); reqErr == nil {
		resp, err = client.Do(req)
	} else {
		err = reqErr
	}
	if err != nil && ctx.Err() == nil {
		if req, reqErr := http.NewRequestWithContext(reqCtx, http.MethodGet, target, nil); reqErr == nil {
			resp, err = client.Do(req)
		}
	}
	r.LatencyMs = int(time.Since(start).Milliseconds())
	if r.LatencyMs == 0 {
		r.LatencyMs = 1
	}

	if err != nil {
		r.ErrorMsg = err.Error()
		return r
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 404 {
		r.Status = models.StatusUP
	} else {
		r.ErrorMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return r
}

// CheckTCP checks if a TCP port is open on a host.
func CheckTCP(ctx context.Context, host string, port int, timeoutSec int) models.CheckResult {
	host = strings.TrimSpace(host)
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}
	start := time.Now()

	dialer := net.Dialer{Timeout: time.Duration(timeoutSec) * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", host, port))
	r.LatencyMs = int(time.Since(start).Milliseconds())
	if r.LatencyMs == 0 {
		r.LatencyMs = 1
	}

	if err != nil {
		r.ErrorMsg = err.Error()
		return r
	}
	conn.Close()
	r.Status = models.StatusUP
	return r
}

// CheckPing performs an ICMP ping using the system ping binary.
// Requires NET_RAW capability in Docker (set via docker-compose cap_add).
func CheckPing(parentCtx context.Context, host string, timeoutSec int) models.CheckResult {
	host = strings.TrimSpace(host)
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}

	ctx, cancel := context.WithTimeout(parentCtx, time.Duration(timeoutSec+3)*time.Second)
	defer cancel()

	// Alpine/Linux ping: -c 1 packet, -W wait in seconds
	cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", strconv.Itoa(timeoutSec), host)
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.ErrorMsg = fmt.Sprintf("ping: %v", err)
		return r
	}

	// Parse "time=14.5 ms" or "time<1 ms" from output
	re := regexp.MustCompile(`time[=<](\d+\.?\d*)`)
	matches := re.FindStringSubmatch(string(out))
	if len(matches) < 2 {
		r.ErrorMsg = "could not parse ping output"
		return r
	}
	latF, _ := strconv.ParseFloat(matches[1], 64)
	r.LatencyMs = int(latF + 0.5)
	if r.LatencyMs == 0 && latF > 0 {
		r.LatencyMs = 1
	}
	r.Status = models.StatusUP
	return r
}


func mapSnmpAuthProto(proto string) gosnmp.SnmpV3AuthProtocol {
	switch strings.ToUpper(strings.TrimSpace(proto)) {
	case "MD5":
		return gosnmp.MD5
	case "SHA", "SHA1":
		return gosnmp.SHA
	case "SHA224":
		return gosnmp.SHA224
	case "SHA256":
		return gosnmp.SHA256
	case "SHA384":
		return gosnmp.SHA384
	case "SHA512":
		return gosnmp.SHA512
	default:
		return gosnmp.NoAuth
	}
}

func mapSnmpPrivProto(proto string) gosnmp.SnmpV3PrivProtocol {
	switch strings.ToUpper(strings.TrimSpace(proto)) {
	case "DES":
		return gosnmp.DES
	case "AES", "AES128":
		return gosnmp.AES
	case "AES192":
		return gosnmp.AES192
	case "AES256":
		return gosnmp.AES256
	case "AES192C":
		return gosnmp.AES192C
	case "AES256C":
		return gosnmp.AES256C
	default:
		return gosnmp.NoPriv
	}
}

func extractSnmpNumeric(pdu gosnmp.SnmpPDU) (float64, bool) {
	switch pdu.Type {
	case gosnmp.Integer, gosnmp.Counter32, gosnmp.Counter64, gosnmp.Gauge32, gosnmp.TimeTicks, gosnmp.Uinteger32:
		if bi := gosnmp.ToBigInt(pdu.Value); bi != nil {
			f, _ := bi.Float64()
			return f, true
		}
	case gosnmp.OpaqueFloat:
		if v, ok := pdu.Value.(float32); ok {
			return float64(v), true
		}
	case gosnmp.OpaqueDouble:
		if v, ok := pdu.Value.(float64); ok {
			return v, true
		}
	case gosnmp.OctetString:
		if b, ok := pdu.Value.([]byte); ok {
			if f, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64); err == nil {
				return f, true
			}
		}
	}
	if pdu.Value != nil {
		if f, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprintf("%v", pdu.Value)), 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

// CheckSNMP performs an SNMP v2c or v3 Get request for one or multiple OIDs.
func CheckSNMP(m models.Monitor, port int, timeoutSec int) models.CheckResult {
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}
	start := time.Now()

	versionStr := "v2c"
	if m.SnmpVersion != nil && strings.TrimSpace(*m.SnmpVersion) != "" {
		versionStr = strings.ToLower(strings.TrimSpace(*m.SnmpVersion))
	}

	params := &gosnmp.GoSNMP{
		Target:  m.Target,
		Port:    uint16(port),
		Timeout: time.Duration(timeoutSec) * time.Second,
		Retries: 1,
	}

	if versionStr == "v3" || versionStr == "3" {
		params.Version = gosnmp.Version3
		params.SecurityModel = gosnmp.UserSecurityModel

		secLevel := "authPriv"
		if m.SnmpSecLevel != nil && strings.TrimSpace(*m.SnmpSecLevel) != "" {
			secLevel = strings.TrimSpace(*m.SnmpSecLevel)
		}

		user := ""
		if m.SnmpUser != nil {
			user = strings.TrimSpace(*m.SnmpUser)
		}
		authProto := gosnmp.NoAuth
		authPass := ""
		privProto := gosnmp.NoPriv
		privPass := ""

		switch strings.ToLower(secLevel) {
		case "noauthnopriv":
			params.MsgFlags = gosnmp.NoAuthNoPriv
		case "authnopriv":
			params.MsgFlags = gosnmp.AuthNoPriv
			if m.SnmpAuthProto != nil {
				authProto = mapSnmpAuthProto(*m.SnmpAuthProto)
			} else {
				authProto = gosnmp.SHA
			}
			if m.SnmpAuthPass != nil {
				authPass = *m.SnmpAuthPass
			}
		default: // authPriv
			params.MsgFlags = gosnmp.AuthPriv
			if m.SnmpAuthProto != nil {
				authProto = mapSnmpAuthProto(*m.SnmpAuthProto)
			} else {
				authProto = gosnmp.SHA
			}
			if m.SnmpAuthPass != nil {
				authPass = *m.SnmpAuthPass
			}
			if m.SnmpPrivProto != nil {
				privProto = mapSnmpPrivProto(*m.SnmpPrivProto)
			} else {
				privProto = gosnmp.AES
			}
			if m.SnmpPrivPass != nil {
				privPass = *m.SnmpPrivPass
			}
		}

		params.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 user,
			AuthenticationProtocol:   authProto,
			AuthenticationPassphrase: authPass,
			PrivacyProtocol:          privProto,
			PrivacyPassphrase:        privPass,
		}
		if m.SnmpContext != nil && strings.TrimSpace(*m.SnmpContext) != "" {
			params.ContextName = strings.TrimSpace(*m.SnmpContext)
		}
	} else {
		comm := "public"
		if m.SnmpCommunity != nil && *m.SnmpCommunity != "" {
			comm = *m.SnmpCommunity
		}
		params.Version = gosnmp.Version2c
		params.Community = comm
	}

	// Build list of OID definitions (multi-OID or legacy single OID fallback)
	var defs []models.SnmpOIDMetric
	for _, d := range m.SnmpOIDs {
		oidTrim := strings.TrimSpace(d.OID)
		if oidTrim == "" {
			continue
		}
		label := strings.TrimSpace(d.Label)
		if label == "" {
			label = oidTrim
		}
		defs = append(defs, models.SnmpOIDMetric{
			OID:       oidTrim,
			Label:     label,
			Unit:      strings.TrimSpace(d.Unit),
			Threshold: d.Threshold,
		})
	}
	if len(defs) == 0 {
		oid := ".1.3.6.1.2.1.1.3.0"
		if m.SnmpOID != nil && strings.TrimSpace(*m.SnmpOID) != "" {
			oid = strings.TrimSpace(*m.SnmpOID)
		}
		defs = []models.SnmpOIDMetric{{OID: oid, Label: "Valor", Threshold: m.ValueThreshold}}
	}

	err := params.Connect()
	if err != nil {
		r.LatencyMs = int(time.Since(start).Milliseconds())
		r.ErrorMsg = fmt.Sprintf("snmp connect: %v", err)
		return r
	}
	defer params.Conn.Close()

	oids := make([]string, len(defs))
	for i, d := range defs {
		oids[i] = d.OID
	}

	// Query in chunks of up to 25 OIDs per packet for safe MTU
	var allVars []gosnmp.SnmpPDU
	const chunkSize = 25
	for i := 0; i < len(oids); i += chunkSize {
		end := i + chunkSize
		if end > len(oids) {
			end = len(oids)
		}
		result, getErr := params.Get(oids[i:end])
		if getErr != nil {
			r.LatencyMs = int(time.Since(start).Milliseconds())
			r.ErrorMsg = fmt.Sprintf("snmp get: %v", getErr)
			return r
		}
		allVars = append(allVars, result.Variables...)
	}
	r.LatencyMs = int(time.Since(start).Milliseconds())

	if len(allVars) == 0 {
		r.ErrorMsg = "no SNMP variables returned"
		return r
	}

	metrics := make(map[string]float64)
	validCount := 0
	var firstVal *float64
	var degradedMsgs []string

	for i, pdu := range allVars {
		if pdu.Type == gosnmp.NoSuchObject || pdu.Type == gosnmp.NoSuchInstance || pdu.Type == gosnmp.EndOfMibView {
			continue
		}
		validCount++
		var def models.SnmpOIDMetric
		if i < len(defs) {
			def = defs[i]
		} else {
			def = models.SnmpOIDMetric{OID: pdu.Name, Label: pdu.Name}
		}

		if fVal, ok := extractSnmpNumeric(pdu); ok {
			metrics[def.Label] = fVal
			if firstVal == nil {
				vCopy := fVal
				firstVal = &vCopy
			}
			if def.Threshold != nil && *def.Threshold > 0 && fVal >= float64(*def.Threshold) {
				unitSuffix := ""
				if def.Unit != "" {
					unitSuffix = " " + def.Unit
				}
				degradedMsgs = append(degradedMsgs, fmt.Sprintf("%s: %.2f%s > %d", def.Label, fVal, unitSuffix, *def.Threshold))
			}
		}
	}

	if validCount == 0 {
		r.ErrorMsg = "no such OID"
		return r
	}

	r.MetricValue = firstVal
	if len(metrics) > 0 {
		r.Metrics = metrics
	}

	if len(degradedMsgs) > 0 {
		r.Status = models.StatusDEGRADED
		r.ErrorMsg = strings.Join(degradedMsgs, " | ")
		return r
	}

	r.Status = models.StatusUP
	return r
}


// CheckSSL reads the TLS certificate of a host and verifies expiration.
func CheckSSL(host string, port int, days int, timeoutSec int) models.CheckResult {
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}
	start := time.Now()

	// Strip https:// or http:// if user included it
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	// Strip trailing paths
	if idx := strings.Index(host, "/"); idx != -1 {
		host = host[:idx]
	}

	dialer := &net.Dialer{Timeout: time.Duration(timeoutSec) * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", fmt.Sprintf("%s:%d", host, port), &tls.Config{
		InsecureSkipVerify: true, // We still want to parse it even if root is untrusted, to check expiry
	})
	
	r.LatencyMs = int(time.Since(start).Milliseconds())

	if err != nil {
		r.ErrorMsg = fmt.Sprintf("tls connect: %v", err)
		return r
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		r.ErrorMsg = "no certificates found"
		return r
	}

	cert := certs[0]
	daysLeft := int(time.Until(cert.NotAfter).Hours() / 24)

	if daysLeft < 0 {
		r.ErrorMsg = fmt.Sprintf("certificate EXPIRED %d days ago", -daysLeft)
		return r
	}
	if daysLeft <= days {
		r.ErrorMsg = fmt.Sprintf("Vence en %d días (Umbral: %d)", daysLeft, days)
		return r
	}

	r.Status = models.StatusUP
	r.ErrorMsg = fmt.Sprintf("Válido por %d días", daysLeft)
	return r
}

// RunCheck dispatches to the correct checker based on monitor type.
func RunCheck(ctx context.Context, m models.Monitor) models.CheckResult {
	m.Target = strings.TrimSpace(m.Target)
	var r models.CheckResult

	switch m.Type {
	case "HTTP", "HTTPS":
		scheme := "http"
		if m.Type == "HTTPS" {
			scheme = "https"
		}
		r = CheckHTTP(ctx, m.Target, scheme, m.TimeoutSeconds)
	case "TCP", "TCP_PING":
		port := 80
		if m.Port != nil {
			port = *m.Port
		}
		r = CheckTCP(ctx, m.Target, port, m.TimeoutSeconds)
	case "PING", "ICMP":
		r = CheckPing(ctx, m.Target, m.TimeoutSeconds)
	case "POSTGRESQL":
		r = CheckPostgres(m.Target, m.TimeoutSeconds)
	case "MYSQL", "MARIADB":
		r = CheckMySQL(m.Target, m.TimeoutSeconds)
	case "REDIS":
		r = CheckRedis(m.Target, m.TimeoutSeconds)
	case "SNMP":
		port := 161
		if m.Port != nil {
			port = *m.Port
		}
		r = CheckSNMP(m, port, m.TimeoutSeconds)
	case "SSL":
		port := 443
		if m.Port != nil {
			port = *m.Port
		}
		days := 7
		if m.SslExpirationDays != nil {
			days = *m.SslExpirationDays
		}
		r = CheckSSL(m.Target, port, days, m.TimeoutSeconds)
	default:
		r.Status = models.StatusUNKNOWN
		r.CheckedAt = time.Now()
		r.ErrorMsg = fmt.Sprintf("unknown type: %s", m.Type)
	}

	if r.Status == models.StatusUP {
		// Define degraded threshold: Half of the timeout, minimum 1500ms
		threshold := (m.TimeoutSeconds * 1000) / 2
		if threshold < 1500 {
			threshold = 1500
		}
		if r.LatencyMs > threshold {
			r.Status = models.StatusDEGRADED
			r.ErrorMsg = fmt.Sprintf("High latency (%d ms)", r.LatencyMs)
		}
	}

	r.MonitorID = m.ID
	return r
}

func CheckPostgres(uri string, timeoutSec int) models.CheckResult {
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}
	start := time.Now()
	
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, uri)
	if err != nil {
		r.LatencyMs = int(time.Since(start).Milliseconds())
		r.ErrorMsg = err.Error()
		return r
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		r.LatencyMs = int(time.Since(start).Milliseconds())
		r.ErrorMsg = err.Error()
		return r
	}

	r.LatencyMs = int(time.Since(start).Milliseconds())
	r.Status = models.StatusUP
	return r
}

func CheckMySQL(uri string, timeoutSec int) models.CheckResult {
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}
	start := time.Now()

	db, err := sql.Open("mysql", uri)
	if err != nil {
		r.LatencyMs = int(time.Since(start).Milliseconds())
		r.ErrorMsg = err.Error()
		return r
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		r.LatencyMs = int(time.Since(start).Milliseconds())
		r.ErrorMsg = err.Error()
		return r
	}

	r.LatencyMs = int(time.Since(start).Milliseconds())
	r.Status = models.StatusUP
	return r
}

func CheckRedis(uri string, timeoutSec int) models.CheckResult {
	r := models.CheckResult{Status: models.StatusDOWN, CheckedAt: time.Now()}
	start := time.Now()

	opts, err := redis.ParseURL(uri)
	if err != nil {
		r.LatencyMs = int(time.Since(start).Milliseconds())
		r.ErrorMsg = err.Error()
		return r
	}

	client := redis.NewClient(opts)
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		r.LatencyMs = int(time.Since(start).Milliseconds())
		r.ErrorMsg = err.Error()
		return r
	}

	r.LatencyMs = int(time.Since(start).Milliseconds())
	r.Status = models.StatusUP
	return r
}
