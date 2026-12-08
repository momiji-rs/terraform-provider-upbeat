# Terraform & OpenTofu Provider for `upbeat`

[![OpenTofu Registry](https://img.shields.io/badge/OpenTofu_Registry-momiji--rs%2Fupbeat-FFDA18?logo=opentofu&logoColor=000)](https://search.opentofu.org/provider/momiji-rs/upbeat/latest)
[![GitHub Release](https://img.shields.io/github/v/release/momiji-rs/terraform-provider-upbeat)](https://github.com/momiji-rs/terraform-provider-upbeat/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/momiji-rs/terraform-provider-upbeat)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official Terraform and OpenTofu provider for [`upbeat`](https://github.com/momiji-rs/upbeat) (`v0.3.0+` / `v0.5.0+`), built with `terraform-plugin-framework` (Protocol v6).

## Usage (OpenTofu & Terraform)

```hcl
terraform {
  required_providers {
    upbeat = {
      source  = "momiji-rs/upbeat"
      version = "~> 0.2"
    }
  }
}

provider "upbeat" {
  # Or set UPBEAT_ENDPOINT / UPBEAT_API_TOKEN environment variables
  endpoint  = "http://127.0.0.1:8080"
  api_token = var.upbeat_admin_token
}

resource "upbeat_monitor" "web" {
  id                  = "prod-web"
  name                = "Production Website"
  group               = "production"
  tags                = ["web", "public"]
  target_type         = "http"
  url                 = "https://example.com"
  body_contains       = "Example Domain"
  tls_warn_days       = 14
  interval_secs       = 30
  retry_interval_secs = 5
  confirm_failures    = 2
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

resource "upbeat_notification_channel" "ops" {
  id           = "ops-webhook"
  channel_type = "webhook"
  url          = "https://hooks.example.com/upbeat"
  secret       = var.webhook_secret
}

resource "upbeat_maintenance" "db_upgrade" {
  id                = "MAINT-2026-18"
  title             = "PostgreSQL 17 Minor Upgrade"
  description       = "Brief read-only pause during failover."
  status            = "scheduled"
  affected_monitors = [upbeat_monitor.web.id]
  scheduled_start   = "2026-12-10T04:00:00Z"
  scheduled_end     = "2026-12-10T05:30:00Z"
}
```

See [docs/](docs/) and [examples/](examples/) for full resource and data source documentation.

## Development & Testing

```bash
go build ./...
go vet ./...
TF_ACC=1 go test -v -race -cover ./...
```

### Local Override with OpenTofu / Terraform

Build the provider and configure `~/.terraformrc` (or `~/.tofurc`):

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/momiji-rs/upbeat" = "/path/to/terraform-provider-upbeat"
    "registry.opentofu.org/momiji-rs/upbeat" = "/path/to/terraform-provider-upbeat"
  }
  direct {}
}
```

## Publishing to Terraform Registry & OpenTofu Registry

1. Generate a GPG signing key and add `GPG_PRIVATE_KEY` (ASCII-armored private key) + `PASSPHRASE` as GitHub repository secrets in `momiji-rs/terraform-provider-upbeat`.
2. Push a semantic version tag (`git tag v0.1.0 && git push origin v0.1.0`); `.github/workflows/release.yml` builds multi-platform artifacts, checksums, and `.sig` via GoReleaser v2.
3. **Terraform Registry**: Sign in at `registry.terraform.io` with GitHub and click **Publish → Provider** for `momiji-rs/terraform-provider-upbeat`.
4. **OpenTofu Registry**: Open a PR in `opentofu/registry` adding `providers/m/momiji-rs/upbeat.json` (plus your GPG public key), after which releases sync automatically from `v*` tags.

## License

[MIT](LICENSE)
