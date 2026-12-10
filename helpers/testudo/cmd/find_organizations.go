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
var defaultOrganizationColumns = []string{"organisasjonsnummer", "navn", "party.partyId", "party.partyUuid"}

// organizationColumns are the columns an organization can be printed with in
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
var organizationColumns = []string{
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
			return fmt.Errorf("%w: --organisasjonsnummer %q is not an organization number (9 digits)", errs.Invalid, n)
		}
	}
	if o.organizationRole != "" {
		if _, err := parties.FindOrganizationRole(o.organizationRole); err != nil {
			return fmt.Errorf("%w: unknown --rolleinnehaver %q, use one of %s", errs.Invalid, o.organizationRole, parties.OrganizationRoleNames())
		}
	}
	for i, name := range o.personRoles {
		if name == "" {
			return fmt.Errorf("%w: --role has an empty role in the list", errs.Invalid)
		}
		if _, err := parties.FindPersonRole(name); err != nil {
			return fmt.Errorf("%w: unknown --role %q, use one of %s", errs.Invalid, name, parties.PersonRoleNames())
		}
		if slices.Contains(o.personRoles[:i], name) {
			return fmt.Errorf("%w: --role has %q more than once", errs.Invalid, name)
		}
	}
	if o.exactPersonRoles && len(o.personRoles) == 0 {
		return fmt.Errorf("%w: --exact-roles needs --role", errs.Invalid)
	}

	// --unit-type, --organisasjonsnummer and --rolleinnehaver each select the
	// organizations in their own way.
	var selected []string
	for flag, set := range map[string]bool{"--unit-type": len(o.unitTypes) > 0, "--organisasjonsnummer": len(o.organizationNumbers) > 0, "--rolleinnehaver": o.organizationRole != ""} {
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
	if o.query().UnitTypesFromPersonRoles() && len(parties.UnitTypesWithPersonRoles(o.personRoles)) == 0 {
		return fmt.Errorf("%w: no unit type has all of --role %s in testudo's sample of Tenor, so choose unit types with --unit-type", errs.Invalid, strings.Join(o.personRoles, ","))
	}
	// --subunits selects the unit type of the hovedenheter, so it only works
	// with --unit-type.
	if o.subunits && (len(o.organizationNumbers) > 0 || o.organizationRole != "") {
		return fmt.Errorf("%w: --subunits cannot be used with --organisasjonsnummer or --rolleinnehaver", errs.Invalid)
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
		return fmt.Errorf("%w: --min-subunits cannot be used with --organisasjonsnummer or --rolleinnehaver", errs.Invalid)
	}

	if len(o.organizationNumbers) > 0 {
		if countSet {
			return fmt.Errorf("%w: --count cannot be used with --organisasjonsnummer, which fetches one of each", errs.Invalid)
		}
		return nil
	}
	if o.count < 1 {
		return fmt.Errorf("%w: --count must be at least 1", errs.Invalid)
	}
	return nil
}

// wantedCount is how many organizations to fetch: one per --organisasjonsnummer, otherwise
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
With --role it is a person with that role in Enhetsregisteret, e.g.
styreleder or styremedlem, with the role's identifier in Register. Some unit
types have no leader, e.g. VPFO, so use --role kontaktperson for them. With
several comma-separated roles, e.g. --role daglig-leder,styreleder, it is one
person who has them all, and organizations without such a person are left
out. With --exact-roles the person has those roles and no others in the
organization, e.g. a kontaktperson who is not also daglig leder.

In JSON and CSV the person is in externalRoles, as Register has it: each role
is assigned from the organization to the person, e.g.
externalRoles[daglig-leder].to.party.personIdentifier.

Without flags, AS organizations are fetched. With --role but no --unit-type,
organizations of every unit type where the roles are found in a sample of
Tenor are fetched instead, e.g. AS, NUF, FLI and ESEK for kontaktperson, but
not ADOS. Choose unit types with --unit-type, specific organizations with
--organisasjonsnummer, or organizations that are rolleinnehaver in another
enhet in Enhetsregisteret with --rolleinnehaver, such as revisor,
regnskapsforer, forretningsforer, eierkommune, konkursdebitor or
revisoradressat. Such an organization is found through an enhet the role is
registered in, and the role is assigned from that enhet, e.g.
externalRoles[revisor].from.organisasjonsnummer. A rolleinnehaver that is an
underenhet has the person of its hovedenhet, as with --organisasjonsnummer.

