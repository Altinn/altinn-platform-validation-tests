package serve

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/config"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/openapi"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
)

// The tags that group the operations in the OpenAPI document. A K6 client
// follows them, one client per tag.
const (
	tagFind    = "Find"
	tagOptions = "Options"
	tagMetrics = "Metrics"
	tagOpenAPI = "OpenAPI"
)

// endpoint is a GET endpoint of the API. The router, the check for unknown
// query parameters and the OpenAPI document all read it, so they cannot
// disagree.
type endpoint struct {
	path        string
	operationID string
	tag         string
	summary     string
	description string
	parameters  []parameter
	// handler gives the handler of the endpoint on s.
	handler func(s *server) http.Handler
	// responses gives the responses, besides the errors of a find endpoint,
	// with the schemas of Go types made by g.
	responses func(g *openapi.Generator) map[string]*openapi.Response
	// find is whether the endpoint runs a find command, which can fail with
	// the errors in findErrors.
	find bool
}

// parameter is a query parameter of an endpoint: a flag of the find command,
// with the same name and values.
type parameter struct {
	name        string
	description string
	schema      *openapi.Schema
}

// endpoints are the endpoints of the API.
func endpoints() []endpoint {
	return []endpoint{
		{
			path:        "/find/persons",
			operationID: "FindPersons",
			tag:         tagFind,
			summary:     "Find test persons",
			description: "Same as testudo find persons: persons in Folkeregisteret in Tenor who exist in Register in the environment, or with verge the verges with roles from the same person.",
			parameters:  personsParameters,
			handler:     func(s *server) http.Handler { return http.HandlerFunc(s.findPersons) },
			responses:   findResponses(reflect.TypeFor[parties.Person](), "The persons, one per row in CSV."),
			find:        true,
		},
		{
			path:        "/find/organizations",
			operationID: "FindOrganizations",
			tag:         tagFind,
			summary:     "Find test organizations",
			description: "Same as testudo find organizations: organizations in Enhetsregisteret in Tenor that exist in Register in the environment, with the leader or the person with the roles in role, or with rolleinnehaver the enhet the role is registered in.",
			parameters:  organizationsParameters,
			handler:     func(s *server) http.Handler { return http.HandlerFunc(s.findOrganizations) },
			responses:   findResponses(reflect.TypeFor[parties.Organization](), "The organizations, one per row in CSV."),
			find:        true,
		},
		{
			path:        "/find/roles",
			operationID: "FindRoles",
			tag:         tagFind,
			summary:     "Find the roles in organizations",
			description: "Same as testudo find roles: the roles in Enhetsregisteret of the organizations, with the holder of each role in Register.",
			parameters:  rolesParameters,
			handler:     func(s *server) http.Handler { return http.HandlerFunc(s.findRoles) },
			responses:   findResponses(reflect.TypeFor[parties.Organization](), "The organizations with their roles; in CSV one row per role, whose columns are paths in an organization with only that role."),
			find:        true,
		},
		{
			path:        "/options",
			operationID: "GetOptions",
			tag:         tagOptions,
			summary:     "The choices of the web page",
			description: "The environments, the columns of each find endpoint with the source of each, and the values the query parameters take, which the web page builds its form from.",
			handler:     func(s *server) http.Handler { return http.HandlerFunc(s.options) },
			responses: func(g *openapi.Generator) map[string]*openapi.Response {
				return map[string]*openapi.Response{"200": jsonResponse("The choices.", g.Schema(reflect.TypeFor[formOptions]()))}
			},
		},
		{
			path:        "/metrics",
			operationID: "GetMetrics",
			tag:         tagMetrics,
			summary:     "Metrics for Prometheus",
			description: "The metrics of testudo serve, such as testudo_http_requests_total, in the Prometheus text format.",
			handler:     func(s *server) http.Handler { return s.metrics.handler() },
			responses: func(g *openapi.Generator) map[string]*openapi.Response {
				return map[string]*openapi.Response{"200": textResponse("The metrics.", "text/plain")}
			},
		},
		{
			path:        "/openapi.json",
			operationID: "GetOpenAPI",
			tag:         tagOpenAPI,
			summary:     "This document",
			description: "The OpenAPI document of testudo serve, made from its code.",
			handler:     func(s *server) http.Handler { return http.HandlerFunc(s.openAPI) },
			responses: func(g *openapi.Generator) map[string]*openapi.Response {
				return map[string]*openapi.Response{"200": jsonResponse("The OpenAPI document.", &openapi.Schema{Type: "object"})}
			},
		},
	}
}

