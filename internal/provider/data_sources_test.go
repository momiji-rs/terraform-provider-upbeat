package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

func TestAccDataSources_MonitorAndIncidents(t *testing.T) {
	srv := startMockUpbeatServer(t)
	resolvedAt := "2026-12-07T01:00:00Z"
	errClass := "http_status"
	lastErr := "503 Service Unavailable"

	srv.SetIncidents([]client.Incident{
		{
			ID:           2,
			MonitorID:    "ds-web",
			State:        "open",
			OpenedAt:     "2026-12-07T02:00:00Z",
			FailureCount: 2,
			ErrorClass:   &errClass,
			LastError:    &lastErr,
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

data "upbeat_monitor" "fetched" {
  id = upbeat_monitor.target.id
}

data "upbeat_incidents" "open_only" {
  include_resolved = false
}

data "upbeat_incidents" "all" {
  include_resolved = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.upbeat_monitor.fetched", "name", "Data Source Web"),
					resource.TestCheckResourceAttr("data.upbeat_monitor.fetched", "url", "https://example.com"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.open_only", "incidents.#", "1"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.open_only", "incidents.0.state", "open"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.all", "incidents.#", "2"),
					resource.TestCheckResourceAttr("data.upbeat_incidents.all", "incidents.1.state", "resolved"),
				),
			},
		},
	})
}
