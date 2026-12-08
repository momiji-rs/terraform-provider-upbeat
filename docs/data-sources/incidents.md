---
page_title: "upbeat_incidents Data Source - upbeat"
subcategory: ""
description: |-
  Lists active or historical incidents from upbeat.
---

# upbeat_incidents (Data Source)

Lists active or historical incidents from `upbeat`.

## Example Usage

```terraform
data "upbeat_incidents" "active" {
  include_resolved = false
}
```

## Schema

### Optional

- `include_resolved` (Boolean) Include resolved incidents in addition to open/acknowledged ones (default `false`).

### Read-Only

- `incidents` (Attributes List) Matching incidents ordered newest-first, each containing `id`, `monitor_id`, `state`, `opened_at`, `resolved_at`, `failure_count`, `error_class`, `last_error`, `title`, and `severity`.
