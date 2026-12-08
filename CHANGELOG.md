# Changelog

All notable changes and official releases of **UptimeCore** are documented in this file.  
*Todos los cambios notables y versiones oficiales de **UptimeCore** se documentan en este archivo.*

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning (SemVer)](https://semver.org/).

<div align="center">

[English](#-english) • [Español](#-español)

</div>

---

<a name="-english"></a>
## 🌐 English

## [v1.1.9] - 2026-12-08

### 🩹 Fixes & SNMP v3 / Multi-OID Telemetry Suite

#### 📡 SNMP v2c & SNMP v3 (USM) Support
- **Full SNMP v3 Authentication & Privacy**: Upgraded `CheckSNMP` in Go (`gosnmp`) to support `SNMP v3` alongside `v2c`, including security levels (`noAuthNoPriv`, `authNoPriv`, `authPriv`), authentication protocols (`MD5`, `SHA`, `SHA256`, `SHA512`), privacy encryption (`DES`, `AES`, `AES192`, `AES256`), and optional `Context Name`.
- **Backward-Compatible Database Auto-Migration**: Added optional SNMP v3 columns (`snmp_version`, `snmp_user`, `snmp_sec_level`, `snmp_auth_proto`, `snmp_auth_pass`, `snmp_priv_proto`, `snmp_priv_pass`, `snmp_context`) and `snmp_oids` (`JSONB`) on `monitors`, plus `metrics_json` (`JSONB`) on `monitor_history`.

#### 📊 Multi-OID Monitoring & Real-Value Telemetry Charts
- **Multiple OIDs per Monitor**: Operators can now poll multiple OIDs simultaneously in a single SNMP monitor (with custom label, unit, and per-OID alert threshold), plus a 1-click **FortiGate (`FORTINET-FORTIGATE-MIB`)** preset (`CPU %`, `RAM %`, `Active Sessions`) and live multi-OID test output.
- **Interactive Multi-Series SNMP Chart**: Updated `LatencyChart.tsx` to default to **SNMP Metrics** mode for SNMP endpoints, plotting actual extracted OID values over time with per-metric colors, clickable legend toggles, TimescaleDB `time_bucket_gapfill` aggregation, live value chips in `MonitorCard.tsx`, and a quick toggle back to Latency (`ms`).

## [v1.1.8] - 2026-11-24

### 🩹 Fixes & Dashboard Tags / Notification Timestamp Enhancements

#### 🏷️ Full-Width Multi-Row Group Tags & Interactive `+N` Overflow
- **Dynamic 2-Row Tag Layout**: Replaced the hardcoded 4-tag cap in `MonitorCard.tsx` with `GroupTagList`, which uses the full width of the group title column and dynamically wraps tags across up to 2 full rows based on measured chip width.
- **Interactive `+N` / `− Less` Toggle**: When tags exceed 2 rows, a clickable `+N` pill (with a tooltip preview of hidden tags) expands all remaining tags inline without toggling the group accordion, paired with a `− Less` pill to collapse back cleanly.

#### 🕒 Full Date & Time in Floating Alert Notifications
- **Localized Date + Time Stamp**: Updated `ToastContainer.tsx` to display both the date and time (e.g. `Nov 24 · 12:13:22 PM`) on floating alert cards with a full year tooltip on hover, and adjusted card width (`385px`) to prevent header wrapping.

## [v1.1.7] - 2026-11-23

### 🩹 Fixes & SLA Report UI Polish

#### 📊 SLA Report Dropdowns & Labels Cleanup
- **Eliminated Duplicate Icons in SLA Selectors**: Removed redundant hardcoded emoji prefixes in the Scope (`All`, `By Group`, `By Monitor`) and Period (`30d`, `7d`, `24h`, `Current Month`, `Previous Month`, `Today`, `Yesterday`, `Custom`) dropdowns inside `SlaReportModal.tsx`, since the i18n strings already include their leading icons.
- **Eliminated Duplicate Colons (`::`) in SLA Report Labels**: Removed redundant trailing colons on `Scope`, `Period`, `Issued`, `Target Goal`, and audited link specification labels whose i18n definitions already terminate with `:`.

## [v1.1.6] - 2026-11-13

### 🩹 Fixes & HTTP Header Buffer / Persistent Session Hardening

#### 🛡️ HTTP 431 Prevention & Dual-Store Session Persistence
- **Expanded Fiber HTTP Read/Write Buffers (`64 KB`)**: Raised `ReadBufferSize` and `WriteBufferSize` in the Go Fiber backend from `fasthttp`'s default `4 KB` to `64 KB`, eliminating `Request Header Fields Too Large` (HTTP 431) rejections when client browsers carry accumulated domain or corporate SSO cookies.
- **API Cookie Isolation (`credentials: 'omit'`)**: Configured the global frontend `fetch` interceptor to omit browser domain cookies on `/api` calls and added a Vite proxy `proxyReq` filter to strip `cookie` headers before forwarding requests to the backend.
- **Node.js / Vite Header Buffer Expansion**: Set `NODE_OPTIONS="--max-http-header-size=65536"` in `frontend/Dockerfile.dev` so the development proxy server accepts large browser header blocks without failing.
- **PostgreSQL Session Fallback (`user_sessions`)**: Added a persistent `user_sessions` table in PostgreSQL alongside Redis caching. If Redis restarts or evicts keys, `AuthGuard` and `SSHAuthGuard` seamlessly recover the session from PostgreSQL and re-hydrate Redis without logging out active operators.
- **Resilient Session Verification (`checkAuth`)**: Updated `authStore.checkAuth()` to only clear local session tokens on explicit `401 Unauthorized` responses, preventing transient `5xx` or header errors from kicking users out of active sessions.

## [v1.1.5] - 2026-11-04

### 🩹 Fixes & Self-Service Email Password Recovery Suite

#### 🔐 Automated Password Recovery via SMTP & Optional User Email
- **Self-Service Password Reset Flow**: Added an integrated "Forgot password?" recovery workflow on the login screen. Users provide their registered username and email to request a cryptographically generated 10-character alphanumeric temporary password sent via SMTP.
- **Optional Email Address in User Records**: Added an `email` column (`VARCHAR(255)`) to the `users` table with auto-migration. Administrators can assign and manage optional recovery emails for existing or new accounts in Security Settings.
- **Pre-Flight Delivery Verification**: Password reset emails are dispatched synchronously via the configured notification SMTP transport before updating the database; if SMTP transport fails, user credentials remain strictly intact without accidental lockouts.
- **Enumeration Protection & Timing Defenses**: Added timing normalization delays and neutral feedback responses to mitigate username or email discovery attempts on the public endpoint.
- **In-App Password Customization**: Added an authenticated "Change Password" modal accessible from the top navbar user avatar menu for all roles (`admin`, `helpdesk`, `viewer`), allowing operators to seamlessly replace temporary passwords with personal credentials.

## [v1.1.4] - 2026-11-04

### 🩹 Fixes & Telemetry History Purge / Reset Controls

#### 🗄️ Configurable Retention Purge & Instant History Truncation
- **Customizable Retention Thresholds**: Refactored the backend `/api/system/retention/purge` endpoint to accept an optional `days` parameter (`days: 7`, `days: 15`, `days: 30`, `days: 90`), allowing operators to purge older metrics even on young database installations.
- **Zero-Downtime Telemetry Truncation (`days: 0`)**: Added support for instant `TRUNCATE TABLE monitor_history` when `days <= 0` is requested, resetting the metrics counter to 0 and reclaiming database disk space in milliseconds without deleting or affecting groups, monitors, tags, or user accounts.
- **Interactive Retention Modal Dialog**: Replaced the direct purge trigger with a comprehensive modal dialog in Security Settings that displays database age, sample counts, and lets administrators select whether to purge by age or perform a full telemetry reset.

## [v1.1.3] - 2026-11-04

### 🩹 Fixes & Floating Alert Stack Ergonomics

#### 🎛️ Scrollable Alert Stack, Real-Time Persistence & Background Timers
- **Height-Constrained Transparent Scroll Stack**: Added max-height bounding with a slim transparent scrollbar for active notification cards, preventing vertical screen takeover while preserving background visibility.
- **Strict Full-Height Card Geometry (`flexShrink: 0`)**: Fixed Flexbox compression that squished cards into thin unreadable strips during multiple simultaneous incident alerts; cards strictly retain 100% full height, padding, status text, and close controls.
- **Floating Minimized Pill & Dynamic Counters**: Added one-click minimization to a floating pill badge showing live operational metrics (`🔴 X down`). Decrements instantly on recovery and displays an ephemeral badge (`+1 ok`), auto-hiding when all outages resolve.
- **Decoupled Background Auto-Close Engine**: Moved green recovery toast countdown timers from React lifecycle (`ToastItem`) to `toastStore` state. Recovery cards cleanly auto-close in the background after 8 seconds without pausing or getting stuck when the container is minimized.
- **Real-Time Persistence Across Page Reloads**: Saved active outage alerts to `localStorage` so operators never lose visibility or incident tracking on `F5` browser refreshes. Clicks on "Clear all" permanently clear state without ghost alert resurgence.

## [v1.1.2] - 2026-10-30

### 🩹 Fixes & Authenticated Backup Downloads

#### 💾 Authenticated CSV Backup Download & UTF-8 Encoding
- **Authenticated Export Request**: Refactored the "Export CSV" backup button in System Settings to trigger an authenticated `fetch` with the global Bearer token interceptor and client-side Blob download, instead of opening an unauthenticated raw link that triggered `{"error":"Authentication required"}` (401).
- **Excel UTF-8 BOM Compatibility**: Added standard UTF-8 Byte Order Mark (`\xef\xbb\xbf`) and `charset=utf-8` to `/api/export` responses so exported files open accents and special characters cleanly in Microsoft Excel.

## [v1.1.1] - 2026-10-27

### 🩹 Fixes & WebSocket Handshake Authentication

#### 🔑 WebSSH WebSocket Authentication Fix
- **Handshake Session Token Query**: Injected active session tokens via `?token=` parameter into the WebSSH WebSocket connection URL (`/api/ssh/ws`). Resolves `401 Unauthorized` handshakes introduced with RBAC enforcement in v1.1.0 and allows seamless connection for `admin` and `helpdesk` operators.

## [v1.1.0] - 2026-10-25

### 🔐 Role-Based Access Control (RBAC), Interactive ASCII Ocean & Retention Engine

#### 👥 Role-Based Access Control (RBAC) & User Management
- **Hierarchical 3-Tier Security Roles**:
  - `admin`: Full administrative control across all monitors, groups, tags, alerts, user accounts, and system configuration.
  - `helpdesk`: Operational control with access to live diagnostic tools (Paping, ICMP Ping, Traceroute, HTTP, DNS), Web SSH Shell, maintenance mode toggling, and monitor pause/resume. Prevented from mutating infrastructure schema or user records.
  - `viewer`: Read-only NOC and dashboard observation. Live diagnostics console, terminal shell, maintenance toggles, and edit actions are hidden from UI and guarded with HTTP 403 on the backend.
- **Enterprise User Management Suite**: Dedicated security tab in Settings allowing administrators to list, create, edit, and delete users, and reset credentials.
- **Secure Password Policy & Encryption**: All credentials are encrypted with `bcrypt` (default cost). Enforced minimum 6-character length validation on UI and backend.
- **Self-Lockout & Anti-Deletion Safeguards**: Strict server-side verification blocks deleting or demoting the only remaining administrator, and prevents deleting currently active sessions.
- **User Profile & Quick Logout**: Top navbar avatar dropdown displaying active username, role badge, quick security settings link, and one-click session logout.
- **Unattended Session Persistence**: Seamless session token persistence in `localStorage` and Redis AOF ensuring NOC wallboards run 24/7 uninterrupted without session timeouts.

#### 🌊 Interactive 3D ASCII Ocean Login Canvas
- **Physics-Based Canvas Simulation**: Full-screen mathematical multi-sinusoidal ocean simulation with ambient swell, cross chop, ripples, and dynamic character foam rendering (`CHURN_FOAM`, `CREST_FOAM`, `WATER_SLOPE`).
- **Kinetic Cursor & Touch Interaction**: Real-time wave generation and expanding circular ripples upon cursor movement or touch drag with velocity and decay modeling.
- **Modern Cyber Glassmorphism**: Floating frosted-glass authentication card (`backdrop-filter: blur(18px)`) over deep space `#070a14` and shimmering ASCII starry sky.

#### 🧹 Automated 90-Day Telemetry Retention & Downsampling
- **TimescaleDB Rolling Retention**: Automated background cleaner routine running every 6 hours enforcing a strict 90-day time-series retention window (`DELETE FROM monitor_history WHERE time < NOW() - INTERVAL '90 days'`).
- **Telemetry Retention Analytics**: Live statistics panel in Settings showing total records, oldest timestamp, and on-demand "Purge Now" capability.

#### 📐 Panoramic Settings Modal Redesign & UI Bug Fixes
- **Spacious Dialog Dimensions**: Expanded Settings dialog from 800×600 to `min(1120px, 94vw)` and `min(780px, 90vh)` with elevated shadow elevation and ergonomic spacing.
- **Collapsed Monitor Rows Telemetry Fix**: Resolved bug where collapsed sensor rows displayed empty gray slots; now immediately displays 36 real-time live telemetry pills (`live_history`) without requiring drawer expansion.
- **Inline Endpoint Creation Guard**: Restricted the inline `+ Agregar endpoint` button to `admin` role.

## [v1.0.5] - 2026-10-21

### 🩹 Maintenance, Layout Ergonomics & System Info

#### 💬 Multiline Group Description Wrapping & Sub-Comment Tags
- **Natural Text Wrapping**: Enabled `wordBreak: 'break-word'` and `whiteSpace: 'normal'` on group descriptions/comments. Lengthy contact information or multi-line operational notes now wrap cleanly without horizontal truncation or ellipsis.
- **Dedicated Tag Row**: Positioned tags on a dedicated third line beneath the description, granting group names 100% of line 1's horizontal space and preventing label collision or truncation on long site identifiers.

#### ⏱️ Latency Telemetry Polish (Timestamp Removal)
- **Decluttered Latency Slots**: Removed redundant per-row time strings (`hh:mm:ss a.m.`) beneath latency indicators in both group headers and child endpoint rows, cutting visual noise and relying on the global navbar live telemetry clock.

#### ℹ️ System Information & Architecture Tab
- **Dedicated "Información" Tab in Settings**: Added a new system information tab displaying runtime environment specs, Go Fiber backend, TimescaleDB, Redis, live streaming details, license info, and real-time monitored group/endpoint totals.
- **Omnipresent Version Indicators**: Added discrete `v1.0.5` badge indicators in the Settings modal header and sidebar footer.

## [v1.0.4] - 2026-10-21

### 🏢 Corporate Entity Branding & Text Visibility

#### 🏛️ Custom Entity Identity in Navbar & System Settings
- **New "Entidad" (Organization) Settings Tab**: Added an enterprise branding tab in the System Settings modal allowing operators to customize their organization name and logo.
- **Direct Image Upload & URL Support**: Supports both external logo image URLs and direct local file uploads (PNG, SVG, JPG, WebP) with client-side validation, live navbar simulation preview, and an instant logo removal button.
- **Centered Navbar Brand Placement**: Dynamically renders the configured organization logo and name precisely in the horizontal center of the top navigation bar (`position: absolute; left: 50%; transform: translateX(-50%)`), updating in real-time across the app without requiring a page reload.

#### 📐 Balanced Group Row Spacing & Unclipped Text Visibility
- **Calibrated Identity Column (`350px`)**: Expanded the group name and endpoint description column from `280px` to a balanced `350px` with optimized padding, eliminating awkward text truncation (`...`) on long site names and comprehensive contact information (`Name - email@domain.com phone`).
- **Left-Aligned Status Squares**: Reduced excessive spacing between label text and the status squares by ~100px, keeping historical uptime bars sleek, compact, and ergonomically aligned towards the left while preventing clutter.
- **Full-Text Native Tooltips**: Added contextual `title` tooltips across all group headers, monitor names, and targets for effortless hover inspection of unclipped data.

## [v1.0.3] - 2026-10-21

### 📐 UI Architecture & NOC Ergonomics

#### 📊 Dedicated Endpoints Metric Card & Balanced KPI Grid
- **New Endpoints KPI Card**: Added a dedicated "Endpoints" metric card at the top displaying total monitored endpoints and real-time operational breakdown (`UP` vs `DOWN`).
- **Square-Proportioned Metric Cards**: Refactored top status cards into balanced, sturdy KPI cards (72px height) featuring clear uppercase headers, colored icon badges, large JetBrains Mono counters, and live contextual sublabels.
- **Accurate Mutually-Exclusive Counters**: Audited and confirmed group and endpoint status counting logic to ensure 100% mathematical consistency without overlap.

#### 🎛️ Unified Right-Aligned Controls & Global Live Telemetry
- **Right-Aligned Operations Hub**: Consolidating all operational tools and filters (`Expand/Collapse`, `Tag Filter`, `Down First`, `Bitácora`, `Diagnostic Console`, `NOC Wallboard`, `Sound Alert`, `Sync`, and `New Group`) into a cohesive cluster on the right, giving the search bar clean, dedicated space on the left.
- **Single Smart Expand/Collapse Toggle**: Replaced dual buttons with a single dynamic toggle button that intelligently switches between "Expand all" and "Collapse all" with a live count badge of expanded groups.
- **Navbar Live Heartbeat Relocation**: Moved the real-time SSE streaming clock (`● EN VIVO`) to the main top navigation bar beside the settings gear, optimizing vertical space on the dashboard while keeping live connectivity status permanently in view across all views.

## [v1.0.2] - 2026-10-21

### ⚡ Performance & Ergonomics

#### 🎨 Instantaneous Theme Switching (Zero-Jank Mode)
- **CSS Transition-Pause Technique**: Eliminated transition lag across 5,000+ DOM nodes when toggling between Dark and Light mode. A temporary style lock suppresses style interpolation during the paint phase, enabling instant (0ms / 1-frame) theme transitions.
- **Selective CSS Transitions**: Constrained transition properties to specific style targets (`color`, `background-color`, `border-color`) instead of broad `transition: all`, avoiding massive bulk repaints.

#### 📂 Global Expand All / Collapse All Controls
- **Bulk Accordion Controls**: Added dedicated "Expand all" and "Collapse all" action buttons directly beneath the global search bar.
- **Dynamic Group Counter**: Displays real-time counts of currently expanded groups (`X of Y expandidos`).
- **Synchronized Persistence**: Expanding or collapsing all groups automatically syncs with `localStorage` so preferred view state persists across reloads and tab navigation.

#### 🏷️ Visible App Versioning & Extended Tag Palette
- **Omnipresent Version Indicators**: Added discrete `v1.0.2` badge pills in the primary Navbar next to the logo, inside the "Ajustes del Sistema" modal header and sidebar footer, and in the bottom status line.
- **Extended Tag Color Swatches & Pipette Tool**: Expanded the tag creation palette from 8 to 24 rich enterprise colors across the full spectrum (Indigos, Cyans, Emeralds, Ambers, Roses, Slates), along with a native color wheel picker (`Pipette`) for choosing custom HEX colors.

## [v1.0.1] - 2026-10-21

### 🩹 Maintenance & UI Polish

#### 📐 Standardized Layout & Uptime Bar Homologation
- **Homologated Grid Architecture**: Standardized column boundaries (`300px | 1fr | 500px`) across both Group Headers and child Endpoint Rows.
- **Sleek Uptime Bars**: Increased historical sample resolution to 36 slim, refined bars with proportional height (`22px`), soft rounded corners (`3.5px`), and consistent spacing (`3.5px`), replacing thick stretched blocks with an enterprise NOC appearance.
- **Strict Column Alignment**: Right panel now uses a dedicated multi-slot subgrid (`[Latency/Time] [Badges/Interval] [Status Badge] [Actions] [Chevron]`), ensuring buttons and badges across all rows line up in razor-sharp vertical guides without jitter or stagger.

#### 🔄 State Persistence & Tab Navigation Stability
- **Accordion Persistence**: Open group accordions are now tracked and persisted in `localStorage` (`uptimecore_expanded_groups`). Active groups remain open across background tab switching, browser memory discarding, or manual reloads.
- **Active Endpoint Persistence**: Expanded sensor SLA and latency charts survive tab switches and page refreshes.
- **Scroll Position Restoration**: Window scroll offset is seamlessly recorded and restored across silent SSE reconnects or tab reactivation.
- **Web SSH Session Guard**: Added browser `beforeunload` warning when active SSH sessions are connected, preventing accidental tab closure or background reloads from severing remote shell terminals.

## [v1.0.0] - 2026-10-19

### 🚀 General Availability (First Stable Release)
Foundational release of the enterprise network observability, real-time telemetry, live interactive diagnostic suite, and multi-tab remote administration terminal.

---

### ✨ Features Added

#### 🖥️ Enterprise Web SSH Terminal (SHELL SSH)
- **100% On-Premise Architecture**: Secure WebSocket tunnels connected directly to the local SSH daemon via Go backend (`golang.org/x/crypto/ssh`). Zero external cloud dependencies or telemetry leakage.
- **Ergonomic Multi-Tab Environment**: Manage multiple concurrent SSH sessions to firewalls, routers, switches, and Linux servers in isolated tabs.
- **Corporate Hardware Compatibility (Legacy & Modern)**: Extended cipher suites (AES-GCM, AES-CTR, ChaCha20), Key Exchange (KEX) algorithms (Diffie-Hellman Group 14/16/GEX, ECDH, Curve25519), and Host Key algorithms for enterprise equipment (Palo Alto PAN-OS, Cisco IOS/NX-OS, Fortinet FortiOS, MikroTik RouterOS, and Linux).
- **Interactive Legal Disclaimer & Consent Banner Flow**: Displays the legal acknowledgment prompt (`(yes/no)`) directly inside the terminal canvas with keystroke echo and Enter default.
- **Hybrid Authentication Engine**: Native RFC 4256 Keyboard-Interactive challenge handling with seamless password auto-fill and traditional password callback fallback.
- **Native Keyboard Shortcuts**:
  - `Ctrl + Shift + C`: Copy selected text to system clipboard.
  - `Ctrl + Shift + V`: Paste text into the interactive shell (with safe modal fallback if browser clipboard permissions are restricted).
  - `Ctrl + C`: Send native SIGINT interrupt signal (`\x03`) to the remote process without clearing selection.
- **Floating Context Menu**: Right-click menu for Copy, Paste, Send SIGINT, Clear Terminal, and Reconnect with instant backdrop click-to-dismiss.
- **1-Click Sensor Launch**: Direct connection shortcut pills for any active endpoint registered in the group.

#### 🧰 Live Interactive Diagnostic Suite
- **Paping (TCP Ping)**: Continuous TCP port availability testing with custom interval, timeout, test counts, real-time output stream, and min/avg/max latency summary.
- **Ping (ICMP)**: Native kernel-level ICMP ping probing via raw sockets (`NET_RAW`).
- **Traceroute**: Hop-by-hop network path tracing displaying intermediate router IPs and round-trip times.
- **HTTP & SSL Inspector**: Real-time response header validation and TLS/SSL certificate chain inspection with days-remaining expiration alerts.
- **DNS & Reverse PTR Resolution**: Forward record querying (A, AAAA, CNAME, MX, TXT) and reverse PTR verification.

#### 📊 Core Telemetry & Observability
- **Live Real-Time Streaming via SSE**: State changes and latency metrics pushed via Server-Sent Events with zero manual page refreshing or polling lag.
- **High-Concurrency Engine in Go**: Parallel goroutine execution with temporal jitter dispersion and anti-thundering-herd scheduling to prevent bandwidth saturation during mass probing.
- **Smart Group & Multi-Link Architecture**: Logical aggregation of multiple WAN/VPN links per branch with composite worst-case status calculation (`UP`, `DEGRADED`, `DOWN`).
- **TimescaleDB Time-Series Storage**: Optimized PostgreSQL hypertable storage for latency metrics across `90m`, `3h`, `6h`, `24h`, and `7d` intervals.
- **Full Deep Search**: Instant real-time filtering across Group Names, Endpoint Targets, Descriptions, Custom Tags, Ports, and exact IP addresses with auto-expanding accordions.
- **Visual Tag Organization**: Multi-color tagging system for categorizing infrastructure by location, environment, vendor, or criticality.

#### 🔔 Intelligent Alerting & Notifications
- **Telegram Bot Dispatcher**: Rich HTML formatted alerts with downtime duration, latency details, and multi-chat support.
- **Customizable SMTP / Email**: Dynamic subject templates (`Perdida de Telemetria: {group} - {monitor}`), customizable sender display name (`From:`), and RFC 2047 UTF-8 encoding support.
- **Anti-Flapping & Hysteresis Protection**: Configurable retry thresholds and latency degradation bounds prevent notification storms during intermittent packet loss.
- **Tier 2 Escalation**: Automatically alerts emergency contacts and secondary communication channels if downtime exceeds the configured grace period.
- **Synthesized Audio Alerts**: NOC acoustic notifications with browser auto-unlock and WAV audio fallback.

#### 💾 Operations & Deployment
- **CSV Backup & Migration**: Full export and import of all groups, monitors, and tags with schema validation and conflict resolution.
- **High-Contrast Dark & Light Themes**: Calibrated palettes for 24/7 NOC wall monitors and daylight operations.
- **Full Containerization**: Reproducible deployment in seconds using Docker Compose (TimescaleDB, Redis, Go Backend, React Frontend).

---

### 🐛 Bug Fixes in v1.0.0
- **SSH / Terminal**:
  - Fixed focus stealing when editing credentials (Host, User, Password) in the top bar.
  - Added transparent backdrop overlay to instantly dismiss the context menu on any outside click.
  - Resolved xterm.js lifecycle disposal issue under React 19 StrictMode preventing blank/black screen instances.
  - Switched tab switching isolation to visibility metrics preserving terminal rows and columns calculations.
- **Diagnostics**:
  - Prevented automatic execution of Paping upon opening the diagnostic modal; waits for explicit click.
- **NOC Filters & Views**:
  - Unified filter predicates across Normal, NOC Mosaico, and NOC Tarjetas views.

---

<a name="-español"></a>
## 🇪🇸 Español

## [v1.1.9] - 2026-12-08

### 🩹 Correcciones y Suite de Telemetría SNMP v3 / Multi-OID

#### 📡 Soporte Completo para SNMP v2c y SNMP v3 (USM)
- **Autenticación y Cifrado SNMP v3**: Se actualizó `CheckSNMP` en Go (`gosnmp`) para soportar `SNMP v3` manteniendo 100% compatibilidad con `v2c`, incluyendo niveles de seguridad (`noAuthNoPriv`, `authNoPriv`, `authPriv`), protocolos Auth (`MD5`, `SHA`, `SHA256`, `SHA512`), cifrado Priv (`DES`, `AES`, `AES192`, `AES256`) y `Context Name` opcional.
- **Migración Automática Retrocompatible**: Se incorporaron columnas opcionales SNMP v3 y `snmp_oids` (`JSONB`) en `monitors`, así como `metrics_json` (`JSONB`) en `monitor_history` mediante `AutoMigrate`.

#### 📊 Múltiples OIDs por Monitor y Gráfica de Valores Reales
- **Constructor Multi-OID y Preset FortiGate**: Permite consultar múltiples OIDs dentro de un mismo monitor SNMP (con etiqueta, unidad y umbral de alerta individual), incluyendo un botón rápido **`+ Preset FortiGate`** (`FORTINET-FORTIGATE-MIB`: `CPU %`, `RAM %`, `Sesiones`) y prueba de conexión en vivo con los valores extraídos de cada OID.
- **Gráfica Multi-Serie de Telemetría SNMP**: Se actualizó `LatencyChart.tsx` para abrir por defecto en modo **`Métricas SNMP`** mostrando las curvas de valores reales extraídos por OID con colores diferenciados, leyendas clicables para mostrar/ocultar series, agregación TimescaleDB `time_bucket_gapfill`, barra de valores en vivo en `MonitorCard.tsx` y conmutador rápido hacia `Latencia (ms)`.

## [v1.1.8] - 2026-11-24

### 🩹 Correcciones en Etiquetas de Grupos y Fecha en Notificaciones Flotantes

#### 🏷️ Etiquetas Dinámicas en 2 Renglones y Botón Interactivo `+N`
- **Aprovechamiento Total de Ancho en 2 Renglones**: Se sustituyó el límite fijo de 4 etiquetas en `MonitorCard.tsx` por `GroupTagList`, que aprovecha todo el ancho de la columna del nombre del grupo y distribuye automáticamente las etiquetas en hasta 2 renglones completos según su ancho real.
- **Despliegue Interactivo (`+N` / `− Menos`)**: Al superar 2 renglones aparece una píldora clicable `+N` (con tooltip de las etiquetas ocultas) que muestra todas las etiquetas en línea sin abrir ni cerrar el acordeón del grupo, junto con un botón `− Menos` para volver a contraerlas.

#### 🕒 Fecha y Hora en Notificaciones Flotantes
- **Timestamp con Fecha Localizada**: Se actualizó `ToastContainer.tsx` para mostrar fecha y hora completas (ej. `24 nov · 12:13:22 p.m.`) en las tarjetas de alertas flotantes, con tooltip incluyendo el año y un ancho optimizado (`385px`) para evitar cortes en títulos largos.

## [v1.1.7] - 2026-11-23

### 🩹 Correcciones y Pulido de Interfaz en Reportes SLA

#### 📊 Limpieza de Selectores y Etiquetas en Reportes SLA
- **Eliminación de Iconos Duplicados en Desplegables SLA**: Se retiraron los emojis redundantes prefijados en `SlaReportModal.tsx` para los selectores de Alcance (`Toda la Infraestructura`, `Por Grupo`, `Por Monitor Individual`) y Periodo (`30 días`, `7 días`, `24 horas`, `Mes en Curso`, `Mes Anterior`, `Hoy`, `Ayer`, `Personalizado`), ya que las traducciones i18n ya los incluían.
- **Eliminación de Doble Dos Puntos (`::`) en Etiquetas SLA**: Se corrigieron las etiquetas `Alcance::`, `Periodo::`, `Emisión::`, `Meta::` y las fichas de especificaciones técnicas del enlace en el reporte SLA para mostrar un único `:`.

## [v1.1.6] - 2026-11-13

### 🩹 Correcciones, Prevención de Error HTTP 431 y Persistencia de Sesiones

#### 🛡️ Ampliación de Cabeceras HTTP y Respaldo de Sesiones en PostgreSQL
- **Ampliación de Buffer HTTP en Go Fiber (`64 KB`)**: Se incrementaron `ReadBufferSize` y `WriteBufferSize` de `4 KB` (límite por defecto de `fasthttp`) a `64 KB` en el servidor backend, corrigiendo de raíz el bloqueo `Request Header Fields Too Large` (HTTP 431) al iniciar sesión o recuperar contraseña cuando el navegador envía cookies extensas del dominio o de SSO corporativo.
- **Aislamiento de Cookies en Peticiones API (`credentials: 'omit'`)**: Se configuró el interceptor global `fetch` del frontend para omitir el envío de cookies del navegador hacia `/api` y se añadió limpieza automática de la cabecera `cookie` en el proxy de Vite (`vite.config.ts`).
- **Ampliación de Cabeceras en Contenedor Frontend**: Se configuró `NODE_OPTIONS="--max-http-header-size=65536"` en `frontend/Dockerfile.dev` para soportar cabeceras de hasta `64 KB` en el servidor Node/Vite.
- **Persistencia Dual de Sesiones (Redis + PostgreSQL)**: Se incorporó la tabla `user_sessions` en PostgreSQL como respaldo automático de Redis. Si el contenedor de Redis se reinicia o purga memoria, `AuthGuard` y `SSHAuthGuard` recuperan la sesión desde PostgreSQL y rehidratan el caché de forma transparente sin expulsar al usuario.
- **Protección ante Cierres de Sesión Inesperados (`checkAuth`)**: Se ajustó `authStore.checkAuth()` para invalidar la sesión local únicamente cuando el backend responde explícitamente `401 Unauthorized`, evitando que errores transitorios de red o de cabeceras cierren la sesión activa.

## [v1.1.5] - 2026-11-04

### 🩹 Correcciones y Suite de Recuperación de Contraseña por Correo

#### 🔐 Restablecimiento de Contraseña Vía SMTP y Correo Opcional de Usuario
- **Flujo de Autoservicio «¿Olvidaste tu contraseña?»**: Se implementó una interfaz de recuperación de acceso en la pantalla de inicio de sesión que solicita el nombre de usuario y su correo verificado para generar una contraseña temporal aleatoria de 10 caracteres alfanuméricos enviada vía SMTP.
- **Campo Opcional de Correo en Cuentas de Usuario**: Se integró la columna `email` (`VARCHAR(255)`) en la tabla `users` con migración automática. Los administradores pueden asociar y modificar correos de recuperación tanto al dar de alta como al editar cuentas en Ajustes de Seguridad.
- **Verificación Previa de Entrega SMTP**: El correo de restablecimiento se envía de forma síncrona a través del canal SMTP configurado antes de persistir el hash `bcrypt` en base de datos; si la conexión SMTP falla, las credenciales previas del usuario se mantienen intactas evitando bloqueos accidentales.
- **Protección Anti-Enumeración y Tiempos Neutrales**: Se agregaron respuestas unificadas y retardos seguros para mitigar ataques de adivinación de usuarios o correos en la API pública.
- **Modal de Cambio de Contraseña en la Barra Superior**: Se añadió la opción «Cambiar Contraseña» en el menú del avatar de usuario en la barra superior disponible para todos los roles (`admin`, `helpdesk`, `viewer`), facilitando el cambio inmediato de la clave temporal por una personalizada.

## [v1.1.4] - 2026-11-04

### 🩹 Correcciones y Control de Purga / Reseteo de Historial de Telemetría

#### 🗄️ Depuración Configurable de Retención y Reseteo Instantáneo
- **Umbrales Dinámicos de Depuración**: Se refactorizó el endpoint `/api/system/retention/purge` en Go para aceptar un parámetro dinámico `days` (`7`, `15`, `30`, `90` días), permitiendo depurar muestras antiguas en bases de datos jóvenes sin requerir esperar a los 90 días.
- **Reseteo Seguro de Telemetría (`days: 0`)**: Se integró soporte para `TRUNCATE TABLE monitor_history` cuando se solicita vaciar el historial (`days <= 0`), restableciendo el contador a 0 y recuperando espacio en disco de forma instantánea sin tocar grupos, monitores, etiquetas ni usuarios.
- **Ventana Modal Interactiva de Depuración**: Se incorporó un modal en Ajustes de Seguridad que detalla la edad del historial, el volumen de muestras y permite elegir entre depurar por rangos (7d, 15d, 30d, 90d) o vaciar todo el historial.

## [v1.1.3] - 2026-11-04

### 🩹 Correcciones y Ergonomía del Panel Flotante de Alertas

#### 🎛️ Pila de Alertas con Scroll, Persistencia en Vivo y Temporizadores de Segundo Plano
- **Contenedor Flotante con Scroll Transparente**: Se implementó un límite de altura vertical con scrollbar ultra delgado y transparente para la pila de notificaciones, evitando que crezca indefinidamente hacia arriba y manteniendo visible el fondo del dashboard.
- **Geometría Fija de Tarjetas (`flexShrink: 0`)**: Se corrigió el aplastamiento vertical ocasionado por Flexbox al acumularse múltiples tarjetas; cada alerta mantiene ahora el 100% de su tamaño original, espaciado, texto de error e iconos legibles.
- **Píldora Flotante Minimizada con Métricas en Vivo**: Se añadió botón para minimizar a una píldora compacta que muestra la cantidad real de endpoints caídos (`🔴 X caídos`), actualizándose en tiempo real ante recuperaciones con indicador temporal (`+1 recup.`) y ocultándose automáticamente al restablecerse todo.
- **Temporizador de Auto-Cierre en Segundo Plano**: Se independizó la cuenta regresiva de 8s de las tarjetas verdes de recuperación hacia el store global (`toastStore`), asegurando que expiren en segundo plano aun con la barra minimizada, sin quedarse "pausadas" ni requerir abrir la vista.
- **Persistencia en Recarga (`localStorage`)**: Las alertas activas se conservan ante recargas con `F5` o cierres de pestaña para no perder el seguimiento operativo de caídas activas. La acción de "Limpiar todas" se respeta fielmente sin regenerar alertas fantasma.

## [v1.1.2] - 2026-10-30

### 🩹 Correcciones y Descarga Autenticada de Respaldos

#### 💾 Descarga Autenticada de Respaldo CSV y Codificación UTF-8
- **Exportación Segura con Token de Sesión**: Se rediseñó el botón "Exportar CSV" en Ajustes del Sistema para realizar una petición autenticada `fetch` inyectando automáticamente el token Bearer y generando la descarga directa en el navegador mediante Blob, resolviendo el error `{"error":"Authentication required"}` (401) que ocurría al abrir una pestaña sin cabeceras de autorización.
- **Compatibilidad con Microsoft Excel (BOM UTF-8)**: Se incorporó la marca de orden de bytes UTF-8 (`\xef\xbb\xbf`) y `charset=utf-8` en la respuesta de `/api/export` para garantizar que acentos, caracteres especiales y descripciones en español se visualicen correctamente en Excel.

## [v1.1.1] - 2026-10-27

### 🩹 Correcciones y Autenticación en Handshake WebSocket

#### 🔑 Corrección de Autenticación en Terminal WebSSH
- **Token de Sesión en Handshake WebSocket**: Se integró el envío del token de sesión activo mediante el parámetro `?token=` en la URL de conexión WebSocket (`/api/ssh/ws`). Corrige el rechazo `401 Unauthorized` originado tras la implementación de RBAC en la versión v1.1.0, restableciendo la conexión fluida e instantánea para usuarios `admin` y `helpdesk`.

## [v1.1.0] - 2026-10-25

### 🔐 Control de Acceso por Roles (RBAC), Olas Oceánicas ASCII y Motor de Retención

#### 👥 Control de Acceso Basado en Roles (RBAC) y Gestión de Usuarios
- **Jerarquía de Seguridad en 3 Niveles**:
  - `admin`: Control total del sistema, configuración global, grupos, sensores, webhooks, retención y administración de usuarios.
  - `helpdesk`: Capacidad operativa con acceso completo a la suite de diagnóstico en vivo (Paping, Ping, Traceroute, HTTP, DNS), Terminal Web SSH, alternancia de modo mantenimiento y pausas de monitores. Sin permisos de modificación estructural ni borrado de infraestructura o usuarios.
  - `viewer`: Modo observador de solo lectura para NOC y monitoreo general. Herramientas de diagnóstico, shell, pausas y edición quedan ocultas en la interfaz y bloqueadas con HTTP 403 en el backend.
- **Panel Integral de Gestión de Usuarios**: Nueva sección "Seguridad & Usuarios" en Ajustes que permite listar, crear, editar, eliminar y restablecer contraseñas de operadores.
- **Política de Claves y Cifrado Bcrypt**: Cifrado seguro de contraseñas mediante `bcrypt` y validación estricta de longitud mínima de 6 caracteres en frontend y backend.
- **Protección contra Auto-Bloqueo y Eliminación del Último Admin**: Candados en base de datos y backend que impiden eliminar o degradar al único administrador del sistema, y prohíben la auto-eliminación de la sesión activa.
- **Menú de Perfil y Cierre de Sesión en Navbar**: Menú desplegable con avatar, rol del usuario, acceso directo a seguridad y botón para cerrar sesión.
- **Persistencia 24/7 para Salas NOC**: Almacenamiento seguro del token de sesión en `localStorage` y Redis AOF, garantizando que los dashboards y pantallas de pared funcionen ininterrumpidamente sin desconexiones por inactividad.

#### 🌊 Pantalla de Login Interactiva con Olas ASCII en 3D
- **Simulación Física en Canvas**: Renderizado multi-sinusoidal en tiempo real con oleaje ambiental, choque de corrientes, valles marinos y paletas jerárquicas de caracteres ASCII para la espuma.
- **Interacción Cinética con el Cursor y Pantallas Táctiles**: Generación de ondas físicas y estelas expansivas (*ripples*) al deslizar el puntero o el dedo sobre la pantalla, con decaimiento físico de amplitud.
- **Diseño Cyber Glassmorphism**: Tarjeta de autenticación flotante con desenfoque de cristal (`backdrop-filter: blur(18px)`) sobre un fondo inmersivo `#070a14` con cielo nocturno y estrellas titilantes.

#### 🧹 Retención Automática de Historial a 90 Días
- **Limpieza Cíclica en TimescaleDB**: Goroutine en segundo plano que purga automáticamente cada 6 horas las muestras con más de 90 días de antigüedad, optimizando el consumo de disco y la velocidad de consultas.
- **Métricas y Purga Manual en Vivo**: Indicador del total de registros acumulados, fecha de la muestra más antigua y botón de purga forzada bajo demanda en Ajustes.

#### 📐 Rediseño Panorámico de Ajustes y Correcciones de UI
- **Dimensiones Ampliadas del Modal**: Expansión del diálogo de Ajustes de 800×600 a `min(1120px, 94vw)` × `min(780px, 90vh)` para una visualización cómoda y holgada.
- **Corrección de Barras de Uptime en Filas Colapsadas**: Se solucionó el fallo visual donde las filas compactas mostraban bloques vacíos; ahora renderizan de inmediato sus 36 pings de telemetría en vivo (`live_history`).
- **Blindaje del Botón "+ Agregar endpoint"**: Ocultamiento del botón de creación rápida de sensores para usuarios no administradores.

## [v1.0.5] - 2026-10-21

### 🩹 Mantenimiento, Ergonomía de Espaciado e Información del Sistema

#### 💬 Salto de Línea en Descripciones y Etiquetas Bajo Comentarios
- **Salto de Línea Natural en Descripciones**: Se habilitó el ajuste multilínea (`wordBreak: 'break-word'`, `whiteSpace: 'normal'`) en los comentarios y datos de contacto de grupos para que textos extensos se muestren íntegros sin puntos suspensivos (`...`).
- **Fila Dedicada de Etiquetas**: Se reubicaron las etiquetas en un tercer nivel debajo de los comentarios, dejando el 100% del ancho de la primera línea exclusivo para el nombre del grupo, evitando colisiones y truncado en nombres largos de sitios.

#### ⏱️ Limpieza de Latencia (Supresión de Horas Redundantes)
- **Eliminación de Ruido Visual en Latencia**: Se removieron los sellos de hora individuales bajo los milisegundos (`ms`) en cabeceras de grupos y filas de sensores, unificando la lectura del tiempo en el reloj principal de `● EN VIVO`.

#### ℹ️ Pestaña de Información del Sistema & Versión
- **Nueva Pestaña "Información" en Ajustes**: Incorporación de un panel técnico detallado con la versión del software, arquitectura (Go Fiber, TimescaleDB, Redis, React 19), capacidad operativa en tiempo real y enlaces al proyecto.
- **Insignias de Versión Visibles**: Integración de indicadores `v1.0.5` en la cabecera y barra lateral del modal de Ajustes.

## [v1.0.4] - 2026-10-21

### 🏢 Identidad de Entidad Corporativa y Visibilidad de Textos

#### 🏛️ Branding de Entidad en Navbar y Ajustes del Sistema
- **Nueva Pestaña "Entidad" en Ajustes**: Se incorporó una pestaña dedicada en el modal de Ajustes del Sistema para configurar el nombre y logotipo de la empresa u organización.
- **Subida de Archivos Directa y Soporte para URLs**: Permite vincular imágenes mediante URL o cargar archivos directamente desde el equipo local (PNG, SVG, JPG, WebP) con vista previa en tiempo real y botón para remover el logotipo.
- **Emblema Centrado en la Barra Superior**: Muestra el nombre y logotipo de la organización exactamente en el centro de la barra de navegación (`position: absolute; left: 50%; transform: translateX(-50%)`), sincronizándose al instante al guardar sin necesidad de recargar la página.

#### 📐 Espaciado Equilibrado y Eliminación de Textos Cortados
- **Columna de Identidad Calibrada (`350px`)**: Se amplió el ancho de la columna de nombres y descripciones de `280px` a `350px` con padding optimizado, eliminando el corte con tres puntos (`...`) en nombres largos de sitios y datos completos de contacto (`Nombre - correo@empresa.com teléfono`).
- **Cuadros de Estado Más Cercanos a la Izquierda**: Se redujo en ~100px el espacio vacío entre el texto descriptivo y las barras de estado (`UptimeBar`), logrando una disposición más compacta, profesional y ergonómica.
- **Tooltips Nativos de Texto Completo**: Se añadieron atributos `title` en todos los nombres de grupo, descripciones, monitores y destinos para facilitar la lectura inmediata al pasar el cursor.

## [v1.0.3] - 2026-10-21

### 📐 Arquitectura de Interfaz y Ergonomía NOC

#### 📊 Tarjeta Dedicada de Endpoints y Cuadrícula KPI Equilibrada
- **Nueva Tarjeta de Métricas para Endpoints**: Se incorporó una tarjeta dedicada para "Endpoints" en el bloque superior, mostrando el total de sensores monitoreados y su desglose operativo en vivo (`UP` vs `DOWN`).
- **Tarjetas de Estado Cuadradas y Proporcionadas**: Rediseño de las tarjetas a una altura equilibrada (72px), con encabezados en mayúsculas, insignias de icono con color de estado, cifras grandes en fuente JetBrains Mono y subtítulos contextuales en tiempo real.
- **Conteo Matemático Riguroso**: Validación y blindaje del algoritmo de conteo para garantizar que cada grupo pertenezca a su estado exclusivo sin duplicidades.

#### 🎛️ Barra de Controles Alineada a la Derecha y Telemetría Global
- **Centro de Controles Agrupado a la Derecha**: Reubicación de todas las herramientas de operación y filtros (`Expandir/Colapsar`, `Filtro de Estado`, `Caídos 1º`, `Bitácora`, `Consola de Diagnóstico`, `Modo NOC`, `Alerta Sonora`, `Sync` y `Nuevo Grupo`) en un bloque compacto a la derecha, dejando la barra de búsqueda con espacio despejado y limpio a la izquierda.
- **Botón Inteligente Único de Expandir/Colapsar**: Fusión de los dos botones anteriores en un solo botón toggle dinámico que alterna entre "Expandir todo" y "Colapsar todo", acompañado de un micro-contador con la cantidad de acordeones abiertos.
- **Reloj de Telemetría "EN VIVO" en la Barra Superior**: Traslado del indicador de conexión en tiempo real (`● EN VIVO`) al Navbar principal junto al engrane de ajustes, recuperando valioso espacio vertical en el tablero y manteniendo visible el pulso del sistema en cualquier sección.

## [v1.0.2] - 2026-10-21

### ⚡ Rendimiento y Ergonomía

#### 🎨 Cambio de Tema Instantáneo (Sin Congelamiento)
- **Técnica de Pausa de Transición CSS**: Se eliminó el retraso al alternar entre modo oscuro y claro generado por el cálculo simultáneo de transiciones sobre más de 5,000 nodos del DOM (barras de uptime, botones y tarjetas). Se aplica un bloqueo temporal de transición durante el repintado, permitiendo un cambio inmediato (0ms / 1 frame).
- **Transiciones Selectivas**: Se acotaron las transiciones globales a propiedades específicas (`color`, `background-color`, `border-color`) en lugar de `transition: all`, evitando recálculos pesados en masa.

#### 📂 Botones Globales "Expandir todos" y "Colapsar todos"
- **Control Masivo de Acordeones**: Incorporación de botones dedicados para "Expandir todos" y "Colapsar todos" ubicados estratégicamente justo debajo de la barra de búsqueda.
- **Contador Dinámico en Vivo**: Muestra en tiempo real la cantidad de grupos expandidos respecto al total visible (`X de Y expandidos`).
- **Persistencia Sincronizada**: Las acciones masivas de expansión y colapso se sincronizan automáticamente con `localStorage` preservando el estado de la vista al recargar o cambiar de pestaña.

#### 🏷️ Indicadores Visibles de Versión y Paleta Extendida de Etiquetas
- **Identificadores de Versión en Toda la App**: Incorporación de insignias discretas `v1.0.2` en la barra de navegación principal junto al logotipo, en la cabecera y barra lateral de "Ajustes del Sistema", y en el pie de página de estado.
- **Paleta de Colores Extendida y Selector con Pipeta**: Se amplió la paleta de creación de etiquetas de 8 a 24 colores empresariales distribuidos en todo el espectro visual (azules, cyanes, esmeraldas, ámbar, rosas, pizarras), complementada con un selector de rueda de color nativo (`Pipeta`) para seleccionar cualquier tono HEX personalizado.

## [v1.0.1] - 2026-10-21

### 🩹 Mantenimiento y Refinamiento de Interfaz

#### 📐 Homologación Visual de Cuadritos y Columnas
- **Estructura de Cuadrícula Homologada**: Estandarización de las columnas (`300px | 1fr | 500px`) tanto en la cabecera de grupos como en las filas de cada endpoint.
- **Barras de Uptime Más Esbeltas y Elegantes**: Aumento de la resolución de historial a 36 barras esbeltas y estilizadas con altura calibrada (`22px`), bordes redondeados suaves (`3.5px`) y separación uniforme (`3.5px`), reemplazando los bloques anchos por una estética profesional de grado NOC.
- **Alineación Vertical Perfecta**: El panel derecho ahora utiliza sub-columnas con anchos fijos dedicados (`[Latencia / Hora] [Badges / Intervalo] [Status Badge] [Botones de Acción] [Chevron]`), garantizando que todos los elementos se alineen en guías verticales perfectas sin desplazarse hacia los lados.

#### 🔄 Persistencia de Estado y Estabilidad al Cambiar de Pestaña
- **Persistencia de Acordeones**: Los grupos abiertos se guardan automáticamente en `localStorage` (`uptimecore_expanded_groups`). Los grupos permanecen abiertos incluso si cambias de pestaña, el navegador suspende la página o se recarga con F5.
- **Persistencia de Sensor Activo**: Los paneles de detalle y gráficas SLA de endpoints abiertos se conservan intactos.
- **Restauración de Posición de Scroll**: La altura de desplazamiento de la ventana se preserva en `sessionStorage` y se restaura sin saltos bruscos.
- **Protección de la Shell Web SSH**: Implementación del detector `beforeunload` para advertir al usuario si intenta cerrar o recargar la pestaña mientras hay sesiones SSH conectadas, protegiendo las terminales remotas activas.

## [v1.0.0] - 2026-10-19

### 🚀 Primera Versión Estable (General Availability)
Hito fundacional de la plataforma empresarial de observabilidad, telemetría de red, diagnóstico interactivo en vivo y terminal de administración remota.

---

### ✨ Nuevas Características

#### 🖥️ Terminal Web SSH Empresarial (SHELL SSH)
- **Arquitectura 100% On-Premise**: Túneles WebSocket seguros conectados directamente al demonio SSH local mediante el backend en Go (`golang.org/x/crypto/ssh`). Cero servicios externos o dependencia de nubes.
- **Entorno Multi-Pestaña**: Gestión simultánea de múltiples sesiones SSH concurrentes hacia routers, firewalls, conmutadores y servidores Linux.
- **Compatibilidad Corporativa (Legacy & Modern)**: Negociación ampliada de suites de cifrado (AES-GCM, AES-CTR, ChaCha20), algoritmos de intercambio de claves KEX (Diffie-Hellman Group 14/16/GEX, ECDH, Curve25519) y algoritmos de llave de host para equipos empresariales (Palo Alto PAN-OS, Cisco IOS/NX-OS, Fortinet, MikroTik y Linux).
- **Manejo Interactivo de Banners Legales**: Presentación del aviso de consentimiento (`(yes/no)`) directamente en el lienzo de la terminal con soporte de entrada interactiva y valor por defecto en Enter.
- **Autenticación Híbrida**: Soporte nativo para Keyboard-Interactive (RFC 4256) con relleno automático de contraseñas y fallback tradicional.
- **Atajos de Teclado Nativos**:
  - `Ctrl + Shift + C`: Copiar texto seleccionado al portapapeles del sistema.
  - `Ctrl + Shift + V`: Pegar texto en la shell interactiva con modal fallback de seguridad.
  - `Ctrl + C`: Envío nativo de la señal de interrupción SIGINT (`\x03`) hacia el proceso remoto.
- **Menú Contextual Flotante**: Clic derecho con opciones rápidas de copiar, pegar, interrumpir, limpiar pantalla y reconectar, con telón transparente de cierre instantáneo.
- **Lanzador Rápido de Sensores**: Conexión en 1 clic hacia cualquier IP o puerto de los sensores registrados en el grupo.

#### 🧰 Suite de Diagnóstico Interactivo en Vivo
- **Paping (TCP Ping)**: Pruebas continuas de conectividad a puertos TCP específicos con métricas en tiempo real de latencia mínima, promedio, máxima y porcentaje de pérdida.
- **Ping (ICMP)**: Sondeo ICMP nativo a nivel de kernel mediante sockets crudos (`NET_RAW`).
- **Traceroute**: Trazado salto a salto de la ruta de red con identificación de saltos intermedios y latencias RTT.
- **Analizador HTTP & SSL**: Inspección de códigos de estado, cabeceras de respuesta y tiempo de expiración de certificados TLS/SSL.
- **DNS & PTR Inverso**: Resolución de registros directos (A, AAAA, MX, CNAME, TXT) y verificación inversa de direcciones IP.

#### 📊 Telemetría y Observabilidad Central
- **Transmisión en Vivo por SSE (Server-Sent Events)**: Difusión de cambios de estado y latencias en tiempo real sin recargas manuales (`F5`) ni demoras de polling.
- **Motor Concurrente en Go**: Ejecución paralela basada en goroutines con dispersión de jitter temporal y control de avalanchas (*anti-thundering-herd*).
- **Arquitectura de Grupos Multienlace**: Agregación lógica de múltiples enlaces WAN/VPN por sucursal con cálculo de peor caso (`UP`, `DEGRADADO`, `DOWN`).
- **Series Temporales en TimescaleDB**: Almacenamiento optimizado en hipertablas para consultas de latencia e historial en rangos de `90m`, `3h`, `6h`, `24h` y `7d`.
- **Búsqueda Profunda Global**: Filtro en tiempo real por nombre de cliente, descripción, tags, puertos y direcciones IP exactas.
- **Sistema de Etiquetas Visuales**: Clasificación multidimensional por colores para identificar sedes, entornos y criticidad.

#### 🔔 Sistema Inteligente de Alertas y Notificaciones
- **Bot de Telegram**: Notificaciones enriquecidas en HTML con duración de la caída, latencias y soporte para múltiples chats.
- **Servicio SMTP / Email Personalizable**: Asuntos dinámicos basados en plantillas (`Perdida de Telemetria: {group} - {monitor}`), nombre de remitente configurable (`From:`) y codificación RFC 2047 UTF-8.
- **Protección Anti-Flapping e Histéresis**: Umbrales configurables de reintentos antes de disparar falsos positivos por microcortes.
- **Escalamiento Nivel 2**: Despacho automático a contactos de emergencia si la indisponibilidad excede el tiempo de gracia estipulado.
- **Alertas Sonoras Sintetizadas**: Notificaciones acústicas en cabina NOC con audio desbloqueado y fallback WAV.

#### 💾 Operaciones y Plataforma
- **Respaldo y Migración en CSV**: Exportación e importación completa de grupos, sensores y etiquetas con reporte de validación.
- **Modos Oscuro y Claro**: Paletas de alto contraste calibradas para pantallas de monitoreo 24/7 y estaciones de trabajo.
- **Contenedorización Completa**: Despliegue reproducible en segundos mediante Docker Compose (TimescaleDB, Redis, Go Backend, React Frontend).

---

### 🐛 Correcciones Incluidas en v1.0.0
- **SSH / Terminal**:
  - Corrección de robo de foco involuntario al editar los campos de Host, Usuario o Clave.
  - Corrección del menú contextual flotante para cerrarse inmediatamente ante cualquier clic normal en la pantalla.
  - Corrección del ciclo de vida xterm.js bajo React 19 StrictMode evitando instancias desechadas o pantallas negras.
  - Aislamiento de pestañas inactivas mediante visibilidad para preservar métricas reales de filas y columnas.
- **Diagnósticos**:
  - Corrección de ejecución automática no deseada de Paping al abrir la ventana modal.
- **Filtros y Vistas NOC**:
  - Unificación de predicados de filtrado entre vista Normal, Mosaico NOC y Tarjetas NOC.
