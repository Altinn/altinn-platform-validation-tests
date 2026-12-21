# language: no
@at23 @tt02 @prod
Egenskap: Navigasjon i tilgangsstyring
  En privatperson kommer til sidene i tilgangsstyring fra sidemenyen og fra snarveiene
  på forsiden, og til resten av Altinn fra hovedmenyen.

  Fra kravene i https://github.com/Altinn/altinn-tests/issues/278, slik tilgangsstyring
  er i desember 2026. Informasjonspanelet om ny løsning, kortlisten "Hvor vil du gå?" og
  lenken til gamle Altinn finnes ikke lenger, og er ikke med.

  Bakgrunn:
    Gitt at jeg er innlogget på tilgangsstyring

  Scenario: Forsiden har sidemenyen, med Tilgangsstyring markert
    Så er sidetittelen "Tilgangsstyring - Altinn"
    Og sidemenyen har lenkene:
      | Tilgangsstyring               |
      | Forespørsler                  |
      | Brukere                       |
      | Fullmakter                    |
      | Fullmakter hos andre          |
      | Samtykke- og fullmaktsavtaler |
      | Hjelpesider                   |
    Og Tilgangsstyring er markert i sidemenyen

  Scenario: Forsiden har snarveier til fullmaktssidene, med en beskrivelse av hver
    Så viser forsiden snarveiene, i denne rekkefølgen:
      | side                          | beskrivelse                                                         |
      | Brukere                       | Personer og virksomheter som har fullmakter hos deg                 |
      | Fullmakter                    | Alle tilgangspakker og enkelttjenester som du har gitt fullmakt til |
      | Fullmakter hos andre          | Alle som har gitt deg fullmakter                                    |
      | Samtykke- og fullmaktsavtaler | Alle inngåtte avtaler                                               |

  Scenariomal: Snarveien til <side> på forsiden går dit
    Når jeg går til <side> via forsiden
    Så er jeg på <side>
    Og <side> er markert i sidemenyen

    Eksempler:
      | side                          |
      | Brukere                       |
      | Fullmakter                    |
      | Fullmakter hos andre          |
      | Samtykke- og fullmaktsavtaler |

  Scenariomal: Sidemenyen går til <side> og markerer den
    Når jeg går til <side> via sidemenyen
    Så er jeg på <side>
    Og <side> er markert i sidemenyen

    Eksempler:
      | side                          |
      | Forespørsler                  |
      | Brukere                       |
      | Fullmakter                    |
      | Fullmakter hos andre          |
      | Samtykke- og fullmaktsavtaler |

  # Hjelpesider blir ikke markert i sidemenyen, som kravet sier, siden den åpnes i en ny fane.
  Scenario: Hjelpesider åpnes i en ny fane
    Når jeg åpner Hjelpesider fra sidemenyen
    Så åpnes hjelpesidene om tilgang og fullmakt i en ny fane

  Scenario: Hovedmenyen har lenker til resten av Altinn
    Når jeg åpner hovedmenyen
    Så har den lenker til innboksen, profilen og tilgangsstyring
