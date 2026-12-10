# Container apps

The Container Apps environment `validation-tests-apps` that the container apps
of this repository share, and the Log Analytics workspace
`validation-tests-apps-logs` their logs go to, in the resource group
`validation-tests-container-apps-rg`.

Each app is made in its own root, which looks the environment up by name:

| App | Root |
| --- | --- |
| `testudo`, testudo serve behind the testudo web page | [infra/testudo-web](../testudo-web/README.md) |
| `playwright-report-server` and `playwright-report-server-<environment>`, behind the Playwright reports | [infra/playwright](../playwright/report-server/README.md) |

An app's address is its name followed by the environment's domain,
`terraform output default_domain`, for example
`https://testudo.<default domain>`.

Neither the environment nor the workspace costs anything by itself. The apps
are paid for by the second while a replica runs, and the logs by the GB.

The service principal of the GitHub environment `test`, which the deploy
workflows sign in as, gets Contributor on the environment: changing a container
app needs join on its environment. Each app's root lets it change the app
itself.

## Apply

You need Owner, or User Access Administrator, on the subscription, for the
role assignment.

```bash
export TF_VAR_subscription_id=...
export TF_VAR_deployer_object_id=...   # the service principal of the GitHub environment test
cd infra/container-apps
terraform init
terraform apply
```

Apply this before the roots of the apps, which need the environment to exist.
