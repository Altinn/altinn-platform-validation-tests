// Package freg has the documents in Tenor's source freg, Folkeregisteret: the
// kildedata of each hit. The types follow the schema Folkeregisterperson in
// Skatteetaten's spec Folkeregisteret - offentlig med hjemmel 1.6.2, on
// SwaggerHub, with the schema's names. Every document in a sample of 2008
// from Tenor (December 2026) follows it.
//
// Values are kept as Tenor has them, dates and times as text. A field is
// written even when it is empty if every document in the sample had it;
// other fields are left out when empty.
package freg

// Folkeregisterperson is the schema Folkeregisterperson.
type Folkeregisterperson struct {
	Adressebeskyttelse                           []GraderingAvAdresse                           `json:"adressebeskyttelse,omitempty"`
	Bibehold                                     []BibeholdAvNorskStatsborgerskap               `json:"bibehold,omitempty"`
	Bostedsadresse                               []Bostedsadresse                               `json:"bostedsadresse,omitempty"`
	BrukAvSamiskSpraak                           []SamiskSpraak                                 `json:"brukAvSamiskSpraak,omitempty"`
	DeltBosted                                   []DeltBosted                                   `json:"deltBosted,omitempty"`
	Doedsfall                                    *Doedsfall                                     `json:"doedsfall,omitempty"`
	FalskIdentitet                               *FalskIdentitet                                `json:"falskIdentitet,omitempty"`
	Familierelasjon                              []Familierelasjon                              `json:"familierelasjon,omitempty"`
	Foedsel                                      []Foedsel                                      `json:"foedsel,omitempty"`
	FoedselINorge                                []FoedselINorge                                `json:"foedselINorge,omitempty"`
	Foreldreansvar                               []Foreldreansvar                               `json:"foreldreansvar,omitempty"`
	ForholdTilSametingetsValgmanntall            []SametingetsValgmanntall                      `json:"forholdTilSametingetsValgmanntall,omitempty"`
	FratattRettsligHandleevne                    []FratattRettsligHandleevne                    `json:"fratattRettsligHandleevne,omitempty"`
	Identifikasjonsnummer                        []Folkeregisteridentifikator                   `json:"identifikasjonsnummer"`
	Identitetsgrunnlag                           []Identitetsgrunnlag                           `json:"identitetsgrunnlag,omitempty"`
	Innflytting                                  []InnflyttingTilNorge                          `json:"innflytting,omitempty"`
	Kjoenn                                       []Personkjoenn                                 `json:"kjoenn,omitempty"`
	KontaktinformasjonForDoedsbo                 []KontaktinformasjonForDoedsbo                 `json:"kontaktinformasjonForDoedsbo,omitempty"`
	Legitimasjonsdokument                        []Identifikasjonsdokument                      `json:"legitimasjonsdokument,omitempty"`
	Navn                                         []Folkeregisterpersonnavn                      `json:"navn,omitempty"`
	Opphold                                      []Opphold                                      `json:"opphold,omitempty"`
	OppholdPaaSvalbard                           []OppholdPaaSvalbard                           `json:"oppholdPaaSvalbard,omitempty"`
	Oppholdsadresse                              []Oppholdsadresse                              `json:"oppholdsadresse,omitempty"`
	Postadresse                                  []Kontaktadresse                               `json:"postadresse,omitempty"`
	PostadresseIUtlandet                         []KontaktadresseIUtlandet                      `json:"postadresseIUtlandet,omitempty"`
	PreferertKontaktadresse                      []PreferertKontaktadresse                      `json:"preferertKontaktadresse,omitempty"`
	RettsligHandleevne                           []RettsligHandleevne                           `json:"rettsligHandleevne,omitempty"`
	Sivilstand                                   []Sivilstand                                   `json:"sivilstand"`
	Statsborgerskap                              []Statsborgerskap                              `json:"statsborgerskap,omitempty"`
	Status                                       []Folkeregisterpersonstatus                    `json:"status"`
	UtenlandskPersonidentifikasjon               []Personidentifikasjon                         `json:"utenlandskPersonidentifikasjon,omitempty"`
	Utflytting                                   []UtflyttingFraNorge                           `json:"utflytting,omitempty"`
	UtlendingsmyndighetenesIdentifikasjonsnummer []Personidentifikasjon                         `json:"utlendingsmyndighetenesIdentifikasjonsnummer,omitempty"`
	VergemaalEllerFremtidsfullmakt               []VergemaalRepresentasjonEllerFremtidsfullmakt `json:"vergemaalEllerFremtidsfullmakt,omitempty"`
}

