// Package cmd is the testudo command line: the root command, version, and
// which commands each build has. Each of the other commands is a package
// below cmd/. The commands read flags and configuration, set up the clients
// and print the result. The rest lives in internal/.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/find"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/updatecheck"
)

// Execute runs testudo. It is called from main. A warning about a newer build
// is printed first, whichever command runs, see internal/updatecheck.
func Execute() {
	if warning := updatecheck.Warning(); warning != "" {
		fmt.Fprintln(os.Stderr, warning)
	}
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	var configFile string
	root := &cobra.Command{
		Use:   "testudo",
		Short: rootShort,
		Long: `testudo finds test persons and organizations that exist both in Tenor and in
Altinn Register, and prints them as text, JSON or CSV.

` + rootAbout + `

Flags are always written with two dashes, e.g. --count and --help.`,
		// The config file is read before the command runs. Nothing is written
		// to stdout here, since stdout is the result.
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return config.Load(configFile)
		},
	}
	root.PersistentFlags().StringVar(&configFile, "config", "", "config file (default is $HOME/.testudo.yaml)")
	// Declared here so cobra does not add its own help flag with the -h
	// shorthand. testudo has no single-dash flags.
	root.PersistentFlags().Bool("help", false, "Show help for the command")
	root.AddCommand(find.NewCmd(), newVersionCmd())
	root.AddCommand(automationCommands()...)
	return root
}
