package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// identifier is a name a JSDoc @property can have.
var identifier = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// nonIdentifier is what splits a name into the words of a typedef name.
var nonIdentifier = regexp.MustCompile(`[^A-Za-z0-9_$]+`)

const (
	schemaRef    = "#/components/schemas/"
	parameterRef = "#/components/parameters/"
	bodyRef      = "#/components/requestBodies/"
)

// generator writes the JSDoc typedefs of one document.
type generator struct {
	doc *Document
	// names are the typedef names of the components.
	names map[string]string
	b     strings.Builder
	// typedefs are the typedefs written, which are exported; helpers are
	// those that only make up others, such as OrganizationProperties.
	typedefs []string
	helpers  []string
	warnings []string
}

// JSDoc writes the document as JSDoc typedefs for a K6 client:
//
//   - one for each component schema, named after it, with the words of a
//     dotted name joined: AccessPackageDto.Check is AccessPackageDtoCheck;
//   - one for the query parameters of each operation that has any, named
//     after the operation with Query;
//   - one for each request body that is not a component, named after the
//     operation with Body.
//
// An operation is named after its operationId, or, when it has none, after
// its method and path: GET /broker/api/v1/filetransfer is GetFileTransfer.
// Each typedef is also exported as a constant, as the .types.js files of the
// K6 clients do, so a client can import it; the typedefs that only make up
// another, named with Properties, are not. header is written first, as //
// comments. The warnings say what the document leaves the names to guess.
func JSDoc(doc *Document, header string) ([]byte, []string, error) {
	g := &generator{doc: doc, names: map[string]string{}}
	components := map[string]string{}
	for _, component := range slices.Sorted(maps.Keys(doc.Components.Schemas)) {
		name := typeName(component)
		if other, ok := components[name]; ok {
			return nil, nil, fmt.Errorf("components %s and %s would both be typedef %s", other, component, name)
		}
		components[name] = component
		g.names[component] = name
	}

	for line := range strings.SplitSeq(strings.TrimSpace(header), "\n") {
		g.b.WriteString(strings.TrimRight("// "+line, " ") + "\n")
	}

	if err := g.operations(); err != nil {
		return nil, nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(components)) {
		g.component(name, doc.Components.Schemas[components[name]])
	}

	seen := map[string]bool{}
	for _, name := range append(slices.Clone(g.typedefs), g.helpers...) {
		if seen[name] {
			return nil, nil, fmt.Errorf("typedef %s is written twice", name)
		}
		seen[name] = true
	}
	g.b.WriteString("\n")
	for _, name := range slices.Sorted(slices.Values(g.typedefs)) {
		fmt.Fprintf(&g.b, "export const %s = undefined;\n", name)
	}
	return []byte(g.b.String()), g.warnings, nil
}

// operation is an operation with its method, path and parameters, the path's
// included.
type operation struct {
	method, path string
	op           *Operation
	query        []*Parameter
	body         *Schema
	contentType  string
}

// operations writes the typedefs of the query parameters and inline request
// bodies of the operations.
func (g *generator) operations() error {
	prefix := commonPrefix(slices.Collect(maps.Keys(g.doc.Paths)))
	var list []operation
	for _, path := range slices.Sorted(maps.Keys(g.doc.Paths)) {
		item := g.doc.Paths[path]
		for _, m := range item.Operations() {
			o := operation{method: m.Method, path: path, op: m.Operation}
			byName := map[string]*Parameter{}
			var order []string
			for _, p := range append(slices.Clone(item.Parameters), m.Operation.Parameters...) {
				p = g.parameter(p)
				if p == nil || p.In != "query" {
					continue
				}
				if _, ok := byName[p.Name]; !ok {
					order = append(order, p.Name)
				}
				byName[p.Name] = p
			}
			for _, name := range order {
				o.query = append(o.query, byName[name])
			}
			o.contentType, o.body = g.inlineBody(m.Operation.RequestBody)
			if len(o.query) > 0 || o.body != nil {
				list = append(list, o)
			}
		}
	}

	// Name the operations from their paths, and from all of their paths
	// where two would have the same name.
	short := map[string]int{}
	for _, o := range list {
		short[g.operationName(o, prefix, false)]++
	}
	for _, o := range list {
		name := g.operationName(o, prefix, false)
		if short[name] > 1 {
			name = g.operationName(o, prefix, true)
		}
		if o.op.OperationID == "" {
			g.warnings = append(g.warnings, fmt.Sprintf("%s %s has no operationId: its types are named %s from the path", o.method, o.path, name))
		}
		where := o.method + " " + o.path
		if o.op.OperationID != "" {
			where = o.op.OperationID + ", " + where
		}
		if len(o.query) > 0 {
			var properties []property
			for _, p := range o.query {
				properties = append(properties, property{name: p.Name, schema: p.Schema, description: p.Description, required: p.Required, deprecated: p.Deprecated})
			}
			g.writeObject(name+"Query", "The query parameters of "+where+".", false, properties, nil)
		}
		if o.body != nil {
			properties, extras := g.objectParts(o.body)
			g.writeObject(name+"Body", "The "+o.contentType+" body of "+where+".", false, properties, extras)
		}
	}
	return nil
}

