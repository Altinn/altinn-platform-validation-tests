package cmd

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

type rolesOptions struct {
	// organizationNumbers are the organizations whose roles are shown.
	organizationNumbers []string
	jsonOutput          bool
	env                 string
	output              outputOptions
}

// roleRow is one role with its group and organization: a line in text and a
// row in CSV.
type roleRow struct {
	organization *parties.OrganizationRoles
	group        *parties.RoleGroup
	role         *parties.OrganizationRole
}

// roleRows gives a row per role in the organizations, in order.
func roleRows(organizations []parties.OrganizationRoles) []roleRow {
	var rows []roleRow
	for i := range organizations {
		o := &organizations[i]
		for j := range o.Groups {
			g := &o.Groups[j]
			for k := range g.Roles {
				rows = append(rows, roleRow{organization: o, group: g, role: &g.Roles[k]})
			}
		}
	}
	return rows
}

// defaultRoleColumns are the CSV columns without --columns. They have a value
// for every role with a holder, so only a rule, e.g. a signatur, is left out.
var defaultRoleColumns = []string{"organizationIdentifier", "role", "roleDescription", "holderIdentifier", "holderName", "resigned"}

// roleColumns are the columns a role can be printed with in CSV. The
// organization columns are the organization the role is in: its name and unit
// type from Enhetsregisteret, and partyId and partyUuid from Register. The
// holder columns are the person or organization with the role:
// holderIdentifier is a fødselsnummer or an organization number, holderName
// is from Folkeregisteret or Enhetsregisteret, dateOfBirth and personStatus
// are a person's, holderUnitType an organization's, and holderPartyId,
// holderPartyUuid and userId are from Register. personRole is the role's name
// in --person-role of testudo find organizations, when a person holds it.
// liabilityShare is a deltaker's share, and text is free text about the role,
// e.g. "Styret i fellesskap" for a signatur that is a rule rather than a
// holder.
var roleColumns = []column[roleRow]{
	{name: "organizationIdentifier", value: func(r roleRow) string { return r.organization.OrganizationIdentifier }},
	{name: "organizationName", value: func(r roleRow) string { return r.organization.Name }},
	{name: "unitType", value: func(r roleRow) string { return r.organization.UnitType }},
	{name: "partyId", value: func(r roleRow) string { return partyID(r.organization.Party) }},
	{name: "partyUuid", value: func(r roleRow) string { return partyUUID(r.organization.Party) }},
	{name: "roleGroup", value: func(r roleRow) string { return r.group.Code }},
	{name: "roleGroupDescription", value: func(r roleRow) string { return r.group.Description }},
	{name: "role", value: func(r roleRow) string { return r.role.Code }},
	{name: "roleDescription", value: func(r roleRow) string { return r.role.Description }},
	{name: "personRole", value: func(r roleRow) string { return r.role.PersonRole }},
	{name: "holderType", value: func(r roleRow) string { return r.role.Holder.PartyType }},
	{name: "holderIdentifier", value: func(r roleRow) string { return r.role.Holder.Identifier }},
	{name: "holderName", value: func(r roleRow) string { return r.role.Holder.Name }},
	{name: "dateOfBirth", value: func(r roleRow) string { return r.role.Holder.DateOfBirth }},
	{name: "personStatus", value: func(r roleRow) string { return r.role.Holder.PersonStatus }},
	{name: "holderUnitType", value: func(r roleRow) string { return r.role.Holder.UnitType }},
	{name: "holderPartyId", value: func(r roleRow) string { return partyID(r.role.Holder.Party) }},
	{name: "holderPartyUuid", value: func(r roleRow) string { return partyUUID(r.role.Holder.Party) }},
	{name: "userId", value: func(r roleRow) string { return userID(r.role.Holder.Party) }},
	{name: "resigned", value: func(r roleRow) string { return strconv.FormatBool(r.role.Resigned) }},
	{name: "liabilityShare", value: func(r roleRow) string { return r.role.LiabilityShare }},
	{name: "text", value: func(r roleRow) string { return r.role.Text }},
}

// partyUUID gets the partyUuid of a party, or empty text when the party is
// missing.
func partyUUID(p *register.Party) string {
	if p == nil {
		return ""
	}
	return p.PartyUUID
}

// validate checks the flags before anything is fetched.
func (o *rolesOptions) validate() error {
	if len(o.organizationNumbers) == 0 {
		return fmt.Errorf("%w: give the organizations with --orgno", errs.Invalid)
	}
	for _, n := range o.organizationNumbers {
		if !parties.ValidOrganizationNumber(n) {
			return fmt.Errorf("%w: --orgno %q is not an organization number (9 digits)", errs.Invalid, n)
		}
	}
	if len(o.organizationNumbers) > parties.MaxCount {
		return fmt.Errorf("%w: --orgno can have at most %d organization numbers", errs.Invalid, parties.MaxCount)
	}
	return nil
}

