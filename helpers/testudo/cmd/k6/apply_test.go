package k6

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// The arguments are checked before kubectl is looked for or run.
func TestK6ApplyArguments(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{
		{"apply", "smoke.yaml"},
		{"apply", "--timeout", "0s"},
		{"apply", "--timeout", "-5m"},
	} {
		if _, err := execute(args...); !errors.Is(err, errs.Invalid) {
			t.Errorf("%s: expected errs.Invalid, got %v", strings.Join(args, " "), err)
		}
	}
}

func TestK6ApplyRequiresKubectl(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", t.TempDir())

	out, err := execute("apply", "--sequential")
	if !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "kubectl must be on PATH") {
		t.Errorf("expected kubectl to be missing, got %v", err)
	}
	if strings.Contains(out, "Usage:") {
		t.Errorf("a missing kubectl printed the help text:\n%s", out)
	}
}
