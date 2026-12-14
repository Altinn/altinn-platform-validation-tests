// Types of testudo serve, from its OpenAPI document,
// helpers/detect-new-swagger-versions/.swagger/testudo.json, which swag makes
// from the comments in the code. Made by make openapi in helpers/testudo: do not
// edit, but change the code and run make openapi again.

/**
 * The query parameters of FindOrganizations, GET /find/organizations.
 *
 * - unit-type: Unit types (default: AS, or with role every unit type that has the roles). Comma-separated, repeated, or both.
 * - min-subunits: Only organizations, or hovedenheter with subunits, with at least this many underenheter.
 * - exact-roles: The person has exactly the roles in role, and no others in the organization. Without a value, as in ?exact-roles, it is true.
 *
 * @typedef {FindOrganizationsQueryProperties & {"unit-type"?: Array<"ADOS"|"ANNA"|"ANS"|"AS"|"ASA"|"BA"|"BBL"|"BO"|"BRL"|"DA"|"ENK"|"ESEK"|"FKF"|"FLI"|"FYLK"|"GFS"|"IKJP"|"IKS"|"IS"|"KBO"|"KF"|"KIRK"|"KOMM"|"KS"|"KTRF"|"NOKUS"|"NUF"|"OPMV"|"ORGL"|"PERS"|"PK"|"PRE"|"REV"|"SA"|"SAM"|"SE"|"SF"|"SPA"|"STAT"|"STI"|"SÆR"|"TVAM"|"UTLA"|"UTLANS"|"VIFE"|"VPFO">, "min-subunits"?: number, "exact-roles"?: boolean}} FindOrganizationsQuery
 */

/**
 * The properties of FindOrganizationsQuery but unit-type, min-subunits, exact-roles, whose names a @property cannot have.
 *
 * @typedef {object} FindOrganizationsQueryProperties
 * @property {number} [count] Number of organizations to find.
 * @property {boolean} [subunits] Find underenheter (BEDR and AAFY) of organizations with the unit types in unit-type. Without a value, as in ?subunits, it is true.
 * @property {Array<string>} [organisasjonsnummer] Organization numbers to find. Comma-separated, repeated, or both.
 * @property {"revisor"|"regnskapsforer"|"forretningsforer"|"revisoradressat"|"regnskapsforeradressat"|"konkursdebitor"|"personlige-konkurs"|"eierkommune"|"kirkelig-fellesraad"|"helseforetak"|"organisasjonsledd-offentlig-sektor"|"saerskilt-oppdelt-enhet"|"stifter"} [rolleinnehaver] Find organizations that hold this role in another enhet, with the enhet in externalRoles.from.
 * @property {Array<"daglig-leder"|"innehaver"|"styreleder"|"nestleder"|"styremedlem"|"varamedlem"|"observator"|"kontaktperson"|"norsk-representant"|"deltaker-delt-ansvar"|"deltaker-fullt-ansvar"|"komplementar"|"bestyrende-reder"|"forretningsforer"|"prokurist"|"prokurist-fellesskap"|"prokurist-hver-for-seg"|"signerer"|"signerer-fellesskap"|"signerer-hver-for-seg"|"bostyrer"|"kontorfelleskapmedlem"|"elektronisk-signeringsrettig"|"elektronisk-signeringsrett-tildeler"|"stifter">} [role] Roles one person has in the organization (default: the leader), with the person in externalRoles.to. Comma-separated, repeated, or both.
 * @property {boolean} [json] Answer with JSON, the same as format=json: each organization's document in Enhetsregisteret from Tenor, with the party in Register under party. Without a value, as in ?json, it is true.
 * @property {"tt02"|"at22"|"at23"|"yt01"} [env] Environment: the section of the config file testudo serve reads, and the Register it asks (default: at23).
 * @property {"csv"|"json"|"text"} [format] The format of the response: csv, json, or text as the command prints it (default: csv, or json with json).
 * @property {string} [columns] Comma-separated columns with format=csv (default: organisasjonsnummer,navn,party.partyId,party.partyUuid). A column is the path to its value in the JSON, e.g. externalRoles.from.externalRoles.to.party.partyUuid. GET /options lists the columns. One of the externalRoles is picked with its role identifier or its index in brackets, e.g. externalRoles[daglig-leder].to.party.personIdentifier.
 */

/**
 * The query parameters of FindPersons, GET /find/persons.
 *
 * @typedef {object} FindPersonsQuery
 * @property {number} [count] Number of persons to find.
 * @property {string} [kql] Custom KQL for Folkeregisteret in Tenor (default: personstatus bosatt, 18 or older). Not with personstatus or verge.
 * @property {"bosatt"|"doed"} [personstatus] personstatus in Folkeregisteret: bosatt, or doed for persons who are dead in Folkeregisteret and Register (default: bosatt). Not with kql or verge.
 * @property {Array<"bank-representasjon-dagligbank"|"bank-ta-opp-lan-kreditter"|"forsikringsselskap-forvalte-forsikringsavtaler"|"helfo-fastlege"|"helfo-refusjon-privatpersoner"|"husbanken-bostotte"|"husbanken-startlan"|"inkassoselskap-inkassoavtaler"|"kartverket-arv-privat-skifte-uskifte"|"kartverket-avtaler-rettigheter"|"kartverket-endring-eiendom"|"kartverket-kjop-eiendom"|"kartverket-laneopptak"|"kartverket-salg-fast-eiendom-borettslagsandel"|"kartverket-sletting"|"kommune-bygg-eiendom"|"kommune-helse-omsorg"|"kommune-skatt-avgift"|"kommune-skole-utdanning"|"kommune-sosiale-tjenester"|"kredittvurderingsselskap-kredittsperre"|"namsmannen-gjeldsordning"|"namsmannen-tvangsfullbyrdelse"|"namsmannen-tvangsfullbyrdelse-forliksradet"|"nav-arbeid"|"nav-familie"|"nav-hjelpemidler"|"nav-pensjon"|"nav-sosiale-tjenester"|"ovrige-avslutning-husleiekontrakter"|"ovrige-disponere-inntekter-dekke-utgifter"|"ovrige-inngaelse-husleiekontrakter"|"ovrige-kjop-leie-varer-tjenester"|"ovrige-salg-losore-storre-verdi"|"pasientreiser-refusjon-pasientreiser"|"skatteetaten-endre-postadresse"|"skatteetaten-innkreving"|"skatteetaten-innkreving-tvangsfullbyrdelse"|"skatteetaten-melde-flytting"|"skatteetaten-skatt"|"statens-innkrevingssentral-gjeldsordning-betalingsavtaler"|"statsforvalter-soke-om-samtykke-disposisjon"|"tingretten-begjaere-skifte-uskiftebo"|"tingretten-begjaere-uskifte"|"tingretten-privat-skifte-dodsbo">} [verge] Find verges with these roles from the same person (source cra in Register), with the person in externalRoles.from. Comma-separated, repeated, or both.
 * @property {boolean} [name] Add the name (displayName in Register) next to the fødselsnummer, with format=text. Without a value, as in ?name, it is true.
 * @property {boolean} [json] Answer with JSON, the same as format=json: each person's document in Folkeregisterperson from Tenor, with the party in Register under party. Without a value, as in ?json, it is true.
 * @property {"tt02"|"at22"|"at23"|"yt01"} [env] Environment: the section of the config file testudo serve reads, and the Register it asks (default: at23).
 * @property {"csv"|"json"|"text"} [format] The format of the response: csv, json, or text as the command prints it (default: csv, or json with json).
 * @property {string} [columns] Comma-separated columns with format=csv (default: party.personIdentifier,party.user.userId,party.partyId,party.partyUuid). A column is the path to its value in the JSON, e.g. externalRoles.from.party.partyUuid. GET /options lists the columns. One of the externalRoles is picked with its role identifier or its index in brackets, e.g. externalRoles[nav-pensjon].from.party.personIdentifier.
 */

