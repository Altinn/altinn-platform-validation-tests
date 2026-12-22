package finder

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// PersonsOptions are the flags of testudo find persons.
type PersonsOptions struct {
	Count int
	KQL   string
	// Personstatus is the personstatus in Folkeregisteret: empty or bosatt
	// for the default persons, or doed for persons who are dead in both
	// Folkeregisteret and Register.
	Personstatus string
	// WithoutRoles keeps only persons without a role in Enhetsregisteret.
	WithoutRoles bool
	// Verge fetches verges who have these roles for a ward, e.g. nav-pensjon.
	Verge      []string
	Name       bool
	JSONOutput bool
	Env        string
	Output     output.Options
}

// DefaultPersonColumns are the CSV columns without --columns.
var DefaultPersonColumns = []string{"party.personIdentifier", "party.user.userId", "party.partyId", "party.partyUuid"}

// PersonColumns are the columns a person can be printed with in CSV. A column
// is the path to its value in the JSON (--format json): party is the person in
// Register, and externalRoles the roles a verge has from the ward, with
// --verge. party.dateOfDeath is empty for persons who are alive.
var PersonColumns = []string{
	"party.personIdentifier",
	"party.user.userId",
	"party.partyId",
	"party.partyUuid",
	"party.displayName",
	"party.lastName",
	"party.firstName",
	"party.dateOfDeath",
	"externalRoles.role.identifier",
	"externalRoles.from.party.personIdentifier",
	"externalRoles.from.party.displayName",
	"externalRoles.from.party.user.userId",
	"externalRoles.from.party.partyId",
	"externalRoles.from.party.partyUuid",
}

// wardOf is the person a verge was fetched with by --verge, whom the verge's
// roles are from, or nil for other persons.
func wardOf(p parties.Person) *parties.Person {
	for _, r := range p.ExternalRoles {
		if ward, ok := r.From.(*parties.Person); ok {
			return ward
		}
	}
	return nil
}

// Validate checks the flags before anything is fetched.
func (o *PersonsOptions) Validate() error {
	if o.Count < 1 {
		return fmt.Errorf("%w: --count must be at least 1", errs.Invalid)
	}
	if !slices.Contains([]string{"", tenor.PersonstatusBosatt, tenor.PersonstatusDoed}, o.Personstatus) {
		return fmt.Errorf("%w: unknown --personstatus %q, use %s or %s", errs.Invalid, o.Personstatus, tenor.PersonstatusBosatt, tenor.PersonstatusDoed)
	}
	if o.Personstatus != "" && o.KQL != "" {
		return fmt.Errorf("%w: --personstatus and --kql cannot be used together", errs.Invalid)
	}
	if o.WithoutRoles && (o.Personstatus == tenor.PersonstatusDoed || o.KQL != "" || len(o.Verge) > 0) {
		return fmt.Errorf("%w: --without-roles cannot be used with --personstatus %s, --kql or --verge", errs.Invalid, tenor.PersonstatusDoed)
	}
	if len(o.Verge) > 0 && (o.Personstatus != "" || o.KQL != "") {
		return fmt.Errorf("%w: --verge cannot be used with --personstatus or --kql", errs.Invalid)
	}
	_, err := vergeRoles(o.Verge)
	return err
}

// vergeRoles looks up the roles in --verge.
func vergeRoles(names []string) ([]parties.VergeRole, error) {
	roles := make([]parties.VergeRole, 0, len(names))
	for i, name := range names {
		if name == "" {
			return nil, fmt.Errorf("%w: --verge has an empty role in the list", errs.Invalid)
		}
		role, err := parties.FindVergeRole(name)
		if err != nil {
			return nil, fmt.Errorf("%w: unknown --verge role %q, use one of %s", errs.Invalid, name, parties.VergeRoleNames())
		}
		if slices.Contains(names[:i], name) {
			return nil, fmt.Errorf("%w: --verge has %q more than once", errs.Invalid, name)
		}
		roles = append(roles, role)
	}
	return roles, nil
}