// GraderingAvAdresse is the schema GraderingAvAdresse.
type GraderingAvAdresse struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// One of ugradert, klientadresse, fortrolig, strengtFortrolig.
	Graderingsnivaa string `json:"graderingsnivaa"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// BibeholdAvNorskStatsborgerskap is the schema BibeholdAvNorskStatsborgerskap. It was not in the sample.
type BibeholdAvNorskStatsborgerskap struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	// One of harBibehold, harIkkeLengerBibehold, norskStatsborgerTrengerIkkeBibehold.
	Bibeholdstatus string `json:"bibeholdstatus,omitempty"`
	// A date, e.g. 2006-01-02.
	DatoForBibehold string `json:"datoForBibehold,omitempty"`
	ErGjeldende     *bool  `json:"erGjeldende,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// Bostedsadresse is the schema Bostedsadresse.
type Bostedsadresse struct {
	Aarsak                             string `json:"aarsak"`
	AdresseIdentifikatorFraMatrikkelen string `json:"adresseIdentifikatorFraMatrikkelen,omitempty"`
	// One of ugradert, klientadresse, fortrolig, strengtFortrolig.
	Adressegradering string `json:"adressegradering"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A date, e.g. 2006-01-02.
	Flyttedato string `json:"flyttedato,omitempty"`
	Grunnkrets *int64 `json:"grunnkrets,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt                    string            `json:"gyldighetstidspunkt,omitempty"`
	Kilde                                  string            `json:"kilde"`
	Kirkekrets                             *int64            `json:"kirkekrets,omitempty"`
	Matrikkeladresse                       *Matrikkeladresse `json:"matrikkeladresse,omitempty"`
	NaerAdresseIdentifikatorFraMatrikkelen string            `json:"naerAdresseIdentifikatorFraMatrikkelen,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string        `json:"opphoerstidspunkt,omitempty"`
	Skolekrets        *int64        `json:"skolekrets,omitempty"`
	Stemmekrets       *int64        `json:"stemmekrets,omitempty"`
	UkjentBosted      *UkjentBosted `json:"ukjentBosted,omitempty"`
	Vegadresse        *Vegadresse   `json:"vegadresse,omitempty"`
}

// Matrikkeladresse is the schema Matrikkeladresse.
type Matrikkeladresse struct {
	Adressetilleggsnavn string `json:"adressetilleggsnavn,omitempty"`
	Bruksenhetsnummer   string `json:"bruksenhetsnummer,omitempty"`
	// One of bolig, annetEnnBolig, fritidsbolig, ikkeGodkjentBolig, unummerertBruksenhet.
	Bruksenhetstype string          `json:"bruksenhetstype,omitempty"`
	CoAdressenavn   string          `json:"coAdressenavn,omitempty"`
	Matrikkelnummer Matrikkelnummer `json:"matrikkelnummer"`
	Poststed        Poststed        `json:"poststed"`
	Undernummer     int64           `json:"undernummer"`
}

// Matrikkelnummer is the schema Matrikkelnummer.
type Matrikkelnummer struct {
	Bruksnummer   int64  `json:"bruksnummer"`
	Festenummer   int64  `json:"festenummer"`
	Gaardsnummer  int64  `json:"gaardsnummer"`
	Kommunenummer string `json:"kommunenummer"`
}

// Poststed is the schema Poststed.
type Poststed struct {
	Postnummer    string `json:"postnummer"`
	Poststedsnavn string `json:"poststedsnavn"`
}

// UkjentBosted is the schema UkjentBosted.
type UkjentBosted struct {
	Bostedskommune string `json:"bostedskommune,omitempty"`
}

// Vegadresse is the schema Vegadresse.
type Vegadresse struct {
	Adressekode         string         `json:"adressekode"`
	Adressenavn         string         `json:"adressenavn"`
	Adressenummer       *Adressenummer `json:"adressenummer,omitempty"`
	Adressetilleggsnavn string         `json:"adressetilleggsnavn,omitempty"`
	Bruksenhetsnummer   string         `json:"bruksenhetsnummer,omitempty"`
	// One of bolig, annetEnnBolig, fritidsbolig, ikkeGodkjentBolig, unummerertBruksenhet.
	Bruksenhetstype string   `json:"bruksenhetstype,omitempty"`
	CoAdressenavn   string   `json:"coAdressenavn,omitempty"`
	Kommunenummer   string   `json:"kommunenummer"`
	Poststed        Poststed `json:"poststed"`
}

// Adressenummer is the schema Adressenummer.
type Adressenummer struct {
	Husbokstav string `json:"husbokstav,omitempty"`
	Husnummer  string `json:"husnummer"`
}

// SamiskSpraak is the schema SamiskSpraak. It was not in the sample.
type SamiskSpraak struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         *bool  `json:"erGjeldende,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string   `json:"opphoerstidspunkt,omitempty"`
	Spraak            []string `json:"spraak,omitempty"`
}

