package parties

// Verges are persons who have a vergemål or fremtidsfullmakt for another
// person, the ward, in Folkeregisteret. What a verge may do for the ward is a
// list of pairs of tjenestevirksomhet and tjenesteoppgave, e.g. nav and
// pensjon. Access Management imports each pair as a role the verge has for the
// ward, from Sivilrettsforvaltningen (provider cra), e.g.
// urn:altinn:external-role:cra:nav-pensjon. Tenor can search for the wards by
// the pairs, but has no field for the verge, so the verges are read from the
// wards' kildedata.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// VergeRole is a role a verge has for the ward.
type VergeRole struct {
	// Name is the role code in Access Management, e.g. nav-pensjon.
	Name string
	// Virksomhet and Oppgave are vergeTjenestevirksomhet and
	// vergeTjenesteoppgave in freg, e.g. nav and pensjon.
	Virksomhet, Oppgave string
	// Package is what Altinn calls the role: the name of its access package
	// (urn:altinn:accesspackage:vergemal-…) in Access Management, from
	// PackageConstants.cs in altinn-auth, e.g. Nav - Pensjon. The four marked
	// "no package" have none there, so theirs are written from Virksomhet and
	// Oppgave.
	Package string
}

// VergeRoles are the 45 roles from Sivilrettsforvaltningen in Access
// Management, each with the pair in freg it matches by name. Tenor has all of
// them. Tenor also has pairs Access Management has no role for, oevrige and
// avtalerOgRettigheter, and statensInnkrevingssentral and gjeldsordning; they
// are left out.
var VergeRoles = []VergeRole{
	{Name: "bank-representasjon-dagligbank", Virksomhet: "bank", Oppgave: "representasjonDagligbank", Package: "Bank - Representasjon dagligbank"},
	{Name: "bank-ta-opp-lan-kreditter", Virksomhet: "bank", Oppgave: "taOppLaanKreditter", Package: "Bank - Ta opp lån/kreditter"},
	{Name: "forsikringsselskap-forvalte-forsikringsavtaler", Virksomhet: "forsikringsselskap", Oppgave: "forvalteForsikringsavtaler", Package: "Forsikringsselskap - Forvalte forsikringsavtaler"},
	{Name: "helfo-fastlege", Virksomhet: "helfo", Oppgave: "fastlege", Package: "Helfo - Fastlege"},
	{Name: "helfo-refusjon-privatpersoner", Virksomhet: "helfo", Oppgave: "refusjonForPrivatpersoner", Package: "Helfo - Refusjon for privatpersoner"},
	{Name: "husbanken-bostotte", Virksomhet: "husbanken", Oppgave: "bostoette", Package: "Husbanken - Bostøtte"},
	{Name: "husbanken-startlan", Virksomhet: "husbanken", Oppgave: "startlaan", Package: "Husbanken - Startlån"},
	{Name: "inkassoselskap-inkassoavtaler", Virksomhet: "inkassoselskap", Oppgave: "forhandleOgInngaaInkassoavtaler", Package: "Inkassoselskap - Forhandle og inngå inkassoavtaler"},
	{Name: "kartverket-arv-privat-skifte-uskifte", Virksomhet: "kartverket", Oppgave: "arvPrivatSkifteOgUskifte", Package: "Kartverket - Arv - privat skifte og uskifte"},
	{Name: "kartverket-avtaler-rettigheter", Virksomhet: "kartverket", Oppgave: "avtalerOgRettigheter", Package: "Kartverket - Avtaler og rettigheter"},
	{Name: "kartverket-endring-eiendom", Virksomhet: "kartverket", Oppgave: "endringAvEiendom", Package: "Kartverket - Endring av eiendom"},
	{Name: "kartverket-kjop-eiendom", Virksomhet: "kartverket", Oppgave: "kjoepAvEiendom", Package: "Kartverket - Kjøp av eiendom"},
	{Name: "kartverket-laneopptak", Virksomhet: "kartverket", Oppgave: "laaneopptak", Package: "Kartverket - Låneopptak"},
	{Name: "kartverket-salg-fast-eiendom-borettslagsandel", Virksomhet: "kartverket", Oppgave: "salgAvFastEiendomBorettslagsandel", Package: "Kartverket - Salg av fast eiendom/borettslagsandel"},
	{Name: "kartverket-sletting", Virksomhet: "kartverket", Oppgave: "sletting", Package: "Kartverket - Sletting"},
	{Name: "kommune-bygg-eiendom", Virksomhet: "kommune", Oppgave: "byggOgEiendom", Package: "Kommune - Bygg og eiendom"},
	{Name: "kommune-helse-omsorg", Virksomhet: "kommune", Oppgave: "helseOgOmsorg", Package: "Kommune - Helse og omsorg"},
	{Name: "kommune-skatt-avgift", Virksomhet: "kommune", Oppgave: "skattOgAvgift", Package: "Kommune - Skatt og avgift"},
	{Name: "kommune-skole-utdanning", Virksomhet: "kommune", Oppgave: "skoleOgUtdanning", Package: "Kommune - Skole og utdanning"},
	{Name: "kommune-sosiale-tjenester", Virksomhet: "kommune", Oppgave: "sosialeTjenester", Package: "Kommune - Sosiale tjenester"},
	{Name: "kredittvurderingsselskap-kredittsperre", Virksomhet: "kredittvurderingsselskap", Oppgave: "kredittsperre", Package: "Kredittvurderingsselskap - Kredittsperre"},
	{Name: "namsmannen-gjeldsordning", Virksomhet: "namsmannen", Oppgave: "gjeldsordning", Package: "Namsmannen - Gjeldsordning"},
	{Name: "namsmannen-tvangsfullbyrdelse", Virksomhet: "namsmannen", Oppgave: "tvangsfullbyrdelse", Package: "Namsmannen - Tvangsfullbyrdelse"}, // no package
	{Name: "namsmannen-tvangsfullbyrdelse-forliksradet", Virksomhet: "namsmannen", Oppgave: "tvangsfullbyrdelseOgForliksraadet", Package: "Namsmannen - Tvangsfullbyrdelse, herunder behandling i forliksrådet"},
	{Name: "nav-arbeid", Virksomhet: "nav", Oppgave: "arbeid", Package: "Nav - Arbeid"},
	{Name: "nav-familie", Virksomhet: "nav", Oppgave: "familie", Package: "Nav - Familie"},
	{Name: "nav-hjelpemidler", Virksomhet: "nav", Oppgave: "hjelpemidler", Package: "Nav - Hjelpemidler"},
	{Name: "nav-pensjon", Virksomhet: "nav", Oppgave: "pensjon", Package: "Nav - Pensjon"},
	{Name: "nav-sosiale-tjenester", Virksomhet: "nav", Oppgave: "sosialeTjenester", Package: "Nav - Sosiale tjenester"},
	{Name: "ovrige-avslutning-husleiekontrakter", Virksomhet: "oevrige", Oppgave: "avslutningAvHusleiekontrakter", Package: "Øvrige - Avslutning av husleiekontrakter"},
	{Name: "ovrige-disponere-inntekter-dekke-utgifter", Virksomhet: "oevrige", Oppgave: "disponereInntekterTilAaDekkeUtgifter", Package: "Øvrige - Disponere inntekter til å dekke utgifter"}, // no package
	{Name: "ovrige-inngaelse-husleiekontrakter", Virksomhet: "oevrige", Oppgave: "inngaaelseAvHusleiekontrakter", Package: "Øvrige - Inngåelse av husleiekontrakter"},
	{Name: "ovrige-kjop-leie-varer-tjenester", Virksomhet: "oevrige", Oppgave: "kjoepLeieAvVarerOgTjenester", Package: "Øvrige - Kjøp/leie av varer og tjenester"},
	{Name: "ovrige-salg-losore-storre-verdi", Virksomhet: "oevrige", Oppgave: "salgAvLoesoereAvStoerreVerdi", Package: "Øvrige - Salg av løsøre av større verdi"},
	{Name: "pasientreiser-refusjon-pasientreiser", Virksomhet: "pasientreiser", Oppgave: "refusjonAvPasientreiser", Package: "Pasientreiser - Refusjon av pasientreiser"},
	{Name: "skatteetaten-endre-postadresse", Virksomhet: "skatteetaten", Oppgave: "endrePostadresse", Package: "Skatteetaten - Endre postadresse"},
	{Name: "skatteetaten-innkreving", Virksomhet: "skatteetaten", Oppgave: "innkreving", Package: "Skatteetaten - Innkreving"}, // no package
	{Name: "skatteetaten-innkreving-tvangsfullbyrdelse", Virksomhet: "skatteetaten", Oppgave: "innkrevingOgTvangsfullbyrdelse", Package: "Skatteetaten - Innkreving og tvangsfullbyrdelse"},
	{Name: "skatteetaten-melde-flytting", Virksomhet: "skatteetaten", Oppgave: "meldeFlytting", Package: "Skatteetaten - Melde flytting"},
	{Name: "skatteetaten-skatt", Virksomhet: "skatteetaten", Oppgave: "skatt", Package: "Skatteetaten - Skatt"},
	{Name: "statens-innkrevingssentral-gjeldsordning-betalingsavtaler", Virksomhet: "statensInnkrevingssentral", Oppgave: "gjeldsordningOgBetalingsavtaler", Package: "Statens innkrevingssentral - Gjeldsordning og betalingsavtaler"}, // no package
	{Name: "statsforvalter-soke-om-samtykke-disposisjon", Virksomhet: "statsforvalter", Oppgave: "soekeOmSamtykkeTilDisposisjon", Package: "Statsforvalter - Søke om samtykke til disposisjon"},
	{Name: "tingretten-begjaere-skifte-uskiftebo", Virksomhet: "tingretten", Oppgave: "begjaereSkifteAvUskiftebo", Package: "Tingretten - Begjære skifte av uskiftebo"},
	{Name: "tingretten-begjaere-uskifte", Virksomhet: "tingretten", Oppgave: "begjaereUskifte", Package: "Tingretten - Begjære uskifte"},
	{Name: "tingretten-privat-skifte-dodsbo", Virksomhet: "tingretten", Oppgave: "privatSkifteAvDoedsbo", Package: "Tingretten - Privat skifte av dødsbo"},
}

