package finder

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// OrganizationsOptions are the flags of testudo find organizations.
type OrganizationsOptions struct {
	Count      int
	JSONOutput bool
	Env        string
	// UnitTypes are the unit types (organisasjonsform), e.g. AS or ENK. Empty
	// means the unit types that have all the PersonRoles, or AS without them.
	UnitTypes []string
	// Subunits fetches underenheter of organizations with the unit types.
	Subunits bool
	// MinSubunits is the minimum number of underenheter the organizations, or
	// the hovedenheter with --subunits, must have. 0 means no requirement.
	MinSubunits int
	// OrganizationNumbers are specific organizations to fetch.
	OrganizationNumbers []string
	// OrganizationRole is a role in Enhetsregisteret the organizations hold in
	// another enhet, e.g. revisor.
	OrganizationRole string
	// PersonRoles are the roles one person has in the organization, e.g.
	// styreleder, or daglig-leder and styreleder. Empty means the leader.
	PersonRoles []string
	// ExactPersonRoles requires that the person has no other roles in the
	// organization than PersonRoles.
	ExactPersonRoles bool
	Output           output.Options
}

// DefaultOrganizationColumns are the CSV columns without --columns.
var DefaultOrganizationColumns = []string{"organisasjonsnummer", "navn", "party.partyId", "party.partyUuid"}

// OrganizationColumns are the columns an organization can be printed with in
// CSV. A column is the path to its value in the JSON (--format json): the
// organization's own columns are from its document in Enhetsregisteret, with
// Tenor's names, and party is the organization in Register. externalRoles
// are the roles testudo found the organization by, as Register has them:
// those to the person (the leader, or the person with the roles in --role),
// or for an underenhet the role to its hovedenhet, which has the roles to the
// person; and with --rolleinnehaver the role from the enhet it is registered
// in, which has the role to its leader. A person only has its party in
// Register. Pick a role with its identifier in brackets, e.g.
// externalRoles[revisor].from.organisasjonsnummer; without one, the column
// has the values of all the roles, comma-separated when they differ.
var OrganizationColumns = []string{
	"organisasjonsnummer",
	"navn",
	"organisasjonsform.kode",
	"party.partyId",
	"party.partyUuid",
	"externalRoles.role.identifier",
	"externalRoles.to.party.personIdentifier",
	"externalRoles.to.party.user.userId",
	"externalRoles.to.party.partyId",
	"externalRoles.to.party.partyUuid",
	"externalRoles.to.party.lastName",
	"externalRoles.to.organisasjonsnummer",
	"externalRoles.to.navn",
	"externalRoles.to.organisasjonsform.kode",
	"externalRoles.to.externalRoles.role.identifier",
	"externalRoles.to.externalRoles.to.party.personIdentifier",
	"externalRoles.to.externalRoles.to.party.user.userId",
	"externalRoles.to.externalRoles.to.party.partyId",
	"externalRoles.to.externalRoles.to.party.partyUuid",
	"externalRoles.to.externalRoles.to.party.lastName",
	"externalRoles.from.organisasjonsnummer",
	"externalRoles.from.navn",
	"externalRoles.from.organisasjonsform.kode",
	"externalRoles.from.party.partyId",
	"externalRoles.from.party.partyUuid",
	"externalRoles.from.externalRoles.role.identifier",
	"externalRoles.from.externalRoles.to.party.personIdentifier",
	"externalRoles.from.externalRoles.to.party.user.userId",
	"externalRoles.from.externalRoles.to.party.partyId",
	"externalRoles.from.externalRoles.to.party.partyUuid",
}

// personOf is the person an organization was fetched with: the one its roles
// are assigned to, or for an underenhet the one with the roles in its
// hovedenhet. nil means none.
func personOf(o *parties.Organization) *parties.Person {
	for _, r := range o.ExternalRoles {
		switch to := r.To.(type) {
		case *parties.Person:
			return to
		case *parties.Organization:
			if p := personOf(to); p != nil {
				return p
			}
		}
	}
	return nil
}

// hovedenhetOf is the hovedenhet of an underenhet, or nil for other
// organizations.
func hovedenhetOf(o *parties.Organization) *parties.Organization {
	for _, r := range o.ExternalRoles {
		if to, ok := r.To.(*parties.Organization); ok {
			return to
		}
	}
	return nil
}

// roleFromOf is the role an organization fetched with --rolleinnehaver holds
// in another enhet, e.g. revisor, or empty text for other organizations.
func roleFromOf(o *parties.Organization) string {
	for _, r := range o.ExternalRoles {
		if r.From != nil {
			return r.Role.Identifier
		}
	}
	return ""
}