// DeltBosted is the schema DeltBosted.
type DeltBosted struct {
	Aarsak                             string `json:"aarsak"`
	AdresseIdentifikatorFraMatrikkelen string `json:"adresseIdentifikatorFraMatrikkelen"`
	// One of ugradert, klientadresse, fortrolig, strengtFortrolig.
	Adressegradering string `json:"adressegradering"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt                    string            `json:"gyldighetstidspunkt"`
	Kilde                                  string            `json:"kilde"`
	Matrikkeladresse                       *Matrikkeladresse `json:"matrikkeladresse,omitempty"`
	NaerAdresseIdentifikatorFraMatrikkelen string            `json:"naerAdresseIdentifikatorFraMatrikkelen,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// A date, e.g. 2006-01-02.
	SluttdatoForKontrakt string `json:"sluttdatoForKontrakt"`
	// A date, e.g. 2006-01-02.
	StartdatoForKontrakt string        `json:"startdatoForKontrakt"`
	UkjentBosted         *UkjentBosted `json:"ukjentBosted,omitempty"`
	Vegadresse           Vegadresse    `json:"vegadresse"`
}

// Doedsfall is the schema Doedsfall.
type Doedsfall struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	// A date, e.g. 2006-01-02.
	Doedsdato   string `json:"doedsdato"`
	ErGjeldende bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// FalskIdentitet is the schema FalskIdentitet.
type FalskIdentitet struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErFalsk             bool   `json:"erFalsk"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt                     string                      `json:"opphoerstidspunkt,omitempty"`
	RettIdentitetErUkjent                 *bool                       `json:"rettIdentitetErUkjent,omitempty"`
	RettIdentitetVedIdentifikasjonsnummer string                      `json:"rettIdentitetVedIdentifikasjonsnummer,omitempty"`
	RettIdentitetVedOpplysninger          *IdentifiserendeInformasjon `json:"rettIdentitetVedOpplysninger,omitempty"`
}

// IdentifiserendeInformasjon is the schema IdentifiserendeInformasjon.
type IdentifiserendeInformasjon struct {
	// A date, e.g. 2006-01-02.
	Foedselsdato string `json:"foedselsdato"`
	// One of kvinne, mann.
	Kjoenn          string     `json:"kjoenn,omitempty"`
	Personnavn      Personnavn `json:"personnavn"`
	Statsborgerskap []string   `json:"statsborgerskap"`
}

// Personnavn is the schema Personnavn.
type Personnavn struct {
	Etternavn  string `json:"etternavn"`
	Fornavn    string `json:"fornavn"`
	Mellomnavn string `json:"mellomnavn,omitempty"`
}

// Familierelasjon is the schema Familierelasjon.
type Familierelasjon struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	// One of mor, far, medmor, barn, soesken, ektefelleEllerPartner, doedfoedtBarn.
	MinRolleForPerson string `json:"minRolleForPerson"`
	// A time in RFC 3339.
	Opphoerstidspunkt                            string            `json:"opphoerstidspunkt,omitempty"`
	RelatertPerson                               string            `json:"relatertPerson,omitempty"`
	RelatertPersonUtenFolkeregisteridentifikator *RelatertBiPerson `json:"relatertPersonUtenFolkeregisteridentifikator,omitempty"`
	// One of mor, far, medmor, barn, soesken, ektefelleEllerPartner, doedfoedtBarn.
	RelatertPersonsRolle string `json:"relatertPersonsRolle"`
}

// RelatertBiPerson is the schema RelatertBiPerson.
type RelatertBiPerson struct {
	// A date, e.g. 2006-01-02.
	Foedselsdato string `json:"foedselsdato"`
	// One of kvinne, mann.
	Kjoenn          string     `json:"kjoenn,omitempty"`
	Navn            Personnavn `json:"navn"`
	Statsborgerskap string     `json:"statsborgerskap,omitempty"`
}

// Foedsel is the schema Foedsel.
type Foedsel struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         bool   `json:"erGjeldende"`
	FoedekommuneINorge  string `json:"foedekommuneINorge,omitempty"`
	Foedeland           string `json:"foedeland,omitempty"`
	Foedested           string `json:"foedested,omitempty"`
	Foedselsaar         string `json:"foedselsaar"`
	// A date, e.g. 2006-01-02.
	Foedselsdato string `json:"foedselsdato"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// FoedselINorge is the schema FoedselINorge.
