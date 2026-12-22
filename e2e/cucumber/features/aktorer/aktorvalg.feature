# language: no
@at23 @tt02 @dagligLeder
Egenskap: Aktøren følger med mellom flatene, og profilens aktørvalg gjelder i infoportalen
  En daglig leder kan bruke Altinn på vegne av seg selv og virksomhetene sine. Aktøren
  som velges i én flate, er valgt i de andre også, og den forhåndsvalgte aktøren og
  favorittene fra profilen gjelder i infoportalen.

  Fra testsuite-malen i https://github.com/Altinn/altinn-tests/issues/530, slik flatene er
  i desember 2026, med vår egen testapp, Bruksmønster-testtjeneste, i stedet for Digilær.
  "Start skjema" for Digilær i infoportalen i tt02 går til appen i produksjon.
  Testappen står ikke i infoportalen, så den åpnes på adressen sin. Den godtar også personer,
  så advarselen om at en person ikke kan starte skjemaet, er ikke med. Aktørvelgeren i
  headeren markerer ikke den forhåndsvalgte aktøren (Altinn/altinn-tests#532 og
  Altinn/altinn-tests#572), så det sjekkes ikke i TC-02.
  Scenariene endrer bare profilen til testbrukeren de har reservert, og setter den
  forhåndsvalgte aktøren og favorittene tilbake etterpå.

  Scenariomal: TC-04: Virksomheten jeg velger på <startområde>, følger med til de andre flatene
    Gitt at jeg er innlogget på arbeidsflaten
    Og jeg går til <startområde> via menyen
    Når jeg velger en annen virksomhet i aktørvelgeren
    Så står jeg på virksomheten
    Og jeg står fortsatt på virksomheten når jeg går til hver av de andre flatene via menyen

    Eksempler:
      | startområde     |
      | arbeidsflaten   |
      | profilen        |
      | tilgangsstyring |
      | infoportalen    |

  Scenario: TC-04: En underenhet jeg velger, følger med til de andre flatene
    Gitt at jeg er innlogget på arbeidsflaten
    Når jeg velger en underenhet i aktørvelgeren
    Så står jeg på underenheten
    Og jeg står fortsatt på underenheten når jeg går til hver av de andre flatene via menyen

  Scenario: TC-04: Når jeg bytter tilbake til meg selv, følger det med til de andre flatene
    Gitt at jeg er innlogget på tilgangsstyring
    Og jeg har valgt en virksomhet i aktørvelgeren
    Når jeg velger meg selv i aktørvelgeren
    Så står jeg på meg selv
    Og jeg står fortsatt på meg selv når jeg går til hver av de andre flatene via menyen

  # En gruppe er ikke en aktør. Innboksen setter da aktøren til den innloggede brukeren,
  # og det er den som følger med.
  Scenario: TC-04: «Alle virksomheter» i innboksens aktørfilter blir ikke aktøren på de andre flatene
    Gitt at jeg er innlogget på arbeidsflaten
    Og jeg har valgt en virksomhet i aktørvelgeren
    Når jeg velger alle virksomheter i innboksens aktørfilter
    Så står jeg på meg selv
    Og jeg står fortsatt på meg selv når jeg går til hver av de andre flatene via menyen

  # Appen spør hvem skjemaet er for uansett hvem brukeren står på, så TC-02 og TC-03 sjekker det også.
  Scenario: TC-01: Uten en forhåndsvalgt aktør står jeg på meg selv etter innlogging fra infoportalen
    Gitt at jeg ikke er logget inn
    Når jeg logger inn med «Logg inn» i infoportalen
    Så står jeg på meg selv
    Når jeg går til infoportalen via menyen
    Så står jeg på meg selv
    Når jeg starter bruksmønster-appen
    Så spør appen hvem jeg vil sende inn for, og meg selv er et av valgene

  Scenario: TC-02: Med en forhåndsvalgt aktør står jeg på den etter innlogging fra infoportalen
    Gitt at jeg er innlogget på profilen
    Og jeg har satt en virksomhet som forhåndsvalgt aktør under Aktører og favoritter
    Når jeg logger ut
    Og jeg logger inn med «Logg inn» i infoportalen
    Så står jeg på den forhåndsvalgte virksomheten
    Når jeg går til infoportalen via menyen
    Så står jeg på den forhåndsvalgte virksomheten
    Når jeg starter bruksmønster-appen
    Så spør appen hvem jeg vil sende inn for, og den forhåndsvalgte virksomheten er et av valgene

  Scenario: TC-03: Favorittene fra profilen er merket i aktørvelgeren i infoportalen
    Gitt at jeg er innlogget på profilen
    Og jeg har lagt til to virksomheter som favoritter under Aktører og favoritter
    Når jeg går til infoportalen via menyen
    Og jeg åpner aktørvelgeren
    Så er begge favorittene merket som favoritter i aktørvelgeren
    Når jeg velger favoritten i aktørvelgeren
    Så står jeg på favoritten
    Når jeg starter bruksmønster-appen
    Så spør appen hvem jeg vil sende inn for, og favoritten er et av valgene
