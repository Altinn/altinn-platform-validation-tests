package cmd

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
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
	// means AS.
	unitTypes []string
	// subunits fetches underenheter of organizations with the unit types.
	subunits bool
	// minSubunits is the minimum number of underenheter the organizations, or
	// the hovedenheter with --subunits, must have. 0 means no requirement.
	minSubunits int
	// organizationNumbers are specific organizations to fetch.
	organizationNumbers []string
	// role is revisor, regnskapsfoerer or forretningsfoerer.
	role string
	// personRoles are the roles one person has in the organization, e.g.
	// styreleder, or daglig-leder and styreleder. Empty means the leader.
	personRoles []string
	// deleted fetches organizations, or underenheter with subunits, that are
	// deleted in Enhetsregisteret and Register.
	deleted bool
	output  outputOptions
}

// defaultOrganizationColumns are the CSV columns without --columns.
var defaultOrganizationColumns = []string{"organizationIdentifier", "displayName", "partyId", "partyUuid"}

// organizationColumns are the columns an organization can be printed with in
// CSV. All values are from Register, except type, which is the tilrettelegger
// role, and personRole. isDeleted and deletedAt say whether and when the
// organization was deleted. The organization's own columns have the field names in
// Register (Party). ssn, userId, userPartyId, userPartyUuid and lastName are
// the person with personRole: the leader, or the person with all the roles in
// --person-role, whose names personRole has, comma-separated. The
// hovedenhet columns are the hovedenhet of an underenhet (the role hovedenhet
// in Register, overordnetEnhet in Enhetsregisteret), and empty for other
// organizations. The client columns are the client a tilrettelegger was found
// through with --role, and empty without it. clientPersonRole, clientSsn,
// clientUserId, clientUserPartyId and clientUserPartyUuid are the client's
// leader.
//
// The columns that are only set for some organizations (type, deletedAt, the
// hovedenhet columns and the client's own columns) are optional: they are left empty
// instead of leaving out the row.
var organizationColumns = []column[parties.Organization]{
	{name: "organizationIdentifier", value: func(o parties.Organization) string { return o.OrganizationIdentifier }},
	{name: "displayName", value: func(o parties.Organization) string { return o.DisplayName }},
	{name: "partyId", value: func(o parties.Organization) string { return partyID(&o.Party) }},
	{name: "partyUuid", value: func(o parties.Organization) string { return o.PartyUUID }},
	{name: "unitType", value: func(o parties.Organization) string { return o.UnitType }},
	{name: "isDeleted", value: func(o parties.Organization) string { return strconv.FormatBool(o.IsDeleted) }},
	{name: "deletedAt", value: func(o parties.Organization) string { return o.DeletedAt }, optional: true},
	{name: "type", value: func(o parties.Organization) string { return o.Role }, optional: true},
	{name: "personRole", value: func(o parties.Organization) string { return o.PersonRole }},
	{name: "ssn", value: func(o parties.Organization) string { return o.Person.PersonIdentifier }},
	{name: "userId", value: func(o parties.Organization) string { return userID(&o.Person) }},
	{name: "userPartyId", value: func(o parties.Organization) string { return partyID(&o.Person) }},
	{name: "userPartyUuid", value: func(o parties.Organization) string { return o.Person.PartyUUID }},
	{name: "lastName", value: func(o parties.Organization) string { return o.Person.LastName }},
	{name: "hovedenhetOrganizationIdentifier", value: func(o parties.Organization) string { return hovedenhet(o).OrganizationIdentifier }, optional: true},
	{name: "hovedenhetDisplayName", value: func(o parties.Organization) string { return hovedenhet(o).DisplayName }, optional: true},
	{name: "hovedenhetPartyId", value: func(o parties.Organization) string { return partyID(o.Hovedenhet) }, optional: true},
	{name: "hovedenhetPartyUuid", value: func(o parties.Organization) string { return hovedenhet(o).PartyUUID }, optional: true},
	{name: "hovedenhetUnitType", value: func(o parties.Organization) string { return hovedenhet(o).UnitType }, optional: true},
	{name: "clientOrganizationIdentifier", value: func(o parties.Organization) string { return clientOf(o).OrganizationIdentifier }, optional: true},
	{name: "clientDisplayName", value: func(o parties.Organization) string { return clientOf(o).DisplayName }, optional: true},
	{name: "clientPartyId", value: func(o parties.Organization) string { return partyID(o.Client) }, optional: true},
	{name: "clientPartyUuid", value: func(o parties.Organization) string { return clientOf(o).PartyUUID }, optional: true},
	{name: "clientUnitType", value: func(o parties.Organization) string { return clientOf(o).UnitType }, optional: true},
	{name: "clientPersonRole", value: func(o parties.Organization) string { return o.ClientPersonRole }},
	{name: "clientSsn", value: func(o parties.Organization) string { return clientPersonOf(o).PersonIdentifier }},
	{name: "clientUserId", value: func(o parties.Organization) string { return userID(o.ClientPerson) }},
	{name: "clientUserPartyId", value: func(o parties.Organization) string { return partyID(o.ClientPerson) }},
	{name: "clientUserPartyUuid", value: func(o parties.Organization) string { return clientPersonOf(o).PartyUUID }},
}

