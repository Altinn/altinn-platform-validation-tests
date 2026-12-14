package serve

import (
	"bytes"
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/openapi"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

// The files made from the OpenAPI document: a copy of it, and the types of
// the K6 client, which follows it.
const (
	openAPIFile = "../../openapi.json"
	k6TypesFile = "../../../../K6/clients/testudo/testudo.types.js"
)

// k6TypesHeader is the comment at the top of the K6 types.
const k6TypesHeader = `Types of testudo serve, from its OpenAPI document,
helpers/testudo/openapi.json. Made by make openapi in helpers/testudo from the
Go types the JSON is written from: do not edit, but change those and run make
openapi again.`

var update = flag.Bool("update", false, "write openapi.json and the K6 types from the code")

// TestOpenAPIFile fails when openapi.json, or the types of the K6 client,
// are not what the code makes. make openapi writes them.
func TestOpenAPIFile(t *testing.T) {
	doc := openAPIDocument([]openapi.Server{clusterServer})
	data, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string][]byte{
		openAPIFile: data,
		k6TypesFile: openapi.JSDoc(doc, k6TypesHeader),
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
		var doc struct {
			OpenAPI string           `json:"openapi"`
			Servers []openapi.Server `json:"servers"`
			Paths   map[string]any   `json:"paths"`
		}
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" ||
			json.Unmarshal(rec.Body.Bytes(), &doc) != nil || doc.OpenAPI != openapi.Version {
			t.Fatalf("%q: status = %d, content type = %q, body = %.200s", prefix, rec.Code, rec.Header().Get("Content-Type"), rec.Body)
		}
		// Each endpoint is in the document, and served.
		for _, e := range endpoints() {
			if doc.Paths[e.path] == nil {
				t.Errorf("%q: %s is not in the document", prefix, e.path)
			}
		}
		// The server is where the document was fetched from.
		if prefix == "" && doc.Servers != nil || prefix != "" && (len(doc.Servers) != 1 || doc.Servers[0].URL != prefix) {
			t.Errorf("%q: servers = %+v", prefix, doc.Servers)
		}
	}
}

// TestOpenAPIParameters checks that each find endpoint takes the parameters
// in the document, and no others.
func TestOpenAPIParameters(t *testing.T) {
	s := testServer(nil, nil)
	for _, e := range endpoints() {
		if !e.find {
			continue
		}
		for _, p := range e.parameters {
			// An empty value, as the other checks fail later, or need Tenor.
			rec := get(s, e.path+"?"+p.name+"=x&env=nowhere")
			if strings.Contains(rec.Body.String(), "unknown query parameter") {
				t.Errorf("%s does not take %s: %s", e.path, p.name, rec.Body)
			}
		}
		if rec := get(s, e.path+"?nope"); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `unknown query parameter \"nope\"`) {
			t.Errorf("%s?nope: status = %d, body = %s", e.path, rec.Code, rec.Body)
		}
	}
}

// TestOpenAPIResponsesMatchSchemas checks the JSON that the endpoints answer
// with against the schemas in the document, strictly: a property the schema
// does not have is an error too, so a field the generator missed is found.
func TestOpenAPIResponsesMatchSchemas(t *testing.T) {
	doc := openAPIDocument(nil)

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
	// The check itself finds a property the schema does not have, a missing
	// required one, and a wrong type.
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
		media := response.Content[rec.Header().Get("Content-Type")]
		if media == nil {
			t.Errorf("%s: %d %s is not in the document", tt.target, tt.status, rec.Header().Get("Content-Type"))
			continue
		}
		var body any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: %v", tt.target, err)
		}
		v := validator{doc: doc}
		v.validate(media.Schema, body, "")
		if len(v.errors) > 0 {
			t.Errorf("%s does not match its schema:\n%s", tt.target, strings.Join(v.errors[:min(len(v.errors), 20)], "\n"))
		}
	}
}

// validator checks a JSON value against the schemas the generator makes.
type validator struct {
	doc    *openapi.Document
	errors []string
}

func (v *validator) errorf(path, format string, args ...any) {
	v.errors = append(v.errors, cmp.Or(path, "$")+": "+fmt.Sprintf(format, args...))
}

func (v *validator) validate(s *openapi.Schema, value any, path string) {
	if name, ok := strings.CutPrefix(s.Ref, "#/components/schemas/"); ok {
		s = v.doc.Components.Schemas[name]
		if s == nil {
			v.errorf(path, "no component %s", name)
			return
		}
	}
	if s.AnyOf != nil {
		for _, branch := range s.AnyOf {
			try := validator{doc: v.doc}
			try.validate(branch, value, path)
			if len(try.errors) == 0 {
				return
			}
		}
		v.errorf(path, "matches none of anyOf")
		return
	}
	if s.Type == nil {
		return
	}

	types, ok := s.Type.([]string)
	if !ok {
		types = []string{s.Type.(string)}
	}
	if got := jsonType(value); !slices.Contains(types, got) && !(got == "integer" && slices.Contains(types, "number")) {
		v.errorf(path, "is %s, want %v", got, types)
		return
	}
	switch value := value.(type) {
	case string:
		if s.Enum != nil && !slices.Contains(s.Enum, value) {
			v.errorf(path, "%q is not one of %v", value, s.Enum)
		}
	case float64:
		if s.Minimum != nil && value < float64(*s.Minimum) {
			v.errorf(path, "%v is less than %d", value, *s.Minimum)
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
			property := s.AdditionalProperties
			for _, p := range s.Properties {
				if p.Name == name {
					property = p.Schema
				}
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
