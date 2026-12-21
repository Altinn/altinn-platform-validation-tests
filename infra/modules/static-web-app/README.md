# Static Web App module

A Static Web App with Entra sign-in, and with `api_name` an app in a container
behind its `/api`, in production and in each preview environment. The
container apps run in the Container Apps environment the apps of this
repository share, [infra/container-apps](../../container-apps/README.md). The
page of testudo, `infra/testudo-web`, and the Playwright reports,
`infra/playwright-reports`, are made with it, and so are the Cucumber reports,
`infra/cucumber-reports`, which are only pages and have no `/api`.

```text
browser ──► Static Web App ──── /api/* ────► container app <api_name>
            the page, Entra sign-in          in production
            preview environment <env> ─────► container app <api_name>-<env>
```

It makes the first two below, and with `api_name` the container apps, their
identity and their secrets:

- the Static Web App, on the Standard plan, with preview environments turned
  on when there are any
- the app registration people sign in with, its redirect URIs for every
  environment, the Microsoft Graph permissions the sign-in asks for, its
  password, renewed by an apply a year or more after the last one, and the app
  settings `AZURE_CLIENT_ID` and `AZURE_CLIENT_SECRET` with them
- a container app for production and one for each preview environment, with
  external ingress and scaling to zero, each linked to its environment, which
  passes `/api/*` on to it with `/api` still on the path
- one user-assigned identity for the container apps, named like the one in
  production, that pulls the image from the registry (AcrPull) and reads their
  Key Vault secrets (an access policy with Get)
- the secrets of the container apps, as values or as Key Vault references,
  given to the container as environment variables, as files, or both
- with `staticwebapp_config`, a page deployed to each environment at the
  apply that adds it, with that sign-in config, see below

```hcl
module "web" {
  source = "../modules/static-web-app"

  name                 = "my-app"
  resource_group_name  = azurerm_resource_group.my_app.name
  location             = azurerm_resource_group.my_app.location
  preview_environments = ["at23"]
  staticwebapp_config  = file("${path.module}/staticwebapp.config.json")

  api_name                               = "my-app-api"
  container_registry_resource_group_name = var.container_registry_resource_group_name
  container_registry_subscription_id     = var.container_registry_subscription_id
  api_image                              = "my-app-api"
  api_args                               = ["serve", "--addr", ":8080"]

  api_env        = { LOG_LEVEL = "info" }
  api_secrets    = { "api-key" = random_password.api_key.result }
  api_secret_env = { API_KEY = "api-key" }
}
```

Without `api_name`, the Static Web App serves only the pages deployed to it,
and none of the `api_*` and `container_*` variables are used:

```hcl
module "reports" {
  source = "../modules/static-web-app"

  name                 = "my-reports"
  resource_group_name  = azurerm_resource_group.my_reports.name
  location             = azurerm_resource_group.my_reports.location
  preview_environments = ["tt02"]
  staticwebapp_config  = file("${path.module}/staticwebapp.config.json")
}
```

The root module must configure the `azurerm`, `azuread`, `azapi` and `time`
providers, also without `api_name`. Outputs:

| Output | What it is |
| --- | --- |
| `id`, `name` | The Static Web App. |
| `url`, `default_host_name` | The address of production. |
| `host_names` | The host name of each environment, `production` and the preview environments. |
| `api` | For each environment, the name of its container app and the container app's own address, `fqdn`, which answers 401. Empty without `api_name`. |
| `api_identity_principal_id` | The identity of the container apps, for giving them access to more. Null without `api_name`. |
| `client_id` | The app registration people sign in with. |

## The page

The module makes the Static Web App, not what is in it: the page is deployed
with `swa deploy`, from a workflow or a job, with the deployment token of the
Static Web App. Its `staticwebapp.config.json` turns on sign-in with Entra and
names the app settings, as testudo web's,
`infra/testudo-web/staticwebapp.config.json`, does:

```json
"auth": {
  "identityProviders": {
    "azureActiveDirectory": {
      "registration": {
        "openIdIssuer": "https://login.microsoftonline.com/<tenant>/v2.0",
        "clientIdSettingName": "AZURE_CLIENT_ID",
        "clientSecretSettingName": "AZURE_CLIENT_SECRET"
      }
    }
  }
}
```

A route that requires the role `authenticated` for `/*` keeps out everyone
who has not signed in, `/api` included.

## Things to know

- **Preview environments.** A named preview environment is made by the first
  deploy to it, and linking its container app fails until then. With
  `staticwebapp_config`, the module makes it: at the apply that adds an
  environment, it deploys a page there with that config before it links the
  container app. Without it, the environment must be deployed to before it is
  added to `preview_environments`. Its address is
  `<name>-<env>.<region>.<rest of the production host name>`, which the module
  works out for the redirect URIs and `host_names`.
