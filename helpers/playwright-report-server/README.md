# Playwright report server

Serves the files of the Playwright reports, such as screenshots, videos and
traces, from the blob container `playwright-artifacts` in the storage account
`playwrightartifacts6546`, where
[`run-playwright-tests.sh`](../../infra/playwright/run-playwright-tests.sh)
uploads them. The report itself, on the Static Web App
`playwright-reports-webapp`, asks for `/api/getreport/<file>`, and the Static
Web App passes that on to the report server, with `/api` still on the path.

Each environment of the Static Web App, production and the preview
environments `at23` and `tt02`, has a report server of its own, since an
environment links one backend, and a container app can be linked to only one
place:

| Environment | Container app |
| --- | --- |
| production | `playwright-report-server` |
| `at23`, `tt02` | `playwright-report-server-<environment>` |

They run in the Container Apps environment the container apps of this
repository share, [infra/container-apps](../../infra/container-apps/README.md), and
scale to zero, so they cost nothing while nobody opens a report. Linking makes
them answer only requests that come through the Static Web App; their own
addresses answer 401. They are made with the Static Web App, in
[`infra/playwright/main.tf`](../../infra/playwright/main.tf), by the
[Static Web App module](../../infra/modules/static-web-app/README.md).

| Setting | Value |
| --- | --- |
| `AZURE_STORAGE_ACCOUNT` | The storage account with the files. |
| `AZURE_STORAGE_KEY` | Its key. |
| `AZURE_STORAGE_CONTAINER` | The blob container with the files. |
| `PORT` | The port to listen on, 8080 by default. |

## Deploy

The [Deploy the Playwright report server](../../.github/workflows/deploy-playwright-report-server.yml)
workflow builds the image from [its Dockerfile](../../infra/images/playwright-report-server/Dockerfile)
when the report server changes on main, and moves the report servers to
it, pinned by digest. It also pushes the image as `latest`, which Terraform
gives a report server it makes.

Run it on your own machine:

```bash
cd helpers/playwright-report-server
go test ./...
AZURE_STORAGE_ACCOUNT=playwrightartifacts6546 AZURE_STORAGE_KEY=... AZURE_STORAGE_CONTAINER=playwright-artifacts go run .
curl -o screenshot.png localhost:8080/api/getreport/<file>.png
```

## Moving from the function apps

The report server used to run as Azure Functions, one function app for each
environment, published by hand and linked to the preview environments by hand.
To move to the container apps, once:

1. Apply [infra/container-apps](../../infra/container-apps/README.md).
2. Run the Deploy the Playwright report server workflow, or merge, so the image
   `playwright-report-server:latest` exists. It warns that the report servers
   are not found, since they do not exist yet.
3. Detach the function apps from the four environments, and delete the
   preview environment `at22`, since Playwright no longer runs in at22. An
   environment has only one backend, and the preview environments were linked
   by hand, outside Terraform. Production is detached here too, so Terraform
   does not remove the old link and add the new one at the same time. From
   here until step 4 is done, the files in the reports do not load.

   ```bash
   site="/subscriptions/<subscription>/resourceGroups/playwright-rg/providers/Microsoft.Web/staticSites/playwright-reports-webapp"
   for env in default at22 at23 tt02; do
     for app in $(az rest --method get --url "https://management.azure.com$site/builds/$env/userProvidedFunctionApps?api-version=2024-04-01" --query "value[].name" --output tsv); do
       az rest --method delete --url "https://management.azure.com$site/builds/$env/userProvidedFunctionApps/$app?api-version=2024-04-01"
     done
   done
   az rest --method delete --url "https://management.azure.com$site/builds/at22?api-version=2024-04-01"
   ```

4. Apply `infra/playwright`, with `TF_VAR_container_registry_resource_group_name`
   and `TF_VAR_container_registry_subscription_id` set to the resource group
   and subscription of the registry `altinnplatformvalidationtests`, which is
   in another subscription than the resources. You need Contributor on the subscription, Owner or User Access
   Administrator on the registry, for the role assignment that lets the report
   servers pull their image, and the right to make app registrations in Entra.
   It deletes the function apps, their plans and their storage accounts, makes
   the three report servers and links each to its environment. It keeps the
   Static Web App, with its addresses, deployment token and preview
   environments, but replaces its app registration, `playwrightreports-app`,
   with a new one of the same name, without the sign-in address of `at22`. The
   app settings get the new client ID and secret themselves, so the Key Vault
   `playwright-keyvault-6546`, which only held them, is deleted. Everyone signs
   in again.
5. Point the [sanity check](../../K6/api/tests/sanity-checks/function-apps-return-401.js)
   at the new addresses, from `terraform output report_server_fqdns`.
