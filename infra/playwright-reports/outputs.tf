output "static_web_app_name" {
  value = module.reports.name
}

output "report_urls" {
  description = "Address of the reports in each environment: production, with the reports from prod, and the preview environments"
  value       = { for env, host in module.reports.host_names : env => "https://${host}" }
}

output "report_server_fqdns" {
  description = "Own address of the report server of each environment, which answers 401"
  value       = { for env, api in module.reports.api : env => api.fqdn }
}
