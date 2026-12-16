# Playwright report server

Serves the files of the Playwright reports, such as screenshots, videos and
traces, from the blob container `playwright-artifacts` in the storage account
`playwrightreports6546`, where the Playwright runner uploads them. Playwright
calls these files attachments. The report itself, on the Static Web App
`playwright-reports`, asks for `/api/attachments/<file>`, since the runner sets
`PLAYWRIGHT_HTML_ATTACHMENTS_BASE_URL` to the report's address followed by
`/api/attachments/`. The Static Web App passes that on to the report server,
with `/api` still on the path.

Each environment of the Static Web App, production and each preview
environment, has a report server of its own, since an environment links one
backend, and a container app can be linked to only one place:

| Environment | Container app |
| --- | --- |
| production | `playwright-report-server` |
| a preview environment, such as `at23` | `playwright-report-server-<environment>` |

They run in the Container Apps environment the container apps of this
repository share, [infra/container-apps](../../infra/container-apps/README.md), and
scale to zero, so they cost nothing while nobody opens a report. Linking makes
them answer only requests that come through the Static Web App; their own
addresses answer 401. They are made with the Static Web App, in
[infra/playwright-reports](../../infra/playwright-reports/README.md), by the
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
when the report server changes on main, and moves every report server in
`playwright-reports-rg` to it, pinned by digest. It also pushes the image as
`latest`, which Terraform gives a report server it makes.

Run it on your own machine:

```bash
cd helpers/playwright-report-server
go test ./...
AZURE_STORAGE_ACCOUNT=playwrightreports6546 AZURE_STORAGE_KEY=... AZURE_STORAGE_CONTAINER=playwright-artifacts go run .
curl -o screenshot.png localhost:8080/api/attachments/<file>.png
```