// parameter resolves a $ref to a parameter in the components.
func (g *generator) parameter(p *Parameter) *Parameter {
	if p.Ref == "" {
		return p
	}
	name, ok := strings.CutPrefix(p.Ref, parameterRef)
	if resolved := g.doc.Components.Parameters[name]; ok && resolved != nil {
		return resolved
	}
	g.warnings = append(g.warnings, "cannot resolve parameter "+p.Ref)
	return nil
}

// inlineBody gives the schema of a request body that is an object of its
// own rather than a component, which a client then has no typedef for, and
// its content type. JSON is preferred to other content types.
func (g *generator) inlineBody(body *RequestBody) (string, *Schema) {
	if body == nil {
		return "", nil
	}
	if name, ok := strings.CutPrefix(body.Ref, bodyRef); ok {
		body = g.doc.Components.RequestBodies[name]
		if body == nil {
			return "", nil
		}
	}
	types := slices.SortedFunc(maps.Keys(body.Content), func(a, b string) int {
		return strings.Compare(contentRank(a)+a, contentRank(b)+b)
	})
	if len(types) == 0 {
		return "", nil
	}
	s := body.Content[types[0]].Schema
	if s == nil || s.Ref != "" || s.Properties.Len() == 0 {
		return "", nil
	}
	return types[0], s
}

// contentRank sorts JSON first, then forms, then the rest.
func contentRank(contentType string) string {
	switch {
	case contentType == "application/json":
		return "0"
	case strings.HasSuffix(contentType, "+json"):
		return "1"
	case contentType == "multipart/form-data":
		return "2"
	}
	return "3"
}

// operationName names an operation after its operationId, or after its
// method and the path after prefix. A path segment that is a tag of the
// operation, but for case and punctuation, is written as the tag is, so
// filetransfer under the tag FileTransfer is FileTransfer. With whole, the
// name has all of the path, the version too, and its parameters as By and
// their names, for operations whose short names are the same.
func (g *generator) operationName(o operation, prefix int, whole bool) string {
	if o.op.OperationID != "" {
		return typeName(o.op.OperationID)
	}
	name := pascal(strings.ToLower(o.method))
	segments := pathWords(o.path)[prefix:]
	if whole {
		segments = strings.Split(strings.Trim(o.path, "/"), "/")
	}
	for _, segment := range segments {
		if parameter, ok := strings.CutPrefix(segment, "{"); ok {
			if whole {
				name += "By" + pascal(strings.TrimSuffix(parameter, "}"))
			}
			continue
		}
		word := typeName(segment)
		for _, tag := range o.op.Tags {
			if strings.EqualFold(typeName(tag), word) {
				word = typeName(tag)
			}
		}
		name += word
	}
	return name
}

// version is a path segment that is an API version, such as v1.
var version = regexp.MustCompile(`^v[0-9]+$`)

// pathWords gives the segments of a path that name an operation: those after
// the version, such as filetransfer in /broker/api/v1/filetransfer.
func pathWords(path string) []string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	for i, s := range segments {
		if i < 4 && version.MatchString(s) && i < len(segments)-1 {
			return segments[i+1:]
		}
	}
	return segments
}

