package parties

// The roles in organizations, for testudo find roles: who holds each role in
// Enhetsregisteret, with names from Folkeregisteret and Enhetsregisteret in
// Tenor, and the parties in Register when they exist there.

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// OrganizationRoles is an organization in Enhetsregisteret with its roles,
// from the brreg document in Tenor.
type OrganizationRoles struct {
	OrganizationIdentifier string `json:"organizationIdentifier"`
	Name                   string `json:"name"`
	// UnitType is the organisasjonsform, e.g. AS, with its text, e.g.
	// Aksjeselskap.
	UnitType            string `json:"unitType"`
	UnitTypeDescription string `json:"unitTypeDescription"`
	// PostalArea and Municipality are the poststed and kommune of the
	// forretningsadresse, or of the postadresse when it has none.
	PostalArea   string `json:"postalArea,omitempty"`
	Municipality string `json:"municipality,omitempty"`
	// IndustryCode is the first næringskode at its most detailed level, e.g.
	// 43.120, with its text, e.g. Grunnarbeid.
	IndustryCode        string `json:"industryCode,omitempty"`
	IndustryDescription string `json:"industryDescription,omitempty"`
	// FoundedDate is the stiftelsesdato.
	FoundedDate string `json:"foundedDate,omitempty"`
	// Statuses are the ones Enhetsregisteret has set: slettet, konkurs, under
	// avvikling and under tvangsavvikling.
	Statuses []string `json:"statuses,omitempty"`
	// Party is the organization in Register, or nil when it does not exist
	// there for the environment.
	Party *register.Party `json:"party,omitempty"`
	// Groups are the role groups, e.g. Daglig leder and Styre, in the order
	// they first come in. Tenor can split a group in several, e.g. one per
	// daglig leder, and they are put together again.
	Groups []RoleGroup `json:"groups"`
}

// RoleGroup is a group of roles, e.g. STYR, with its roles, e.g. LEDE and
// MEDL.
type RoleGroup struct {
	// Code is the group, e.g. STYR, with its text, e.g. Styre.
	Code        string             `json:"code"`
	Description string             `json:"description"`
	Roles       []OrganizationRole `json:"roles"`
}

// OrganizationRole is a role in a group in an organization, with the person
// or organization that holds it.
type OrganizationRole struct {
	// Code is the role, e.g. LEDE, with its text, e.g. Styrets leder.
	Code        string `json:"code"`
	Description string `json:"description"`
	// PersonRole is the name of the role in PersonRoles, e.g. styreleder, when
	// a person holds it and it is one of them.
	PersonRole string `json:"personRole,omitempty"`
	// Resigned is whether the holder has resigned (fratrådt).
	Resigned bool `json:"resigned"`
	// LiabilityShare is a deltaker's share of the liability, e.g. 50 %.
	LiabilityShare string `json:"liabilityShare,omitempty"`
	// Text is free text in Enhetsregisteret about the role, e.g. "Styret i
	// fellesskap" for a signatur that is a rule rather than a holder.
	Text string `json:"text,omitempty"`
	// Holder is the person or organization with the role. A rule has none.
	Holder RoleHolder `json:"holder"`
}

// RoleHolder is the person or organization that holds a role.
type RoleHolder struct {
	// PartyType is person or organization, as in Register, or empty when the
	// role has neither a fødselsnummer nor an organization number.
	PartyType string `json:"partyType"`
	// Identifier is the fødselsnummer of a person, or the organization number
	// of an organization.
	Identifier string `json:"identifier"`
	// Name is a person's name in Folkeregisteret, or an organization's name in
	// Enhetsregisteret. When Tenor does not have it, it is the name in
	// Register.
	Name string `json:"name"`
	// DateOfBirth and PersonStatus, e.g. bosatt or doed, are a person's in
	// Folkeregisteret.
	DateOfBirth  string `json:"dateOfBirth,omitempty"`
	PersonStatus string `json:"personStatus,omitempty"`
	// UnitType is an organization's unit type in Enhetsregisteret, e.g. AS,
	// and Deleted whether it is slettet there.
	UnitType string `json:"unitType,omitempty"`
	Deleted  bool   `json:"deleted,omitempty"`
	// Party is the holder in Register, or nil when it does not exist there
	// for the environment.
	Party *register.Party `json:"party,omitempty"`
}

// RoleCount is the number of roles in the organizations.
func RoleCount(organizations []OrganizationRoles) int {
	n := 0
	for _, o := range organizations {
		for _, g := range o.Groups {
			n += len(g.Roles)
		}
	}
	return n
}

// codeText is a code with its text in a brreg document, e.g. LEDE and Styrets
// leder.
type codeText struct {
	Kode        string `json:"kode"`
	Beskrivelse string `json:"beskrivelse"`
}

