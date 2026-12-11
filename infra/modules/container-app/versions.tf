terraform {
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.0"
    }
    # For the link to a Static Web App, which azurerm has no resource for. The
    # root module that uses this one must configure the provider.
    azapi = {
      source  = "azure/azapi"
      version = "~> 2.0"
    }
  }
}
