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
	// dead fetches persons who are dead in Folkeregisteret and Register.
	dead bool
	// verge fetches verges who have these roles for a ward, e.g. nav-pensjon.
	verge      []string
	name       bool
	jsonOutput bool
	env        string
	output     outputOptions
}

// defaultPersonColumns are the CSV columns without --columns.
var defaultPersonColumns = []string{"personIdentifier", "userId", "partyId", "partyUuid"}

// personColumns are the columns a person can be printed with in CSV. The names
// and values are the fields in Register (Party), except vergemaalType and
// vergeRoles. dateOfDeath is empty for persons who are alive. The ward columns
// are the person a verge was fetched with by --verge, and empty without it:
// wardPersonIdentifier, wardDisplayName, wardUserId, wardPartyId and
// wardPartyUuid from Register, vergemaalType from Folkeregisteret, e.g. voksen,
// and vergeRoles, the roles in --verge, comma-separated.
var personColumns = []column[parties.Person]{
	{name: "personIdentifier", value: func(p parties.Person) string { return p.PersonIdentifier }},
	{name: "userId", value: func(p parties.Person) string { return userID(&p.Party) }},
	{name: "partyId", value: func(p parties.Person) string { return partyID(&p.Party) }},
	{name: "partyUuid", value: func(p parties.Person) string { return p.PartyUUID }},
	{name: "displayName", value: func(p parties.Person) string { return p.DisplayName }},
	{name: "lastName", value: func(p parties.Person) string { return p.LastName }},
	{name: "firstName", value: func(p parties.Person) string { return p.FirstName }},
	{name: "dateOfDeath", value: func(p parties.Person) string { return p.DateOfDeath }},
	{name: "wardPersonIdentifier", value: func(p parties.Person) string { return wardOf(p).PersonIdentifier }},
	{name: "wardDisplayName", value: func(p parties.Person) string { return wardOf(p).DisplayName }},
	{name: "wardUserId", value: func(p parties.Person) string { return userID(wardPartyOf(p)) }},
	{name: "wardPartyId", value: func(p parties.Person) string { return partyID(wardPartyOf(p)) }},
	{name: "wardPartyUuid", value: func(p parties.Person) string { return wardOf(p).PartyUUID }},
	{name: "vergemaalType", value: func(p parties.Person) string { return wardOf(p).VergemaalType }},
	{name: "vergeRoles", value: func(p parties.Person) string { return strings.Join(wardOf(p).Roles, ",") }},
}

// wardOf is the ward a verge was fetched with, or an empty ward for other
// persons.
func wardOf(p parties.Person) parties.Ward {
	if p.Ward == nil {
		return parties.Ward{}
	}
	return *p.Ward
}

// wardPartyOf is the ward's party from Register, or nil for other persons.
func wardPartyOf(p parties.Person) *register.Party {
	if p.Ward == nil {
		return nil
	}
	return &p.Ward.Party
}

// vergeRoleList lists the verge roles for the help, one per line, with the
// names of their access packages lined up after them.
func vergeRoleList() string {
	width := 0
	for _, r := range parties.VergeRoles {
		width = max(width, len(r.Name))
	}
	var b strings.Builder
	for _, r := range parties.VergeRoles {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, r.Name, r.Package)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func newPersonsCmd() *cobra.Command {
	opts := &personsOptions{}

	cmd := &cobra.Command{
		Use:   "persons",
		Short: "Fetch test persons from Tenor",
		Long: `Fetch test persons from Tenor that exist in Register. Without flags they are
bosatt and 18 or older. --dead fetches persons who are dead, in both
Folkeregisteret and Register, of any age. --kql is your own Tenor query instead.

--verge fetches verges: persons who have a vergemål or fremtidsfullmakt for
another person, the ward, with the roles from Sivilrettsforvaltningen that
Access Management imports, e.g. nav-pensjon. With several comma-separated
roles, the verge has them all for the same ward. Each verge comes once, with
one ward, and both exist in Register. The ward columns describe the ward.

The roles for --verge, with what Altinn calls them:

` + vergeRoleList(),
		Example: `  testudo find persons --count 5
  testudo find persons --dead --count 5 --format csv --columns personIdentifier,userId,dateOfDeath
  testudo find persons --verge nav-pensjon --count 5 --format csv --columns personIdentifier,userId,wardPersonIdentifier,wardPartyUuid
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
	cmd.Flags().BoolVar(
		&opts.dead, "dead", false,
		"Fetch persons who are dead in Folkeregisteret and Register",
	)
	cmd.Flags().StringSliceVar(
		&opts.verge, "verge", nil,
		"Fetch verges with these comma-separated roles for a ward, from the list above",
	)
	cmd.Flags().BoolVar(
		&opts.name, "name", false,
		"Print the name (displayName in Register) next to the fødselsnummer",
	)
	cmd.Flags().BoolVar(
		&opts.jsonOutput, "json", false,
		"Print the full kildedata and the party from Register as JSON",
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
	if o.dead && o.kql != "" {
		return fmt.Errorf("%w: --dead and --kql cannot be used together", errs.Invalid)
	}
	if len(o.verge) > 0 && (o.dead || o.kql != "") {
		return fmt.Errorf("%w: --verge cannot be used with --dead or --kql", errs.Invalid)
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
	var columns []column[parties.Person]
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
			fmt.Fprintf(log, "Skipped %d persons with missing values (e.g. without a user, or ward columns without --verge).\n", skipped)
		}
		return err
	case formatJSON:
		return writeJSON(out, persons)
	}
	writePersonsText(out, persons, opts.name)
	return nil
}

// findPersons fetches the persons for --kql or --dead, or the default ones.
func findPersons(ctx context.Context, c *tenor.Client, reg *register.Client, log io.Writer, opts *personsOptions) ([]parties.Person, error) {
	kql := opts.kql
	switch {
	case opts.dead:
		fmt.Fprintf(log, "Fetching %d dead person(s) from Tenor with KQL: %s\n", opts.count, parties.DeadPersonKQL())
	case kql == "":
		kql = parties.DefaultPersonKQL(time.Now())
		fallthrough
	default:
		fmt.Fprintf(log, "Fetching %d person(s) from Tenor with KQL: %s\n", opts.count, kql)
	}

	persons, err := parties.FindPersons(ctx, c, reg, kql, opts.dead, opts.count, opts.env, log)
	if err != nil {
		return nil, err
	}
	if len(persons) == 0 && opts.dead {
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
	fmt.Fprintf(log, "Fetching %d verge(s) with %s from Tenor through the wards, with KQL: %s\n", opts.count, strings.Join(opts.verge, ","), parties.VergeKQL(roles))
	verges, err := parties.FindVerges(ctx, c, reg, roles, opts.count, opts.env, log)
	if err != nil {
		return nil, err
	}
	if len(verges) == 0 {
		return nil, fmt.Errorf("%w: no verges with %s who exist in Register for %s, with their wards", errs.NotFound, strings.Join(opts.verge, ","), opts.env)
	}
	return verges, nil
}

// writePersonsText writes one fødselsnummer per line, with the name after it
// with name, and then the ward's when the person is a verge.
func writePersonsText(out io.Writer, persons []parties.Person, name bool) {
	for _, p := range persons {
		fields := []string{p.PersonIdentifier}
		if name {
			fields = append(fields, p.DisplayName)
		}
		if p.Ward != nil {
			fields = append(fields, p.Ward.PersonIdentifier)
			if name {
				fields = append(fields, p.Ward.DisplayName)
			}
		}
		fmt.Fprintln(out, strings.Join(fields, "\t"))
	}
}
