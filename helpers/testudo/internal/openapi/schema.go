package openapi

import (
	"cmp"
	"encoding"
	"encoding/json"
	"fmt"
	"path"
	"reflect"
	"slices"
	"strings"
)

var (
	rawMessageType    = reflect.TypeFor[json.RawMessage]()
	marshalerType     = reflect.TypeFor[json.Marshaler]()
	textMarshalerType = reflect.TypeFor[encoding.TextMarshaler]()
)

// Generator makes JSON Schemas of Go types as encoding/json marshals them. A
// named struct type becomes a component, which the schemas refer to with $ref,
// so a type that contains itself, such as a person with roles to other
// persons, has a schema too.
type Generator struct {
	// Schemas are the components made so far, by name.
	Schemas map[string]*Schema

	prefixes        map[string]string
	names           map[reflect.Type]string
	types           map[string]reflect.Type
	descriptions    map[reflect.Type]string
	implementations map[reflect.Type][]reflect.Type
}

// NewGenerator makes a Generator without components.
func NewGenerator() *Generator {
	return &Generator{
		Schemas:         map[string]*Schema{},
		prefixes:        map[string]string{},
		names:           map[reflect.Type]string{},
		types:           map[string]reflect.Type{},
		descriptions:    map[reflect.Type]string{},
		implementations: map[reflect.Type][]reflect.Type{},
	}
}

// Name gives the struct type t the component name name, instead of the
// prefix of its package and its type name. Call it before t's schema is made.
func (g *Generator) Name(t reflect.Type, name string) {
	g.setName(t, name)
}

// Prefix puts prefix in front of the component names of the types in the
// package pkg, the last element of its import path, e.g. "" for parties. The
// prefix is otherwise the package name with a capital letter, e.g. Freg for
// freg.Foedsel, so the names are identifiers in any language, and do not
// clash across packages. The type name gets a capital letter too.
func (g *Generator) Prefix(pkg, prefix string) {
	g.prefixes[pkg] = prefix
}

// Describe gives the component of the struct type t a description.
func (g *Generator) Describe(t reflect.Type, description string) {
	g.descriptions[t] = description
}

// Implement says which types a value of the interface type iface holds, so a
// field of iface is any of them. It is anyOf rather than oneOf, since structs
// whose fields are all optional, such as a person and an organization, can
// match more than one. An interface without them allows any value.
func (g *Generator) Implement(iface reflect.Type, types ...reflect.Type) {
	g.implementations[iface] = types
}

// Schema gives the schema of a value of type t.
func (g *Generator) Schema(t reflect.Type) *Schema {
	if t == rawMessageType {
		// Any JSON value, as written.
		return &Schema{}
	}
	if t.Kind() == reflect.Pointer {
		return g.Schema(t.Elem())
	}
	if t.Implements(marshalerType) || reflect.PointerTo(t).Implements(marshalerType) {
		panic(fmt.Sprintf("openapi: %s marshals itself, so its schema is not known", t))
	}
	if t.Implements(textMarshalerType) || reflect.PointerTo(t).Implements(textMarshalerType) {
		return &Schema{Type: "string"}
	}

	switch t.Kind() {
	case reflect.String:
		return &Schema{Type: "string"}
	case reflect.Bool:
		return &Schema{Type: "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return &Schema{Type: "integer"}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		zero := 0
		return &Schema{Type: "integer", Minimum: &zero}
	case reflect.Float32, reflect.Float64:
		return &Schema{Type: "number"}
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 {
			// encoding/json writes bytes as a base64 string.
			return &Schema{Type: "string"}
		}
		return &Schema{Type: "array", Items: g.Schema(t.Elem())}
	case reflect.Map:
		return &Schema{Type: "object", AdditionalProperties: g.Schema(t.Elem())}
	case reflect.Interface:
		types := g.implementations[t]
		if len(types) == 0 {
			return &Schema{}
		}
		s := &Schema{}
		for _, impl := range types {
			s.AnyOf = append(s.AnyOf, g.Schema(impl))
		}
		return s
	case reflect.Struct:
		if t.Name() == "" {
			return g.object(t)
		}
		return g.component(t)
	}
	panic(fmt.Sprintf("openapi: no schema for %s", t))
}

// component makes the component of the named struct type t the first time,
// and refers to it.
func (g *Generator) component(t reflect.Type) *Schema {
	name, ok := g.names[t]
	if !ok {
		pkg := path.Base(t.PkgPath())
		prefix, ok := g.prefixes[pkg]
		if !ok {
			prefix = capitalize(pkg)
		}
		name = prefix + capitalize(t.Name())
		g.setName(t, name)
	}
	if _, ok := g.Schemas[name]; !ok {
		// Taken before the fields are made, so a field of the same type
		// refers to it rather than making it again.
		g.Schemas[name] = nil
		s := g.object(t)
		s.Description = g.descriptions[t]
		g.Schemas[name] = s
	}
	return Ref(name)
}

// capitalize gives s with a capital first letter, as an exported name has.
func capitalize(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
}

// setName names the component of t, and fails when another type has the name.
func (g *Generator) setName(t reflect.Type, name string) {
	if other, ok := g.types[name]; ok && other != t {
		panic(fmt.Sprintf("openapi: %s and %s are both named %s", other, t, name))
	}
	g.names[t] = name
	g.types[name] = t
}

// object gives the schema of the struct type t: its JSON fields, with those
// that are always written as required, and those that can be null as such.
func (g *Generator) object(t reflect.Type) *Schema {
	s := &Schema{Type: "object", Properties: Properties{}}
	for _, f := range jsonFields(t) {
		schema := g.Schema(f.typ)
		if f.canBeNull() {
			schema = nullable(schema)
		}
		s.Properties = append(s.Properties, Property{Name: f.name, Schema: schema})
		if !f.omit && !f.viaPointer {
			s.Required = append(s.Required, f.name)
		}
	}
	return s
}

// nullable lets s be null too.
func nullable(s *Schema) *Schema {
	switch {
	case s.Ref != "":
		return &Schema{AnyOf: []*Schema{s, {Type: "null"}}}
	case s.AnyOf != nil:
		n := *s
		n.AnyOf = append(slices.Clone(s.AnyOf), &Schema{Type: "null"})
		return &n
	case s.Type == nil:
		// Any value, null included.
		return s
	}
	n := *s
	n.Type = []string{s.Type.(string), "null"}
	return &n
}

// field is a field that encoding/json writes.
type field struct {
	name  string
	index []int
	typ   reflect.Type
	// tagged is whether the name is from the json tag.
	tagged bool
	// omit is whether the field is left out when empty or zero, with
	// omitempty or omitzero.
	omit bool
	// viaPointer is whether the field is in a struct embedded as a pointer,
	// whose fields are left out when the pointer is nil.
	viaPointer bool
}

// canBeNull is whether encoding/json writes null for the field: a nil
// pointer, slice, map or interface that is not left out.
func (f field) canBeNull() bool {
	if f.omit {
		return false
	}
	switch f.typ.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
		return true
	}
	return false
}