With --subunits, underenheter (BEDR and AAFY) of organizations with the unit
types in --unit-type are fetched instead of the organizations themselves, one
per hovedenhet. Underenheter have no persons of their own: the underenhet has
the role hovedenhet (ikke-naeringsdrivende-hovedenhet for AAFY) to its
hovedenhet, which has the roles to the person, e.g.
externalRoles.to.externalRoles.to.party.personIdentifier.

--unit-type ADOS (administrativ enhet - offentlig sektor) fetches ADOS units.
Access Management treats them as underenheter of the organization in their
ADOS role, so they are fetched like underenheter, with the role
administrativ-enhet-offentlig-sektor to that organization.

--min-subunits requires the organizations to have at least that many
underenheter, or with --subunits, the hovedenheter.`,
		Example: `  testudo find organizations --count 10
  testudo find organizations --unit-type enk,nuf --count 5 --format csv
  testudo find organizations --subunits --count 5 --format csv --columns organisasjonsnummer,externalRoles.to.organisasjonsnummer,externalRoles.to.externalRoles.to.party.personIdentifier
  testudo find organizations --min-subunits 2 --count 5 --format csv
  testudo find organizations --unit-type ados --count 5 --format csv --columns organisasjonsnummer,externalRoles.to.organisasjonsnummer,externalRoles.to.externalRoles.to.party.personIdentifier
  testudo find organizations --unit-type kbo --count 5 --format csv --columns organisasjonsnummer,externalRoles.role.identifier,externalRoles.to.party.personIdentifier
  testudo find organizations --unit-type pre --count 5 --format csv --columns organisasjonsnummer,externalRoles.role.identifier,externalRoles.to.party.personIdentifier
  testudo find organizations --role styremedlem --count 5 --format csv --columns organisasjonsnummer,organisasjonsform.kode,externalRoles[styremedlem].to.party.personIdentifier
  testudo find organizations --role daglig-leder,styreleder --count 5 --format csv --columns organisasjonsnummer,externalRoles.role.identifier,externalRoles.to.party.personIdentifier
  testudo find organizations --unit-type nuf --role kontaktperson --exact-roles --count 5 --format csv --columns organisasjonsnummer,externalRoles.to.party.personIdentifier
  testudo find organizations --organisasjonsnummer 313490114 --format csv
  testudo find organizations --rolleinnehaver regnskapsforer --count 5 --format csv
  testudo find organizations --rolleinnehaver konkursdebitor --count 5 --format csv --columns organisasjonsnummer,externalRoles[konkursdebitor].from.organisasjonsnummer`,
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
		"Comma-separated unit types: "+strings.Join(parties.UnitTypes, ", ")+" (default: "+parties.DefaultUnitType+", or with --role every unit type that has the roles)",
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
		&opts.organizationNumbers, "organisasjonsnummer", nil,
		"Comma-separated organization numbers to fetch",
	)
	cmd.Flags().StringVar(
		&opts.organizationRole, "rolleinnehaver", "",
		"Fetch organizations that hold the role in another enhet: "+parties.OrganizationRoleNames(),
	)
	cmd.Flags().StringSliceVar(
		&opts.personRoles, "role", nil,
		"Comma-separated roles one person has in the organization (default: the leader): "+parties.PersonRoleNames(),
	)
	cmd.Flags().BoolVar(
		&opts.exactPersonRoles, "exact-roles", false,
		"The person has exactly the roles in --role, and no others in the organization",
	)
	cmd.Flags().BoolVar(
		&opts.jsonOutput, "json", false,
		"Print as JSON: each organization's document in Enhetsregisteret from Tenor, with the party in Register under party",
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
	var columns []column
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
			fmt.Fprintf(log, "Skipped %d rows with missing values (e.g. a person without a user, externalRoles.to.externalRoles columns for an organization that is not an underenhet, or externalRoles.from columns without --rolleinnehaver).\n", skipped)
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
// per line, with the role from --rolleinnehaver and the hovedenhet when they
// are set.
func writeOrganizationsText(out io.Writer, organizations []parties.Organization) {
	for _, o := range organizations {
		fields := []string{enhetOf(&o).Organisasjonsnummer, oneLine(enhetOf(&o).Navn), personPartyOf(personOf(&o)).PersonIdentifier}
		if role := roleFromOf(&o); role != "" {
			fields = append(fields, role)
		}
		if h := hovedenhetOf(&o); h != nil {
			fields = append(fields, enhetOf(h).Organisasjonsnummer)
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
