terraform {
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.0"
    }
  }

  # Where the Terraform actions of altinn-platform keep the state, in the
  # workflow terraform-container-apps.yml: the container tfstates, and the key
  # github.com/<repository>/environments/<environment>/<state name>. The
  # storage account is in another subscription than the resources.
  backend "azurerm" {
    resource_group_name  = "altinn-platform-validation-tests"
    storage_account_name = "terraformstate5511"
    container_name       = "tfstates"
    key                  = "github.com/altinn/altinn-platform-validation-tests/environments/test/container-apps.tfstate"
    use_azuread_auth     = true
  }
}

provider "azurerm" {
  subscription_id = var.subscription_id
  features {}
  storage_use_azuread = true
}
