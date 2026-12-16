// Package parties finds test persons and organizations. The candidates are
// fetched from Tenor, and only those that exist in Register for the
// environment are kept, with the party from there (like
// lib/registerEnrichment.ts in the frontend).
//
// The names are Tenor's and Register's. A person is its document in
// Folkeregisteret (freg) and an organization its document in
// Enhetsregisteret (brreg), as Tenor has them, with the party in Register
// under party. How they are related, e.g. the daglig leder of an
// organization or the verge of a person, is a role assigned from one party to
// another, as Register has it: externalRoles, with role, from and to, where
// from and to are persons and organizations of the same kind.
package parties

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/freg"
)

// registerFields are the fields fetched from Register.
var registerFields = []register.Field{register.FieldParty, register.FieldPerson, register.FieldOrg, register.FieldUser}

// maxRegisterRounds is how many times new candidates are fetched from Tenor
// when some do not exist in Register.
const maxRegisterRounds = 5

// MaxCount is the most persons or organizations one search can ask for. The
// count comes from a flag or a query parameter, so without a limit one request
// to testudo serve could make it ask Tenor and Register for millions, and
// allocate room for them.
const MaxCount = 1000

// Person is a person in freg with the party in Register.
//
// @Description	A person: the document in Folkeregisteret from Tenor, under Tenor's names; the party in Register under party; and with verge the roles from another person in externalRoles, as Register has them.
type Person struct {
	// Folkeregisterperson is the freg document from Tenor, or nil when
	// testudo has not fetched it, as for the person in an organization.
	*freg.Folkeregisterperson
	// Party is the person in Register, or nil when the person does not exist
	// there for the environment, which only a role holder in FindErRoles can.
	Party *register.Person `json:"party,omitempty"`
	// ExternalRoles are the roles assigned to the person that testudo found
	// it by: a verge's roles from the ward.
	ExternalRoles []ExternalRoleAssignment `json:"externalRoles,omitzero"`
} // @name Person

// Organization is an organization in brreg with the party in Register.
//
// @Description	An organization: the document in Enhetsregisteret from Tenor, under Tenor's names; the party in Register under party; and the roles testudo found it by in externalRoles, as Register has them.
type Organization struct {
	// Enhet is the brreg document from Tenor, or nil when Tenor does not have
	// the organization, which only a role holder in FindErRoles can lack.
	*brreg.Enhet
	// Rollegrupper are the rollegrupper in Enhet, which they replace in JSON,
	// with what testudo adds to each role. Their order is Tenor's, which can
	// split a group in several, e.g. one per daglig leder.
	Rollegrupper []Rollegruppe `json:"rollegrupper,omitzero"`
	// Party is the organization in Register, or nil when it does not exist
	// there for the environment, which only FindErRoles allows.
	Party *register.Organization `json:"party,omitempty"`
	// ExternalRoles are the roles from or to the organization that testudo
	// found it by, in this order: the roles assigned to one person (the
	// leader, or the person with all the chosen roles), or for an underenhet
	// the role to its hovedenhet, which has the person; then the role the
	// organization holds in another enhet, assigned from that enhet.
	ExternalRoles []ExternalRoleAssignment `json:"externalRoles,omitzero"`
} // @name Organization

// Entity is a party at the other end of an ExternalRoleAssignment: a *Person
// or an *Organization.
type Entity interface {
	entity()
}

func (*Person) entity()       {}
func (*Organization) entity() {}

// ExternalRoleAssignment is a role assigned from one party to another, as
// Register has it (ExternalRoleAssignment in Altinn.Register.Contracts). It is
// on one of the two parties, so it has only the other: To when the role is
// assigned from the party it is on, e.g. daglig-leder from an organization
// to a person, and From when it is assigned to the party it is on, e.g.
// revisor from the enhet the role is registered in to the revisor.
//
// @Description	A role from one party to another, as Register has it. It is on one of the two parties, and has the other: in to when the role is from the party it is on, and in from when it is to it.
type ExternalRoleAssignment struct {
	Role register.ExternalRoleRef `json:"role"`
	From Entity                   `json:"from,omitempty" oneOf:"parties.Person,parties.Organization"`
	To   Entity                   `json:"to,omitempty" oneOf:"parties.Person,parties.Organization"`
} // @name ExternalRoleAssignment

// ccrRolesTo gives the roles in Enhetsregisteret with the identifiers,
// assigned to the same party.
func ccrRolesTo(identifiers []string, to Entity) []ExternalRoleAssignment {
	roles := make([]ExternalRoleAssignment, len(identifiers))
	for i, identifier := range identifiers {
		roles[i] = ExternalRoleAssignment{Role: register.NewExternalRoleRef(register.ExternalRoleSourceCCR, identifier), To: to}
	}
	return roles
}

