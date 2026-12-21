# language: no
@at23 @tt02
Egenskap: SSO ved innlogging og utlogging
  Sesjonen gjelder på tvers av flatene: den som logger inn på én flate, er innlogget
  på alle, og den som logger ut fra én, er utlogget fra alle.

  Fra testsuite-malen i https://github.com/Altinn/altinn-tests/issues/538. TC-04,
  automatisk utlogging etter rundt 30 minutter uten aktivitet, er ikke med, siden
  testen da måtte ventet ut sesjonen.

  @prod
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

  # Ikke i prod: der logger testene inn via Mockporten, og utloggingen derfra lander
  # på en feilside.
  Scenariomal: TC-02: Den som logger ut fra <startområde>, er utlogget fra alle flatene
    Gitt at jeg er innlogget på <startområde>
    Når jeg logger ut
    Så er jeg utlogget på alle flatene

    Eksempler:
      | startområde     |
      | arbeidsflaten   |
      | profilen        |
      | tilgangsstyring |

  @prod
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
