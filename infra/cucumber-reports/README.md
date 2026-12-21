# Cucumber reports in Azure

The HTML reports of the [Cucumber tests](../../e2e/cucumber/README.md), which
the [Cucumber TT02](../../.github/workflows/cucumber-tt02.yml) workflow
deploys after every run on main. Anyone in the tenant may read them, after
signing in with Entra.

```text
Cucumber TT02 ── report (swa deploy --env tt02) ──► Static Web App cucumber-reports, preview environment tt02
```

| File | What it makes |
| --- | --- |
| `base.tf` | The resource group `cucumber-reports-rg`. |
| `reports.tf` | The Static Web App `cucumber-reports`, and the app registration `cucumber-reports` it signs people in with, made with the [Static Web App module](../modules/static-web-app/README.md), without `/api`. |
| `staticwebapp.config.json` | Sign-in for every environment, with `__TENANT_ID__` for the tenant. |

## How it fits together

- The HTML report is one file, with the screenshots of failed scenarios in
  it, so the Static Web App needs no report server behind `/api` and no
  storage account, as the [Playwright reports](../playwright-reports/README.md)
  do.
- The tests run against tt02 only, for now, and its report goes to the
  preview environment `tt02`. Production is kept for prod, as in the
  Playwright reports. A new environment is added to `preview_environments`,
  and the apply that adds it deploys a page there that requires sign-in.
- Each report replaces the last one in its environment, also when a scenario
  failed. Only the latest report is kept.
- The workflow deploys with the deployment token of the Static Web App, which
  it reads with `az staticwebapp secrets list` as the service principal of the
  GitHub environment `test`, so the token is not kept in GitHub. That
  environment is only for main, so the workflow runs only on main.
- Every environment requires sign-in, with `staticwebapp.config.json`, and
  only accounts in the tenant get in. The workflow deploys every report with
  the same config, so a report never replaces it with none.

## Before the first report

1. Merge, so the Terraform Cucumber reports workflow applies this on main. It
   makes the Static Web App and deploys the placeholder page to production and
   to `tt02`.
2. Ask an Entra admin to grant admin consent to the app registration
   `cucumber-reports`. Until then, signing in says "Approval required", see
   the [module](../modules/static-web-app/README.md#things-to-know).
3. Run Cucumber TT02 by hand on main, or wait for the next weekday morning.

The address of each environment is in the output `report_urls`.
