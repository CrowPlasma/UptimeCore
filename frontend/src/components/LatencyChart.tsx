/**
 * components/LatencyChart.tsx
 * Gráfica de línea de latencia (y telemetría multi-OID para monitores SNMP)
 * por rango de tiempo con dominio temporal estricto.
 * Soporta los rangos: recent (90m) | 3h | 6h | 24h | 1w (7d) | 30d
 * Plataforma: UptimeCore
 */
import React, { useState, useMemo } from 'react'
import {
  AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip,
  ResponsiveContainer, ReferenceArea,
} from 'recharts'
import type { HistoryPoint, TimeRange, SnmpOIDMetric } from '../types'
import { useTranslation } from '../i18n'

const RANGE_DURATIONS_MS: Record<TimeRange, number> = {
  recent: 90 * 60 * 1000,
  '3h': 3 * 3600 * 1000,
  '6h': 6 * 3600 * 1000,
  '24h': 24 * 3600 * 1000,
  '1w': 7 * 86400 * 1000,
  '30d': 30 * 86400 * 1000,
}

const SNMP_SERIES_COLORS = [
  '#38bdf8', // sky
  '#a855f7', // purple
  '#22c55e', // emerald
  '#f59e0b', // amber
  '#ec4899', // pink
  '#14b8a6', // teal
  '#f97316', // orange
  '#6366f1', // indigo
]

interface Props {
  /** Todos los puntos del monitor en el rango */
  data: HistoryPoint[]
  /** Rango activo controlado por el padre */
  range?: TimeRange
  onRangeChange?: (range: TimeRange) => void
  /** Tipo de monitor (para habilitar modo de métricas SNMP) */
  monitorType?: string
  /** Definiciones de OIDs configuradas en el monitor SNMP */
  snmpOids?: SnmpOIDMetric[]
}