type FoedselINorge struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt      string `json:"ajourholdstidspunkt"`
	ErGjeldende              bool   `json:"erGjeldende"`
	Foedselsinstitusjonsnavn string `json:"foedselsinstitusjonsnavn,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	Rekkefoelgenummer *int64 `json:"rekkefoelgenummer,omitempty"`
}

// Foreldreansvar is the schema Foreldreansvar.
type Foreldreansvar struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	// One of felles, mor, far, medmor, andre, ukjent.
	Ansvar                          string            `json:"ansvar"`
	Ansvarlig                       string            `json:"ansvarlig,omitempty"`
	AnsvarligOrganisasjon           string            `json:"ansvarligOrganisasjon,omitempty"`
	AnsvarligUtenIdentifikator      *RelatertBiPerson `json:"ansvarligUtenIdentifikator,omitempty"`
	Ansvarssubjekt                  string            `json:"ansvarssubjekt"`
	AnsvarssubjektUtenIdentifikator *RelatertBiPerson `json:"ansvarssubjektUtenIdentifikator,omitempty"`
	ErGjeldende                     bool              `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// SametingetsValgmanntall is the schema SametingetsValgmanntall. It was not in the sample.
type SametingetsValgmanntall struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         *bool  `json:"erGjeldende,omitempty"`
	// One of innmeldt, utmeldt, aldriInnmeldt.
	Forhold string `json:"forhold,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// A date, e.g. 2006-01-02.
	Vedtaksdato string `json:"vedtaksdato,omitempty"`
}

// FratattRettsligHandleevne is the schema FratattRettsligHandleevne. It was not in the sample.
type FratattRettsligHandleevne struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         *bool  `json:"erGjeldende,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// Folkeregisteridentifikator is the schema Folkeregisteridentifikator.
type Folkeregisteridentifikator struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt  string `json:"ajourholdstidspunkt"`
	ErGjeldende          bool   `json:"erGjeldende"`
	FoedselsEllerDNummer string `json:"foedselsEllerDNummer"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	// One of foedselsnummer, dNummer.
	Identifikatortype string `json:"identifikatortype"`
	Kilde             string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// One of iBruk, opphoert.
	Status string `json:"status"`
}

// Identitetsgrunnlag is the schema Identitetsgrunnlag.
type Identitetsgrunnlag struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	// One of ingenStatus, ikkeKontrollert, kontrollert.
	Identitetsgrunnlagstatus string `json:"identitetsgrunnlagstatus"`
	Kilde                    string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// InnflyttingTilNorge is the schema InnflyttingTilNorge.
type InnflyttingTilNorge struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt       string `json:"ajourholdstidspunkt"`
	ErGjeldende               bool   `json:"erGjeldende"`
	Fraflyttingsland          string `json:"fraflyttingsland,omitempty"`
	FraflyttingsstedIUtlandet string `json:"fraflyttingsstedIUtlandet,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// Personkjoenn is the schema Personkjoenn.
