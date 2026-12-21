# language: no
@at23 @tt02 @prod
Egenskap: Legge til ny bruker
  På Brukere ser en privatperson hvem som har fullmakt hos dem, og kan legge til en
  person eller en virksomhet for å gi dem fullmakt.

  Fra kravene i https://github.com/Altinn/altinn-tests/issues/278 og TC-01 til TC-03 i
  https://github.com/Altinn/altinn-tests/issues/586. Scenariene legger ikke til noen:
  et fødselsnummer og etternavn som ikke finnes, er et feilet forsøk, og etter for mange
  blir brukeren sperret en time.

  Bakgrunn:
    Gitt at jeg er innlogget på tilgangsstyring
    Og jeg går til Brukere via sidemenyen

  Scenario: Brukere har listen over andre med fullmakt, søk og knapp for ny bruker
    Så viser siden listen over andre med fullmakt
    Og jeg kan søke etter personer og virksomheter
    Og jeg kan legge til en ny bruker

  Scenario: En ny bruker kan være en person eller en virksomhet
    Når jeg åpner dialogen for ny bruker
    Så kan jeg velge mellom å legge til en person og en virksomhet, med person valgt

  Scenario: En person kan ikke legges til før fødselsnummeret har 11 siffer
    Når jeg åpner dialogen for ny bruker
    Så ber dialogen om fødselsnummer eller brukernavn og etternavn
    Og jeg kan ikke legge til personen ennå
    Når jeg fyller inn fødselsnummeret "123" og etternavnet "Nordmann"
    Så sier dialogen at fødselsnummeret må ha 11 siffer
    Og jeg kan ikke legge til personen ennå

  Scenario: En virksomhet kan legges til når organisasjonsnummeret finnes
    Når jeg åpner dialogen for ny bruker
    Og jeg velger å legge til en virksomhet
    Så ber dialogen om organisasjonsnummer
    Og jeg kan ikke legge til virksomheten ennå
    Når jeg fyller inn organisasjonsnummeret "123"
    Så viser dialogen ingen virksomhet
    Og jeg kan ikke legge til virksomheten ennå
    Når jeg fyller inn organisasjonsnummeret "991825827"
    Så viser dialogen at jeg legger til "Digitaliseringsdirektoratet"
    Og jeg kan legge til virksomheten
