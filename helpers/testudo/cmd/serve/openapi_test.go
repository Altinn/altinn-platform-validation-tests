package serve

import (
	"bytes"
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/swaggo/swag/v2/gen"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/openapi"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

// The files made from the code: the OpenAPI document, which testudo serve
// embeds; its copy with those of the other APIs the tests use, as for the
// Access Management BFF, whose document is not published either; and the
// types of the K6 client, which follows it.
const (
	openAPIPath     = "openapi.json"
	openAPICopyPath = "../../../detect-new-swagger-versions/.swagger/testudo.json"
	k6TypesPath     = "../../../../K6/clients/testudo/testudo.types.js"
)

// k6TypesHeader is the comment at the top of the K6 types.
const k6TypesHeader = `Types of testudo serve, from its OpenAPI document,
helpers/detect-new-swagger-versions/.swagger/testudo.json, which swag makes
from the comments in the code. Made by make openapi in helpers/testudo: do not
edit, but change the code and run make openapi again.`

var update = flag.Bool("update", false, "write openapi.json, its copy and the K6 types from the code")

// TestOpenAPIFile fails when openapi.json, its copy, or the types of the K6
// client are not what swag makes from the code. make openapi writes them.
func TestOpenAPIFile(t *testing.T) {
	dir := t.TempDir()
	// The options of swag init: --v3.1 -g api.go --parseInternal
	// --parseDependencyLevel 1 --overridesFile .swaggo --outputTypes json.
	err := gen.New().Build(&gen.Config{
		Debugger:            log.New(io.Discard, "", 0),
		SearchDir:           ".",
		MainAPIFile:         "api.go",
		OverridesFile:       ".swaggo",
		ParseInternal:       true,
		ParseDependency:     1,
		ParseGoList:         true,
		ParseDepth:          100,
		PropNamingStrategy:  "camelcase",
		CollectionFormat:    "csv",
		GenerateOpenAPI3Doc: true,
		OutputDir:           dir,
		OutputTypes:         []string{"json"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "swagger.json"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := openapi.Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	for file, want := range map[string][]byte{
		openAPIPath:     data,
		openAPICopyPath: data,
		k6TypesPath:     openapi.JSDoc(doc, k6TypesHeader),
	} {
		if *update {
			if err := os.WriteFile(file, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want) {
			t.Errorf("%s is not what the code makes: run make openapi", file)
		}
	}
}

func TestServeOpenAPI(t *testing.T) {
	for _, prefix := range []string{"", "/api"} {
		s := testServer(nil, nil)
		s.pathPrefix = prefix
		rec := get(s, prefix+"/openapi.json")
		doc, err := openapi.Parse(rec.Body.Bytes())
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" || err != nil || doc.OpenAPI != "3.1.0" {
			t.Fatalf("%q: status = %d, content type = %q, error = %v, body = %.200s", prefix, rec.Code, rec.Header().Get("Content-Type"), err, rec.Body)
		}
		// Each path in the document is served. An unknown parameter makes a
		// find endpoint answer without asking Tenor.
		for path := range doc.Paths {
			if rec := get(s, prefix+path+"?nope"); rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
				t.Errorf("%q: GET %s is in the document, but answers %d", prefix, path, rec.Code)
			}
		}
		// The server is where the document was fetched from.
		if prefix == "" && doc.Servers != nil || prefix != "" && (len(doc.Servers) != 1 || doc.Servers[0].URL != prefix) {
			t.Errorf("%q: servers = %+v", prefix, doc.Servers)
		}
	}
}

// TestOpenAPIParameterValues checks the values in the @Param comments of the
// find endpoints against the lists in the code, which swag cannot read:
// each parameter with Enums, the most count can be, and the default columns.
func TestOpenAPIParameterValues(t *testing.T) {
	formats := []string{output.FormatCSV, output.FormatJSON, output.FormatText}
	enums := map[string]map[string][]string{
		"/find/persons": {
			"personstatus": {tenor.PersonstatusBosatt, tenor.PersonstatusDoed},
			"verge":        names(parties.VergeRoles, func(r parties.VergeRole) string { return r.Name }),
			"env":          config.Environments,
			"format":       formats,
		},
		"/find/organizations": {
			"unit-type":      parties.UnitTypes,
			"rolleinnehaver": names(parties.OrganizationRoles, func(r parties.OrganizationRole) string { return r.Name }),
			"role":           names(parties.PersonRoles, func(r parties.PersonRole) string { return r.Name }),
			"env":            config.Environments,
			"format":         formats,
		},
		"/find/roles": {
			"env":    config.Environments,
			"format": formats,
		},
	}
	defaultColumns := map[string][]string{
		"/find/persons":       finder.DefaultPersonColumns,
		"/find/organizations": finder.DefaultOrganizationColumns,
		"/find/roles":         finder.DefaultRoleColumns,
	}

	doc := openAPIDocument()
	for path, item := range doc.Paths {
		for _, p := range item.Get.Parameters {
			schema := p.Schema
			if schema.Type == "array" {
				schema = schema.Items
			}
			want, ok := enums[path][p.Name]
			switch {
			case ok && !slices.Equal(schema.Enum, want):
				t.Errorf("%s %s: Enums(%s) in its @Param comment, want Enums(%s)", path, p.Name, strings.Join(schema.Enum, ", "), strings.Join(want, ", "))
			case !ok && schema.Enum != nil:
				t.Errorf("%s %s has Enums, which this test does not check against the code: add it", path, p.Name)
			}
			if p.Name == "count" && (p.Schema.Maximum == nil || *p.Schema.Maximum != parties.MaxCount) {
				t.Errorf("%s count: maximum(%v) in its @Param comment, want maximum(%d)", path, p.Schema.Maximum, parties.MaxCount)
			}
			if p.Name == "columns" && !strings.Contains(p.Description, "(default: "+strings.Join(defaultColumns[path], ",")+")") {
				t.Errorf("%s columns: %q does not have the default columns %s", path, p.Description, strings.Join(defaultColumns[path], ","))
			}
		}
	}
}

// names gives the name of each item.
func names[T any](items []T, name func(T) string) []string {
	list := make([]string, len(items))
	for i, item := range items {
		list[i] = name(item)
	}
	return list
}

// TestOpenAPIResponsesMatchSchemas checks the JSON that the endpoints answer
// with against the schemas in the document, strictly: a property the schema
// does not have is an error too, so a field swag missed is found. swag does not
// say which properties can be null, so null is allowed for any of them.
func TestOpenAPIResponsesMatchSchemas(t *testing.T) {
	doc := openAPIDocument()

	persons := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 2, 1, 1, 3))
	})
	organizations := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.BrregResponse(t, 2, 1, 1, 3))
	})
	tests := []struct {
		tenor    *tenor.Client
		register *register.Client
		target   string
		status   int
	}{
		{persons, registertest.Echo(t), "/find/persons?count=2&format=json", http.StatusOK},
		{tenortest.VergeClient(t), registertest.Echo(t), "/find/persons?count=1&verge=nav-pensjon&json", http.StatusOK},
		{organizations, registertest.Echo(t), "/find/organizations?count=2&format=json", http.StatusOK},
		{organizations, registertest.Echo(t), "/find/organizations?count=2&role=styreleder&format=json", http.StatusOK},
		{tenortest.SubunitClient(t), registertest.Echo(t), "/find/organizations?count=1&subunits&format=json", http.StatusOK},
		{tenortest.AuditorClient(t), registertest.Echo(t), "/find/organizations?count=1&rolleinnehaver=revisor&format=json", http.StatusOK},
		{tenortest.RolesClient(t), registertest.Echo(t), "/find/roles?organisasjonsnummer=" + tenortest.RolesOrganization + "&format=json", http.StatusOK},
		{nil, nil, "/options", http.StatusOK},
		{nil, nil, "/find/persons?count=x", http.StatusBadRequest},
		{persons, registertest.Empty(t), "/find/persons?count=2&format=json", http.StatusNotFound},
	}
	// The check itself finds a property the schema does not have, a wrong
	// type, and an object where the schema has a list.
	persons200 := doc.Paths["/find/persons"].Get.Responses["200"].Content["application/json"].Schema
	for _, body := range []string{`[{"bogus": 1}]`, `[{"party": {"partyUuid": 1}}]`, `{}`} {
		var value any
		json.Unmarshal([]byte(body), &value)
		v := validator{doc: doc}
		if v.validate(persons200, value, ""); len(v.errors) == 0 {
			t.Errorf("%s matches the schema of the persons", body)
		}
	}

	for _, tt := range tests {
		rec := get(testServer(tt.tenor, tt.register), tt.target)
		if rec.Code != tt.status {
			t.Errorf("%s: status = %d, want %d, body = %.300s", tt.target, rec.Code, tt.status, rec.Body)
			continue
		}
		path, _, _ := strings.Cut(tt.target, "?")
		response := doc.Paths[path].Get.Responses[fmt.Sprint(tt.status)]
		if response == nil || response.Content[rec.Header().Get("Content-Type")] == nil {
			t.Errorf("%s: %d %s is not in the document", tt.target, tt.status, rec.Header().Get("Content-Type"))
			continue
		}
		var body any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: %v", tt.target, err)
		}
		v := validator{doc: doc}
		v.validate(response.Content[rec.Header().Get("Content-Type")].Schema, body, "")
		if len(v.errors) > 0 {
			t.Errorf("%s does not match its schema:\n%s", tt.target, strings.Join(v.errors[:min(len(v.errors), 20)], "\n"))
		}
	}
}

