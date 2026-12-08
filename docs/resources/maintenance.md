---
page_title: "upbeat_maintenance Resource - upbeat"
subcategory: ""
description: |-
  Manages a public status page scheduled maintenance window in upbeat (v0.5.0+).
---

# upbeat_maintenance (Resource)

Manages a public status page scheduled maintenance window in `upbeat` (v0.5.0+).

## Example Usage

```terraform
resource "upbeat_maintenance" "db_upgrade" {
  id                = "MAINT-2026-18"
  title             = "PostgreSQL 17 Minor Upgrade"
  description       = "Brief read-only pause (<15s) during primary failover."
  status            = "scheduled"
  affected_monitors = ["prod-web", "api-health"]
  scheduled_start   = "2026-12-10T04:00:00Z"
  scheduled_end     = "2026-12-10T05:30:00Z"
}
```

## Schema

### Required

- `id` (String) Stable unique identifier for the maintenance window. Changing this forces replacement.
- `title` (String) Short headline displayed on the public status page.
- `scheduled_start` (String) UTC RFC3339 start timestamp.
- `scheduled_end` (String) UTC RFC3339 end timestamp (must be strictly after `scheduled_start`).

### Optional

- `description` (String) Detailed maintenance notes and customer impact summary (default `""`).
- `status` (String) Lifecycle status: `scheduled`, `in_progress`, `completed`, or `cancelled` (default `"scheduled"`).
- `affected_monitors` (Set of String) Monitor IDs affected by this maintenance window.

### Read-Only

- `created_at` (String) Server-assigned creation timestamp (RFC3339).
- `updated_at` (String) Server-assigned last update timestamp (RFC3339).

## Import

```shell
tofu import upbeat_maintenance.db_upgrade MAINT-2026-18
```
