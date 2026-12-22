package find

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/clients"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
)

func newPersonsCmd() *cobra.Command {
	opts := &finder.PersonsOptions{}

	cmd := &cobra.Command{
		Use:   "persons",
		Short: "Fetch test persons from Tenor",
		Long: `Fetch test persons from Tenor that exist in Register. Without flags they have
personstatus bosatt and are 18 or older. --personstatus doed fetches persons
who are dead, in both Folkeregisteret and Register, of any age. --kql is your
own Tenor query instead.

--without-roles leaves out persons who have a role in Enhetsregisteret, such as
daglig leder, styremedlem or innehaver of an ENK. It fetches private persons
who represent no organization.

--verge fetches verges: persons who have a vergemål or fremtidsfullmakt for
another person, with the roles from Sivilrettsforvaltningen (source cra in
Register) that Access Management imports, e.g. nav-pensjon. With several
comma-separated roles, the verge has them all from the same person. Each verge
comes once, and both exist in Register. In JSON each role is in externalRoles,
from the person the verge has it for, and the externalRoles.from columns
describe that person.`,
		Example: `  testudo find persons --count 5
  testudo find persons --personstatus doed --count 5 --format csv --columns party.personIdentifier,party.user.userId,party.dateOfDeath
  testudo find persons --without-roles --count 1000 --env tt02 --format json
  testudo find persons --verge nav-pensjon --count 5 --format csv --columns party.personIdentifier,party.user.userId,externalRoles.from.party.personIdentifier,externalRoles.from.party.partyUuid
  testudo find persons --verge skatteetaten-skatt,bank-representasjon-dagligbank --count 5 --name`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := opts.Validate(); err != nil {
				return err
			}
			if err := opts.Output.Validate(opts.JSONOutput, finder.PersonColumns, finder.DefaultPersonColumns); err != nil {
				return err
			}
			// Register is set up before Tenor, so configuration errors come
			// before we fetch anything.
			reg, err := clients.NewRegister(opts.Env)
			if err != nil {
				return err
			}
			c, err := clients.NewTenor()
			if err != nil {
				return err
			}
			log := cmd.ErrOrStderr()
			return output.WithOutFile(opts.Output.Out, cmd.OutOrStdout(), log, func(out io.Writer) error {
				return finder.RunPersons(cmd.Context(), c, reg, out, log, opts)
			})
		},
	}

	cmd.Flags().IntVar(
		&opts.Count, "count", 1,
		fmt.Sprintf("Number of persons to fetch, at most %d", parties.MaxCount),
	)
	cmd.Flags().StringVar(
		&opts.KQL, "kql", "",
		"Custom KQL (default: personstatus bosatt, 18 or older)",
	)
	cmd.Flags().StringVar(
		&opts.Personstatus, "personstatus", "",
		"personstatus in Folkeregisteret: bosatt, or doed for persons who are dead in Folkeregisteret and Register (default: bosatt)",
	)
	cmd.Flags().BoolVar(
		&opts.WithoutRoles, "without-roles", false,
		"Only persons without a role in Enhetsregisteret, who represent no organization",
	)
	cmd.Flags().StringSliceVar(
		&opts.Verge, "verge", nil,
		"Fetch verges with these comma-separated roles from the same person (source cra in Register): "+parties.VergeRoleNames(),
	)
	cmd.Flags().BoolVar(
		&opts.Name, "name", false,
		"Print the name (displayName in Register) next to the fødselsnummer",
	)
	cmd.Flags().BoolVar(
		&opts.JSONOutput, "json", false,
		"Print as JSON: each person's document in Folkeregisterperson from Tenor, with the party in Register under party",
	)
	cmd.Flags().StringVar(
		&opts.Env, "env", config.DefaultEnv,
		"Environment: at22, at23, tt02 or yt01 (section in the config file)",
	)
	addOutputFlags(cmd, &opts.Output, finder.DefaultPersonColumns)

	return cmd
}
