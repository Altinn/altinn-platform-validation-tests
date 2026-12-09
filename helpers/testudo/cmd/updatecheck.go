package cmd

// The warning testudo prints when a newer build of its release is out. It is
// checked before any command runs, also version and serve, and printed to
// stderr so it never mixes with the result on stdout.

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/buildinfo"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/updatecheck"
)

const (
	// noUpdateCheckEnv turns the check off when it is set to anything.
	noUpdateCheckEnv = "TESTUDO_NO_UPDATE_CHECK"
	// updateCheckTimeout is how long testudo waits for GitHub, at most once
	// an hour, before it gives up and runs the command without a warning.
	updateCheckTimeout = 2 * time.Second
)

// updateWarning returns the warning to print when a newer build of this
// testudo's release is out, or "" when it is the latest, when that cannot be
// told, or when the check does not apply.
func updateWarning() string {
	info := buildinfo.Read()
	if !shouldCheckForUpdate(os.Args[1:], info, os.Getenv) {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), updateCheckTimeout)
	defer cancel()
	checker := updatecheck.Checker{Tag: info.Release, CacheFile: updatecheck.DefaultCacheFile(info.Release)}
	latest, ok := checker.Latest(ctx)
	if !ok || latest.Commit == info.Commit {
		return ""
	}
	return updateMessage(info, latest, runtime.GOOS, runtime.GOARCH)
}

// shouldCheckForUpdate says whether to look for a newer build. Only binaries
// from a release are checked, since a build of your own has no release to be
// behind. Shell completion is left out: the shell runs testudo on every Tab
// and only reads its stdout.
func shouldCheckForUpdate(args []string, info buildinfo.Info, getenv func(string) string) bool {
	if info.Release == "" || info.Commit == "" || getenv(noUpdateCheckEnv) != "" {
		return false
	}
	completion := []string{"completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd}
	return len(args) == 0 || !slices.Contains(completion, args[0])
}

// updateMessage is the warning, with the command that downloads the new build
// for this platform.
func updateMessage(info buildinfo.Info, latest updatecheck.Release, goos, goarch string) string {
	file := "testudo-" + goos + "-" + goarch
	if goos == "windows" {
		file += ".exe"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Warning: this testudo is not the latest %s. The latest is built from %s; this one is built from %s.\n",
		info.Release, describeCommit(latest.Commit, latest.CommitTime), describeCommit(info.Commit, info.CommitTime))
	fmt.Fprintf(&b, "Download the latest with: gh release download %s --repo %s --pattern %s --clobber",
		info.Release, updatecheck.Repository, file)
	return b.String()
}

// describeCommit is the short commit hash and the day it was made, e.g.
// 1a2b3c4 (2026-12-07).
func describeCommit(commit string, t time.Time) string {
	if len(commit) > 7 {
		commit = commit[:7]
	}
	if t.IsZero() {
		return commit
	}
	return commit + " (" + t.Format(time.DateOnly) + ")"
}
