output "page_url" {
  value = module.web.url
}

output "container_app_fqdn" {
  value = module.web.api["production"].fqdn
}
