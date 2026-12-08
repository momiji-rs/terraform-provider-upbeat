---
page_title: "upbeat_maintenances Data Source - upbeat"
subcategory: ""
description: |-
  Lists scheduled maintenance windows from upbeat (v0.5.0+).
---

# upbeat_maintenances (Data Source)

Lists scheduled and historical maintenance windows from `upbeat` (v0.5.0+).

## Example Usage

```terraform
data "upbeat_maintenances" "all" {}
```

## Schema

### Read-Only

- `maintenances` (Attributes List) Maintenance windows, each containing `id`, `title`, `description`, `status`, `affected_monitors`, `scheduled_start`, `scheduled_end`, `created_at`, and `updated_at`.
