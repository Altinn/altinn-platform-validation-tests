package cmd

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

type organizationsOptions struct {
	count      int
	jsonOutput bool
	env        string
	// unitTypes are the unit types (organisasjonsform), e.g. AS or ENK. Empty
	// means the unit types that have all the personRoles, or AS without them.
	unitTypes []string
	// subunits fetches underenheter of organizations with the unit types.
	subunits bool
	// minSubunits is the minimum number of underenheter the organizations, or
	// the hovedenheter with --subunits, must have. 0 means no requirement.
	minSubunits int
	// organizationNumbers are specific organizations to fetch.
	organizationNumbers []string
	// organizationRole is a role in Enhetsregisteret the organizations hold in
	// another enhet, e.g. revisor.
	organizationRole string
	// personRoles are the roles one person has in the organization, e.g.
	// styreleder, or daglig-leder and styreleder. Empty means the leader.
	personRoles []string
	// exactPersonRoles requires that the person has no other roles in the
	// organization than personRoles.
	exactPersonRoles bool
	output           outputOptions
}

// defaultOrganizationColumns are the CSV columns without --columns.
var defaultOrganizationColumns = []string{"organizationIdentifier", "displayName", "partyId", "partyUuid"}

// organizationColumns are the columns an organization can be printed with in
// CSV. All values are from Register, except organizationRole, which is the role
// from --organization-role, and personRole. The organization's own columns have
// the field names in Register (Party). ssn, userId, userPartyId, userPartyUuid and lastName are
// the person with personRole: the leader, or the person with all the roles in
// --person-role, whose names personRole has, comma-separated. The
// hovedenhet columns are the hovedenhet of an underenhet (the role hovedenhet
// in Register, overordnetEnhet in Enhetsregisteret), and empty for other
// organizations. The roleIn columns are the enhet the organization
// holds the role in, from --organization-role, and empty without it.
// roleInPersonRole, roleInSsn, roleInUserId, roleInUserPartyId and
// roleInUserPartyUuid are the leader of that enhet.
var organizationColumns = []column[parties.Organization]{
	{name: "organizationIdentifier", value: func(o parties.Organization) string { return o.OrganizationIdentifier }},
	{name: "displayName", value: func(o parties.Organization) string { return o.DisplayName }},
	{name: "partyId", value: func(o parties.Organization) string { return partyID(&o.Party) }},
	{name: "partyUuid", value: func(o parties.Organization) string { return o.PartyUUID }},
	{name: "unitType", value: func(o parties.Organization) string { return o.UnitType }},
	{name: "organizationRole", value: func(o parties.Organization) string { return o.OrganizationRole }},
	{name: "personRole", value: func(o parties.Organization) string { return o.PersonRole }},
	{name: "ssn", value: func(o parties.Organization) string { return o.Person.PersonIdentifier }},
	{name: "userId", value: func(o parties.Organization) string { return userID(&o.Person) }},
	{name: "userPartyId", value: func(o parties.Organization) string { return partyID(&o.Person) }},
	{name: "userPartyUuid", value: func(o parties.Organization) string { return o.Person.PartyUUID }},
	{name: "lastName", value: func(o parties.Organization) string { return o.Person.LastName }},
	{name: "hovedenhetOrganizationIdentifier", value: func(o parties.Organization) string { return hovedenhet(o).OrganizationIdentifier }},
	{name: "hovedenhetDisplayName", value: func(o parties.Organization) string { return hovedenhet(o).DisplayName }},
	{name: "hovedenhetPartyId", value: func(o parties.Organization) string { return partyID(o.Hovedenhet) }},
	{name: "hovedenhetPartyUuid", value: func(o parties.Organization) string { return hovedenhet(o).PartyUUID }},
	{name: "hovedenhetUnitType", value: func(o parties.Organization) string { return hovedenhet(o).UnitType }},
	{name: "roleInOrganizationIdentifier", value: func(o parties.Organization) string { return roleInOf(o).OrganizationIdentifier }},
	{name: "roleInDisplayName", value: func(o parties.Organization) string { return roleInOf(o).DisplayName }},
	{name: "roleInPartyId", value: func(o parties.Organization) string { return partyID(o.RoleIn) }},
	{name: "roleInPartyUuid", value: func(o parties.Organization) string { return roleInOf(o).PartyUUID }},
	{name: "roleInUnitType", value: func(o parties.Organization) string { return roleInOf(o).UnitType }},
	{name: "roleInPersonRole", value: func(o parties.Organization) string { return o.RoleInPersonRole }},
	{name: "roleInSsn", value: func(o parties.Organization) string { return roleInPersonOf(o).PersonIdentifier }},
	{name: "roleInUserId", value: func(o parties.Organization) string { return userID(o.RoleInPerson) }},
	{name: "roleInUserPartyId", value: func(o parties.Organization) string { return partyID(o.RoleInPerson) }},
	{name: "roleInUserPartyUuid", value: func(o parties.Organization) string { return roleInPersonOf(o).PartyUUID }},
}

