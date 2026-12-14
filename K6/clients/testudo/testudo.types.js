// Types of testudo serve, from its OpenAPI document,
// helpers/testudo/openapi.json. Made by make openapi in helpers/testudo from the
// Go types the JSON is written from: do not edit, but change those and run make
// openapi again.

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
 * @property {Array<string>|null} adresse
 * @property {string} [kommune]
 * @property {string} [kommunenummer]
 * @property {string} [land]
 * @property {string} [landkode]
 * @property {string} [postnummer]
 * @property {string} [poststed]
 */

/**
 * @typedef {object} BrregDeltakerFisjon
 * @property {number} organisasjonsnummer
 * @property {string} overtakerOverdrager
 */

/**
 * @typedef {object} BrregDeltakerFusjon
 * @property {number} organisasjonsnummer
 * @property {string} overtakerOverdrager
 */

/**
 * @typedef {object} BrregFisjon
 * @property {string} beslutningsdato
 * @property {Array<BrregDeltakerFisjon>|null} deltakereFisjoner
 * @property {string} kode
 * @property {string} nystifting
 */

/**
 * @typedef {object} BrregFravalgAvRevisjon
 * @property {string} [beslutningsdato]
 * @property {string} fravalg
 */

/**
 * @typedef {object} BrregFritekst
 * @property {string} [plassering]
 * @property {string} [tekst]
 */

/**
 * @typedef {object} BrregFusjon
 * @property {string} beskrivelse
 * @property {string} [beslutningsdato]
 * @property {Array<BrregDeltakerFusjon>|null} deltakereFusjoner
 * @property {string} kode
 * @property {string} nystifting
 */

/**
 * @typedef {object} BrregKapital
 * @property {string} antallAksjer
 * @property {string} [belop]
 * @property {string} [bundetBelop]
 * @property {Array<*>|null} fritekst
 * @property {string} [fulltInnbetaltBelop]
 * @property {string} [innbetaltBelop]
 * @property {string} [paalydendeBelop]
 * @property {string} sakkyndigRedegjorelse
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
 * @property {string} foretaksform
 * @property {string} [landkode]
 */

/**
 * @typedef {object} BrregMatrikkelnummer
 * @property {number} bruksnummer
 * @property {number} festenummer
 * @property {number} gaardsnummer
 * @property {string} kommunenummer
 * @property {string} matrikkelEnhetId
 * @property {number} rekkefolge
 */

/**
 * @typedef {object} BrregNaeringskode
 * @property {string} beskrivelse
 * @property {boolean} hjelpeenhetskode
 * @property {string} kode
 * @property {number} nivaa
 * @property {number} rekkefolge
 */

/**
 * @typedef {object} BrregNorskregistrertUtenlandskForetak
 * @property {string} aktivitetINorge
 * @property {string} helNorskEierskap
 */

/**
 * @typedef {object} BrregPaategning
 * @property {string} beskrivelse
 * @property {string} kode
 * @property {Array<string>|null} paategningstekst
 * @property {string} register
 */

/**
 * @typedef {object} BrregRegisterIHjemlandet
 * @property {Array<string>|null} adresse
 * @property {string} [landkode]
 * @property {Array<string>|null} navnRegister
 * @property {string} [poststed]
 * @property {string} [utenlandskId]
 */

/**
 * @typedef {object} BrregUnderenhet
 * @property {string} [datoEierskifte]
 * @property {string} [hovedenhet]
 * @property {string} [oppstartsdato]
 */

/**
 * @typedef {object} CommandOptions
 * @property {Array<string>|null} columns
 * @property {Array<string>|null} defaultColumns
 * @property {{[key: string]: string}|null} columnSources
 */

/**
 * What went wrong.
 *
 * @typedef {object} Error
 * @property {string} error
 */

/**
 * A role from one party to another, as Register has it. It is on one of the two parties, and has the other: in to when the role is from the party it is on, and in from when it is to it.
 *
 * @typedef {object} ExternalRoleAssignment
 * @property {RegisterExternalRoleRef} role
 * @property {Person|Organization} [from]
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
 * @property {string} husnummer
 */

/**
 * @typedef {object} FregAdvokatSomKontakt
 * @property {string} organisasjonsnavn
 * @property {string} [organisasjonsnummer]
 * @property {FregPersonnavn} personnavn
 */

