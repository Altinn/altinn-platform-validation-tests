package k6

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// The arguments are checked before k6 or kubectl is looked for or run.
func TestK6RunAllArguments(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{
		{"run-all"},
		{"run-all", "--", "--quiet"},
		{"run-all", "--environment", "at23", "K6/api/tests/portaler"},
		{"run-all", "--namespace", "portaler", "K6/api/tests/portaler"},
		{"run-all", "--secret", "s", "K6/api/tests/portaler"},
		{"run-all", "--context", "c", "K6/api/tests/portaler"},
		{"run-all", "--timeout", "5m", "K6/api/tests/portaler"},
		{"run-all", "--in-kubernetes", "K6/api/tests/portaler"},
		{"run-all", "--in-kubernetes", "--environment", "at21", "K6/api/tests/portaler"},
		{"run-all", "--in-kubernetes", "--environment", "at23", "--timeout", "0s", "K6/api/tests/portaler"},
	} {
		if _, err := execute(args...); !errors.Is(err, errs.Invalid) {
			t.Errorf("%s: expected errs.Invalid, got %v", strings.Join(args, " "), err)
		}
	}
}

func TestK6RunAllRequiresTools(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", t.TempDir())

	out, err := execute("run-all", "K6/api/tests/portaler")
	if !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "k6 must be on PATH") || strings.Contains(err.Error(), "kubectl") {
		t.Errorf("expected k6 to be missing, got %v", err)
	}
	if strings.Contains(out, "Usage:") {
		t.Errorf("a missing k6 printed the help text:\n%s", out)
	}

	_, err = execute("run-all", "--in-kubernetes", "--environment", "at23", "K6/api/tests/portaler")
	if !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "kubectl must be on PATH") {
		t.Errorf("expected kubectl to be missing, got %v", err)
	}
}

// k6 must be on PATH. A folder without a run-all.js is an error before
// anything runs.
func TestK6RunAllFolderWithoutRunAll(t *testing.T) {
	if _, err := exec.LookPath("k6"); err != nil {
		t.Skip("k6 is not on PATH")
	}
	t.Chdir(t.TempDir())
	out, err := execute("run-all", "K6/api/tests/missing")
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "has no run-all.js") {
		t.Errorf("expected the folder to be missing, got %v", err)
	}
	if strings.Contains(out, "summary") {
		t.Errorf("expected no summary:\n%s", out)
	}
}