// validator checks a JSON value against the schemas swag makes.
type validator struct {
	doc    *openapi.Document
	errors []string
}

func (v *validator) errorf(path, format string, args ...any) {
	v.errors = append(v.errors, cmp.Or(path, "$")+": "+fmt.Sprintf(format, args...))
}

func (v *validator) validate(s *openapi.Schema, value any, path string) {
	if name, ok := strings.CutPrefix(s.Ref, openapi.RefPrefix); ok {
		s = v.doc.Components.Schemas[name]
		if s == nil {
			v.errorf(path, "no component %s", name)
			return
		}
	}
	if s.OneOf != nil {
		matches := 0
		for _, branch := range s.OneOf {
			try := validator{doc: v.doc}
			if try.validate(branch, value, path); len(try.errors) == 0 {
				matches++
			}
		}
		if matches != 1 {
			v.errorf(path, "matches %d of oneOf, want 1", matches)
		}
		return
	}
	if s.Type == "" || value == nil && path != "" {
		return
	}

	if got := jsonType(value); got != s.Type && !(got == "integer" && s.Type == "number") {
		v.errorf(path, "is %s, want %s", got, s.Type)
		return
	}
	switch value := value.(type) {
	case string:
		if s.Enum != nil && !slices.Contains(s.Enum, value) {
			v.errorf(path, "%q is not one of %v", value, s.Enum)
		}
	case float64:
		if s.Minimum != nil && value < *s.Minimum {
			v.errorf(path, "%v is less than %v", value, *s.Minimum)
		}
	case []any:
		for i, item := range value {
			v.validate(s.Items, item, fmt.Sprintf("%s[%d]", path, i))
		}
	case map[string]any:
		for _, name := range s.Required {
			if _, ok := value[name]; !ok {
				v.errorf(path, "has no %s", name)
			}
		}
		for name, item := range value {
			property := s.Properties[name]
			if property == nil {
				property = s.AdditionalProperties
			}
			if property == nil {
				v.errorf(path, "has %s, which the schema does not", name)
				continue
			}
			v.validate(property, item, path+"."+name)
		}
	}
}

// jsonType is the JSON Schema type of a value from encoding/json.
func jsonType(value any) string {
	switch value := value.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		if value == math.Trunc(value) {
			return "integer"
		}
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return fmt.Sprintf("%T", value)
}