// hovedenhet is the hovedenhet of o, or an empty party when o is not an
// underenhet.
func hovedenhet(o parties.Organization) register.Party {
	if o.Hovedenhet == nil {
		return register.Party{}
	}
	return *o.Hovedenhet
}

// roleInOf is the enhet an organization holds its role in, or an empty
// party when o was not fetched with --organization-role.
func roleInOf(o parties.Organization) register.Party {
	if o.RoleIn == nil {
		return register.Party{}
	}
	return *o.RoleIn
}

// roleInPersonOf is the leader of the enhet an organization holds its role
// in, or an empty party when there is none.
func roleInPersonOf(o parties.Organization) register.Party {
	if o.RoleInPerson == nil {
		return register.Party{}
	}
	return *o.RoleInPerson
}

// validate checks the flags before anything is fetched. countSet is whether
// --count was given.
func (o *organizationsOptions) validate(countSet bool) error {
	for _, t := range o.unitTypes {
		if _, err := parties.FindUnitType(t); err != nil {
			return fmt.Errorf("%w: unknown --unit-type %q, use one of %s", errs.Invalid, t, strings.Join(parties.UnitTypes, ", "))
		}
	}
	for _, n := range o.organizationNumbers {
		if !parties.ValidOrganizationNumber(n) {
			return fmt.Errorf("%w: --orgno %q is not an organization number (9 digits)", errs.Invalid, n)
		}
	}
	if o.organizationRole != "" {
		if _, err := parties.FindOrganizationRole(o.organizationRole); err != nil {
			return fmt.Errorf("%w: unknown --organization-role %q, use one of %s", errs.Invalid, o.organizationRole, parties.OrganizationRoleNames())
		}
	}
	for i, name := range o.personRoles {
		if name == "" {
			return fmt.Errorf("%w: --person-role has an empty role in the list", errs.Invalid)
		}
		if _, err := parties.FindPersonRole(name); err != nil {
			return fmt.Errorf("%w: unknown --person-role %q, use one of %s", errs.Invalid, name, parties.PersonRoleNames())
		}
		if slices.Contains(o.personRoles[:i], name) {
			return fmt.Errorf("%w: --person-role has %q more than once", errs.Invalid, name)
		}
	}
	if o.exactPersonRoles && len(o.personRoles) == 0 {
		return fmt.Errorf("%w: --exact-person-roles needs --person-role", errs.Invalid)
	}

	// --unit-type, --orgno and --organization-role each select the
	// organizations in their own way.
	var selected []string
	for flag, set := range map[string]bool{"--unit-type": len(o.unitTypes) > 0, "--orgno": len(o.organizationNumbers) > 0, "--organization-role": o.organizationRole != ""} {
		if set {
			selected = append(selected, flag)
		}
	}
	if len(selected) > 1 {
		slices.Sort(selected)
		return fmt.Errorf("%w: %s cannot be used together", errs.Invalid, strings.Join(selected, " and "))
	}
	// Without --unit-type, --person-role searches the unit types that have
	// all the roles, so there must be one.
	if o.query().UnitTypesFromPersonRoles() && len(parties.UnitTypesWithPersonRoles(o.personRoles)) == 0 {
		return fmt.Errorf("%w: no unit type has all of --person-role %s in testudo's sample of Tenor, so choose unit types with --unit-type", errs.Invalid, strings.Join(o.personRoles, ","))
	}
	// --subunits selects the unit type of the hovedenheter, so it only works
	// with --unit-type.
	if o.subunits && (len(o.organizationNumbers) > 0 || o.organizationRole != "") {
		return fmt.Errorf("%w: --subunits cannot be used with --orgno or --organization-role", errs.Invalid)
	}
	// ADOS units are underenheter themselves, and come with their hovedenhet
	// without --subunits.
	if o.subunits && slices.ContainsFunc(o.unitTypes, parties.IsUnderenhetUnitType) {
		return fmt.Errorf("%w: --subunits cannot be used with --unit-type ADOS, which already fetches underenheter", errs.Invalid)
	}
	if o.minSubunits < 0 {
		return fmt.Errorf("%w: --min-subunits cannot be negative", errs.Invalid)
	}
	if o.minSubunits > 0 && (len(o.organizationNumbers) > 0 || o.organizationRole != "") {
		return fmt.Errorf("%w: --min-subunits cannot be used with --orgno or --organization-role", errs.Invalid)
	}

	if len(o.organizationNumbers) > 0 {
		if countSet {
			return fmt.Errorf("%w: --count cannot be used with --orgno, which fetches one of each", errs.Invalid)
		}
		return nil
	}
	if o.count < 1 {
		return fmt.Errorf("%w: --count must be at least 1", errs.Invalid)
	}
	return nil
}