/**
 * @typedef {object} FregBibeholdAvNorskStatsborgerskap
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {string} [bibeholdstatus]
 * @property {string} [datoForBibehold]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregBostedsadresse
 * @property {string} aarsak
 * @property {string} [adresseIdentifikatorFraMatrikkelen]
 * @property {string} adressegradering
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} [flyttedato]
 * @property {number} [grunnkrets]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} kilde
 * @property {number} [kirkekrets]
 * @property {FregMatrikkeladresse} [matrikkeladresse]
 * @property {string} [naerAdresseIdentifikatorFraMatrikkelen]
 * @property {string} [opphoerstidspunkt]
 * @property {number} [skolekrets]
 * @property {number} [stemmekrets]
 * @property {FregUkjentBosted} [ukjentBosted]
 * @property {FregVegadresse} [vegadresse]
 */

/**
 * @typedef {object} FregDeltBosted
 * @property {string} aarsak
 * @property {string} adresseIdentifikatorFraMatrikkelen
 * @property {string} adressegradering
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {FregMatrikkeladresse} [matrikkeladresse]
 * @property {string} [naerAdresseIdentifikatorFraMatrikkelen]
 * @property {string} [opphoerstidspunkt]
 * @property {string} sluttdatoForKontrakt
 * @property {string} startdatoForKontrakt
 * @property {FregUkjentBosted} [ukjentBosted]
 * @property {FregVegadresse} vegadresse
 */

/**
 * @typedef {object} FregDoedsfall
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {string} doedsdato
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregFalskIdentitet
 * @property {string} [aarsak]
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erFalsk
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {boolean} [rettIdentitetErUkjent]
 * @property {string} [rettIdentitetVedIdentifikasjonsnummer]
 * @property {FregIdentifiserendeInformasjon} [rettIdentitetVedOpplysninger]
 */

/**
 * @typedef {object} FregFamilierelasjon
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} erGjeldende
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} minRolleForPerson
 * @property {string} [opphoerstidspunkt]
 * @property {string} [relatertPerson]
 * @property {FregRelatertBiPerson} [relatertPersonUtenFolkeregisteridentifikator]
 * @property {string} relatertPersonsRolle
 */

/**
 * @typedef {object} FregFoedsel
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} erGjeldende
 * @property {string} [foedekommuneINorge]
 * @property {string} [foedeland]
 * @property {string} [foedested]
 * @property {string} foedselsaar
 * @property {string} foedselsdato
 * @property {string} [gyldighetstidspunkt]
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregFoedselINorge
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} [foedselsinstitusjonsnavn]
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {number} [rekkefoelgenummer]
 */

/**
 * @typedef {object} FregFolkeregisteridentifikator
 * @property {string} [aarsak]
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} foedselsEllerDNummer
 * @property {string} [gyldighetstidspunkt]
 * @property {string} identifikatortype
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {string} status
 */

/**
 * @typedef {object} FregFolkeregisterpersonnavn
 * @property {string} [aarsak]
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} etternavn
 * @property {string} [forkortetNavn]
 * @property {string} fornavn
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [mellomnavn]
 * @property {string} [opphoerstidspunkt]
 * @property {FregPersonnavn} [originaltNavn]
 */

/**
 * @typedef {object} FregFolkeregisterpersonstatus
 * @property {string} [aarsak]
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 * @property {string} status
 */

/**
 * @typedef {object} FregForeldreansvar
 * @property {string} [aarsak]
 * @property {string} ajourholdstidspunkt
 * @property {string} ansvar
 * @property {string} [ansvarlig]
 * @property {string} [ansvarligOrganisasjon]
 * @property {FregRelatertBiPerson} [ansvarligUtenIdentifikator]
 * @property {string} ansvarssubjekt
 * @property {FregRelatertBiPerson} [ansvarssubjektUtenIdentifikator]
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregFratattRettsligHandleevne
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregGraderingAvAdresse
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} graderingsnivaa
 * @property {string} gyldighetstidspunkt
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregIdentifikasjonsdokument
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {FregTekniskDokumentkontroll} dokumentkontroll
 * @property {boolean} erGjeldende
 * @property {string} [gyldigFra]
 * @property {string} [gyldigTil]
 * @property {string} gyldighetstidspunkt
 * @property {string} identifikasjonsdokumentnummer
 * @property {string} identifikasjonsdokumenttype
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {string} utstederland
 * @property {string} [utstedernavn]
 */