// Validate checks the flags before anything is fetched. countSet is whether
// --count was given.
func (o *OrganizationsOptions) Validate(countSet bool) error {
	for _, t := range o.UnitTypes {
		if _, err := parties.FindUnitType(t); err != nil {
			return fmt.Errorf("%w: unknown --unit-type %q, use one of %s", errs.Invalid, t, strings.Join(parties.UnitTypes, ", "))
		}
	}
	for _, n := range o.OrganizationNumbers {
		if !parties.ValidOrganizationNumber(n) {
			return fmt.Errorf("%w: --organisasjonsnummer %q is not an organization number (9 digits)", errs.Invalid, n)
		}
	}
	if o.OrganizationRole != "" {
		if _, err := parties.FindOrganizationRole(o.OrganizationRole); err != nil {
			return fmt.Errorf("%w: unknown --rolleinnehaver %q, use one of %s", errs.Invalid, o.OrganizationRole, parties.OrganizationRoleNames())
		}
	}
	for i, name := range o.PersonRoles {
		if name == "" {
			return fmt.Errorf("%w: --role has an empty role in the list", errs.Invalid)
		}
		if _, err := parties.FindPersonRole(name); err != nil {
			return fmt.Errorf("%w: unknown --role %q, use one of %s", errs.Invalid, name, parties.PersonRoleNames())
		}
		if slices.Contains(o.PersonRoles[:i], name) {
			return fmt.Errorf("%w: --role has %q more than once", errs.Invalid, name)
		}
	}
	if o.ExactPersonRoles && len(o.PersonRoles) == 0 {
		return fmt.Errorf("%w: --exact-roles needs --role", errs.Invalid)
	}

	// --unit-type, --organisasjonsnummer and --rolleinnehaver each select the
	// organizations in their own way.
	var selected []string
	for flag, set := range map[string]bool{"--unit-type": len(o.UnitTypes) > 0, "--organisasjonsnummer": len(o.OrganizationNumbers) > 0, "--rolleinnehaver": o.OrganizationRole != ""} {
		if set {
			selected = append(selected, flag)
		}
	}
	if len(selected) > 1 {
		slices.Sort(selected)
		return fmt.Errorf("%w: %s cannot be used together", errs.Invalid, strings.Join(selected, " and "))
	}
	// Without --unit-type, --role searches the unit types that have
	// all the roles, so there must be one.
	if o.query().UnitTypesFromPersonRoles() && len(parties.UnitTypesWithPersonRoles(o.PersonRoles)) == 0 {
		return fmt.Errorf("%w: no unit type has all of --role %s in testudo's sample of Tenor, so choose unit types with --unit-type", errs.Invalid, strings.Join(o.PersonRoles, ","))
	}
	// --subunits selects the unit type of the hovedenheter, so it only works
	// with --unit-type.
	if o.Subunits && (len(o.OrganizationNumbers) > 0 || o.OrganizationRole != "") {
		return fmt.Errorf("%w: --subunits cannot be used with --organisasjonsnummer or --rolleinnehaver", errs.Invalid)
	}
	// ADOS units are underenheter themselves, and come with their hovedenhet
	// without --subunits.
	if o.Subunits && slices.ContainsFunc(o.UnitTypes, parties.IsUnderenhetUnitType) {
		return fmt.Errorf("%w: --subunits cannot be used with --unit-type ADOS, which already fetches underenheter", errs.Invalid)
	}
	if o.MinSubunits < 0 {
		return fmt.Errorf("%w: --min-subunits cannot be negative", errs.Invalid)
	}
	if o.MinSubunits > 0 && (len(o.OrganizationNumbers) > 0 || o.OrganizationRole != "") {
		return fmt.Errorf("%w: --min-subunits cannot be used with --organisasjonsnummer or --rolleinnehaver", errs.Invalid)
	}

	if len(o.OrganizationNumbers) > 0 {
		if countSet {
			return fmt.Errorf("%w: --count cannot be used with --organisasjonsnummer, which fetches one of each", errs.Invalid)
		}
		return nil
	}
	if o.Count < 1 {
		return fmt.Errorf("%w: --count must be at least 1", errs.Invalid)
	}
	return nil
}

// wantedCount is how many organizations to fetch: one per --organisasjonsnummer, otherwise
// --count.
func (o *OrganizationsOptions) wantedCount() int {
	if len(o.OrganizationNumbers) > 0 {
		return len(o.OrganizationNumbers)
	}
	return o.Count
}

