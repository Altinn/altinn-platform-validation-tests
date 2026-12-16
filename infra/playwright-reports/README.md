# Playwright reports in Azure

The HTML reports of the [Playwright tests](../../playwright/README.md) that
the runner in the k6 cluster uploads after a run where tests failed, and the
[report server](../../helpers/playwright-report-server/README.md) behind them,
which serves their screenshots, videos and traces. Anyone in the tenant may
read them, after signing in with Entra.

```text
runner ── report (swa deploy) ──► Static Web App playwright-reports ── /api/* ──► container app playwright-report-server[-<env>]
       ── files (azcopy) ───────► storage account playwrightreports6546 ◄────────── reads the files with the storage key
```

The report servers run in the Container Apps environment the container apps
of this repository share, made in
[infra/container-apps](../container-apps/README.md). Everything else is in the
resource group `playwright-reports-rg`.

| File | What it makes |
| --- | --- |
| `base.tf` | The resource group `playwright-reports-rg`, and the storage account `playwrightreports6546` with the blob container `playwright-artifacts` for the files of the reports, deleted after 30 days. |
| `reports.tf` | The Static Web App `playwright-reports`, the app registration `playwright-reports` it signs people in with, and a report server for each environment of it, made with the [Static Web App module](../modules/static-web-app/README.md). |

## How it fits together

- A run in prod goes to production, and a run in another environment goes to
  the preview environment of that name, such as `at23`. Each environment has
  its own report server behind `/api`, `playwright-report-server` in
  production and `playwright-report-server-<environment>` in a preview
  environment.
- The runner uploads the files of the report to `playwright-artifacts` as the
  service principal `adminservicestest-k6tests-playwrightreporter`, with
  workload identity, and the report itself with `swa deploy` and the Static
  Web App's deployment token. That service principal, its federated
  credential, the service account `playwright-reporter-sa` and its Storage
  Blob Data Contributor on `playwright-artifacts` are made in altinn-platform,
  in
  [k6_tests_rg_workload_identity.tf](https://github.com/Altinn/altinn-platform/blob/main/infrastructure/adminservices-test/altinn-monitor-test-rg/k6_tests_rg_workload_identity.tf),
  which looks the storage account and the container up by name. Rename them
  there too. The report asks for its files at
  `/api/getreport/<file>`, so the browser gets them through the Static Web
  App, and the storage account needs no CORS.
- The Static Web App requires sign-in. The `staticwebapp.config.json` the
  runner deploys with must name `AZURE_CLIENT_ID` and `AZURE_CLIENT_SECRET`
  as `clientIdSettingName` and `clientSecretSettingName`: the app settings the
  module gives the Static Web App.
- Linking a report server to its environment sets up sign-in on it, outside
  Terraform, so it answers only requests that come through the Static Web
  App. Its own address answers 401.
- The report servers scale to zero, so nothing runs while nobody opens a
  report. The first file after a quiet spell waits a few seconds for a
  replica to start.

## Set it up

The [Terraform Playwright reports](../../.github/workflows/terraform-playwright-reports.yml)
workflow plans this on a pull request that changes it or the
[Static Web App module](../modules/static-web-app/README.md), and plans and
applies it when the pull request is merged. It calls the
[Terraform workflow](../../.github/workflows/terraform.yml), as
[infra/testudo-web](../testudo-web/README.md#set-it-up) does, with the same
GitHub environments and secrets.

Before the first apply:

- Have `playwright-report-server:latest` in the registry, which the report
  servers start on. The
  [Deploy the Playwright report server](../../.github/workflows/deploy-playwright-report-server.yml)
  workflow pushes it when the report server changes on main. If the first
  apply gets to the report server before the image is there, run the
  Terraform Playwright reports workflow again once it is.
- Give the service principal of the GitHub environment `test`, which applies,
  what it needs besides Contributor on the subscription and access to the
  state, as for testudo web:
  - The Microsoft Graph application permission
    `Application.ReadWrite.OwnedBy`, to make the app registration
    `playwright-reports`.
  - Owner or User Access Administrator on the registry, for the AcrPull role
    that lets the report servers pull their image.

After the first apply, the reports are at the addresses in the output
`report_urls`. Then give the runner's service principal its role on
`playwright-artifacts` in altinn-platform, see above. Get the deployment token
the runner uploads with:

```bash
az staticwebapp secrets list --name playwright-reports --resource-group playwright-reports-rg --query properties.apiKey --output tsv
```

### Preview environments

`preview_environments` starts empty, so there is only production. The first
deploy to an environment makes it, and only then can a report server be
linked to it. The runner deploys a report only when a run fails, so don't wait
for it: make each environment with a first deploy of any page, with the
deployment token above:

```bash
mkdir -p placeholder && echo '<p>No report yet.</p>' > placeholder/index.html
npx @azure/static-web-apps-cli deploy ./placeholder --deployment-token "$TOKEN" --env at23
```

Then add the environment to the default of `preview_environments` in
`variables.tf`. The apply makes its report server, links it, and adds its
address to the app registration.

### By hand

Run the Terraform Playwright reports workflow by hand at least once a year:
the app registration's password is renewed when Terraform is applied a year
or more after the last time, and the Static Web App gets the new one in its
app settings.

By hand, with the rights above, the same state is used:

```bash
export TF_VAR_tenant_id=... TF_VAR_subscription_id=...
export TF_VAR_container_registry_subscription_id=...  # the subscription of the state
cd infra/playwright-reports
terraform init -backend-config="subscription_id=..."  # the subscription of the state
terraform plan
```

## Logs

A report server logs when it starts, and each file it fails to serve:

```bash
az containerapp logs show --name playwright-report-server --resource-group playwright-reports-rg --follow
```

Older logs are in the shared Log Analytics workspace
`validation-tests-apps-logs`, for 30 days.

## What it costs

| Resource | Price |
| --- | --- |
| Static Web App, Standard plan | About 9 USD a month, whether it is used or not. |
| Container apps | Per second a replica runs. 0.25 vCPU and 0.5 GiB for about 200 hours a month are free for each subscription, shared with the other container apps in it. Unused, they cost nothing. |
| Storage account | Per GB stored, and per read and write. The files are deleted after 30 days. |
| Log Analytics, shared | Per GB of logs. |
