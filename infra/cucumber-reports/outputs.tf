output "static_web_app_name" {
  value = module.reports.name
}

output "report_urls" {
  description = "Address of the reports in each environment: production, for prod later, and the preview environments"
  value       = { for env, host in module.reports.host_names : env => "https://${host}" }
}
