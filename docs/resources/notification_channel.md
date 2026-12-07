---
page_title: "upbeat_notification_channel Resource - upbeat"
subcategory: ""
description: |-
  Manages an outbound notification channel in upbeat.
---

# upbeat_notification_channel (Resource)

Manages an outbound notification channel (`webhook`, `telegram`, `discord`, or `slack`) in `upbeat`.

## Example Usage

```terraform
resource "upbeat_notification_channel" "ops_webhook" {
  id           = "ops-webhook"
  name         = "Ops Webhook"
  enabled      = true
  channel_type = "webhook"
  url          = "https://hooks.example.com/upbeat"
  secret       = var.webhook_hmac_secret
  events       = ["incident_opened", "incident_resolved", "cert_expiring"]
}
```

## Schema

### Required

- `channel_type` (String) Channel transport type: `webhook`, `telegram`, `discord`, or `slack`.
- `id` (String) Stable unique identifier for the notification channel. Changing this forces replacement.

### Optional

- `bot_token` (String, Sensitive) Telegram bot token (required when `channel_type = "telegram"`).
- `chat_id` (String) Telegram chat or channel ID (required when `channel_type = "telegram"`).
- `enabled` (Boolean) Whether notifications are actively dispatched (default `true`).
- `events` (Set of String) Subscribed event kinds (default `["cert_expiring", "connectivity_guard_tripped", "incident_opened", "incident_resolved"]`).
- `headers` (Map of String) Custom HTTP headers for `webhook` channels.
- `name` (String) Human-readable channel name (defaults to `id`).
- `secret` (String, Sensitive) Optional HMAC-SHA256 signing secret for `webhook` channels.
- `url` (String) Destination HTTP(S) URL (required when `channel_type = "webhook"`).
- `webhook_url` (String, Sensitive) Incoming webhook URL (required when `channel_type` is `discord` or `slack`).

## Import

```shell
terraform import upbeat_notification_channel.ops_webhook ops-webhook
```