type Personkjoenn struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde"`
	// One of kvinne, mann.
	Kjoenn string `json:"kjoenn"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
}

// KontaktinformasjonForDoedsbo is the schema KontaktinformasjonForDoedsbo.
type KontaktinformasjonForDoedsbo struct {
	Aarsak  string                   `json:"aarsak"`
	Adresse KontaktadresseForDoedsbo `json:"adresse"`
	Advokat *AdvokatSomKontakt       `json:"advokat,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	// A date, e.g. 2006-01-02.
	Attestutstedelsesdato string `json:"attestutstedelsesdato"`
	ErGjeldende           bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string                  `json:"opphoerstidspunkt,omitempty"`
	Organisasjon      *OrganisasjonSomKontakt `json:"organisasjon,omitempty"`
	Person            *PersonSomKontakt       `json:"person,omitempty"`
	// One of offentlig, annet.
	Skifteform string `json:"skifteform"`
}

// KontaktadresseForDoedsbo is the schema KontaktadresseForDoedsbo.
type KontaktadresseForDoedsbo struct {
	Adresselinje  []string `json:"adresselinje"`
	Landkode      string   `json:"landkode,omitempty"`
	Postnummer    string   `json:"postnummer"`
	Poststedsnavn string   `json:"poststedsnavn"`
}

// AdvokatSomKontakt is the schema AdvokatSomKontakt.
type AdvokatSomKontakt struct {
	Organisasjonsnavn   string     `json:"organisasjonsnavn"`
	Organisasjonsnummer string     `json:"organisasjonsnummer,omitempty"`
	Personnavn          Personnavn `json:"personnavn"`
}

// OrganisasjonSomKontakt is the schema OrganisasjonSomKontakt. It was not in the sample.
type OrganisasjonSomKontakt struct {
	Kontaktpersonnavn   *Personnavn `json:"kontaktpersonnavn,omitempty"`
	Organisasjonsnavn   string      `json:"organisasjonsnavn,omitempty"`
	Organisasjonsnummer string      `json:"organisasjonsnummer,omitempty"`
}

// PersonSomKontakt is the schema PersonSomKontakt.
type PersonSomKontakt struct {
	FoedselsEllerDNummer string `json:"foedselsEllerDNummer"`
	// A date, e.g. 2006-01-02.
	Foedselsdato string      `json:"foedselsdato,omitempty"`
	Personnavn   *Personnavn `json:"personnavn,omitempty"`
}