// VergeRolePackages gives the name of each role's access package, by the
// role's name.
func VergeRolePackages() map[string]string {
	packages := make(map[string]string, len(VergeRoles))
	for _, r := range VergeRoles {
		packages[r.Name] = r.Package
	}
	return packages
}

// VergeRoleNames are the names in VergeRoles, for help texts and error
// messages.
func VergeRoleNames() string {
	names := make([]string, len(VergeRoles))
	for i, r := range VergeRoles {
		names[i] = r.Name
	}
	return strings.Join(names, ", ")
}

// FindVergeRole looks up the verge role with the name.
func FindVergeRole(name string) (VergeRole, error) {
	i := slices.IndexFunc(VergeRoles, func(r VergeRole) bool { return r.Name == name })
	if i < 0 {
		return VergeRole{}, fmt.Errorf("%w: unknown verge role %q, use one of %s", errs.Invalid, name, VergeRoleNames())
	}
	return VergeRoles[i], nil
}

// VergeKQL gives the wards with a verge who has all the roles. Tenor matches
// each field against all the ward's pairs, of all the ward's verges, so
// vergemaalOf checks the pairs again.
func VergeKQL(roles []VergeRole) string {
	parts := make([]string, len(roles))
	for i, r := range roles {
		parts[i] = tenor.And(tenor.Eq(tenor.FregVergeTjenestevirksomhet, r.Virksomhet), tenor.Eq(tenor.FregVergeTjenesteoppgave, r.Oppgave))
	}
	return tenor.And(parts...)
}

