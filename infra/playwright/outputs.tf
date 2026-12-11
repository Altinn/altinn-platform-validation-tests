output "default_host_name" {
  value = module.reports.default_host_name
}

output "host_names" {
  value = module.reports.host_names
}

output "container_url" {
  value = "${azurerm_storage_account.playwright_reports.primary_blob_endpoint}${azurerm_storage_container.playwright_artifacts.name}"
}

output "report_server_fqdns" {
  value = { for env, api in module.reports.api : env => api.fqdn }
}
