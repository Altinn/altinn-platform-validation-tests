package openapi

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type base struct {
	Name  string `json:"name"`
	Shown string `json:"shown"`
	Clash string `json:"clash"`
}

type other struct {
	Clash string `json:"clash"`
	Kept  string
}

type entity interface{ entity() }

type node struct {
	*base
	other
	// Shown is less deep than the one in base, so it wins.
	Shown    []string        `json:"shown,omitempty"`
	Children []node          `json:"children"`
	Next     *node           `json:"next,omitempty"`
	Any      json.RawMessage `json:"any"`
	Count    uint            `json:"count"`
	Labels   map[string]int  `json:"labels,omitzero"`
	Entity   entity          `json:"entity,omitempty"`
	Hidden   string          `json:"-"`
	private  string
}

func (*node) entity() {}

func TestSchema(t *testing.T) {
	g := NewGenerator()
	g.Implement(reflect.TypeFor[entity](), reflect.TypeFor[*node]())
	g.Describe(reflect.TypeFor[node](), "A node.")

	if got := g.Schema(reflect.TypeFor[[]node]()); got.Type != "array" || got.Items.Ref != "#/components/schemas/OpenapiNode" {
		t.Fatalf("[]node = %+v", got)
	}
	s := g.Schemas["OpenapiNode"]
	if s == nil || s.Description != "A node." {
		t.Fatalf("schemas = %v", g.Schemas)
	}

	var names []string
	properties := map[string]*Schema{}
	for _, p := range s.Properties {
		names = append(names, p.Name)
		properties[p.Name] = p.Schema
	}
	// name from the embedded *base, but not clash, which other has at the
	// same depth, nor base's shown, which node has less deep. Kept is
	// promoted from other without a tag.
	if want := []string{"name", "Kept", "shown", "children", "next", "any", "count", "labels", "entity"}; !slices.Equal(names, want) {
		t.Errorf("properties = %v, want %v", names, want)
	}
	// The fields of an embedded pointer are left out when it is nil, and so
	// are those with omitempty or omitzero.
	if want := []string{"Kept", "children", "any", "count"}; !slices.Equal(s.Required, want) {
		t.Errorf("required = %v, want %v", s.Required, want)
	}

	// A slice without omitempty is null when nil.
	if got := properties["children"]; !slices.Equal(got.Type.([]string), []string{"array", "null"}) || got.Items.Ref != "#/components/schemas/OpenapiNode" {
		t.Errorf("children = %+v", got)
	}
	if got := properties["shown"]; got.Type != "array" {
		t.Errorf("shown = %+v", got)
	}
	if got := properties["next"]; got.Ref != "#/components/schemas/OpenapiNode" {
		t.Errorf("next = %+v", got)
	}
	if got := properties["any"]; !reflect.DeepEqual(got, &Schema{}) {
		t.Errorf("any = %+v", got)
	}
	if got := properties["count"]; got.Type != "integer" || *got.Minimum != 0 {
		t.Errorf("count = %+v", got)
	}
	if got := properties["labels"]; got.Type != "object" || got.AdditionalProperties.Type != "integer" {
		t.Errorf("labels = %+v", got)
	}
	if got := properties["entity"]; len(got.AnyOf) != 1 || got.AnyOf[0].Ref != "#/components/schemas/OpenapiNode" {
		t.Errorf("entity = %+v", got)
	}
}

func TestSchemaNamesAndMarshalers(t *testing.T) {
	g := NewGenerator()
	g.Prefix("openapi", "My")
	if got := g.Schema(reflect.TypeFor[other]()); got.Ref != "#/components/schemas/MyOther" {
		t.Errorf("other = %+v", got)
	}
	g.Name(reflect.TypeFor[base](), "Base")
	if got := g.Schema(reflect.TypeFor[base]()); got.Ref != "#/components/schemas/Base" || g.Schemas["Base"] == nil {
		t.Errorf("base = %+v, schemas = %v", got, g.Schemas)
	}

	// Two types with one name, and a type that marshals itself, are mistakes
	// in the code, not in a request.
	for name, f := range map[string]func(){
		"name taken": func() { g.Name(reflect.TypeFor[entity](), "Base") },
		"marshaler":  func() { g.Schema(reflect.TypeFor[marshals]()) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			f()
		}()
	}
}

type marshals struct{}

func (marshals) MarshalJSON() ([]byte, error) { return []byte("{}"), nil }

func TestPropertiesKeepTheirOrder(t *testing.T) {
	s := &Schema{Type: "object", Properties: Properties{{"b", &Schema{Type: "string"}}, {"a", &Schema{Description: "<a & b>"}}}}
	d := &Document{OpenAPI: Version, Paths: map[string]*PathItem{}, Components: Components{Schemas: map[string]*Schema{"s": s}}}
	data, err := d.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var compact map[string]any
	if err := json.Unmarshal(data, &compact); err != nil {
		t.Fatalf("%v: %s", err, data)
	}
	want := `"properties": {
          "b": {
            "type": "string"
          },
          "a": {
            "description": "<a & b>"
          }
        }`
	if !strings.Contains(string(data), want) {
		t.Errorf("document = %s", data)
	}
}

// TestFieldsAreThoseEncodingJSONWrites checks the rules against encoding/json
// itself: a node with every field set has exactly the properties of its
// schema, in their order.
func TestFieldsAreThoseEncodingJSONWrites(t *testing.T) {
	n := node{
		base:     &base{Name: "n", Shown: "base", Clash: "base"},
		other:    other{Clash: "other", Kept: "k"},
		Shown:    []string{"node"},
		Children: []node{},
		Next:     &node{},
		Any:      json.RawMessage(`1`),
		Count:    1,
		Labels:   map[string]int{"a": 1},
		Entity:   &node{},
		Hidden:   "h",
		private:  "p",
	}
	data, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.Token() // {
	var written []string
	for dec.More() {
		key, _ := dec.Token()
		written = append(written, key.(string))
		var value json.RawMessage
		dec.Decode(&value)
	}

	var names []string
	for _, f := range jsonFields(reflect.TypeFor[node]()) {
		names = append(names, f.name)
	}
	if !slices.Equal(names, written) {
		t.Errorf("fields = %v, encoding/json writes %v", names, written)
	}
}
