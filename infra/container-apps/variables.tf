variable "subscription_id" {
  type      = string
  sensitive = true
}

variable "location" {
  description = "Region of the container apps, near the Altinn APIs testudo serve calls"
  type        = string
  default     = "norwayeast"
}
