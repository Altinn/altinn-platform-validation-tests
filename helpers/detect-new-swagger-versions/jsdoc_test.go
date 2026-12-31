package main

import (
	"strings"
	"testing"
)

// document is an OpenAPI document with one schema of each kind the
// generator must handle, in 3.0 or 3.1.
func document(t *testing.T, version string) *Document {
	t.Helper()
	nullableName := `"type": "string", "nullable": true`
	if strings.HasPrefix(version, "3.1") {
		nullableName = `"type": ["string", "null"]`
	}
	doc, err := ParseDocument([]byte(`{
  "openapi": "` + version + `",
  "info": {"title": "Test", "version": "1"},
  "paths": {
    "/test/api/v1/filetransfer": {
      "get": {
        "tags": ["FileTransfer"],
        "parameters": [
          {"name": "status", "in": "query", "schema": {"$ref": "#/components/schemas/Status"}},
          {"name": "fileTransferId", "in": "path", "required": true, "schema": {"type": "string"}}
        ]
      }
    },
    "/test/api/v1/search": {
      "get": {
        "operationId": "Search",
        "parameters": [{"name": "page.size", "in": "query", "required": true, "schema": {"type": "integer"}}]
      }
    }
  },
  "components": {
    "schemas": {
      "Status": {"enum": ["Initialized", "Published"], "type": "string"},
      "Level": {"enum": [0, 1, 2], "type": "integer", "format": "int32"},
      "Party.Urn": {"type": "string"},
      "Base": {"type": "object", "properties": {"id": {"type": "string"}}, "required": ["id"]},
      "Derived": {
        "allOf": [{"$ref": "#/components/schemas/Base"}],
        "type": "object",
        "properties": {"level": {"$ref": "#/components/schemas/Level"}}
      },
      "Model": {
        "type": "object",
        "required": ["name"],
        "additionalProperties": false,
        "properties": {
          "name": {` + nullableName + `, "description": "The name."},
          "status": {"nullable": true, "oneOf": [{"$ref": "#/components/schemas/Status"}]},
          "party": {"allOf": [{"$ref": "#/components/schemas/Party.Urn"}], "readOnly": true},
          "labels": {"type": "object", "additionalProperties": {"type": "string"}},
          "extra": {"type": "object", "additionalProperties": false, "patternProperties": {"^.{1,50}$": {"type": "string"}}},
          "any": {}
        }
      }
    }
  }
}`))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestJSDoc(t *testing.T) {
	for _, version := range []string{"3.0.4", "3.1.0"} {
		t.Run(version, func(t *testing.T) {
			js, warnings, err := JSDoc(document(t, version), "Test.")
			if err != nil {
				t.Fatal(err)
			}
			text := string(js)
			for _, want := range []string{
				// A query typedef without operationId is named after the
				// method and path, with the tag's case.
				" * @typedef {object} GetFileTransferQuery\n * @property {Status} [status]\n */",
				// One with an operationId is named after it; a parameter that
				// is not an identifier is in the type instead.
				" * @typedef {{\"page.size\": number}} SearchQuery",
				`@typedef {"Initialized"|"Published"} Status`,
				"@typedef {0|1|2} Level",
				"@typedef {string} PartyUrn",
				"@typedef {DerivedProperties & Base} Derived",
				" * @property {Level} [level]",
				// required decides [optional]; nullable and type lists say null.
				" * @property {string|null} name The name.",
				" * @property {Status|null} [status]",
				" * @property {PartyUrn} [party] Read-only.",
				" * @property {{[key: string]: string}} [labels]",
				" * @property {{[key: string]: string}} [extra]",
				" * @property {*} [any]",
				"export const GetFileTransferQuery = undefined;",
			} {
				if !strings.Contains(text, want) {
					t.Errorf("the typedefs do not have\n%s\nin\n%s", want, text)
				}
			}
			if strings.Contains(text, "export const DerivedProperties") {
				t.Error("DerivedProperties is exported, but only makes up Derived")
			}
			if len(warnings) != 1 || !strings.Contains(warnings[0], "GET /test/api/v1/filetransfer has no operationId") {
				t.Errorf("warnings are %q", warnings)
			}
		})
	}
}

func TestJSDocNameCollision(t *testing.T) {
	doc, err := ParseDocument([]byte(`{"openapi": "3.0.1", "paths": {}, "components": {"schemas": {
		"A.B": {"type": "string"}, "AB": {"type": "string"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := JSDoc(doc, ""); err == nil || !strings.Contains(err.Error(), "typedef AB") {
		t.Errorf("err is %v, want the components that would both be AB", err)
	}
}
