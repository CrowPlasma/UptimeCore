// Package models defines all shared data structures for UptimeCore.
package models

import "time"

// MonitorStatus represents the operational state of a monitor.
type MonitorStatus string

const (
	StatusUP         MonitorStatus = "UP"
	StatusDOWN       MonitorStatus = "DOWN"
	StatusDEGRADED   MonitorStatus = "DEGRADED"
	StatusUNKNOWN    MonitorStatus = "UNKNOWN"
	StatusPAUSED     MonitorStatus = "PAUSED"
	StatusMAINTENANCE MonitorStatus = "MAINTENANCE"
)

// Tag is a label used to classify monitors.
type Tag struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// MonitorGroup is a logical grouping of one or more Monitor endpoints.
// Example: a firewall with multiple ISP links.
type MonitorGroup struct {
	ID            int           `json:"id"`
	Name          string        `json:"name"`
	Description   *string       `json:"description"`
	CreatedAt     time.Time     `json:"created_at"`
	Tags          []Tag         `json:"tags"`
	Monitors      []Monitor     `json:"monitors"`
	OverallStatus MonitorStatus `json:"overall_status"`
}

// SnmpOIDMetric defines a single OID metric to poll on an SNMP monitor.
type SnmpOIDMetric struct {
	OID       string `json:"oid"`
	Label     string `json:"label"`
	Unit      string `json:"unit,omitempty"`
	Threshold *int   `json:"threshold,omitempty"`
}

// Monitor is a single endpoint being actively monitored.
type Monitor struct {
	ID              int           `json:"id"`
	GroupID         *int          `json:"group_id"`
	Name            string        `json:"name"`
	Type            string        `json:"type"` // HTTP, HTTPS, PING, TCP, TCP_PING, SNMP, SSL
	Target          string        `json:"target"`
	Port            *int          `json:"port"`
	IntervalSeconds int           `json:"interval_seconds"`
	TimeoutSeconds  int           `json:"timeout_seconds"`
	Retries         int           `json:"retries"`
	SnmpCommunity   *string       `json:"snmp_community"`
	SnmpVersion     *string       `json:"snmp_version,omitempty"`
	SnmpUser        *string       `json:"snmp_user,omitempty"`
	SnmpSecLevel    *string       `json:"snmp_sec_level,omitempty"`
	SnmpAuthProto   *string       `json:"snmp_auth_proto,omitempty"`
	SnmpAuthPass    *string       `json:"snmp_auth_pass,omitempty"`
	SnmpPrivProto   *string       `json:"snmp_priv_proto,omitempty"`
	SnmpPrivPass    *string       `json:"snmp_priv_pass,omitempty"`
	SnmpContext     *string       `json:"snmp_context,omitempty"`
	SnmpOIDs        []SnmpOIDMetric `json:"snmp_oids,omitempty"`
	SslExpirationDays *int        `json:"ssl_expiration_days"`
	SnmpOID         *string       `json:"snmp_oid"`
	IsActive        bool          `json:"is_active"`
	IsMaintenance   bool          `json:"is_maintenance"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`

	PushToken       *string       `json:"push_token"`
	CpuThreshold    *int          `json:"cpu_threshold"`
	RamThreshold    *int          `json:"ram_threshold"`
	DiskThreshold   *int          `json:"disk_threshold"`
	ValueThreshold  *int          `json:"value_threshold"`
	// Live fields populated from Redis cache
	CurrentStatus  MonitorStatus      `json:"current_status"`
	CurrentLatency int                `json:"current_latency_ms"`
	CurrentMsg     string             `json:"current_msg"`
	CurrentCpu     *float64           `json:"current_cpu"`
	CurrentRam     *float64           `json:"current_ram"`
	CurrentDisk    *float64           `json:"current_disk"`
	CurrentValue   *float64           `json:"current_value"`
	CurrentMetrics map[string]float64 `json:"current_metrics,omitempty"`
	RecentHistory  []HistoryPoint     `json:"live_history,omitempty"`
}

// HistoryPoint is a single data point in a monitor's time-series history.
type HistoryPoint struct {
	Time        time.Time          `json:"time"`
	Status      MonitorStatus      `json:"status"`
	LatencyMs   int                `json:"latency_ms"`
	ErrorMsg    string             `json:"error_msg,omitempty"`
	MetricCpu   *float64           `json:"metric_cpu,omitempty"`
	MetricRam   *float64           `json:"metric_ram,omitempty"`
	MetricDisk  *float64           `json:"metric_disk,omitempty"`
	MetricValue *float64           `json:"metric_value,omitempty"`
	Metrics     map[string]float64 `json:"metrics,omitempty"`
}