/**
 * The query parameters of FindRoles, GET /find/roles.
 *
 * @typedef {object} FindRolesQuery
 * @property {Array<string>} [organisasjonsnummer] Organization numbers whose roles are found. Comma-separated, repeated, or both.
 * @property {boolean} [json] Answer with JSON, the same as format=json: each organization's document in Enhetsregisteret, with the holder of each role in its person or virksomhet. Without a value, as in ?json, it is true.
 * @property {"tt02"|"at22"|"at23"|"yt01"} [env] Environment: the section of the config file testudo serve reads, and the Register it asks (default: at23).
 * @property {"csv"|"json"|"text"} [format] The format of the response: csv, json, or text as the command prints it (default: csv, or json with json).
 * @property {string} [columns] Comma-separated columns with format=csv (default: organisasjonsnummer,rollegrupper.roller.type.kode,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId). A column is the path to its value in the JSON, e.g. rollegrupper.roller.virksomhet.party.partyUuid. GET /options lists the columns.
 */

/**
 * @typedef {object} BrregAdresse
 * @property {Array<string>} [adresse]
 * @property {string} [kommune]
 * @property {string} [kommunenummer]
 * @property {string} [land]
 * @property {string} [landkode]
 * @property {string} [postnummer]
 * @property {string} [poststed]
 */

/**
 * @typedef {object} BrregDeltakerFisjon
 * @property {number} [organisasjonsnummer]
 * @property {string} [overtakerOverdrager]
 */

/**
 * @typedef {object} BrregDeltakerFusjon
 * @property {number} [organisasjonsnummer]
 * @property {string} [overtakerOverdrager]
 */

/**
 * @typedef {object} BrregFisjon
 * @property {string} [beslutningsdato]
 * @property {Array<BrregDeltakerFisjon>} [deltakereFisjoner]
 * @property {string} [kode]
 * @property {string} [nystifting]
 */

/**
 * @typedef {object} BrregFravalgAvRevisjon
 * @property {string} [beslutningsdato]
 * @property {string} [fravalg]
 */

/**
 * @typedef {object} BrregFritekst
 * @property {string} [plassering]
 * @property {string} [tekst]
 */

/**
 * @typedef {object} BrregFusjon
 * @property {string} [beskrivelse]
 * @property {string} [beslutningsdato]
 * @property {Array<BrregDeltakerFusjon>} [deltakereFusjoner]
 * @property {string} [kode]
 * @property {string} [nystifting]
 */

/**
 * @typedef {object} BrregKapital
 * @property {string} [antallAksjer]
 * @property {string} [belop]
 * @property {string} [bundetBelop]
 * @property {Array<*>} [fritekst] Empty in every document in the sample.
 * @property {string} [fulltInnbetaltBelop]
 * @property {string} [innbetaltBelop]
 * @property {string} [paalydendeBelop]
 * @property {string} [sakkyndigRedegjorelse]
 * @property {string} [type]
 * @property {string} [valutakode]
 */

/**
 * @typedef {object} BrregKode
 * @property {string} [beskrivelse]
 * @property {string} [kode]
 */

/**
 * @typedef {object} BrregLovgivningOgForetaksformIHjemlandet
 * @property {string} [beskrivelseIHjemland]
 * @property {string} [beskrivelseINorge]
 * @property {string} [foretaksform]
 * @property {string} [landkode]
 */

/**
 * @typedef {object} BrregMatrikkelnummer
 * @property {number} [bruksnummer]
 * @property {number} [festenummer]
 * @property {number} [gaardsnummer]
 * @property {string} [kommunenummer]
 * @property {string} [matrikkelEnhetId]
 * @property {number} [rekkefolge]
 */

/**
 * @typedef {object} BrregNaeringskode
 * @property {string} [beskrivelse]
 * @property {boolean} [hjelpeenhetskode]
 * @property {string} [kode]
 * @property {number} [nivaa]
 * @property {number} [rekkefolge]
 */

/**
 * @typedef {object} BrregNorskregistrertUtenlandskForetak
 * @property {string} [aktivitetINorge]
 * @property {string} [helNorskEierskap]
 */

/**
 * @typedef {object} BrregPaategning
 * @property {string} [beskrivelse]
 * @property {string} [kode]
 * @property {Array<string>} [paategningstekst]
 * @property {string} [register]
 */

/**
 * @typedef {object} BrregRegisterIHjemlandet
 * @property {Array<string>} [adresse]
 * @property {string} [landkode]
 * @property {Array<string>} [navnRegister]
 * @property {string} [poststed]
 * @property {string} [utenlandskId]
 */

/**
 * @typedef {object} BrregRolle
 * @property {string} [ansvarsandel]
 * @property {string} [fratraadt]
 * @property {Array<*>} [fritekst] Empty in every document in the sample.
 * @property {BrregRollePerson} [person]
 * @property {number} [rekkefolge]
 * @property {BrregKode} [type]
 * @property {BrregKode} [valgtAv]
 * @property {BrregRolleVirksomhet} [virksomhet]
 */