func newRolesCmd() *cobra.Command {
	opts := &rolesOptions{}

	cmd := &cobra.Command{
		Use:   "roles",
		Short: "Show who has the roles in organizations",
		Long: `Show the roles in organizations in Enhetsregisteret, from Tenor: who is daglig
leder, styreleder, regnskapsfører and so on, resigned roles included. A role
is held by a person or by an organization. Persons get their name, date of
birth and status from Folkeregisteret, and organizations their name and unit
type from Enhetsregisteret, both in Tenor.

The organizations and the holders also get their parties in Register for
--env (partyId, partyUuid and userId) when they exist there. The roles are
shown either way.

JSON has each organization with its place, næringskode, stiftelsesdato and
statuses, and its roles in groups. Text and CSV have a line per role.

To see who leads an organization that holds a role, e.g. a regnskapsfører,
run the command again with its organization number.`,
		Example: `  testudo find roles --orgno 310343013
  testudo find roles --orgno 310343013,313490114 --format csv
  testudo find roles --orgno 310343013 --format csv --columns role,holderIdentifier,userId,holderPartyUuid
  testudo find roles --orgno 310343013 --format json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := opts.validate(); err != nil {
				return err
			}
			if err := validateOutput(opts.output, opts.jsonOutput, roleColumns, defaultRoleColumns); err != nil {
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
				return runRoles(cmd.Context(), c, reg, out, log, opts)
			})
		},
	}

	cmd.Flags().StringSliceVar(
		&opts.organizationNumbers, "orgno", nil,
		"Comma-separated organization numbers whose roles are shown",
	)
	cmd.Flags().BoolVar(
		&opts.jsonOutput, "json", false,
		"Print as JSON: each organization with its roles in groups",
	)
	cmd.Flags().StringVar(
		&opts.env, "env", defaultEnv,
		"Environment: at22, at23, tt02 or yt01 (section in the config file)",
	)
	addOutputFlags(cmd, &opts.output, defaultRoleColumns)

	return cmd
}

// runRoles writes the roles in the organizations to out and messages to log:
// the organization number, role, role text, holder and name per line, then
// any free text and "resigned" for resigned roles, or with --json each
// organization with its roles in groups. With --format csv the selected
// columns are written.
func runRoles(ctx context.Context, c *tenor.Client, reg *register.Client, out, log io.Writer, opts *rolesOptions) error {
	if reg == nil {
		return fmt.Errorf("%w: missing Register client", errs.Invalid)
	}
	format := opts.output.effectiveFormat(opts.jsonOutput)
	var columns []column[roleRow]
	if format == formatCSV {
		var err error
		if columns, err = selectColumns(roleColumns, opts.output.columns, defaultRoleColumns); err != nil {
			return err
		}
	}

	fmt.Fprintf(log, "Fetching the roles in %s from Tenor\n", strings.Join(opts.organizationNumbers, ", "))
	organizations, err := parties.FindOrganizationRoles(ctx, c, reg, opts.organizationNumbers, opts.env, log)
	if err != nil {
		return err
	}
	if len(organizations) == 0 {
		return fmt.Errorf("%w: Tenor has none of the organizations %s", errs.NotFound, strings.Join(opts.organizationNumbers, ", "))
	}

	switch format {
	case formatCSV:
		skipped, err := writeCSV(out, roleRows(organizations), columns)
		if skipped > 0 {
			fmt.Fprintf(log, "Skipped %d rows with missing values (e.g. a rule without a holder, a holder that does not exist in Register, or dateOfBirth for an organization).\n", skipped)
		}
		if err != nil {
			return err
		}
	case formatJSON:
		if err := writeJSON(out, organizations); err != nil {
			return err
		}
	default:
		writeRolesText(out, roleRows(organizations))
	}
	unit := "organizations"
	if len(organizations) == 1 {
		unit = "organization"
	}
	fmt.Fprintf(log, "-> %d roles in %d %s\n", parties.RoleCount(organizations), len(organizations), unit)
	return nil
}

// writeRolesText writes the organization number, role, role text, holder and
// name per line, then any free text and "resigned" for resigned roles.
func writeRolesText(out io.Writer, rows []roleRow) {
	for _, r := range rows {
		fields := []string{r.organization.OrganizationIdentifier, r.role.Code, r.role.Description, r.role.Holder.Identifier, r.role.Holder.Name}
		if r.role.Text != "" {
			fields = append(fields, r.role.Text)
		}
		if r.role.Resigned {
			fields = append(fields, "resigned")
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
