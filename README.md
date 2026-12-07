# Terraform & OpenTofu Provider for `upbeat`

Official Terraform and OpenTofu provider for [`upbeat`](https://github.com/momiji-rs/upbeat) (v0.3.0+), built with `terraform-plugin-framework` (Protocol v6).

## Usage (Terraform & OpenTofu)

```hcl
terraform {
  required_providers {
    upbeat = {
      source  = "momiji-rs/upbeat"
      version = "~> 0.1"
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

resource "upbeat_notification_channel" "ops" {
  id           = "ops-webhook"
  channel_type = "webhook"
  url          = "https://hooks.example.com/upbeat"
  secret       = var.webhook_secret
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
