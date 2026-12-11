# The Container Apps environment the container apps of this repository run in,
# and the Log Analytics workspace their logs go to. Each app is made in its own
# root, such as infra/testudo-web, which looks the environment up by name.
# Neither costs anything by itself: the apps are paid for by the second while a
# replica runs, and the logs by the GB.

resource "azurerm_resource_group" "container_apps" {
  name     = "validation-tests-container-apps-rg"
  location = var.location
}

resource "azurerm_log_analytics_workspace" "container_apps" {
  name                = "validation-tests-apps-logs"
  resource_group_name = azurerm_resource_group.container_apps.name
  location            = azurerm_resource_group.container_apps.location
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_container_app_environment" "container_apps" {
  name                       = "validation-tests-apps"
  resource_group_name        = azurerm_resource_group.container_apps.name
  location                   = azurerm_resource_group.container_apps.location
  logs_destination           = "log-analytics"
  log_analytics_workspace_id = azurerm_log_analytics_workspace.container_apps.id

  # Azure gave the environment this profile when it was made, and keeps it,
  # since an environment with workload profiles can't be left with none.
  # Without it here, every plan tries to remove it.
  workload_profile {
    name                  = "Consumption"
    workload_profile_type = "Consumption"
  }
}
