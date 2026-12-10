resource "azuread_application" "playwrightreports" {
  display_name = "playwrightreports-app"
  web {
    redirect_uris = [
      "https://${var.default_host_name}/.auth/login/aad/callback",
      "https://${var.at22_host_name}/.auth/login/aad/callback",
      "https://${var.at23_host_name}/.auth/login/aad/callback",
      "https://${var.tt02_host_name}/.auth/login/aad/callback",
    ]

    implicit_grant {
      access_token_issuance_enabled = false
      id_token_issuance_enabled     = true
    }
  }
  sign_in_audience = "AzureADMyOrg"
}

resource "azuread_service_principal" "playwrightreports" {
  client_id = azuread_application.playwrightreports.client_id
}

resource "azuread_application_password" "playwrightreports" {
  application_id = azuread_application.playwrightreports.id
  rotate_when_changed = {
    rotation = time_rotating.rotation.id
  }
}

resource "time_rotating" "rotation" {
  rotation_days = 365
}

resource "azurerm_static_web_app" "playwrightreports" {
  name                = "playwright-reports-webapp"
  resource_group_name = azurerm_resource_group.playwright.name
  location            = azurerm_resource_group.playwright.location
  sku_tier            = "Standard"
  sku_size            = "Standard"

  app_settings = {
    "AZURE_CLIENT_ID"     = "@Microsoft.KeyVault(SecretUri=${azurerm_key_vault.playwright.vault_uri}secrets/${azurerm_key_vault_secret.azureclientid.name}/)"
    "AZURE_CLIENT_SECRET" = "@Microsoft.KeyVault(SecretUri=${azurerm_key_vault.playwright.vault_uri}secrets/${azurerm_key_vault_secret.azureclientsecret.name}/)"
  }

  identity {
    type = "SystemAssigned"
  }

  preview_environments_enabled = true
}
