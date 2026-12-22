# Cucumber-tester for Altinn-flatene

Scenariene er skrevet i Gherkin på norsk (`# language: no`). Stegene bruker page
objectene og miljøene i [`../felles`](../felles/README.md), som Playwright-testene
også bruker, så de finnes ett sted. Testbrukerne er scenarienes egne.

## Kom i gang

```bash
cd .. && npm ci && cd cucumber           # npm ci i e2e/, for alle arbeidsområdene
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

Profilen `ci` skriver resultatet også som JSON og JUnit-XML, for automatisering:

```bash
npm run test:tt02 -- -p ci              # reports/cucumber.html, .json og .xml
```

## Kjøringen i GitHub

Workflowen [Cucumber TT02](../../.github/workflows/cucumber-tt02.yml) kjører
scenariene mot tt02 hver hverdagsmorgen, og kan startes for hånd fra main. Den
laster opp HTML-rapporten til forhåndsvisningsmiljøet `tt02` i Static Web Appen
`cucumber-reports`, der den som er i tenanten kan lese den etter å ha logget inn
med Entra. Hver rapport erstatter den forrige. Infrastrukturen står i
[infra/cucumber-reports](../../infra/cucumber-reports/README.md).

## Miljøer

Profilene i `cucumber.json` velger miljø. Taggen, for eksempel `@at23`, bestemmer
hvilke scenarier som kjøres, og URL-ene og Mockporten hentes fra det samme miljøet i
`felles/config/miljoer.ts`. Som i Playwright kjører et scenario bare i miljøene
det er tagget med, i Chrome og på bokmål. `TEST_IDP_PASSWORD`, som Mockporten i prod
trenger, leses fra `../felles/.env`.

## Testbrukere

Scenariene har egne testbrukere i `testdata/<gruppe>/<miljø>.csv`, som verken
Playwright- eller K6-testene bruker, så testene kan kjøre samtidig uten å endre noe
for hverandre. I prod brukes listene i `../felles/testdata`.

Et scenario får en `privatPersonUtenVirksomhet`, eller med taggen `@dagligLeder` en daglig
leder.

- `dagligLeder`: 40 daglige ledere i et AS med underenhet
- `privatPersonUtenVirksomhet`: 500 som ikke kan representere noen andre

De er hentet med [testudo](../../helpers/testudo/README.md), her for tt02:

```bash
testudo find organizations --env tt02 --unit-type AS --min-subunits 1 --count 500 --format json
testudo find persons --env tt02 --without-roles --count 1000 --format json
```

testudo velger tilfeldig, så dette må sjekkes før noen legges til:

- Fødselsnummeret står ikke i `../felles/testdata` eller i en fil i `K6/`.
- Virksomheten har `unitStatus` `N` i Register, og personen lever.
- Profilen er på bokmål, uten forhåndsvalgt aktør og favoritter.
- Aktørene fra `GET /accessmanagement/api/v1/enduser/authorizedparties` er de gruppa skal
  ha: bare personen selv for `privatPersonUtenVirksomhet`, og ingen andre personer for
  `dagligLeder`. Søket i Tenor er ikke nok; to av tre det fant, kunne representere en
  virksomhet.

## Det som hentes fra felles

- `pages/sider.ts`, som lager alle page objectene for én side
- `config/`: miljøene, språkene og `.env`, og Chrome fra `config/nettlesere.ts`
- `helpers/testbrukere.ts`, som reserverer testbrukerne, og `helpers/expect.ts`

Chrome startes med `felles/config/nettlesere.ts`, med de samme innstillingene som
Chrome-projectene i Playwright-testene.

## Struktur

```
features/aktorer/*.feature              scenariene for aktørvalg på tvers av flatene
features/innlogging/*.feature           scenariene for innlogging og utlogging
features/tilgangsstyring/*.feature      scenariene for tilgangsstyring
features/skjema/*.feature               scenariene for skjema i apper, fra infoportalen til deling
features/step_definitions/*.steps.ts    stegene
features/support/world.ts               ett scenario: nettleserkontekst, testbruker, page objects
features/support/flater.ts              flatene stegene kan nevne, som {flate}
features/support/lenker.ts              direktelenkene stegene kan nevne, som {lenke}
features/support/tilgangsstyring.ts     sidene i tilgangsstyring stegene kan nevne, som {side}
features/support/skjema.ts              skjemaet og delingen et scenario lager, og oppryddingen av dem
features/support/aktorer.ts             aktørene stegene kan nevne, som {aktor}, og oppryddingen i profilen
features/support/innloggingsniva.ts     appene i tt02 med kjent innloggingsnivå, som {app}
testdata/                               testbrukerne per gruppe og miljø
```