export const LatencyChart = React.memo(function LatencyChart({
  data,
  range: propRange,
  onRangeChange,
  monitorType,
  snmpOids,
}: Props) {
  const { t, locale, isEn } = useTranslation()
  const [internalRange, setInternalRange] = useState<TimeRange>(propRange || 'recent')
  const activeRange = propRange || internalRange
  const isSnmp = monitorType === 'SNMP'
  const [chartMode, setChartMode] = useState<'snmp' | 'latency'>(isSnmp ? 'snmp' : 'latency')
  const [hiddenSeries, setHiddenSeries] = useState<Record<string, boolean>>({})

  const ranges = useMemo(() => [
    { label: t.monitor.rangeRecent, value: 'recent' as TimeRange },
    { label: t.monitor.range3h,     value: '3h' as TimeRange },
    { label: t.monitor.range6h,     value: '6h' as TimeRange },
    { label: t.monitor.range24h,    value: '24h' as TimeRange },
    { label: t.monitor.range7d,     value: '1w' as TimeRange },
    { label: t.monitor.range30d,    value: '30d' as TimeRange },
  ], [t])

  const handleRange = (r: TimeRange) => {
    setInternalRange(r)
    onRangeChange?.(r)
  }

  // Detectar todas las series SNMP presentes (en la configuración y/o en el historial)
  const snmpSeries = useMemo(() => {
    if (!isSnmp) return []
    const unitMap = new Map<string, string>()
    const keys: string[] = []
    const addKey = (k: string, unit?: string) => {
      if (!k) return
      if (!keys.includes(k)) keys.push(k)
      if (unit && !unitMap.has(k)) unitMap.set(k, unit)
    }

    if (snmpOids && snmpOids.length > 0) {
      snmpOids.forEach(o => addKey((o.label || o.oid || '').trim(), o.unit))
    }
    data.forEach(p => {
      if (p.metrics) {
        Object.keys(p.metrics).forEach(k => addKey(k))
      }
    })

    // Fallback para monitores SNMP clásicos de un solo OID (metric_value)
    if (keys.length === 0) {
      const hasLegacyVal = data.some(p => p.metric_value !== undefined && p.metric_value !== null)
      if (hasLegacyVal) {
        addKey(isEn ? 'Value' : 'Valor')
      }
    }

    return keys.map((key, idx) => ({
      key,
      dataKey: `snmp_${idx}`,
      unit: unitMap.get(key) || '',
      color: SNMP_SERIES_COLORS[idx % SNMP_SERIES_COLORS.length],
    }))
  }, [isSnmp, snmpOids, data, isEn])

  const effectiveMode = isSnmp && snmpSeries.length > 0 ? chartMode : 'latency'

  // Dominio temporal estricto: el eje X SIEMPRE abarca la duración total del filtro
  const nowMs = Date.now()
  const durationMs = RANGE_DURATIONS_MS[activeRange] || 90 * 60 * 1000
  const endMs = Math.max(nowMs, data.length > 0 ? new Date(data[data.length - 1].time).getTime() : nowMs)
  const startMs = endMs - durationMs

  const formatXAxis = (val: number) => {
    const d = new Date(val)
    if (activeRange === '30d') {
      return d.toLocaleDateString(locale, { day: '2-digit', month: 'short' })
    }
    if (activeRange === '1w') {
      return (
        d.toLocaleDateString(locale, { day: '2-digit', month: 'short' }) +
        ' ' +
        d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
      )
    }
    return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  }

  // Formatear datos para Recharts usando timestamps numéricos
  const chartData = useMemo(() => {
    return data.map((p, index) => {
      let timeMs = new Date(p.time).getTime()
      if (index > 0 && new Date(data[index - 1].time).getTime() === timeMs) {
        timeMs += 1 // Evitar colisiones exactas en Recharts
      }
      const row: Record<string, any> = {
        raw_time: timeMs,
        latency: p.status === 'DOWN' ? 0 : p.status === 'UNKNOWN' ? null : p.latency_ms,
        status: p.status,
      }
      if (isSnmp && snmpSeries.length > 0) {
        snmpSeries.forEach((s, idx) => {
          if (p.status === 'DOWN' || p.status === 'UNKNOWN' || p.status === 'MAINTENANCE') {
            row[s.dataKey] = null
          } else if (p.metrics && p.metrics[s.key] !== undefined) {
            row[s.dataKey] = p.metrics[s.key]
          } else if (idx === 0 && p.metric_value !== undefined && p.metric_value !== null) {
            row[s.dataKey] = p.metric_value
          } else {
            row[s.dataKey] = null
          }
        })
      }
      return row
    })
  }, [data, isSnmp, snmpSeries])

  // Identificar bloques continuos de mantenimiento y caídas
  const { maintenanceBlocks, downBlocks } = useMemo(() => {
    const mBlocks: { start: number; end: number }[] = []
    let currentMaint: { start: number; end: number } | null = null
    const dBlocks: { start: number; end: number }[] = []
    let currentDown: { start: number; end: number } | null = null

    chartData.forEach(d => {
      if (d.status === 'MAINTENANCE') {
        if (!currentMaint) currentMaint = { start: d.raw_time, end: d.raw_time }
        else currentMaint.end = d.raw_time
      } else if (currentMaint) {
        mBlocks.push(currentMaint)
        currentMaint = null
      }

      if (d.status === 'DOWN') {
        if (!currentDown) currentDown = { start: d.raw_time, end: d.raw_time }
        else currentDown.end = d.raw_time
      } else if (currentDown) {
        dBlocks.push(currentDown)
        currentDown = null
      }
    })
    if (currentMaint) mBlocks.push(currentMaint)
    if (currentDown) dBlocks.push(currentDown)
    return { maintenanceBlocks: mBlocks, downBlocks: dBlocks }
  }, [chartData])

  // Determinar unidad única del eje Y si todas las series visibles comparten la misma unidad
  const visibleSnmpSeries = snmpSeries.filter(s => !hiddenSeries[s.key])
  const uniqueUnits = Array.from(new Set(visibleSnmpSeries.map(s => s.unit).filter(Boolean)))
  const yAxisUnit = effectiveMode === 'latency' ? 'ms' : uniqueUnits.length === 1 ? uniqueUnits[0] : ''

  const toggleSeries = (key: string) => {
    setHiddenSeries(prev => {
      const next = { ...prev, [key]: !prev[key] }
      // Mantener al menos 1 serie visible
      const remainingVisible = snmpSeries.filter(s => !next[s.key]).length
      if (remainingVisible === 0) return prev
      return next
    })
  }

  return (
    <div>
      {/* Cabecera: Leyenda / Selector SNMP vs Latencia + Selector de rango */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8, marginBottom: 10 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap', fontSize: 11, color: 'var(--color-text-muted)' }}>
          {isSnmp && snmpSeries.length > 0 && (
            <div style={{
              display: 'inline-flex', borderRadius: 6, overflow: 'hidden',
              border: '1px solid var(--color-border)', background: 'var(--color-bg-primary)',
            }}>
              <button
                type="button"
                onClick={() => setChartMode('snmp')}
                style={{
                  padding: '3px 8px', fontSize: 11, fontWeight: 700, border: 'none', cursor: 'pointer',
                  background: effectiveMode === 'snmp' ? 'var(--color-accent)' : 'transparent',
                  color: effectiveMode === 'snmp' ? '#fff' : 'var(--color-text-secondary)',
                }}
              >
                {isEn ? 'SNMP Metrics' : 'Métricas SNMP'}
              </button>
              <button
                type="button"
                onClick={() => setChartMode('latency')}
                style={{
                  padding: '3px 8px', fontSize: 11, fontWeight: 700, border: 'none', cursor: 'pointer',
                  background: effectiveMode === 'latency' ? 'var(--color-accent)' : 'transparent',
                  color: effectiveMode === 'latency' ? '#fff' : 'var(--color-text-secondary)',
                }}
              >
                {isEn ? 'Latency' : 'Latencia'}
              </button>
            </div>
          )}

          {effectiveMode === 'snmp' ? (
            snmpSeries.map(s => {
              const isHidden = !!hiddenSeries[s.key]
              return (
                <button
                  key={s.key}
                  type="button"
                  onClick={() => toggleSeries(s.key)}
                  title={isEn ? 'Click to toggle metric' : 'Clic para mostrar/ocultar métrica'}
                  style={{
                    display: 'inline-flex', alignItems: 'center', gap: 5,
                    padding: '2px 7px', borderRadius: 99, cursor: 'pointer',
                    fontSize: 11, fontWeight: 700,
                    background: isHidden ? 'transparent' : `${s.color}18`,
                    color: isHidden ? 'var(--color-text-muted)' : s.color,
                    border: `1px solid ${isHidden ? 'var(--color-border)' : `${s.color}55`}`,
                    opacity: isHidden ? 0.5 : 1,
                    textDecoration: isHidden ? 'line-through' : 'none',
                  }}
                >
                  <span style={{ width: 7, height: 7, borderRadius: 99, background: s.color, display: 'inline-block' }} />
                  {s.key}{s.unit ? ` (${s.unit})` : ''}
                </button>
              )
            })
          ) : (
            <>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                <span style={{ width: 8, height: 8, borderRadius: 99, background: '#22c55e', display: 'inline-block' }} /> {t.chart.latencyMs}
              </span>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                <span style={{ width: 8, height: 8, borderRadius: 2, background: '#f87171', display: 'inline-block' }} /> {t.chart.outageWindow}
              </span>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                <span style={{ width: 8, height: 8, borderRadius: 2, background: '#60a5fa', display: 'inline-block' }} /> {t.chart.maintenanceWindow}
              </span>
            </>
          )}
        </div>

        <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
          {ranges.map(r => (
            <button
              key={r.value}
              onClick={() => handleRange(r.value)}
              style={{
                padding: '4px 10px',
                borderRadius: 6,
                fontSize: 11.5,
                fontWeight: 700,
                cursor: 'pointer',
                background: activeRange === r.value ? 'var(--color-accent)' : 'var(--color-bg-primary)',
                color: activeRange === r.value ? '#fff' : 'var(--color-text-secondary)',
                border: `1px solid ${activeRange === r.value ? 'var(--color-accent)' : 'var(--color-border)'}`,
                transition: 'all 0.15s',
              }}
            >
              {r.label}
            </button>
          ))}
        </div>
      </div>

      {/* Gráfica con eje X proporcional al periodo completo */}
      <ResponsiveContainer width="100%" height={195}>
        <AreaChart data={chartData} margin={{ top: 5, right: 8, left: -16, bottom: 0 }}>
          <defs>
            <linearGradient id="latencyGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor="#22c55e" stopOpacity={0.3} />
              <stop offset="95%" stopColor="#22c55e" stopOpacity={0} />
            </linearGradient>
            {snmpSeries.map(s => (
              <linearGradient key={s.dataKey} id={`grad_${s.dataKey}`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor={s.color} stopOpacity={0.28} />
                <stop offset="95%" stopColor={s.color} stopOpacity={0} />
              </linearGradient>
            ))}
          </defs>
          <CartesianGrid strokeDasharray="3 3" stroke="var(--color-border)" />
          {maintenanceBlocks.map((b, i) => (
            <ReferenceArea
              key={`maint-${i}`}
              x1={b.start}
              x2={b.end}
              fill="#bfdbfe"
              fillOpacity={0.4}
            />
          ))}
          {downBlocks.map((b, i) => (
            <ReferenceArea
              key={`down-${i}`}
              x1={b.start}
              x2={b.end}
              fill="#fecaca"
              fillOpacity={0.4}
            />
          ))}
          <XAxis
            dataKey="raw_time"
            type="number"
            scale="time"
            domain={[startMs, endMs]}
            tickFormatter={formatXAxis}
            tick={{ fontSize: 10, fill: 'var(--color-text-muted)' }}
            tickLine={false}
            interval="preserveStartEnd"
          />
          <YAxis
            tick={{ fontSize: 10, fill: 'var(--color-text-muted)' }}
            tickLine={false}
            axisLine={false}
            unit={yAxisUnit}
          />
          <Tooltip
            contentStyle={{
              background: 'var(--color-bg-card)',
              border: '1px solid var(--color-border)',
              borderRadius: 8,
              fontSize: 12,
            }}
            labelFormatter={(label: any) => (label ? new Date(label).toLocaleString(locale) : '')}
            formatter={(val: any, name: any, props: any) => {
              const status = props?.payload?.status
              if (status === 'UNKNOWN' || val == null) {
                return [t.chart.noDataPoint, t.chart.statusLabel]
              }
              if (effectiveMode === 'snmp') {
                const seriesMeta = snmpSeries.find(s => s.dataKey === name || s.key === name)
                const numVal = Number(val)
                const formatted = Number.isInteger(numVal) ? numVal.toLocaleString() : numVal.toFixed(2)
                const unit = seriesMeta?.unit ? ` ${seriesMeta.unit}` : ''
                return [`${formatted}${unit}`, seriesMeta?.key || String(name)]
              }
              const suffix =
                status === 'MAINTENANCE'
                  ? t.chart.suffixMaint
                  : status === 'DOWN'
                  ? t.chart.suffixDown
                  : status === 'DEGRADED'
                  ? t.chart.suffixDegraded
                  : ''
              return [`${val} ms${suffix}`, t.chart.latencyLabel]
            }}
          />

          {effectiveMode === 'snmp' ? (
            visibleSnmpSeries.map(s => (
              <Area
                key={s.dataKey}
                type="monotone"
                dataKey={s.dataKey}
                name={s.key}
                stroke={s.color}
                strokeWidth={2}
                fill={`url(#grad_${s.dataKey})`}
                dot={false}
                connectNulls={true}
                isAnimationActive={false}
                activeDot={{ r: 4, strokeWidth: 0, fill: s.color }}
              />
            ))
          ) : (
            <Area
              type="monotone"
              dataKey="latency"
              stroke="#22c55e"
              strokeWidth={2}
              fill="url(#latencyGrad)"
              dot={false}
              connectNulls={false}
              isAnimationActive={false}
              activeDot={{ r: 4, strokeWidth: 0, fill: '#22c55e' }}
            />
          )}
        </AreaChart>
      </ResponsiveContainer>
    </div>
  )
})
