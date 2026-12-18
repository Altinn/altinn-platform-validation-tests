package k6runall

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// entryScript is the script testudo runs instead of a run-all.js, see
// assets/entry.js.
//
//go:embed assets/entry.js
var entryScript string

var entryTemplate = template.Must(template.New("entry.js").Parse(entryScript))

// entryFileName is the name of the script, in the folder of the run.
const entryFileName = "entry.js"

// writeEntry writes the script that runs runAll, the path of a run-all.js,
// to dir, and returns its path.
func writeEntry(dir, runAll string) (string, error) {
	importPath, err := importPath(dir, runAll)
	if err != nil {
		return "", err
	}
	// JSON strings are JavaScript strings.
	quotedImport, err := json.Marshal(importPath)
	if err != nil {
		return "", err
	}
	quotedMarker, err := json.Marshal(summaryMarker)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	err = entryTemplate.Execute(&b, map[string]string{
		"Import":   string(quotedImport),
		"MarkerJS": string(quotedMarker),
	})
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, entryFileName)
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		return "", fmt.Errorf("write the script for %s: %w", runAll, err)
	}
	return path, nil
}

// importPath is the path dir/entry.js imports target with: relative, so the
// k6 archive of the script works on any machine, or a file URL when there is
// no relative path, as between two drives on Windows.
func importPath(dir, target string) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDir, absTarget)
	if err != nil {
		return "file:///" + strings.TrimPrefix(filepath.ToSlash(absTarget), "/"), nil
	}
	rel = filepath.ToSlash(rel)
	if !strings.HasPrefix(rel, "../") {
		rel = "./" + rel
	}
	return rel, nil
}