// wantedCount is how many organizations to fetch: one per --orgno, otherwise
// --count.
func (o *organizationsOptions) wantedCount() int {
	if len(o.organizationNumbers) > 0 {
		return len(o.organizationNumbers)
	}
	return o.count
}

// query is what to fetch.
func (o *organizationsOptions) query() parties.OrganizationQuery {
	return parties.OrganizationQuery{
		Count:               o.wantedCount(),
		UnitTypes:           o.unitTypes,
		Subunits:            o.subunits,
		MinSubunits:         o.minSubunits,
		OrganizationNumbers: o.organizationNumbers,
		OrganizationRole:    o.organizationRole,
		PersonRoles:         o.personRoles,
		ExactPersonRoles:    o.exactPersonRoles,
		Env:                 o.env,
	}
}

func newOrganizationsCmd() *cobra.Command {
	opts := &organizationsOptions{}

	cmd := &cobra.Command{
		Use:   "organizations",
		Short: "Fetch organizations from Tenor in bulk",
		Long: `Fetch organizations with a person from Tenor. The person is the leader: daglig
leder, innehaver for ENK, styreleder for BRL and ESEK without a daglig leder,
bostyrer for KBO (konkursbo), or bestyrende reder for PRE (partsrederi).
With --person-role it is a person with that role in Enhetsregisteret, e.g.
styreleder or styremedlem. Some unit types have no leader, e.g. VPFO, so use
--person-role kontaktperson for them. With several comma-separated roles, e.g.
--person-role daglig-leder,styreleder, it is one person who has them all, and
organizations without such a person are left out. With --exact-person-roles
the person has those roles and no others in the organization, e.g. a
kontaktperson who is not also daglig leder.

Without flags, AS organizations are fetched. With --person-role but no
--unit-type, organizations of every unit type where the roles are found in a
sample of Tenor are fetched instead, e.g. AS, NUF, FLI and ESEK for
kontaktperson, but not ADOS. Choose unit types with --unit-type, specific
organizations with --orgno, or organizations that hold a role in
Enhetsregisteret in another enhet with --organization-role, such as revisor,
regnskapsforer, forretningsforer, eierkommune, konkursdebitor or
revisoradressat. Such a rolleinnehaver is found through an enhet the role is
registered in, and the roleIn columns describe that enhet. A holder that is an
underenhet has the person of its hovedenhet, as with --orgno.

With --subunits, underenheter (BEDR and AAFY) of organizations with the unit
types in --unit-type are fetched instead of the organizations themselves, one
per hovedenhet. Underenheter have no persons of their own, so the person is
from the hovedenhet, and the hovedenhet columns describe the hovedenhet.

--unit-type ADOS (administrativ enhet - offentlig sektor) fetches ADOS units.
Access Management treats them as underenheter of the organization in their
ADOS role, so they are fetched like underenheter: the person and the
hovedenhet columns are from that organization.

--min-subunits requires the organizations to have at least that many
underenheter, or with --subunits, the hovedenheter.`,
		Example: `  testudo find organizations --count 10
  testudo find organizations --unit-type enk,nuf --count 5 --format csv
  testudo find organizations --subunits --count 5 --format csv --columns organizationIdentifier,hovedenhetOrganizationIdentifier,ssn
  testudo find organizations --min-subunits 2 --count 5 --format csv
  testudo find organizations --unit-type ados --count 5 --format csv --columns organizationIdentifier,hovedenhetOrganizationIdentifier,ssn
  testudo find organizations --unit-type kbo --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --unit-type pre --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --person-role styremedlem --count 5 --format csv --columns organizationIdentifier,unitType,personRole,ssn
  testudo find organizations --person-role daglig-leder,styreleder --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --unit-type nuf --person-role kontaktperson --exact-person-roles --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --orgno 313490114 --format csv
  testudo find organizations --organization-role regnskapsforer --count 5 --format csv
  testudo find organizations --organization-role konkursdebitor --count 5 --format csv --columns organizationIdentifier,roleInOrganizationIdentifier`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := opts.validate(cmd.Flags().Changed("count")); err != nil {
				return err
			}
			if err := validateOutput(opts.output, opts.jsonOutput, organizationColumns, defaultOrganizationColumns); err != nil {
				return err
			}
			// Register is set up before Tenor, so configuration errors come
			// before we fetch anything.
			reg, err := newRegisterClient(opts.env)
			if err != nil {
				return err
			}
			c, err := newTenorClient()
			if err != nil {
				return err
			}
			log := cmd.ErrOrStderr()
			return withOutFile(opts.output.out, cmd.OutOrStdout(), log, func(out io.Writer) error {
				return runOrganizations(cmd.Context(), c, reg, out, log, opts)
			})
		},
	}

	cmd.Flags().IntVar(
		&opts.count, "count", 10,
		fmt.Sprintf("Number of organizations to fetch, at most %d", parties.MaxCount),
	)
	cmd.Flags().StringSliceVar(
		&opts.unitTypes, "unit-type", nil,
		"Comma-separated unit types: "+strings.Join(parties.UnitTypes, ", ")+" (default: "+parties.DefaultUnitType+", or with --person-role every unit type that has the roles)",
	)
	cmd.Flags().IntVar(
		&opts.minSubunits, "min-subunits", 0,
		"Only organizations, or hovedenheter with --subunits, with at least this many underenheter",
	)
	cmd.Flags().BoolVar(
		&opts.subunits, "subunits", false,
		"Fetch underenheter (BEDR and AAFY) of organizations with the unit types in --unit-type",
	)
	cmd.Flags().StringSliceVar(
		&opts.organizationNumbers, "orgno", nil,
		"Comma-separated organization numbers to fetch",
	)
	cmd.Flags().StringVar(
		&opts.organizationRole, "organization-role", "",
		"Fetch organizations that hold the role in another enhet: "+parties.OrganizationRoleNames(),
	)
	cmd.Flags().StringSliceVar(
		&opts.personRoles, "person-role", nil,
		"Comma-separated roles one person has in the organization (default: the leader): "+parties.PersonRoleNames(),
	)
	cmd.Flags().BoolVar(
		&opts.exactPersonRoles, "exact-person-roles", false,
		"The person has exactly the roles in --person-role, and no others in the organization",
	)
	cmd.Flags().BoolVar(
		&opts.jsonOutput, "json", false,
		"Print as JSON, with the parties from Register",
	)
	cmd.Flags().StringVar(
		&opts.env, "env", defaultEnv,
		"Environment: at22, at23, tt02 or yt01 (section in the config file)",
	)
	addOutputFlags(cmd, &opts.output, defaultOrganizationColumns)

	return cmd
}

