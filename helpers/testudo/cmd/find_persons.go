package cmd

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

type personsOptions struct {
	count int
	kql   string
	// personstatus is the personstatus in Folkeregisteret: empty or bosatt
	// for the default persons, or doed for persons who are dead in both
	// Folkeregisteret and Register.
	personstatus string
	// verge fetches verges who have these roles for a ward, e.g. nav-pensjon.
	verge      []string
	name       bool
	jsonOutput bool
	env        string
	output     outputOptions
}

// defaultPersonColumns are the CSV columns without --columns.
var defaultPersonColumns = []string{"party.personIdentifier", "party.user.userId", "party.partyId", "party.partyUuid"}

// personColumns are the columns a person can be printed with in CSV. A column
// is the path to its value in the JSON (--format json): party is the person in
// Register, and externalRoles the roles a verge has from the ward, with
// --verge. party.dateOfDeath is empty for persons who are alive.
var personColumns = []string{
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

func newPersonsCmd() *cobra.Command {
	opts := &personsOptions{}

	cmd := &cobra.Command{
		Use:   "persons",
		Short: "Fetch test persons from Tenor",
		Long: `Fetch test persons from Tenor that exist in Register. Without flags they have
personstatus bosatt and are 18 or older. --personstatus doed fetches persons
who are dead, in both Folkeregisteret and Register, of any age. --kql is your
own Tenor query instead.

--verge fetches verges: persons who have a vergemål or fremtidsfullmakt for
another person, with the roles from Sivilrettsforvaltningen (source cra in
Register) that Access Management imports, e.g. nav-pensjon. With several
comma-separated roles, the verge has them all from the same person. Each verge
comes once, and both exist in Register. In JSON each role is in externalRoles,
from the person the verge has it for, and the externalRoles.from columns
describe that person.`,
		Example: `  testudo find persons --count 5
  testudo find persons --personstatus doed --count 5 --format csv --columns party.personIdentifier,party.user.userId,party.dateOfDeath
  testudo find persons --verge nav-pensjon --count 5 --format csv --columns party.personIdentifier,party.user.userId,externalRoles.from.party.personIdentifier,externalRoles.from.party.partyUuid
  testudo find persons --verge skatteetaten-skatt,bank-representasjon-dagligbank --count 5 --name`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := opts.validate(); err != nil {
				return err
			}
			if err := validateOutput(opts.output, opts.jsonOutput, personColumns, defaultPersonColumns); err != nil {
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
				return runPersons(cmd.Context(), c, reg, out, log, opts)
			})
		},
	}

	cmd.Flags().IntVar(
		&opts.count, "count", 1,
		fmt.Sprintf("Number of persons to fetch, at most %d", parties.MaxCount),
	)
	cmd.Flags().StringVar(
		&opts.kql, "kql", "",
		"Custom KQL (default: personstatus bosatt, 18 or older)",
	)
	cmd.Flags().StringVar(
		&opts.personstatus, "personstatus", "",
		"personstatus in Folkeregisteret: bosatt, or doed for persons who are dead in Folkeregisteret and Register (default: bosatt)",
	)
	cmd.Flags().StringSliceVar(
		&opts.verge, "verge", nil,
		"Fetch verges with these comma-separated roles from the same person (source cra in Register): "+parties.VergeRoleNames(),
	)
	cmd.Flags().BoolVar(
		&opts.name, "name", false,
		"Print the name (displayName in Register) next to the fødselsnummer",
	)
	cmd.Flags().BoolVar(
		&opts.jsonOutput, "json", false,
		"Print as JSON: each person's document in Folkeregisterperson from Tenor, with the party in Register under party",
	)
	cmd.Flags().StringVar(
		&opts.env, "env", defaultEnv,
		"Environment: at22, at23, tt02 or yt01 (section in the config file)",
	)
	addOutputFlags(cmd, &opts.output, defaultPersonColumns)

	return cmd
}

