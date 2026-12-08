package parties

// Organizations that have a role for another organization, the client: the
// tilretteleggere (revisor, regnskapsfører and forretningsfører), and the
// other roles in Enhetsregisteret an organization holds, such as eierkommune
// or konkursdebitor. Tenor has no field on the holder that says which role it
// has, so they are found through the clients, which have the holder as a role
// in rollegrupper. For tilretteleggere the clients have a field that points to
// them (e.g. revisorerOrgnr); for the other roles the clients are searched by
// the unit types the role is found in.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// Role is a role an organization can have for its clients.
type Role struct {
	// Name is the name of the role, e.g. revisor.
	Name string
	// Field is the field on the client that points to the holder of the role,
	// for tilretteleggere.
	Field string
	// UnitTypes are the unit types of the clients to search when there is no
	// Field: those the role is common in, so few clients are read in vain.
	UnitTypes []string
	// Code is the role code in the client's rollegrupper.
	Code string
}

// Roles are the roles FindOrganizations can fetch the holders of. Apart from
// the tilretteleggere, the names are Access Management's. The unit types are
// where a scan of 35,000 organizations in Tenor found the role, in at least a
// few percent of them. A holder that is an underenhet, as the holders of
// revisoradressat and regnskapsforeradressat are, has the person of its
// hovedenhet.
//
// Of the roles in Enhetsregisteret only organizations hold, some are not in
// Tenor (e.g. konsern-mor, fusjonsovertaker, utleiebygg), and some are found
// with --subunits and ADOS: hovedenhet, ikke-naeringsdrivende-hovedenhet and
// administrativ-enhet-offentlig-sektor. hovedforetak (HFOR, on NUF) is left
// out: the holders are foreign companies (UTLA) that seldom have a person in
// Tenor, and in tt02 none was found with a kontaktperson in Register either.
var Roles = []Role{
	{Name: "revisor", Field: "revisorerOrgnr", Code: "REVI"},
	{Name: "regnskapsfoerer", Field: "regnskapsfoerereOrgnr", Code: "REGN"},
	{Name: "forretningsfoerer", Field: "forretningsfoerereOrgnr", Code: "FFØR"},
	{Name: "revisoradressat", Code: "READ", UnitTypes: []string{"BRL", "SPA", "KS", "PK", "IKS", "GFS", "KF", "SÆR", "ASA", "SF", "SE", "FKF"}},
	{Name: "regnskapsforeradressat", Code: "RFAD", UnitTypes: []string{"BRL", "IKS", "SÆR", "KS", "SF"}},
	{Name: "konkursdebitor", Code: "KDEB", UnitTypes: []string{"KBO"}},
	{Name: "personlige-konkurs", Code: "KENK", UnitTypes: []string{"KBO"}},
	{Name: "eierkommune", Code: "EIKM", UnitTypes: []string{"KF", "FKF"}},
	{Name: "kirkelig-fellesraad", Code: "KIRK", UnitTypes: []string{"KIRK"}},
	{Name: "helseforetak", Code: "HLSE", UnitTypes: []string{"SÆR"}},
	{Name: "organisasjonsledd-offentlig-sektor", Code: "ORGL", UnitTypes: []string{"ORGL"}},
	{Name: "saerskilt-oppdelt-enhet", Code: "OPMV", UnitTypes: []string{"OPMV"}},
	{Name: "stifter", Code: "STFT", UnitTypes: []string{"ASA", "AS"}},
}

// ClientKQL gives the search for the clients of holders of the role.
func (r Role) ClientKQL() string {
	if r.Field != "" {
		return tenor.Exists(r.Field)
	}
	return OrganizationKQL(r.UnitTypes)
}

// RoleNames are the names in Roles, for help texts and error messages.
func RoleNames() string {
	names := make([]string, len(Roles))
	for i, r := range Roles {
		names[i] = r.Name
	}
	return strings.Join(names, ", ")
}

// FindRole looks up the role with the name.
func FindRole(name string) (Role, error) {
	i := slices.IndexFunc(Roles, func(r Role) bool { return r.Name == name })
	if i < 0 {
		return Role{}, fmt.Errorf("%w: unknown role %q, use one of %s", errs.Invalid, name, RoleNames())
	}
	return Roles[i], nil
}

// tilretteleggerePerSearch is how many tilretteleggere are fetched in one
// search with organisasjonsnummer:(a or b ...).
const tilretteleggerePerSearch = 50