// address is the part of an address in a brreg document that is shown.
type address struct {
	Poststed string `json:"poststed"`
	Kommune  string `json:"kommune"`
}

// brregRoles is what FindOrganizationRoles reads from a brreg document. The
// statuses are "J" or "N".
type brregRoles struct {
	Organisasjonsnummer string   `json:"organisasjonsnummer"`
	Navn                string   `json:"navn"`
	Organisasjonsform   codeText `json:"organisasjonsform"`
	Forretningsadresse  address  `json:"forretningsadresse"`
	Postadresse         address  `json:"postadresse"`
	Naeringskoder       []struct {
		codeText
		Rekkefolge int `json:"rekkefolge"`
		Nivaa      int `json:"nivaa"`
	} `json:"naeringskoder"`
	Stiftelsesdato                            string `json:"stiftelsesdato"`
	SlettetIEnhetsregisteret                  string `json:"slettetIEnhetsregisteret"`
	Konkurs                                   string `json:"konkurs"`
	UnderAvvikling                            string `json:"underAvvikling"`
	UnderTvangsavviklingEllerTvangsopplosning string `json:"underTvangsavviklingEllerTvangsopplosning"`
	Rollegrupper                              []struct {
		Type     codeText   `json:"type"`
		Fritekst []fritekst `json:"fritekst"`
		Roller   []struct {
			Type   codeText `json:"type"`
			Person struct {
				Foedselsnummer string `json:"foedselsnummer"`
			} `json:"person"`
			Virksomhet struct {
				Organisasjonsnummer string `json:"organisasjonsnummer"`
			} `json:"virksomhet"`
			// Fratraadt is "J" or "N".
			Fratraadt    string     `json:"fratraadt"`
			Ansvarsandel string     `json:"ansvarsandel"`
			Fritekst     []fritekst `json:"fritekst"`
		} `json:"roller"`
	} `json:"rollegrupper"`
}

// fritekst is free text in a brreg document, e.g. {"plassering": "Styret i
// fellesskap"}.
type fritekst map[string]any

// joinFritekst joins the texts in the entries with "; ", in the order of their
// keys in each entry.
func joinFritekst(entries ...[]fritekst) string {
	var texts []string
	for _, list := range entries {
		for _, f := range list {
			for _, k := range slices.Sorted(maps.Keys(f)) {
				if s, ok := f[k].(string); ok && strings.TrimSpace(s) != "" {
					texts = append(texts, oneLine(s))
				}
			}
		}
	}
	return strings.Join(texts, "; ")
}

// fregEntry is what every entry in a freg list has: whether it is the current
// one. A list keeps the earlier values too, e.g. earlier names.
type fregEntry struct {
	ErGjeldende bool `json:"erGjeldende"`
}

func (e fregEntry) current() bool { return e.ErGjeldende }

// fregPerson is what FindOrganizationRoles reads from a freg document.
type fregPerson struct {
	Navn []struct {
		fregEntry
		Fornavn    string `json:"fornavn"`
		Mellomnavn string `json:"mellomnavn"`
		Etternavn  string `json:"etternavn"`
	} `json:"navn"`
	Foedsel []struct {
		fregEntry
		Foedselsdato string `json:"foedselsdato"`
	} `json:"foedsel"`
	Status []struct {
		fregEntry
		Status string `json:"status"`
	} `json:"status"`
}

