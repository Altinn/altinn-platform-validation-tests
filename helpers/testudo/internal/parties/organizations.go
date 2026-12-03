package parties

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// UnitTypes are the unit types FindOrganizations can fetch, with the codes
// from Enhetsregisteret (organisasjonsform). They are the hovedenheter
// Access Management has roles from Enhetsregisteret for, and ADOS
// (administrativ enhet - offentlig sektor). Their underenheter are fetched
// with OrganizationQuery.Subunits. ADOS units are underenheter themselves
// (see underenhetUnitTypes), so they come with their hovedenhet.
var UnitTypes = []string{
	"ADOS", "ANNA", "ANS", "AS", "ASA", "BA", "BBL", "BO", "BRL", "DA", "ENK",
	"ESEK", "FKF", "FLI", "FYLK", "GFS", "IKJP", "IKS", "IS", "KBO", "KF",
	"KIRK", "KOMM", "KS", "KTRF", "NOKUS", "NUF", "OPMV", "ORGL", "PERS", "PK",
	"PRE", "REV", "SA", "SAM", "SE", "SF", "SPA", "STAT", "STI", "SÆR", "TVAM",
	"UTLA", "UTLANS", "VIFE", "VPFO",
}

// DefaultUnitType is the unit type fetched when none is chosen.
const DefaultUnitType = "AS"

// defaultLeaderCodes are the role codes of the leader, tried in order: the
// daglig leder, or the innehaver when there is none.
var defaultLeaderCodes = []string{"DAGL", "INNH"}

// leaderCodes are the role codes of the leader for the unit types that
// rarely have a daglig leder, tried in order. In Access Management few
// borettslag and eierseksjonssameier have a daglig leder, but almost all have
// a styreleder (LEDE). A konkursbo is run by its bostyrer (BOBE), and a
// partsrederi by its bestyrende reder (BEST).
var leaderCodes = map[string][]string{
	"BRL":  {"DAGL", "LEDE"},
	"ESEK": {"DAGL", "LEDE"},
	"KBO":  {"BOBE"},
	"PRE":  {"BEST", "DAGL"},
}

// underenhetUnitTypes are the underenheter, of hovedenheter with and without
// business activity, and administrative units in the public sector. They
// have no person roles of their own, so the person is from the hovedenhet,
// which is the role with the same code (BEDR, AAFY or ADOS) in
// Enhetsregisteret. Access Management sets ParentId from it; for ADOS only
// when the feature flag AccessManagement.Subunit.AdosInheritance is on.
var underenhetUnitTypes = []string{"BEDR", "AAFY", "ADOS"}

// slettetField is the search field in Tenor for organizations that are
// deleted in Enhetsregisteret.
const slettetField = "slettetIEnhetsregisteret"

// standaloneUnderenhetUnitTypes are the unit types in UnitTypes that are
// underenheter themselves, so they cannot be used with
// OrganizationQuery.Subunits.
var standaloneUnderenhetUnitTypes = []string{"ADOS"}

// IsUnderenhetUnitType reports whether the unit type in UnitTypes is an
// underenhet itself, ignoring case.
func IsUnderenhetUnitType(name string) bool {
	return slices.Contains(standaloneUnderenhetUnitTypes, strings.ToUpper(name))
}

// FindUnitType looks up the unit type in UnitTypes, ignoring case.
func FindUnitType(name string) (string, error) {
	code := strings.ToUpper(name)
	if !slices.Contains(UnitTypes, code) {
		return "", fmt.Errorf("%w: unknown unit type %q, use one of %s", errs.Invalid, name, strings.Join(UnitTypes, ", "))
	}
	return code, nil
}

// ValidOrganizationNumber reports whether s looks like an organization
// number (9 digits).
func ValidOrganizationNumber(s string) bool {
	return organizationNumberRe.MatchString(s)
}