/**
 * @typedef {object} BrregRollePerson
 * @property {string} [foedselsnummer]
 */

/**
 * @typedef {object} BrregRolleVirksomhet
 * @property {string} [organisasjonsnummer]
 */

/**
 * @typedef {object} BrregRollegruppe
 * @property {Array<BrregFritekst>} [fritekst]
 * @property {Array<BrregRolle>} [roller]
 * @property {BrregKode} [type]
 */

/**
 * @typedef {object} BrregUnderenhet
 * @property {string} [datoEierskifte]
 * @property {string} [hovedenhet]
 * @property {string} [oppstartsdato]
 */

/**
 * @typedef {object} CommandOptions
 * @property {{[key: string]: string}} [columnSources] ColumnSources are where each column's value comes from, Tenor or Register, so the page can group them.
 * @property {Array<string>} [columns]
 * @property {Array<string>} [defaultColumns]
 */

/**
 * What went wrong.
 *
 * @typedef {object} Error
 * @property {string} [error] Error says what went wrong.
 */

/**
 * A role from one party to another, as Register has it. It is on one of the two parties, and has the other: in to when the role is from the party it is on, and in from when it is to it.
 *
 * @typedef {object} ExternalRoleAssignment
 * @property {Person|Organization} [from]
 * @property {RegisterExternalRoleRef} [role]
 * @property {Person|Organization} [to]
 */

/**
 * @typedef {object} FregAdresseIFrittFormat
 * @property {Array<string>} [adresselinje]
 * @property {string} [landkode]
 */

/**
 * @typedef {object} FregAdressenummer
 * @property {string} [husbokstav]
 * @property {string} [husnummer]
 */

/**
 * @typedef {object} FregAdvokatSomKontakt
 * @property {string} [organisasjonsnavn]
 * @property {string} [organisasjonsnummer]
 * @property {FregPersonnavn} [personnavn]
 */

/**
 * @typedef {object} FregBibeholdAvNorskStatsborgerskap
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {string} [bibeholdstatus] One of harBibehold, harIkkeLengerBibehold, norskStatsborgerTrengerIkkeBibehold.
 * @property {string} [datoForBibehold] A date, e.g. 2006-01-02.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregBostedsadresse
 * @property {string} [aarsak]
 * @property {string} [adresseIdentifikatorFraMatrikkelen]
 * @property {string} [adressegradering] One of ugradert, klientadresse, fortrolig, strengtFortrolig.
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [flyttedato] A date, e.g. 2006-01-02.
 * @property {number} [grunnkrets]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {number} [kirkekrets]
 * @property {FregMatrikkeladresse} [matrikkeladresse]
 * @property {string} [naerAdresseIdentifikatorFraMatrikkelen]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {number} [skolekrets]
 * @property {number} [stemmekrets]
 * @property {FregUkjentBosted} [ukjentBosted]
 * @property {FregVegadresse} [vegadresse]
 */

/**
 * @typedef {object} FregDeltBosted
 * @property {string} [aarsak]
 * @property {string} [adresseIdentifikatorFraMatrikkelen]
 * @property {string} [adressegradering] One of ugradert, klientadresse, fortrolig, strengtFortrolig.
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {FregMatrikkeladresse} [matrikkeladresse]
 * @property {string} [naerAdresseIdentifikatorFraMatrikkelen]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [sluttdatoForKontrakt] A date, e.g. 2006-01-02.
 * @property {string} [startdatoForKontrakt] A date, e.g. 2006-01-02.
 * @property {FregUkjentBosted} [ukjentBosted]
 * @property {FregVegadresse} [vegadresse]
 */

/**
 * @typedef {object} FregDoedsfall
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {string} [doedsdato] A date, e.g. 2006-01-02.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregFalskIdentitet
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erFalsk]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {boolean} [rettIdentitetErUkjent]
 * @property {string} [rettIdentitetVedIdentifikasjonsnummer]
 * @property {FregIdentifiserendeInformasjon} [rettIdentitetVedOpplysninger]
 */

/**
 * @typedef {object} FregFamilierelasjon
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [minRolleForPerson] One of mor, far, medmor, barn, soesken, ektefelleEllerPartner, doedfoedtBarn.
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [relatertPerson]
 * @property {FregRelatertBiPerson} [relatertPersonUtenFolkeregisteridentifikator]
 * @property {string} [relatertPersonsRolle] One of mor, far, medmor, barn, soesken, ektefelleEllerPartner, doedfoedtBarn.
 */

/**
 * @typedef {object} FregFoedsel
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [foedekommuneINorge]
 * @property {string} [foedeland]
 * @property {string} [foedested]
 * @property {string} [foedselsaar]
 * @property {string} [foedselsdato] A date, e.g. 2006-01-02.
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregFoedselINorge
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [foedselsinstitusjonsnavn]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {number} [rekkefoelgenummer]
 */

/**
 * @typedef {object} FregFolkeregisteridentifikator
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [foedselsEllerDNummer]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [identifikatortype] One of foedselsnummer, dNummer.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [status] One of iBruk, opphoert.
 */

/**
 * @typedef {object} FregFolkeregisterpersonnavn
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [etternavn]
 * @property {string} [forkortetNavn]
 * @property {string} [fornavn]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [mellomnavn]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {FregPersonnavn} [originaltNavn]
 */

/**
 * @typedef {object} FregFolkeregisterpersonstatus
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [status] One of aktiv, bosatt, utflyttet, forsvunnet, doed, opphoert, foedselsregistrert, midlertidig, inaktiv, ikkeBosatt.
 */

/**
 * @typedef {object} FregForeldreansvar
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {string} [ansvar] One of felles, mor, far, medmor, andre, ukjent.
 * @property {string} [ansvarlig]
 * @property {string} [ansvarligOrganisasjon]
 * @property {FregRelatertBiPerson} [ansvarligUtenIdentifikator]
 * @property {string} [ansvarssubjekt]
 * @property {FregRelatertBiPerson} [ansvarssubjektUtenIdentifikator]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregFratattRettsligHandleevne
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregGraderingAvAdresse
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [graderingsnivaa] One of ugradert, klientadresse, fortrolig, strengtFortrolig.
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregIdentifikasjonsdokument
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {FregTekniskDokumentkontroll} [dokumentkontroll]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldigFra] A date, e.g. 2006-01-02.
 * @property {string} [gyldigTil] A date, e.g. 2006-01-02.
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [identifikasjonsdokumentnummer]
 * @property {string} [identifikasjonsdokumenttype]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [utstederland]
 * @property {string} [utstedernavn]
 */