/**
 * @typedef {object} FregIdentifiserendeInformasjon
 * @property {string} foedselsdato
 * @property {string} [kjoenn]
 * @property {FregPersonnavn} personnavn
 * @property {Array<string>|null} statsborgerskap
 */

/**
 * @typedef {object} FregIdentitetsgrunnlag
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} identitetsgrunnlagstatus
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregInnflyttingTilNorge
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} [fraflyttingsland]
 * @property {string} [fraflyttingsstedIUtlandet]
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregInternasjonalAdresse
 * @property {string} [adressenavn]
 * @property {string} [boenhet]
 * @property {string} byEllerStedsnavn
 * @property {string} [bygning]
 * @property {string} [coAdressenavn]
 * @property {string} [distriktsnavn]
 * @property {string} [etasjenummer]
 * @property {string} landkode
 * @property {string} [postboks]
 * @property {string} [postkode]
 * @property {string} [region]
 */

/**
 * @typedef {object} FregInternasjonalAdresseIFrittFormat
 * @property {Array<string>|null} adresselinje
 * @property {string} [byEllerStedsnavn]
 * @property {string} landkode
 * @property {string} [postkode]
 */

/**
 * @typedef {object} FregKontaktadresse
 * @property {string} [aarsak]
 * @property {string} [adresseIdentifikatorFraMatrikkelen]
 * @property {string} adressegradering
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 * @property {FregPostadresseIFrittFormat} [postadresseIFrittFormat]
 * @property {FregPostboksadresse} [postboksadresse]
 * @property {FregVegadresseForPost} [vegadresse]
 */

/**
 * @typedef {object} FregKontaktadresseForDoedsbo
 * @property {Array<string>|null} adresselinje
 * @property {string} [landkode]
 * @property {string} postnummer
 * @property {string} poststedsnavn
 */

/**
 * @typedef {object} FregKontaktadresseIUtlandet
 * @property {string} aarsak
 * @property {string} adressegradering
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {FregInternasjonalAdresse} [utenlandskAdresse]
 * @property {FregInternasjonalAdresseIFrittFormat} [utenlandskAdresseIFrittFormat]
 */

/**
 * @typedef {object} FregKontaktinformasjonForDoedsbo
 * @property {string} aarsak
 * @property {FregKontaktadresseForDoedsbo} adresse
 * @property {FregAdvokatSomKontakt} [advokat]
 * @property {string} ajourholdstidspunkt
 * @property {string} attestutstedelsesdato
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {FregOrganisasjonSomKontakt} [organisasjon]
 * @property {FregPersonSomKontakt} [person]
 * @property {string} skifteform
 */

/**
 * @typedef {object} FregMatrikkeladresse
 * @property {string} [adressetilleggsnavn]
 * @property {string} [bruksenhetsnummer]
 * @property {string} [bruksenhetstype]
 * @property {string} [coAdressenavn]
 * @property {FregMatrikkelnummer} matrikkelnummer
 * @property {FregPoststed} poststed
 * @property {number} undernummer
 */

/**
 * @typedef {object} FregMatrikkelnummer
 * @property {number} bruksnummer
 * @property {number} festenummer
 * @property {number} gaardsnummer
 * @property {string} kommunenummer
 */

/**
 * @typedef {object} FregOpphold
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {string} oppholdFra
 * @property {string} [oppholdTil]
 * @property {string} oppholdstillatelse
 */

/**
 * @typedef {object} FregOppholdPaaSvalbard
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {number} [antallTidligereOpphold]
 * @property {string} [antattOppholdsvarighet]
 * @property {boolean} [erGjeldende]
 * @property {string} [fraflyttingskommunenummer]
 * @property {string} [fraflyttingsland]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 * @property {string} [sluttdato]
 * @property {string} [startdato]
 */

