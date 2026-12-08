---
page_title: "upbeat Provider"
subcategory: ""
description: |-
  Manage monitors, notification channels, and inspect incidents in an upbeat uptime monitoring daemon.
---

# upbeat Provider

The `upbeat` provider allows you to declaratively manage HTTP(S)/TCP/Push uptime monitors, outbound notification channels (`webhook`, `telegram`, `discord`, `slack`), scheduled maintenance windows, and inspect incidents against an `upbeat` v0.5.0+ REST API server using Terraform or OpenTofu.

## Example Usage

```terraform
terraform {
  required_providers {
    upbeat = {
      source  = "momiji-rs/upbeat"
      version = "~> 0.2"
    }
  }
}

provider "upbeat" {
  endpoint  = "http://127.0.0.1:8080"
  api_token = var.upbeat_admin_token
}
```

## Schema

### Optional

- `endpoint` (String) Base URL of the `upbeat` HTTP API (e.g. `http://127.0.0.1:8080`). Can also be set via `UPBEAT_ENDPOINT`.
- `api_token` (String, Sensitive) Bearer API token (`admin` scope for writes, `read_only` for data sources). Can also be set via `UPBEAT_API_TOKEN`.
