# Felles kode for Playwright- og Cucumber-testene

Page objectene, miljøene, testbrukerne og API-klientene som
[`../playwright`](../playwright/README.md) og [`../cucumber`](../cucumber/README.md)
deler. Mappa er et npm-arbeidsområde, og de to importerer det som pakken `felles`:

```ts
import { lagSider } from "felles/pages/sider";
```

## Kom i gang

`npm install` kjøres i [`e2e/`](../README.md), én gang for alle arbeidsområdene. Hemmelighetene
leses fra `.env` her, eller fra shellet, som vinner:

```bash
cp .env.example .env
```

`.env` og `.env.local` er gitignorert. Testbrukerne leses fra
`testdata/<gruppe>/<miljø>.csv`; Cucumber-testene har sine egne i at23 og tt02, se
[`../cucumber`](../cucumber/README.md#testbrukere). `prod.csv` er gitignorert, siden prod-brukerne ikke
kan sjekkes inn. `TEST_DATA_PATH` peker på en annen testdata-mappe med samme oppbygning,
for eksempel en som er montert inn i poden.

`npm run validate` i `e2e/` linter og typesjekker alle arbeidsområdene, og
`npm run validate` her bare dette.

## Struktur

```
pages/tilgangsstyring/forside.ts     page objects, en fil per underside
pages/felles/                        meny og innlogging, brukt av alle flatene
pages/sider.ts                       alle page objectene for én side
config/miljoer.ts                    miljøene: URLene og om innloggingen går via Mockporten
config/nettlesere.ts                 nettleserne og skjermen, og Chrome for Cucumber
config/                              ellers miljøvariablene og språkene
helpers/testbrukere.ts               testbrukerne fra testdata/
helpers/expect.ts                    expect for page objectene og hjelperne
helpers/                             ellers testdata som lages og ryddes via API-ene
clients/                             API-klientene, typet etter swaggeren
testdata/                            testbrukerne per gruppe og miljø
```

## Reglene

Koden her virker uten Playwrights test-runner, siden Cucumber-testene ikke har den:

- Ingen fixtures, `test` eller `playwright.config.ts`. De hører til `../playwright`.
- `expect` kommer fra `helpers/expect.ts`, som venter like lenge under begge
  runnerne. Lint sier fra i `pages/`.
- `@playwright/test` er en peer dependency. Playwright nekter å bli lastet to ganger i
  samme prosess, så pakken bruker den samme kopien som testene, som npm legger i `e2e/node_modules`.
