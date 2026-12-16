package serve

// The OpenAPI document of testudo serve, which swag (github.com/swaggo/swag)
// makes from the comments that start with @: the general API info in api.go,
// the comments on the handlers, and those on the types they answer with. make
// openapi writes it to openapi.json, which testudo serve embeds and serves at
// GET /openapi.json, and the K6 client's types from it. .swaggo has the types
// swag documents as others.
//
// The document is also the list of each endpoint's query parameters, which
// onlyParameters reads: an endpoint takes the parameters its @Param comments
// have, and no others.

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/openapi"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/freg"
)

// openAPIFile is the OpenAPI document that make openapi writes. Its server is
// testudo serve in the k6 cluster.
//
//go:embed openapi.json
var openAPIFile []byte

// openAPIDocument is openAPIFile read.
var openAPIDocument = sync.OnceValue(func() *openapi.Document {
	doc, err := openapi.Parse(openAPIFile)
	if err != nil {
		// TestOpenAPIFile reads it too, so this cannot happen in a build
		// that passed the tests.
		panic("serve: openapi.json: " + err.Error())
	}
	return doc
})

// queryParameters are the names of the query parameters of the endpoint at
// path in the OpenAPI document.
func queryParameters(path string) []string {
	var names []string
	if item := openAPIDocument().Paths[path]; item != nil && item.Get != nil {
		for _, p := range item.Get.Parameters {
			if p.In == "query" {
				names = append(names, p.Name)
			}
		}
	}
	return names
}

// openAPI is GET /openapi.json: the OpenAPI document of the API. Its server is
// where it was fetched from: the path prefix, such as /api, which a client
// reads as relative to the document, or without one the document's own host.
//
// @Summary		This document
// @Description	The OpenAPI document of testudo serve, made from its code.
// @Id				GetOpenAPI
// @Tags			OpenAPI
// @Produce		json
// @Success		200	{object}	object	"The OpenAPI document."
// @Router			/openapi.json [get]
func (s *server) openAPI(w http.ResponseWriter, r *http.Request) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(openAPIFile, &doc); err != nil {
		writeError(w, err)
		return
	}
	delete(doc, "servers")
	if s.pathPrefix != "" {
		doc["servers"], _ = json.Marshal([]openapi.Server{{URL: s.pathPrefix}})
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b.Bytes())
}

// errorBody is the body of an error response.
//
// @Description	What went wrong.
type errorBody struct {
	// Error says what went wrong.
	Error string `json:"error"`
} // @name Error

// rollePerson is parties.RollePerson in the document, where .swaggo puts it in
// its place. swag fails on a type that embeds one it is still reading, as
// RollePerson does Person inside Person (github.com/swaggo/swag/issues/1939),
// so this has Person's fields instead of Person. The JSON is the same: brreg's
// foedselsnummer and the person's. .swaggo puts parties.Organization in the
// place of parties.RolleVirksomhet the same way, since brreg's
// organisasjonsnummer is one of the organization's fields.
//
// @Description	The person who holds a role: the fødselsnummer in Enhetsregisteret, and the person's document in Folkeregisteret and party in Register when testudo found them.
type rollePerson struct {
	brreg.RollePerson
	*freg.Folkeregisterperson
	Party         *register.Person                 `json:"party,omitempty"`
	ExternalRoles []parties.ExternalRoleAssignment `json:"externalRoles,omitzero"`
} // @name RollePerson

// anyJSON is json.RawMessage in the document, where .swaggo puts it in its
// place: any JSON value, where swag would say an array of numbers.
type anyJSON any
