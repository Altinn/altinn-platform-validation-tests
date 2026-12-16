# The Playwright reports, as the Static Web App playwright-reports with Entra
# sign-in, made with the Static Web App module. The Playwright runner uploads a
# report from prod to production, and one from another environment to the
# preview environment of that name.
#
# Each environment has a report server behind /api, as a container app, which
# serves the files of the reports from the blob container playwright-artifacts:
# helpers/playwright-report-server. They scale to zero, so they cost nothing
# while nobody opens a report.
module "reports" {
  source = "../modules/static-web-app"

  name                    = "playwright-reports"
  resource_group_name     = azurerm_resource_group.playwright_reports.name
  location                = azurerm_resource_group.playwright_reports.location
  static_web_app_location = var.static_web_app_location
  preview_environments    = var.preview_environments

  # Sign-in for every environment, /api included. The module deploys a page
  # with it to each environment when it is added, and the runner deploys every
  # report with it.
  staticwebapp_config = file("${path.module}/staticwebapp.config.json")

  api_name                               = "playwright-report-server"
  container_registry_name                = var.container_registry_name
  container_registry_resource_group_name = var.container_registry_resource_group_name
  container_registry_subscription_id     = var.container_registry_subscription_id
  api_image                              = "playwright-report-server"

  api_env = {
    AZURE_STORAGE_ACCOUNT   = azurerm_storage_account.playwright_reports.name
    AZURE_STORAGE_CONTAINER = azurerm_storage_container.playwright_artifacts.name
  }
  api_secrets    = { "storage-key" = azurerm_storage_account.playwright_reports.primary_access_key }
  api_secret_env = { AZURE_STORAGE_KEY = "storage-key" }
}
