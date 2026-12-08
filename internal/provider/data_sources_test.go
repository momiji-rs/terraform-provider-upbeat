package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

func TestAccDataSources_MonitorIncidentsAndMaintenances(t *testing.T) {
	srv := startMockUpbeatServer(t)
	resolvedAt := "2026-12-07T01:00:00Z"
	errClass := "http_status"
	lastErr := "503 Service Unavailable"
	incTitle := "API Gateway Degradation"
	incSev := "major"

	srv.SetIncidents([]client.Incident{
		{
			ID:           2,
			MonitorID:    "ds-web",
			State:        "open",
			OpenedAt:     "2026-12-07T02:00:00Z",
			FailureCount: 2,
			ErrorClass:   &errClass,
			LastError:    &lastErr,
			Title:        &incTitle,
			Severity:     &incSev,
		},
		{
			ID:           1,
			MonitorID:    "ds-web",
			State:        "resolved",
			OpenedAt:     "2026-12-07T00:00:00Z",
			ResolvedAt:   &resolvedAt,
			FailureCount: 1,
		},
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_monitor" "target" {
  id          = "ds-web"
  name        = "Data Source Web"
  target_type = "http"
  url         = "https://example.com"
}

resource "upbeat_monitor" "cron" {
  id          = "ds-cron"
  name        = "Data Source Push"
  target_type = "push"
  push_token  = "ds-cron-tok"
  grace_secs  = 90
}

resource "upbeat_maintenance" "win" {
  id              = "MAINT-DS-1"
  title           = "Edge Drill"
  scheduled_start = "2026-12-11T01:00:00Z"
  scheduled_end   = "2026-12-11T02:00:00Z"
}

data "upbeat_monitor" "fetched" {
  id = upbeat_monitor.target.id
}

data "upbeat_monitor" "fetched_push" {
  id = upbeat_monitor.cron.id
}

data "upbeat_incidents" "open_only" {
  include_resolved = false
}

data "upbeat_incidents" "all" {
  include_resolved = true
}

data "upbeat_maintenances" "list" {
  depends_on = [upbeat_maintenance.win]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.upbeat_monitor.fetched", "name", "Data Source Web"),
					resource.TestCheckResourceAttr("data.upbeat_monitor.fetched", "url", "https://example.com"),
					resource.TestCheckResourceAttr("data.upbeat_monitor.fetched_push", "target_type", "push"),
					resource.TestCheckResourceAttr("data.upbeat_monitor.fetched_push", "grace_secs", "90"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.open_only", "incidents.#", "1"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.open_only", "incidents.0.state", "open"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.open_only", "incidents.0.title", "API Gateway Degradation"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.open_only", "incidents.0.severity", "major"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.all", "incidents.#", "2"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.all", "incidents.1.state", "resolved"),
					resource.TestCheckResourceAttr("data.upbeat_maintenances.list", "maintenances.#", "1"),
					resource.TestCheckResourceAttr("data.upbeat_maintenances.list", "maintenances.0.id", "MAINT-DS-1"),
				),
			},
		},
	})
}
