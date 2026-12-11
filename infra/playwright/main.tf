# The Playwright reports, as the Static Web App playwright-reports-webapp with
# Entra sign-in. run-playwright-tests.sh deploys a report to production, or to
# the preview environment of the environment it tests.
#
# Each environment has a report server behind /api, as a container app, which
# serves the files of the reports from the blob container playwright-artifacts:
# helpers/playwright-report-server. They scale to zero, so they cost nothing
# while nobody opens a report.
#
# A preview environment is made by the first swa deploy --env to it from
# run-playwright-tests.sh, so it must exist before it is added to
# preview_environments.
module "reports" {
  source = "../modules/static-web-app"

  name                  = "playwright-reports-webapp"
  resource_group_name   = azurerm_resource_group.playwright.name
  location              = azurerm_resource_group.playwright.location
  app_registration_name = "playwrightreports-app"
  preview_environments  = var.preview_environments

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

# The Static Web App is kept, so its addresses, its deployment token in the
# Secret swa-app-token and its preview environments stay. Its app registration
# is replaced by the module's, and its app settings get the new client ID and
# secret instead of Key Vault references.
moved {
  from = azurerm_static_web_app.playwrightreports
  to   = module.reports.azurerm_static_web_app.this
}
