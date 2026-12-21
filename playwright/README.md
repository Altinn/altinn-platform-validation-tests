# Playwright-tester for Altinn-flatene

Tester innlogging og tilgangsstyring på arbeidsflate, profil, tilgangsstyring og
infoportalen.

## Kom i gang

```bash
npm install
npx playwright install
cp .env.example .env
```

`TEST_IDP_PASSWORD` trengs når innloggingen går via Mockporten: i prod, og for
røyktesten `tests/innlogging/mockporten.spec.ts` i at23 og tt02. `.env` og
`.env.local` er gitignorert.

Testbrukerne leses fra `testdata/<gruppe>/<miljø>.csv`, og hver worker får sin egen
bruker. `prod.csv` er gitignorert, siden prod-brukerne ikke kan sjekkes inn.
`TEST_DATA_PATH` peker på en annen testdata-mappe med samme oppbygning, for eksempel
en som er montert inn i poden.

## Kjør

Scriptene kjører ett miljø, og område oppgis som sti:

```bash
npm run test:at23                              # alt, mot at23 (og tt02 / prod)
npm test -- --project=at23-chromium-bokmål     # ett prosjekt; glob går også, som '*-bokmål'
npm run test:prod -- tests/tilgangsstyring     # ett område, én fil eller én :linje
npm run test:at23 -- tests/innlogging --debug  # Playwright-flagg etter --
```

`npm run typecheck` typesjekker, og `npm run report` åpner rapporten fra forrige
kjøring. Den skrives til `playwright-report/` hver gang, men åpner seg ikke selv.
I VS Code-utvidelsen velger du miljø under Projects.

## Miljøer

Alt som skiller miljøene, står i `miljoer` i `config/miljoer.ts`: URLene og om
innloggingen går via Mockporten. `playwright.config.ts` lager ett project per miljø,
nettleser og språk, for eksempel `at23-chromium-bokmål`, og foreløpig er bare Chrome og
bokmål med. Cucumber-testene i `../cucumber` bruker de samme miljøene.

En test sier selv hvilke miljøer den er klar for, med en tag per miljø:

```ts
test("...", { tag: ["@at23", "@tt02"] }, async ({ innlogging }) => { ... });
```

Et project kjører bare testene som har taggen for miljøet sitt. En test uten tag kjører
ingen steder, så en ny test må forfremmes bevisst. Prod skal bare ha testen når den er
verifisert i at23 og tt02, og ikke endrer data.

## Struktur

Ett hovedområde per mappe, med en page object per underside:

```
tests/tilgangsstyring/               testene for området
pages/tilgangsstyring/forside.ts     page objects, en fil per underside
pages/felles/                        meny og innlogging, brukt av alle flatene
pages/sider.ts                       alle page objectene for én side, utenom fixturene
config/                              miljøene, nettleserne, miljøvariablene og språkene
helpers/testbrukere.ts               testbrukerne fra testdata/
helpers/expect.ts                    expect for page objectene og hjelperne
fixtures/arbeidsflate.fixture.ts     én fixture per område: arbeidsflate,
fixtures/tilgangsstyring.fixture.ts  tilgangsstyring, infoportal og innlogging
fixtures/infoportal.fixture.ts
fixtures/innlogging.fixture.ts
fixtures/testbrukere.fixture.ts      én testbruker per test
fixtures/test.ts                     slår dem sammen med mergeTests
```

Hver fixture-fil har ett ansvar og extender `base` fra Playwright, aldri en annen
fixture-fil. Testene importerer `test` fra `fixtures/test.ts` og ingen andre steder.
Et nytt ansvar, for eksempel API-klienter, er en ny fil og én linje i `mergeTests`.

Cucumber-testene i `../cucumber` bruker page objectene, `config/` og
`helpers/testbrukere.ts` utenfor Playwrights test-runner, så de importerer verken
fixturene eller `playwright.config.ts`, og de starter Chrome med `config/nettlesere.ts`.
Page objectene og hjelperne tar derfor `expect` fra `helpers/expect.ts`, som venter like
lenge under begge; lint sier fra i `pages/`.

En test tar sidene den trenger som fixtures, og en ny side er en page object pluss
ett felt i områdets fixture:

```ts
test('...', async ({ innlogging, user, tilgangsstyring }) => {
    await innlogging.loggInnViaTilgangsstyring(user);
    await expect(tilgangsstyring.foresporslerLink).toBeVisible();
});
```

Språket er en del av projectet, men foreløpig kjører alt bare på bokmål, se #694.
Locatorene i page objectene er språkuavhengige, for eksempel lenkene i sidemenyen,
som finnes på href.

## Innlogging

`innlogging.loggInnViaArbeidsflate(user)` og `innlogging.loggInnViaTilgangsstyring(user)`
logger inn via en av de to hovedsidene. Med TestID klikker de seg fram fra
infoportalen, og med Mockporten er det `goto` som bestemmer flaten. Andre sider nås
etterpå med knappene i menyen, for eksempel `meny.gaTilProfil()`. Om innloggingen
skjer via ID-porten med TestID eller via Mockporten styres av `mockporten` i
miljøets project, siden TestID ikke finnes i prod. Testene vet ikke hvilken. Unntaket
er røyktesten for Mockporten, som setter `test.use({ mockporten: true })` for å
teste Mockporten også i at23 og tt02.

`innlogging.loggUt()` logger ut via menyen. Språket settes med
`tilgangsstyring.meny.setLanguage(sprak)`, på menyen til siden du står på.

