resource "upbeat_monitor" "web" {
  id                  = "prod-web"
  name                = "Production Website"
  group               = "production"
  tags                = ["web", "public"]
  target_type         = "http"
  url                 = "https://example.com"
  expected_status_min = 200
  expected_status_max = 299
  body_contains       = "Example Domain"
  tls_warn_days       = 14
  interval_secs       = 30
  retry_interval_secs = 5
  timeout_ms          = 5000
  confirm_failures    = 2
}

resource "upbeat_monitor" "postgres" {
  id            = "postgres-primary"
  name          = "Primary PostgreSQL"
  group         = "infra"
  tags          = ["db"]
  target_type   = "tcp"
  host          = "127.0.0.1"
  port          = 5432
  interval_secs = 15
  paused        = true
}

resource "upbeat_monitor" "backup" {
  id               = "nightly-backup"
  name             = "Nightly Backup Cronjob"
  group            = "jobs"
  tags             = ["cron", "push"]
  target_type      = "push"
  push_token       = var.backup_push_token
  grace_secs       = 120
  interval_secs    = 86400
  confirm_failures = 1
}
