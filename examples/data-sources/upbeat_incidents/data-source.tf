data "upbeat_incidents" "active" {
  include_resolved = false
}

output "active_incidents" {
  value = data.upbeat_incidents.active.incidents
}
