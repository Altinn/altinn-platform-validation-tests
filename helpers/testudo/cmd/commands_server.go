//go:build server

package cmd

// The server build of testudo, made with -tags server: serve, for the
// testudo-server image that runs testudo serve behind the testudo web page,
// with the commands for finding test data, which serve answers with, for
// trying a configuration in the container. The other commands used in
// automation are only in the full build (commands_full.go).

import (
	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/serve"
)

// variant is the build of testudo, shown by testudo version.
const variant = "server"

// rootShort and rootAbout describe testudo in its help.
const (
	rootShort = "Test data for the tests in altinn-platform-validation-tests, as an HTTP API"
	rootAbout = `This is the server build of testudo, which serves the find commands as an
HTTP API. The full build also has the other commands used in automation.`
)

// automationCommands is only serve, since the server build has no other
// automation commands.
func automationCommands() []*cobra.Command {
	return []*cobra.Command{serve.NewCmd()}
}