// Ward is the person a verge has a vergemål or fremtidsfullmakt for, with the
// ward's freg document and party from Register, as in Person.
type Ward struct {
	Person
	// VergemaalType is vergemaaltype in freg, e.g. voksen, mindreaarig or
	// stadfestetFremtidsfullmakt.
	VergemaalType string `json:"vergemaalType,omitempty"`
	// Roles are the names of the roles the verge was fetched with. The verge
	// has them for the ward, and may have more; the ward's kildedata has them
	// all.
	Roles []string `json:"roles"`
}

// vergemaal is a verge in a ward's freg document.
type vergemaal struct {
	verge         string
	vergemaalType string
}

// tjenesteomraade is a pair in a verge's tjenesteomraade in freg.
type tjenesteomraade struct {
	Virksomhet string `json:"vergeTjenestevirksomhet"`
	Oppgave    string `json:"vergeTjenesteoppgave"`
}

// vergemaalOf gives the verges in a ward's freg document with a current
// vergemål or fremtidsfullmakt, a fødselsnummer or D-nummer, and all the
// roles. Some verges have only a name and date of birth.
func vergemaalOf(kildedata string, roles []VergeRole) []vergemaal {
	var doc struct {
		VergemaalEllerFremtidsfullmakt []struct {
			ErGjeldende   bool   `json:"erGjeldende"`
			Vergemaaltype string `json:"vergemaaltype"`
			Verge         struct {
				FoedselsEllerDNummer string            `json:"foedselsEllerDNummer"`
				Tjenesteomraade      []tjenesteomraade `json:"tjenesteomraade"`
			} `json:"verge"`
		} `json:"vergemaalEllerFremtidsfullmakt"`
	}
	if json.Unmarshal([]byte(kildedata), &doc) != nil {
		return nil
	}
	var verges []vergemaal
	for _, v := range doc.VergemaalEllerFremtidsfullmakt {
		if !v.ErGjeldende || !personIdentifierRe.MatchString(v.Verge.FoedselsEllerDNummer) {
			continue
		}
		hasAll := true
		for _, r := range roles {
			hasAll = hasAll && slices.Contains(v.Verge.Tjenesteomraade, tjenesteomraade{Virksomhet: r.Virksomhet, Oppgave: r.Oppgave})
		}
		if hasAll {
			verges = append(verges, vergemaal{verge: v.Verge.FoedselsEllerDNummer, vergemaalType: v.Vergemaaltype})
		}
	}
	return verges
}