// Organization is an organization from brreg-er-fr where both the
// organization and the person exist in Register for the environment.
// Everything about them is from Register. Only Kildedata, and who the person
// is, is from Tenor.
type Organization struct {
	// Role is the tilrettelegger role when the organization was fetched with
	// a role.
	Role string `json:"role,omitempty"`
	// Kildedata is the whole brreg document from Tenor.
	Kildedata json.RawMessage `json:"kildedata,omitempty"`
	// Party is the organization in Register. In JSON its fields are at the
	// same level as role and kildedata.
	register.Party
	// PersonRole is the role Person has in the organization, with the name in
	// PersonRoles, e.g. daglig-leder or styreleder. With several chosen roles
	// they are comma-separated, e.g. daglig-leder,styreleder.
	PersonRole string `json:"personRole"`
	// Person is the person with PersonRole in Register. Without a chosen
	// person role it is the leader (see leader). With several, it is one
	// person who has them all. For underenheter the person is from the
	// hovedenhet.
	Person register.Party `json:"person"`
	// Hovedenhet is the hovedenhet in Register when the organization is an
	// underenhet (BEDR, AAFY or ADOS).
	Hovedenhet *register.Party `json:"hovedenhet,omitempty"`
	// Client is the client in Register the organization was found through
	// when it was fetched with a role: an organization that has it as
	// tilrettelegger, e.g. as regnskapsfører.
	Client *register.Party `json:"client,omitempty"`
	// ClientPersonRole is the role ClientPerson has in the client, e.g.
	// daglig-leder.
	ClientPersonRole string `json:"clientPersonRole,omitempty"`
	// ClientPerson is the client's leader in Register, or nil when the client
	// has none, or the leader does not exist in Register.
	ClientPerson *register.Party `json:"clientPerson,omitempty"`
}

// organizationCandidate is an organization from Tenor that has not been
// looked up in Register yet.
type organizationCandidate struct {
	organizationIdentifier string
	// person is the fødselsnummer of the person with personRole, which is
	// comma-separated with several roles. For underenheter it is empty until
	// the hovedenhet has been fetched.
	person     string
	personRole string
	// hovedenhet is the organization number of the hovedenhet when the
	// organization is an underenhet.
	hovedenhet string
	role       string
	// client is the organization number of the client a tilrettelegger was
	// found through, when it was fetched with a role, and clientPerson the
	// fødselsnummer of the client's leader, with clientPersonRole.
	client           string
	clientPerson     string
	clientPersonRole string
	kildedata        json.RawMessage
}

// OrganizationQuery is which organizations FindOrganizations fetches. Only
// one of UnitTypes, OrganizationNumbers and Role can be used.
type OrganizationQuery struct {
	// Count is how many organizations are fetched. With OrganizationNumbers
	// it is the number of organization numbers.
	Count int
	// UnitTypes are the unit types in UnitTypes, e.g. AS or ENK. Empty gives
	// DefaultUnitType.
	UnitTypes []string
	// Subunits fetches underenheter (BEDR and AAFY) of organizations with the
	// unit types in UnitTypes, instead of the organizations themselves.
	Subunits bool
	// MinSubunits fetches only organizations with at least this many
	// underenheter, or with Subunits underenheter of such organizations. 0
	// means no requirement, but with Subunits the hovedenhet must have at
	// least one.
	MinSubunits int
	// OrganizationNumbers are the organizations to fetch.
	OrganizationNumbers []string
	// Role is the name of a role in Roles. Then tilretteleggere with that
	// role are fetched.
	Role string
	// PersonRoles are names of roles in PersonRoles. Then only organizations
	// where one person has all of them are fetched, and Person is that
	// person. Empty gives the leader.
	PersonRoles []string
	// Deleted fetches organizations that are deleted in Register, or with
	// Subunits deleted underenheter (BEDR and AAFY) of any hovedenhet. The
	// person and the hovedenhet are optional, since organizations that are
	// deleted in Tenor have no roles there; see fetchDeleted. It
	// cannot be used with OrganizationNumbers, Role, PersonRoles or
	// MinSubunits. Without Deleted, searches leave out organizations that are
	// deleted in Register.
	Deleted bool
	// Env is the environment in Register.
	Env string
}