// The query parameters of each find endpoint, in the order of the flags.
var (
	personsParameters = []parameter{
		countQuery("persons", 1),
		stringQuery("kql", "Custom KQL for Folkeregisteret in Tenor (default: personstatus bosatt, 18 or older). Not with personstatus or verge."),
		stringQuery("personstatus", "personstatus in Folkeregisteret: bosatt, or doed for persons who are dead in Folkeregisteret and Register (default: bosatt). Not with kql or verge.", tenor.PersonstatusBosatt, tenor.PersonstatusDoed),
		listQuery("verge", "Find verges with these roles from the same person (source cra in Register), with the person in externalRoles.from.", names(parties.VergeRoles, func(r parties.VergeRole) string { return r.Name })...),
		boolQuery("name", "Add the name (displayName in Register) next to the fødselsnummer, with format=text."),
		jsonQuery("each person's document in Folkeregisterperson from Tenor, with the party in Register under party"),
		envQuery,
		formatQuery,
		columnsQuery(finder.PersonColumns, finder.DefaultPersonColumns, "externalRoles[nav-pensjon].from.party.personIdentifier"),
	}
	organizationsParameters = []parameter{
		countQuery("organizations", 10),
		listQuery("unit-type", "Unit types (default: "+parties.DefaultUnitType+", or with role every unit type that has the roles).", parties.UnitTypes...),
		{
			name:        "min-subunits",
			description: "Only organizations, or hovedenheter with subunits, with at least this many underenheter.",
			schema:      &openapi.Schema{Type: "integer", Minimum: intPointer(0), Default: 0},
		},
		boolQuery("subunits", "Find underenheter (BEDR and AAFY) of organizations with the unit types in unit-type."),
		listQuery("organisasjonsnummer", "Organization numbers to find."),
		stringQuery("rolleinnehaver", "Find organizations that hold this role in another enhet, with the enhet in externalRoles.from.", names(parties.OrganizationRoles, func(r parties.OrganizationRole) string { return r.Name })...),
		listQuery("role", "Roles one person has in the organization (default: the leader), with the person in externalRoles.to.", names(parties.PersonRoles, func(r parties.PersonRole) string { return r.Name })...),
		boolQuery("exact-roles", "The person has exactly the roles in role, and no others in the organization."),
		jsonQuery("each organization's document in Enhetsregisteret from Tenor, with the party in Register under party"),
		envQuery,
		formatQuery,
		columnsQuery(finder.OrganizationColumns, finder.DefaultOrganizationColumns, "externalRoles[daglig-leder].to.party.personIdentifier"),
	}
	rolesParameters = []parameter{
		listQuery("organisasjonsnummer", "Organization numbers whose roles are found."),
		jsonQuery("each organization's document in Enhetsregisteret, with the holder of each role in its person or virksomhet"),
		envQuery,
		formatQuery,
		columnsQuery(finder.RoleColumns, finder.DefaultRoleColumns, ""),
	}
)

// The query parameters every find endpoint has.
var (
	envQuery = stringQuery("env", "Environment: the section of the config file testudo serve reads, and the Register it asks (default: "+config.DefaultEnv+").", config.Environments...)
	// The API answers CSV unless told otherwise, where the command prints text.
	formatQuery = stringQuery("format", "The format of the response: csv, json, or text as the command prints it (default: csv, or json with json).", output.FormatCSV, output.FormatJSON, output.FormatText)
)

// countQuery is count, the number of results, at most parties.MaxCount.
func countQuery(what string, def int) parameter {
	return parameter{
		name:        "count",
		description: "Number of " + what + " to find.",
		schema:      &openapi.Schema{Type: "integer", Minimum: intPointer(1), Maximum: intPointer(parties.MaxCount), Default: def},
	}
}

