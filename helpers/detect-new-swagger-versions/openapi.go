package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Document is an OpenAPI 3.0 or 3.1 document, with only what the types need.
type Document struct {
	OpenAPI    string               `json:"openapi"`
	Info       Info                 `json:"info"`
	Paths      map[string]*PathItem `json:"paths"`
	Components Components           `json:"components"`
}

// Info is the title and version of the API.
type Info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// PathItem is the operations on a path, and the parameters they share.
type PathItem struct {
	Parameters []*Parameter `json:"parameters,omitempty"`
	Get        *Operation   `json:"get,omitempty"`
	Put        *Operation   `json:"put,omitempty"`
	Post       *Operation   `json:"post,omitempty"`
	Delete     *Operation   `json:"delete,omitempty"`
	Options    *Operation   `json:"options,omitempty"`
	Head       *Operation   `json:"head,omitempty"`
	Patch      *Operation   `json:"patch,omitempty"`
	Trace      *Operation   `json:"trace,omitempty"`
}

// Operations gives the operations on the path, by method, in a fixed order.
func (p *PathItem) Operations() []MethodOperation {
	var list []MethodOperation
	for _, m := range []MethodOperation{
		{"GET", p.Get}, {"PUT", p.Put}, {"POST", p.Post}, {"DELETE", p.Delete},
		{"OPTIONS", p.Options}, {"HEAD", p.Head}, {"PATCH", p.Patch}, {"TRACE", p.Trace},
	} {
		if m.Operation != nil {
			list = append(list, m)
		}
	}
	return list
}

// MethodOperation is an operation and its HTTP method.
type MethodOperation struct {
	Method    string
	Operation *Operation
}

// Operation is an endpoint.
type Operation struct {
	OperationID string       `json:"operationId,omitempty"`
	Summary     string       `json:"summary,omitempty"`
	Tags        []string     `json:"tags,omitempty"`
	Parameters  []*Parameter `json:"parameters,omitempty"`
	RequestBody *RequestBody `json:"requestBody,omitempty"`
	Deprecated  bool         `json:"deprecated,omitempty"`
}

// Parameter is a parameter of an operation, such as a query parameter, or a
// $ref to one in the components.
type Parameter struct {
	Ref         string  `json:"$ref,omitempty"`
	Name        string  `json:"name"`
	In          string  `json:"in"`
	Description string  `json:"description,omitempty"`
	Required    bool    `json:"required,omitempty"`
	Deprecated  bool    `json:"deprecated,omitempty"`
	Schema      *Schema `json:"schema,omitempty"`
}

// RequestBody is the body of an operation, or a $ref to one in the components.
type RequestBody struct {
	Ref         string                `json:"$ref,omitempty"`
	Description string                `json:"description,omitempty"`
	Required    bool                  `json:"required,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

// MediaType is a body with one content type.
type MediaType struct {
	Schema *Schema `json:"schema,omitempty"`
}

// Components are what $refs refer to.
type Components struct {
	Schemas       map[string]*Schema      `json:"schemas,omitempty"`
	Parameters    map[string]*Parameter   `json:"parameters,omitempty"`
	RequestBodies map[string]*RequestBody `json:"requestBodies,omitempty"`
}

// Schema is a schema of OpenAPI 3.0, or the JSON Schema of OpenAPI 3.1, with
// the keywords of both that decide a type. The zero Schema allows any value.
type Schema struct {
	Ref         string `json:"$ref,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	// Type is a list in 3.1, where "null" in it means nullable.
	Type   Types  `json:"type,omitempty"`
	Format string `json:"format,omitempty"`
	// Nullable is 3.0's way to allow null.
	Nullable             bool                  `json:"nullable,omitempty"`
	Enum                 []json.RawMessage     `json:"enum,omitempty"`
	Const                json.RawMessage       `json:"const,omitempty"`
	Items                *Schema               `json:"items,omitempty"`
	Properties           Properties            `json:"properties,omitempty"`
	Required             []string              `json:"required,omitempty"`
	AdditionalProperties *AdditionalProperties `json:"additionalProperties,omitempty"`
	PatternProperties    map[string]*Schema    `json:"patternProperties,omitempty"`
	AllOf                []*Schema             `json:"allOf,omitempty"`
	OneOf                []*Schema             `json:"oneOf,omitempty"`
	AnyOf                []*Schema             `json:"anyOf,omitempty"`
	ReadOnly             bool                  `json:"readOnly,omitempty"`
	WriteOnly            bool                  `json:"writeOnly,omitempty"`
	Deprecated           bool                  `json:"deprecated,omitempty"`
}

// Types is the type keyword: one type in 3.0, one or a list in 3.1.
type Types []string

// UnmarshalJSON reads a type or a list of types.
func (t *Types) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*t = Types{one}
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("type is neither a string nor a list of strings: %s", data)
	}
	*t = list
	return nil
}

// AdditionalProperties is true, false, or the schema of the other properties.
type AdditionalProperties struct {
	Allowed bool
	Schema  *Schema
}

// UnmarshalJSON reads a boolean or a schema. An empty schema allows any
// value, as true does.
func (a *AdditionalProperties) UnmarshalJSON(data []byte) error {
	switch strings.TrimSpace(string(data)) {
	case "true":
		a.Allowed = true
		return nil
	case "false":
		a.Allowed = false
		return nil
	}
	a.Allowed = true
	return json.Unmarshal(data, &a.Schema)
}

// Properties are the properties of an object schema, in the order of the
// document, which is the order of the fields in the service's own models.
type Properties struct {
	Names   []string
	Schemas map[string]*Schema
}

// UnmarshalJSON reads the properties and keeps their order.
func (p *Properties) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if _, err := dec.Token(); err != nil {
		return err
	}
	p.Schemas = map[string]*Schema{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		name := token.(string)
		var s Schema
		if err := dec.Decode(&s); err != nil {
			return fmt.Errorf("property %s: %w", name, err)
		}
		p.Names = append(p.Names, name)
		p.Schemas[name] = &s
	}
	_, err := dec.Token()
	return err
}

// Len gives the number of properties.
func (p Properties) Len() int { return len(p.Names) }

// ParseDocument reads an OpenAPI 3.0 or 3.1 document in JSON.
func ParseDocument(data []byte) (*Document, error) {
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.0") && !strings.HasPrefix(doc.OpenAPI, "3.1") {
		return nil, fmt.Errorf("openapi %q: only 3.0 and 3.1 are supported", doc.OpenAPI)
	}
	return &doc, nil
}
