package parties

// Organizations that hold a role in Enhetsregisteret in another enhet, e.g.
// revisor, regnskapsforer, eierkommune or konkursdebitor. Tenor has no field on
// the rolleinnehaver that says which roles it holds, so it is found through
// the enheter the role is registered in, which have it in rollegrupper. For
// revisor, regnskapsforer and forretningsforer those enheter have a field that
// points to it (e.g. revisorerOrgnr); for the other roles they are searched by
// the unit types the role is found in.

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
)

// OrganizationRole is a role an organization can hold in another enhet in
// Enhetsregisteret.
type OrganizationRole struct {
	// Name is the name of the role, e.g. revisor.
	Name string
	// Field is the field on the enhet the role is in that points to the
	// rolleinnehaver, for revisor, regnskapsforer and forretningsforer.
	Field string
	// UnitTypes are the unit types of the enheter to search when there is no
	// Field: those the role is common in, so few enheter are read in vain.
	UnitTypes []string
	// Code is the role code in the rollegrupper of the enhet the role is in.
	Code string
}

// OrganizationRoles are the roles FindOrganizations can fetch the holders of,
// with Access Management's names. The unit types are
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
var OrganizationRoles = []OrganizationRole{
	{Name: "revisor", Field: "revisorerOrgnr", Code: "REVI"},
	{Name: "regnskapsforer", Field: "regnskapsfoerereOrgnr", Code: "REGN"},
	{Name: "forretningsforer", Field: "forretningsfoerereOrgnr", Code: "FFØR"},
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

// RoleInKQL gives the search for the enheter the role is registered in.
func (r OrganizationRole) RoleInKQL() string {
	if r.Field != "" {
		return tenor.Exists(r.Field)
	}
	return OrganizationKQL(r.UnitTypes)
}

// OrganizationRoleNames are the names in OrganizationRoles, for help texts and error messages.
func OrganizationRoleNames() string {
	names := make([]string, len(OrganizationRoles))
	for i, r := range OrganizationRoles {
		names[i] = r.Name
	}
	return strings.Join(names, ", ")
}

// FindOrganizationRole looks up the role with the name.
func FindOrganizationRole(name string) (OrganizationRole, error) {
	i := slices.IndexFunc(OrganizationRoles, func(r OrganizationRole) bool { return r.Name == name })
	if i < 0 {
		return OrganizationRole{}, fmt.Errorf("%w: unknown role %q, use one of %s", errs.Invalid, name, OrganizationRoleNames())
	}
	return OrganizationRoles[i], nil
}

// organizationsPerSearch is how many organizations are fetched in one
// search with organisasjonsnummer:(a or b ...).
const organizationsPerSearch = 50

// roleHolderIn reads the organization number of the rolleinnehaver with
// the role code from an enhet's rollegrupper, or an empty string.
func roleHolderIn(md tenor.Metadata, code string) string {
	doc := decodeKildedata[brreg.Enhet](md.Kildedata)
	if doc == nil {
		return ""
	}
	for _, g := range doc.Rollegrupper {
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

// fetchOrganizationRoleHolders fetches count rolleinnehavere of the role and a
// person who has all the personRoles, or a leader when there are none.
//
// It is done in three steps: the enheter the role is in are scanned until we
// have enough unique candidates, the candidates' own documents are fetched many at a time, and
// then they are filtered on the person. More candidates than count are
// fetched, since some are dropped.
func fetchOrganizationRoleHolders(ctx context.Context, c *tenor.Client, role OrganizationRole, personRoles personRoleFilter, count int) ([]organizationCandidate, error) {
	candidateCount := 2*count + 10

	// Many enheter share a rolleinnehaver, so only enheter that give a new
	// candidate are kept.
	var organizationNumbers []string
	seen := map[string]bool{}
	// The enhet each candidate holds the role in, with its leader.
	roleInOf := map[string]organizationCandidate{}
	newCandidate := func(md tenor.Metadata) bool {
		organizationNumber := roleHolderIn(md, role.Code)
		if organizationNumber == "" {
			return false
		}
		roleIn, _ := toOrganizationCandidate(md, personRoleFilter{})
		if seen[organizationNumber] {
			// A later enhet with a leader replaces one without, so its leader
			// can be used too.
			if roleInOf[organizationNumber].person == "" && roleIn.person != "" {
				roleInOf[organizationNumber] = roleIn
			}
			return false
		}
		seen[organizationNumber] = true
		organizationNumbers = append(organizationNumbers, organizationNumber)
		roleInOf[organizationNumber] = roleIn
		return true
	}
	if _, err := c.FetchManyFiltered(ctx, tenor.SourceBrreg, role.RoleInKQL(), candidateCount, newCandidate); err != nil {
		return nil, err
	}

	documents, err := fetchByOrganizationNumber(ctx, c, organizationNumbers)
	if err != nil {
		return nil, err
	}
	holders := make([]organizationCandidate, 0, len(organizationNumbers))
	for _, organizationNumber := range organizationNumbers {
		md, ok := documents[organizationNumber]
		if !ok {
			continue
		}
		k, ok := toOrganizationCandidate(md, personRoles)
		if !ok || (k.person == "" && k.hovedenhet == "") {
			continue
		}
		k.organizationRole = role.Name
		roleIn := roleInOf[organizationNumber]
		k.roleIn, k.roleInDoc = roleIn.organizationIdentifier, roleIn.doc
		k.roleInPerson, k.roleInPersonRole = roleIn.person, roleIn.personRole
		holders = append(holders, k)
	}
	// A holder that is an underenhet, e.g. the office a revisoradressat
	// points to, gets the person from its hovedenhet.
	holders, err = withHovedenheter(ctx, c, holders, personRoles)
	if err != nil {
		return nil, err
	}
	return holders[:min(count, len(holders))], nil
}

// fetchByOrganizationNumber fetches the brreg documents of the organizations,
// many at a time.
func fetchByOrganizationNumber(ctx context.Context, c *tenor.Client, organizationNumbers []string) (map[string]tenor.Metadata, error) {
	documents := make(map[string]tenor.Metadata, len(organizationNumbers))
	for start := 0; start < len(organizationNumbers); start += organizationsPerSearch {
		batch := organizationNumbers[start:min(start+organizationsPerSearch, len(organizationNumbers))]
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
