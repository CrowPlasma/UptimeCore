/**
 * types/index.ts
 * Definición centralizada de todos los tipos de datos de la aplicación.
 * Estos tipos deben mantenerse sincronizados con los modelos del backend en Go.
 */

/** Estado operacional de un monitor o endpoint */
export type MonitorStatus = 'UP' | 'DOWN' | 'DEGRADED' | 'UNKNOWN' | 'MAINTENANCE' | 'PAUSED'

/** Tipo de protocolo de monitoreo */
export type MonitorType = 'HTTP' | 'HTTPS' | 'PING' | 'TCP' | 'TCP_PING' | 'SSH' | 'POSTGRESQL' | 'MYSQL' | 'REDIS' | 'SNMP' | 'SSL'

/** Representa una etiqueta para clasificar monitores */
export interface Tag {
  id: number
  name: string
  color: string
}

/** Definición de una métrica OID individual dentro de un monitor SNMP */
export interface SnmpOIDMetric {
  oid: string
  label: string
  unit?: string
  threshold?: number | null
}

/** Un endpoint individual (la IP o URL real que se monitorea) */
export interface Monitor {
  id: number
  group_id: number | null
  name: string
  type: MonitorType
  target: string
  port: number | null
  interval_seconds: number
  timeout_seconds: number
  retries: number
  snmp_community?: string
  snmp_oid?: string
  snmp_version?: 'v2c' | 'v3' | string
  snmp_user?: string
  snmp_sec_level?: 'noAuthNoPriv' | 'authNoPriv' | 'authPriv' | string
  snmp_auth_proto?: string
  snmp_auth_pass?: string
  snmp_priv_proto?: string
  snmp_priv_pass?: string
  snmp_context?: string
  snmp_oids?: SnmpOIDMetric[]
  value_threshold?: number
  ssl_expiration_days?: number
  is_active: boolean
  is_maintenance: boolean
  created_at: string
  updated_at: string
  // Datos en tiempo real (provenientes de Redis/WebSocket)
  current_status?: MonitorStatus
  current_latency_ms?: number
  current_msg?: string
  current_cpu?: number | null
  current_ram?: number | null
  current_disk?: number | null
  current_value?: number | null
  current_metrics?: Record<string, number>
  live_history?: HistoryPoint[]
}

/** Un Monitor Lógico que agrupa uno o más endpoints */
export interface MonitorGroup {
  id: number
  name: string
  description: string | null
  tags: Tag[]
  monitors: Monitor[]
  // Estado calculado: UP si ≥ 1 monitor hijo está UP
  overall_status?: MonitorStatus
  created_at: string
}

/** Un punto de dato en la serie temporal de historial */
export interface HistoryPoint {
  time: string
  status: MonitorStatus
  latency_ms: number
  error_msg?: string
  metric_cpu?: number
  metric_ram?: number
  metric_disk?: number
  metric_value?: number
  metrics?: Record<string, number>
}

/** Rangos de tiempo disponibles para la gráfica */
export type TimeRange = 'recent' | '3h' | '6h' | '24h' | '1w' | '30d'

export type UserRole = 'admin' | 'helpdesk' | 'viewer'

export interface User {
  id: number
  username: string
  email?: string
  role: UserRole
  created_at?: string
}
