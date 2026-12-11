resource "azurerm_resource_group" "playwright" {
  name     = "playwright-rg"
  location = "West Europe"
}

resource "azurerm_storage_management_policy" "playwright_reports" {
  storage_account_id = azurerm_storage_account.playwright_reports.id

  rule {
    name    = "delete-old-playwright-reports"
    enabled = true

    filters {
      blob_types = ["blockBlob"]
    }

    actions {
      base_blob {
        delete_after_days_since_creation_greater_than = var.report_retention_days
      }
    }
  }
}

resource "azurerm_storage_account" "playwright_reports" {
  name                = "playwrightartifacts6546"
  resource_group_name = azurerm_resource_group.playwright.name
  location            = azurerm_resource_group.playwright.location

  account_tier             = "Standard"
  account_replication_type = "LRS"

  min_tls_version = "TLS1_2"

  allow_nested_items_to_be_public = false

  blob_properties {
    versioning_enabled = false

    cors_rule {
      allowed_origins = [
        module.reports.url
      ]

      allowed_methods = [
        "GET",
        "HEAD"
      ]

      allowed_headers = ["*"]
      exposed_headers = ["*"]

      max_age_in_seconds = 3600
    }
  }
}

resource "azurerm_storage_container" "playwright_artifacts" {
  name                  = "playwright-artifacts"
  storage_account_id    = azurerm_storage_account.playwright_reports.id
  container_access_type = "private"
}
