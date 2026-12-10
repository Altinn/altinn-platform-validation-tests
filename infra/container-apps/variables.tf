variable "subscription_id" {
  type      = string
  sensitive = true
}

variable "location" {
  description = "Region of the container apps, near the Altinn APIs testudo serve calls"
  type        = string
  default     = "norwayeast"
}

variable "deployer_object_id" {
  description = "Object ID of the service principal the deploy workflows sign in as, AZURE_CLIENT_ID of the GitHub environment test"
  type        = string
}
