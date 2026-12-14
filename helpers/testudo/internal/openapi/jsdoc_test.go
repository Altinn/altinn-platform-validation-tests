package openapi

import (
	"strings"
	"testing"
)

func TestJSDoc(t *testing.T) {
	doc := &Document{
		Paths: map[string]*PathItem{
			"/find/things": {Get: &Operation{
				OperationID: "FindThings",
				Parameters: []Parameter{
					{Name: "count", In: "query", Description: "How many.", Schema: &Schema{Type: "integer"}},
					{Name: "unit-type", In: "query", Description: "AS or ENK.", Schema: &Schema{Type: "array", Items: &Schema{Type: "string", Enum: []string{"AS", "ENK"}}}},
				},
			}},
			"/metrics": {Get: &Operation{OperationID: "GetMetrics"}},
		},
		Components: Components{Schemas: map[string]*Schema{
			"Thing": {
				Type:        "object",
				Description: "A thing, */ not the end.",
				Properties: map[string]*Schema{
					"id":       {Type: "string", Description: "The ID,\nover two lines."},
					"e-post":   {Type: "string"},
					"children": {Type: "array", Items: &Schema{Ref: RefPrefix + "Thing"}},
					"owner":    {OneOf: []*Schema{{Ref: RefPrefix + "Thing"}, {Ref: RefPrefix + "freg.Foedsel"}}},
					"labels":   {Type: "object", AdditionalProperties: &Schema{Type: "boolean"}},
					"raw":      {},
				},
				Required: []string{"id"},
			},
			"freg.Foedsel": {Type: "object", Properties: map[string]*Schema{"foedselsdato": {Type: "string"}}},
		}},
	}
	got := string(JSDoc(doc, "Made by a test.\n\nDo not edit."))

	for _, want := range []string{
		"// Made by a test.\n//\n// Do not edit.\n",
		// The query parameters of each operation that has them. unit-type
		// cannot be a @property either, nor described in the type.
		" * The query parameters of FindThings, GET /find/things.\n *\n" +
			" * - unit-type: AS or ENK.\n *\n" +
			" * @typedef {FindThingsQueryProperties & {\"unit-type\"?: Array<\"AS\"|\"ENK\">}} FindThingsQuery\n */\n",
		" * The properties of FindThingsQuery but unit-type, whose names a @property cannot have.\n *\n" +
			" * @typedef {object} FindThingsQueryProperties\n" +
			" * @property {number} [count] How many.\n */\n",
		// e-post cannot be a @property. The properties are in order of name.
		" * A thing, *\\/ not the end.\n *\n * @typedef {ThingProperties & {\"e-post\"?: string}} Thing\n",
		" * @typedef {object} ThingProperties\n" +
			" * @property {Array<Thing>} [children]\n" +
			" * @property {string} id The ID, over two lines.\n" +
			" * @property {{[key: string]: boolean}} [labels]\n" +
			" * @property {Thing|FregFoedsel} [owner]\n" +
			" * @property {*} [raw]\n */\n",
		// A component in a package is named after both.
		" * @typedef {object} FregFoedsel\n * @property {string} [foedselsdato]\n */\n",
		"\nexport const FindThingsQuery = undefined;\nexport const FregFoedsel = undefined;\nexport const Thing = undefined;\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "GetMetricsQuery") || strings.Contains(got, "export const ThingProperties") {
		t.Errorf("typedefs that should not be there:\n%s", got)
	}
}