// FindOrganizationRoles gives the organizations with their roles, in the
// order of organizationNumbers. Resigned roles are included. Organizations
// that do not exist in Tenor are written to log and left out. Persons get
// their name, date of birth and status from freg, and organizations that hold
// a role their name and unit type from brreg-er-fr. The organizations and the
// holders get their parties in Register for env when they exist there, all in
// one call.
func FindOrganizationRoles(ctx context.Context, c *tenor.Client, reg *register.Client, organizationNumbers []string, env string, log io.Writer) ([]OrganizationRoles, error) {
	organizationNumbers = unique(organizationNumbers)
	if len(organizationNumbers) < 1 || len(organizationNumbers) > MaxCount {
		return nil, fmt.Errorf("%w: give between 1 and %d organization numbers, got %d", errs.Invalid, MaxCount, len(organizationNumbers))
	}
	documents, err := fetchByOrganizationNumber(ctx, c, organizationNumbers)
	if err != nil {
		return nil, err
	}
	var organizations []OrganizationRoles
	var missing []string
	for _, organizationNumber := range organizationNumbers {
		md, ok := documents[organizationNumber]
		if !ok {
			missing = append(missing, organizationNumber)
			continue
		}
		if o, ok := readOrganizationRoles(organizationNumber, md); ok {
			organizations = append(organizations, o)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(log, "Not in Tenor: %s\n", strings.Join(missing, ", "))
	}
	if len(organizations) == 0 {
		return nil, nil
	}

	// Every holder, to fill in. The pointers stay valid, since the slices are
	// not changed from here on.
	var holders []*RoleHolder
	var persons, holderOrganizations []string
	for i := range organizations {
		for j := range organizations[i].Groups {
			for k := range organizations[i].Groups[j].Roles {
				h := &organizations[i].Groups[j].Roles[k].Holder
				holders = append(holders, h)
				switch h.PartyType {
				case register.PartyTypePerson:
					persons = append(persons, h.Identifier)
				case register.PartyTypeOrganization:
					holderOrganizations = append(holderOrganizations, h.Identifier)
				}
			}
		}
	}
	persons, holderOrganizations = unique(persons), unique(holderOrganizations)
	personDocuments, err := fetchByPersonIdentifier(ctx, c, persons)
	if err != nil {
		return nil, err
	}
	organizationDocuments, err := fetchByOrganizationNumber(ctx, c, holderOrganizations)
	if err != nil {
		return nil, err
	}
	ids := slices.Concat(organizationNumbers, persons, holderOrganizations)
	partyByID, err := reg.LookupIdentifiers(ctx, ids, registerFields...)
	if err != nil {
		return nil, err
	}

	for i := range organizations {
		if p, ok := partyByID[organizations[i].OrganizationIdentifier]; ok {
			organizations[i].Party = &p
		}
	}
	notInRegister := 0
	for _, h := range holders {
		switch h.PartyType {
		case register.PartyTypePerson:
			if md, ok := personDocuments[h.Identifier]; ok {
				h.Name, h.DateOfBirth, h.PersonStatus = readPerson(md)
			}
		case register.PartyTypeOrganization:
			if md, ok := organizationDocuments[h.Identifier]; ok {
				var doc brregRoles
				if json.Unmarshal([]byte(md.Kildedata), &doc) == nil {
					h.Name, h.UnitType, h.Deleted = oneLine(doc.Navn), doc.Organisasjonsform.Kode, doc.SlettetIEnhetsregisteret == "J"
				}
			}
		default:
			continue
		}
		p, ok := partyByID[h.Identifier]
		if !ok {
			notInRegister++
			continue
		}
		h.Party = &p
		if h.Name == "" {
			h.Name = p.DisplayName
		}
	}
	if notInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d of the role holders do not exist, so they have no party.\n", env, notInRegister)
	}
	return organizations, nil
}

// readOrganizationRoles reads the organization and its roles from a brreg
// document, with the holders' identifiers but not their names. It reports
// false when the document is not valid JSON.
func readOrganizationRoles(organizationNumber string, md tenor.Metadata) (OrganizationRoles, bool) {
	var doc brregRoles
	if json.Unmarshal([]byte(md.Kildedata), &doc) != nil {
		return OrganizationRoles{}, false
	}
	o := OrganizationRoles{
		OrganizationIdentifier: organizationNumber,
		Name:                   oneLine(doc.Navn),
		UnitType:               doc.Organisasjonsform.Kode,
		UnitTypeDescription:    doc.Organisasjonsform.Beskrivelse,
		FoundedDate:            doc.Stiftelsesdato,
		Groups:                 []RoleGroup{},
	}
	place := doc.Forretningsadresse
	if place.Poststed == "" && place.Kommune == "" {
		place = doc.Postadresse
	}
	o.PostalArea, o.Municipality = place.Poststed, place.Kommune
	if i := firstIndustryCode(doc); i >= 0 {
		o.IndustryCode, o.IndustryDescription = doc.Naeringskoder[i].Kode, doc.Naeringskoder[i].Beskrivelse
	}
	for _, s := range []struct{ value, status string }{
		{doc.SlettetIEnhetsregisteret, "slettet"},
		{doc.Konkurs, "konkurs"},
		{doc.UnderAvvikling, "under avvikling"},
		{doc.UnderTvangsavviklingEllerTvangsopplosning, "under tvangsavvikling"},
	} {
		if s.value == "J" {
			o.Statuses = append(o.Statuses, s.status)
		}
	}

	groupAt := map[string]int{}
	for _, g := range doc.Rollegrupper {
		i, ok := groupAt[g.Type.Kode]
		if !ok {
			i = len(o.Groups)
			groupAt[g.Type.Kode] = i
			o.Groups = append(o.Groups, RoleGroup{Code: g.Type.Kode, Description: g.Type.Beskrivelse, Roles: []OrganizationRole{}})
		}
		for _, role := range g.Roller {
			r := OrganizationRole{
				Code:           role.Type.Kode,
				Description:    role.Type.Beskrivelse,
				Resigned:       role.Fratraadt == "J",
				LiabilityShare: strings.TrimSpace(role.Ansvarsandel),
				Text:           joinFritekst(role.Fritekst),
			}
			// A rule rather than a holder, e.g. that the board signs jointly,
			// is a role without a type, with the text in the group.
			if r.Code == "" {
				r.Code, r.Description = g.Type.Kode, g.Type.Beskrivelse
				r.Text = joinFritekst(role.Fritekst, g.Fritekst)
			}
			switch {
			case personIdentifierRe.MatchString(role.Person.Foedselsnummer):
				r.Holder = RoleHolder{PartyType: register.PartyTypePerson, Identifier: role.Person.Foedselsnummer}
				if i := slices.IndexFunc(PersonRoles, func(p PersonRole) bool { return p.Code == r.Code }); i >= 0 {
					r.PersonRole = PersonRoles[i].Name
				}
			case organizationNumberRe.MatchString(role.Virksomhet.Organisasjonsnummer):
				r.Holder = RoleHolder{PartyType: register.PartyTypeOrganization, Identifier: role.Virksomhet.Organisasjonsnummer}
			default:
				// Kept, with what Tenor has, but not looked up anywhere.
				r.Holder = RoleHolder{Identifier: cmp.Or(role.Person.Foedselsnummer, role.Virksomhet.Organisasjonsnummer)}
			}
			o.Groups[i].Roles = append(o.Groups[i].Roles, r)
		}
	}
	return o, true
}

