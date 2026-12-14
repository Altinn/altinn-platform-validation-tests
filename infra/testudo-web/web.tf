# The page, helpers/testudo-web, as the Static Web App testudo-web with Entra
# sign-in, and testudo serve behind it at /api as the container app testudo,
# which scales to zero when nobody uses it. The page is only deployed from
# main, so it has no preview environments.
module "web" {
  source = "../modules/static-web-app"

  name                    = "testudo-web"
  resource_group_name     = azurerm_resource_group.testudo.name
  location                = azurerm_resource_group.testudo.location
  static_web_app_location = var.static_web_app_location

  api_name                               = "testudo"
  container_registry_name                = var.container_registry_name
  container_registry_resource_group_name = var.container_registry_resource_group_name
  container_registry_subscription_id     = var.container_registry_subscription_id
  api_image                              = "testudo-server"
  api_args                               = ["serve", "--addr", ":8080", "--path-prefix", "/api"]

  # The config file, base64 encoded, as the environment variable testudo reads
  # it from without --config. Container Apps restarts the app by itself when
  # the secret it uses in an environment variable gets a new version, which it
  # would not for a secret mounted as a file. The secret is not a resource
  # here, see base.tf, so this is its versionless ID.
  api_key_vault_id      = azurerm_key_vault.testudo.id
  api_key_vault_secrets = { "testudo-config" = "${azurerm_key_vault.testudo.vault_uri}secrets/testudo-config" }
  api_secret_env        = { TESTUDO_CONFIG_BASE64 = "testudo-config" }
}
