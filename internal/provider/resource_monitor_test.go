package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMonitorResource_HTTP(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "web" {
  id                  = "prod-web"
  name                = "Production Web"
  group               = "production"
  tags                = ["public", "web"]
  target_type         = "http"
  url                 = "https://example.com/health"
  method              = "GET"
  headers             = { "X-Probe" = "upbeat" }
  expected_status_min = 200
  expected_status_max = 299
  follow_redirects    = true
  body_contains       = "ok"
  tls_warn_days       = 14
  interval_secs       = 30
  retry_interval_secs = 5
  timeout_ms          = 3000
  degraded_latency_ms = 800
  confirm_failures    = 2
  confirm_recoveries  = 1
  paused              = false
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_monitor.web", "id", "prod-web"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "name", "Production Web"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "group", "production"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "tags.#", "2"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "headers.X-Probe", "upbeat"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "tls_warn_days", "14"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "paused", "false"),
				),
			},
			// Update attributes in-place
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "web" {
  id                  = "prod-web"
  name                = "Production Web v2"
  group               = "production"
  tags                = ["web"]
  target_type         = "http"
  url                 = "https://example.com/healthz"
  method              = "HEAD"
  expected_status_min = 200
  expected_status_max = 204
  interval_secs       = 15
  paused              = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_monitor.web", "name", "Production Web v2"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "method", "HEAD"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "expected_status_max", "204"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "interval_secs", "15"),
					resource.TestCheckResourceAttr("upbeat_monitor.web", "paused", "true"),
				),
			},
			// ImportState verification
			{
				ResourceName:      "upbeat_monitor.web",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccMonitorResource_TCPAndDriftRecovery(t *testing.T) {
	srv := startMockUpbeatServer(t)

	cfg := func(port int) string {
		return providerConfigBlock(srv.URL()) + fmt.Sprintf(`
resource "upbeat_monitor" "db" {
  id            = "db-tcp"
  target_type   = "tcp"
  host          = "127.0.0.1"
  port          = %d
  interval_secs = 15
}
`, port)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg(5432),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_monitor.db", "id", "db-tcp"),
					resource.TestCheckResourceAttr("upbeat_monitor.db", "name", "db-tcp"),
					resource.TestCheckResourceAttr("upbeat_monitor.db", "target_type", "tcp"),
					resource.TestCheckResourceAttr("upbeat_monitor.db", "host", "127.0.0.1"),
					resource.TestCheckResourceAttr("upbeat_monitor.db", "port", "5432"),
				),
			},
			// Simulate external deletion and verify Terraform detects drift and recreates it
			{
				PreConfig: func() {
					srv.DeleteMonitorExternal("db-tcp")
				},
				Config: cfg(5432),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_monitor.db", "id", "db-tcp"),
					resource.TestCheckResourceAttr("upbeat_monitor.db", "port", "5432"),
				),
			},
		},
	})
}

func TestAccMonitorResource_ValidationErrors(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "bad_http" {
  id          = "bad"
  target_type = "http"
}
`,
				ExpectError: regexp.MustCompile(`Missing HTTP URL`),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "bad_tcp" {
  id          = "bad-tcp"
  target_type = "tcp"
  host        = "127.0.0.1"
}
`,
				ExpectError: regexp.MustCompile(`Missing TCP Port`),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "bad_push" {
  id          = "bad-push"
  target_type = "push"
}
`,
				ExpectError: regexp.MustCompile(`Missing Push Token`),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "bad_push_url" {
  id          = "bad-push-url"
  target_type = "push"
  push_token  = "tok-123"
  url         = "https://example.com"
}
`,
				ExpectError: regexp.MustCompile(`Conflicting HTTP Attribute`),
			},
		},
	})
}

func TestAccMonitorResource_PushLifecycleAndImport(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "backup" {
  id               = "nightly-backup"
  name             = "Nightly Backup"
  group            = "jobs"
  tags             = ["cron", "push"]
  target_type      = "push"
  push_token       = "cron-secret-v1"
  grace_secs       = 120
  interval_secs    = 86400
  confirm_failures = 1
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_monitor.backup", "id", "nightly-backup"),
					resource.TestCheckResourceAttr("upbeat_monitor.backup", "target_type", "push"),
					resource.TestCheckResourceAttr("upbeat_monitor.backup", "push_token", "cron-secret-v1"),
					resource.TestCheckResourceAttr("upbeat_monitor.backup", "grace_secs", "120"),
				),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "backup" {
  id               = "nightly-backup"
  name             = "Nightly Backup"
  group            = "jobs"
  tags             = ["cron", "push"]
  target_type      = "push"
  push_token       = "cron-secret-v2"
  grace_secs       = 180
  interval_secs    = 86400
  confirm_failures = 1
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_monitor.backup", "push_token", "cron-secret-v2"),
					resource.TestCheckResourceAttr("upbeat_monitor.backup", "grace_secs", "180"),
				),
			},
			{
				ResourceName:      "upbeat_monitor.backup",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
