data "azurerm_client_config" "current" {}

resource "azurerm_resource_group" "testudo" {
  name     = "testudo-rg"
  location = var.location
}

resource "azurerm_key_vault" "testudo" {
  name                       = "testudo-kv-6546"
  resource_group_name        = azurerm_resource_group.testudo.name
  location                   = azurerm_resource_group.testudo.location
  tenant_id                  = var.tenant_id
  sku_name                   = "standard"
  soft_delete_retention_days = 7
  rbac_authorization_enabled = false

  # The access policies are resources of their own, here and in the module
  # that makes testudo serve, so the vault has no access_policy blocks.
}

# Lets the Deploy testudo workflow, which signs in as the service principal
# that applies, write the configuration of testudo serve to the vault. It is
# for whoever applied first, the service principal of the workflows, and stays
# theirs: if someone else applied, it would otherwise move to them, and the
# workflow could no longer write the configuration.
resource "azurerm_key_vault_access_policy" "applier" {
  key_vault_id       = azurerm_key_vault.testudo.id
  tenant_id          = var.tenant_id
  object_id          = data.azurerm_client_config.current.object_id
  secret_permissions = ["Get", "List", "Set", "Delete", "Recover", "Purge"]

  lifecycle {
    ignore_changes = [object_id]
  }
}

# The configuration of testudo serve, the Key Vault secret testudo-config, is
# not made here: the Deploy testudo workflow writes it, see README.md. Terraform
# reads the value of a secret it manages into the state on every refresh, even
# when it ignores changes to it, so the keys would end up there. This takes
# the secret Terraform made at first out of the state, and leaves it in the
# vault.
removed {
  from = azurerm_key_vault_secret.testudo_config

  lifecycle {
    destroy = false
  }
}