// commonPrefix gives the number of leading words that the paths of all
// operations share, such as enduser in /enduser/connections, but never all
// words of a path.
func commonPrefix(paths []string) int {
	if len(paths) < 2 {
		return 0
	}
	split := make([][]string, len(paths))
	shortest := -1
	for i, p := range paths {
		split[i] = pathWords(p)
		if shortest < 0 || len(split[i]) < shortest {
			shortest = len(split[i])
		}
	}
	n := 0
	for n < shortest-1 {
		for _, s := range split {
			if s[n] != split[0][n] || strings.HasPrefix(s[n], "{") {
				return n
			}
		}
		n++
	}
	return n
}

// component writes the typedef of a component schema.
func (g *generator) component(name string, s *Schema) {
	description := firstOf(s.Description, s.Title)
	if s.Properties.Len() == 0 {
		g.typedefs = append(g.typedefs, name)
		g.b.WriteString("\n/**\n")
		writeDescription(&g.b, description)
		if s.Deprecated {
			g.b.WriteString(" * @deprecated\n")
		}
		fmt.Fprintf(&g.b, " * @typedef {%s} %s\n */\n", g.jsType(s), name)
		return
	}
	properties, extras := g.objectParts(s)
	g.writeObject(name, description, s.Deprecated, properties, extras)
}

// objectParts gives the properties of an object schema, and the types the
// object is also: those of allOf, the union of oneOf and anyOf, and a map
// of any value when other properties are allowed.
func (g *generator) objectParts(s *Schema) ([]property, []string) {
	var properties []property
	for _, name := range s.Properties.Names {
		p := s.Properties.Schemas[name]
		properties = append(properties, property{
			name:        name,
			schema:      p,
			description: p.Description,
			required:    slices.Contains(s.Required, name),
			readOnly:    p.ReadOnly,
			writeOnly:   p.WriteOnly,
			deprecated:  p.Deprecated,
		})
	}
	var extras []string
	for _, member := range s.AllOf {
		extras = append(extras, g.jsType(member))
	}
	if variants := append(slices.Clone(s.OneOf), s.AnyOf...); len(variants) > 0 {
		var types []string
		for _, v := range variants {
			types = append(types, g.jsType(v))
		}
		extras = append(extras, union(types...))
	}
	if len(properties) > 0 && s.AdditionalProperties != nil && s.AdditionalProperties.Allowed {
		if value := g.jsType(s.AdditionalProperties.Schema); value == "*" {
			extras = append(extras, "{[key: string]: *}")
		}
	}
	return properties, extras
}

// property is a property of a typedef.
type property struct {
	name        string
	schema      *Schema
	description string
	required    bool
	readOnly    bool
	writeOnly   bool
	deprecated  bool
}

// note is the description of the property, with what the type cannot say.
func (p property) note() string {
	text := oneLine(p.description)
	for _, flag := range []struct {
		set  bool
		text string
	}{{p.readOnly, "Read-only."}, {p.writeOnly, "Write-only."}, {p.deprecated, "Deprecated."}} {
		if flag.set {
			text = strings.TrimSpace(text + " " + flag.text)
		}
	}
	return text
}

