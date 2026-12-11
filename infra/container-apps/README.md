# Container apps

The Container Apps environment `validation-tests-apps` that the container apps
of this repository share, and the Log Analytics workspace
`validation-tests-apps-logs` their logs go to, in the resource group
`validation-tests-container-apps-rg`.

Each app is behind a Static Web App, and made in its own root with the
[Static Web App module](../modules/static-web-app/README.md), which looks the
environment up by name and says how to add an app:

| App | Root |
| --- | --- |
| `testudo`, testudo serve behind the testudo web page | `infra/testudo-web` |
| `playwright-report-server` and `playwright-report-server-<environment>`, the report servers behind the Playwright reports | `infra/playwright` |

An app's address is its name followed by the environment's domain,
`terraform output default_domain`, for example
`https://testudo.<default domain>`.

Neither the environment nor the workspace costs anything by itself. The apps
are paid for by the second while a replica runs, and the logs by the GB.

The deploy workflows sign in as the service principal of the GitHub
environment `test`. It has Contributor on the subscription, which lets it
change the apps and join their environment, so no role is given here.

## Apply

The [Terraform container apps](../../.github/workflows/terraform-container-apps.yml)
workflow plans this on a pull request that changes it, and posts the plan on
the pull request. When the pull request is merged, it plans again and applies
that plan. It uses the Terraform actions of altinn-platform:

| Job | GitHub environment | Does |
| --- | --- | --- |
| Plan | `plan`, which every branch may use | Plans. On main, it also stores the plan file beside the state. |
| Apply | `test`, which only main may use | Applies the stored plan file, on main only. |

The state is in the container `tfstates` of the storage account
`terraformstate5511`, in another subscription than the resources, under
`github.com/altinn/altinn-platform-validation-tests/environments/test/container-apps.tfstate`,
as `providers.tf` says. Both environments need these secrets:

| Secret | Value |
| --- | --- |
| `AZURE_CLIENT_ID`, `AZURE_TENANT_ID` | The service principal of the environment. |
| `AZURE_SUBSCRIPTION_ID` | The subscription of the resources. |
| `AZURE_STATE_SUBSCRIPTION_ID` | The subscription of `terraformstate5511`. |

Both service principals must be able to read and write blobs in the container
`tfstates`, for example with Storage Blob Data Contributor: a plan locks the
state, and on main the plan file is stored, fetched and deleted there. The one
of `plan` must also be able to read everything the plan refreshes, and the one
of `test` has Contributor on the subscription of the resources.

Apply this before the roots of the apps, which need the environment to exist.

By hand, with Contributor on the subscription, the same state is used:

```bash
export TF_VAR_subscription_id=...
cd infra/container-apps
terraform init
terraform plan
```