// tilretteleggerFromClient reads the organization number of the
// tilrettelegger with the role code from a client's rollegrupper, or an empty
// string.
func tilretteleggerFromClient(md tenor.Metadata, code string) string {
	var kildedata struct {
		Rollegrupper []rollegruppe `json:"rollegrupper"`
	}
	if json.Unmarshal([]byte(md.Kildedata), &kildedata) != nil {
		return ""
	}
	for _, g := range kildedata.Rollegrupper {
		for _, r := range g.Roller {
			// The role has the code, or has none and its group has.
			if r.Type.Kode != code && (r.Type.Kode != "" || g.Type.Kode != code) {
				continue
			}
			if r.Fratraadt != "J" && organizationNumberRe.MatchString(r.Virksomhet.Organisasjonsnummer) {
				return r.Virksomhet.Organisasjonsnummer
			}
		}
	}
	return ""
}

// fetchTilretteleggere fetches count tilretteleggere with the role and a
// person who has all the personRoles, or a leader when there are none.
//
// It is done in three steps: clients are scanned until we have enough unique
// candidates, the candidates' own documents are fetched many at a time, and
// then they are filtered on the person. More candidates than count are
// fetched, since some are dropped.
func fetchTilretteleggere(ctx context.Context, c *tenor.Client, role Role, personRoles []PersonRole, count int) ([]organizationCandidate, error) {
	candidateCount := 2*count + 10

	// Many clients share a tilrettelegger, so only clients that give a new
	// candidate are kept.
	var organizationNumbers []string
	seen := map[string]bool{}
	// The client each candidate was found through, with the client's leader.
	clientOf := map[string]organizationCandidate{}
	newCandidate := func(md tenor.Metadata) bool {
		organizationNumber := tilretteleggerFromClient(md, role.Code)
		if organizationNumber == "" {
			return false
		}
		client, _ := toOrganizationCandidate(md, nil)
		if seen[organizationNumber] {
			// A later client with a leader replaces one without, so the
			// client's leader can be used too.
			if clientOf[organizationNumber].person == "" && client.person != "" {
				clientOf[organizationNumber] = client
			}
			return false
		}
		seen[organizationNumber] = true
		organizationNumbers = append(organizationNumbers, organizationNumber)
		clientOf[organizationNumber] = client
		return true
	}
	if _, err := c.FetchManyFiltered(ctx, tenor.SourceBrreg, role.ClientKQL(), candidateCount, newCandidate); err != nil {
		return nil, err
	}

	documents, err := fetchByOrganizationNumber(ctx, c, organizationNumbers)
	if err != nil {
		return nil, err
	}
	tilretteleggere := make([]organizationCandidate, 0, len(organizationNumbers))
	for _, organizationNumber := range organizationNumbers {
		md, ok := documents[organizationNumber]
		if !ok {
			continue
		}
		k, ok := toOrganizationCandidate(md, personRoles)
		if !ok || (k.person == "" && k.hovedenhet == "") {
			continue
		}
		k.role = role.Name
		client := clientOf[organizationNumber]
		k.client, k.clientPerson, k.clientPersonRole = client.organizationIdentifier, client.person, client.personRole
		tilretteleggere = append(tilretteleggere, k)
	}
	// A holder that is an underenhet, e.g. the office a revisoradressat
	// points to, gets the person from its hovedenhet.
	tilretteleggere, err = withHovedenheter(ctx, c, tilretteleggere, personRoles)
	if err != nil {
		return nil, err
	}
	return tilretteleggere[:min(count, len(tilretteleggere))], nil
}

// fetchByOrganizationNumber fetches the brreg documents of the organizations,
// many at a time.
func fetchByOrganizationNumber(ctx context.Context, c *tenor.Client, organizationNumbers []string) (map[string]tenor.Metadata, error) {
	documents := make(map[string]tenor.Metadata, len(organizationNumbers))
	for start := 0; start < len(organizationNumbers); start += tilretteleggerePerSearch {
		batch := organizationNumbers[start:min(start+tilretteleggerePerSearch, len(organizationNumbers))]
		res, err := c.Search(ctx, tenor.SourceBrreg, tenor.SearchParams{
			KQL:    "organisasjonsnummer:(" + strings.Join(batch, " or ") + ")",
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
