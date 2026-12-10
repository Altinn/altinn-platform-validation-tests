// Package find is testudo find: the commands that find test persons and
// organizations, and the roles in organizations. They read the flags, set up
// the clients and leave the rest to internal/finder.
package find

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
)

// NewCmd groups the commands that find test data.
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "find",
		Short: "Find test persons and organizations, and the roles in organizations",
		Long: `Find test persons and organizations. They are fetched from Tenor and enriched
with data from Altinn Register, and all of them exist in Register for the
environment in --env.

find roles shows who has the roles in given organizations, also holders that
do not exist in Register.`,
	}
	cmd.AddCommand(newPersonsCmd(), newOrganizationsCmd(), newRolesCmd())
	return cmd
}

// addOutputFlags adds --format, --columns and --out.
func addOutputFlags(cmd *cobra.Command, o *output.Options, defaultColumns []string) {
	cmd.Flags().StringVar(
		&o.Format, "format", "",
		"Output: text, json or csv (default: text, or json with --json)",
	)
	cmd.Flags().StringVar(
		&o.Columns, "columns", "",
		"Comma-separated columns with --format csv (default: "+strings.Join(defaultColumns, ",")+")",
	)
	cmd.Flags().StringVar(
		&o.Out, "out", "",
		"File the result is written to (default: stdout)",
	)
}
