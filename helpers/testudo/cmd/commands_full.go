//go:build !slim && !server

package cmd

// The full build of testudo: the commands for finding test data, and the
// commands used in automation. The slim build, made with -tags slim, leaves
// the automation commands out (commands_slim.go), and the server build, made
// with -tags server, all of them but serve (commands_server.go). Each of them
// is a package that only these files import, so a binary without a command
// does not contain it.

import (
	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/k6"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/notify"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/serve"
)

// variant is the build of testudo, shown by testudo version.
const variant = "full"

// rootShort and rootAbout describe testudo in its help.
const (
	rootShort = "Test data and K6 manifests for the tests in altinn-platform-validation-tests"
	rootAbout = `It also makes the Kubernetes manifests that run the K6 tests in the k6
cluster, serves the find commands as an HTTP API, and sends the results of
Playwright runs to Slack.`
)

// automationCommands are the commands used in automation.
func automationCommands() []*cobra.Command {
	return []*cobra.Command{serve.NewCmd(), notify.NewCmd(), k6.NewCmd()}
}
