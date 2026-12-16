// Package openapi reads the OpenAPI document of testudo serve, which swag
// makes from the comments in cmd/serve, and writes the types of its K6 client
// from it. The types have only what swag's documents use.
package openapi

import (
	"encoding/json"
)

// Document is an OpenAPI 3.1 document.
type Document struct {
	OpenAPI    string               `json:"openapi"`
	Info       Info                 `json:"info"`
	Servers    []Server             `json:"servers,omitempty"`
	Paths      map[string]*PathItem `json:"paths"`
	Components Components           `json:"components"`
}

// Info is the title, description and version of the API.
type Info struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Version     string `json:"version"`
}

// Server is an address the API is served at.
type Server struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

// PathItem is the operations on a path. testudo serve only has GET.
type PathItem struct {
	Get *Operation `json:"get,omitempty"`
}

// Operation is an endpoint.
type Operation struct {
	Summary     string               `json:"summary,omitempty"`
	OperationID string               `json:"operationId"`
	Parameters  []Parameter          `json:"parameters,omitempty"`
	Responses   map[string]*Response `json:"responses"`
}

// Parameter is a parameter of an operation, such as a query parameter.
type Parameter struct {
	Name        string  `json:"name"`
	In          string  `json:"in"`
	Description string  `json:"description,omitempty"`
	Schema      *Schema `json:"schema"`
}

// Response is a response of an operation, by status code.
type Response struct {
	Description string                `json:"description"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

// MediaType is the body of a response with one content type.
type MediaType struct {
	Schema *Schema `json:"schema"`
}

// Components are the schemas that other schemas refer to with $ref.
type Components struct {
	Schemas map[string]*Schema `json:"schemas,omitempty"`
}

// Schema is a JSON Schema, which OpenAPI 3.1 uses as it is. The zero Schema
// allows any value.
type Schema struct {
	Ref                  string             `json:"$ref,omitempty"`
	Description          string             `json:"description,omitempty"`
	Type                 string             `json:"type,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	Required             []string           `json:"required,omitempty"`
	AdditionalProperties *Schema            `json:"additionalProperties,omitempty"`
	OneOf                []*Schema          `json:"oneOf,omitempty"`
	Enum                 []string           `json:"enum,omitempty"`
	Default              any                `json:"default,omitempty"`
	Minimum              *float64           `json:"minimum,omitempty"`
	Maximum              *float64           `json:"maximum,omitempty"`
}

// RefPrefix is in front of the name of the component a $ref refers to.
const RefPrefix = "#/components/schemas/"

// Parse reads an OpenAPI document.
func Parse(data []byte) (*Document, error) {
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}
