# The report server, helpers/playwright-report-server, serves the files of the
# reports from the blob container playwright-artifacts. Each environment of the
# Static Web App, production and the preview environments, passes /api/* on to
# a report server of its own: an environment links one backend, and a
# container app can be linked to only one place. They run in the Container Apps
# environment the container apps of this repository share, made in
# infra/container-apps, and scale to zero, so they cost nothing while nobody
# opens a report.
#
# A preview environment is made by the first swa deploy --env to it from
# run-playwright-tests.sh, so it must exist before this is applied.

locals {
  report_servers = merge(
    { production = "playwright-report-server" },
    { for env in var.preview_environments : env => "playwright-report-server-${env}" },
  )
}

module "report_server" {
  source   = "../modules/container-app"
  for_each = local.report_servers

  name                = each.value
  resource_group_name = azurerm_resource_group.playwright.name
  location            = azurerm_resource_group.playwright.location

  container_registry_name                = var.container_registry_name
  container_registry_resource_group_name = var.container_registry_resource_group_name
  image                                  = "playwright-report-server"

  env = {
    AZURE_STORAGE_ACCOUNT   = azurerm_storage_account.playwright_reports.name
    AZURE_STORAGE_CONTAINER = azurerm_storage_container.playwright_artifacts.name
  }
  secrets    = { "storage-key" = azurerm_storage_account.playwright_reports.primary_access_key }
  secret_env = { AZURE_STORAGE_KEY = "storage-key" }

  static_web_app = {
    id          = azurerm_static_web_app.playwrightreports.id
    environment = each.key == "production" ? null : each.key
  }
}
