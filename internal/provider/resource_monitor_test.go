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
		},
	})
}
