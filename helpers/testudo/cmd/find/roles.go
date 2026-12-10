package find

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/clients"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
)

func newRolesCmd() *cobra.Command {
	opts := &finder.RolesOptions{}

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
			if err := opts.Validate(); err != nil {
				return err
			}
			if err := opts.Output.Validate(opts.JSONOutput, finder.RoleColumns, finder.DefaultRoleColumns); err != nil {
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
				return finder.RunRoles(cmd.Context(), c, reg, out, log, opts)
			})
		},
	}

	cmd.Flags().StringSliceVar(
		&opts.OrganizationNumbers, "organisasjonsnummer", nil,
		"Comma-separated organization numbers whose roles are shown",
	)
	cmd.Flags().BoolVar(
		&opts.JSONOutput, "json", false,
		"Print as JSON: each organization's document in Enhetsregisteret, with the holder of each role in its person or virksomhet",
	)
	cmd.Flags().StringVar(
		&opts.Env, "env", config.DefaultEnv,
		"Environment: at22, at23, tt02 or yt01 (section in the config file)",
	)
	addOutputFlags(cmd, &opts.Output, finder.DefaultRoleColumns)

	return cmd
}