// validate checks the flags before anything is fetched.
func (o *personsOptions) validate() error {
	if o.count < 1 {
		return fmt.Errorf("%w: --count must be at least 1", errs.Invalid)
	}
	if !slices.Contains([]string{"", tenor.PersonstatusBosatt, tenor.PersonstatusDoed}, o.personstatus) {
		return fmt.Errorf("%w: unknown --personstatus %q, use %s or %s", errs.Invalid, o.personstatus, tenor.PersonstatusBosatt, tenor.PersonstatusDoed)
	}
	if o.personstatus != "" && o.kql != "" {
		return fmt.Errorf("%w: --personstatus and --kql cannot be used together", errs.Invalid)
	}
	if len(o.verge) > 0 && (o.personstatus != "" || o.kql != "") {
		return fmt.Errorf("%w: --verge cannot be used with --personstatus or --kql", errs.Invalid)
	}
	_, err := vergeRoles(o.verge)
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

// runPersons writes the persons to out and messages to log, as in the TS
// version: one fødselsnummer per line, fødselsnummer and name with --name, or
// JSON with --json. Only persons that exist in Register (reg) are included.
// With --format csv the selected columns are written.
func runPersons(ctx context.Context, c *tenor.Client, reg *register.Client, out, log io.Writer, opts *personsOptions) error {
	if reg == nil {
		return fmt.Errorf("%w: missing Register client", errs.Invalid)
	}
	format := opts.output.effectiveFormat(opts.jsonOutput)
	var columns []column
	if format == formatCSV {
		var err error
		if columns, err = selectColumns(personColumns, opts.output.columns, defaultPersonColumns); err != nil {
			return err
		}
	}

	var persons []parties.Person
	var err error
	if len(opts.verge) > 0 {
		persons, err = findVerges(ctx, c, reg, log, opts)
	} else {
		persons, err = findPersons(ctx, c, reg, log, opts)
	}
	if err != nil {
		return err
	}
	if len(persons) < opts.count {
		fmt.Fprintf(log, "Warning: found only %d of %d requested persons.\n", len(persons), opts.count)
	}

	switch format {
	case formatCSV:
		skipped, err := writeCSV(out, persons, columns)
		if skipped > 0 {
			fmt.Fprintf(log, "Skipped %d persons with missing values (e.g. without a user, or externalRoles columns without --verge).\n", skipped)
		}
		return err
	case formatJSON:
		return writeJSON(out, persons)
	}
	writePersonsText(out, persons, opts.name)
	return nil
}

// findPersons fetches the persons for --kql or --personstatus, or the
// default ones.
func findPersons(ctx context.Context, c *tenor.Client, reg *register.Client, log io.Writer, opts *personsOptions) ([]parties.Person, error) {
	kql := opts.kql
	dead := opts.personstatus == tenor.PersonstatusDoed
	switch {
	case dead:
		fmt.Fprintf(log, "Fetching %d dead person(s) from Tenor with KQL: %s\n", opts.count, parties.DeadPersonKQL())
	case kql == "":
		kql = parties.DefaultPersonKQL(time.Now())
		fallthrough
	default:
		fmt.Fprintf(log, "Fetching %d person(s) from Tenor with KQL: %s\n", opts.count, kql)
	}

	persons, err := parties.FindPersons(ctx, c, reg, kql, dead, opts.count, opts.env, log)
	if err != nil {
		return nil, err
	}
	if len(persons) == 0 && dead {
		return nil, fmt.Errorf("%w: no persons who are dead in both Tenor and Register for %s", errs.NotFound, opts.env)
	}
	if len(persons) == 0 {
		return nil, fmt.Errorf("%w: no matches that exist in Register for %s", errs.NotFound, opts.env)
	}
	return persons, nil
}

// findVerges fetches the verges for --verge.
func findVerges(ctx context.Context, c *tenor.Client, reg *register.Client, log io.Writer, opts *personsOptions) ([]parties.Person, error) {
	roles, err := vergeRoles(opts.verge)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(log, "Fetching %d verge(s) with %s from Tenor through the persons with a vergemål, with KQL: %s\n", opts.count, strings.Join(opts.verge, ","), parties.VergeKQL(roles))
	verges, err := parties.FindVerges(ctx, c, reg, roles, opts.count, opts.env, log)
	if err != nil {
		return nil, err
	}
	if len(verges) == 0 {
		return nil, fmt.Errorf("%w: no verges with %s who exist in Register for %s, with the person the roles are from", errs.NotFound, strings.Join(opts.verge, ","), opts.env)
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
