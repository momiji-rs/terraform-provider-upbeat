package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMaintenanceResource_CRUDDriftAndImport(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_maintenance" "db_upgrade" {
  id                = "MAINT-2026-18"
  title             = "PostgreSQL 17 Minor Upgrade"
  description       = "Brief read-only pause during failover."
  status            = "scheduled"
  affected_monitors = ["prod-web", "api-health"]
  scheduled_start   = "2026-12-10T04:00:00Z"
  scheduled_end     = "2026-12-10T05:30:00Z"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_maintenance.db_upgrade", "id", "MAINT-2026-18"),
					resource.TestCheckResourceAttr("upbeat_maintenance.db_upgrade", "title", "PostgreSQL 17 Minor Upgrade"),
					resource.TestCheckResourceAttr("upbeat_maintenance.db_upgrade", "status", "scheduled"),
					resource.TestCheckResourceAttr("upbeat_maintenance.db_upgrade", "affected_monitors.#", "2"),
					resource.TestCheckResourceAttrSet("upbeat_maintenance.db_upgrade", "created_at"),
				),
			},
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_maintenance" "db_upgrade" {
  id                = "MAINT-2026-18"
  title             = "PostgreSQL 17 Minor Upgrade (Completed)"
  description       = "Zero customer downtime."
  status            = "completed"
  affected_monitors = ["prod-web"]
  scheduled_start   = "2026-12-10T04:00:00Z"
  scheduled_end     = "2026-12-10T05:00:00Z"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_maintenance.db_upgrade", "status", "completed"),
					resource.TestCheckResourceAttr("upbeat_maintenance.db_upgrade", "affected_monitors.#", "1"),
				),
			},
			// External deletion triggers recreation
			{
				PreConfig: func() {
					srv.DeleteMaintenanceExternal("MAINT-2026-18")
				},
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_maintenance" "db_upgrade" {
  id                = "MAINT-2026-18"
  title             = "PostgreSQL 17 Minor Upgrade (Completed)"
  description       = "Zero customer downtime."
  status            = "completed"
  affected_monitors = ["prod-web"]
  scheduled_start   = "2026-12-10T04:00:00Z"
  scheduled_end     = "2026-12-10T05:00:00Z"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("upbeat_maintenance.db_upgrade", "id", "MAINT-2026-18"),
				),
			},
			{
				ResourceName:      "upbeat_maintenance.db_upgrade",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccMaintenanceResource_ValidationErrors(t *testing.T) {
	srv := startMockUpbeatServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfigBlock(srv.URL()) + `
resource "upbeat_maintenance" "invalid" {
  id              = "bad-window"
  title           = "Bad Window"
  scheduled_start = "2026-12-10T05:00:00Z"
  scheduled_end   = "2026-12-10T04:00:00Z"
}
`,
				ExpectError: regexp.MustCompile(`Invalid Maintenance Window`),
			},
		},
	})
}