// FindOrganizations fetches q.Count organizations with a person who has all
// the roles in q.PersonRoles, or with a leader, where both the organization
// and the person exist in Register for q.Env. For underenheter the person is
// from the hovedenhet, which must also exist in Register, as must the client a
// tilrettelegger was found through. A search leaves out organizations that are
// deleted in Register. With q.Deleted it is the other way around: only
// organizations that are deleted in Register are kept, and the person and the
// hovedenhet are optional. Others are replaced with new ones from Tenor, in up
// to maxRegisterRounds rounds, and how many were replaced is written to log.
// All the parties in a round are looked up in the same call.
func FindOrganizations(ctx context.Context, c *tenor.Client, reg *register.Client, q OrganizationQuery, log io.Writer) ([]Organization, error) {
	if len(q.OrganizationNumbers) > 0 {
		q.Count = len(q.OrganizationNumbers)
	}
	if q.Count < 1 || q.Count > MaxCount {
		return nil, fmt.Errorf("%w: count must be between 1 and %d, got %d", errs.Invalid, MaxCount, q.Count)
	}
	if q.Deleted && (len(q.OrganizationNumbers) > 0 || q.Role != "" || len(q.PersonRoles) > 0 || q.MinSubunits > 0) {
		return nil, fmt.Errorf("%w: deleted organizations cannot be fetched with organization numbers, a role, person roles or a minimum of underenheter", errs.Invalid)
	}
	// Given organizations are fetched whether they are deleted or not.
	search := len(q.OrganizationNumbers) == 0
	personRoles := make([]PersonRole, len(q.PersonRoles))
	for i, name := range q.PersonRoles {
		var err error
		if personRoles[i], err = FindPersonRole(name); err != nil {
			return nil, err
		}
	}

	seen := map[string]bool{}
	organizations := make([]Organization, 0, q.Count)
	notInRegister, deletedInRegister, notDeletedInRegister := 0, 0, 0
	for round := 0; round < maxRegisterRounds && len(organizations) < q.Count; round++ {
		candidates, err := fetchForQuery(ctx, c, q, personRoles, q.Count-len(organizations))
		if err != nil {
			return nil, err
		}
		var unseen []organizationCandidate
		for _, k := range candidates {
			if !seen[k.organizationIdentifier] {
				seen[k.organizationIdentifier] = true
				unseen = append(unseen, k)
			}
		}
		if len(unseen) == 0 {
			break
		}

		ids := make([]string, 0, 3*len(unseen))
		for _, k := range unseen {
			ids = append(ids, k.organizationIdentifier)
			if k.person != "" {
				ids = append(ids, k.person)
			}
			if k.hovedenhet != "" {
				ids = append(ids, k.hovedenhet)
			}
			if k.client != "" {
				ids = append(ids, k.client)
			}
			if k.clientPerson != "" {
				ids = append(ids, k.clientPerson)
			}
		}
		partyByID, err := reg.LookupIdentifiers(ctx, ids, registerFields...)
		if err != nil {
			return nil, err
		}

		for _, k := range unseen {
			party, found := partyByID[k.organizationIdentifier]
			person, personFound := partyByID[k.person]
			var hovedenhet *register.Party
			if k.hovedenhet != "" {
				if h, ok := partyByID[k.hovedenhet]; ok {
					hovedenhet = &h
				} else if !q.Deleted {
					found = false
				}
			}
			var client *register.Party
			if k.client != "" {
				if cl, ok := partyByID[k.client]; ok {
					client = &cl
				} else {
					found = false
				}
			}
			// The client's leader is optional: a CSV row that asks for it is
			// left out when it is missing.
			var clientPerson *register.Party
			clientPersonRole := ""
			if cp, ok := partyByID[k.clientPerson]; ok && k.clientPerson != "" {
				clientPerson, clientPersonRole = &cp, k.clientPersonRole
			}
			if q.Deleted {
				// The person is optional, but is only set when it exists.
				if !personFound {
					person = register.Party{}
					k.personRole = ""
				}
				personFound = true
			}
			if !found || !personFound {
				notInRegister++
				continue
			}
			if search && party.IsDeleted != q.Deleted {
				if q.Deleted {
					notDeletedInRegister++
				} else {
					deletedInRegister++
				}
				continue
			}
			organizations = append(organizations, Organization{
				Role:             k.role,
				Kildedata:        k.kildedata,
				Party:            party,
				PersonRole:       k.personRole,
				Person:           person,
				Hovedenhet:       hovedenhet,
				Client:           client,
				ClientPersonRole: clientPersonRole,
				ClientPerson:     clientPerson,
			})
			if len(organizations) == q.Count {
				break
			}
		}
	}
	if notInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d organizations from Tenor, or their person, hovedenhet or client, do not exist and were replaced.\n", q.Env, notInRegister)
	}
	if deletedInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d organizations from Tenor are deleted in Register and were replaced.\n", q.Env, deletedInRegister)
	}
	if notDeletedInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d organizations from Tenor are not deleted in Register and were skipped.\n", q.Env, notDeletedInRegister)
	}
	return organizations, nil
}

