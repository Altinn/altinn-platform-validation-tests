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

# Lets the Terraform workflow make and read the secret below, and the Deploy
# testudo workflow, which signs in as the same service principal, write the
# configuration to it. It is for whoever applied first, the service principal
# of the workflows, and stays theirs: if someone else applied, it would
# otherwise move to them, and the workflows could no longer reach the secret.
resource "azurerm_key_vault_access_policy" "applier" {
  key_vault_id       = azurerm_key_vault.testudo.id
  tenant_id          = var.tenant_id
  object_id          = data.azurerm_client_config.current.object_id
  secret_permissions = ["Get", "List", "Set", "Delete", "Recover", "Purge"]

  lifecycle {
    ignore_changes = [object_id]
  }
}

# The configuration of testudo serve: the same file as .testudo.yaml in the
# Secret testudo-config in the k6 cluster, base64 encoded. Terraform makes the
# secret with a placeholder and leaves the value alone after that, so the keys
# are never in the Terraform state. The Deploy testudo workflow writes the
# value from the GitHub secret TESTUDO_CONFIG_BASE64, see README.md.
resource "azurerm_key_vault_secret" "testudo_config" {
  name         = "testudo-config"
  value        = "# Written by the Deploy testudo workflow, see infra/testudo-web/README.md\n"
  key_vault_id = azurerm_key_vault.testudo.id

  lifecycle {
    ignore_changes = [value]
  }

  depends_on = [azurerm_key_vault_access_policy.applier]
}
