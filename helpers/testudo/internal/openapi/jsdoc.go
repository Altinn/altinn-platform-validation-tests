package openapi

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// identifier is a name a JSDoc @property can have.
var identifier = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// JSDoc writes the document as JSDoc typedefs for a K6 client: one for the
// query parameters of each operation, named after its operationId with Query,
// e.g. FindPersonsQuery, and one for each component. header is written first,
// as // comments. Each typedef is also exported as a constant, as the
// .types.js files of the K6 clients do, so a client can import it.
func JSDoc(doc *Document, header string) []byte {
	var b strings.Builder
	for line := range strings.SplitSeq(strings.TrimSpace(header), "\n") {
		b.WriteString(strings.TrimRight("// "+line, " ") + "\n")
	}

	var names []string
	for _, p := range slices.Sorted(maps.Keys(doc.Paths)) {
		op := doc.Paths[p].Get
		if op == nil || len(op.Parameters) == 0 {
			continue
		}
		name := op.OperationID + "Query"
		names = append(names, name)
		var properties []jsProperty
		for _, param := range op.Parameters {
			properties = append(properties, jsProperty{name: param.Name, schema: param.Schema, description: param.Description})
		}
		writeTypedef(&b, name, "The query parameters of "+op.OperationID+", GET "+p+".", properties)
	}

	for _, name := range slices.Sorted(maps.Keys(doc.Components.Schemas)) {
		names = append(names, name)
		s := doc.Components.Schemas[name]
		if s.Type != "object" || s.Properties == nil {
			b.WriteString("\n/**\n")
			writeDescription(&b, s.Description)
			fmt.Fprintf(&b, " * @typedef {%s} %s\n */\n", jsType(s), name)
			continue
		}
		var properties []jsProperty
		for _, p := range s.Properties {
			properties = append(properties, jsProperty{name: p.Name, schema: p.Schema, description: p.Schema.Description, required: slices.Contains(s.Required, p.Name)})
		}
		writeTypedef(&b, name, s.Description, properties)
	}

	b.WriteString("\n")
	for _, name := range slices.Sorted(slices.Values(names)) {
		fmt.Fprintf(&b, "export const %s = undefined;\n", name)
	}
	return []byte(b.String())
}

// jsProperty is a property of a typedef.
type jsProperty struct {
	name        string
	schema      *Schema
	description string
	required    bool
}

// writeTypedef writes an object typedef. A property whose name is not an
// identifier, such as e-post, cannot be a @property, so the typedef is then
// the others, under name with Properties, and an object type with those.
func writeTypedef(b *strings.Builder, name, description string, properties []jsProperty) {
	var named, quoted []jsProperty
	for _, p := range properties {
		if identifier.MatchString(p.name) {
			named = append(named, p)
		} else {
			quoted = append(quoted, p)
		}
	}

	object := name
	if len(quoted) > 0 {
		object = name + "Properties"
		var fields []string
		for _, p := range quoted {
			optional := "?"
			if p.required {
				optional = ""
			}
			fields = append(fields, strconv.Quote(p.name)+optional+": "+jsType(p.schema))
		}
		// The type cannot describe the quoted properties, so the description
		// does, after the typedef's own.
		var lines []string
		if description != "" {
			lines = append(lines, oneLine(description))
		}
		var items []string
		for _, p := range quoted {
			if p.description != "" {
				items = append(items, "- "+p.name+": "+oneLine(p.description))
			}
		}
		if len(lines) > 0 && len(items) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, items...)

		b.WriteString("\n/**\n")
		for _, line := range lines {
			b.WriteString(strings.TrimRight(" * "+line, " ") + "\n")
		}
		if len(lines) > 0 {
			b.WriteString(" *\n")
		}
		fmt.Fprintf(b, " * @typedef {%s & {%s}} %s\n */\n", object, strings.Join(fields, ", "), name)
		description = "The properties of " + name + " but " + strings.Join(names(quoted), ", ") + ", whose names a @property cannot have."
	}

	b.WriteString("\n/**\n")
	writeDescription(b, description)
	fmt.Fprintf(b, " * @typedef {object} %s\n", object)
	for _, p := range named {
		propertyName := p.name
		if !p.required {
			propertyName = "[" + propertyName + "]"
		}
		line := fmt.Sprintf(" * @property {%s} %s", jsType(p.schema), propertyName)
		if p.description != "" {
			line += " " + oneLine(p.description)
		}
		b.WriteString(line + "\n")
	}
	b.WriteString(" */\n")
}

// names gives the names of the properties.
func names(properties []jsProperty) []string {
	list := make([]string, len(properties))
	for i, p := range properties {
		list[i] = p.name
	}
	return list
}

// writeDescription writes description and the empty line before the tags,
// or nothing when there is none.
func writeDescription(b *strings.Builder, description string) {
	if description == "" {
		return
	}
	b.WriteString(" * " + oneLine(description) + "\n *\n")
}

// oneLine keeps text on its line of the comment, which it cannot end.
func oneLine(text string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(text), " "), "*/", "*\\/")
}

// jsType gives the JSDoc type of s.
func jsType(s *Schema) string {
	if name, ok := strings.CutPrefix(s.Ref, "#/components/schemas/"); ok {
		return name
	}
	if s.AnyOf != nil {
		types := make([]string, len(s.AnyOf))
		for i, branch := range s.AnyOf {
			types[i] = jsType(branch)
		}
		return strings.Join(types, "|")
	}

	var types []string
	switch t := s.Type.(type) {
	case nil:
		return "*"
	case string:
		types = []string{t}
	case []string:
		types = t
	}
	var js []string
	for _, t := range types {
		switch t {
		case "null":
			js = append(js, "null")
		case "string":
			if s.Enum == nil {
				js = append(js, "string")
			}
			for _, value := range s.Enum {
				js = append(js, strconv.Quote(value))
			}
		case "integer", "number":
			js = append(js, "number")
		case "boolean":
			js = append(js, "boolean")
		case "array":
			js = append(js, "Array<"+jsType(s.Items)+">")
		case "object":
			js = append(js, jsObject(s))
		default:
			panic(fmt.Sprintf("openapi: no JSDoc type for %q", t))
		}
	}
	return strings.Join(js, "|")
}

// jsObject gives the JSDoc type of an object: a map, an object type with its
// properties, or any object.
func jsObject(s *Schema) string {
	switch {
	case s.AdditionalProperties != nil:
		return "{[key: string]: " + jsType(s.AdditionalProperties) + "}"
	case len(s.Properties) > 0:
		var fields []string
		for _, p := range s.Properties {
			name := p.Name
			if !identifier.MatchString(name) {
				name = strconv.Quote(name)
			}
			if !slices.Contains(s.Required, p.Name) {
				name += "?"
			}
			fields = append(fields, name+": "+jsType(p.Schema))
		}
		return "{" + strings.Join(fields, ", ") + "}"
	}
	return "object"
}