- **Sign-in from the start.** A Static Web App without a
  `staticwebapp.config.json` lets anyone in, so its `/api` leads anyone to
  the container app, and anyone may read the pages of one without `/api`. The page the module deploys with `staticwebapp_config`
  closes that gap until the app's own first deploy, which must bring the same
  config. Leave it null for an app whose environments already have its pages,
  such as testudo web, or the apply replaces them with the page. It runs once
  for each environment, with the swa CLI version in `placeholder.tf`, and
  needs bash and Node where Terraform applies. Each deploy runs with a home of
  its own, since the swa CLI downloads its deploy binary there, and deploys to
  several environments at once would write over each other's download.
  Terraform hides the output of a deploy that succeeds, since the deployment
  token is in its environment.
- **Admin consent.** Users in the tenant can't consent to apps, so signing in
  to a new Static Web App says "Approval required" until an Entra admin, such
  as a Cloud Application Administrator, grants admin consent to its app
  registration: App registrations, the app registration (named like the Static
  Web App, or `app_registration_name`), API permissions, Grant admin consent.
  The module lists the permissions the sign-in asks for, openid, profile and
  email from Microsoft Graph, with their IDs read from Microsoft Graph's
  service principal in the tenant, so that grants exactly them. Terraform can't
  grant it: the deployer would need the right to grant consent in Entra. A
  user who gets the page can also send a request for approval from it.
- **The image.** Terraform starts the container apps on `<api_image>:latest`,
  which must be in the registry before the first apply. After that, Terraform
  leaves the image alone, and the app's deploy workflow moves every container
  app to the image it built, pinned by digest, with
  `az containerapp update --image`. The workflow Deploy the Playwright report
  server, `.github/workflows/deploy-playwright-report-server.yml`, is one to
  start from.
- **The registry.** The registry `altinnplatformvalidationtests` is in another
  subscription than the resources, which the `azurerm` provider can't read
  from. So the module doesn't look it up: it builds the registry's ID from
  `container_registry_subscription_id`,
  `container_registry_resource_group_name` and `container_registry_name`, and
  its address from the name, `<name>.azurecr.io`.
- **Secrets.** A value in `api_secrets` is stored in the Terraform state, as
  the app registration's password is. A secret that must stay out of it goes
  in Key Vault, with `api_key_vault_id` and `api_key_vault_secrets`, as
  testudo's configuration does. Write that secret outside Terraform, and give
  its versionless ID as `<vault_uri>secrets/<name>`: an
  `azurerm_key_vault_secret` puts the value of the latest version in the
  state at every refresh, even with `ignore_changes = [value]`. The app
  fetches a new version within 30 minutes. The module gives the identity an access policy on the vault, so the
  vault must have no `access_policy` blocks of its own: give other access
  policies as `azurerm_key_vault_access_policy` resources too. With
  `api_secret_volume_path`, every secret is a file named after the secret. A
  secret name can't have a dot, so the file has no extension.
- **The link.** An environment links one container app, and a container app
  can be linked to only one environment, so each environment has its own.
  Linking also turns on sign-in for the container app, outside Terraform, so
  it answers 401 at its own address and only takes requests that come through
  the Static Web App. A request through the Static Web App times out after 45
  seconds.
- **Scale to zero.** With `api_min_replicas` 0, nothing runs or is paid while
  nobody uses the app. The first request after that waits a few seconds for a
  replica to start.
- **The deployer.** The deploy workflows sign in as the service principal of
  the GitHub environment `test`, which has Contributor on the subscription.
  That lets it update the container apps, read the deployment token and join
  the Container Apps environment, so the module gives it no role.
- **Applying.** Applying needs Contributor on the subscription, Owner or User
  Access Administrator on the registry for AcrPull, the right to make app
  registrations in Entra, and the right to read Microsoft Graph's service
  principal there, which planning needs too. With `staticwebapp_config`, also
  bash and Node.

## Add an app

For an app with only pages, call the module without `api_name` in the app's
own root, with `staticwebapp_config`, and deploy the pages with the deployment
token, as the Cucumber TT02 workflow does. For an app with an `/api`:

1. Add a Dockerfile in `infra/images/<app>` for the app behind `/api`, and a
   workflow that builds it, deploys it to its container apps, and deploys the
   page with `swa deploy`.
2. Call the module in the app's own root, and apply it once the image has been
   pushed as `latest`.
3. Add the app to the table in [infra/container-apps](../../container-apps/README.md).
