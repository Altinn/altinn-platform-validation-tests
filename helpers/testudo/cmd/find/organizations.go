package find

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/clients"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
)

func newOrganizationsCmd() *cobra.Command {
	opts := &finder.OrganizationsOptions{}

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
			if err := opts.Validate(cmd.Flags().Changed("count")); err != nil {
				return err
			}
			if err := opts.Output.Validate(opts.JSONOutput, finder.OrganizationColumns, finder.DefaultOrganizationColumns); err != nil {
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
				return finder.RunOrganizations(cmd.Context(), c, reg, out, log, opts)
			})
		},
	}

	cmd.Flags().IntVar(
		&opts.Count, "count", 10,
		fmt.Sprintf("Number of organizations to fetch, at most %d", parties.MaxCount),
	)
	cmd.Flags().StringSliceVar(
		&opts.UnitTypes, "unit-type", nil,
		"Comma-separated unit types: "+strings.Join(parties.UnitTypes, ", ")+" (default: "+parties.DefaultUnitType+", or with --role every unit type that has the roles)",
	)
	cmd.Flags().IntVar(
		&opts.MinSubunits, "min-subunits", 0,
		"Only organizations, or hovedenheter with --subunits, with at least this many underenheter",
	)
	cmd.Flags().BoolVar(
		&opts.Subunits, "subunits", false,
		"Fetch underenheter (BEDR and AAFY) of organizations with the unit types in --unit-type",
	)
	cmd.Flags().StringSliceVar(
		&opts.OrganizationNumbers, "organisasjonsnummer", nil,
		"Comma-separated organization numbers to fetch",
	)
	cmd.Flags().StringVar(
		&opts.OrganizationRole, "rolleinnehaver", "",
		"Fetch organizations that hold the role in another enhet: "+parties.OrganizationRoleNames(),
	)
	cmd.Flags().StringSliceVar(
		&opts.PersonRoles, "role", nil,
		"Comma-separated roles one person has in the organization (default: the leader): "+parties.PersonRoleNames(),
	)
	cmd.Flags().BoolVar(
		&opts.ExactPersonRoles, "exact-roles", false,
		"The person has exactly the roles in --role, and no others in the organization",
	)
	cmd.Flags().BoolVar(
		&opts.JSONOutput, "json", false,
		"Print as JSON: each organization's document in Enhetsregisteret from Tenor, with the party in Register under party",
	)
	cmd.Flags().StringVar(
		&opts.Env, "env", config.DefaultEnv,
		"Environment: at22, at23, tt02 or yt01 (section in the config file)",
	)
	addOutputFlags(cmd, &opts.Output, finder.DefaultOrganizationColumns)

	return cmd
}