// Identifikasjonsdokument is the schema Identifikasjonsdokument.
type Identifikasjonsdokument struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string                  `json:"ajourholdstidspunkt"`
	Dokumentkontroll    TekniskDokumentkontroll `json:"dokumentkontroll"`
	ErGjeldende         bool                    `json:"erGjeldende"`
	// A date, e.g. 2006-01-02.
	GyldigFra string `json:"gyldigFra,omitempty"`
	// A date, e.g. 2006-01-02.
	GyldigTil string `json:"gyldigTil,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt           string `json:"gyldighetstidspunkt"`
	Identifikasjonsdokumentnummer string `json:"identifikasjonsdokumentnummer"`
	Identifikasjonsdokumenttype   string `json:"identifikasjonsdokumenttype"`
	Kilde                         string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	Utstederland      string `json:"utstederland"`
	Utstedernavn      string `json:"utstedernavn,omitempty"`
}

// TekniskDokumentkontroll is the schema TekniskDokumentkontroll.
type TekniskDokumentkontroll struct {
	Dokumentkontrollstatus string `json:"dokumentkontrollstatus"`
	// A time in RFC 3339.
	Dokumentkontrolltidspunkt string `json:"dokumentkontrolltidspunkt"`
}

// Folkeregisterpersonnavn is the schema Folkeregisterpersonnavn.
type Folkeregisterpersonnavn struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	Etternavn           string `json:"etternavn"`
	ForkortetNavn       string `json:"forkortetNavn,omitempty"`
	Fornavn             string `json:"fornavn"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	Mellomnavn          string `json:"mellomnavn,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string      `json:"opphoerstidspunkt,omitempty"`
	OriginaltNavn     *Personnavn `json:"originaltNavn,omitempty"`
}

// Opphold is the schema Opphold.
type Opphold struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// A date, e.g. 2006-01-02.
	OppholdFra string `json:"oppholdFra"`
	// A date, e.g. 2006-01-02.
	OppholdTil string `json:"oppholdTil,omitempty"`
	// One of midlertidig, permanent, opplysningMangler.
	Oppholdstillatelse string `json:"oppholdstillatelse"`
}

// OppholdPaaSvalbard is the schema OppholdPaaSvalbard. It was not in the sample.
type OppholdPaaSvalbard struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt    string `json:"ajourholdstidspunkt,omitempty"`
	AntallTidligereOpphold *int64 `json:"antallTidligereOpphold,omitempty"`
	// One of underSeksMaaneder, overSeksMaaneder, overTolvMaaneder, ukjent.
	AntattOppholdsvarighet    string `json:"antattOppholdsvarighet,omitempty"`
	ErGjeldende               *bool  `json:"erGjeldende,omitempty"`
	Fraflyttingskommunenummer string `json:"fraflyttingskommunenummer,omitempty"`
	Fraflyttingsland          string `json:"fraflyttingsland,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// A date, e.g. 2006-01-02.
	Sluttdato string `json:"sluttdato,omitempty"`
	// A date, e.g. 2006-01-02.
	Startdato string `json:"startdato,omitempty"`
}

// Oppholdsadresse is the schema Oppholdsadresse.
type Oppholdsadresse struct {
	Aarsak                             string `json:"aarsak"`
	AdresseIdentifikatorFraMatrikkelen string `json:"adresseIdentifikatorFraMatrikkelen,omitempty"`
	// One of ugradert, klientadresse, fortrolig, strengtFortrolig.
	Adressegradering string `json:"adressegradering"`
	AdressenErUkjent *bool  `json:"adressenErUkjent,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string            `json:"gyldighetstidspunkt"`
	Kilde               string            `json:"kilde"`
	Matrikkeladresse    *Matrikkeladresse `json:"matrikkeladresse,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// One of militaer, utenriks, paaSvalbard, pendler.
	OppholdAnnetSted string `json:"oppholdAnnetSted,omitempty"`
	// A date, e.g. 2006-01-02.
	Oppholdsadressedato string                `json:"oppholdsadressedato"`
	UtenlandskAdresse   *InternasjonalAdresse `json:"utenlandskAdresse,omitempty"`
	Vegadresse          *Vegadresse           `json:"vegadresse,omitempty"`
}

// InternasjonalAdresse is the schema InternasjonalAdresse.
type InternasjonalAdresse struct {
	Adressenavn      string `json:"adressenavn,omitempty"`
	Boenhet          string `json:"boenhet,omitempty"`
	ByEllerStedsnavn string `json:"byEllerStedsnavn"`
	Bygning          string `json:"bygning,omitempty"`
	CoAdressenavn    string `json:"coAdressenavn,omitempty"`
	Distriktsnavn    string `json:"distriktsnavn,omitempty"`
	Etasjenummer     string `json:"etasjenummer,omitempty"`
	Landkode         string `json:"landkode"`
	Postboks         string `json:"postboks,omitempty"`
	Postkode         string `json:"postkode,omitempty"`
	Region           string `json:"region,omitempty"`
}

