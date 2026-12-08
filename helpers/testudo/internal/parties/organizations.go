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

// UnitTypeNames are the names of the unit types in UnitTypes, from
// Enhetsregisteret's list of organisasjonsformer
// (https://data.brreg.no/enhetsregisteret/api/organisasjonsformer). IS,
// NOKUS, REV, UTLANS and VIFE are not in that list, so theirs are the
// descriptions in Access Management (EntityVariantConstants.cs in
// altinn-auth).
var UnitTypeNames = map[string]string{
	"ADOS":   "Administrativ enhet - offentlig sektor",
	"ANNA":   "Annen juridisk person",
	"ANS":    "Ansvarlig selskap med solidarisk ansvar",
	"AS":     "Aksjeselskap",
	"ASA":    "Allmennaksjeselskap",
	"BA":     "Selskap med begrenset ansvar",
	"BBL":    "Boligbyggelag",
	"BO":     "Andre bo",
	"BRL":    "Borettslag",
	"DA":     "Ansvarlig selskap med delt ansvar",
	"ENK":    "Enkeltpersonforetak",
	"ESEK":   "Eierseksjonssameie",
	"FKF":    "Fylkeskommunalt foretak",
	"FLI":    "Forening/lag/innretning",
	"FYLK":   "Fylkeskommune",
	"GFS":    "Gjensidig forsikringsselskap",
	"IKJP":   "Andre ikke-juridiske personer",
	"IKS":    "Interkommunalt selskap",
	"IS":     "Et samarbeidsarrangement der en eller flere aktører driver næringsvirksomhet for felles regning og risiko",
	"KBO":    "Konkursbo",
	"KF":     "Kommunalt foretak",
	"KIRK":   "Den norske kirke",
	"KOMM":   "Kommune",
	"KS":     "Kommandittselskap",
	"KTRF":   "Kontorfellesskap",
	"NOKUS":  "Norskkontrollert utenlandsk selskap",
	"NUF":    "Norskregistrert utenlandsk foretak",
	"OPMV":   "Særskilt oppdelt enhet, jf. mval. § 2-2",
	"ORGL":   "Organisasjonsledd",
	"PERS":   "Andre enkeltpersoner som registreres i tilknyttet register",
	"PK":     "Pensjonskasse",
	"PRE":    "Partrederi",
	"REV":    "Enkeltpersoner som registreres i Revisorregisteret",
	"SA":     "Samvirkeforetak",
	"SAM":    "Tingsrettslig sameie",
	"SE":     "Europeisk selskap",
	"SF":     "Statsforetak",
	"SPA":    "Sparebank",
	"STAT":   "Staten",
	"STI":    "Stiftelse",
	"SÆR":    "Annet foretak iflg. særskilt lov",
	"TVAM":   "Tvangsregistrert for MVA",
	"UTLA":   "Utenlandsk enhet",
	"UTLANS": "Utenlandsk ansvarlig selskap",
	"VIFE":   "Virksomhet drevet i fellesskap, jf mval § 12, 4.le",
	"VPFO":   "Verdipapirfond",
}

// DefaultUnitType is the unit type fetched when none is chosen, and no person
// role either.
const DefaultUnitType = "AS"

// UnitTypesWithPersonRoles gives the unit types in UnitTypes where
// PersonRolesByUnitType has all the person roles, in the order of UnitTypes.
// They are searched for person roles when no unit type is chosen. ADOS is left
// out, since a person holds the roles in the hovedenhet, not in the ADOS unit.
func UnitTypesWithPersonRoles(personRoles []string) []string {
	var unitTypes []string
	for _, unitType := range UnitTypes {
		if IsUnderenhetUnitType(unitType) {
			continue
		}
		roles := PersonRolesByUnitType[unitType]
		if !slices.ContainsFunc(personRoles, func(name string) bool { return !slices.Contains(roles, name) }) {
			unitTypes = append(unitTypes, unitType)
		}
	}
	return unitTypes
}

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
	// OrganizationRole is the role in Enhetsregisteret the organization holds
	// in RoleIn, when it was fetched with an organization role.
	OrganizationRole string `json:"organizationRole,omitempty"`
	// Kildedata is the whole brreg document from Tenor.
	Kildedata json.RawMessage `json:"kildedata,omitempty"`
	// Party is the organization in Register. In JSON its fields are at the
	// same level as organizationRole and kildedata.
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
	// RoleIn is the enhet in Register the organization holds OrganizationRole
	// in, i.e. an enhet where the role is registered with the organization as
	// rolleinnehaver.
	RoleIn *register.Party `json:"roleIn,omitempty"`
	// RoleInPersonRole is the role RoleInPerson has in RoleIn, e.g.
	// daglig-leder.
	RoleInPersonRole string `json:"roleInPersonRole,omitempty"`
	// RoleInPerson is the leader of RoleIn in Register, or nil when RoleIn
	// has none, or the leader does not exist in Register.
	RoleInPerson *register.Party `json:"roleInPerson,omitempty"`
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
	hovedenhet       string
	organizationRole string
	// roleIn is the organization number of the enhet the organization holds
	// organizationRole in, and roleInPerson the fødselsnummer of its leader,
	// with roleInPersonRole.
	roleIn           string
	roleInPerson     string
	roleInPersonRole string
	kildedata        json.RawMessage
}

