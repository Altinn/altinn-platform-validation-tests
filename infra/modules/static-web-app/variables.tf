variable "name" {
  description = "Name of the Static Web App"
  type        = string
}

variable "resource_group_name" {
  description = "Resource group of the Static Web App, and of the container apps and their identity when api_name is set"
  type        = string
}

variable "location" {
  description = "Region of the identity of the container apps. The container apps are in the region of the Container Apps environment."
  type        = string
}

variable "static_web_app_location" {
  description = "Region of the Static Web App resource, which is not offered in Norway. The pages are served from Azure's edge wherever it is."
  type        = string
  default     = "westeurope"
}

variable "app_registration_name" {
  description = "Name of the app registration people sign in with; the name of the Static Web App when null"
  type        = string
  default     = null
}

variable "preview_environments" {
  description = "Named preview environments of the Static Web App, each with a container app of its own when api_name is set. An environment is made by the first deploy to it, so without staticwebapp_config it must exist before it is added here."
  type        = set(string)
  default     = []

  validation {
    condition     = alltrue([for env in var.preview_environments : can(regex("^[a-z0-9]+$", env)) && !contains(["default", "production"], env)])
    error_message = "A preview environment is lowercase letters and digits, and not default or production."
  }
}

variable "staticwebapp_config" {
  description = "The app's staticwebapp.config.json as text, with __TENANT_ID__ for the tenant. When set, a page is deployed with it to each environment at the apply that adds it, so a preview environment need not exist first, and every environment requires sign-in from the start. Leave it null for an app whose environments already have its pages."
  type        = string
  default     = null
}

variable "api_name" {
  description = "Name of the container app behind /api in production, and of its identity. The one in a preview environment has -<environment> after it. Null for a Static Web App with only static pages: no container apps and no identity, and the other api_* and container_* variables are not used."
  type        = string
  default     = null

  validation {
    condition     = var.api_name == null || can(regex("^[a-z][a-z0-9-]{0,30}[a-z0-9]$", var.api_name))
    error_message = "A container app name is 2 to 32 lowercase letters, digits and dashes, starting with a letter and not ending with a dash."
  }
}

variable "api_image" {
  description = "Repository of the image of the container apps in the registry, such as testudo. Terraform starts them on its latest tag, and the deploy workflow moves them to the image it built after that. Required with api_name."
  type        = string
  default     = null

  validation {
    condition     = var.api_name == null || var.api_image != null
    error_message = "api_image is required with api_name."
  }
}

variable "api_args" {
  description = "Arguments to the image's entrypoint. The app must serve its endpoints under /api, which the Static Web App keeps on the path."
  type        = list(string)
  default     = null
}

variable "api_env" {
  description = "Environment variables of the container apps, by name"
  type        = map(string)
  default     = {}
}

variable "api_secrets" {
  description = "Secrets of the container apps, by name: lowercase letters, digits and dashes. Give them to the container with api_secret_env or api_secret_volume_path."
  type        = map(string)
  default     = {}
  sensitive   = true
}

variable "api_key_vault_id" {
  description = "Key Vault that api_key_vault_secrets are in. The vault must have no access_policy blocks of its own."
  type        = string
  default     = null
}

variable "api_key_vault_secrets" {
  description = "Secrets of the container apps taken from api_key_vault_id, by name: the versionless ID of the Key Vault secret"
  type        = map(string)
  default     = {}
}

variable "api_secret_env" {
  description = "Environment variables of the container apps set to a secret, by name: the name of the secret"
  type        = map(string)
  default     = {}
}

variable "api_secret_volume_path" {
  description = "Directory in the container that every secret is mounted in, as a file named after the secret; null for none"
  type        = string
  default     = null
}

variable "api_target_port" {
  description = "Port the app listens on"
  type        = number
  default     = 8080
}

variable "api_cpu" {
  description = "CPU cores of a replica; api_memory must be twice as many Gi"
  type        = number
  default     = 0.25
}

variable "api_memory" {
  description = "Memory of a replica"
  type        = string
  default     = "0.5Gi"
}

variable "api_min_replicas" {
  description = "Replicas that always run; 0 scales to zero when nobody uses the app"
  type        = number
  default     = 0
}

variable "api_max_replicas" {
  description = "Most replicas of a container app"
  type        = number
  default     = 1
}

variable "container_app_environment_name" {
  description = "Container Apps environment the container apps run in, by default the one the apps of this repository share"
  type        = string
  default     = "validation-tests-apps"
}

variable "container_app_environment_resource_group_name" {
  description = "Resource group of the Container Apps environment"
  type        = string
  default     = "validation-tests-container-apps-rg"
}

variable "container_registry_name" {
  description = "Registry the image is pulled from"
  type        = string
  default     = "altinnplatformvalidationtests"
}

variable "container_registry_resource_group_name" {
  description = "Resource group of the registry. Required with api_name."
  type        = string
  default     = null

  validation {
    condition     = var.api_name == null || var.container_registry_resource_group_name != null
    error_message = "container_registry_resource_group_name is required with api_name."
  }
}

variable "container_registry_subscription_id" {
  description = "Subscription of the registry, which may be another than the one of the resources. Required with api_name."
  type        = string
  default     = null

  validation {
    condition     = var.api_name == null || can(regex("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$", var.container_registry_subscription_id))
    error_message = "container_registry_subscription_id must be a subscription ID, a GUID, when api_name is set."
  }
}
