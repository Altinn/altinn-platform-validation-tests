resource "azurerm_resource_group" "cucumber_reports" {
  name     = "cucumber-reports-rg"
  location = var.location
}
