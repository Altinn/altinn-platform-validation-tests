//go:build !slim && !server

package cmd

// The full build of testudo: the commands for finding test data, and the
// commands used in automation. The slim build, made with -tags slim, has only
// the commands for finding test data (commands_slim.go), and the server build,
// made with -tags server, only serve (commands_server.go). Each command is a
// package that only these files import, so a binary without a command does
// not contain it.

import (
	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/find"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/k6"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/notify"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/cmd/serve"
)

// variant is the build of testudo, shown by testudo version.
const variant = "full"

// rootShort and rootLong describe testudo in its help.
const (
	rootShort = "Test data and K6 manifests for the tests in altinn-platform-validation-tests"
	rootLong  = `testudo finds test persons and organizations that exist both in Tenor and in
Altinn Register, and prints them as text, JSON or CSV.

It also makes the Kubernetes manifests that run the K6 tests in the k6
cluster, serves the find commands as an HTTP API, and sends the results of
Playwright runs to Slack.

Flags are always written with two dashes, e.g. --count and --help.`
)

// buildCommands are the commands of this build, besides version.
func buildCommands() []*cobra.Command {
	return []*cobra.Command{find.NewCmd(), serve.NewCmd(), notify.NewCmd(), k6.NewCmd()}
}
