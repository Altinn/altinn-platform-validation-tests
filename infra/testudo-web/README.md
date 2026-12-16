# testudo web in Azure

The [web page for testudo](../../helpers/testudo-web/README.md), with
[testudo serve](../../helpers/testudo/README.md#api) behind it. Anyone in the
tenant may use it, after signing in with Entra.

```text
browser ──► Static Web App testudo-web ──── /api/* ────► container app testudo
            the page, Entra sign-in                      testudo serve --path-prefix /api
```

The container app runs the testudo-server image, with the server build of
testudo, which has only `serve` and `version`.
[testudo serve in the cluster](../k8s/testudo/README.md) runs the testudo
image, with the full build, deployed by the same workflow. The K6 tests there
call it directly, and members of `AltinnPlatform-K6-Cluster-Testudo-Users` can
port-forward to it.

The container app runs in the Container Apps environment the container apps of
this repository share, made in [infra/container-apps](../container-apps/README.md).

| File | What it makes |
| --- | --- |
| `base.tf` | The resource group `testudo-rg`, and the Key Vault the configuration of testudo serve is kept in. The Deploy testudo workflow writes the configuration, not Terraform. |
| `web.tf` | The Static Web App `testudo-web`, the app registration `testudo-web` it signs people in with, and testudo serve behind it as the container app `testudo`, made with the [Static Web App module](../modules/static-web-app/README.md). |
| `staticwebapp.config.json` | Sign-in for the whole page, `/api` included. The workflow puts the tenant into it. |

## How it fits together

- The Static Web App serves the page and requires sign-in for everything,
  `/api` included. Sign-in with GitHub, which Static Web Apps also offers, is
  turned off in `staticwebapp.config.json`, so only accounts in the tenant
  get in.
- Requests for `/api/*` go on to the container app, with `/api` still on the
  path, so testudo serve runs with `--path-prefix /api`. The page has
  `{"apiUrl": "/api"}` in `config.json`: the API is on the page's own origin,
  so CORS does not come into it.
- Linking the container app to the Static Web App sets up sign-in on the
  container app, outside Terraform, so it answers only requests that come
  through the Static Web App. Its own address answers 401.
- The container app scales to zero: no replica runs, and nothing is paid for
  it, while nobody uses the page. The first request after a quiet spell waits
  a few seconds for a replica to start.

## Set it up

The [Terraform testudo web](../../.github/workflows/terraform-testudo-web.yml)
workflow plans this on a pull request that changes it or the
[Static Web App module](../modules/static-web-app/README.md), and plans and
applies it when the pull request is merged. It calls the
[Terraform workflow](../../.github/workflows/terraform.yml), as
[infra/container-apps](../container-apps/README.md#apply) does, with the same
GitHub environments and secrets. The registry `altinnplatformvalidationtests`
is in the subscription of the state, so the workflow gives
`AZURE_STATE_SUBSCRIPTION_ID` as its subscription, and its resource group is
the default of `container_registry_resource_group_name`.

Before the first apply:

- Apply [infra/container-apps](../container-apps/README.md), which makes the
  environment the container app runs in.
- Have `testudo-server:latest` in the registry, which the container app
  starts on. The "Build and push k6 and testudo images" workflow pushes it on
  main.
- Give the service principal of the GitHub environment `test`, which
  applies, what it needs besides Contributor on the subscription and access
  to the state:
  - The Microsoft Graph application permission
    `Application.ReadWrite.OwnedBy`, which an admin must grant, to make the
    app registration `testudo-web`, its service principal and its password.
    It owns what it makes, so that is enough to read and change them later.
  - Owner or User Access Administrator on the registry, for the AcrPull role
    that lets testudo serve pull its image.
- The service principal of `dev`, which plans, must be able to read all of
  this. If it isn't the same as the one of `test`, it also needs
  `Application.Read.All`.
- Set the GitHub secret `TESTUDO_CONFIG_BASE64`, see
  [The configuration](#the-configuration).

The Deploy testudo workflow signs in as the service principal of `test`
too, which has Contributor on the subscription, so nothing here gives it a
role. The Key Vault gives it an access policy, to write the configuration.

After the first apply, run the
[Deploy testudo](../../.github/workflows/deploy-testudo.yml) workflow. It
writes the configuration to the Key Vault, moves the container app to the
image built from main and uploads the page. The page is at the address in the
output `page_url` of the apply.

On a new setup the Key Vault secret `testudo-config` does not exist until
Deploy testudo has written it, and the container app refers to it. If the
first apply fails at the container app for that reason, run Deploy testudo,
whose Azure job writes the configuration before it fails at the missing
container app, and apply again.

Run the Terraform testudo web workflow by hand at least once a year: the app
registration's password is renewed when Terraform is applied a year or more
after the last time, and the Static Web App gets the new one in its app
settings.

By hand, with the rights above, the same state is used:

```bash
export TF_VAR_tenant_id=... TF_VAR_subscription_id=...
export TF_VAR_container_registry_subscription_id=...  # the subscription of the state
cd infra/testudo-web
terraform init
terraform plan
```

## The configuration

testudo serve reads its configuration from the environment variable
`TESTUDO_CONFIG_BASE64`: the same file as for the Secret in the cluster, see
[The Secret](../k8s/testudo/README.md#the-secret), base64 encoded. The
container app gets it from the Key Vault secret `testudo-config`, which the
Deploy testudo workflow writes from the GitHub secret `TESTUDO_CONFIG_BASE64`
of the environment `test`. Terraform does not manage that secret: the
`azurerm` provider reads the value of a Key Vault secret it manages into the
state at every refresh, even when changes to the value are ignored, so the
keys would end up in the state.

To change the configuration, set the GitHub secret, and then run Deploy
testudo:

```bash
base64 -w 0 path/to/.testudo.yaml | gh secret set TESTUDO_CONFIG_BASE64 --env test --repo Altinn/altinn-platform-validation-tests
```

```powershell
[Convert]::ToBase64String([IO.File]::ReadAllBytes("path\to\.testudo.yaml")) | gh secret set TESTUDO_CONFIG_BASE64 --env test --repo Altinn/altinn-platform-validation-tests
```

The workflow writes the secret to the Key Vault as it is, every time it runs,
and makes the Key Vault secret if it is missing. Container Apps fetches the new version within 30 minutes, and then restarts
testudo serve by itself, since the secret is in an environment variable. A
value testudo cannot read shows up there, in the logs of the container app.

## Limits

- The Static Web App gives up on a request to the API after 45 seconds. A
  find that takes longer, such as many organizations with person roles, fails
  in the page; use the `testudo find` command, or testudo serve in the
  cluster, for those.
- The configuration is in two places, the Secret in the cluster and the
  GitHub secret `TESTUDO_CONFIG_BASE64` here. Change both.
- A change to the configuration takes effect within 30 minutes, not at once,
  since Container Apps fetches a new version of a Key Vault secret only that
  often.

## Logs

testudo serve logs each request and what it fetched:

```bash
az containerapp logs show --name testudo --resource-group testudo-rg --follow
```

Older logs are in the shared Log Analytics workspace
`validation-tests-apps-logs`, for 30 days.

## What it costs

| Resource | Price |
| --- | --- |
| Static Web App, Standard plan | About 9 USD a month, whether it is used or not. |
| Container app | Per second a replica runs. 0.25 vCPU and 0.5 GiB for about 200 hours a month are free for each subscription, shared with the other container apps in it. Unused, it costs nothing. |
| Log Analytics, shared | Per GB of logs. testudo serve logs little. |
| Key Vault | Per 10 000 reads, which testudo serve does a few of. |
