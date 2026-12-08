package cmd

import (
	"testing"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/buildinfo"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/updatecheck"
)

func TestShouldCheckForUpdate(t *testing.T) {
	release := buildinfo.Info{Release: "testudo-latest", Commit: "9f8e7d6c5b4a39281706f5e4d3c2b1a098765432"}
	noEnv := func(string) string { return "" }
	for _, tt := range []struct {
		name   string
		args   []string
		info   buildinfo.Info
		getenv func(string) string
		want   bool
	}{
		{"a find command from a release", []string{"find", "persons", "--env", "at23"}, release, noEnv, true},
		{"version from a release", []string{"version"}, release, noEnv, true},
		{"no command", nil, release, noEnv, true},
		{"a build of your own", []string{"version"}, buildinfo.Info{Commit: release.Commit}, noEnv, false},
		{"a release without a commit", []string{"version"}, buildinfo.Info{Release: "testudo-latest"}, noEnv, false},
		{"turned off", []string{"version"}, release, func(k string) string {
			if k == noUpdateCheckEnv {
				return "1"
			}
			return ""
		}, false},
		{"completion script", []string{"completion", "bash"}, release, noEnv, false},
		{"completion request from the shell", []string{"__complete", "find", ""}, release, noEnv, false},
		{"completion request without descriptions", []string{"__completeNoDesc", "find", ""}, release, noEnv, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldCheckForUpdate(tt.args, tt.info, tt.getenv); got != tt.want {
				t.Errorf("shouldCheckForUpdate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateMessage(t *testing.T) {
	info := buildinfo.Info{
		Release:    "testudo-slim-latest",
		Commit:     "9f8e7d6c5b4a39281706f5e4d3c2b1a098765432",
		CommitTime: time.Date(2026, 12, 1, 14, 2, 0, 0, time.UTC),
	}
	latest := updatecheck.Release{
		Commit:     "1a2b3c4d5e6f708192a3b4c5d6e7f80912a3b4c5",
		CommitTime: time.Date(2026, 12, 7, 8, 15, 0, 0, time.UTC),
	}

	want := `Warning: this testudo is not the latest testudo-slim-latest. The latest is built from 1a2b3c4 (2026-12-07); this one is built from 9f8e7d6 (2026-12-01).
Download the latest with: gh release download testudo-slim-latest --repo Altinn/altinn-platform-validation-tests --pattern testudo-windows-amd64.exe --clobber`
	if got := updateMessage(info, latest, "windows", "amd64"); got != want {
		t.Errorf("updateMessage() =\n%s\nwant\n%s", got, want)
	}

	// Without commit times, only the hashes are shown.
	info.CommitTime, latest.CommitTime = time.Time{}, time.Time{}
	want = `Warning: this testudo is not the latest testudo-slim-latest. The latest is built from 1a2b3c4; this one is built from 9f8e7d6.
Download the latest with: gh release download testudo-slim-latest --repo Altinn/altinn-platform-validation-tests --pattern testudo-darwin-arm64 --clobber`
	if got := updateMessage(info, latest, "darwin", "arm64"); got != want {
		t.Errorf("updateMessage() without times =\n%s\nwant\n%s", got, want)
	}
}
