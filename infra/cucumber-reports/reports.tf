# The Cucumber reports, as the Static Web App cucumber-reports with Entra
# sign-in, made with the Static Web App module. The Cucumber TT02 workflow
# deploys the HTML report of each run to the preview environment tt02. A run
# in prod would go to production, as the Playwright reports do.
#
# The HTML report is one file, with the screenshots in it, so there is no
# report server behind /api, and no storage account.
module "reports" {
  source = "../modules/static-web-app"

  name                    = "cucumber-reports"
  resource_group_name     = azurerm_resource_group.cucumber_reports.name
  location                = azurerm_resource_group.cucumber_reports.location
  static_web_app_location = var.static_web_app_location
  preview_environments    = var.preview_environments

  # Sign-in for every environment. The module deploys a page with it to each
  # environment when it is added, and the workflow deploys every report with
  # it.
  staticwebapp_config = file("${path.module}/staticwebapp.config.json")
}