/**
 * @typedef {object} FregIdentifiserendeInformasjon
 * @property {string} [foedselsdato] A date, e.g. 2006-01-02.
 * @property {string} [kjoenn] One of kvinne, mann.
 * @property {FregPersonnavn} [personnavn]
 * @property {Array<string>} [statsborgerskap]
 */

/**
 * @typedef {object} FregIdentitetsgrunnlag
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [identitetsgrunnlagstatus] One of ingenStatus, ikkeKontrollert, kontrollert.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregInnflyttingTilNorge
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [fraflyttingsland]
 * @property {string} [fraflyttingsstedIUtlandet]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregInternasjonalAdresse
 * @property {string} [adressenavn]
 * @property {string} [boenhet]
 * @property {string} [byEllerStedsnavn]
 * @property {string} [bygning]
 * @property {string} [coAdressenavn]
 * @property {string} [distriktsnavn]
 * @property {string} [etasjenummer]
 * @property {string} [landkode]
 * @property {string} [postboks]
 * @property {string} [postkode]
 * @property {string} [region]
 */

/**
 * @typedef {object} FregInternasjonalAdresseIFrittFormat
 * @property {Array<string>} [adresselinje]
 * @property {string} [byEllerStedsnavn]
 * @property {string} [landkode]
 * @property {string} [postkode]
 */

/**
 * @typedef {object} FregKontaktadresse
 * @property {string} [aarsak]
 * @property {string} [adresseIdentifikatorFraMatrikkelen]
 * @property {string} [adressegradering] One of ugradert, klientadresse, fortrolig, strengtFortrolig.
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {FregPostadresseIFrittFormat} [postadresseIFrittFormat]
 * @property {FregPostboksadresse} [postboksadresse]
 * @property {FregVegadresseForPost} [vegadresse]
 */

/**
 * @typedef {object} FregKontaktadresseForDoedsbo
 * @property {Array<string>} [adresselinje]
 * @property {string} [landkode]
 * @property {string} [postnummer]
 * @property {string} [poststedsnavn]
 */

/**
 * @typedef {object} FregKontaktadresseIUtlandet
 * @property {string} [aarsak]
 * @property {string} [adressegradering] One of ugradert, klientadresse, fortrolig, strengtFortrolig.
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {FregInternasjonalAdresse} [utenlandskAdresse]
 * @property {FregInternasjonalAdresseIFrittFormat} [utenlandskAdresseIFrittFormat]
 */

/**
 * @typedef {object} FregKontaktinformasjonForDoedsbo
 * @property {string} [aarsak]
 * @property {FregKontaktadresseForDoedsbo} [adresse]
 * @property {FregAdvokatSomKontakt} [advokat]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {string} [attestutstedelsesdato] A date, e.g. 2006-01-02.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {FregOrganisasjonSomKontakt} [organisasjon]
 * @property {FregPersonSomKontakt} [person]
 * @property {string} [skifteform] One of offentlig, annet.
 */

/**
 * @typedef {object} FregMatrikkeladresse
 * @property {string} [adressetilleggsnavn]
 * @property {string} [bruksenhetsnummer]
 * @property {string} [bruksenhetstype] One of bolig, annetEnnBolig, fritidsbolig, ikkeGodkjentBolig, unummerertBruksenhet.
 * @property {string} [coAdressenavn]
 * @property {FregMatrikkelnummer} [matrikkelnummer]
 * @property {FregPoststed} [poststed]
 * @property {number} [undernummer]
 */

/**
 * @typedef {object} FregMatrikkelnummer
 * @property {number} [bruksnummer]
 * @property {number} [festenummer]
 * @property {number} [gaardsnummer]
 * @property {string} [kommunenummer]
 */

/**
 * @typedef {object} FregOpphold
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [oppholdFra] A date, e.g. 2006-01-02.
 * @property {string} [oppholdTil] A date, e.g. 2006-01-02.
 * @property {string} [oppholdstillatelse] One of midlertidig, permanent, opplysningMangler.
 */

/**
 * @typedef {object} FregOppholdPaaSvalbard
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {number} [antallTidligereOpphold]
 * @property {string} [antattOppholdsvarighet] One of underSeksMaaneder, overSeksMaaneder, overTolvMaaneder, ukjent.
 * @property {boolean} [erGjeldende]
 * @property {string} [fraflyttingskommunenummer]
 * @property {string} [fraflyttingsland]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [sluttdato] A date, e.g. 2006-01-02.
 * @property {string} [startdato] A date, e.g. 2006-01-02.
 */

/**
 * @typedef {object} FregOppholdsadresse
 * @property {string} [aarsak]
 * @property {string} [adresseIdentifikatorFraMatrikkelen]
 * @property {string} [adressegradering] One of ugradert, klientadresse, fortrolig, strengtFortrolig.
 * @property {boolean} [adressenErUkjent]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {FregMatrikkeladresse} [matrikkeladresse]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [oppholdAnnetSted] One of militaer, utenriks, paaSvalbard, pendler.
 * @property {string} [oppholdsadressedato] A date, e.g. 2006-01-02.
 * @property {FregInternasjonalAdresse} [utenlandskAdresse]
 * @property {FregVegadresse} [vegadresse]
 */

/**
 * @typedef {object} FregOrganisasjonSomKontakt
 * @property {FregPersonnavn} [kontaktpersonnavn]
 * @property {string} [organisasjonsnavn]
 * @property {string} [organisasjonsnummer]
 */

/**
 * @typedef {object} FregPersonSomKontakt
 * @property {string} [foedselsEllerDNummer]
 * @property {string} [foedselsdato] A date, e.g. 2006-01-02.
 * @property {FregPersonnavn} [personnavn]
 */

/**
 * @typedef {object} FregPersonidentifikasjon
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [identifikasjonsnummer]
 * @property {string} [identifikasjonsnummertype]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [utstederland]
 */

/**
 * @typedef {object} FregPersonkjoenn
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [kjoenn] One of kvinne, mann.
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregPersonnavn
 * @property {string} [etternavn]
 * @property {string} [fornavn]
 * @property {string} [mellomnavn]
 */