// Kontaktadresse is the schema Kontaktadresse.
type Kontaktadresse struct {
	Aarsak                             string `json:"aarsak,omitempty"`
	AdresseIdentifikatorFraMatrikkelen string `json:"adresseIdentifikatorFraMatrikkelen,omitempty"`
	// One of ugradert, klientadresse, fortrolig, strengtFortrolig.
	Adressegradering string `json:"adressegradering"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt       string                   `json:"opphoerstidspunkt,omitempty"`
	PostadresseIFrittFormat *PostadresseIFrittFormat `json:"postadresseIFrittFormat,omitempty"`
	Postboksadresse         *Postboksadresse         `json:"postboksadresse,omitempty"`
	Vegadresse              *VegadresseForPost       `json:"vegadresse,omitempty"`
}

// PostadresseIFrittFormat is the schema PostadresseIFrittFormat.
type PostadresseIFrittFormat struct {
	Adresselinje []string  `json:"adresselinje,omitempty"`
	Poststed     *Poststed `json:"poststed,omitempty"`
}

// Postboksadresse is the schema Postboksadresse.
type Postboksadresse struct {
	Postboks     string   `json:"postboks"`
	Postbokseier string   `json:"postbokseier,omitempty"`
	Poststed     Poststed `json:"poststed"`
}

// VegadresseForPost is the schema VegadresseForPost.
type VegadresseForPost struct {
	Adressekode         string        `json:"adressekode"`
	Adressenavn         string        `json:"adressenavn"`
	Adressenummer       Adressenummer `json:"adressenummer"`
	Adressetilleggsnavn string        `json:"adressetilleggsnavn,omitempty"`
	Bruksenhetsnummer   string        `json:"bruksenhetsnummer"`
	CoAdressenavn       string        `json:"coAdressenavn,omitempty"`
	Poststed            Poststed      `json:"poststed"`
}

// KontaktadresseIUtlandet is the schema KontaktadresseIUtlandet.
type KontaktadresseIUtlandet struct {
	Aarsak string `json:"aarsak"`
	// One of ugradert, klientadresse, fortrolig, strengtFortrolig.
	Adressegradering string `json:"adressegradering"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt             string                            `json:"opphoerstidspunkt,omitempty"`
	UtenlandskAdresse             *InternasjonalAdresse             `json:"utenlandskAdresse,omitempty"`
	UtenlandskAdresseIFrittFormat *InternasjonalAdresseIFrittFormat `json:"utenlandskAdresseIFrittFormat,omitempty"`
}

// InternasjonalAdresseIFrittFormat is the schema InternasjonalAdresseIFrittFormat.
type InternasjonalAdresseIFrittFormat struct {
	Adresselinje     []string `json:"adresselinje"`
	ByEllerStedsnavn string   `json:"byEllerStedsnavn,omitempty"`
	Landkode         string   `json:"landkode"`
	Postkode         string   `json:"postkode,omitempty"`
}

// PreferertKontaktadresse is the schema PreferertKontaktadresse. It was not in the sample.
type PreferertKontaktadresse struct {
	Aarsak string `json:"aarsak,omitempty"`
	// One of ugradert, klientadresse, fortrolig, strengtFortrolig.
	Adressegradering string `json:"adressegradering,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         *bool  `json:"erGjeldende,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt        string               `json:"gyldighetstidspunkt,omitempty"`
	Kilde                      string               `json:"kilde,omitempty"`
	KontaktadresseIFrittFormat *AdresseIFrittFormat `json:"kontaktadresseIFrittFormat,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// One of bostedsadresse, oppholdsadresse, postadresse, postadresseIUtlandet.
	Valg string `json:"valg,omitempty"`
}

// AdresseIFrittFormat is the schema AdresseIFrittFormat. It was not in the sample.
type AdresseIFrittFormat struct {
	Adresselinje []string `json:"adresselinje,omitempty"`
	Landkode     string   `json:"landkode,omitempty"`
}

// RettsligHandleevne is the schema RettsligHandleevne.
type RettsligHandleevne struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// One of begrenset.
	RettsligHandleevneomfang string `json:"rettsligHandleevneomfang"`
}

// Sivilstand is the schema Sivilstand.
type Sivilstand struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde,omitempty"`
	Kommune             string `json:"kommune,omitempty"`
	Myndighet           string `json:"myndighet,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt     string `json:"opphoerstidspunkt,omitempty"`
	RelatertVedSivilstand string `json:"relatertVedSivilstand,omitempty"`
	// One of uoppgitt, ugift, gift, enkeEllerEnkemann, skilt, separert, registrertPartner, separertPartner, skiltPartner, gjenlevendePartner.
	Sivilstand string `json:"sivilstand"`
	// A date, e.g. 2006-01-02.
	Sivilstandsdato string `json:"sivilstandsdato,omitempty"`
	Sted            string `json:"sted,omitempty"`
	Utland          string `json:"utland,omitempty"`
}

// Statsborgerskap is the schema Statsborgerskap.
type Statsborgerskap struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt,omitempty"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A date, e.g. 2006-01-02.
	Ervervsdato string `json:"ervervsdato,omitempty"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt,omitempty"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	Statsborgerskap   string `json:"statsborgerskap"`
}