// writeObject writes an object typedef. A property whose name is not an
// identifier, such as Metadata.FileName, cannot be a @property; nor can an
// object typedef say that it is also other types. So the typedef is then
// the intersection of those, with the other properties under name with
// Properties.
func (g *generator) writeObject(name, description string, deprecated bool, properties []property, extras []string) {
	var named, quoted []property
	for _, p := range properties {
		if identifier.MatchString(p.name) {
			named = append(named, p)
		} else {
			quoted = append(quoted, p)
		}
	}

	object := name
	if len(quoted) > 0 || len(extras) > 0 {
		var parts []string
		if len(named) > 0 {
			object = name + "Properties"
			parts = append(parts, object)
		}
		if len(quoted) > 0 {
			var fields []string
			for _, p := range quoted {
				fields = append(fields, field(p.name, p.required, g.jsType(p.schema)))
			}
			parts = append(parts, "{"+strings.Join(fields, ", ")+"}")
		}
		parts = append(parts, extras...)

		// The type cannot describe the quoted properties, so the description
		// does, after the typedef's own.
		var lines []string
		if description != "" {
			lines = append(lines, oneLine(description))
		}
		var items []string
		for _, p := range quoted {
			if note := p.note(); note != "" {
				items = append(items, "- "+p.name+": "+note)
			}
		}
		if len(lines) > 0 && len(items) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, items...)

		g.typedefs = append(g.typedefs, name)
		g.b.WriteString("\n/**\n")
		for _, line := range lines {
			g.b.WriteString(strings.TrimRight(" * "+line, " ") + "\n")
		}
		if len(lines) > 0 {
			g.b.WriteString(" *\n")
		}
		if deprecated {
			g.b.WriteString(" * @deprecated\n")
		}
		fmt.Fprintf(&g.b, " * @typedef {%s} %s\n */\n", intersection(parts...), name)
		if len(named) == 0 {
			return
		}
		if len(quoted) > 0 {
			description = "The properties of " + name + " but " + strings.Join(names(quoted), ", ") + ", whose names a @property cannot have."
		} else {
			description = "The properties of " + name + " itself."
		}
		deprecated = false
		g.helpers = append(g.helpers, object)
	} else {
		g.typedefs = append(g.typedefs, object)
	}

	g.b.WriteString("\n/**\n")
	writeDescription(&g.b, description)
	if deprecated {
		g.b.WriteString(" * @deprecated\n")
	}
	fmt.Fprintf(&g.b, " * @typedef {object} %s\n", object)
	for _, p := range named {
		propertyName := p.name
		if !p.required {
			propertyName = "[" + propertyName + "]"
		}
		line := fmt.Sprintf(" * @property {%s} %s", g.jsType(p.schema), propertyName)
		if note := p.note(); note != "" {
			line += " " + note
		}
		g.b.WriteString(line + "\n")
	}
	g.b.WriteString(" */\n")
}

// names gives the names of the properties.
func names(properties []property) []string {
	list := make([]string, len(properties))
	for i, p := range properties {
		list[i] = p.name
	}
	return list
}

// field is a property of an object type, quoted when it is not an identifier.
func field(name string, required bool, jsType string) string {
	if !identifier.MatchString(name) {
		name = fmt.Sprintf("%q", name)
	}
	if !required {
		name += "?"
	}
	return name + ": " + jsType
}

// writeDescription writes description and the empty line before the tags,
// or nothing when there is none.
func writeDescription(b *strings.Builder, description string) {
	if text := oneLine(description); text != "" {
		b.WriteString(" * " + text + "\n *\n")
	}
}

// oneLine keeps text on its line of the comment, which it cannot end.
func oneLine(text string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(text), " "), "*/", "*\\/")
}

// typeName is the typedef name of a component or an operation: its words,
// split at what cannot be in a name, each with a capital first letter. A word
// that the next one starts with is left out, as the name of a class that
// another is nested in: AccessPackageDto.AccessPackageDtoCheck is
// AccessPackageDtoCheck.
func typeName(name string) string {
	var b strings.Builder
	words := nonIdentifier.Split(name, -1)
	for i, word := range words {
		if i+1 < len(words) && word != "" && strings.HasPrefix(pascal(words[i+1]), pascal(word)) {
			continue
		}
		b.WriteString(pascal(word))
	}
	result := b.String()
	if result == "" || unicode.IsDigit(rune(result[0])) {
		result = "_" + result
	}
	return result
}

// pascal gives word with a capital first letter.
func pascal(word string) string {
	first, size := utf8.DecodeRuneInString(word)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + word[size:]
}

// firstOf gives the first text that is not empty.
func firstOf(texts ...string) string {
	for _, t := range texts {
		if t != "" {
			return t
		}
	}
	return ""
}

// jsType gives the JSDoc type of s, with null when s allows it: by nullable
// in 3.0, or by "null" in its types in 3.1.
func (g *generator) jsType(s *Schema) string {
	if s == nil {
		return "*"
	}
	t := g.baseType(s)
	if t != "*" && (s.Nullable || slices.Contains(s.Type, "null")) {
		t = union(t, "null")
	}
	return t
}