// mainUnitRoles are the roles in Register that an underenhet has to its
// hovedenhet, by the role code in brreg, which is also the underenhet's unit
// type. Access Management treats ADOS as an underenhet too.
var mainUnitRoles = map[string]string{
	"BEDR": "hovedenhet",
	"AAFY": "ikke-naeringsdrivende-hovedenhet",
	"ADOS": "administrativ-enhet-offentlig-sektor",
}

// registerRole gives the role in Register for a role code in brreg, or nil
// when testudo does not know it.
func registerRole(code string) *register.ExternalRoleRef {
	identifier := mainUnitRoles[code]
	if i := slices.IndexFunc(PersonRoles, func(p PersonRole) bool { return p.Code == code }); i >= 0 {
		identifier = PersonRoles[i].Name
	} else if i := slices.IndexFunc(OrganizationRoles, func(r OrganizationRole) bool { return r.Code == code }); i >= 0 {
		identifier = OrganizationRoles[i].Name
	}
	if identifier == "" || code == "" {
		return nil
	}
	role := register.NewExternalRoleRef(register.ExternalRoleSourceCCR, identifier)
	return &role
}

// Rollegruppe is a group of roles in brreg, e.g. STYR, with its roles.
type Rollegruppe struct {
	Fritekst []brreg.Fritekst `json:"fritekst"`
	Roller   []Rolle          `json:"roller"`
	Type     brreg.Kode       `json:"type"`
} // @name Rollegruppe

// Rolle is a role in brreg, e.g. LEDE, with what testudo adds: the role in
// Register, and the holder's document and party in person or virksomhet,
// which FindErRoles fills in.
type Rolle struct {
	brreg.Rolle
	// Role is the role in Register for the role's code, e.g. styreleder for
	// LEDE, or nil when testudo does not know it or for a rule, e.g. that
	// the board signs jointly.
	Role *register.ExternalRoleRef `json:"role,omitempty"`
	// Person and Virksomhet replace those in brreg.Rolle, with the holder.
	Person     RollePerson     `json:"person"`
	Virksomhet RolleVirksomhet `json:"virksomhet"`
} // @name Rolle

// RollePerson is the person who holds a role, as in brreg, with the person's
// document and party when testudo has them.
type RollePerson struct {
	brreg.RollePerson
	*Person
} // @name RollePerson

// RolleVirksomhet is the organization that holds a role, as in brreg, with its
// document and party when testudo has them. The organisasjonsnummer in brreg
// is the shallower field, so it is the one in JSON; the document has the same.
type RolleVirksomhet struct {
	brreg.RolleVirksomhet
	*Organization
} // @name RolleVirksomhet

// newOrganization gives the organization with the brreg document doc, which
// may be nil, and its rollegrupper with the roles in Register.
func newOrganization(doc *brreg.Enhet) Organization {
	o := Organization{Enhet: doc}
	if doc == nil || doc.Rollegrupper == nil {
		return o
	}
	o.Rollegrupper = make([]Rollegruppe, len(doc.Rollegrupper))
	for i, g := range doc.Rollegrupper {
		group := Rollegruppe{Fritekst: g.Fritekst, Type: g.Type}
		if g.Roller != nil {
			group.Roller = make([]Rolle, len(g.Roller))
		}
		for j, r := range g.Roller {
			group.Roller[j] = Rolle{
				Rolle:      r,
				Role:       registerRole(r.Type.Kode),
				Person:     RollePerson{RollePerson: r.Person},
				Virksomhet: RolleVirksomhet{RolleVirksomhet: r.Virksomhet},
			}
		}
		o.Rollegrupper[i] = group
	}
	return o
}

// decodeKildedata decodes a document from Tenor. A value of another type than
// the field has, which the samples behind the types never had, leaves out that
// field rather than the document. nil means kildedata is not a JSON object.
func decodeKildedata[T any](kildedata string) *T {
	if !strings.HasPrefix(strings.TrimSpace(kildedata), "{") {
		return nil
	}
	var doc T
	err := json.Unmarshal([]byte(kildedata), &doc)
	var typeErr *json.UnmarshalTypeError
	if err != nil && !errors.As(err, &typeErr) {
		return nil
	}
	return &doc
}

// RoleIdentifiers are the identifiers of the roles in Register that testudo
// knows, sorted: the roles in Enhetsregisteret in PersonRoles,
// OrganizationRoles and mainUnitRoles, and the verges' roles in VergeRoles.
func RoleIdentifiers() []string {
	var identifiers []string
	for _, r := range PersonRoles {
		identifiers = append(identifiers, r.Name)
	}
	for _, r := range OrganizationRoles {
		identifiers = append(identifiers, r.Name)
	}
	for _, identifier := range mainUnitRoles {
		identifiers = append(identifiers, identifier)
	}
	for _, r := range VergeRoles {
		identifiers = append(identifiers, r.Name)
	}
	slices.Sort(identifiers)
	return slices.Compact(identifiers)
}
