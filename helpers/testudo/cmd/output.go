package cmd

// Shared output for commands that print rows: text, JSON or CSV with optional
// columns. A column is the path to its value in the command's JSON, e.g.
// externalRoles.to.party.personIdentifier, so the names are Tenor's and
// Register's. They do not follow the canonical schema proposed in
// https://github.com/Altinn/altinn-platform-validation-tests/issues/323, which
// the K6 test data uses (ssn, userPartyId and so on).

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
)

const (
	formatText = "text"
	formatJSON = "json"
	formatCSV  = "csv"
)

// outputOptions are the output flags.
type outputOptions struct {
	// format is text, json or csv. Empty means the default: text, or json
	// with --json.
	format string
	// columns are comma-separated CSV columns. Empty means the command's
	// default.
	columns string
	// out is the file the result is written to. Empty means stdout.
	out string
}

func addOutputFlags(cmd *cobra.Command, o *outputOptions, defaultColumns []string) {
	cmd.Flags().StringVar(
		&o.format, "format", "",
		"Output: text, json or csv (default: text, or json with --json)",
	)
	cmd.Flags().StringVar(
		&o.columns, "columns", "",
		"Comma-separated columns with --format csv (default: "+strings.Join(defaultColumns, ",")+")",
	)
	cmd.Flags().StringVar(
		&o.out, "out", "",
		"File the result is written to (default: stdout)",
	)
}

// effectiveFormat decides the format when --format is not set.
func (o outputOptions) effectiveFormat(jsonOutput bool) string {
	switch {
	case o.format != "":
		return o.format
	case jsonOutput:
		return formatJSON
	default:
		return formatText
	}
}

// validateOutput checks the format and columns before anything is fetched.
func validateOutput(o outputOptions, jsonOutput bool, all, defaults []string) error {
	format := o.effectiveFormat(jsonOutput)
	if !slices.Contains([]string{formatText, formatJSON, formatCSV}, format) {
		return fmt.Errorf("%w: unknown --format %q, use text, json or csv", errs.Invalid, format)
	}
	if o.columns != "" && format != formatCSV {
		return fmt.Errorf("%w: --columns only works with --format csv", errs.Invalid)
	}
	if format == formatCSV {
		_, err := selectColumns(all, o.columns, defaults)
		return err
	}
	return nil
}

// segment is a step in a column's path: a key in a JSON object, with an
// optional selector in brackets for a list, e.g. externalRoles[daglig-leder].
type segment struct {
	key         string
	selector    string
	hasSelector bool
}

// parseColumn splits a column into its path. It gives an error for a selector
// on anything but externalRoles, or one that is neither an index nor a role
// identifier testudo knows.
func parseColumn(name string) ([]segment, error) {
	var path []segment
	for part := range strings.SplitSeq(name, ".") {
		seg := segment{key: part}
		if i := strings.IndexByte(part, '['); i >= 0 && strings.HasSuffix(part, "]") {
			seg = segment{key: part[:i], selector: part[i+1 : len(part)-1], hasSelector: true}
			if seg.key != "externalRoles" {
				return nil, fmt.Errorf("%w: column %q: only externalRoles can have a selector in brackets", errs.Invalid, name)
			}
			if _, err := strconv.Atoi(seg.selector); err != nil && !slices.Contains(parties.RoleIdentifiers(), seg.selector) {
				return nil, fmt.Errorf("%w: column %q: %q is neither an index nor a role in Register, use one of %s", errs.Invalid, name, seg.selector, strings.Join(parties.RoleIdentifiers(), ", "))
			}
		}
		path = append(path, seg)
	}
	return path, nil
}

// bare gives a path without its selectors, as the command's columns are
// listed.
func bare(path []segment) string {
	keys := make([]string, len(path))
	for i, seg := range path {
		keys[i] = seg.key
	}
	return strings.Join(keys, ".")
}

// column is a CSV column: its name, and the path to its value in the JSON.
type column struct {
	name string
	path []segment
}

// selectColumns looks up the columns in spec (comma-separated), or defaults if
// spec is empty. A column is one of all, with selectors for externalRoles if
// it has any.
func selectColumns(all []string, spec string, defaults []string) ([]column, error) {
	names := defaults
	if spec != "" {
		names = strings.Split(spec, ",")
	}
	selected := make([]column, 0, len(names))
	for _, n := range names {
		n = strings.TrimSpace(n)
		path, err := parseColumn(n)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(all, bare(path)) {
			return nil, fmt.Errorf("%w: unknown column %q, use one of %s", errs.Invalid, n, strings.Join(all, ","))
		}
		selected = append(selected, column{name: n, path: path})
	}
	return selected, nil
}

