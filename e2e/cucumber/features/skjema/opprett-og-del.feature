# language: no
@at23 @tt02
Egenskap: Opprette et skjema i en app og dele det
  En privatperson finner skjemaene i infoportalen, fyller ut et skjema i en app, finner det
  igjen i innboksen og deler det med en annen person derfra. Delingen er en fullmakt til akkurat
  det skjemaet, og den står under Fullmakter i tilgangsstyring.

  Fra testmalen i https://github.com/Altinn/altinn-tests/issues/581, med vår egen testapp,
  Bruksmønster-testtjeneste, i stedet for Pålitelig Stat. Appen har ingen felt på første side,
  så det første feltet er personoppslaget på andre side. TC-06, varslingsadressen i profilen,
  er ikke med, siden adressen må bekreftes med en kode som sendes på e-post. Heller ikke med er
  innholdet i PDF-en på kvitteringen, aktivitetsloggen, som har sin egen testmal i
  https://github.com/Altinn/altinn-tests/issues/629, og hva personen skjemaet er delt med, ser i
  innboksen sin: innboksen viser en ny fullmakt først etter rundt 12 minutter, se
  https://github.com/Altinn/altinn-platform-validation-tests/issues/695. Personen går i stedet
  rett til skjemaet i appen.

  Scenariene ser bare på skjemaene de har laget selv, aldri på antall treff, siden testbrukerne
  har andre skjemaer og meldinger fra før. Skjemaene slettes etterpå, og personen et skjema er
  delt med, fjernes.

  # Uten innlogging, så det går også i prod.
  @prod
  Scenario: TC-01: Skjemaoversikten kan brukes uten å logge inn
    Gitt at jeg ikke er logget inn
    Når jeg åpner altinn.no
    Så er jeg på forsiden til infoportalen
    Når jeg går til skjemaoversikten fra forsiden
    Så kan jeg bla i alle tjenester og alle etater
    Når jeg søker etter "skattemelding" i skjemaoversikten
    Så viser søket treff på "skattemelding"

  # En daglig leder kan representere virksomheten, så appen spør hvem skjemaet er for.
  Scenario: TC-01: Den som kan representere andre, logger inn i appen og velger hvem skjemaet er for
    Gitt at jeg er daglig leder i en virksomhet
    Og at jeg ikke er logget inn
    Når jeg åpner appen
    Så blir jeg bedt om å logge inn
    Når jeg logger inn i appen
    Så spør appen hvem jeg vil sende inn for, med meg selv som et av valgene
    Når jeg velger å sende inn for meg selv
    Så oppretter appen et nytt skjema for meg

  # Utkastet åpnes igjen på første side av oppgaven, som testmalen sier, ikke på siden det ble
  # forlatt på.
  Scenario: TC-02: Et påbegynt skjema ligger som utkast i innboksen og kan sendes inn derfra
    Gitt at jeg har startet et nytt skjema i appen
    Når jeg går til neste side
    Og jeg fyller ut personoppslaget
    Og jeg går tilbake til innboksen fra appen
    Så viser innboksen skjemaet som utkast
    Når jeg går til skjemautfyllingen fra innboksen
    Så er jeg på første side av skjemaet igjen
    Når jeg går til neste side
    Så er personoppslaget fortsatt fylt ut
    Når jeg sender inn skjemaet
    Så viser appen kvitteringen, med det innsendte skjemaet som PDF
    Når jeg går tilbake til innboksen fra appen
    Så viser innboksen skjemaet som til behandling, med lenke til det innsendte skjemaet

  Scenario: TC-03: Et skjema som flyttes til papirkurven, forsvinner fra innboksen, men står i alle mapper
    Gitt at jeg har startet et nytt skjema i appen
    Når jeg går til innboksen
    Og jeg filtrerer innboksen på dato i dag
    Og jeg begrenser søket til innboksen
    Så står skjemaet i lista som et ulest utkast
    Når jeg flytter skjemaet til papirkurven fra menyen i lista
    Så står skjemaet ikke lenger i lista
    Når jeg utvider søket til alle mapper
    Så står skjemaet i lista, merket med at det ligger i papirkurven

  Scenario: TC-04: Et påbegynt skjema kan deles med en annen person fra innboksen
    Gitt at jeg har et påbegynt skjema i innboksen
    Når jeg velger Del og gi fullmakt på skjemaet
    Så er jeg på en enkel side for å dele skjemaet, uten sidemenyen
    Når jeg gir en annen person fullmakt til skjemaet som ny bruker
    Så står personen med en gang blant dem som har fullmakt til skjemaet
    Og personen kan åpne skjemaet i appen på mine vegne

  Scenario: TC-05: Et skjema som er delt fra innboksen, står under Fullmakter i tilgangsstyring
    Gitt at jeg har delt et påbegynt skjema med en annen person fra innboksen
    Når jeg går til tilgangsstyring fra menyen
    Og jeg går til Fullmakter via sidemenyen
    Og jeg åpner Delt fra innboks
    Så står skjemaet blant det som er delt fra innboks
    Når jeg åpner skjemaet derfra
    Så viser siden skjemaet og personen det er delt med, med sidemenyen
    Når jeg går til skjemaet i innboksen derfra
    Så viser innboksen skjemaet som utkast