// runOrganizations writes the organizations to out and messages to log:
// organization number, name and the person per line, or JSON with --json. Each
// organization and person gets the party from Register (reg). With --format
// csv the selected columns are written.
func runOrganizations(ctx context.Context, c *tenor.Client, reg *register.Client, out, log io.Writer, opts *organizationsOptions) error {
	if reg == nil {
		return fmt.Errorf("%w: missing Register client", errs.Invalid)
	}
	format := opts.output.effectiveFormat(opts.jsonOutput)
	var columns []column[parties.Organization]
	if format == formatCSV {
		var err error
		if columns, err = selectColumns(organizationColumns, opts.output.columns, defaultOrganizationColumns); err != nil {
			return err
		}
	}

	q := opts.query()
	count := q.Count
	person := "the leader"
	switch n := len(opts.personRoles); {
	case n == 1 && opts.exactPersonRoles:
		person = "a person who is only " + opts.personRoles[0]
	case n == 1:
		person = opts.personRoles[0]
	case n > 1 && opts.exactPersonRoles:
		person = "one person who is only " + strings.Join(opts.personRoles[:n-1], ", ") + " and " + opts.personRoles[n-1]
	case n > 1:
		person = "one person who is " + strings.Join(opts.personRoles[:n-1], ", ") + " and " + opts.personRoles[n-1]
	}
	switch {
	case len(opts.organizationNumbers) > 0:
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor: %s\n", count, person, strings.Join(opts.organizationNumbers, ", "))
	case opts.organizationRole != "":
		role, err := parties.FindOrganizationRole(opts.organizationRole)
		if err != nil {
			return err
		}
		fmt.Fprintf(log, "Fetching %d %s organizations with %s from Tenor via the enheter the role is in (%s)\n", count, role.Name, person, role.RoleInKQL())
	case opts.subunits:
		fmt.Fprintf(log, "Fetching %d underenheter from Tenor, one per hovedenhet, with %s and KQL: %s\n", count, person, q.KQL())
	case q.UnitTypesFromPersonRoles():
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor, of the unit types that have %s, with KQL: %s\n", count, person, rolesWord(len(opts.personRoles)), q.KQL())
	default:
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor with KQL: %s\n", count, person, q.KQL())
	}

	organizations, err := parties.FindOrganizations(ctx, c, reg, q, log)
	if err != nil {
		return err
	}
	if len(organizations) == 0 {
		return fmt.Errorf("%w: no matches that exist in Register for %s", errs.NotFound, opts.env)
	}
	if len(organizations) < count {
		fmt.Fprintf(log, "Warning: found only %d of %d requested organizations.\n", len(organizations), count)
	}

	switch format {
	case formatCSV:
		skipped, err := writeCSV(out, organizations, columns)
		if skipped > 0 {
			fmt.Fprintf(log, "Skipped %d rows with missing values (e.g. a person without a user, hovedenhet columns for an organization that is not an underenhet, or roleIn columns without --organization-role).\n", skipped)
		}
		if err != nil {
			return err
		}
	case formatJSON:
		if err := writeJSON(out, organizations); err != nil {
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
// per line, with the role from --organization-role and the hovedenhet when
// they are set.
func writeOrganizationsText(out io.Writer, organizations []parties.Organization) {
	for _, o := range organizations {
		fields := []string{o.OrganizationIdentifier, o.DisplayName, o.Person.PersonIdentifier}
		if o.OrganizationRole != "" {
			fields = append(fields, o.OrganizationRole)
		}
		if o.Hovedenhet != nil {
			fields = append(fields, o.Hovedenhet.OrganizationIdentifier)
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
