variable "tenant_id" {
  type      = string
  sensitive = true
}

variable "subscription_id" {
  type      = string
  sensitive = true
}

variable "location" {
  description = "Region of the resource group"
  type        = string
  default     = "norwayeast"
}

variable "static_web_app_location" {
  description = "Region of the Static Web App resource, which is not offered in Norway. The reports are served from Azure's edge wherever it is."
  type        = string
  default     = "westeurope"
}

variable "preview_environments" {
  description = "Preview environments of the Static Web App, one for each environment the Cucumber tests run in except prod. The apply that adds one makes it, with a page that waits for the first report."
  type        = set(string)
  default     = ["tt02"]
}