/**
 * @typedef {object} FregPostadresseIFrittFormat
 * @property {Array<string>} [adresselinje]
 * @property {FregPoststed} [poststed]
 */

/**
 * @typedef {object} FregPostboksadresse
 * @property {string} [postboks]
 * @property {string} [postbokseier]
 * @property {FregPoststed} [poststed]
 */

/**
 * @typedef {object} FregPoststed
 * @property {string} [postnummer]
 * @property {string} [poststedsnavn]
 */

/**
 * @typedef {object} FregPreferertKontaktadresse
 * @property {string} [aarsak]
 * @property {string} [adressegradering] One of ugradert, klientadresse, fortrolig, strengtFortrolig.
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {FregAdresseIFrittFormat} [kontaktadresseIFrittFormat]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [valg] One of bostedsadresse, oppholdsadresse, postadresse, postadresseIUtlandet.
 */

/**
 * @typedef {object} FregRelatertBiPerson
 * @property {string} [foedselsdato] A date, e.g. 2006-01-02.
 * @property {string} [kjoenn] One of kvinne, mann.
 * @property {FregPersonnavn} [navn]
 * @property {string} [statsborgerskap]
 */

/**
 * @typedef {object} FregRettsligHandleevne
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [rettsligHandleevneomfang] One of begrenset.
 */

/**
 * @typedef {object} FregSametingetsValgmanntall
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [forhold] One of innmeldt, utmeldt, aldriInnmeldt.
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [vedtaksdato] A date, e.g. 2006-01-02.
 */

/**
 * @typedef {object} FregSamiskSpraak
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {Array<string>} [spraak]
 */

/**
 * @typedef {object} FregSivilstand
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [kommune]
 * @property {string} [myndighet]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [relatertVedSivilstand]
 * @property {string} [sivilstand] One of uoppgitt, ugift, gift, enkeEllerEnkemann, skilt, separert, registrertPartner, separertPartner, skiltPartner, gjenlevendePartner.
 * @property {string} [sivilstandsdato] A date, e.g. 2006-01-02.
 * @property {string} [sted]
 * @property {string} [utland]
 */

/**
 * @typedef {object} FregStatsborgerskap
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [ervervsdato] A date, e.g. 2006-01-02.
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [statsborgerskap]
 */

/**
 * @typedef {object} FregTekniskDokumentkontroll
 * @property {string} [dokumentkontrollstatus]
 * @property {string} [dokumentkontrolltidspunkt] A time in RFC 3339.
 */

/**
 * @typedef {object} FregUkjentBosted
 * @property {string} [bostedskommune]
 */

/**
 * @typedef {object} FregUtflyttingFraNorge
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {string} [tilflyttingsland]
 * @property {string} [tilflyttingsstedIUtlandet]
 * @property {string} [utflyttingsdato] A date, e.g. 2006-01-02.
 */

/**
 * @typedef {object} FregVegadresse
 * @property {string} [adressekode]
 * @property {string} [adressenavn]
 * @property {FregAdressenummer} [adressenummer]
 * @property {string} [adressetilleggsnavn]
 * @property {string} [bruksenhetsnummer]
 * @property {string} [bruksenhetstype] One of bolig, annetEnnBolig, fritidsbolig, ikkeGodkjentBolig, unummerertBruksenhet.
 * @property {string} [coAdressenavn]
 * @property {string} [kommunenummer]
 * @property {FregPoststed} [poststed]
 */

/**
 * @typedef {object} FregVegadresseForPost
 * @property {string} [adressekode]
 * @property {string} [adressenavn]
 * @property {FregAdressenummer} [adressenummer]
 * @property {string} [adressetilleggsnavn]
 * @property {string} [bruksenhetsnummer]
 * @property {string} [coAdressenavn]
 * @property {FregPoststed} [poststed]
 */

/**
 * @typedef {object} FregVergeRepresentantEllerFullmektig
 * @property {string} [foedselsEllerDNummer]
 * @property {FregPersonnavn} [navn]
 * @property {FregIdentifiserendeInformasjon} [navnFoedselsdato]
 * @property {string} [omfang] One of utlendingssakerPersonligeOgOekonomiskeInteresser, personligeOgOekonomiskeInteresser, oekonomiskeInteresser, personligeInteresser.
 * @property {boolean} [omfangetErInnenPersonligOmraade]
 * @property {Array<FregVergeTjenesteomraade>} [tjenesteomraade]
 */

/**
 * @typedef {object} FregVergeTjenesteomraade
 * @property {string} [vergeTjenesteoppgave]
 * @property {string} [vergeTjenestevirksomhet]
 */

/**
 * @typedef {object} FregVergemaalRepresentasjonEllerFremtidsfullmakt
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt] A time in RFC 3339.
 * @property {string} [embete]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt] A time in RFC 3339.
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt] A time in RFC 3339.
 * @property {FregVergeRepresentantEllerFullmektig} [verge]
 * @property {string} [vergemaaltype] One of ensligMindreaarigAsylsoeker, ensligMindreaarigFlyktning, voksen, midlertidigForVoksen, mindreaarig, midlertidigForMindreaarig, forvaltningUtenforVergemaal, stadfestetFremtidsfullmakt.
 */

/**
 * The choices of the web page: the environments, and for each find endpoint its columns and the values of its query parameters.
 *
 * @typedef {object} Options
 * @property {string} [defaultEnv]
 * @property {Array<string>} [environments]
 * @property {OrganizationOptions} [organizations]
 * @property {PersonOptions} [persons]
 * @property {CommandOptions} [roles]
 */

/**
 * An organization: the document in Enhetsregisteret from Tenor, under Tenor's names; the party in Register under party; and the roles testudo found it by in externalRoles, as Register has them.
 *
 * @typedef {OrganizationProperties & {"e-post"?: string}} Organization
 */