// jsonQuery is json, the same as format=json.
func jsonQuery(what string) parameter {
	return boolQuery("json", "Answer with JSON, the same as format=json: "+what+".")
}

// columnsQuery is columns, the CSV columns, which are paths in the JSON.
// selected is a column that picks one of the externalRoles, or empty when
// the JSON has none.
func columnsQuery(columns, defaultColumns []string, selected string) parameter {
	description := "Comma-separated columns with format=csv (default: " + strings.Join(defaultColumns, ",") + "). " +
		"A column is the path to its value in the JSON, e.g. " + columns[len(columns)-1] + ". GET /options lists the columns."
	if selected != "" {
		description += " One of the externalRoles is picked with its role identifier or its index in brackets, e.g. " + selected + "."
	}
	return parameter{name: "columns", description: description, schema: &openapi.Schema{Type: "string"}}
}

// stringQuery is a parameter with one value, one of values when given.
func stringQuery(name, description string, values ...string) parameter {
	return parameter{name: name, description: description, schema: &openapi.Schema{Type: "string", Enum: values}}
}

// listQuery is a parameter with several values, each one of values when
// given, which listParameter reads.
func listQuery(name, description string, values ...string) parameter {
	return parameter{
		name:        name,
		description: description + " Comma-separated, repeated, or both.",
		schema:      &openapi.Schema{Type: "array", Items: &openapi.Schema{Type: "string", Enum: values}},
	}
}

// boolQuery is a parameter that is true or false, which boolParameter reads.
func boolQuery(name, description string) parameter {
	return parameter{
		name:        name,
		description: description + " Without a value, as in ?" + name + ", it is true.",
		schema:      &openapi.Schema{Type: "boolean", Default: false},
	}
}

// names gives the name of each item.
func names[T any](items []T, name func(T) string) []string {
	list := make([]string, len(items))
	for i, item := range items {
		list[i] = name(item)
	}
	return list
}

func intPointer(n int) *int {
	return &n
}

// errorBody is the body of an error response.
type errorBody struct {
	Error string `json:"error"`
}

// findErrors are the errors writeError gives, by status.
var findErrors = map[string]string{
	"400": "A query parameter is unknown, or has a value it cannot have.",
	"404": "Nothing was found.",
	"500": "testudo serve failed.",
	"502": "Tenor or Register failed, or answered with what testudo serve did not expect.",
}

// findResponses are the responses of a find endpoint, whose JSON is a list of
// item.
func findResponses(item reflect.Type, description string) func(g *openapi.Generator) map[string]*openapi.Response {
	return func(g *openapi.Generator) map[string]*openapi.Response {
		text := &openapi.Schema{Type: "string"}
		return map[string]*openapi.Response{
			"200": {
				Description: description,
				Content: map[string]*openapi.MediaType{
					"text/csv":         {Schema: text},
					"application/json": {Schema: &openapi.Schema{Type: "array", Items: g.Schema(item)}},
					"text/plain":       {Schema: text},
				},
			},
		}
	}
}

// jsonResponse is a response with a JSON body.
func jsonResponse(description string, schema *openapi.Schema) *openapi.Response {
	return &openapi.Response{
		Description: description,
		Content:     map[string]*openapi.MediaType{"application/json": {Schema: schema}},
	}
}

// textResponse is a response with a text body.
func textResponse(description, contentType string) *openapi.Response {
	return &openapi.Response{
		Description: description,
		Content:     map[string]*openapi.MediaType{contentType: {Schema: &openapi.Schema{Type: "string"}}},
	}
}

// clusterServer is testudo serve in the k6 cluster, which the K6 tests use. It
// is the server of the copy of the document in openapi.json.
var clusterServer = openapi.Server{
	URL:         "http://testudo.testudo.svc.cluster.local",
	Description: "testudo serve in the k6 cluster (infra/k8s/testudo), which the K6 tests use. It is only reachable inside the cluster.",
}

