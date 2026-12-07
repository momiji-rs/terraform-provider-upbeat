resource "upbeat_notification_channel" "ops_webhook" {
  id           = "ops-webhook"
  name         = "Ops Webhook"
  enabled      = true
  channel_type = "webhook"
  url          = "https://hooks.example.com/upbeat"
  secret       = "replace-with-hmac-secret"
  events       = ["incident_opened", "incident_resolved", "cert_expiring"]
}
