# The page, helpers/testudo-web, as a Static Web App with Entra sign-in. The
# Standard plan is needed both to link the container app and to sign in with an
# app registration of our own.

resource "azurerm_static_web_app" "testudo" {
  name                = "testudo-web"
  resource_group_name = azurerm_resource_group.testudo.name
  location            = var.static_web_app_location
  sku_tier            = "Standard"
  sku_size            = "Standard"

  # A linked API does not work in preview environments, and the page is only
  # deployed from main.
  preview_environments_enabled = false

  # Named in staticwebapp.config.json.
  app_settings = {
    AZURE_CLIENT_ID     = azuread_application_registration.testudo_web.client_id
    AZURE_CLIENT_SECRET = azuread_application_password.testudo_web.value
  }
}

# Requests for /api/* go to testudo serve, with /api still on the path. Linking
# also sets up sign-in on the container app, outside Terraform, so it answers
# only requests that come through the Static Web App.
resource "azapi_resource" "testudo_web_api" {
  type      = "Microsoft.Web/staticSites/linkedBackends@2024-04-01"
  name      = "testudo"
  parent_id = azurerm_static_web_app.testudo.id

  body = {
    properties = {
      backendResourceId = azurerm_container_app.testudo.id
      region            = data.azurerm_container_app_environment.shared.location
    }
  }
}

# The app registration the page signs in with. Anyone in the tenant may sign
# in, and nobody outside it.
resource "azuread_application_registration" "testudo_web" {
  display_name                       = "testudo-web"
  sign_in_audience                   = "AzureADMyOrg"
  implicit_id_token_issuance_enabled = true
}

# A resource of its own, so the address of the Static Web App can be used
# without a cycle through its app settings.
resource "azuread_application_redirect_uris" "testudo_web" {
  application_id = azuread_application_registration.testudo_web.id
  type           = "Web"
  redirect_uris  = ["https://${azurerm_static_web_app.testudo.default_host_name}/.auth/login/aad/callback"]
}

resource "azuread_service_principal" "testudo_web" {
  client_id = azuread_application_registration.testudo_web.client_id
}

# A new password, and new app settings, when this is applied a year or more
# after the last one.
resource "time_rotating" "testudo_web" {
  rotation_days = 365
}

resource "azuread_application_password" "testudo_web" {
  application_id = azuread_application_registration.testudo_web.id
  rotate_when_changed = {
    rotation = time_rotating.testudo_web.id
  }
}
