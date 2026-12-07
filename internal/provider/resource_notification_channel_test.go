package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccNotificationChannelResource_Webhook(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_notification_channel" "wh" {
  id           = "ops-webhook"
  name         = "Ops Webhook"
  enabled      = true
  channel_type = "webhook"
  url          = "https://hooks.example.com/v1"
  secret       = "super-secret"
  headers      = { "X-Env" = "prod" }
  events       = ["incident_opened", "incident_resolved"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "id", "ops-webhook"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "name", "Ops Webhook"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "enabled", "true"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "channel_type", "webhook"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "headers.X-Env", "prod"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "events.#", "2"),
				),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_notification_channel" "wh" {
  id           = "ops-webhook"
  name         = "Ops Webhook Disabled"
  enabled      = false
  channel_type = "webhook"
  url          = "https://hooks.example.com/v2"
  secret       = "rotated-secret"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "name", "Ops Webhook Disabled"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "enabled", "false"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.wh", "url", "https://hooks.example.com/v2"),
				),
			},
			{
				ResourceName:      "upbeat_notification_channel.wh",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccNotificationChannelResource_ChatTransports(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_notification_channel" "slack" {
  id           = "ops-slack"
  channel_type = "slack"
  webhook_url  = "https://hooks.slack.com/services/T0/B0/XX"
}

resource "upbeat_notification_channel" "discord" {
  id           = "ops-discord"
  channel_type = "discord"
  webhook_url  = "https://discord.com/api/webhooks/123/abc"
}

resource "upbeat_notification_channel" "tg" {
  id           = "ops-tg"
  channel_type = "telegram"
  bot_token    = "123:abc"
  chat_id      = "-100999"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_notification_channel.slack", "name", "ops-slack"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.slack", "channel_type", "slack"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.discord", "channel_type", "discord"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.tg", "channel_type", "telegram"),
					resource.TestCheckResourceAttr("upbeat_notification_channel.tg", "chat_id", "-100999"),
				),
			},
		},
	})
}

func TestAccNotificationChannelResource_ValidationErrors(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_notification_channel" "bad_wh" {
  id           = "bad-wh"
  channel_type = "webhook"
}
`,
				ExpectError: regexp.MustCompile(`Missing Webhook URL`),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_notification_channel" "bad_tg" {
  id           = "bad-tg"
  channel_type = "telegram"
  bot_token    = "123:abc"
}
`,
				ExpectError: regexp.MustCompile(`Missing Telegram Chat ID`),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_notification_channel" "bad_slack" {
  id           = "bad-slack"
  channel_type = "slack"
}
`,
				ExpectError: regexp.MustCompile(`Missing Incoming Webhook URL`),
			},
		},
	})
}
