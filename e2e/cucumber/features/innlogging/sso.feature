# language: no
@at23 @tt02
Egenskap: SSO ved innlogging og utlogging
  Sesjonen gjelder på tvers av flatene: den som logger inn på én flate, er innlogget
  på alle, og den som logger ut fra én, er utlogget fra alle.

  Fra testsuite-malen i https://github.com/Altinn/altinn-tests/issues/538 og
  versjonen av den fra juni 2026, https://github.com/Altinn/altinn-tests/issues/613,
  som er skrevet etter at Altinn 2 ble skrudd av i TT02. Fra #613 kommer infoportalen
  som startområde og flere direktelenker etter utlogging: skjemaoversikten i
  infoportalen, de gamle Altinn 2-adressene til profilen og innboksen, som Cloudflare
  sender videre til Altinn 3, og en Altinn 3-app.

  "Logg inn" i infoportalen lander i innboksen, uansett hvor i infoportalen brukeren
  var. Slik skal det være etter #613; #528 er åpen for å endre det.

  Ikke med:
  - TC-04, automatisk utlogging etter rundt 30 minutter uten aktivitet, siden testen
    da måtte ventet ut sesjonen.
  - Skatteetatens portal (#614), som er en ekstern portal og ikke en Altinn-flate.
  - Appen ttd/redirect-inbox-simple-app, som #613 bruker både som startområde og som
    direktelenke: den er ikke deployet i noe miljø, og svarer 418 som en app som ikke
    finnes (desember 2026). TC-02 bruker brukermonster-test-app i stedet.
  - Innlogging med e-post (#623): testbrukerne logger inn med TestID.

  Scenariomal: TC-01: Den som logger inn via <startområde>, er innlogget på alle flatene
    Gitt at jeg ikke er logget inn
    Når jeg logger inn via <startområde>
    Så er jeg innlogget på <startområde>
    Og jeg er fortsatt innlogget når jeg går til de andre flatene via menyen

    Eksempler:
      | startområde     |
      | arbeidsflaten   |
      | profilen        |
      | tilgangsstyring |

  Scenario: TC-01: Den som logger inn via infoportalen, lander i innboksen og er innlogget på alle flatene
    Gitt at jeg ikke er logget inn
    Når jeg logger inn via infoportalen
    Så er jeg innlogget på arbeidsflaten
    Og jeg er fortsatt innlogget når jeg går til de andre flatene via menyen
    Og jeg er fortsatt innlogget når jeg går til Alle skjema og tjenester via menyen

  Scenariomal: TC-02: Den som logger ut fra <startområde>, er utlogget fra alle flatene
    Gitt at jeg er innlogget på <startområde>
    Når jeg logger ut
    Så er jeg utlogget på alle flatene

    Eksempler:
      | startområde     |
      | arbeidsflaten   |
      | profilen        |
      | tilgangsstyring |

  # Infoportalens forside sjekkes alt i scenariet over.
  Scenariomal: TC-02: Etter utlogging viser ikke <lenke> brukeren som innlogget
    Gitt at jeg er innlogget på arbeidsflaten
    Når jeg logger ut
    Så er jeg ikke innlogget når jeg går rett til <lenke>

    Eksempler:
      | lenke                        |
      | infoportalens skjemaoversikt |
      | Altinn 2-profilen            |
      | Altinn 2-innboksen           |
      | en Altinn 3-app              |

  Scenariomal: TC-03: Den som er innlogget på <startområde>, forblir innlogget etter refresh
    Gitt at jeg er innlogget på <startområde>
    Når jeg laster siden på nytt
    Så er jeg fortsatt innlogget på <startområde>
    Og jeg er fortsatt innlogget når jeg går til hver av de andre flatene via menyen og laster den på nytt

    Eksempler:
      | startområde     |
      | arbeidsflaten   |
      | profilen        |
      | tilgangsstyring |
