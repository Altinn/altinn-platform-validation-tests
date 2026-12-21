output "id" {
  value = azurerm_static_web_app.this.id
}

output "name" {
  value = azurerm_static_web_app.this.name
}

output "default_host_name" {
  description = "Host name of production"
  value       = azurerm_static_web_app.this.default_host_name
}

output "url" {
  description = "Address of production"
  value       = "https://${azurerm_static_web_app.this.default_host_name}"
}

output "host_names" {
  description = "Host name of each environment: production and the preview environments"
  value       = local.host_names
}

output "api" {
  description = "The container app behind /api in each environment: its name, and its own address, which answers 401. Empty without api_name."
  value = {
    for env, app in azurerm_container_app.api : env => {
      name = app.name
      fqdn = app.ingress[0].fqdn
    }
  }
}

output "api_identity_principal_id" {
  description = "Object ID of the identity of the container apps, for giving them access to more. Null without api_name."
  value       = one(azurerm_user_assigned_identity.api[*].principal_id)
}

output "client_id" {
  description = "Client ID of the app registration people sign in with"
  value       = azuread_application_registration.this.client_id
}
