package finder

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/freg"
)

// RolesOptions are the flags of testudo find roles.
type RolesOptions struct {
	// OrganizationNumbers are the organizations whose roles are shown.
	OrganizationNumbers []string
	JSONOutput          bool
	Env                 string
	Output              output.Options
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

// DefaultRoleColumns are the CSV columns without --columns. They have a value
// for every role a person holds who exists in Register, so a rule, e.g. a
// signatur, and a role an organization holds are left out.
var DefaultRoleColumns = []string{
	"organisasjonsnummer",
	"rollegrupper.roller.type.kode",
	"rollegrupper.roller.person.foedselsnummer",
	"rollegrupper.roller.person.party.user.userId",
}

// RoleColumns are the columns a role can be printed with in CSV, a row per role
// in rollegrupper[].roller[]. A column is the path to its value in the JSON
// (--format json), so the names are Tenor's, and Register's under party and
// role. The organization's own columns are the organization the role is in.
// rollegrupper.fritekst is the group's free text, e.g. "Styret i fellesskap"
// for a signatur that is a rule rather than a holder. role.identifier is the
// role in Register, e.g. styreleder for LEDE. A role a person holds has
// person, with the person's party in Register, and one an organization holds
// has virksomhet, with the organization's party.
var RoleColumns = []string{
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
			return output.OneLine(strings.Join([]string{n.Fornavn, n.Mellomnavn, n.Etternavn}, " "))
		}
		return personPartyOf(p).DisplayName
	}
	if o := r.Virksomhet.Organization; o != nil {
		if o.Enhet != nil && o.Navn != "" {
			return output.OneLine(o.Navn)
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
		if s := output.OneLine(field(f)); s != "" {
			texts = append(texts, s)
		}
	}
	return strings.Join(texts, "; ")
}

// Validate checks the flags before anything is fetched.
func (o *RolesOptions) Validate() error {
	if len(o.OrganizationNumbers) == 0 {
		return fmt.Errorf("%w: give the organizations with --organisasjonsnummer", errs.Invalid)
	}
	for _, n := range o.OrganizationNumbers {
		if !parties.ValidOrganizationNumber(n) {
			return fmt.Errorf("%w: --organisasjonsnummer %q is not an organization number (9 digits)", errs.Invalid, n)
		}
	}
	if len(o.OrganizationNumbers) > parties.MaxCount {
		return fmt.Errorf("%w: --organisasjonsnummer can have at most %d organization numbers", errs.Invalid, parties.MaxCount)
	}
	return nil
}

// RunRoles writes the roles in the organizations to out and messages to log:
// the organization number, role, role text, holder and name per line, then
// any free text and "resigned" for resigned roles, or with --json each
// organization with its rollegrupper and holders. With --format csv the selected
// columns are written.
func RunRoles(ctx context.Context, c *tenor.Client, reg *register.Client, out, log io.Writer, opts *RolesOptions) error {
	if reg == nil {
		return fmt.Errorf("%w: missing Register client", errs.Invalid)
	}
	format := opts.Output.EffectiveFormat(opts.JSONOutput)
	var columns []output.Column
	if format == output.FormatCSV {
		var err error
		if columns, err = output.SelectColumns(RoleColumns, opts.Output.Columns, DefaultRoleColumns); err != nil {
			return err
		}
	}

	fmt.Fprintf(log, "Fetching the roles in %s from Tenor\n", strings.Join(opts.OrganizationNumbers, ", "))
	organizations, err := parties.FindErRoles(ctx, c, reg, opts.OrganizationNumbers, opts.Env, log)
	if err != nil {
		return err
	}
	if len(organizations) == 0 {
		return fmt.Errorf("%w: Tenor has none of the organizations %s", errs.NotFound, strings.Join(opts.OrganizationNumbers, ", "))
	}

	switch format {
	case output.FormatCSV:
		skipped, err := output.WriteCSV(out, roleRows(organizations), columns)
		if skipped > 0 {
			fmt.Fprintf(log, "Skipped %d rows with missing values (e.g. a rule without a holder, a holder that does not exist in Register, or person columns for a role an organization holds).\n", skipped)
		}
		if err != nil {
			return err
		}
	case output.FormatJSON:
		if err := output.WriteJSON(out, organizations); err != nil {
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
