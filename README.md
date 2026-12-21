# altinn-platform-validation-tests

Tests and tools that validate the Altinn platform in its test environments.

## Projects

- [K6](K6/README.md): API and browser tests in k6, run on a schedule in Kubernetes and reported to Grafana. Start here if you write K6 tests.
- [playwright](playwright/README.md): end-to-end tests of the Altinn web pages.
- [cucumber](cucumber/README.md): Gherkin scenarios for the Altinn web pages, run with Cucumber.
- [felles](felles/README.md): the page objects, environments, test users and API clients that playwright and cucumber share.
- [helpers/testudo](helpers/testudo/README.md): CLI and API that finds test data in Tenor and Register, and generates the k6 manifests.
- [helpers/testudo-web](helpers/testudo-web/README.md): a web page for testudo serve.
- [helpers/playwright-report-server](helpers/playwright-report-server/README.md): serves the screenshots, videos and traces in the Playwright reports.
- [helpers/detect-new-swagger-versions](helpers/detect-new-swagger-versions/README.md): reports new Swagger versions of the APIs we test.
- [docs/adr](docs/adr): architecture decisions, e.g. [how we write K6 tests](docs/adr/0001-how-we-write-k6-tests.md).
- `infra`, `operators`, `slos` and `hack`: images, Kubernetes setup, SLOs and the scripts that generate workflows and manifests.

Each JavaScript project has its own `package.json`; run `npm install` and its checks in that folder. The exception is felles, playwright and cucumber: they are npm workspaces of the `package.json` in the root, so run `npm install` in the root, once for all three. Playwright refuses to be loaded twice in one process, and the workspaces share one copy of it.
