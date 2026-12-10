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
  description = "Registry the Deploy testudo workflow pushes the testudo image to"
  type        = string
  default     = "altinnplatformvalidationtests"
}

variable "container_registry_resource_group_name" {
  description = "Resource group of the registry"
  type        = string
}

variable "deployer_object_id" {
  description = "Object ID of the service principal the Deploy testudo workflow signs in as, AZURE_CLIENT_ID of the GitHub environment test"
  type        = string
}
