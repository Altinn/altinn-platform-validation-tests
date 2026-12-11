variable "tenant_id" {
  type      = string
  sensitive = true
}

variable "subscription_id" {
  type      = string
  sensitive = true
}

variable "location" {
  description = "Region of the resource group, the Key Vault and the identity of testudo serve. The container app is in the region of the shared environment."
  type        = string
  default     = "norwayeast"
}

variable "static_web_app_location" {
  description = "Region of the Static Web App resource, which is not offered in Norway. The page is served from Azure's edge wherever it is."
  type        = string
  default     = "westeurope"
}

variable "container_registry_name" {
  description = "Registry the Deploy testudo workflow pushes the testudo-server image to"
  type        = string
  default     = "altinnplatformvalidationtests"
}

variable "container_registry_resource_group_name" {
  description = "Resource group of the registry"
  type        = string
  default     = "altinn-platform-validation-tests"
}

variable "container_registry_subscription_id" {
  description = "Subscription of the registry, which is another than the one of the resources. The Terraform workflow gives the one of the state, where the registry is."
  type        = string
}
