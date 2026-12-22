# language: no
@tt02
Egenskap: Innloggingsnivå
  En app krever et minste innloggingsnivå, som står i policyen dens. Den som er innlogget
  på et lavere nivå, sendes av appen tilbake til ID-porten for å logge inn på nivå høyt,
  uansett hvilket nivå appen krever.

  Fra testsuite-malen i https://github.com/Altinn/altinn-tests/issues/539. TC-02 og TC-03
  er ikke med: nivå 2 finnes ikke i testmiljøene, og FEIDE-brukerne står i et regneark i
  SharePoint. At listevisningene viser alle dialoger og tjenester, er heller ikke med, siden
  det ikke finnes noen fast liste å sjekke mot.

  Appene issuet foreslår, appmednivaa0 og felttest-for-arbeidsflate, er ikke deployet i
  at23 eller tt02, så scenariene bruker andre apper fra ttd med de samme nivåene. Hvilke
  står i features/support/innloggingsniva.ts. Det siste scenariet kjører bare i tt02, siden
  ingen app i at23 slipper inn selvidentifiserte og krever mer enn nivå 0.

  @at23
  Scenario: TC-05: Den som logger inn med TestID på nivå høyt, kan åpne en app som krever nivå 4
    Gitt at jeg ikke er logget inn
    Når jeg logger inn med TestID på nivå høyt fra en app som krever nivå 4
    Så er jeg innlogget i appen
    Og Altinn-tokenet har innloggingsnivå 4
    Og jeg er innlogget på alle flatene

  @at23
  Scenario: TC-04: Den som logger inn med TestID, kan åpne en app som krever nivå 3
    Gitt at jeg ikke er logget inn
    Når jeg logger inn med TestID fra en app som krever nivå 3
    Så er jeg innlogget i appen
    Og Altinn-tokenet har innloggingsnivå 3
    Og jeg er innlogget på alle flatene

  @at23
  Scenario: TC-04: Den som er innlogget med TestID, må logge inn på nivå høyt for å åpne en app som krever nivå 4
    Gitt at jeg er innlogget med TestID i en app som krever nivå 3
    Når jeg åpner en app som krever nivå 4
    Så sender appen meg til ID-porten for å logge inn på nivå høyt
    Når jeg logger inn med TestID på nivå høyt
    Så er jeg innlogget i appen
    Og Altinn-tokenet har innloggingsnivå 4

  @at23
  Scenario: TC-01: En selvidentifisert bruker kan åpne en app som krever nivå 0
    Gitt at jeg ikke er logget inn
    Når jeg logger inn som selvidentifisert bruker fra en app som krever nivå 0
    Så er jeg innlogget i appen som selvidentifisert bruker
    Og Altinn-tokenet har innloggingsnivå 0

  Scenario: TC-01: En selvidentifisert bruker må logge inn på nivå høyt for å åpne en app som krever nivå 3
    Gitt at jeg er innlogget som selvidentifisert bruker i en app som krever nivå 0
    Når jeg åpner en app for selvidentifiserte som krever nivå 3
    Så sender appen meg til ID-porten for å logge inn på nivå høyt
