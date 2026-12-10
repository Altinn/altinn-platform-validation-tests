variable "tenant_id" {
  type      = string
  sensitive = true
}

variable "subscription_id" {
  type      = string
  sensitive = true
}

variable "system_identity_object_id" {
  type      = string
  sensitive = true
}

variable "default_host_name" {
  type      = string
  sensitive = false
}
variable "at22_host_name" {
  type      = string
  sensitive = false
}
variable "at23_host_name" {
  type      = string
  sensitive = false
}
variable "tt02_host_name" {
  type      = string
  sensitive = false
}

variable "preview_environments" {
  type      = set(string)
  sensitive = false
  default   = ["at22", "at23", "tt02"]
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

variable "deployer_object_id" {
  description = "Object ID of the service principal the deploy workflow signs in as, AZURE_CLIENT_ID of the GitHub environment test"
  type        = string
}

variable "report_retention_days" {
  description = "Number of days to retain Playwright reports"
  type        = number
  default     = 30
}