/**
 * @typedef {object} FregOppholdsadresse
 * @property {string} aarsak
 * @property {string} [adresseIdentifikatorFraMatrikkelen]
 * @property {string} adressegradering
 * @property {boolean} [adressenErUkjent]
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {FregMatrikkeladresse} [matrikkeladresse]
 * @property {string} [opphoerstidspunkt]
 * @property {string} [oppholdAnnetSted]
 * @property {string} oppholdsadressedato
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
 * @property {string} foedselsEllerDNummer
 * @property {string} [foedselsdato]
 * @property {FregPersonnavn} [personnavn]
 */

/**
 * @typedef {object} FregPersonidentifikasjon
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} identifikasjonsnummer
 * @property {string} identifikasjonsnummertype
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {string} utstederland
 */

/**
 * @typedef {object} FregPersonkjoenn
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} erGjeldende
 * @property {string} [gyldighetstidspunkt]
 * @property {string} kilde
 * @property {string} kjoenn
 * @property {string} [opphoerstidspunkt]
 */

/**
 * @typedef {object} FregPersonnavn
 * @property {string} etternavn
 * @property {string} fornavn
 * @property {string} [mellomnavn]
 */

/**
 * @typedef {object} FregPostadresseIFrittFormat
 * @property {Array<string>} [adresselinje]
 * @property {FregPoststed} [poststed]
 */

/**
 * @typedef {object} FregPostboksadresse
 * @property {string} postboks
 * @property {string} [postbokseier]
 * @property {FregPoststed} poststed
 */

/**
 * @typedef {object} FregPoststed
 * @property {string} postnummer
 * @property {string} poststedsnavn
 */

/**
 * @typedef {object} FregPreferertKontaktadresse
 * @property {string} [aarsak]
 * @property {string} [adressegradering]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {FregAdresseIFrittFormat} [kontaktadresseIFrittFormat]
 * @property {string} [opphoerstidspunkt]
 * @property {string} [valg]
 */

/**
 * @typedef {object} FregRelatertBiPerson
 * @property {string} foedselsdato
 * @property {string} [kjoenn]
 * @property {FregPersonnavn} navn
 * @property {string} [statsborgerskap]
 */

/**
 * @typedef {object} FregRettsligHandleevne
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {string} rettsligHandleevneomfang
 */

/**
 * @typedef {object} FregSametingetsValgmanntall
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} [erGjeldende]
 * @property {string} [forhold]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 * @property {string} [vedtaksdato]
 */

/**
 * @typedef {object} FregSamiskSpraak
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} [erGjeldende]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [opphoerstidspunkt]
 * @property {Array<string>} [spraak]
 */

/**
 * @typedef {object} FregSivilstand
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} erGjeldende
 * @property {string} [gyldighetstidspunkt]
 * @property {string} [kilde]
 * @property {string} [kommune]
 * @property {string} [myndighet]
 * @property {string} [opphoerstidspunkt]
 * @property {string} [relatertVedSivilstand]
 * @property {string} sivilstand
 * @property {string} [sivilstandsdato]
 * @property {string} [sted]
 * @property {string} [utland]
 */

/**
 * @typedef {object} FregStatsborgerskap
 * @property {string} [aarsak]
 * @property {string} [ajourholdstidspunkt]
 * @property {boolean} erGjeldende
 * @property {string} [ervervsdato]
 * @property {string} [gyldighetstidspunkt]
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {string} statsborgerskap
 */

/**
 * @typedef {object} FregTekniskDokumentkontroll
 * @property {string} dokumentkontrollstatus
 * @property {string} dokumentkontrolltidspunkt
 */

/**
 * @typedef {object} FregUkjentBosted
 * @property {string} [bostedskommune]
 */

/**
 * @typedef {object} FregUtflyttingFraNorge
 * @property {string} aarsak
 * @property {string} ajourholdstidspunkt
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {string} tilflyttingsland
 * @property {string} [tilflyttingsstedIUtlandet]
 * @property {string} [utflyttingsdato]
 */

/**
 * @typedef {object} FregVegadresse
 * @property {string} adressekode
 * @property {string} adressenavn
 * @property {FregAdressenummer} [adressenummer]
 * @property {string} [adressetilleggsnavn]
 * @property {string} [bruksenhetsnummer]
 * @property {string} [bruksenhetstype]
 * @property {string} [coAdressenavn]
 * @property {string} kommunenummer
 * @property {FregPoststed} poststed
 */

