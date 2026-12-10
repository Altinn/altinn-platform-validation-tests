output "page_url" {
  value = "https://${azurerm_static_web_app.testudo.default_host_name}"
}

output "container_app_fqdn" {
  value = azurerm_container_app.testudo.ingress[0].fqdn
}