// fetchForQuery fetches count organizations from Tenor according to q: given
// organizations, tilretteleggere with the role, or organizations with the
// unit types. Only organizations with a person who has all the personRoles,
// or with a leader when there are none, are kept. Nothing has been looked up
// in Register yet.
func fetchForQuery(ctx context.Context, c *tenor.Client, q OrganizationQuery, personRoles []PersonRole, count int) ([]organizationCandidate, error) {
	switch {
	case len(q.OrganizationNumbers) > 0:
		candidates, err := fetchGivenOrganizations(ctx, c, q.OrganizationNumbers, personRoles)
		if err != nil {
			return nil, err
		}
		return withHovedenheter(ctx, c, candidates, personRoles)
	case q.Role != "":
		role, err := FindRole(q.Role)
		if err != nil {
			return nil, err
		}
		return fetchTilretteleggere(ctx, c, role, personRoles, count)
	case q.Deleted:
		return fetchDeleted(ctx, c, q)
	case q.Subunits:
		return fetchUnderenheter(ctx, c, q.KQL(), personRoles, count)
	default:
		candidates, err := fetchOrganizations(ctx, c, q.KQL(), personRoles, count)
		if err != nil {
			return nil, err
		}
		// Does nothing when there are no underenheter among the candidates.
		return withHovedenheter(ctx, c, candidates, personRoles)
	}
}

// KQL is the search for the organizations with the unit types in
// q.UnitTypes, or for the hovedenheter when q.Subunits is set. With
// q.MinSubunits, or q.Subunits, they must have at least that many
// underenheter. With q.Deleted it is the search for the organizations with
// the unit types, or with q.Subunits for underenheter (BEDR and AAFY), that
// are checked for being deleted in Register; see also TenorDeletedKQL.
func (q OrganizationQuery) KQL() string {
	if q.Deleted && q.Subunits {
		return tenor.OneOf("organisasjonsform.kode", "BEDR", "AAFY")
	}
	if q.Deleted {
		return OrganizationKQL(q.UnitTypes)
	}
	if !q.Subunits && q.MinSubunits <= 0 {
		return OrganizationKQL(q.UnitTypes)
	}
	atLeast := strconv.Itoa(max(1, q.MinSubunits))
	return tenor.And(OrganizationKQL(q.UnitTypes), tenor.Compare("antallUnderenheter", tenor.GreaterOrEqual, atLeast))
}

// TenorDeletedKQL is the search for the organizations in q.KQL that are
// deleted in Tenor (Enhetsregisteret). Used with q.Deleted.
func (q OrganizationQuery) TenorDeletedKQL() string {
	return tenor.And(q.KQL(), tenor.Bool(slettetField, true))
}

// fetchDeleted fetches candidates for organizations that are deleted in
// Register: all those that are deleted in Tenor too (q.TenorDeletedKQL),
// and a sample of MaxCount that match q.KQL. Tenor and Register do not
// agree on which organizations are deleted, and most that are deleted in
// Register are not deleted in Tenor, so Register decides. Few organizations
// are deleted, so many are fetched.
//
// Organizations that are deleted in Tenor have no roles there, so the
// candidates are kept without a person, and underenheter without a
// hovedenhet. The leader and the hovedenhet are set when Tenor has them, but
// the person is not taken from the hovedenhet.
func fetchDeleted(ctx context.Context, c *tenor.Client, q OrganizationQuery) ([]organizationCandidate, error) {
	deleted, err := c.FetchMany(ctx, tenor.SourceBrreg, q.TenorDeletedKQL(), MaxCount)
	if err != nil {
		return nil, err
	}
	sample, err := c.FetchMany(ctx, tenor.SourceBrreg, q.KQL(), MaxCount)
	if err != nil {
		return nil, err
	}
	candidates := make([]organizationCandidate, 0, len(deleted)+len(sample))
	for _, md := range append(deleted, sample...) {
		if k, ok := toOrganizationCandidate(md, nil); ok {
			candidates = append(candidates, k)
		}
	}
	return candidates, nil
}

