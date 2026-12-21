# A Static Web App with Entra sign-in, and with api_name a container app behind
# /api in production and in each of its preview environments (api.tf). See
# README.md.

locals {
  environments = toset(concat(["production"], tolist(var.preview_environments)))

  # A preview environment is served at <subdomain>-<environment>.<region>.<rest
  # of the default host name>, for example
  # jolly-plant-033965703-at23.westeurope.7.azurestaticapps.net.
  host_name_parts = split(".", azurerm_static_web_app.this.default_host_name)
  host_names = merge(
    { production = azurerm_static_web_app.this.default_host_name },
    {
      for env in var.preview_environments :
      env => "${local.host_name_parts[0]}-${env}.${lower(replace(var.static_web_app_location, " ", ""))}.${join(".", slice(local.host_name_parts, 1, length(local.host_name_parts)))}"
    },
  )
}

# The Standard plan is needed both to link the container apps and to sign in
# with an app registration of our own.
resource "azurerm_static_web_app" "this" {
  name                = var.name
  resource_group_name = var.resource_group_name
  location            = var.static_web_app_location
  sku_tier            = "Standard"
  sku_size            = "Standard"

  preview_environments_enabled = length(var.preview_environments) > 0

  # The names the app's staticwebapp.config.json gives as clientIdSettingName
  # and clientSecretSettingName.
  app_settings = {
    AZURE_CLIENT_ID     = azuread_application_registration.this.client_id
    AZURE_CLIENT_SECRET = azuread_application_password.this.value
  }

  # Uploading the app with the Azure/static-web-apps-deploy action records
  # the repository and branch it came from here. The upload uses the
  # deployment token, not a repository connected to the Static Web App, so
  # these would otherwise be cleared at every apply after an upload.
  lifecycle {
    ignore_changes = [repository_url, repository_branch]
  }
}

# The app registration people sign in with. Anyone in the tenant may sign in,
# and nobody outside it.
resource "azuread_application_registration" "this" {
  display_name                       = coalesce(var.app_registration_name, var.name)
  sign_in_audience                   = "AzureADMyOrg"
  implicit_id_token_issuance_enabled = true
}

# A resource of its own, so the addresses of the Static Web App can be used
# without a cycle through its app settings.
resource "azuread_application_redirect_uris" "this" {
  application_id = azuread_application_registration.this.id
  type           = "Web"
  redirect_uris  = [for env in sort(keys(local.host_names)) : "https://${local.host_names[env]}/.auth/login/aad/callback"]
}

# Microsoft Graph's client ID is built into the provider. The IDs of its
# permissions are read from its service principal in the tenant.
data "azuread_application_published_app_ids" "well_known" {}

data "azuread_service_principal" "microsoft_graph" {
  client_id = data.azuread_application_published_app_ids.well_known.result["MicrosoftGraph"]
}

# The Microsoft Graph permissions the sign-in asks for: the Static Web App
# requests the scopes openid, profile and email. Users in the tenant can't
# consent to them, so they get "Approval required" until an Entra admin grants
# admin consent to the app registration. Listing them lets the admin grant
# exactly these, with "Grant admin consent" under API permissions.
resource "azuread_application_api_access" "microsoft_graph" {
  application_id = azuread_application_registration.this.id
  api_client_id  = data.azuread_service_principal.microsoft_graph.client_id
  scope_ids = [
    for scope in ["openid", "profile", "email"] :
    data.azuread_service_principal.microsoft_graph.oauth2_permission_scope_ids[scope]
  ]
}

resource "azuread_service_principal" "this" {
  client_id = azuread_application_registration.this.client_id
}

# A new password, and new app settings, when this is applied a year or more
# after the last one.
resource "time_rotating" "this" {
  rotation_days = 365
}

resource "azuread_application_password" "this" {
  application_id = azuread_application_registration.this.id
  rotate_when_changed = {
    rotation = time_rotating.this.id
  }
}
