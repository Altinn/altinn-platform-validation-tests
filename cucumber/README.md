# Cucumber-tester for Altinn-flatene

Scenariene er skrevet i Gherkin på norsk (`# language: no`). Stegene bruker page
objectene, miljøene og testbrukerne i [`../felles`](../felles/README.md), som
Playwright-testene også bruker, så de finnes ett sted.

## Kom i gang

```bash
cd .. && npm ci && cd cucumber           # npm ci i roten, for alle arbeidsområdene
npx playwright install chromium
```

Cucumber 13 krever Node 22, 24 eller 26 og nyere; CI bruker 24.

## Kjør

```bash
npm run test:at23                       # og test:tt02 / test:prod
npm run test:at23 -- --name "TC-02"     # bare scenariene som matcher
```

Rapporten skrives til `reports/cucumber.html`, med et skjermbilde av siden når et
scenario feiler. Et scenario som feiler, prøves én gang til, som i Playwright.
`npm run validate` linter og typesjekker stegene og page objectene de bruker.

## Miljøer

Profilene i `cucumber.json` velger miljø. Taggen, for eksempel `@at23`, bestemmer
hvilke scenarier som kjøres, og URL-ene og Mockporten hentes fra det samme miljøet i
`felles/config/miljoer.ts`. Som i Playwright kjører et scenario bare i miljøene
det er tagget med, i Chrome og på bokmål. `TEST_IDP_PASSWORD`, som Mockporten i prod
trenger, leses fra `../felles/.env`.

## Det som hentes fra felles

- `pages/sider.ts`, som lager alle page objectene for én side
- `config/`: miljøene, språkene og `.env`, og Chrome fra `config/nettlesere.ts`
- `helpers/testbrukere.ts` og `helpers/expect.ts`

Chrome startes med `felles/config/nettlesere.ts`, med de samme innstillingene som
Chrome-projectene i Playwright-testene.

## Struktur

```
features/innlogging/sso.feature         scenariene
features/step_definitions/*.steps.ts    stegene
features/support/world.ts               ett scenario: nettleserkontekst, testbruker, page objects
features/support/flater.ts              flatene stegene kan nevne, som {flate}
```