// OrganizationQuery is which organizations FindOrganizations fetches. Only
// one of UnitTypes, OrganizationNumbers and OrganizationRole can be used.
type OrganizationQuery struct {
	// Count is how many organizations are fetched. With OrganizationNumbers
	// it is the number of organization numbers.
	Count int
	// UnitTypes are the unit types in UnitTypes, e.g. AS or ENK. Empty gives
	// the unit types that have all the PersonRoles (UnitTypesWithPersonRoles),
	// or DefaultUnitType without PersonRoles.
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
	// OrganizationRole is the name of a role in OrganizationRoles. Then
	// organizations that hold the role in another enhet are fetched.
	OrganizationRole string
	// PersonRoles are names of roles in PersonRoles. Then only organizations
	// where one person has all of them are fetched, and Person is that
	// person. Empty gives the leader.
	PersonRoles []string
	// ExactPersonRoles requires that the person has no other roles in the
	// organization than PersonRoles, which must not be empty.
	ExactPersonRoles bool
	// Env is the environment in Register.
	Env string
}

// personRoleFilter is who the person in an organization is: one who has all
// the roles, and with exact no others. Without roles it is the leader.
type personRoleFilter struct {
	roles []PersonRole
	exact bool
}

// FindOrganizations fetches q.Count organizations with a person who has all
// the roles in q.PersonRoles (with q.ExactPersonRoles, and no others), or
// with a leader. Without unit types, organizations of every unit type that has
// the person roles are searched, or of DefaultUnitType without person roles.
// Both the organization and the person exist in Register for q.Env. For
// underenheter the person is from the hovedenhet, which must also exist in
// Register, as must the enhet a rolleinnehaver holds its role in. Others are
// replaced with new ones from Tenor, in up to maxRegisterRounds rounds, and
// how many were replaced is written to log. All the parties in a round are
// looked up in the same call.
func FindOrganizations(ctx context.Context, c *tenor.Client, reg *register.Client, q OrganizationQuery, log io.Writer) ([]Organization, error) {
	if len(q.OrganizationNumbers) > 0 {
		q.Count = len(q.OrganizationNumbers)
	}
	if q.Count < 1 || q.Count > MaxCount {
		return nil, fmt.Errorf("%w: count must be between 1 and %d, got %d", errs.Invalid, MaxCount, q.Count)
	}
	if q.ExactPersonRoles && len(q.PersonRoles) == 0 {
		return nil, fmt.Errorf("%w: exact person roles need at least one person role", errs.Invalid)
	}
	personRoles := personRoleFilter{roles: make([]PersonRole, len(q.PersonRoles)), exact: q.ExactPersonRoles}
	for i, name := range q.PersonRoles {
		var err error
		if personRoles.roles[i], err = FindPersonRole(name); err != nil {
			return nil, err
		}
	}
	if q.UnitTypesFromPersonRoles() && len(q.unitTypes()) == 0 {
		return nil, fmt.Errorf("%w: no unit type has all of %s in PersonRolesByUnitType, so choose the unit types", errs.Invalid, strings.Join(q.PersonRoles, ", "))
	}

	seen := map[string]bool{}
	organizations := make([]Organization, 0, q.Count)
	notInRegister := 0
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
			ids = append(ids, k.organizationIdentifier, k.person)
			if k.hovedenhet != "" {
				ids = append(ids, k.hovedenhet)
			}
			if k.roleIn != "" {
				ids = append(ids, k.roleIn)
			}
			if k.roleInPerson != "" {
				ids = append(ids, k.roleInPerson)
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
				} else {
					found = false
				}
			}
			var roleIn *register.Party
			if k.roleIn != "" {
				if cl, ok := partyByID[k.roleIn]; ok {
					roleIn = &cl
				} else {
					found = false
				}
			}
			// The leader of roleIn is optional: a CSV row that asks for it is
			// left out when it is missing.
			var roleInPerson *register.Party
			roleInPersonRole := ""
			if cp, ok := partyByID[k.roleInPerson]; ok && k.roleInPerson != "" {
				roleInPerson, roleInPersonRole = &cp, k.roleInPersonRole
			}
			if !found || !personFound {
				notInRegister++
				continue
			}
			organizations = append(organizations, Organization{
				OrganizationRole: k.organizationRole,
				Kildedata:        k.kildedata,
				Party:            party,
				PersonRole:       k.personRole,
				Person:           person,
				Hovedenhet:       hovedenhet,
				RoleIn:           roleIn,
				RoleInPersonRole: roleInPersonRole,
				RoleInPerson:     roleInPerson,
			})
			if len(organizations) == q.Count {
				break
			}
		}
	}
	if notInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d organizations from Tenor, or their person, hovedenhet or roleIn, do not exist and were replaced.\n", q.Env, notInRegister)
	}
	return organizations, nil
}