// underenheterPerSearch is how many hovedenheter the underenheter are fetched
// for in one search with erUnderenhet.hovedenhet:(a or b ...). A hovedenhet
// can have many underenheter, and a search gives at most tenor.MaxPerPage.
const underenheterPerSearch = 20

// fetchUnderenheter fetches count underenheter (BEDR and AAFY), one per
// hovedenhet. The hovedenheter match kql, which must require underenheter,
// and have a person who has all the personRoles, or a leader, whom the
// underenhet gets.
func fetchUnderenheter(ctx context.Context, c *tenor.Client, kql string, personRoles []PersonRole, count int) ([]organizationCandidate, error) {
	hovedenheter, err := fetchOrganizations(ctx, c, kql, personRoles, count)
	if err != nil {
		return nil, err
	}
	organizationNumbers := make([]string, len(hovedenheter))
	for i, h := range hovedenheter {
		organizationNumbers[i] = h.organizationIdentifier
	}
	underenheter, err := fetchFirstUnderenhet(ctx, c, organizationNumbers)
	if err != nil {
		return nil, err
	}

	candidates := make([]organizationCandidate, 0, len(hovedenheter))
	for _, h := range hovedenheter {
		u, ok := underenheter[h.organizationIdentifier]
		if !ok {
			continue
		}
		u.person, u.personRole = h.person, h.personRole
		candidates = append(candidates, u)
	}
	return candidates, nil
}

// fetchFirstUnderenhet fetches the first underenhet Tenor gives for each of
// the hovedenheter, many at a time. Hovedenheter that got no underenhet are
// not in the result.
func fetchFirstUnderenhet(ctx context.Context, c *tenor.Client, hovedenheter []string) (map[string]organizationCandidate, error) {
	underenheter := make(map[string]organizationCandidate, len(hovedenheter))
	for start := 0; start < len(hovedenheter); start += underenheterPerSearch {
		batch := hovedenheter[start:min(start+underenheterPerSearch, len(hovedenheter))]
		res, err := c.Search(ctx, tenor.SourceBrreg, tenor.SearchParams{
			KQL:    "erUnderenhet.hovedenhet:(" + strings.Join(batch, " or ") + ")",
			Antall: tenor.Ptr[int32](tenor.MaxPerPage),
			Vis:    []string{"tenorMetadata"},
		})
		if err != nil {
			return nil, err
		}
		for _, d := range res.DokumentListe {
			md, err := tenor.ReadMetadata(d)
			if err != nil {
				continue
			}
			u, ok := toOrganizationCandidate(md, nil)
			if _, exists := underenheter[u.hovedenhet]; ok && u.hovedenhet != "" && !exists {
				underenheter[u.hovedenhet] = u
			}
		}
	}
	return underenheter, nil
}

// withHovedenheter fetches the hovedenheter of the underenheter among the
// candidates, many at a time, and gives the underenheter the person who has
// all the personRoles, or the leader, from the hovedenhet. Underenheter whose
// hovedenhet does not exist in Tenor or lacks the person are dropped. Other
// candidates are unchanged.
func withHovedenheter(ctx context.Context, c *tenor.Client, candidates []organizationCandidate, personRoles []PersonRole) ([]organizationCandidate, error) {
	var organizationNumbers []string
	for _, k := range candidates {
		if k.hovedenhet != "" && !slices.Contains(organizationNumbers, k.hovedenhet) {
			organizationNumbers = append(organizationNumbers, k.hovedenhet)
		}
	}
	if len(organizationNumbers) == 0 {
		return candidates, nil
	}
	documents, err := fetchByOrganizationNumber(ctx, c, organizationNumbers)
	if err != nil {
		return nil, err
	}
	kept := make([]organizationCandidate, 0, len(candidates))
	for _, k := range candidates {
		if k.hovedenhet != "" {
			md, ok := documents[k.hovedenhet]
			if !ok {
				continue
			}
			h, ok := toOrganizationCandidate(md, personRoles)
			if !ok || h.person == "" {
				continue
			}
			k.person, k.personRole = h.person, h.personRole
		}
		kept = append(kept, k)
	}
	return kept, nil
}

