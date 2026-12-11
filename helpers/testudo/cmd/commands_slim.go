//go:build slim

package cmd

// The slim build of testudo, made with -tags slim: only the commands for
// finding test data, for developers and testers. The commands used in
// automation are only in the full build (commands_full.go).

import (
	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/find"
)

// variant is the build of testudo, shown by testudo version.
const variant = "slim"

// rootShort and rootLong describe testudo in its help.
const (
	rootShort = "Test data for the tests in altinn-platform-validation-tests"
	rootLong  = `testudo finds test persons and organizations that exist both in Tenor and in
Altinn Register, and prints them as text, JSON or CSV.

This is the slim build of testudo, with only the commands for finding test
data. The full build also has the commands used in automation.

Flags are always written with two dashes, e.g. --count and --help.`
)

// buildCommands are the commands of this build, besides version: only find.
func buildCommands() []*cobra.Command {
	return []*cobra.Command{find.NewCmd()}
}
