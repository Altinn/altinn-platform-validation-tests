# Container apps

The Container Apps environment `validation-tests-apps` that the container apps
of this repository share, and the Log Analytics workspace
`validation-tests-apps-logs` their logs go to, in the resource group
`validation-tests-container-apps-rg`.

Each app is behind a Static Web App, and made in its own root with the Static
Web App module, `infra/modules/static-web-app`, which looks the environment up
by name and says how to add an app:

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
workflow plans this on a pull request that changes it, and plans and applies it
when the pull request is merged. It calls the
[Terraform workflow](../../.github/workflows/terraform.yml) of this
repository, which any root can call:

| Job | GitHub environment | Does |
| --- | --- | --- |
| Plan | `dev`, which every branch may use once a reviewer approves the run | Checks the formatting, validates, and plans without locking the state. The result is in the run's summary, the plan in the job's log. |
| Apply | `test`, which only main may use | On main only: plans again, with the state locked, and applies that plan. |

The state is where the backend block in `providers.tf` says, in the storage
account `terraformstate5511`, which is in another subscription than the
resources. Both environments need these secrets:

| Secret | Value |
| --- | --- |
| `AZURE_CLIENT_ID`, `AZURE_TENANT_ID` | The service principal of the environment. |
| `AZURE_SUBSCRIPTION_ID` | The subscription of the resources. |
| `AZURE_STATE_SUBSCRIPTION_ID` | The subscription of `terraformstate5511`. |

Each service principal needs:

- A federated credential for its environment, with the subject
  `repo:Altinn/altinn-platform-validation-tests:environment:<name>`.
- Storage Blob Data Contributor on the storage account `terraformstate5511`.
  With Entra ID auth the backend only calls the blob service, so no role on
  the subscription of the state is needed. The plan job only reads the state,
  so Storage Blob Data Reader is enough for `dev`.
- Access to the resources: `dev` must be able to read everything the plan
  refreshes, and `test` has Contributor on the subscription of the resources.

Apply this before the roots of the apps, which need the environment to exist.

By hand, with Contributor on the subscription and Storage Blob Data Contributor
on `terraformstate5511`, the same state is used:

```bash
export TF_VAR_subscription_id=...
cd infra/container-apps
terraform init
terraform plan
```