// jsonFields gives the fields encoding/json writes for the struct type t, in
// its order, by its rules: the fields of an embedded struct without a name
// in its tag are the struct's own, unless a field with the same name is
// embedded less deep; at the same depth, a field named in its tag wins, and
// two fields that are both named or both not are left out.
func jsonFields(t reflect.Type) []field {
	type level struct {
		typ        reflect.Type
		index      []int
		viaPointer bool
	}

	var fields []field
	visited := map[reflect.Type]bool{}
	next := []level{{typ: t}}
	for len(next) > 0 {
		current := next
		next = nil
		for _, l := range current {
			if visited[l.typ] {
				continue
			}
			visited[l.typ] = true

			for i := range l.typ.NumField() {
				sf := l.typ.Field(i)
				if sf.Anonymous {
					ft := sf.Type
					if ft.Kind() == reflect.Pointer {
						ft = ft.Elem()
					}
					if !sf.IsExported() && ft.Kind() != reflect.Struct {
						continue
					}
				} else if !sf.IsExported() {
					continue
				}

				tag := sf.Tag.Get("json")
				if tag == "-" {
					continue
				}
				name, options, _ := strings.Cut(tag, ",")
				index := append(slices.Clone(l.index), i)

				ft := sf.Type
				pointer := false
				if ft.Name() == "" && ft.Kind() == reflect.Pointer {
					ft = ft.Elem()
					pointer = true
				}
				if name == "" && sf.Anonymous && ft.Kind() == reflect.Struct {
					next = append(next, level{typ: ft, index: index, viaPointer: l.viaPointer || pointer})
					continue
				}

				omit := false
				for option := range strings.SplitSeq(options, ",") {
					if option == "omitempty" || option == "omitzero" {
						omit = true
					}
				}
				fields = append(fields, field{
					name:       cmp.Or(name, sf.Name),
					index:      index,
					typ:        sf.Type,
					tagged:     name != "",
					omit:       omit,
					viaPointer: l.viaPointer,
				})
			}
		}
	}

	// The dominant field of each name: the least deep, then the tagged one.
	slices.SortStableFunc(fields, func(a, b field) int {
		return cmp.Or(
			strings.Compare(a.name, b.name),
			cmp.Compare(len(a.index), len(b.index)),
			compareTagged(a, b),
			slices.Compare(a.index, b.index),
		)
	})
	var dominant []field
	for i := 0; i < len(fields); {
		j := i + 1
		for j < len(fields) && fields[j].name == fields[i].name {
			j++
		}
		group := fields[i:j]
		if len(group) == 1 || len(group[0].index) < len(group[1].index) || group[0].tagged != group[1].tagged {
			dominant = append(dominant, group[0])
		}
		i = j
	}

	// In the order of the struct, which is the order encoding/json writes.
	slices.SortFunc(dominant, func(a, b field) int { return slices.Compare(a.index, b.index) })
	return dominant
}

// compareTagged puts a tagged field before one that is not.
func compareTagged(a, b field) int {
	switch {
	case a.tagged && !b.tagged:
		return -1
	case !a.tagged && b.tagged:
		return 1
	}
	return 0
}