/**
 * @typedef {object} FregVegadresseForPost
 * @property {string} adressekode
 * @property {string} adressenavn
 * @property {FregAdressenummer} adressenummer
 * @property {string} [adressetilleggsnavn]
 * @property {string} bruksenhetsnummer
 * @property {string} [coAdressenavn]
 * @property {FregPoststed} poststed
 */

/**
 * @typedef {object} FregVergeRepresentantEllerFullmektig
 * @property {string} [foedselsEllerDNummer]
 * @property {FregPersonnavn} [navn]
 * @property {FregIdentifiserendeInformasjon} [navnFoedselsdato]
 * @property {string} [omfang]
 * @property {boolean} [omfangetErInnenPersonligOmraade]
 * @property {Array<FregVergeTjenesteomraade>} [tjenesteomraade]
 */

/**
 * @typedef {object} FregVergeTjenesteomraade
 * @property {string} vergeTjenesteoppgave
 * @property {string} vergeTjenestevirksomhet
 */

/**
 * @typedef {object} FregVergemaalRepresentasjonEllerFremtidsfullmakt
 * @property {string} [aarsak]
 * @property {string} ajourholdstidspunkt
 * @property {string} embete
 * @property {boolean} erGjeldende
 * @property {string} gyldighetstidspunkt
 * @property {string} kilde
 * @property {string} [opphoerstidspunkt]
 * @property {FregVergeRepresentantEllerFullmektig} verge
 * @property {string} vergemaaltype
 */

/**
 * The choices of the web page: the environments, and for each find endpoint its columns and the values of its query parameters.
 *
 * @typedef {object} Options
 * @property {Array<string>|null} environments
 * @property {string} defaultEnv
 * @property {PersonOptions} persons
 * @property {OrganizationOptions} organizations
 * @property {CommandOptions} roles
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
 * @property {Array<string>|null} [aktivitetBransje]
 * @property {string} [ansvarsbegrensning]
 * @property {number} [antallAnsatte]
 * @property {string} [bedriftsforsamling]
 * @property {Array<BrregKode>|null} [enhetstatuser]
 * @property {Array<*>|null} [finansielleInstrumenter]
 * @property {Array<BrregFisjon>|null} [fisjoner]
 * @property {BrregAdresse} [forretningsadresse]
 * @property {BrregFravalgAvRevisjon} [fravalgAvRevisjon]
 * @property {Array<BrregKode>|null} [frivilligMvaRegistrert]
 * @property {Array<*>|null} [fullmakter]
 * @property {Array<BrregFusjon>|null} [fusjoner]
 * @property {string} [harAnsatte]
 * @property {BrregKode} [institusjonellSektorkode]
 * @property {BrregKapital} [kapital]
 * @property {string} [kjonnsrepresentasjon]
 * @property {string} [kommuneEnhet]
 * @property {string} [konkurs]
 * @property {BrregLovgivningOgForetaksformIHjemlandet} [lovgivningOgForetaksformIHjemlandet]
 * @property {string} [maalform]
 * @property {Array<BrregMatrikkelnummer>|null} [matrikkelnummer]
 * @property {string} [mobilnummer]
 * @property {Array<BrregNaeringskode>|null} [naeringskoder]
 * @property {string} [navn]
 * @property {string} [nettadresse]
 * @property {BrregNorskregistrertUtenlandskForetak} [norskregistrertUtenlandskForetak]
 * @property {Array<string>|null} [oppdeltNavn]
 * @property {BrregKode} [organisasjonsform]
 * @property {Array<string>|null} [organisasjonsledd]
 * @property {string} [organisasjonsnummer]
 * @property {Array<BrregPaategning>|null} [paategninger]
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
 * @property {string} [sisteInnsendteAarsregnskap]
 * @property {string} [slettetIEnhetsregisteret]
 * @property {string} [slettetIForetaksregisteret]
 * @property {string} [stiftelsesdato]
 * @property {string} [telefonnummer]
 * @property {string} [underAvvikling]
 * @property {string} [underTvangsavviklingEllerTvangsopplosning]
 * @property {BrregUnderenhet} [underenhet]
 * @property {string} [vedtektsdato]
 * @property {Array<string>|null} [vedtektsfestetFormaal]
 * @property {Array<Rollegruppe>} [rollegrupper]
 * @property {RegisterOrganization} [party]
 * @property {Array<ExternalRoleAssignment>} [externalRoles]
 */