// query is what to fetch.
func (o *OrganizationsOptions) query() parties.OrganizationQuery {
	return parties.OrganizationQuery{
		Count:               o.wantedCount(),
		UnitTypes:           o.UnitTypes,
		Subunits:            o.Subunits,
		MinSubunits:         o.MinSubunits,
		OrganizationNumbers: o.OrganizationNumbers,
		OrganizationRole:    o.OrganizationRole,
		PersonRoles:         o.PersonRoles,
		ExactPersonRoles:    o.ExactPersonRoles,
		Env:                 o.Env,
	}
}

// RunOrganizations writes the organizations to out and messages to log:
// organization number, name and the person per line, or JSON with --json. Each
// organization and person gets the party from Register (reg). With --format
// csv the selected columns are written.
func RunOrganizations(ctx context.Context, c *tenor.Client, reg *register.Client, out, log io.Writer, opts *OrganizationsOptions) error {
	if reg == nil {
		return fmt.Errorf("%w: missing Register client", errs.Invalid)
	}
	format := opts.Output.EffectiveFormat(opts.JSONOutput)
	var columns []output.Column
	if format == output.FormatCSV {
		var err error
		if columns, err = output.SelectColumns(OrganizationColumns, opts.Output.Columns, DefaultOrganizationColumns); err != nil {
			return err
		}
	}

	q := opts.query()
	count := q.Count
	person := "the leader"
	switch n := len(opts.PersonRoles); {
	case n == 1 && opts.ExactPersonRoles:
		person = "a person who is only " + opts.PersonRoles[0]
	case n == 1:
		person = opts.PersonRoles[0]
	case n > 1 && opts.ExactPersonRoles:
		person = "one person who is only " + strings.Join(opts.PersonRoles[:n-1], ", ") + " and " + opts.PersonRoles[n-1]
	case n > 1:
		person = "one person who is " + strings.Join(opts.PersonRoles[:n-1], ", ") + " and " + opts.PersonRoles[n-1]
	}
	switch {
	case len(opts.OrganizationNumbers) > 0:
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor: %s\n", count, person, strings.Join(opts.OrganizationNumbers, ", "))
	case opts.OrganizationRole != "":
		role, err := parties.FindOrganizationRole(opts.OrganizationRole)
		if err != nil {
			return err
		}
		fmt.Fprintf(log, "Fetching %d %s organizations with %s from Tenor via the enheter the role is in (%s)\n", count, role.Name, person, role.RoleInKQL())
	case opts.Subunits:
		fmt.Fprintf(log, "Fetching %d underenheter from Tenor, one per hovedenhet, with %s and KQL: %s\n", count, person, q.KQL())
	case q.UnitTypesFromPersonRoles():
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor, of the unit types that have %s, with KQL: %s\n", count, person, rolesWord(len(opts.PersonRoles)), q.KQL())
	default:
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor with KQL: %s\n", count, person, q.KQL())
	}

	organizations, err := parties.FindOrganizations(ctx, c, reg, q, log)
	if err != nil {
		return err
	}
	if len(organizations) == 0 {
		return fmt.Errorf("%w: no matches that exist in Register for %s", errs.NotFound, opts.Env)
	}
	if len(organizations) < count {
		fmt.Fprintf(log, "Warning: found only %d of %d requested organizations.\n", len(organizations), count)
	}

	switch format {
	case output.FormatCSV:
		skipped, err := output.WriteCSV(out, organizations, columns)
		if skipped > 0 {
			fmt.Fprintf(log, "Skipped %d rows with missing values (e.g. a person without a user, externalRoles.to.externalRoles columns for an organization that is not an underenhet, or externalRoles.from columns without --rolleinnehaver).\n", skipped)
		}
		if err != nil {
			return err
		}
	case output.FormatJSON:
		if err := output.WriteJSON(out, organizations); err != nil {
			return err
		}
	default:
		writeOrganizationsText(out, organizations)
	}
	fmt.Fprintf(log, "-> %d organizations\n", len(organizations))
	return nil
}

// rolesWord is "the role" or "the roles", for n roles.
func rolesWord(n int) string {
	if n == 1 {
		return "the role"
	}
	return "the roles"
}

// writeOrganizationsText writes the organization number, name and the person
// per line, with the role from --rolleinnehaver and the hovedenhet when they
// are set.
func writeOrganizationsText(out io.Writer, organizations []parties.Organization) {
	for _, o := range organizations {
		fields := []string{enhetOf(&o).Organisasjonsnummer, output.OneLine(enhetOf(&o).Navn), personPartyOf(personOf(&o)).PersonIdentifier}
		if role := roleFromOf(&o); role != "" {
			fields = append(fields, role)
		}
		if h := hovedenhetOf(&o); h != nil {
			fields = append(fields, enhetOf(h).Organisasjonsnummer)
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