// firstIndustryCode gives the index of the first næringskode at its most
// detailed level, or -1 when there is none.
func firstIndustryCode(doc brregRoles) int {
	best := -1
	for i, n := range doc.Naeringskoder {
		if n.Kode == "" {
			continue
		}
		if best < 0 {
			best = i
			continue
		}
		b := doc.Naeringskoder[best]
		if n.Rekkefolge < b.Rekkefolge || n.Rekkefolge == b.Rekkefolge && n.Nivaa > b.Nivaa {
			best = i
		}
	}
	return best
}

// personsPerSearch is how many persons are fetched in one search with
// identifikator:(a or b ...).
const personsPerSearch = 50

// fetchByPersonIdentifier fetches the freg documents of the persons with the
// fødselsnumre, many at a time.
func fetchByPersonIdentifier(ctx context.Context, c *tenor.Client, personIdentifiers []string) (map[string]tenor.Metadata, error) {
	documents := make(map[string]tenor.Metadata, len(personIdentifiers))
	for start := 0; start < len(personIdentifiers); start += personsPerSearch {
		batch := personIdentifiers[start:min(start+personsPerSearch, len(personIdentifiers))]
		res, err := c.Search(ctx, tenor.SourceFreg, tenor.SearchParams{
			KQL:    "identifikator:(" + strings.Join(batch, " or ") + ")",
			Antall: tenor.Ptr(int32(len(batch))),
			Vis:    []string{"tenorMetadata"},
		})
		if err != nil {
			return nil, err
		}
		for _, d := range res.DokumentListe {
			md, err := tenor.ReadMetadata(d)
			if err == nil && md.ID != "" {
				documents[md.ID] = md
			}
		}
	}
	return documents, nil
}

// readPerson gives the current name, date of birth and status in a freg
// document, or empty values for what it does not have.
func readPerson(md tenor.Metadata) (name, dateOfBirth, status string) {
	var doc fregPerson
	if json.Unmarshal([]byte(md.Kildedata), &doc) != nil {
		return "", "", ""
	}
	if n, ok := currentEntry(doc.Navn); ok {
		name = oneLine(strings.Join([]string{n.Fornavn, n.Mellomnavn, n.Etternavn}, " "))
	}
	if f, ok := currentEntry(doc.Foedsel); ok {
		dateOfBirth = f.Foedselsdato
	}
	if s, ok := currentEntry(doc.Status); ok {
		status = s.Status
	}
	return name, dateOfBirth, status
}

// currentEntry gives the current entry in a freg list, or the first when none
// is marked current.
func currentEntry[T interface{ current() bool }](entries []T) (T, bool) {
	for _, e := range entries {
		if e.current() {
			return e, true
		}
	}
	if len(entries) > 0 {
		return entries[0], true
	}
	var none T
	return none, false
}

// oneLine joins the words in s with single spaces, since names in Tenor can
// have line breaks.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// unique gives the values without repeats, in the order they first come in.
func unique(values []string) []string {
	seen := make(map[string]bool, len(values))
	var result []string
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
