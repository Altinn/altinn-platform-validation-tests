variable "name" {
  description = "Name of the container app, its identity and its container"
  type        = string

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{0,30}[a-z0-9]$", var.name))
    error_message = "The name must be 2 to 32 lowercase letters, digits and dashes, start with a letter and not end with a dash."
  }
}

variable "resource_group_name" {
  description = "Resource group of the container app and its identity"
  type        = string
}

variable "location" {
  description = "Region of the identity. The container app is in the region of the Container Apps environment."
  type        = string
}

variable "container_app_environment_name" {
  description = "Container Apps environment the app runs in, by default the one the apps of this repository share, made in infra/container-apps"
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
  description = "Resource group of the registry"
  type        = string
}

variable "image" {
  description = "Repository of the image in the registry, such as testudo. Terraform starts the app on its latest tag, and the deploy workflow moves it to the image it built after that."
  type        = string
}

variable "args" {
  description = "Arguments to the image's entrypoint"
  type        = list(string)
  default     = null
}

variable "target_port" {
  description = "Port the app listens on"
  type        = number
  default     = 8080
}

variable "cpu" {
  description = "CPU cores of a replica; memory must be twice as many Gi"
  type        = number
  default     = 0.25
}

variable "memory" {
  description = "Memory of a replica"
  type        = string
  default     = "0.5Gi"
}

variable "min_replicas" {
  description = "Replicas that always run. With 0, nothing runs or is paid while nobody uses the app, and the first request after that waits a few seconds for a replica to start."
  type        = number
  default     = 0
}

variable "max_replicas" {
  description = "Replicas the app scales out to"
  type        = number
  default     = 1
}

variable "env" {
  description = "Environment variables of the container, by name"
  type        = map(string)
  default     = {}
}

variable "secrets" {
  description = "Secrets of the app, by name: lowercase letters, digits and dashes. Give them to the container with secret_env or secret_volume_path."
  type        = map(string)
  default     = {}
  sensitive   = true
}

variable "key_vault_id" {
  description = "Key Vault that key_vault_secrets are in. The app's identity gets Get on its secrets, as an access policy, so the vault must have no access_policy blocks of its own."
  type        = string
  default     = null
}

variable "key_vault_secrets" {
  description = "Secrets of the app taken from key_vault_id, by name: the versionless ID of the Key Vault secret. The app fetches a new version within 30 minutes."
  type        = map(string)
  default     = {}
}

variable "secret_env" {
  description = "Environment variables of the container set to a secret, by name: the name of the secret"
  type        = map(string)
  default     = {}
}

variable "secret_volume_path" {
  description = "Directory in the container that every secret is mounted in, as a file named after the secret; null for none"
  type        = string
  default     = null
}

variable "static_web_app" {
  description = "Static Web App, on the Standard plan, that passes /api/* on to the app, with /api still on the path. The app then answers only requests that come through it. environment names a preview environment, which must exist; leave it out for production. null for no Static Web App."
  type = object({
    id          = string
    environment = optional(string)
  })
  default = null
}