// fetchForQuery fetches count organizations from Tenor according to q: given
// organizations, holders of the role, or organizations with the
// unit types. Only organizations with a person who has all the personRoles,
// or with a leader when there are none, are kept. Nothing has been looked up
// in Register yet.
func fetchForQuery(ctx context.Context, c *tenor.Client, q OrganizationQuery, personRoles personRoleFilter, count int) ([]organizationCandidate, error) {
	switch {
	case len(q.OrganizationNumbers) > 0:
		candidates, err := fetchGivenOrganizations(ctx, c, q.OrganizationNumbers, personRoles)
		if err != nil {
			return nil, err
		}
		return withHovedenheter(ctx, c, candidates, personRoles)
	case q.OrganizationRole != "":
		role, err := FindOrganizationRole(q.OrganizationRole)
		if err != nil {
			return nil, err
		}
		return fetchOrganizationRoleHolders(ctx, c, role, personRoles, count)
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
// q.UnitTypes, or without them the unit types that have all of q.PersonRoles,
// or for the hovedenheter when q.Subunits is set. With q.MinSubunits, or
// q.Subunits, they must have at least that many underenheter.
func (q OrganizationQuery) KQL() string {
	if !q.Subunits && q.MinSubunits <= 0 {
		return OrganizationKQL(q.unitTypes())
	}
	atLeast := strconv.Itoa(max(1, q.MinSubunits))
	return tenor.And(OrganizationKQL(q.unitTypes()), tenor.Compare("antallUnderenheter", tenor.GreaterOrEqual, atLeast))
}

// UnitTypesFromPersonRoles reports whether q searches the unit types that
// have all of q.PersonRoles: it has person roles, and no unit types,
// organization numbers or organization role.
func (q OrganizationQuery) UnitTypesFromPersonRoles() bool {
	return len(q.PersonRoles) > 0 && len(q.UnitTypes) == 0 && len(q.OrganizationNumbers) == 0 && q.OrganizationRole == ""
}

// unitTypes are the unit types searched: q.UnitTypes, or the unit types that
// have all of q.PersonRoles. Empty means DefaultUnitType.
func (q OrganizationQuery) unitTypes() []string {
	if q.UnitTypesFromPersonRoles() {
		return UnitTypesWithPersonRoles(q.PersonRoles)
	}
	return q.UnitTypes
}

// underenheterPerSearch is how many hovedenheter the underenheter are fetched
// for in one search with erUnderenhet.hovedenhet:(a or b ...). A hovedenhet
// can have many underenheter, and a search gives at most tenor.MaxPerPage.
const underenheterPerSearch = 20

// fetchUnderenheter fetches count underenheter (BEDR and AAFY), one per
// hovedenhet. The hovedenheter match kql, which must require underenheter,
// and have a person who has all the personRoles, or a leader, whom the
// underenhet gets.
func fetchUnderenheter(ctx context.Context, c *tenor.Client, kql string, personRoles personRoleFilter, count int) ([]organizationCandidate, error) {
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
			u, ok := toOrganizationCandidate(md, personRoleFilter{})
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
func withHovedenheter(ctx context.Context, c *tenor.Client, candidates []organizationCandidate, personRoles personRoleFilter) ([]organizationCandidate, error) {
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
	return personWithRoles(groups, []string{code}, false)
}

// personWithRoles returns the fødselsnummer of the first person who has all
// the role codes, e.g. DAGL and LEDE, and with exact no other roles in the
// organization. A role can have several holders, e.g. MEDL or SIGN, so every
// holder of the first code is tried, in order. Resigned roles and roles
// without a fødselsnummer are skipped, and do not count as other roles.
func personWithRoles(groups []rollegruppe, codes []string, exact bool) string {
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
		// Any role, also one that is not in PersonRoles, is one too many.
		hasOther := slices.ContainsFunc(codesOf[personIdentifier], func(code string) bool {
			return !slices.Contains(codes, code)
		})
		if hasAll && !(exact && hasOther) {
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
func fetchOrganizations(ctx context.Context, c *tenor.Client, kql string, personRoles personRoleFilter, count int) ([]organizationCandidate, error) {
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
func fetchGivenOrganizations(ctx context.Context, c *tenor.Client, organizationNumbers []string, personRoles personRoleFilter) ([]organizationCandidate, error) {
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
func toOrganizationCandidate(md tenor.Metadata, personRoles personRoleFilter) (organizationCandidate, bool) {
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
	} else if len(personRoles.roles) > 0 {
		k.person = personWithRoles(kildedata.Rollegrupper, personRoleCodes(personRoles.roles), personRoles.exact)
		k.personRole = joinPersonRoles(personRoles.roles)
	} else if personIdentifier, code := leader(kildedata.Organisasjonsform.Kode, kildedata.Rollegrupper); personIdentifier != "" {
		k.person, k.personRole = personIdentifier, personRoleByCode(code).Name
	}
	if validJSON {
		k.kildedata = json.RawMessage(md.Kildedata)
	}
	return k, true
}