// writeCSV writes rows with the selected columns, each row as its JSON.
// Rows with a missing value are skipped, since the tests need complete rows,
// and the number skipped is returned.
func writeCSV[T any](out io.Writer, rows []T, columns []column) (int, error) {
	w := csv.NewWriter(out)
	header := make([]string, len(columns))
	for i, c := range columns {
		header[i] = c.name
	}
	if err := w.Write(header); err != nil {
		return 0, err
	}

	skipped := 0
	for _, r := range rows {
		doc, err := jsonValue(r)
		if err != nil {
			return skipped, err
		}
		row := make([]string, len(columns))
		complete := true
		for i, c := range columns {
			row[i] = pathValue(doc, c.path)
			complete = complete && row[i] != ""
		}
		if !complete {
			skipped++
			continue
		}
		if err := w.Write(row); err != nil {
			return skipped, err
		}
	}
	w.Flush()
	return skipped, w.Error()
}

// jsonValue gives v as it is in the JSON output, decoded into maps, lists,
// text and json.Number, so a number keeps its digits.
func jsonValue(v any) (any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var doc any
	err = d.Decode(&doc)
	return doc, err
}

// pathValue gives the value at path in doc, from jsonValue, as CSV has it. A
// list without a selector gives the values in its elements, each once and
// comma-separated, e.g. daglig-leder,styreleder for
// externalRoles.role.identifier. [n] picks the element at index n, and
// [identifier] the first element whose role.identifier is identifier. Text is
// put on one line, since names in Tenor can have line breaks. A missing value,
// or a path that ends in an object or a list, gives empty text.
func pathValue(doc any, path []segment) string {
	switch v := doc.(type) {
	case []any:
		var values []string
		for _, element := range v {
			if s := pathValue(element, path); s != "" && !slices.Contains(values, s) {
				values = append(values, s)
			}
		}
		return strings.Join(values, ",")
	case map[string]any:
		if len(path) == 0 {
			return ""
		}
		child, ok := v[path[0].key]
		if !ok {
			return ""
		}
		if path[0].hasSelector {
			child = selectElement(child, path[0].selector)
		}
		return pathValue(child, path[1:])
	}
	if len(path) > 0 {
		return ""
	}
	switch v := doc.(type) {
	case string:
		return oneLine(v)
	case json.Number:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

// selectElement gives the element of a list that selector picks: the one at
// that index, or the first whose role.identifier is selector. nil means none.
func selectElement(list any, selector string) any {
	elements, _ := list.([]any)
	if i, err := strconv.Atoi(selector); err == nil {
		if i >= 0 && i < len(elements) {
			return elements[i]
		}
		return nil
	}
	for _, element := range elements {
		if m, ok := element.(map[string]any); ok {
			if role, ok := m["role"].(map[string]any); ok && role["identifier"] == selector {
				return element
			}
		}
	}
	return nil
}

// oneLine joins the words in s with single spaces, since names in Tenor can
// have line breaks.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// withOutFile runs write against stdout, or against a buffer that is written
// to path when write finishes without error, so a failed run does not leave a
// half-written file. Folders in path that do not exist are created.
func withOutFile(path string, stdout, log io.Writer, write func(io.Writer) error) error {
	if path == "" {
		return write(stdout)
	}
	var buf bytes.Buffer
	if err := write(&buf); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create folder for %s: %w", path, err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	fmt.Fprintf(log, "Wrote the result to %s\n", path)
	return nil
}

// personPartyOf gives the party in Register of a person, or an empty party
// when the person or its party is missing.
func personPartyOf(p *parties.Person) register.Person {
	if p == nil || p.Party == nil {
		return register.Person{}
	}
	return *p.Party
}

// organizationPartyOf gives the party in Register of an organization, or an
// empty party when the organization or its party is missing.
func organizationPartyOf(o *parties.Organization) register.Organization {
	if o == nil || o.Party == nil {
		return register.Organization{}
	}
	return *o.Party
}

// enhetOf gives the document in Enhetsregisteret of an organization, or an
// empty one when the organization or its document is missing.
func enhetOf(o *parties.Organization) *brreg.Enhet {
	if o == nil || o.Enhet == nil {
		return &brreg.Enhet{}
	}
	return o.Enhet
}

func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