// Folkeregisterpersonstatus is the schema Folkeregisterpersonstatus.
type Folkeregisterpersonstatus struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde,omitempty"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	// One of aktiv, bosatt, utflyttet, forsvunnet, doed, opphoert, foedselsregistrert, midlertidig, inaktiv, ikkeBosatt.
	Status string `json:"status"`
}

// Personidentifikasjon is the schema Personidentifikasjon.
type Personidentifikasjon struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt       string `json:"gyldighetstidspunkt"`
	Identifikasjonsnummer     string `json:"identifikasjonsnummer"`
	Identifikasjonsnummertype string `json:"identifikasjonsnummertype"`
	Kilde                     string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string `json:"opphoerstidspunkt,omitempty"`
	Utstederland      string `json:"utstederland"`
}

// UtflyttingFraNorge is the schema UtflyttingFraNorge.
type UtflyttingFraNorge struct {
	Aarsak string `json:"aarsak"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt         string `json:"opphoerstidspunkt,omitempty"`
	Tilflyttingsland          string `json:"tilflyttingsland"`
	TilflyttingsstedIUtlandet string `json:"tilflyttingsstedIUtlandet,omitempty"`
	// A date, e.g. 2006-01-02.
	Utflyttingsdato string `json:"utflyttingsdato,omitempty"`
}

// VergemaalRepresentasjonEllerFremtidsfullmakt is the schema VergemaalRepresentasjonEllerFremtidsfullmakt.
type VergemaalRepresentasjonEllerFremtidsfullmakt struct {
	Aarsak string `json:"aarsak,omitempty"`
	// A time in RFC 3339.
	Ajourholdstidspunkt string `json:"ajourholdstidspunkt"`
	Embete              string `json:"embete"`
	ErGjeldende         bool   `json:"erGjeldende"`
	// A time in RFC 3339.
	Gyldighetstidspunkt string `json:"gyldighetstidspunkt"`
	Kilde               string `json:"kilde"`
	// A time in RFC 3339.
	Opphoerstidspunkt string                           `json:"opphoerstidspunkt,omitempty"`
	Verge             VergeRepresentantEllerFullmektig `json:"verge"`
	// One of ensligMindreaarigAsylsoeker, ensligMindreaarigFlyktning, voksen, midlertidigForVoksen, mindreaarig, midlertidigForMindreaarig, forvaltningUtenforVergemaal, stadfestetFremtidsfullmakt.
	Vergemaaltype string `json:"vergemaaltype"`
}

// VergeRepresentantEllerFullmektig is the schema VergeRepresentantEllerFullmektig.
type VergeRepresentantEllerFullmektig struct {
	FoedselsEllerDNummer string                      `json:"foedselsEllerDNummer,omitempty"`
	Navn                 *Personnavn                 `json:"navn,omitempty"`
	NavnFoedselsdato     *IdentifiserendeInformasjon `json:"navnFoedselsdato,omitempty"`
	// One of utlendingssakerPersonligeOgOekonomiskeInteresser, personligeOgOekonomiskeInteresser, oekonomiskeInteresser, personligeInteresser.
	Omfang                          string                 `json:"omfang,omitempty"`
	OmfangetErInnenPersonligOmraade *bool                  `json:"omfangetErInnenPersonligOmraade,omitempty"`
	Tjenesteomraade                 []VergeTjenesteomraade `json:"tjenesteomraade,omitempty"`
}

// VergeTjenesteomraade is the schema VergeTjenesteomraade.
type VergeTjenesteomraade struct {
	VergeTjenesteoppgave    string `json:"vergeTjenesteoppgave"`
	VergeTjenestevirksomhet string `json:"vergeTjenestevirksomhet"`
}
