output "container_app_environment_name" {
  value = azurerm_container_app_environment.container_apps.name
}

output "container_app_environment_resource_group_name" {
  value = azurerm_resource_group.container_apps.name
}

output "log_analytics_workspace_name" {
  value = azurerm_log_analytics_workspace.container_apps.name
}

output "default_domain" {
  value = azurerm_container_app_environment.container_apps.default_domain
}
