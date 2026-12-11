output "id" {
  value = azurerm_container_app.this.id
}

output "name" {
  value = azurerm_container_app.this.name
}

output "fqdn" {
  description = "The app's own address. Behind a Static Web App it answers 401 there."
  value       = azurerm_container_app.this.ingress[0].fqdn
}

output "identity_principal_id" {
  description = "Object ID of the app's identity, for giving it access to more"
  value       = azurerm_user_assigned_identity.this.principal_id
}