// baseType gives the JSDoc type of s, but for null.
func (g *generator) baseType(s *Schema) string {
	switch {
	case s.Ref != "":
		if component, ok := strings.CutPrefix(s.Ref, schemaRef); ok {
			if name, ok := g.names[component]; ok {
				return name
			}
		}
		g.warnings = append(g.warnings, "cannot resolve "+s.Ref)
		return "*"
	case len(s.AllOf) > 0:
		var types []string
		if s.Properties.Len() > 0 {
			types = append(types, g.inlineObject(s))
		}
		for _, member := range s.AllOf {
			types = append(types, g.jsType(member))
		}
		return intersection(types...)
	case len(s.OneOf)+len(s.AnyOf) > 0:
		var types []string
		for _, v := range append(slices.Clone(s.OneOf), s.AnyOf...) {
			types = append(types, g.jsType(v))
		}
		if s.Properties.Len() > 0 {
			return intersection(g.inlineObject(s), union(types...))
		}
		return union(types...)
	case s.Enum != nil:
		values := make([]string, len(s.Enum))
		for i, value := range s.Enum {
			values[i] = literal(value)
		}
		return union(values...)
	case s.Const != nil:
		return literal(s.Const)
	}

	var types []string
	for _, t := range s.Type {
		if t != "null" {
			types = append(types, t)
		}
	}
	if len(types) == 0 {
		switch {
		case s.Properties.Len() > 0 || s.AdditionalProperties != nil || s.PatternProperties != nil:
			types = []string{"object"}
		case s.Items != nil:
			types = []string{"array"}
		case len(s.Type) > 0:
			// Only null.
			return "null"
		default:
			return "*"
		}
	}
	var result []string
	for _, t := range types {
		switch t {
		case "string":
			if s.Format == "binary" {
				// A file, which a K6 client sends as it gets it.
				result = append(result, "*")
			} else {
				result = append(result, "string")
			}
		case "integer", "number":
			result = append(result, "number")
		case "boolean":
			result = append(result, "boolean")
		case "array":
			result = append(result, "Array<"+g.jsType(s.Items)+">")
		case "object":
			result = append(result, g.inlineObject(s))
		default:
			g.warnings = append(g.warnings, fmt.Sprintf("no JSDoc type for type %q", t))
			result = append(result, "*")
		}
	}
	return union(result...)
}

// inlineObject gives the JSDoc type of an object: an object type with its
// properties, a map, or any object.
func (g *generator) inlineObject(s *Schema) string {
	switch {
	case s.Properties.Len() > 0:
		var fields []string
		for _, name := range s.Properties.Names {
			fields = append(fields, field(name, slices.Contains(s.Required, name), g.jsType(s.Properties.Schemas[name])))
		}
		return "{" + strings.Join(fields, ", ") + "}"
	case s.AdditionalProperties != nil && s.AdditionalProperties.Allowed:
		return "{[key: string]: " + g.jsType(s.AdditionalProperties.Schema) + "}"
	case len(s.PatternProperties) > 0:
		// The keys must match a pattern, which a type cannot say.
		var values []string
		for _, pattern := range slices.Sorted(maps.Keys(s.PatternProperties)) {
			values = append(values, g.jsType(s.PatternProperties[pattern]))
		}
		return "{[key: string]: " + union(values...) + "}"
	}
	return "object"
}

// literal gives a JSON value of an enum as a JavaScript literal.
func literal(value json.RawMessage) string {
	var b bytes.Buffer
	if err := json.Compact(&b, value); err != nil {
		return "*"
	}
	return b.String()
}

// union joins types with |, once each. Any value, *, swallows the rest.
func union(types ...string) string {
	var list []string
	for _, t := range types {
		for _, part := range splitTop(t, '|') {
			if !slices.Contains(list, part) {
				list = append(list, part)
			}
		}
	}
	if slices.Contains(list, "*") {
		return "*"
	}
	return strings.Join(list, "|")
}

// intersection joins types with &, in parentheses where a type is a union.
func intersection(types ...string) string {
	if len(types) == 1 {
		return types[0]
	}
	parts := make([]string, len(types))
	for i, t := range types {
		if len(splitTop(t, '|')) > 1 {
			t = "(" + t + ")"
		}
		parts[i] = t
	}
	return strings.Join(parts, " & ")
}

// splitTop splits a type at separator, outside brackets and strings.
func splitTop(t string, separator byte) []string {
	var parts []string
	depth, start := 0, 0
	inString := false
	for i := 0; i < len(t); i++ {
		c := t[i]
		switch {
		case inString:
			if c == '\\' {
				i++
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
		case c == '<' || c == '{' || c == '(':
			depth++
		case c == '>' || c == '}' || c == ')':
			depth--
		case c == separator && depth == 0:
			parts = append(parts, t[start:i])
			start = i + 1
		}
	}
	return append(parts, t[start:])
}
