---
page_title: "upbeat_monitor Data Source - upbeat"
subcategory: ""
description: |-
  Fetches an existing monitor configuration from upbeat by ID.
---

# upbeat_monitor (Data Source)

Fetches an existing monitor configuration from `upbeat` by ID.

## Example Usage

```terraform
data "upbeat_monitor" "web" {
  id = "prod-web"
}
```

## Schema

### Required

- `id` (String) Monitor identifier to fetch.

### Read-Only

All monitor attributes (`name`, `group`, `tags`, `target_type`, `url`, `method`, `headers`, `body`, `expected_status_min`, `expected_status_max`, `follow_redirects`, `body_contains`, `body_not_contains`, `tls_warn_days`, `host`, `port`, `push_token`, `grace_secs`, `interval_secs`, `retry_interval_secs`, `timeout_ms`, `degraded_latency_ms`, `confirm_failures`, `confirm_recoveries`, `paused`).
