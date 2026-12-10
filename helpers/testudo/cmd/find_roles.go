package cmd

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/freg"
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
	organization *parties.Organization
	group        *parties.Rollegruppe
	role         *parties.Rolle
}

// MarshalJSON gives the row as the organization in the JSON output with only
// this role, in its group, so the CSV columns are paths in that JSON.
func (r roleRow) MarshalJSON() ([]byte, error) {
	o := *r.organization
	o.Rollegrupper = []parties.Rollegruppe{{Fritekst: r.group.Fritekst, Type: r.group.Type, Roller: []parties.Rolle{*r.role}}}
	return json.Marshal(o)
}

// roleRows gives a row per role in the organizations, in Tenor's order.
func roleRows(organizations []parties.Organization) []roleRow {
	var rows []roleRow
	for i := range organizations {
		o := &organizations[i]
		for j := range o.Rollegrupper {
			g := &o.Rollegrupper[j]
			for k := range g.Roller {
				rows = append(rows, roleRow{organization: o, group: g, role: &g.Roller[k]})
			}
		}
	}
	return rows
}

// defaultRoleColumns are the CSV columns without --columns. They have a value
// for every role a person holds who exists in Register, so a rule, e.g. a
// signatur, and a role an organization holds are left out.
var defaultRoleColumns = []string{
	"organisasjonsnummer",
	"rollegrupper.roller.type.kode",
	"rollegrupper.roller.person.foedselsnummer",
	"rollegrupper.roller.person.party.user.userId",
}

// roleColumns are the columns a role can be printed with in CSV, a row per role
// in rollegrupper[].roller[]. A column is the path to its value in the JSON
// (--format json), so the names are Tenor's, and Register's under party and
// role. The organization's own columns are the organization the role is in.
// rollegrupper.fritekst is the group's free text, e.g. "Styret i fellesskap"
// for a signatur that is a rule rather than a holder. role.identifier is the
// role in Register, e.g. styreleder for LEDE. A role a person holds has
// person, with the person's party in Register, and one an organization holds
// has virksomhet, with the organization's party.
var roleColumns = []string{
	"organisasjonsnummer",
	"navn",
	"organisasjonsform.kode",
	"party.partyId",
	"party.partyUuid",
	"rollegrupper.type.kode",
	"rollegrupper.type.beskrivelse",
	"rollegrupper.fritekst.plassering",
	"rollegrupper.fritekst.tekst",
	"rollegrupper.roller.type.kode",
	"rollegrupper.roller.type.beskrivelse",
	"rollegrupper.roller.role.identifier",
	"rollegrupper.roller.fratraadt",
	"rollegrupper.roller.ansvarsandel",
	"rollegrupper.roller.person.foedselsnummer",
	"rollegrupper.roller.person.party.displayName",
	"rollegrupper.roller.person.party.dateOfBirth",
	"rollegrupper.roller.person.party.user.userId",
	"rollegrupper.roller.person.party.partyId",
	"rollegrupper.roller.person.party.partyUuid",
	"rollegrupper.roller.virksomhet.organisasjonsnummer",
	"rollegrupper.roller.virksomhet.navn",
	"rollegrupper.roller.virksomhet.organisasjonsform.kode",
	"rollegrupper.roller.virksomhet.party.displayName",
	"rollegrupper.roller.virksomhet.party.partyId",
	"rollegrupper.roller.virksomhet.party.partyUuid",
}

// holderName is the current name in Folkeregisterperson of the person who
// holds a role, or the navn in Enhetsregisteret of the organization, and the
// displayName in Register when Tenor does not have the holder.
func holderName(r *parties.Rolle) string {
	if p := r.Person.Person; p != nil {
		if p.Folkeregisterperson != nil && len(p.Navn) > 0 {
			i := max(slices.IndexFunc(p.Navn, func(n freg.Folkeregisterpersonnavn) bool { return n.ErGjeldende }), 0)
			n := p.Navn[i]
			return oneLine(strings.Join([]string{n.Fornavn, n.Mellomnavn, n.Etternavn}, " "))
		}
		return personPartyOf(p).DisplayName
	}
	if o := r.Virksomhet.Organization; o != nil {
		if o.Enhet != nil && o.Navn != "" {
			return oneLine(o.Navn)
		}
		return organizationPartyOf(o).DisplayName
	}
	return ""
}

// plassering and tekst pick a field of a free text entry in Enhetsregisteret.
func plassering(f brreg.Fritekst) string { return f.Plassering }
func tekst(f brreg.Fritekst) string      { return f.Tekst }