// CheckResult is the output of a single check execution.
type CheckResult struct {
	MonitorID     int                `json:"monitor_id"`
	Status        MonitorStatus      `json:"status"`
	LatencyMs     int                `json:"latency_ms"`
	ErrorMsg      string             `json:"error_msg,omitempty"`
	CheckedAt     time.Time          `json:"checked_at"`
	IsActive      *bool              `json:"is_active,omitempty"`
	IsMaintenance *bool              `json:"is_maintenance,omitempty"`
	MetricCpu     *float64           `json:"metric_cpu,omitempty"`
	MetricRam     *float64           `json:"metric_ram,omitempty"`
	MetricDisk    *float64           `json:"metric_disk,omitempty"`
	MetricValue   *float64           `json:"metric_value,omitempty"`
	Metrics       map[string]float64 `json:"metrics,omitempty"`
}

// IncidentEvent represents a state transition or outage window for the Incident Log.
type IncidentEvent struct {
	MonitorID     int           `json:"monitor_id"`
	MonitorName   string        `json:"monitor_name"`
	MonitorType   string        `json:"type"`
	MonitorTarget string        `json:"target"`
	GroupID       int           `json:"group_id"`
	GroupName     string        `json:"group_name"`
	Status        MonitorStatus `json:"status"`
	StartedAt     time.Time     `json:"started_at"`
	ResolvedAt    *time.Time    `json:"resolved_at,omitempty"`
	DurationSec   int           `json:"duration_sec"`
	IsOngoing     bool          `json:"is_ongoing"`
	ErrorMsg      string        `json:"error_msg,omitempty"`
}

// SlaReportMonitor contains SLA and performance metrics for an individual monitor.
type SlaReportMonitor struct {
	MonitorID       int     `json:"monitor_id"`
	MonitorName     string  `json:"monitor_name"`
	MonitorType     string  `json:"type"`
	MonitorTarget   string  `json:"target"`
	GroupID         *int    `json:"group_id"`
	GroupName       string  `json:"group_name"`
	TotalSamples    int     `json:"total_samples"`
	UpSamples       int     `json:"up_samples"`
	DownSamples     int     `json:"down_samples"`
	DegradedSamples int     `json:"degraded_samples"`
	MaintSamples    int     `json:"maint_samples"`
	AvailabilityPct float64 `json:"availability_pct"`
	UptimeSeconds   int     `json:"uptime_seconds"`
	DowntimeSeconds int     `json:"downtime_seconds"`
	OutagesCount    int     `json:"outages_count"`
	AvgLatencyMs    int     `json:"avg_latency_ms"`
	P95LatencyMs    int     `json:"p95_latency_ms"`
	MaxLatencyMs    int     `json:"max_latency_ms"`
	MttrSeconds     int     `json:"mttr_seconds"`
	MtbfSeconds     int     `json:"mtbf_seconds"`
	MeetsSla        bool    `json:"meets_sla"`
}

// SlaReportOverall contains aggregated high-level KPIs across all evaluated monitors.
type SlaReportOverall struct {
	TotalMonitors    int       `json:"total_monitors"`
	EvaluatedPeriod  string    `json:"evaluated_period"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	GlobalSlaPct     float64   `json:"global_sla_pct"`
	TargetSlaPct     float64   `json:"target_sla_pct"`
	MeetsSla         bool      `json:"meets_sla"`
	TotalOutages     int       `json:"total_outages"`
	TotalDowntimeSec int       `json:"total_downtime_sec"`
	MttrSeconds      int       `json:"mttr_seconds"`
	MtbfSeconds      int       `json:"mtbf_seconds"`
	AvgLatencyMs     int       `json:"avg_latency_ms"`
	P95LatencyMs     int       `json:"p95_latency_ms"`
}

// SlaReportResponse is the complete response payload returned by GET /api/reports/sla.
type SlaReportResponse struct {
	Overall   SlaReportOverall   `json:"overall"`
	Monitors  []SlaReportMonitor `json:"monitors"`
	Incidents []IncidentEvent    `json:"incidents"`
}

// User represents a system user account with a role ("admin", "helpdesk", "viewer").
type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}
