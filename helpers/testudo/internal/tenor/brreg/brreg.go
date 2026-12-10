// Package brreg has the documents in Tenor's source brreg-er-fr,
// Enhetsregisteret and Foretaksregisteret: the kildedata of each hit. There is
// no published schema for them (Brreg's open API has another format), so the
// types are made from a sample of 2191 documents from Tenor (December 2026),
// with every unit type, and named after Tenor's fields.
//
// Values are kept as Tenor has them: dates as text and yes/no as "J" or "N".
// A field is written even when it is empty if every document in the sample
// had it; other fields are left out when empty. Lists that were empty in every
// document are json.RawMessage, as their content is not known.
package brreg

import "encoding/json"

// Enhet is an enhet (a hovedenhet or an underenhet) in brreg-er-fr.
type Enhet struct {
	// Tenor can have null in the list.
	AktivitetBransje   []*string `json:"aktivitetBransje"`
	Ansvarsbegrensning string    `json:"ansvarsbegrensning"`
	AntallAnsatte      int64     `json:"antallAnsatte"`
	Bedriftsforsamling string    `json:"bedriftsforsamling"`
	EPost              string    `json:"e-post,omitempty"`
	Enhetstatuser      []Kode    `json:"enhetstatuser"`
	// Empty in every document in the sample.
	FinansielleInstrumenter []json.RawMessage `json:"finansielleInstrumenter"`
	Fisjoner                []Fisjon          `json:"fisjoner"`
	Forretningsadresse      Adresse           `json:"forretningsadresse"`
	FravalgAvRevisjon       FravalgAvRevisjon `json:"fravalgAvRevisjon"`
	FrivilligMvaRegistrert  []Kode            `json:"frivilligMvaRegistrert"`
	// Empty in every document in the sample.
	Fullmakter                                []json.RawMessage                   `json:"fullmakter"`
	Fusjoner                                  []Fusjon                            `json:"fusjoner"`
	HarAnsatte                                string                              `json:"harAnsatte"`
	InstitusjonellSektorkode                  Kode                                `json:"institusjonellSektorkode"`
	Kapital                                   Kapital                             `json:"kapital"`
	Kjonnsrepresentasjon                      string                              `json:"kjonnsrepresentasjon"`
	KommuneEnhet                              string                              `json:"kommuneEnhet"`
	Konkurs                                   string                              `json:"konkurs"`
	LovgivningOgForetaksformIHjemlandet       LovgivningOgForetaksformIHjemlandet `json:"lovgivningOgForetaksformIHjemlandet"`
	Maalform                                  string                              `json:"maalform"`
	Matrikkelnummer                           []Matrikkelnummer                   `json:"matrikkelnummer"`
	Mobilnummer                               string                              `json:"mobilnummer,omitempty"`
	Naeringskoder                             []Naeringskode                      `json:"naeringskoder"`
	Navn                                      string                              `json:"navn"`
	Nettadresse                               string                              `json:"nettadresse,omitempty"`
	NorskregistrertUtenlandskForetak          NorskregistrertUtenlandskForetak    `json:"norskregistrertUtenlandskForetak"`
	OppdeltNavn                               []string                            `json:"oppdeltNavn"`
	Organisasjonsform                         Kode                                `json:"organisasjonsform"`
	Organisasjonsledd                         []string                            `json:"organisasjonsledd"`
	Organisasjonsnummer                       string                              `json:"organisasjonsnummer"`
	Paategninger                              []Paategning                        `json:"paategninger"`
	Postadresse                               Adresse                             `json:"postadresse"`
	RegisterIHjemlandet                       RegisterIHjemlandet                 `json:"registerIHjemlandet"`
	RegistreringsdatoEnhetsregisteret         string                              `json:"registreringsdatoEnhetsregisteret"`
	RegistreringsdatoForetaksregisteret       string                              `json:"registreringsdatoForetaksregisteret,omitempty"`
	RegistreringspliktigForetaksregisteret    string                              `json:"registreringspliktigForetaksregisteret"`
	RegistrertIForetaksregisteret             string                              `json:"registrertIForetaksregisteret"`
	RegistrertIFrivillighetsregisteret        string                              `json:"registrertIFrivillighetsregisteret"`
	RegistrertIMvaregisteret                  string                              `json:"registrertIMvaregisteret"`
	RegistrertIStiftelsesregisteret           string                              `json:"registrertIStiftelsesregisteret"`
	Representantskap                          string                              `json:"representantskap"`
	Rollegrupper                              []Rollegruppe                       `json:"rollegrupper"`
	SisteInnsendteAarsregnskap                string                              `json:"sisteInnsendteAarsregnskap,omitempty"`
	SlettetIEnhetsregisteret                  string                              `json:"slettetIEnhetsregisteret"`
	SlettetIForetaksregisteret                string                              `json:"slettetIForetaksregisteret"`
	Stiftelsesdato                            string                              `json:"stiftelsesdato,omitempty"`
	Telefonnummer                             string                              `json:"telefonnummer,omitempty"`
	UnderAvvikling                            string                              `json:"underAvvikling"`
	UnderTvangsavviklingEllerTvangsopplosning string                              `json:"underTvangsavviklingEllerTvangsopplosning"`
	Underenhet                                Underenhet                          `json:"underenhet"`
	Vedtektsdato                              string                              `json:"vedtektsdato,omitempty"`
	// Tenor can have null in the list.
	VedtektsfestetFormaal []*string `json:"vedtektsfestetFormaal"`
}

