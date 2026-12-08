resource "upbeat_maintenance" "db_upgrade" {
  id                = "MAINT-2026-18"
  title             = "PostgreSQL 17 Minor Upgrade"
  description       = "Brief read-only pause (<15s) during primary failover."
  status            = "scheduled"
  affected_monitors = [upbeat_monitor.web.id]
  scheduled_start   = "2026-12-10T04:00:00Z"
  scheduled_end     = "2026-12-10T05:30:00Z"
}