/**
 * The properties of Organization but e-post, whose names a @property cannot have.
 *
 * @typedef {object} OrganizationProperties
 * @property {Array<string>} [aktivitetBransje] Tenor can have null in the list.
 * @property {string} [ansvarsbegrensning]
 * @property {number} [antallAnsatte]
 * @property {string} [bedriftsforsamling]
 * @property {Array<BrregKode>} [enhetstatuser]
 * @property {Array<ExternalRoleAssignment>} [externalRoles] ExternalRoles are the roles from or to the organization that testudo found it by, in this order: the roles assigned to one person (the leader, or the person with all the chosen roles), or for an underenhet the role to its hovedenhet, which has the person; then the role the organization holds in another enhet, assigned from that enhet.
 * @property {Array<*>} [finansielleInstrumenter] Empty in every document in the sample.
 * @property {Array<BrregFisjon>} [fisjoner]
 * @property {BrregAdresse} [forretningsadresse]
 * @property {BrregFravalgAvRevisjon} [fravalgAvRevisjon]
 * @property {Array<BrregKode>} [frivilligMvaRegistrert]
 * @property {Array<*>} [fullmakter] Empty in every document in the sample.
 * @property {Array<BrregFusjon>} [fusjoner]
 * @property {string} [harAnsatte]
 * @property {BrregKode} [institusjonellSektorkode]
 * @property {BrregKapital} [kapital]
 * @property {string} [kjonnsrepresentasjon]
 * @property {string} [kommuneEnhet]
 * @property {string} [konkurs]
 * @property {BrregLovgivningOgForetaksformIHjemlandet} [lovgivningOgForetaksformIHjemlandet]
 * @property {string} [maalform]
 * @property {Array<BrregMatrikkelnummer>} [matrikkelnummer]
 * @property {string} [mobilnummer]
 * @property {Array<BrregNaeringskode>} [naeringskoder]
 * @property {string} [navn]
 * @property {string} [nettadresse]
 * @property {BrregNorskregistrertUtenlandskForetak} [norskregistrertUtenlandskForetak]
 * @property {Array<string>} [oppdeltNavn]
 * @property {BrregKode} [organisasjonsform]
 * @property {Array<string>} [organisasjonsledd]
 * @property {string} [organisasjonsnummer]
 * @property {Array<BrregPaategning>} [paategninger]
 * @property {RegisterOrganization} [party] Party is the organization in Register, or nil when it does not exist there for the environment, which only FindErRoles allows.
 * @property {BrregAdresse} [postadresse]
 * @property {BrregRegisterIHjemlandet} [registerIHjemlandet]
 * @property {string} [registreringsdatoEnhetsregisteret]
 * @property {string} [registreringsdatoForetaksregisteret]
 * @property {string} [registreringspliktigForetaksregisteret]
 * @property {string} [registrertIForetaksregisteret]
 * @property {string} [registrertIFrivillighetsregisteret]
 * @property {string} [registrertIMvaregisteret]
 * @property {string} [registrertIStiftelsesregisteret]
 * @property {string} [representantskap]
 * @property {Array<Rollegruppe>} [rollegrupper] Rollegrupper are the rollegrupper in Enhet, which they replace in JSON, with what testudo adds to each role. Their order is Tenor's, which can split a group in several, e.g. one per daglig leder.
 * @property {string} [sisteInnsendteAarsregnskap]
 * @property {string} [slettetIEnhetsregisteret]
 * @property {string} [slettetIForetaksregisteret]
 * @property {string} [stiftelsesdato]
 * @property {string} [telefonnummer]
 * @property {string} [underAvvikling]
 * @property {string} [underTvangsavviklingEllerTvangsopplosning]
 * @property {BrregUnderenhet} [underenhet]
 * @property {string} [vedtektsdato]
 * @property {Array<string>} [vedtektsfestetFormaal] Tenor can have null in the list.
 */

/**
 * @typedef {object} OrganizationOptions
 * @property {{[key: string]: string}} [columnSources] ColumnSources are where each column's value comes from, Tenor or Register, so the page can group them.
 * @property {Array<string>} [columns]
 * @property {Array<string>} [defaultColumns]
 * @property {string} [defaultUnitType] DefaultUnitType is searched when no unit type is chosen, and no role either.
 * @property {Array<string>} [role]
 * @property {{[key: string]: Array<string>}} [roleByRolleinnehaver] RoleByRolleinnehaver are the roles persons have in the organizations that hold each role in --rolleinnehaver in Tenor, so the page only offers those.
 * @property {{[key: string]: Array<string>}} [roleByUnitType] RoleByUnitType are the roles persons have in organizations of each unit type in Tenor, so the page only offers those.
 * @property {Array<string>} [rolleinnehaver]
 * @property {{[key: string]: string}} [unitTypeNames]
 * @property {Array<string>} [unitTypes]
 */

/**
 * A person: the document in Folkeregisteret from Tenor, under Tenor's names; the party in Register under party; and with verge the roles from another person in externalRoles, as Register has them.
 *
 * @typedef {object} Person
 * @property {Array<FregGraderingAvAdresse>} [adressebeskyttelse]
 * @property {Array<FregBibeholdAvNorskStatsborgerskap>} [bibehold]
 * @property {Array<FregBostedsadresse>} [bostedsadresse]
 * @property {Array<FregSamiskSpraak>} [brukAvSamiskSpraak]
 * @property {Array<FregDeltBosted>} [deltBosted]
 * @property {FregDoedsfall} [doedsfall]
 * @property {Array<ExternalRoleAssignment>} [externalRoles] ExternalRoles are the roles assigned to the person that testudo found it by: a verge's roles from the ward.
 * @property {FregFalskIdentitet} [falskIdentitet]
 * @property {Array<FregFamilierelasjon>} [familierelasjon]
 * @property {Array<FregFoedsel>} [foedsel]
 * @property {Array<FregFoedselINorge>} [foedselINorge]
 * @property {Array<FregForeldreansvar>} [foreldreansvar]
 * @property {Array<FregSametingetsValgmanntall>} [forholdTilSametingetsValgmanntall]
 * @property {Array<FregFratattRettsligHandleevne>} [fratattRettsligHandleevne]
 * @property {Array<FregFolkeregisteridentifikator>} [identifikasjonsnummer]
 * @property {Array<FregIdentitetsgrunnlag>} [identitetsgrunnlag]
 * @property {Array<FregInnflyttingTilNorge>} [innflytting]
 * @property {Array<FregPersonkjoenn>} [kjoenn]
 * @property {Array<FregKontaktinformasjonForDoedsbo>} [kontaktinformasjonForDoedsbo]
 * @property {Array<FregIdentifikasjonsdokument>} [legitimasjonsdokument]
 * @property {Array<FregFolkeregisterpersonnavn>} [navn]
 * @property {Array<FregOpphold>} [opphold]
 * @property {Array<FregOppholdPaaSvalbard>} [oppholdPaaSvalbard]
 * @property {Array<FregOppholdsadresse>} [oppholdsadresse]
 * @property {RegisterPerson} [party] Party is the person in Register, or nil when the person does not exist there for the environment, which only a role holder in FindErRoles can.
 * @property {Array<FregKontaktadresse>} [postadresse]
 * @property {Array<FregKontaktadresseIUtlandet>} [postadresseIUtlandet]
 * @property {Array<FregPreferertKontaktadresse>} [preferertKontaktadresse]
 * @property {Array<FregRettsligHandleevne>} [rettsligHandleevne]
 * @property {Array<FregSivilstand>} [sivilstand]
 * @property {Array<FregStatsborgerskap>} [statsborgerskap]
 * @property {Array<FregFolkeregisterpersonstatus>} [status]
 * @property {Array<FregPersonidentifikasjon>} [utenlandskPersonidentifikasjon]
 * @property {Array<FregUtflyttingFraNorge>} [utflytting]
 * @property {Array<FregPersonidentifikasjon>} [utlendingsmyndighetenesIdentifikasjonsnummer]
 * @property {Array<FregVergemaalRepresentasjonEllerFremtidsfullmakt>} [vergemaalEllerFremtidsfullmakt]
 */