// OrganizationKQL gives KQL for organizations with the unit types. Empty
// gives DefaultUnitType.
func OrganizationKQL(unitTypes []string) string {
	codes := make([]string, len(unitTypes))
	for i, t := range unitTypes {
		codes[i] = strings.ToUpper(t)
	}
	switch len(codes) {
	case 0:
		return tenor.Eq("organisasjonsform.kode", DefaultUnitType)
	case 1:
		return tenor.Eq("organisasjonsform.kode", codes[0])
	default:
		return tenor.OneOf("organisasjonsform.kode", codes...)
	}
}

var organizationNumberRe = regexp.MustCompile(`^\d{9}$`)

// rollegruppe is a group in rollegrupper in a brreg document, e.g. DAGL or
// STYR.
type rollegruppe struct {
	Type struct {
		Kode string `json:"kode"`
	} `json:"type"`
	Roller []struct {
		// Type is the role, e.g. DAGL, or LEDE and MEDL in STYR.
		Type struct {
			Kode string `json:"kode"`
		} `json:"type"`
		Person struct {
			Foedselsnummer string `json:"foedselsnummer"`
		} `json:"person"`
		// Virksomhet is set when the role is held by an organization, e.g. a
		// revisor.
		Virksomhet struct {
			Organisasjonsnummer string `json:"organisasjonsnummer"`
		} `json:"virksomhet"`
		// Fratraadt is "J" or "N".
		Fratraadt string `json:"fratraadt"`
	} `json:"roller"`
}

// leader returns the fødselsnummer of the daglig leder (DAGL), or of the
// innehaver (INNH) if there is no daglig leder, and the code for the role.
// The unit types in leaderCodes have their own: the styreleder (LEDE) of a
// borettslag or eierseksjonssameie that has no daglig leder, the bostyrer
// (BOBE) of a konkursbo, and the bestyrende reder (BEST) of a partsrederi,
// or its daglig leder when the bestyrende reder is an organization.
func leader(unitType string, groups []rollegruppe) (personIdentifier, code string) {
	codes, ok := leaderCodes[unitType]
	if !ok {
		codes = defaultLeaderCodes
	}
	for _, code := range codes {
		if personIdentifier := personWithRole(groups, code); personIdentifier != "" {
			return personIdentifier, code
		}
	}
	return "", ""
}

// personWithRole returns the fødselsnummer of the first person with the role
// code, e.g. DAGL or MEDL. Resigned roles and roles without a fødselsnummer
// are skipped.
func personWithRole(groups []rollegruppe, code string) string {
	return personWithRoles(groups, []string{code})
}

// personWithRoles returns the fødselsnummer of the first person who has all
// the role codes, e.g. DAGL and LEDE. A role can have several holders, e.g.
// MEDL or SIGN, so every holder of the first code is tried, in order.
// Resigned roles and roles without a fødselsnummer are skipped.
func personWithRoles(groups []rollegruppe, codes []string) string {
	if len(codes) == 0 {
		return ""
	}
	// The codes each person has, and the holders of the first code.
	codesOf := map[string][]string{}
	var holders []string
	for _, g := range groups {
		for _, r := range g.Roller {
			personIdentifier := r.Person.Foedselsnummer
			if r.Fratraadt == "J" || !personIdentifierRe.MatchString(personIdentifier) {
				continue
			}
			codesOf[personIdentifier] = append(codesOf[personIdentifier], r.Type.Kode)
			if r.Type.Kode == codes[0] {
				holders = append(holders, personIdentifier)
			}
		}
	}
	for _, personIdentifier := range holders {
		hasAll := !slices.ContainsFunc(codes[1:], func(code string) bool {
			return !slices.Contains(codesOf[personIdentifier], code)
		})
		if hasAll {
			return personIdentifier
		}
	}
	return ""
}

// organizationWithRole returns the organization number of the first
// organization with the role code, e.g. BEDR.
func organizationWithRole(groups []rollegruppe, code string) string {
	for _, g := range groups {
		for _, r := range g.Roller {
			if r.Type.Kode == code && r.Fratraadt != "J" && organizationNumberRe.MatchString(r.Virksomhet.Organisasjonsnummer) {
				return r.Virksomhet.Organisasjonsnummer
			}
		}
	}
	return ""
}

// hasPersonOrHovedenhet reports whether the candidate has the person, or is
// an underenhet that can get it from the hovedenhet.
func (k organizationCandidate) hasPersonOrHovedenhet() bool {
	return k.person != "" || k.hovedenhet != ""
}

