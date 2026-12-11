# testudo serve, the API behind the page, as a container app in the shared
# environment that scales to zero when nobody uses it. The Static Web App
# (web.tf) passes /api/* on to it, and it answers only requests that come
# through the Static Web App.
module "testudo" {
  source = "../modules/container-app"

  name                = "testudo"
  resource_group_name = azurerm_resource_group.testudo.name
  location            = azurerm_resource_group.testudo.location

  container_registry_name                = var.container_registry_name
  container_registry_resource_group_name = var.container_registry_resource_group_name
  image                                  = "testudo"
  args                                   = ["serve", "--addr", ":8080", "--config", "/config/testudo-config", "--path-prefix", "/api"]

  # Mounted as the file /config/testudo-config. A secret name cannot have a
  # dot, so testudo reads the file without an extension as YAML.
  key_vault_id       = azurerm_key_vault.testudo.id
  key_vault_secrets  = { "testudo-config" = azurerm_key_vault_secret.testudo_config.versionless_id }
  secret_volume_path = "/config"

  static_web_app = {
    id = azurerm_static_web_app.testudo.id
  }
}