// joinFritekst joins a field of the free text entries with "; ", leaving out
// empty ones.
func joinFritekst(entries []brreg.Fritekst, field func(brreg.Fritekst) string) string {
	var texts []string
	for _, f := range entries {
		if s := oneLine(field(f)); s != "" {
			texts = append(texts, s)
		}
	}
	return strings.Join(texts, "; ")
}

// validate checks the flags before anything is fetched.
func (o *rolesOptions) validate() error {
	if len(o.organizationNumbers) == 0 {
		return fmt.Errorf("%w: give the organizations with --organisasjonsnummer", errs.Invalid)
	}
	for _, n := range o.organizationNumbers {
		if !parties.ValidOrganizationNumber(n) {
			return fmt.Errorf("%w: --organisasjonsnummer %q is not an organization number (9 digits)", errs.Invalid, n)
		}
	}
	if len(o.organizationNumbers) > parties.MaxCount {
		return fmt.Errorf("%w: --organisasjonsnummer can have at most %d organization numbers", errs.Invalid, parties.MaxCount)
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

JSON has each organization's document in Enhetsregisteret from Tenor, with
the rollegrupper as Tenor has them. Each role has the role in Register for
its code, e.g. styreleder for LEDE, and its holder in person or virksomhet,
as in Enhetsregisteret, with the person's document in Folkeregisterperson or
the organization's in Enhetsregisteret, and the party in Register under
party. Text and CSV have a line per role.

To see who leads an organization that holds a role, e.g. a regnskapsfører,
run the command again with its organization number.`,
		Example: `  testudo find roles --organisasjonsnummer 310343013
  testudo find roles --organisasjonsnummer 310343013,313490114 --format csv
  testudo find roles --organisasjonsnummer 310343013 --format csv --columns rollegrupper.roller.role.identifier,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId,rollegrupper.roller.person.party.partyUuid
  testudo find roles --organisasjonsnummer 310343013 --format json`,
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
		&opts.organizationNumbers, "organisasjonsnummer", nil,
		"Comma-separated organization numbers whose roles are shown",
	)
	cmd.Flags().BoolVar(
		&opts.jsonOutput, "json", false,
		"Print as JSON: each organization's document in Enhetsregisteret, with the holder of each role in its person or virksomhet",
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
// organization with its rollegrupper and holders. With --format csv the selected
// columns are written.
func runRoles(ctx context.Context, c *tenor.Client, reg *register.Client, out, log io.Writer, opts *rolesOptions) error {
	if reg == nil {
		return fmt.Errorf("%w: missing Register client", errs.Invalid)
	}
	format := opts.output.effectiveFormat(opts.jsonOutput)
	var columns []column
	if format == formatCSV {
		var err error
		if columns, err = selectColumns(roleColumns, opts.output.columns, defaultRoleColumns); err != nil {
			return err
		}
	}

	fmt.Fprintf(log, "Fetching the roles in %s from Tenor\n", strings.Join(opts.organizationNumbers, ", "))
	organizations, err := parties.FindErRoles(ctx, c, reg, opts.organizationNumbers, opts.env, log)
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
			fmt.Fprintf(log, "Skipped %d rows with missing values (e.g. a rule without a holder, a holder that does not exist in Register, or person columns for a role an organization holds).\n", skipped)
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
	fmt.Fprintf(log, "-> %d roles in %d %s\n", parties.ErRoleCount(organizations), len(organizations), unit)
	return nil
}

// writeRolesText writes the organization number, role, role text, holder and
// name per line, then any free text and "resigned" for resigned roles.
func writeRolesText(out io.Writer, rows []roleRow) {
	for _, r := range rows {
		code, description, text := r.role.Type.Kode, r.role.Type.Beskrivelse, ""
		if code == "" {
			// A rule rather than a holder, e.g. that the board signs
			// jointly, is a role without a type, with the text in the group.
			code, description = r.group.Type.Kode, r.group.Type.Beskrivelse
			text = strings.Join(slices.DeleteFunc([]string{joinFritekst(r.group.Fritekst, plassering), joinFritekst(r.group.Fritekst, tekst)}, func(s string) bool { return s == "" }), "; ")
		}
		holder := cmp.Or(r.role.Person.Foedselsnummer, r.role.Virksomhet.Organisasjonsnummer)
		fields := []string{enhetOf(r.organization).Organisasjonsnummer, code, description, holder, holderName(r.role)}
		if text != "" {
			fields = append(fields, text)
		}
		if r.role.Fratraadt == "J" {
			fields = append(fields, "resigned")
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
