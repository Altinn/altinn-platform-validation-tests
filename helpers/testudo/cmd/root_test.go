package cmd

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// execute runs testudo with args and returns the error and what it printed.
func execute(args ...string) (string, error) {
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// The slim build has only the commands for finding test data and version, and
// the server build only serve and version, so a command added to the full
// build does not end up in them by accident.
func TestCommands(t *testing.T) {
	want := map[string][]string{
		"full":   {"find", "k6", "notify", "serve", "version"},
		"slim":   {"find", "version"},
		"server": {"serve", "version"},
	}[variant]
	var got []string
	for _, c := range newRootCmd().Commands() {
		got = append(got, c.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("the %s build has the commands %v, expected %v", variant, got, want)
	}
}

func TestSingleDashFlagsAreRejected(t *testing.T) {
	skipWithoutFind(t)
	for _, args := range [][]string{
		{"find", "persons", "-n", "2"},
		{"find", "organizations", "-r", "revisor"},
	} {
		if _, err := execute(args...); err == nil {
			t.Errorf("%s: expected an error", strings.Join(args, " "))
		}
	}
}

func TestHelpHasNoShorthand(t *testing.T) {
	skipWithoutFind(t)
	out, err := execute("find", "organizations", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "--count") {
		t.Errorf("help does not list --count:\n%s", out)
	}
	for _, short := range []string{"-n,", "-r,", "-h,"} {
		if strings.Contains(out, short) {
			t.Errorf("help lists the shorthand %q:\n%s", short, out)
		}
	}
}

// Every build declares --help itself, without the -h shorthand cobra would
// add.
func TestRootHelpHasNoShorthand(t *testing.T) {
	out, err := execute("--help")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "-h,") {
		t.Errorf("help lists the shorthand \"-h,\":\n%s", out)
	}
}

// skipWithoutFind skips a test of the find commands in a build that does not
// have them.
func skipWithoutFind(t *testing.T) {
	t.Helper()
	for _, c := range newRootCmd().Commands() {
		if c.Name() == "find" {
			return
		}
	}
	t.Skipf("the %s build has no find commands", variant)
}