/**
 * @typedef {object} OrganizationOptions
 * @property {Array<string>|null} columns
 * @property {Array<string>|null} defaultColumns
 * @property {{[key: string]: string}|null} columnSources
 * @property {Array<string>|null} unitTypes
 * @property {{[key: string]: string}|null} unitTypeNames
 * @property {string} defaultUnitType
 * @property {Array<string>|null} role
 * @property {{[key: string]: Array<string>}|null} roleByUnitType
 * @property {Array<string>|null} rolleinnehaver
 * @property {{[key: string]: Array<string>}|null} roleByRolleinnehaver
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
 * @property {FregFalskIdentitet} [falskIdentitet]
 * @property {Array<FregFamilierelasjon>} [familierelasjon]
 * @property {Array<FregFoedsel>} [foedsel]
 * @property {Array<FregFoedselINorge>} [foedselINorge]
 * @property {Array<FregForeldreansvar>} [foreldreansvar]
 * @property {Array<FregSametingetsValgmanntall>} [forholdTilSametingetsValgmanntall]
 * @property {Array<FregFratattRettsligHandleevne>} [fratattRettsligHandleevne]
 * @property {Array<FregFolkeregisteridentifikator>|null} [identifikasjonsnummer]
 * @property {Array<FregIdentitetsgrunnlag>} [identitetsgrunnlag]
 * @property {Array<FregInnflyttingTilNorge>} [innflytting]
 * @property {Array<FregPersonkjoenn>} [kjoenn]
 * @property {Array<FregKontaktinformasjonForDoedsbo>} [kontaktinformasjonForDoedsbo]
 * @property {Array<FregIdentifikasjonsdokument>} [legitimasjonsdokument]
 * @property {Array<FregFolkeregisterpersonnavn>} [navn]
 * @property {Array<FregOpphold>} [opphold]
 * @property {Array<FregOppholdPaaSvalbard>} [oppholdPaaSvalbard]
 * @property {Array<FregOppholdsadresse>} [oppholdsadresse]
 * @property {Array<FregKontaktadresse>} [postadresse]
 * @property {Array<FregKontaktadresseIUtlandet>} [postadresseIUtlandet]
 * @property {Array<FregPreferertKontaktadresse>} [preferertKontaktadresse]
 * @property {Array<FregRettsligHandleevne>} [rettsligHandleevne]
 * @property {Array<FregSivilstand>|null} [sivilstand]
 * @property {Array<FregStatsborgerskap>} [statsborgerskap]
 * @property {Array<FregFolkeregisterpersonstatus>|null} [status]
 * @property {Array<FregPersonidentifikasjon>} [utenlandskPersonidentifikasjon]
 * @property {Array<FregUtflyttingFraNorge>} [utflytting]
 * @property {Array<FregPersonidentifikasjon>} [utlendingsmyndighetenesIdentifikasjonsnummer]
 * @property {Array<FregVergemaalRepresentasjonEllerFremtidsfullmakt>} [vergemaalEllerFremtidsfullmakt]
 * @property {RegisterPerson} [party]
 * @property {Array<ExternalRoleAssignment>} [externalRoles]
 */

/**
 * @typedef {object} PersonOptions
 * @property {Array<string>|null} columns
 * @property {Array<string>|null} defaultColumns
 * @property {{[key: string]: string}|null} columnSources
 * @property {Array<string>|null} personstatus
 * @property {Array<string>|null} verge
 */

/**
 * @typedef {object} RegisterExternalRoleRef
 * @property {string} source
 * @property {string} identifier
 * @property {string} urn
 */

/**
 * @typedef {object} RegisterMailingAddress
 * @property {string} [address]
 * @property {string} [postalCode]
 * @property {string} [city]
 */

/**
 * The organization in Register.
 *
 * @typedef {object} RegisterOrganization
 * @property {string} partyUuid
 * @property {number} [versionId]
 * @property {string} [urn]
 * @property {string} [externalUrn]
 * @property {number} [partyId]
 * @property {string} [partyType]
 * @property {string} [displayName]
 * @property {string} [createdAt]
 * @property {string} [modifiedAt]
 * @property {boolean} [isDeleted]
 * @property {string} [deletedAt]
 * @property {RegisterPartyUser} [user]
 * @property {string} [source]
 * @property {RegisterMailingAddress} [mailingAddress]
 * @property {string} [organizationIdentifier]
 * @property {string} [unitStatus]
 * @property {string} [unitType]
 * @property {string} [telephoneNumber]
 * @property {string} [mobileNumber]
 * @property {string} [faxNumber]
 * @property {string} [emailAddress]
 * @property {string} [internetAddress]
 * @property {RegisterMailingAddress} [businessAddress]
 */

