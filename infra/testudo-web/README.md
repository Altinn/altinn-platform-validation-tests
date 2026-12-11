# testudo web in Azure

The [web page for testudo](../../helpers/testudo-web/README.md), with
[testudo serve](../../helpers/testudo/README.md#api) behind it. Anyone in the
tenant may use it, after signing in with Entra.

```text
browser ──► Static Web App testudo-web ──── /api/* ────► container app testudo
            the page, Entra sign-in                      testudo serve --path-prefix /api
```

[testudo serve in the cluster](../k8s/testudo/README.md) runs the same image,
deployed by the same workflow. The K6 tests there call it directly, and members
of `AltinnPlatform-K6-Cluster-Testudo-Users` can port-forward to it.

The container app runs in the Container Apps environment the container apps of
this repository share, made in [infra/container-apps](../container-apps/README.md).

| File | What it makes |
| --- | --- |
| `base.tf` | The resource group `testudo-rg`, and the Key Vault with the configuration of testudo serve. |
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

You need Contributor on the subscription, Owner or User Access Administrator
on the registry, for the role assignment that lets testudo serve pull its
image, and the right to make app registrations in Entra. Apply
[infra/container-apps](../container-apps/README.md) first.

The Deploy testudo workflow signs in as the service principal of the GitHub
environment `test`, which has Contributor on the subscription, so nothing here
gives it a role.

1. Give the variables that have no value in the repository, for example as
   environment variables:

   | Variable | Value |
   | --- | --- |
   | `TF_VAR_tenant_id`, `TF_VAR_subscription_id` | The tenant and subscription, as for `infra/playwright`. |
   | `TF_VAR_container_registry_resource_group_name`, `TF_VAR_container_registry_subscription_id` | The resource group and subscription of the registry `altinnplatformvalidationtests`, which is in another subscription than the resources. |

2. Apply:

   ```bash
   cd infra/testudo-web
   terraform init
   terraform apply
   ```

3. Set the configuration. Terraform makes the Key Vault secret
   `testudo-config` with a placeholder, and does not touch its value after
   that, so the keys are never in the Terraform state. Use the same file as
   for the Secret in the cluster, see
   [The Secret](../k8s/testudo/README.md#the-secret):

   ```bash
   az keyvault secret set --vault-name testudo-kv-6546 --name testudo-config \
     --file path/to/.testudo.yaml
   ```

   Container Apps fetches the new version within 30 minutes. testudo serve
   reads the file only when it starts, so restart it after that:

   ```bash
   az containerapp revision restart --name testudo --resource-group testudo-rg \
     --revision "$(az containerapp show --name testudo --resource-group testudo-rg --query properties.latestRevisionName --output tsv)"
   ```

4. Run the [Deploy testudo](../../.github/workflows/deploy-testudo.yml)
   workflow, or merge a change it runs for. It moves the container app to the
   image built from main and uploads the page. The page is at the address in
   the output `page_url`:

   ```bash
   terraform output page_url
   ```

Apply at least once a year: the app registration's password is renewed when
Terraform is applied a year or more after the last time, and the Static Web
App gets the new one in its app settings.

## Limits

- The Static Web App gives up on a request to the API after 45 seconds. A
  find that takes longer, such as many organizations with person roles, fails
  in the page; use the `testudo find` command, or testudo serve in the
  cluster, for those.
- The configuration is in two places, the Secret in the cluster and the Key
  Vault secret here. Change both.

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