/**
 * @typedef {object} PersonOptions
 * @property {{[key: string]: string}} [columnSources] ColumnSources are where each column's value comes from, Tenor or Register, so the page can group them.
 * @property {Array<string>} [columns]
 * @property {Array<string>} [defaultColumns]
 * @property {Array<string>} [personstatus]
 * @property {Array<string>} [verge]
 */

/**
 * @typedef {object} RegisterExternalRoleRef
 * @property {string} [identifier]
 * @property {string} [source]
 * @property {string} [urn]
 */

/**
 * @typedef {object} RegisterMailingAddress
 * @property {string} [address]
 * @property {string} [city]
 * @property {string} [postalCode]
 */

/**
 * The organization in Register.
 *
 * @typedef {object} RegisterOrganization
 * @property {RegisterMailingAddress} [businessAddress]
 * @property {string} [createdAt]
 * @property {string} [deletedAt]
 * @property {string} [displayName]
 * @property {string} [emailAddress]
 * @property {string} [externalUrn]
 * @property {string} [faxNumber]
 * @property {string} [internetAddress]
 * @property {boolean} [isDeleted]
 * @property {RegisterMailingAddress} [mailingAddress]
 * @property {string} [mobileNumber]
 * @property {string} [modifiedAt]
 * @property {string} [organizationIdentifier]
 * @property {number} [partyId]
 * @property {string} [partyType]
 * @property {string} [partyUuid]
 * @property {string} [source] Source is where Register has the organization from, e.g. ccr.
 * @property {string} [telephoneNumber]
 * @property {string} [unitStatus]
 * @property {string} [unitType]
 * @property {string} [urn]
 * @property {RegisterPartyUser} [user]
 * @property {number} [versionId]
 */

/**
 * @typedef {object} RegisterPartyUser
 * @property {number} [userId]
 * @property {Array<number>} [userIds]
 * @property {string} [username]
 * @property {Array<string>} [usernames]
 */

/**
 * The person in Register.
 *
 * @typedef {object} RegisterPerson
 * @property {RegisterStreetAddress} [address]
 * @property {string} [createdAt]
 * @property {string} [dateOfBirth]
 * @property {string} [dateOfDeath]
 * @property {string} [deletedAt]
 * @property {string} [displayName]
 * @property {string} [externalUrn]
 * @property {string} [firstName]
 * @property {boolean} [isDeleted]
 * @property {string} [lastName]
 * @property {RegisterMailingAddress} [mailingAddress]
 * @property {string} [middleName]
 * @property {string} [modifiedAt]
 * @property {number} [partyId]
 * @property {string} [partyType]
 * @property {string} [partyUuid]
 * @property {string} [personIdentifier]
 * @property {string} [shortName]
 * @property {string} [source] Source is where Register has the person from, e.g. npr.
 * @property {string} [urn]
 * @property {RegisterPartyUser} [user]
 * @property {number} [versionId]
 */

/**
 * @typedef {object} RegisterStreetAddress
 * @property {string} [city]
 * @property {string} [houseLetter]
 * @property {string} [houseNumber]
 * @property {string} [municipalName]
 * @property {string} [municipalNumber]
 * @property {string} [postalCode]
 * @property {string} [streetName]
 */

/**
 * @typedef {object} Rolle
 * @property {string} [ansvarsandel]
 * @property {string} [fratraadt]
 * @property {Array<*>} [fritekst] Empty in every document in the sample.
 * @property {RollePerson} [person] Person and Virksomhet replace those in brreg.Rolle, with the holder.
 * @property {number} [rekkefolge]
 * @property {RegisterExternalRoleRef} [role] Role is the role in Register for the role's code, e.g. styreleder for LEDE, or nil when testudo does not know it or for a rule, e.g. that the board signs jointly.
 * @property {BrregKode} [type]
 * @property {BrregKode} [valgtAv]
 * @property {Organization} [virksomhet]
 */

