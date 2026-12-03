// Package cmd is the testudo command line. The commands read flags and
// configuration, set up the clients and print the result. The rest lives in
// internal/.
package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// Execute runs testudo. It is called from main.
func Execute() {
	if err := run(newRootCmd()); err != nil {
		os.Exit(1)
	}
}

// flagError is a flag that cobra could not parse, e.g. an unknown flag or a
// value of the wrong type.
type flagError struct{ err error }

func (e flagError) Error() string { return e.err.Error() }
func (e flagError) Unwrap() error { return e.err }

// run runs the root command. Cobra prints the error. The usage is only printed
// for a flag cobra could not parse, so it does not hide other errors, e.g.
// that nothing was found. Other invalid input gets a hint about --help.
func run(root *cobra.Command) error {
	cmd, err := root.ExecuteC()
	if err == nil {
		return nil
	}
	var fe flagError
	switch {
	case errors.As(err, &fe):
		fmt.Fprint(cmd.ErrOrStderr(), cmd.UsageString())
	case errors.Is(err, errs.Invalid):
		fmt.Fprintf(cmd.ErrOrStderr(), "Run '%s --help' for the flags.\n", cmd.CommandPath())
	}
	return err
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
	// run prints the usage when it helps.
	root.SilenceUsage = true
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return flagError{err}
	})
	root.PersistentFlags().StringVar(&configFile, "config", "", "config file (default is $HOME/.testudo.yaml)")
	// Declared here so cobra does not add its own help flag with the -h
	// shorthand. testudo has no single-dash flags.
	root.PersistentFlags().Bool("help", false, "Show help for the command")
	root.AddCommand(newFindCmd(), newVersionCmd())
	root.AddCommand(automationCommands()...)
	return root
}
