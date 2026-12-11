package cmd

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/buildinfo"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
)

func newVersionCmd() *cobra.Command {
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show which build of testudo this is",
		Long: `Show the variant of testudo (full, slim with only the commands for finding
test data, or server with those and serve), the release it was built for (testudo-latest or
testudo-slim-latest, for a binary from a release), the commit it was built
from, when that commit was made, and the Go version and platform it was built
for.

The commit is only known when testudo is built in a git checkout, for example
with make build, make install or the testudo-latest release. go run does not
record it.

The config file is not read, so this works even when it is broken.`,
		Example: `  testudo version
  testudo version --json`,
		Args: cobra.NoArgs,
		// Replaces the one on the root command, so the config file is not read.
		PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
		RunE: func(cmd *cobra.Command, args []string) error {
			info := versionInfo{Variant: variant, Info: buildinfo.Read()}
			if jsonOutput {
				return output.WriteJSON(cmd.OutOrStdout(), info)
			}
			return writeVersion(cmd.OutOrStdout(), info)
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print the build information as JSON")
	return cmd
}

// versionInfo is what testudo version prints. The variant comes from the build
// tags, which only the command line knows about.
type versionInfo struct {
	// Variant is full, slim for a build with -tags slim, or server for a build
	// with -tags server.
	Variant string `json:"variant"`
	buildinfo.Info
}

// writeVersion prints info as text, one value on each line. The version and
// release lines are left out when they are empty, as for a build in a
// checkout.
func writeVersion(out io.Writer, info versionInfo) error {
	var b strings.Builder
	if info.Version != "" {
		fmt.Fprintf(&b, "version:     %s\n", info.Version)
	}
	fmt.Fprintf(&b, "variant:     %s\n", info.Variant)
	if info.Release != "" {
		fmt.Fprintf(&b, "release:     %s\n", info.Release)
	}
	commit, commitTime := "unknown", "unknown"
	if info.Commit != "" {
		commit = info.Commit
		if info.Modified {
			commit += ", with changes that were not committed"
		}
	}
	if !info.CommitTime.IsZero() {
		commitTime = info.CommitTime.Format(time.RFC3339)
	}
	fmt.Fprintf(&b, "commit:      %s\ncommit time: %s\ngo:          %s\nplatform:    %s\n",
		commit, commitTime, info.GoVersion, info.Platform)
	_, err := io.WriteString(out, b.String())
	return err
}
