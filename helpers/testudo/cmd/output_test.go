package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// testRow is a row whose JSON has the fields a and b.
type testRow struct {
	A string `json:"a"`
	B string `json:"b"`
}

var testColumns = []string{"a", "b"}

func TestEffectiveFormat(t *testing.T) {
	tests := []struct {
		format string
		json   bool
		want   string
	}{
		{"", false, formatText},
		{"", true, formatJSON},
		{"csv", true, formatCSV},
		{"text", true, formatText},
	}
	for _, tt := range tests {
		if got := (outputOptions{format: tt.format}).effectiveFormat(tt.json); got != tt.want {
			t.Errorf("%+v: got %q, want %q", tt, got, tt.want)
		}
	}
}

func TestValidateOutput(t *testing.T) {
	defaults := []string{"a"}
	tests := []struct {
		name    string
		o       outputOptions
		invalid string
	}{
		{"text", outputOptions{}, ""},
		{"csv with defaults", outputOptions{format: "csv"}, ""},
		{"csv with selected columns", outputOptions{format: "csv", columns: "a,b"}, ""},
		{"unknown format", outputOptions{format: "xml"}, "unknown --format"},
		{"columns without csv", outputOptions{columns: "a"}, "only works with --format csv"},
		{"unknown column", outputOptions{format: "csv", columns: "a,c"}, `unknown column "c", use one of a,b`},
		{"selector on a column that is not externalRoles", outputOptions{format: "csv", columns: "a[0]"}, "only externalRoles can have a selector"},
	}
	for _, tt := range tests {
		err := validateOutput(tt.o, false, testColumns, defaults)
		if tt.invalid == "" {
			if err != nil {
				t.Errorf("%s: %v", tt.name, err)
			}
			continue
		}
		if !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), tt.invalid) {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
}

func TestWriteCSV(t *testing.T) {
	columns, err := selectColumns(testColumns, " b , a", nil)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	skipped, err := writeCSV(&buf, []testRow{{"1", "x"}, {"2", ""}, {"with,comma", "y"}}, columns)
	if err != nil {
		t.Fatal(err)
	}
	if skipped != 1 {
		t.Errorf("skipped = %d", skipped)
	}
	if buf.String() != "b,a\nx,1\ny,\"with,comma\"\n" {
		t.Errorf("csv = %q", buf.String())
	}
}

func TestParseColumn(t *testing.T) {
	path, err := parseColumn("externalRoles[daglig-leder].to.party.personIdentifier")
	if err != nil || bare(path) != "externalRoles.to.party.personIdentifier" || !path[0].hasSelector || path[0].selector != "daglig-leder" {
		t.Errorf("path = %+v, err = %v", path, err)
	}
	if path, err := parseColumn("externalRoles[1].role.identifier"); err != nil || path[0].selector != "1" {
		t.Errorf("index: path = %+v, err = %v", path, err)
	}
	for column, invalid := range map[string]string{
		"externalRoles[sjef].role.identifier": `"sjef" is neither an index nor a role in Register`,
		"party[0].partyId":                    "only externalRoles can have a selector",
	} {
		if _, err := parseColumn(column); !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), invalid) {
			t.Errorf("%s: err = %v", column, err)
		}
	}
}

func TestPathValue(t *testing.T) {
	doc, err := jsonValue(map[string]any{
		"navn":    "FIRMA\nEN  AS",
		"partyId": 51291580,
		"aktiv":   true,
		"externalRoles": []map[string]any{
			{"role": map[string]any{"identifier": "daglig-leder"}, "to": map[string]any{"party": map[string]any{"personIdentifier": "11111111111"}}},
			{"role": map[string]any{"identifier": "styreleder"}, "to": map[string]any{"party": map[string]any{"personIdentifier": "11111111111"}}},
			{"role": map[string]any{"identifier": "revisor"}, "from": map[string]any{"organisasjonsnummer": "222222222"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for column, want := range map[string]string{
		// Text on one line, and numbers with their digits.
		"navn":    "FIRMA EN AS",
		"partyId": "51291580",
		"aktiv":   "true",
		// A list without a selector gives each value once, comma-separated.
		"externalRoles.role.identifier":           "daglig-leder,styreleder,revisor",
		"externalRoles.to.party.personIdentifier": "11111111111",
		"externalRoles.from.organisasjonsnummer":  "222222222",
		// A selector picks one role, by identifier or index.
		"externalRoles[styreleder].to.party.personIdentifier": "11111111111",
		"externalRoles[revisor].from.organisasjonsnummer":     "222222222",
		"externalRoles[revisor].to.party.personIdentifier":    "",
		"externalRoles[2].role.identifier":                    "revisor",
		"externalRoles[3].role.identifier":                    "",
		"externalRoles[bostyrer].role.identifier":             "",
		// A path that ends in an object, or is missing, is empty.
		"externalRoles.to":    "",
		"stiftelsesdato":      "",
		"navn.fornavn":        "",
		"externalRoles.extra": "",
	} {
		path, err := parseColumn(column)
		if err != nil {
			t.Fatal(err)
		}
		if got := pathValue(doc, path); got != want {
			t.Errorf("%s = %q, want %q", column, got, want)
		}
	}
}

func TestWithOutFile(t *testing.T) {
	var stdout, log bytes.Buffer
	write := func(out io.Writer) error { _, err := out.Write([]byte("content")); return err }

	if err := withOutFile("", &stdout, &log, write); err != nil || stdout.String() != "content" {
		t.Errorf("stdout = %q, err = %v", stdout.String(), err)
	}

	path := filepath.Join(t.TempDir(), "out.csv")
	stdout.Reset()
	if err := withOutFile(path, &stdout, &log, write); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "content" || stdout.Len() != 0 {
		t.Errorf("file = %q, stdout = %q", b, stdout.String())
	}
	if !strings.Contains(log.String(), "Wrote the result to "+path) {
		t.Errorf("log = %q", log.String())
	}

	// Missing folders are created.
	nested := filepath.Join(t.TempDir(), "a", "b", "out.csv")
	if err := withOutFile(nested, &stdout, &log, write); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(nested); string(b) != "content" {
		t.Errorf("file in new folder = %q", b)
	}

	// An error along the way leaves no file.
	failPath := filepath.Join(t.TempDir(), "fail.csv")
	err := withOutFile(failPath, &stdout, &log, func(out io.Writer) error {
		out.Write([]byte("half"))
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Stat(failPath); !os.IsNotExist(err) {
		t.Errorf("file was written although the run failed: %v", err)
	}
}