// vergeCandidate is a verge and ward from Tenor who have not been looked up in
// Register yet.
type vergeCandidate struct {
	vergemaal
	ward personCandidate
}

// FindVerges fetches count verges who have all the roles for a ward, and who
// exist both in Tenor and in Register for env, as do their wards. Each verge
// comes once, with one ward in Ward. Verges or wards who do not exist in
// Register are replaced with new ones from Tenor, in up to maxRegisterRounds
// rounds, and how many were replaced is written to log. The verge's kildedata
// is empty when the verge is not in freg in Tenor.
func FindVerges(ctx context.Context, c *tenor.Client, reg *register.Client, roles []VergeRole, count int, env string, log io.Writer) ([]Person, error) {
	if count < 1 || count > MaxCount {
		return nil, fmt.Errorf("%w: count must be between 1 and %d, got %d", errs.Invalid, MaxCount, count)
	}
	if len(roles) == 0 {
		return nil, fmt.Errorf("%w: verges are fetched by at least one role", errs.Invalid)
	}
	names := make([]string, len(roles))
	for i, r := range roles {
		names[i] = r.Name
	}

	// The verges and wards seen so far, so no person comes twice.
	seen := map[string]bool{}
	verges := make([]Person, 0, count)
	notInRegister := 0
	for round := 0; round < maxRegisterRounds && len(verges) < count; round++ {
		candidates, err := fetchVergeCandidates(ctx, c, roles, seen, count-len(verges))
		if err != nil {
			return nil, err
		}
		if len(candidates) == 0 {
			break
		}

		ids := make([]string, 0, 2*len(candidates))
		for _, k := range candidates {
			ids = append(ids, k.verge, k.ward.personIdentifier)
		}
		partyByID, err := reg.LookupIdentifiers(ctx, ids, registerFields...)
		if err != nil {
			return nil, err
		}
		var found []vergeCandidate
		for _, k := range candidates {
			_, vergeOK := partyByID[k.verge]
			_, wardOK := partyByID[k.ward.personIdentifier]
			if !vergeOK || !wardOK {
				notInRegister++
				continue
			}
			found = append(found, k)
		}
		found = found[:min(len(found), count-len(verges))]

		vergeIDs := make([]string, len(found))
		for i, k := range found {
			vergeIDs[i] = k.verge
		}
		documents, err := fetchByPersonIdentifier(ctx, c, vergeIDs)
		if err != nil {
			return nil, err
		}
		for _, k := range found {
			p := Person{Party: partyByID[k.verge], Ward: &Ward{
				Person:        Person{Kildedata: k.ward.kildedata, Party: partyByID[k.ward.personIdentifier]},
				VergemaalType: k.vergemaalType,
				Roles:         names,
			}}
			if verge, ok := toPersonCandidate(documents[k.verge]); ok {
				p.Kildedata = verge.kildedata
			}
			verges = append(verges, p)
		}
	}
	if notInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d verges from Tenor, or their wards, do not exist and were replaced.\n", env, notInRegister)
	}
	return verges, nil
}

// fetchVergeCandidates fetches count wards with a verge who has all the roles,
// and gives each with its first verge. Verges and wards in seen are skipped,
// and those fetched are added to it.
func fetchVergeCandidates(ctx context.Context, c *tenor.Client, roles []VergeRole, seen map[string]bool, count int) ([]vergeCandidate, error) {
	var candidates []vergeCandidate
	keep := func(md tenor.Metadata) bool {
		ward, ok := toPersonCandidate(md)
		if !ok || seen[ward.personIdentifier] {
			return false
		}
		for _, v := range vergemaalOf(md.Kildedata, roles) {
			if seen[v.verge] || v.verge == ward.personIdentifier {
				continue
			}
			seen[v.verge], seen[ward.personIdentifier] = true, true
			candidates = append(candidates, vergeCandidate{vergemaal: v, ward: ward})
			return true
		}
		return false
	}
	if _, err := c.FetchManyFiltered(ctx, tenor.SourceFreg, VergeKQL(roles), count, keep); err != nil {
		return nil, err
	}
	return candidates, nil
}
