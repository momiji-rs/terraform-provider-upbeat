---
page_title: "upbeat_monitor Resource - upbeat"
subcategory: ""
description: |-
  Manages an HTTP(S), TCP, or passive Push uptime monitor in upbeat.
---

# upbeat_monitor (Resource)

Manages an HTTP(S), TCP, or passive Push heartbeat monitor in `upbeat`.

## Example Usage

```terraform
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
  degraded_latency_ms = 1200
  confirm_failures    = 2
  confirm_recoveries  = 1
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
```

## Schema

### Required

- `id` (String) Stable unique monitor identifier. Changing this forces replacement.
- `target_type` (String) Probe type: `http`, `tcp`, or `push`.

### Optional

- `body` (String) Optional HTTP request body.
- `body_contains` (String) Substring that must appear in the HTTP response body.
- `body_not_contains` (String) Substring that must NOT appear in the HTTP response body.
- `confirm_failures` (Number) Consecutive failures required before opening an incident (default `2`).
- `confirm_recoveries` (Number) Consecutive healthy checks required to resolve an active incident (default `1`).
- `degraded_latency_ms` (Number) Latency threshold in ms above which passing probes are marked `degraded`.
- `expected_status_max` (Number) Maximum acceptable HTTP status code (default `299`).
- `expected_status_min` (Number) Minimum acceptable HTTP status code (default `200`).
- `follow_redirects` (Boolean) Whether HTTP probes follow 3xx redirects (default `true`).
- `grace_secs` (Number) Extra grace seconds beyond `interval_secs` before marking a `push` monitor overdue (default `60`).
- `group` (String) Optional logical group name.
- `headers` (Map of String) Custom HTTP request headers.
- `host` (String) TCP target hostname or IP (required when `target_type = "tcp"`).
- `interval_secs` (Number) Normal probe interval in seconds (default `30`).
- `method` (String) HTTP method: `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, or `PATCH` (default `"GET"`).
- `name` (String) Human-readable monitor name (defaults to `id`).
- `paused` (Boolean) Pause scheduling for this monitor (default `false`).
- `port` (Number) TCP target port (required when `target_type = "tcp"`).
- `push_token` (String, Sensitive) Secret push token identifying a passive heartbeat monitor (required when `target_type = "push"`).
- `retry_interval_secs` (Number) Shorter retry interval in seconds while confirming failures.
- `tags` (Set of String) Tags attached to the monitor.
- `timeout_ms` (Number) Probe timeout in milliseconds (default `5000`).
- `tls_warn_days` (Number) Remaining TLS certificate days threshold to emit `cert_expiring` events.
- `url` (String) Target HTTP(S) URL (required when `target_type = "http"`).

## Import

```shell
terraform import upbeat_monitor.web prod-web
```
