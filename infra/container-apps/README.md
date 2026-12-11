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
| `testudo`, testudo serve behind the testudo web page | [infra/testudo-web](../testudo-web/README.md) |
| `playwright-report-server` and `playwright-report-server-<environment>`, behind the Playwright reports | [infra/playwright](../playwright/main.tf), see [the report server](../../helpers/playwright-report-server/README.md) |

An app's address is its name followed by the environment's domain,
`terraform output default_domain`, for example
`https://testudo.<default domain>`.

Neither the environment nor the workspace costs anything by itself. The apps
are paid for by the second while a replica runs, and the logs by the GB.

The deploy workflows sign in as the service principal of the GitHub
environment `test`. It has Contributor on the subscription, which lets it
change the apps and join their environment, so no role is given here.

## Apply

You need Contributor on the subscription.

```bash
export TF_VAR_subscription_id=...
cd infra/container-apps
terraform init
terraform apply
```

Apply this before the roots of the apps, which need the environment to exist.
