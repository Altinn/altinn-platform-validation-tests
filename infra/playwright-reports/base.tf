resource "azurerm_resource_group" "playwright_reports" {
  name     = "playwright-reports-rg"
  location = var.location
}

# The screenshots, videos and traces of the reports. The runner uploads them
# here, and the report servers serve them at /api/attachments/<file>, so a
# browser only ever gets them from the Static Web App.
#
# The runner's service principal, adminservicestest-k6tests-playwrightreporter,
# gets Storage Blob Data Contributor on playwright-artifacts in altinn-platform,
# next to the rest of its workload identity:
# infrastructure/adminservices-test/altinn-monitor-test-rg/k6_tests_rg_workload_identity.tf.
# It looks the account and the container up by name, so rename them there too.
resource "azurerm_storage_account" "playwright_reports" {
  name                = "playwrightreports6546"
  resource_group_name = azurerm_resource_group.playwright_reports.name
  location            = azurerm_resource_group.playwright_reports.location

  account_tier                    = "Standard"
  account_replication_type        = "LRS"
  min_tls_version                 = "TLS1_2"
  allow_nested_items_to_be_public = false

  blob_properties {
    versioning_enabled = false
  }
}

resource "azurerm_storage_container" "playwright_artifacts" {
  name                  = "playwright-artifacts"
  storage_account_id    = azurerm_storage_account.playwright_reports.id
  container_access_type = "private"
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
