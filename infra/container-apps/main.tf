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
}

# The deploy workflows move container apps to new images. Changing a container
# app needs join on its environment, which Contributor has. Each app's root lets
# the service principal change the app itself.
resource "azurerm_role_assignment" "deployer" {
  scope                = azurerm_container_app_environment.container_apps.id
  role_definition_name = "Contributor"
  principal_id         = var.deployer_object_id
  principal_type       = "ServicePrincipal"
}
