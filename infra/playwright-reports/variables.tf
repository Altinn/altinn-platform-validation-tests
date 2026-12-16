variable "tenant_id" {
  type      = string
  sensitive = true
}

variable "subscription_id" {
  type      = string
  sensitive = true
}

variable "location" {
  description = "Region of the resource group, the storage account and the identity of the report servers. The report servers are in the region of the shared environment."
  type        = string
  default     = "norwayeast"
}

variable "static_web_app_location" {
  description = "Region of the Static Web App resource, which is not offered in Norway. The reports are served from Azure's edge wherever it is."
  type        = string
  default     = "westeurope"
}

variable "preview_environments" {
  description = "Preview environments of the Static Web App, one for each environment the Playwright tests run in except prod. The first report the runner uploads to an environment makes it, so add it here after that."
  type        = set(string)
  default     = []
}

variable "container_registry_name" {
  description = "Registry the Deploy the Playwright report server workflow pushes the playwright-report-server image to"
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

variable "report_uploader_principal_id" {
  description = "Object ID of the service principal adminservicestest-k6tests-playwrightreporter, which the Playwright runner in the k6 cluster signs in as, with workload identity, to upload the files of a report"
  type        = string
  default     = "17461a28-4f46-4aca-bb1b-e2a449b6c89c"
}

variable "report_retention_days" {
  description = "Number of days to keep the files of the reports"
  type        = number
  default     = 30
}