// Kode is a code with its text, e.g. organisasjonsform AS and Aksjeselskap.
type Kode struct {
	Beskrivelse string `json:"beskrivelse,omitempty"`
	Kode        string `json:"kode,omitempty"`
}

// Fisjon is an entry in fisjoner.
type Fisjon struct {
	Beslutningsdato   string           `json:"beslutningsdato"`
	DeltakereFisjoner []DeltakerFisjon `json:"deltakereFisjoner"`
	Kode              string           `json:"kode"`
	Nystifting        string           `json:"nystifting"`
}

// DeltakerFisjon is an entry in fisjoner[].deltakereFisjoner.
type DeltakerFisjon struct {
	Organisasjonsnummer int64  `json:"organisasjonsnummer"`
	OvertakerOverdrager string `json:"overtakerOverdrager"`
}

// Adresse is forretningsadresse or postadresse.
type Adresse struct {
	Adresse       []string `json:"adresse"`
	Kommune       string   `json:"kommune,omitempty"`
	Kommunenummer string   `json:"kommunenummer,omitempty"`
	Land          string   `json:"land,omitempty"`
	Landkode      string   `json:"landkode,omitempty"`
	Postnummer    string   `json:"postnummer,omitempty"`
	Poststed      string   `json:"poststed,omitempty"`
}

// FravalgAvRevisjon is fravalgAvRevisjon.
type FravalgAvRevisjon struct {
	Beslutningsdato string `json:"beslutningsdato,omitempty"`
	Fravalg         string `json:"fravalg"`
}

// Fusjon is an entry in fusjoner.
type Fusjon struct {
	Beskrivelse       string           `json:"beskrivelse"`
	Beslutningsdato   string           `json:"beslutningsdato,omitempty"`
	DeltakereFusjoner []DeltakerFusjon `json:"deltakereFusjoner"`
	Kode              string           `json:"kode"`
	Nystifting        string           `json:"nystifting"`
}

// DeltakerFusjon is an entry in fusjoner[].deltakereFusjoner.
type DeltakerFusjon struct {
	Organisasjonsnummer int64  `json:"organisasjonsnummer"`
	OvertakerOverdrager string `json:"overtakerOverdrager"`
}

// Kapital is kapital.
type Kapital struct {
	AntallAksjer string `json:"antallAksjer"`
	Belop        string `json:"belop,omitempty"`
	BundetBelop  string `json:"bundetBelop,omitempty"`
	// Empty in every document in the sample.
	Fritekst              []json.RawMessage `json:"fritekst"`
	FulltInnbetaltBelop   string            `json:"fulltInnbetaltBelop,omitempty"`
	InnbetaltBelop        string            `json:"innbetaltBelop,omitempty"`
	PaalydendeBelop       string            `json:"paalydendeBelop,omitempty"`
	SakkyndigRedegjorelse string            `json:"sakkyndigRedegjorelse"`
	Type                  string            `json:"type,omitempty"`
	Valutakode            string            `json:"valutakode,omitempty"`
}