// hovedenhet is the hovedenhet of o, or an empty party when o is not an
// underenhet.
func hovedenhet(o parties.Organization) register.Party {
	if o.Hovedenhet == nil {
		return register.Party{}
	}
	return *o.Hovedenhet
}

// clientOf is the client a tilrettelegger was found through, or an empty party
// when o was not fetched with --role.
func clientOf(o parties.Organization) register.Party {
	if o.Client == nil {
		return register.Party{}
	}
	return *o.Client
}

// clientPersonOf is the leader of the client a tilrettelegger was found
// through, or an empty party when there is none.
func clientPersonOf(o parties.Organization) register.Party {
	if o.ClientPerson == nil {
		return register.Party{}
	}
	return *o.ClientPerson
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
	if o.role != "" {
		if _, err := parties.FindRole(o.role); err != nil {
			return fmt.Errorf("%w: unknown --role %q, use one of %s", errs.Invalid, o.role, parties.RoleNames())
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

	// --unit-type, --orgno and --role each select the organizations in their
	// own way.
	var selected []string
	for flag, set := range map[string]bool{"--unit-type": len(o.unitTypes) > 0, "--orgno": len(o.organizationNumbers) > 0, "--role": o.role != ""} {
		if set {
			selected = append(selected, flag)
		}
	}
	if len(selected) > 1 {
		slices.Sort(selected)
		return fmt.Errorf("%w: %s cannot be used together", errs.Invalid, strings.Join(selected, " and "))
	}
	// --subunits selects the unit type of the hovedenheter, so it only works
	// with --unit-type.
	if o.subunits && (len(o.organizationNumbers) > 0 || o.role != "") {
		return fmt.Errorf("%w: --subunits cannot be used with --orgno or --role", errs.Invalid)
	}
	// ADOS units are underenheter themselves, and come with their hovedenhet
	// without --subunits.
	if o.subunits && slices.ContainsFunc(o.unitTypes, parties.IsUnderenhetUnitType) {
		return fmt.Errorf("%w: --subunits cannot be used with --unit-type ADOS, which already fetches underenheter", errs.Invalid)
	}
	if o.minSubunits < 0 {
		return fmt.Errorf("%w: --min-subunits cannot be negative", errs.Invalid)
	}
	if o.minSubunits > 0 && (len(o.organizationNumbers) > 0 || o.role != "") {
		return fmt.Errorf("%w: --min-subunits cannot be used with --orgno or --role", errs.Invalid)
	}
	// Deleted organizations have no roles in Tenor, and deleted underenheter
	// no hovedenhet, so they cannot be selected by them.
	if o.deleted {
		var withDeleted []string
		for flag, set := range map[string]bool{"--orgno": len(o.organizationNumbers) > 0, "--role": o.role != "", "--person-role": len(o.personRoles) > 0, "--min-subunits": o.minSubunits > 0} {
			if set {
				withDeleted = append(withDeleted, flag)
			}
		}
		if len(withDeleted) > 0 {
			slices.Sort(withDeleted)
			return fmt.Errorf("%w: --deleted cannot be used with %s", errs.Invalid, strings.Join(withDeleted, " or "))
		}
		if o.subunits && len(o.unitTypes) > 0 {
			return fmt.Errorf("%w: --deleted --subunits fetches deleted BEDR and AAFY of any hovedenhet, so --unit-type cannot be used", errs.Invalid)
		}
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
organizations without such a person are left out.

Without flags, AS organizations are fetched. Choose other unit types with
--unit-type, specific organizations with --orgno, or tilretteleggere (revisor,
regnskapsfoerer or forretningsfoerer) with --role. A tilrettelegger is found
through one of its clients, and the client columns describe that client.

With --subunits, underenheter (BEDR and AAFY) of organizations with the unit
types in --unit-type are fetched instead of the organizations themselves, one
per hovedenhet. Underenheter have no persons of their own, so the person is
from the hovedenhet, and the hovedenhet columns describe the hovedenhet.

--unit-type ADOS (administrativ enhet - offentlig sektor) fetches ADOS units.
Access Management treats them as underenheter of the organization in their
ADOS role, so they are fetched like underenheter: the person and the
hovedenhet columns are from that organization.

--min-subunits requires the organizations to have at least that many
underenheter, or with --subunits, the hovedenheter.

--deleted fetches organizations with the unit types in --unit-type that are
deleted in Register, or with --subunits deleted underenheter (BEDR and AAFY).
Tenor and Register do not agree on which organizations are deleted, so those
that are deleted in Tenor and a sample of the others are checked in Register.
Organizations that are deleted in Tenor have no roles there, so their person,
and the hovedenhet of an underenhet, are empty. Without --deleted,
organizations that are deleted in Register are left out, except with --orgno.`,
		Example: `  testudo find organizations --count 10
  testudo find organizations --unit-type enk,nuf --count 5 --format csv
  testudo find organizations --subunits --count 5 --format csv --columns organizationIdentifier,hovedenhetOrganizationIdentifier,ssn
  testudo find organizations --min-subunits 2 --count 5 --format csv
  testudo find organizations --unit-type ados --count 5 --format csv --columns organizationIdentifier,hovedenhetOrganizationIdentifier,ssn
  testudo find organizations --unit-type kbo --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --unit-type pre --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --person-role styremedlem --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --person-role daglig-leder,styreleder --count 5 --format csv --columns organizationIdentifier,personRole,ssn
  testudo find organizations --deleted --count 5 --env tt02 --format csv --columns organizationIdentifier,unitType,deletedAt
  testudo find organizations --deleted --subunits --count 5 --env tt02 --format csv --columns organizationIdentifier,unitType,deletedAt
  testudo find organizations --orgno 313490114 --format csv
  testudo find organizations --role regnskapsfoerer --count 5 --format csv`,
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
		"Comma-separated unit types: "+strings.Join(parties.UnitTypes, ", ")+" (default: "+parties.DefaultUnitType+")",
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
		&opts.role, "role", "",
		"Fetch tilretteleggere: "+parties.RoleNames(),
	)
	cmd.Flags().StringSliceVar(
		&opts.personRoles, "person-role", nil,
		"Comma-separated roles one person has in the organization (default: the leader): "+parties.PersonRoleNames(),
	)
	cmd.Flags().BoolVar(
		&opts.deleted, "deleted", false,
		"Fetch organizations, or underenheter with --subunits, that are deleted in Register",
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

	count := opts.wantedCount()
	q := parties.OrganizationQuery{
		Count:               count,
		UnitTypes:           opts.unitTypes,
		Subunits:            opts.subunits,
		MinSubunits:         opts.minSubunits,
		OrganizationNumbers: opts.organizationNumbers,
		Role:                opts.role,
		PersonRoles:         opts.personRoles,
		Deleted:             opts.deleted,
		Env:                 opts.env,
	}
	person := "the leader"
	switch n := len(opts.personRoles); {
	case n == 1:
		person = opts.personRoles[0]
	case n > 1:
		person = "one person who is " + strings.Join(opts.personRoles[:n-1], ", ") + " and " + opts.personRoles[n-1]
	}
	switch {
	case len(opts.organizationNumbers) > 0:
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor: %s\n", count, person, strings.Join(opts.organizationNumbers, ", "))
	case opts.role != "":
		role, err := parties.FindRole(opts.role)
		if err != nil {
			return err
		}
		fmt.Fprintf(log, "Fetching %d %s organizations with %s from Tenor via the clients (%s)\n", count, role.Name, person, tenor.Exists(role.Field))
	case opts.deleted:
		what := "organizations"
		if opts.subunits {
			what = "underenheter"
		}
		fmt.Fprintf(log, "Fetching %d %s that are deleted in Register. Checking those that are deleted in Tenor (%s), and up to %d samples of %s per round, in Register.\n",
			count, what, q.TenorDeletedKQL(), parties.MaxCount, q.KQL())
	case opts.subunits:
		fmt.Fprintf(log, "Fetching %d underenheter from Tenor, one per hovedenhet, with %s and KQL: %s\n", count, person, q.KQL())
	default:
		fmt.Fprintf(log, "Fetching %d organizations with %s from Tenor with KQL: %s\n", count, person, q.KQL())
	}

	organizations, err := parties.FindOrganizations(ctx, c, reg, q, log)
	if err != nil {
		return err
	}
	if len(organizations) == 0 && opts.deleted {
		return fmt.Errorf("%w: none of the organizations from Tenor are deleted in Register for %s. Try another environment", errs.NotFound, opts.env)
	}
	if len(organizations) == 0 {
		return fmt.Errorf("%w: no matches that exist in Register for %s", errs.NotFound, opts.env)
	}
	if len(organizations) < count {
		fmt.Fprintf(log, "Warning: found only %d of %d requested organizations.\n", len(organizations), count)
	}

	written := len(organizations)
	switch format {
	case formatCSV:
		res, err := writeCSV(out, organizations, columns)
		if err != nil {
			return err
		}
		if err := reportCSV(log, res, "organizations"); err != nil {
			return err
		}
		written = res.written
	case formatJSON:
		if err := writeJSON(out, organizations); err != nil {
			return err
		}
	default:
		writeOrganizationsText(out, organizations)
	}
	fmt.Fprintf(log, "-> %d organizations\n", written)
	return nil
}

// writeOrganizationsText writes the organization number, name and the person
// per line, with the tilrettelegger role and the hovedenhet when they are set.
// A deleted organization usually has no person, and gets when it was deleted
// instead.
func writeOrganizationsText(out io.Writer, organizations []parties.Organization) {
	for _, o := range organizations {
		fields := []string{o.OrganizationIdentifier, o.DisplayName}
		if o.Person.PersonIdentifier != "" {
			fields = append(fields, o.Person.PersonIdentifier)
		}
		if o.IsDeleted {
			fields = append(fields, "deleted "+o.DeletedAt)
		}
		if o.Role != "" {
			fields = append(fields, o.Role)
		}
		if o.Hovedenhet != nil {
			fields = append(fields, o.Hovedenhet.OrganizationIdentifier)
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