// RunPersons writes the persons to out and messages to log, as in the TS
// version: one fødselsnummer per line, fødselsnummer and name with --name, or
// JSON with --json. Only persons that exist in Register (reg) are included.
// With --format csv the selected columns are written.
func RunPersons(ctx context.Context, c *tenor.Client, reg *register.Client, out, log io.Writer, opts *PersonsOptions) error {
	if reg == nil {
		return fmt.Errorf("%w: missing Register client", errs.Invalid)
	}
	format := opts.Output.EffectiveFormat(opts.JSONOutput)
	var columns []output.Column
	if format == output.FormatCSV {
		var err error
		if columns, err = output.SelectColumns(PersonColumns, opts.Output.Columns, DefaultPersonColumns); err != nil {
			return err
		}
	}

	var persons []parties.Person
	var err error
	if len(opts.Verge) > 0 {
		persons, err = findVerges(ctx, c, reg, log, opts)
	} else {
		persons, err = findPersons(ctx, c, reg, log, opts)
	}
	if err != nil {
		return err
	}
	if len(persons) < opts.Count {
		fmt.Fprintf(log, "Warning: found only %d of %d requested persons.\n", len(persons), opts.Count)
	}

	switch format {
	case output.FormatCSV:
		skipped, err := output.WriteCSV(out, persons, columns)
		if skipped > 0 {
			fmt.Fprintf(log, "Skipped %d persons with missing values (e.g. without a user, or externalRoles columns without --verge).\n", skipped)
		}
		return err
	case output.FormatJSON:
		return output.WriteJSON(out, persons)
	}
	writePersonsText(out, persons, opts.Name)
	return nil
}

// findPersons fetches the persons for --kql, --personstatus or
// --without-roles, or the default ones.
func findPersons(ctx context.Context, c *tenor.Client, reg *register.Client, log io.Writer, opts *PersonsOptions) ([]parties.Person, error) {
	kql := opts.KQL
	dead := opts.Personstatus == tenor.PersonstatusDoed
	switch {
	case dead:
		fmt.Fprintf(log, "Fetching %d dead person(s) from Tenor with KQL: %s\n", opts.Count, parties.DeadPersonKQL())
	case opts.WithoutRoles:
		kql = parties.PersonWithoutRolesKQL(time.Now())
		fmt.Fprintf(log, "Fetching %d person(s) without roles in Enhetsregisteret from Tenor with KQL: %s\n", opts.Count, kql)
	case kql == "":
		kql = parties.DefaultPersonKQL(time.Now())
		fallthrough
	default:
		fmt.Fprintf(log, "Fetching %d person(s) from Tenor with KQL: %s\n", opts.Count, kql)
	}

	persons, err := parties.FindPersons(ctx, c, reg, kql, dead, opts.Count, opts.Env, log)
	if err != nil {
		return nil, err
	}
	if len(persons) == 0 && dead {
		return nil, fmt.Errorf("%w: no persons who are dead in both Tenor and Register for %s", errs.NotFound, opts.Env)
	}
	if len(persons) == 0 {
		return nil, fmt.Errorf("%w: no matches that exist in Register for %s", errs.NotFound, opts.Env)
	}
	return persons, nil
}

// findVerges fetches the verges for --verge.
func findVerges(ctx context.Context, c *tenor.Client, reg *register.Client, log io.Writer, opts *PersonsOptions) ([]parties.Person, error) {
	roles, err := vergeRoles(opts.Verge)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(log, "Fetching %d verge(s) with %s from Tenor through the persons with a vergemål, with KQL: %s\n", opts.Count, strings.Join(opts.Verge, ","), parties.VergeKQL(roles))
	verges, err := parties.FindVerges(ctx, c, reg, roles, opts.Count, opts.Env, log)
	if err != nil {
		return nil, err
	}
	if len(verges) == 0 {
		return nil, fmt.Errorf("%w: no verges with %s who exist in Register for %s, with the person the roles are from", errs.NotFound, strings.Join(opts.Verge, ","), opts.Env)
	}
	return verges, nil
}

// writePersonsText writes one fødselsnummer per line, with the name after it
// with name, and then the ward's when the person is a verge.
func writePersonsText(out io.Writer, persons []parties.Person, name bool) {
	for _, p := range persons {
		party := personPartyOf(&p)
		fields := []string{party.PersonIdentifier}
		if name {
			fields = append(fields, party.DisplayName)
		}
		if ward := wardOf(p); ward != nil {
			fields = append(fields, personPartyOf(ward).PersonIdentifier)
			if name {
				fields = append(fields, personPartyOf(ward).DisplayName)
			}
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
