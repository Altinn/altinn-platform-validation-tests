# Container app module

An app in the Container Apps environment that the apps of this repository
share, [infra/container-apps](../../container-apps/README.md), and optionally
behind a Static Web App. testudo serve ([infra/testudo-web](../../testudo-web/README.md))
and the Playwright report servers ([infra/playwright](../../../helpers/playwright-report-server/README.md))
are made with it.

For an app it makes:

- the container app, with external ingress, scaling to zero by default
- a user-assigned identity, named like the app, that pulls the image from the
  registry (AcrPull) and reads the app's Key Vault secrets (an access policy
  with Get)
- the app's secrets, as values or as Key Vault references, given to the
  container as environment variables, as files, or both
- the link from a Static Web App, or from one of its preview environments,
  which passes `/api/*` on to the app with `/api` still on the path

```hcl
module "my_app" {
  source = "../modules/container-app"

  name                = "my-app"
  resource_group_name = azurerm_resource_group.my_app.name
  location            = azurerm_resource_group.my_app.location

  container_registry_resource_group_name = var.container_registry_resource_group_name
  image                                  = "my-app"
  args                                   = ["serve", "--addr", ":8080"]

  env        = { LOG_LEVEL = "info" }
  secrets    = { "api-key" = random_password.api_key.result }
  secret_env = { API_KEY = "api-key" }

  static_web_app = { id = azurerm_static_web_app.my_app.id }
}
```

The root module must configure the `azurerm` and `azapi` providers. Outputs:
`id`, `name`, `fqdn`, and `identity_principal_id` for giving the app access to
more.

## Things to know

- **The image.** Terraform starts the app on `<image>:latest`, which must be in
  the registry before the first apply. After that, Terraform leaves the image
  alone, and the app's deploy workflow moves it to the image it built, pinned
  by digest, with `az containerapp update --image`. See
  [Deploy the Playwright report server](../../../.github/workflows/deploy-playwright-report-server.yml)
  for a workflow to start from.
- **Secrets.** A value in `secrets` is stored in the Terraform state. A secret
  that must stay out of it goes in Key Vault, with `key_vault_id` and
  `key_vault_secrets`, as testudo's configuration does. The app fetches a new
  version within 30 minutes. The module gives the app's identity an access
  policy on the vault, so the vault must have no `access_policy` blocks of its
  own: give other access policies as `azurerm_key_vault_access_policy`
  resources too. With `secret_volume_path`, every secret is a file named after
  the secret. A secret name can't have a dot, so the file has no extension.
- **The Static Web App.** It must be on the Standard plan, and a preview
  environment must exist before its link is applied. A container app can be
  linked to only one Static Web App environment. Linking also turns on sign-in
  for the container app, outside Terraform, so the app answers 401 at its own
  address, `fqdn`, and only takes requests that come through the Static Web
  App. A request through the Static Web App times out after 45 seconds.
- **Scale to zero.** With `min_replicas` 0, nothing runs or is paid while
  nobody uses the app. The first request after that waits a few seconds for a
  replica to start.
- **The deployer.** The deploy workflows sign in as the service principal of
  the GitHub environment `test`, which has Contributor on the subscription.
  That lets it update the app and join its environment, so the module gives it
  no role.

## Add an app

1. Add a Dockerfile in `infra/images/<app>`, and a workflow that builds it and
   deploys it to the app.
2. Call the module in the app's own root, and apply it once the image has been
   pushed as `latest`.
3. Add the app to the table in [infra/container-apps](../../container-apps/README.md).
