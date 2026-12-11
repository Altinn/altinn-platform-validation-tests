//go:build server

package cmd

// The server build of testudo, made with -tags server: only serve, for the
// testudo-server image that answers the API calls of the testudo web page.
// The commands for finding test data and the other commands used in
// automation are only in the full build (commands_full.go).

import (
	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/serve"
)

// variant is the build of testudo, shown by testudo version.
const variant = "server"

// rootShort and rootLong describe testudo in its help.
const (
	rootShort = "Test data for the tests in altinn-platform-validation-tests, as an HTTP API"
	rootLong  = `testudo serve answers HTTP API calls for test persons and organizations that
exist both in Tenor and in Altinn Register.

This is the server build of testudo, with only serve and version. The full
build also has the commands for finding test data and the other commands used
in automation.

Flags are always written with two dashes, e.g. --addr and --help.`
)

// buildCommands are the commands of this build, besides version: only serve.
func buildCommands() []*cobra.Command {
	return []*cobra.Command{serve.NewCmd()}
}