// LovgivningOgForetaksformIHjemlandet is lovgivningOgForetaksformIHjemlandet.
type LovgivningOgForetaksformIHjemlandet struct {
	BeskrivelseIHjemland string `json:"beskrivelseIHjemland,omitempty"`
	BeskrivelseINorge    string `json:"beskrivelseINorge,omitempty"`
	Foretaksform         string `json:"foretaksform"`
	Landkode             string `json:"landkode,omitempty"`
}

// Matrikkelnummer is an entry in matrikkelnummer.
type Matrikkelnummer struct {
	Bruksnummer      int64  `json:"bruksnummer"`
	Festenummer      int64  `json:"festenummer"`
	Gaardsnummer     int64  `json:"gaardsnummer"`
	Kommunenummer    string `json:"kommunenummer"`
	MatrikkelEnhetId string `json:"matrikkelEnhetId"`
	Rekkefolge       int64  `json:"rekkefolge"`
}

// Naeringskode is an entry in naeringskoder.
type Naeringskode struct {
	Beskrivelse      string `json:"beskrivelse"`
	Hjelpeenhetskode bool   `json:"hjelpeenhetskode"`
	Kode             string `json:"kode"`
	Nivaa            int64  `json:"nivaa"`
	Rekkefolge       int64  `json:"rekkefolge"`
}

// NorskregistrertUtenlandskForetak is norskregistrertUtenlandskForetak.
type NorskregistrertUtenlandskForetak struct {
	AktivitetINorge  string `json:"aktivitetINorge"`
	HelNorskEierskap string `json:"helNorskEierskap"`
}

// Paategning is an entry in paategninger.
type Paategning struct {
	Beskrivelse      string   `json:"beskrivelse"`
	Kode             string   `json:"kode"`
	Paategningstekst []string `json:"paategningstekst"`
	Register         string   `json:"register"`
}

// RegisterIHjemlandet is registerIHjemlandet.
type RegisterIHjemlandet struct {
	Adresse      []string `json:"adresse"`
	Landkode     string   `json:"landkode,omitempty"`
	NavnRegister []string `json:"navnRegister"`
	Poststed     string   `json:"poststed,omitempty"`
	UtenlandskId string   `json:"utenlandskId,omitempty"`
}

// Rollegruppe is a group of roles, e.g. STYR with LEDE and MEDL. Tenor can
// split a group in several, e.g. one per daglig leder.
type Rollegruppe struct {
	Fritekst []Fritekst `json:"fritekst"`
	Roller   []Rolle    `json:"roller"`
	Type     Kode       `json:"type"`
}

// Fritekst is an entry in rollegrupper[].fritekst.
type Fritekst struct {
	Plassering string `json:"plassering,omitempty"`
	Tekst      string `json:"tekst,omitempty"`
}

// Rolle is a role in a Rollegruppe, held by a person or a virksomhet.
type Rolle struct {
	Ansvarsandel string `json:"ansvarsandel,omitempty"`
	Fratraadt    string `json:"fratraadt,omitempty"`
	// Empty in every document in the sample.
	Fritekst   []json.RawMessage `json:"fritekst"`
	Person     RollePerson       `json:"person"`
	Rekkefolge int64             `json:"rekkefolge"`
	Type       Kode              `json:"type"`
	ValgtAv    Kode              `json:"valgtAv"`
	Virksomhet RolleVirksomhet   `json:"virksomhet"`
}

// RollePerson is rollegrupper[].roller[].person.
type RollePerson struct {
	Foedselsnummer string `json:"foedselsnummer,omitempty"`
}

// RolleVirksomhet is rollegrupper[].roller[].virksomhet.
type RolleVirksomhet struct {
	Organisasjonsnummer string `json:"organisasjonsnummer,omitempty"`
}

// Underenhet is underenhet.
type Underenhet struct {
	DatoEierskifte string `json:"datoEierskifte,omitempty"`
	Hovedenhet     string `json:"hovedenhet,omitempty"`
	Oppstartsdato  string `json:"oppstartsdato,omitempty"`
}
