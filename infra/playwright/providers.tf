terraform {
  required_providers {
    # For the links between the Static Web App and the report servers, which
    # azurerm has no resource for.
    azapi = {
      source  = "azure/azapi"
      version = "~> 2.0"
    }
  }

  backend "azurerm" {
    resource_group_name  = "altinn-platform-validation-tests"
    storage_account_name = "terraformstate5511"
    container_name       = "tfstate"
    key                  = "infra.playwright.tfstate"
    use_azuread_auth     = true
  }
}

provider "azurerm" {
  subscription_id = var.subscription_id
  features {}
  storage_use_azuread = true
}

provider "azapi" {
  subscription_id = var.subscription_id
  tenant_id       = var.tenant_id
}