// openAPIDocument makes the OpenAPI document of the API, served at servers.
func openAPIDocument(servers []openapi.Server) *openapi.Document {
	g := openapi.NewGenerator()
	// testudo's own types without a prefix: Person, Organization and so on,
	// and the others after where they are from: FregFoedsel, RegisterPerson.
	g.Prefix("parties", "")
	g.Implement(reflect.TypeFor[parties.Entity](), reflect.TypeFor[*parties.Person](), reflect.TypeFor[*parties.Organization]())
	g.Name(reflect.TypeFor[formOptions](), "Options")
	g.Name(reflect.TypeFor[personOptions](), "PersonOptions")
	g.Name(reflect.TypeFor[organizationOptions](), "OrganizationOptions")
	g.Name(reflect.TypeFor[commandOptions](), "CommandOptions")
	g.Name(reflect.TypeFor[errorBody](), "Error")
	g.Describe(reflect.TypeFor[parties.Person](), "A person: the document in Folkeregisteret from Tenor, under Tenor's names; the party in Register under party; and with verge the roles from another person in externalRoles, as Register has them.")
	g.Describe(reflect.TypeFor[parties.Organization](), "An organization: the document in Enhetsregisteret from Tenor, under Tenor's names; the party in Register under party; and the roles testudo found it by in externalRoles, as Register has them.")
	g.Describe(reflect.TypeFor[parties.ExternalRoleAssignment](), "A role from one party to another, as Register has it. It is on one of the two parties, and has the other: in to when the role is from the party it is on, and in from when it is to it.")
	g.Describe(reflect.TypeFor[register.Person](), "The person in Register.")
	g.Describe(reflect.TypeFor[register.Organization](), "The organization in Register.")
	g.Describe(reflect.TypeFor[formOptions](), "The choices of the web page: the environments, and for each find endpoint its columns and the values of its query parameters.")
	g.Describe(reflect.TypeFor[errorBody](), "What went wrong.")

	doc := &openapi.Document{
		OpenAPI: openapi.Version,
		Info: openapi.Info{
			Title: "testudo serve",
			Description: "Test persons and organizations that exist both in Tenor and in Altinn Register, for the tests in altinn-platform-validation-tests. " +
				"The find endpoints are the find commands of testudo, with their flags as query parameters with the same names and values. " +
				"The document is made from the code of testudo serve, which serves it at GET /openapi.json.",
			Version: "1",
		},
		Tags: []openapi.Tag{
			{Name: tagFind, Description: "Test data from Tenor and Register."},
			{Name: tagOptions, Description: "The choices of the web page."},
			{Name: tagMetrics, Description: "Metrics for Prometheus."},
			{Name: tagOpenAPI, Description: "This document."},
		},
		Servers: servers,
		Paths:   map[string]*openapi.PathItem{},
	}

	errorSchema := g.Schema(reflect.TypeFor[errorBody]())
	for _, e := range endpoints() {
		op := &openapi.Operation{
			Tags:        []string{e.tag},
			Summary:     e.summary,
			Description: e.description,
			OperationID: e.operationID,
			Responses:   e.responses(g),
		}
		for _, p := range e.parameters {
			op.Parameters = append(op.Parameters, openapi.Parameter{Name: p.name, In: "query", Description: p.description, Schema: p.schema})
		}
		if e.find {
			for status, description := range findErrors {
				op.Responses[status] = jsonResponse(description, errorSchema)
			}
		}
		doc.Paths[e.path] = &openapi.PathItem{Get: op}
	}
	doc.Components.Schemas = g.Schemas
	return doc
}

// openAPI is GET /openapi.json: the OpenAPI document of the API. Its server is
// where it was fetched from: the path prefix, such as /api, which a client
// reads as relative to the document, or without one the document's own host.
func (s *server) openAPI(w http.ResponseWriter, r *http.Request) {
	var servers []openapi.Server
	if s.pathPrefix != "" {
		servers = []openapi.Server{{URL: s.pathPrefix}}
	}
	body, err := openAPIDocument(servers).Marshal()
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
