package k6runall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportPath(t *testing.T) {
	root := t.TempDir()
	for _, tt := range []struct{ dir, target, want string }{
		{".run-all/1-portaler", "K6/api/tests/portaler/run-all.js", "../../K6/api/tests/portaler/run-all.js"},
		{"K6", "K6/run-all.js", "./run-all.js"},
		{"K6", "K6/a/run-all.js", "./a/run-all.js"},
	} {
		got, err := importPath(filepath.Join(root, tt.dir), filepath.Join(root, tt.target))
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("%s to %s: expected %s, got %s", tt.dir, tt.target, tt.want, got)
		}
	}
}

func TestWriteEntry(t *testing.T) {
	t.Chdir(t.TempDir())
	path, err := writeEntry(filepath.Join(".run-all", "1-x"), filepath.Join("tests", "x", "run-all.js"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`import * as suite from "../../tests/x/run-all.js";`,
		`export * from "../../tests/x/run-all.js";`,
		`"\n" + "testudo-run-all-summary: " + JSON.stringify(summary)`,
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("expected %s in\n%s", want, b)
		}
	}
	if strings.Contains(string(b), "{{") {
		t.Errorf("expected the template to be filled in:\n%s", b)
	}
}
