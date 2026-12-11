variable "tenant_id" {
  type      = string
  sensitive = true
}

variable "subscription_id" {
  type      = string
  sensitive = true
}

variable "preview_environments" {
  description = "Preview environments of the Static Web App, one for each environment the tests run in except prod"
  type        = set(string)
  default     = ["at23", "tt02"]
}

variable "container_registry_name" {
  description = "Registry the deploy workflow pushes the report server image to"
  type        = string
  default     = "altinnplatformvalidationtests"
}

variable "container_registry_resource_group_name" {
  description = "Resource group of the registry"
  type        = string
}

variable "container_registry_subscription_id" {
  description = "Subscription of the registry, which is another than the one of the resources"
  type        = string
}

variable "report_retention_days" {
  description = "Number of days to retain Playwright reports"
  type        = number
  default     = 30
}