/**
 * The person who holds a role: the fødselsnummer in Enhetsregisteret, and the person's document in Folkeregisteret and party in Register when testudo found them.
 *
 * @typedef {object} RollePerson
 * @property {Array<FregGraderingAvAdresse>} [adressebeskyttelse]
 * @property {Array<FregBibeholdAvNorskStatsborgerskap>} [bibehold]
 * @property {Array<FregBostedsadresse>} [bostedsadresse]
 * @property {Array<FregSamiskSpraak>} [brukAvSamiskSpraak]
 * @property {Array<FregDeltBosted>} [deltBosted]
 * @property {FregDoedsfall} [doedsfall]
 * @property {Array<ExternalRoleAssignment>} [externalRoles]
 * @property {FregFalskIdentitet} [falskIdentitet]
 * @property {Array<FregFamilierelasjon>} [familierelasjon]
 * @property {Array<FregFoedsel>} [foedsel]
 * @property {Array<FregFoedselINorge>} [foedselINorge]
 * @property {string} [foedselsnummer]
 * @property {Array<FregForeldreansvar>} [foreldreansvar]
 * @property {Array<FregSametingetsValgmanntall>} [forholdTilSametingetsValgmanntall]
 * @property {Array<FregFratattRettsligHandleevne>} [fratattRettsligHandleevne]
 * @property {Array<FregFolkeregisteridentifikator>} [identifikasjonsnummer]
 * @property {Array<FregIdentitetsgrunnlag>} [identitetsgrunnlag]
 * @property {Array<FregInnflyttingTilNorge>} [innflytting]
 * @property {Array<FregPersonkjoenn>} [kjoenn]
 * @property {Array<FregKontaktinformasjonForDoedsbo>} [kontaktinformasjonForDoedsbo]
 * @property {Array<FregIdentifikasjonsdokument>} [legitimasjonsdokument]
 * @property {Array<FregFolkeregisterpersonnavn>} [navn]
 * @property {Array<FregOpphold>} [opphold]
 * @property {Array<FregOppholdPaaSvalbard>} [oppholdPaaSvalbard]
 * @property {Array<FregOppholdsadresse>} [oppholdsadresse]
 * @property {RegisterPerson} [party]
 * @property {Array<FregKontaktadresse>} [postadresse]
 * @property {Array<FregKontaktadresseIUtlandet>} [postadresseIUtlandet]
 * @property {Array<FregPreferertKontaktadresse>} [preferertKontaktadresse]
 * @property {Array<FregRettsligHandleevne>} [rettsligHandleevne]
 * @property {Array<FregSivilstand>} [sivilstand]
 * @property {Array<FregStatsborgerskap>} [statsborgerskap]
 * @property {Array<FregFolkeregisterpersonstatus>} [status]
 * @property {Array<FregPersonidentifikasjon>} [utenlandskPersonidentifikasjon]
 * @property {Array<FregUtflyttingFraNorge>} [utflytting]
 * @property {Array<FregPersonidentifikasjon>} [utlendingsmyndighetenesIdentifikasjonsnummer]
 * @property {Array<FregVergemaalRepresentasjonEllerFremtidsfullmakt>} [vergemaalEllerFremtidsfullmakt]
 */

/**
 * @typedef {object} Rollegruppe
 * @property {Array<BrregFritekst>} [fritekst]
 * @property {Array<Rolle>} [roller]
 * @property {BrregKode} [type]
 */

export const BrregAdresse = undefined;
export const BrregDeltakerFisjon = undefined;
export const BrregDeltakerFusjon = undefined;
export const BrregFisjon = undefined;
export const BrregFravalgAvRevisjon = undefined;
export const BrregFritekst = undefined;
export const BrregFusjon = undefined;
export const BrregKapital = undefined;
export const BrregKode = undefined;
export const BrregLovgivningOgForetaksformIHjemlandet = undefined;
export const BrregMatrikkelnummer = undefined;
export const BrregNaeringskode = undefined;
export const BrregNorskregistrertUtenlandskForetak = undefined;
export const BrregPaategning = undefined;
export const BrregRegisterIHjemlandet = undefined;
export const BrregRolle = undefined;
export const BrregRollePerson = undefined;
export const BrregRolleVirksomhet = undefined;
export const BrregRollegruppe = undefined;
export const BrregUnderenhet = undefined;
export const CommandOptions = undefined;
export const Error = undefined;
export const ExternalRoleAssignment = undefined;
export const FindOrganizationsQuery = undefined;
export const FindPersonsQuery = undefined;
export const FindRolesQuery = undefined;
export const FregAdresseIFrittFormat = undefined;
export const FregAdressenummer = undefined;
export const FregAdvokatSomKontakt = undefined;
export const FregBibeholdAvNorskStatsborgerskap = undefined;
export const FregBostedsadresse = undefined;
export const FregDeltBosted = undefined;
export const FregDoedsfall = undefined;
export const FregFalskIdentitet = undefined;
export const FregFamilierelasjon = undefined;
export const FregFoedsel = undefined;
export const FregFoedselINorge = undefined;
export const FregFolkeregisteridentifikator = undefined;
export const FregFolkeregisterpersonnavn = undefined;
export const FregFolkeregisterpersonstatus = undefined;
export const FregForeldreansvar = undefined;
export const FregFratattRettsligHandleevne = undefined;
export const FregGraderingAvAdresse = undefined;
export const FregIdentifikasjonsdokument = undefined;
export const FregIdentifiserendeInformasjon = undefined;
export const FregIdentitetsgrunnlag = undefined;
export const FregInnflyttingTilNorge = undefined;
export const FregInternasjonalAdresse = undefined;
export const FregInternasjonalAdresseIFrittFormat = undefined;
export const FregKontaktadresse = undefined;
export const FregKontaktadresseForDoedsbo = undefined;
export const FregKontaktadresseIUtlandet = undefined;
export const FregKontaktinformasjonForDoedsbo = undefined;
export const FregMatrikkeladresse = undefined;
export const FregMatrikkelnummer = undefined;
export const FregOpphold = undefined;
export const FregOppholdPaaSvalbard = undefined;
export const FregOppholdsadresse = undefined;
export const FregOrganisasjonSomKontakt = undefined;
export const FregPersonSomKontakt = undefined;
export const FregPersonidentifikasjon = undefined;
export const FregPersonkjoenn = undefined;
export const FregPersonnavn = undefined;
export const FregPostadresseIFrittFormat = undefined;
export const FregPostboksadresse = undefined;
export const FregPoststed = undefined;
export const FregPreferertKontaktadresse = undefined;
export const FregRelatertBiPerson = undefined;
export const FregRettsligHandleevne = undefined;
export const FregSametingetsValgmanntall = undefined;
export const FregSamiskSpraak = undefined;
export const FregSivilstand = undefined;
export const FregStatsborgerskap = undefined;
export const FregTekniskDokumentkontroll = undefined;
export const FregUkjentBosted = undefined;
export const FregUtflyttingFraNorge = undefined;
export const FregVegadresse = undefined;
export const FregVegadresseForPost = undefined;
export const FregVergeRepresentantEllerFullmektig = undefined;
export const FregVergeTjenesteomraade = undefined;
export const FregVergemaalRepresentasjonEllerFremtidsfullmakt = undefined;
export const Options = undefined;
export const Organization = undefined;
export const OrganizationOptions = undefined;
export const Person = undefined;
export const PersonOptions = undefined;
export const RegisterExternalRoleRef = undefined;
export const RegisterMailingAddress = undefined;
export const RegisterOrganization = undefined;
export const RegisterPartyUser = undefined;
export const RegisterPerson = undefined;
export const RegisterStreetAddress = undefined;
export const Rolle = undefined;
export const RollePerson = undefined;
export const Rollegruppe = undefined;