// fetchOrganizations fetches count unique candidates from brreg-er-fr that
// match kql and have a person who has all the personRoles, or a leader when
// there are none. Underenheter are included when they have a hovedenhet, and
// must get the person with withHovedenheter.
func fetchOrganizations(ctx context.Context, c *tenor.Client, kql string, personRoles []PersonRole, count int) ([]organizationCandidate, error) {
	// Not all the roles in PersonRoles have a search field in Tenor (e.g.
	// prokurist), and a search cannot say that one person has several roles,
	// so the person requirement is checked here.
	hasPerson := func(md tenor.Metadata) bool {
		k, ok := toOrganizationCandidate(md, personRoles)
		return ok && k.hasPersonOrHovedenhet()
	}
	documents, err := c.FetchManyFiltered(ctx, tenor.SourceBrreg, kql, count, hasPerson)
	if err != nil {
		return nil, err
	}
	candidates := make([]organizationCandidate, 0, len(documents))
	for _, md := range documents {
		if k, ok := toOrganizationCandidate(md, personRoles); ok {
			candidates = append(candidates, k)
		}
	}
	return candidates, nil
}

// fetchGivenOrganizations fetches the organizations with the organization
// numbers, in the same order. Those that do not exist in Tenor or lack the
// person are skipped. Underenheter must get the person with withHovedenheter.
func fetchGivenOrganizations(ctx context.Context, c *tenor.Client, organizationNumbers []string, personRoles []PersonRole) ([]organizationCandidate, error) {
	documents, err := fetchByOrganizationNumber(ctx, c, organizationNumbers)
	if err != nil {
		return nil, err
	}
	candidates := make([]organizationCandidate, 0, len(organizationNumbers))
	for _, organizationNumber := range organizationNumbers {
		md, ok := documents[organizationNumber]
		if !ok {
			continue
		}
		if k, ok := toOrganizationCandidate(md, personRoles); ok && k.hasPersonOrHovedenhet() {
			candidates = append(candidates, k)
		}
	}
	return candidates, nil
}

// toOrganizationCandidate turns a brreg document into a candidate, with the
// person who has all the personRoles, or the leader when there are none.
// personRole is their names, comma-separated. For underenheter it is the
// hovedenhet, from the role BEDR, AAFY or ADOS, or from underenhet.hovedenhet
// if the role is missing. Documents without a valid organization number are
// skipped.
func toOrganizationCandidate(md tenor.Metadata, personRoles []PersonRole) (organizationCandidate, bool) {
	var kildedata struct {
		Organisasjonsnummer string `json:"organisasjonsnummer"`
		Organisasjonsform   struct {
			Kode string `json:"kode"`
		} `json:"organisasjonsform"`
		Underenhet struct {
			Hovedenhet string `json:"hovedenhet"`
		} `json:"underenhet"`
		Rollegrupper []rollegruppe `json:"rollegrupper"`
	}
	validJSON := json.Unmarshal([]byte(md.Kildedata), &kildedata) == nil

	organizationNumber := md.ID
	if !organizationNumberRe.MatchString(organizationNumber) {
		organizationNumber = kildedata.Organisasjonsnummer
	}
	if !organizationNumberRe.MatchString(organizationNumber) {
		return organizationCandidate{}, false
	}

	unitType := kildedata.Organisasjonsform.Kode
	k := organizationCandidate{organizationIdentifier: organizationNumber}
	if slices.Contains(underenhetUnitTypes, unitType) {
		k.hovedenhet = organizationWithRole(kildedata.Rollegrupper, unitType)
		if k.hovedenhet == "" && organizationNumberRe.MatchString(kildedata.Underenhet.Hovedenhet) {
			k.hovedenhet = kildedata.Underenhet.Hovedenhet
		}
	} else if len(personRoles) > 0 {
		k.person = personWithRoles(kildedata.Rollegrupper, personRoleCodes(personRoles))
		k.personRole = joinPersonRoles(personRoles)
	} else if personIdentifier, code := leader(kildedata.Organisasjonsform.Kode, kildedata.Rollegrupper); personIdentifier != "" {
		k.person, k.personRole = personIdentifier, personRoleByCode(code).Name
	}
	if validJSON {
		k.kildedata = json.RawMessage(md.Kildedata)
	}
	return k, true
}