/**
 * @typedef {object} RegisterPartyUser
 * @property {number} [userId]
 * @property {string} [username]
 * @property {Array<number>} [userIds]
 * @property {Array<string>} [usernames]
 */

/**
 * The person in Register.
 *
 * @typedef {object} RegisterPerson
 * @property {string} partyUuid
 * @property {number} [versionId]
 * @property {string} [urn]
 * @property {string} [externalUrn]
 * @property {number} [partyId]
 * @property {string} [partyType]
 * @property {string} [displayName]
 * @property {string} [createdAt]
 * @property {string} [modifiedAt]
 * @property {boolean} [isDeleted]
 * @property {string} [deletedAt]
 * @property {RegisterPartyUser} [user]
 * @property {string} [source]
 * @property {RegisterMailingAddress} [mailingAddress]
 * @property {string} [personIdentifier]
 * @property {string} [firstName]
 * @property {string} [middleName]
 * @property {string} [lastName]
 * @property {string} [shortName]
 * @property {RegisterStreetAddress} [address]
 * @property {string} [dateOfBirth]
 * @property {string} [dateOfDeath]
 */

/**
 * @typedef {object} RegisterStreetAddress
 * @property {string} [municipalNumber]
 * @property {string} [municipalName]
 * @property {string} [streetName]
 * @property {string} [houseNumber]
 * @property {string} [houseLetter]
 * @property {string} [postalCode]
 * @property {string} [city]
 */

/**
 * @typedef {object} Rolle
 * @property {string} [ansvarsandel]
 * @property {string} [fratraadt]
 * @property {Array<*>|null} fritekst
 * @property {number} rekkefolge
 * @property {BrregKode} type
 * @property {BrregKode} valgtAv
 * @property {RegisterExternalRoleRef} [role]
 * @property {RollePerson} person
 * @property {RolleVirksomhet} virksomhet
 */

/**
 * @typedef {object} RollePerson
 * @property {string} [foedselsnummer]
 * @property {Array<FregGraderingAvAdresse>} [adressebeskyttelse]
 * @property {Array<FregBibeholdAvNorskStatsborgerskap>} [bibehold]
 * @property {Array<FregBostedsadresse>} [bostedsadresse]
 * @property {Array<FregSamiskSpraak>} [brukAvSamiskSpraak]
 * @property {Array<FregDeltBosted>} [deltBosted]
 * @property {FregDoedsfall} [doedsfall]
 * @property {FregFalskIdentitet} [falskIdentitet]
 * @property {Array<FregFamilierelasjon>} [familierelasjon]
 * @property {Array<FregFoedsel>} [foedsel]
 * @property {Array<FregFoedselINorge>} [foedselINorge]
 * @property {Array<FregForeldreansvar>} [foreldreansvar]
 * @property {Array<FregSametingetsValgmanntall>} [forholdTilSametingetsValgmanntall]
 * @property {Array<FregFratattRettsligHandleevne>} [fratattRettsligHandleevne]
 * @property {Array<FregFolkeregisteridentifikator>|null} [identifikasjonsnummer]
 * @property {Array<FregIdentitetsgrunnlag>} [identitetsgrunnlag]
 * @property {Array<FregInnflyttingTilNorge>} [innflytting]
 * @property {Array<FregPersonkjoenn>} [kjoenn]
 * @property {Array<FregKontaktinformasjonForDoedsbo>} [kontaktinformasjonForDoedsbo]
 * @property {Array<FregIdentifikasjonsdokument>} [legitimasjonsdokument]
 * @property {Array<FregFolkeregisterpersonnavn>} [navn]
 * @property {Array<FregOpphold>} [opphold]
 * @property {Array<FregOppholdPaaSvalbard>} [oppholdPaaSvalbard]
 * @property {Array<FregOppholdsadresse>} [oppholdsadresse]
 * @property {Array<FregKontaktadresse>} [postadresse]
 * @property {Array<FregKontaktadresseIUtlandet>} [postadresseIUtlandet]
 * @property {Array<FregPreferertKontaktadresse>} [preferertKontaktadresse]
 * @property {Array<FregRettsligHandleevne>} [rettsligHandleevne]
 * @property {Array<FregSivilstand>|null} [sivilstand]
 * @property {Array<FregStatsborgerskap>} [statsborgerskap]
 * @property {Array<FregFolkeregisterpersonstatus>|null} [status]
 * @property {Array<FregPersonidentifikasjon>} [utenlandskPersonidentifikasjon]
 * @property {Array<FregUtflyttingFraNorge>} [utflytting]
 * @property {Array<FregPersonidentifikasjon>} [utlendingsmyndighetenesIdentifikasjonsnummer]
 * @property {Array<FregVergemaalRepresentasjonEllerFremtidsfullmakt>} [vergemaalEllerFremtidsfullmakt]
 * @property {RegisterPerson} [party]
 * @property {Array<ExternalRoleAssignment>} [externalRoles]
 */

