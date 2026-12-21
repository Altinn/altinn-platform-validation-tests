# Cucumber-tester for Altinn-flatene

Scenariene er skrevet i Gherkin på norsk (`# language: no`). Stegene bruker page
objectene, miljøene og testbrukerne fra Playwright-testene i `../playwright`, så de
finnes ett sted.

## Kom i gang

```bash
cd ../playwright && npm ci && npx playwright install chromium
cd ../cucumber && npm ci
```

Cucumber 13 krever Node 22, 24 eller 26 og nyere; CI bruker 24.

## Kjør

```bash
npm run test:at23                       # og test:tt02 / test:prod
npm run test:at23 -- --name "TC-02"     # bare scenariene som matcher
```

Rapporten skrives til `reports/cucumber.html`, med et skjermbilde av siden når et
scenario feiler. Et scenario som feiler, prøves én gang til, som i Playwright.
`npm run typecheck` typesjekker stegene og page objectene de bruker.

## Miljøer

Profilene i `cucumber.json` velger miljø. Taggen, for eksempel `@at23`, bestemmer
hvilke scenarier som kjøres, og URL-ene og Mockporten hentes fra det samme miljøet i
`../playwright/config/miljoer.ts`. Som i Playwright kjører et scenario bare i miljøene
det er tagget med, i Chrome og på bokmål. `TEST_IDP_PASSWORD`, som Mockporten i prod
trenger, leses fra `../playwright/.env`.

## Det som hentes fra ../playwright

Bare det som virker uten Playwrights test-runner, og aldri fixturene eller
`playwright.config.ts`:

- `pages/`, med `pages/sider.ts`, som lager alle page objectene for én side
- `config/`: miljøene, språkene og `.env`, og Chrome fra `config/nettlesere.ts`
- `helpers/testbrukere.ts` og `helpers/expect.ts`

Prosjektet har ikke Playwright selv. Playwright nekter å bli lastet to ganger i samme
prosess, og page objectene laster den fra `../playwright`, så Chrome startes derfra også.

## Struktur

```
features/innlogging/sso.feature         scenariene
features/step_definitions/*.steps.ts    stegene
features/support/world.ts               ett scenario: nettleserkontekst, testbruker, page objects
features/support/flater.ts              flatene stegene kan nevne, som {flate}
```