/**
 * @typedef {RolleVirksomhetProperties & {"e-post"?: string}} RolleVirksomhet
 */

/**
 * The properties of RolleVirksomhet but e-post, whose names a @property cannot have.
 *
 * @typedef {object} RolleVirksomhetProperties
 * @property {string} [organisasjonsnummer]
 * @property {Array<string>|null} [aktivitetBransje]
 * @property {string} [ansvarsbegrensning]
 * @property {number} [antallAnsatte]
 * @property {string} [bedriftsforsamling]
 * @property {Array<BrregKode>|null} [enhetstatuser]
 * @property {Array<*>|null} [finansielleInstrumenter]
 * @property {Array<BrregFisjon>|null} [fisjoner]
 * @property {BrregAdresse} [forretningsadresse]
 * @property {BrregFravalgAvRevisjon} [fravalgAvRevisjon]
 * @property {Array<BrregKode>|null} [frivilligMvaRegistrert]
 * @property {Array<*>|null} [fullmakter]
 * @property {Array<BrregFusjon>|null} [fusjoner]
 * @property {string} [harAnsatte]
 * @property {BrregKode} [institusjonellSektorkode]
 * @property {BrregKapital} [kapital]
 * @property {string} [kjonnsrepresentasjon]
 * @property {string} [kommuneEnhet]
 * @property {string} [konkurs]
 * @property {BrregLovgivningOgForetaksformIHjemlandet} [lovgivningOgForetaksformIHjemlandet]
 * @property {string} [maalform]
 * @property {Array<BrregMatrikkelnummer>|null} [matrikkelnummer]
 * @property {string} [mobilnummer]
 * @property {Array<BrregNaeringskode>|null} [naeringskoder]
 * @property {string} [navn]
 * @property {string} [nettadresse]
 * @property {BrregNorskregistrertUtenlandskForetak} [norskregistrertUtenlandskForetak]
 * @property {Array<string>|null} [oppdeltNavn]
 * @property {BrregKode} [organisasjonsform]
 * @property {Array<string>|null} [organisasjonsledd]
 * @property {Array<BrregPaategning>|null} [paategninger]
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
 * @property {string} [sisteInnsendteAarsregnskap]
 * @property {string} [slettetIEnhetsregisteret]
 * @property {string} [slettetIForetaksregisteret]
 * @property {string} [stiftelsesdato]
 * @property {string} [telefonnummer]
 * @property {string} [underAvvikling]
 * @property {string} [underTvangsavviklingEllerTvangsopplosning]
 * @property {BrregUnderenhet} [underenhet]
 * @property {string} [vedtektsdato]
 * @property {Array<string>|null} [vedtektsfestetFormaal]
 * @property {Array<Rollegruppe>} [rollegrupper]
 * @property {RegisterOrganization} [party]
 * @property {Array<ExternalRoleAssignment>} [externalRoles]
 */

/**
 * @typedef {object} Rollegruppe
 * @property {Array<BrregFritekst>|null} fritekst
 * @property {Array<Rolle>|null} roller
 * @property {BrregKode} type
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
export const RolleVirksomhet = undefined;
export const Rollegruppe = undefined;
