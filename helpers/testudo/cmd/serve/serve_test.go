package serve

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

// testServer is a server with Tenor c and Register reg for at23.
func testServer(c *tenor.Client, reg *register.Client) *server {
	return &server{
		tenor:     c,
		registers: map[string]*register.Client{"at23": reg},
		log:       &bytes.Buffer{},
		metrics:   newServeMetrics(),
	}
}

// get sends GET target to s and returns the response.
func get(s *server, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestServeFindPersons(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 2, 1, 1, 3))
	})
	s := testServer(c, registertest.Echo(t))

	// CSV with the default columns is the default.
	rec := get(s, "/find/persons?env=at23&count=2")
	lines := strings.Split(strings.TrimSpace(rec.Body.String()), "\n")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" ||
		len(lines) != 3 || lines[0] != "party.personIdentifier,party.user.userId,party.partyId,party.partyUuid" {
		t.Fatalf("status = %d, content type = %q, body = %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}

	// Without env, at23 is used, the only environment the test server has.
	if rec := get(s, "/find/persons?count=2"); rec.Code != http.StatusOK {
		t.Errorf("no env: status = %d, body = %s", rec.Code, rec.Body)
	}

	rec = get(s, "/find/persons?env=at23&count=2&columns=party.personIdentifier,party.displayName")
	want := "party.personIdentifier,party.displayName\n00000000001,PERSON 00000000001\n00000000002,PERSON 00000000002\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("columns: status = %d, body = %q", rec.Code, rec.Body)
	}

	// format=json and json give JSON, as --format json and --json do.
	for _, target := range []string{"/find/persons?env=at23&count=2&format=json", "/find/persons?env=at23&count=2&json"} {
		rec = get(s, target)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%s: status = %d, content type = %q, body = %s", target, rec.Code, rec.Header().Get("Content-Type"), rec.Body)
		}
		var persons []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &persons); err != nil {
			t.Fatal(err)
		}
		if party, _ := persons[0]["party"].(map[string]any); len(persons) != 2 || party["personIdentifier"] != "00000000001" {
			t.Errorf("%s: json = %s", target, rec.Body)
		}
	}

	// name without a value is true, as the flag is.
	rec = get(s, "/find/persons?env=at23&count=2&format=text&name")
	want = "00000000001\tPERSON 00000000001\n00000000002\tPERSON 00000000002\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("text: status = %d, body = %q", rec.Code, rec.Body)
	}
}

func TestServeFindVerges(t *testing.T) {
	s := testServer(tenortest.VergeClient(t), registertest.Echo(t))

	// One role, or two, comma-separated or as repeated parameters. Verge1 has
	// both from Ward1.
	for _, target := range []string{
		"/find/persons?env=at23&count=1&verge=nav-pensjon&columns=party.personIdentifier,externalRoles.from.party.personIdentifier,externalRoles[nav-pensjon].role.identifier",
		"/find/persons?env=at23&count=1&verge=nav-pensjon,nav-arbeid&columns=party.personIdentifier,externalRoles.from.party.personIdentifier,externalRoles[nav-pensjon].role.identifier",
		"/find/persons?env=at23&count=1&verge=nav-pensjon&verge=nav-arbeid&columns=party.personIdentifier,externalRoles.from.party.personIdentifier,externalRoles[nav-pensjon].role.identifier",
	} {
		rec := get(s, target)
		want := "party.personIdentifier,externalRoles.from.party.personIdentifier,externalRoles[nav-pensjon].role.identifier\n" + tenortest.Verge1 + "," + tenortest.Ward1 + ",nav-pensjon\n"
		if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), want) {
			t.Errorf("%s: status = %d, body = %q", target, rec.Code, rec.Body)
		}
	}
}

func TestServeFindPersonsWithoutRoles(t *testing.T) {
	var kql string
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kql = r.URL.Query().Get("kql")
		w.Write(tenortest.FregResponse(t, 1, 1, 1, 2))
	})
	s := testServer(c, registertest.Echo(t))

	for target, want := range map[string]bool{
		"/find/persons?env=at23&without-roles=true":  true,
		"/find/persons?env=at23&without-roles=false": false,
		"/find/persons?env=at23":                     false,
	} {
		rec := get(s, target)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, body = %s", target, rec.Code, rec.Body)
		}
		if got := strings.Contains(kql, "tenorRelasjoner.brreg-er-fr"); got != want {
			t.Errorf("%s: kql = %q", target, kql)
		}
	}
}

func TestServeFindPersonsErrors(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 2, 1, 1, 3))
	})
	s := testServer(c, registertest.Echo(t))

	tests := []struct {
		target string
		status int
		want   string
	}{
		{"/find/persons?env=at23&out=persons.csv", http.StatusBadRequest, `unknown query parameter "out"`},
		{"/find/persons?env=at23&count=0", http.StatusBadRequest, "count must be at least 1"},
		{"/find/persons?env=at23&count=two", http.StatusBadRequest, "count must be a number"},
		{"/find/persons?env=at23&count=100000", http.StatusBadRequest, "count must be between 1 and 1000"},
		{"/find/persons?env=at23&name=maybe", http.StatusBadRequest, "name must be true or false"},
		{"/find/persons?env=at23&personstatus=utflyttet", http.StatusBadRequest, `unknown --personstatus "utflyttet", use bosatt or doed`},
		{"/find/persons?env=at23&personstatus=doed&kql=x:y", http.StatusBadRequest, "--personstatus and --kql cannot be used together"},
		{"/find/persons?env=at23&without-roles=maybe", http.StatusBadRequest, "without-roles must be true or false"},
		{"/find/persons?env=at23&without-roles=true&kql=x:y", http.StatusBadRequest, "--without-roles cannot be used with --personstatus doed, --kql or --verge"},
		{"/find/persons?env=at23&dead", http.StatusBadRequest, `unknown query parameter "dead"`},
		{"/find/persons?env=at23&verge=nav-pensjon&kql=x:y", http.StatusBadRequest, "--verge cannot be used with --personstatus or --kql"},
		{"/find/persons?env=at23&verge=nav", http.StatusBadRequest, `unknown --verge role "nav"`},
		{"/find/persons?env=at23&format=json&columns=party.displayName", http.StatusBadRequest, "--columns only works with --format csv"},
		{"/find/persons?env=at23&columns=age", http.StatusBadRequest, `unknown column "age"`},
		{"/find/persons?env=at23&format=xml", http.StatusBadRequest, `unknown --format "xml"`},
		{"/find/persons?env=prod", http.StatusBadRequest, `unknown environment "prod"`},
	}
	for _, tt := range tests {
		rec := get(s, tt.target)
		if rec.Code != tt.status || rec.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%s: status = %d, content type = %q", tt.target, rec.Code, rec.Header().Get("Content-Type"))
		}
		var body struct{ Error string }
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || !strings.Contains(body.Error, tt.want) {
			t.Errorf("%s: body = %s, want an error with %q", tt.target, rec.Body, tt.want)
		}
	}

	// Nobody from Tenor exists in Register.
	rec := get(testServer(c, registertest.Empty(t)), "/find/persons?env=at23&count=2")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "no matches that exist in Register") {
		t.Errorf("empty Register: status = %d, body = %s", rec.Code, rec.Body)
	}
}

func TestServeFindOrganizations(t *testing.T) {
	var kql string
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kql = r.URL.Query().Get("kql")
		w.Write(tenortest.BrregResponse(t, 2, 1, 1, 3))
	})
	s := testServer(c, registertest.Echo(t))

	// CSV with the default columns is the default.
	rec := get(s, "/find/organizations?env=at23&count=2")
	lines := strings.Split(strings.TrimSpace(rec.Body.String()), "\n")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" ||
		len(lines) != 3 || lines[0] != "organisasjonsnummer,navn,party.partyId,party.partyUuid" {
		t.Fatalf("status = %d, content type = %q, body = %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}

	// Without env, at23 is used, the only environment the test server has.
	if rec := get(s, "/find/organizations?count=2"); rec.Code != http.StatusOK {
		t.Errorf("no env: status = %d, body = %s", rec.Code, rec.Body)
	}

	rec = get(s, "/find/organizations?env=at23&count=2&columns=organisasjonsnummer,navn,externalRoles.to.party.personIdentifier")
	want := "organisasjonsnummer,navn,externalRoles.to.party.personIdentifier\n" +
		"000000001,FIRMA 1 AS," + tenortest.LeaderSSN(1) + "\n" +
		"000000002,FIRMA 2 AS," + tenortest.LeaderSSN(2) + "\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("columns: status = %d, body = %q", rec.Code, rec.Body)
	}

	// JSON has everything, with the role to the leader in externalRoles.
	rec = get(s, "/find/organizations?env=at23&count=2&format=json")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("json: status = %d, content type = %q, body = %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}
	var organizations []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &organizations); err != nil {
		t.Fatal(err)
	}
	roles, _ := organizations[0]["externalRoles"].([]any)
	if len(organizations) != 2 || len(roles) != 1 || roles[0].(map[string]any)["role"].(map[string]any)["identifier"] != "daglig-leder" {
		t.Errorf("json = %s", rec.Body)
	}

	// Lists can be repeated or comma-separated.
	for _, target := range []string{
		"/find/organizations?env=at23&count=2&unit-type=AS&unit-type=ENK",
		"/find/organizations?env=at23&count=2&unit-type=AS,ENK",
	} {
		kql = ""
		if rec := get(s, target); rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, body = %s", target, rec.Code, rec.Body)
		}
		if !strings.Contains(kql, `"AS"`) || !strings.Contains(kql, `"ENK"`) {
			t.Errorf("%s: kql = %q", target, kql)
		}
	}

	// role is a list too. Nobody in the fake Tenor has two roles, so
	// one person as daglig leder and styreleder is not found, while each of
	// them is.
	for _, target := range []string{
		"/find/organizations?env=at23&count=2&role=daglig-leder,styreleder",
		"/find/organizations?env=at23&count=2&role=daglig-leder&role=styreleder",
	} {
		if rec := get(s, target); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, body = %s", target, rec.Code, rec.Body)
		}
	}
	rec = get(s, "/find/organizations?env=at23&count=2&role=styreleder&columns=organisasjonsnummer,externalRoles.role.identifier")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "000000001,styreleder\n") {
		t.Errorf("styreleder: status = %d, body = %q", rec.Code, rec.Body)
	}
}

func TestServeFindOrganizationsErrors(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.BrregResponse(t, 2, 1, 1, 3))
	})
	s := testServer(c, registertest.Echo(t))

	tests := []struct {
		target string
		want   string
	}{
		{"/find/organizations?env=at23&n=5", `unknown query parameter "n"`},
		{"/find/organizations?env=at23&count=100000", "count must be between 1 and 1000"},
		{"/find/organizations?env=at23&unit-type=XYZ", `unknown --unit-type "XYZ"`},
		{"/find/organizations?env=at23&unit-type=AS&organisasjonsnummer=123456789", "--organisasjonsnummer and --unit-type cannot be used together"},
		{"/find/organizations?env=at23&organisasjonsnummer=123456789&count=2", "--count cannot be used with --organisasjonsnummer"},
		{"/find/organizations?env=at23&orgno=123456789", `unknown query parameter "orgno"`},
		// subunits without a value is true.
		{"/find/organizations?env=at23&subunits&organisasjonsnummer=123456789", "--subunits cannot be used with --organisasjonsnummer or --rolleinnehaver"},
		{"/find/organizations?env=at23&subunits=maybe", "subunits must be true or false"},
		{"/find/organizations?env=at23&min-subunits=many", "min-subunits must be a number"},
		{"/find/organizations?env=at23&role=sjef", `unknown --role "sjef"`},
		{"/find/organizations?env=at23&exact-roles", "--exact-roles needs --role"},
		{"/find/organizations?env=at23&role=kontaktperson&exact-roles=maybe", "exact-roles must be true or false"},
		{"/find/organizations?env=at23&role=bostyrer&role=styreleder", "no unit type has all of --role bostyrer,styreleder"},
		{"/find/organizations?env=at23&role=daglig-leder,sjef", `unknown --role "sjef"`},
		{"/find/organizations?env=at23&role=styreleder&role=styreleder", `--role has "styreleder" more than once`},
		{"/find/organizations?env=at23&rolleinnehaver=advokat", `unknown --rolleinnehaver "advokat"`},
	}
	for _, tt := range tests {
		rec := get(s, tt.target)
		var body struct{ Error string }
		if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &body) != nil || !strings.Contains(body.Error, tt.want) {
			t.Errorf("%s: status = %d, body = %s, want 400 with %q", tt.target, rec.Code, rec.Body, tt.want)
		}
	}
}

func TestServeFindRoles(t *testing.T) {
	s := testServer(tenortest.RolesClient(t), registertest.Echo(t))

	// CSV with the default columns is the default: the roles persons hold,
	// so the regnskapsfører and the signing rule are left out.
	rec := get(s, "/find/roles?env=at23&organisasjonsnummer="+tenortest.RolesOrganization)
	lines := strings.Split(strings.TrimSpace(rec.Body.String()), "\n")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" ||
		len(lines) != 6 || lines[0] != "organisasjonsnummer,rollegrupper.roller.type.kode,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId" {
		t.Fatalf("status = %d, content type = %q, body = %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}

	// organisasjonsnummer is a list, and organizations Tenor does not have are
	// left out.
	rec = get(s, "/find/roles?env=at23&organisasjonsnummer="+tenortest.RolesMissing+"&organisasjonsnummer="+tenortest.RolesOrganization+"&columns=rollegrupper.roller.type.kode,rollegrupper.roller.person.foedselsnummer")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "rollegrupper.roller.type.kode,rollegrupper.roller.person.foedselsnummer\nDAGL,"+tenortest.RolesPerson+"\n") {
		t.Errorf("list: status = %d, body = %q", rec.Code, rec.Body)
	}

	// JSON has each organization's document with its rollegrupper.
	rec = get(s, "/find/roles?env=at23&format=json&organisasjonsnummer="+tenortest.RolesOrganization)
	var organizations []struct {
		Organisasjonsnummer string
		Rollegrupper        []struct{ Roller []any }
	}
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" ||
		json.Unmarshal(rec.Body.Bytes(), &organizations) != nil || len(organizations) != 1 ||
		organizations[0].Organisasjonsnummer != tenortest.RolesOrganization || len(organizations[0].Rollegrupper) != 6 {
		t.Errorf("json: status = %d, body = %s", rec.Code, rec.Body)
	}

	tests := []struct {
		target string
		status int
		want   string
	}{
		{"/find/roles?env=at23", http.StatusBadRequest, "give the organizations with --organisasjonsnummer"},
		{"/find/roles?env=at23&organisasjonsnummer=1234", http.StatusBadRequest, `--organisasjonsnummer "1234" is not an organization number`},
		{"/find/roles?env=at23&organisasjonsnummer=" + tenortest.RolesOrganization + "&count=2", http.StatusBadRequest, `unknown query parameter "count"`},
		{"/find/roles?env=at23&organisasjonsnummer=" + tenortest.RolesOrganization + "&columns=age", http.StatusBadRequest, `unknown column "age"`},
		{"/find/roles?env=at23&organisasjonsnummer=" + tenortest.RolesOrganization + "&columns=rollegrupper.roller.holder.party.displayName", http.StatusBadRequest, `unknown column "rollegrupper.roller.holder.party.displayName"`},
		{"/find/roles?env=at23&organisasjonsnummer=" + tenortest.RolesMissing, http.StatusNotFound, "Tenor has none of the organizations " + tenortest.RolesMissing},
	}
	for _, tt := range tests {
		rec := get(s, tt.target)
		var body struct{ Error string }
		if rec.Code != tt.status || json.Unmarshal(rec.Body.Bytes(), &body) != nil || !strings.Contains(body.Error, tt.want) {
			t.Errorf("%s: status = %d, body = %s, want %d with %q", tt.target, rec.Code, rec.Body, tt.status, tt.want)
		}
	}
}

func TestServeOnlyGet(t *testing.T) {
	s := testServer(nil, nil)
	rec := httptest.NewRecorder()
	s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/find/persons", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: status = %d", rec.Code)
	}
	if rec := get(s, "/find/everything"); rec.Code != http.StatusNotFound {
		t.Errorf("unknown path: status = %d", rec.Code)
	}
}

func TestServeCORS(t *testing.T) {
	s := testServer(nil, nil)
	s.corsOrigins = []string{"https://testudo.example.net", "http://localhost:8081"}

	tests := []struct {
		origin string
		want   string
	}{
		{"https://testudo.example.net", "https://testudo.example.net"},
		{"http://localhost:8081", "http://localhost:8081"},
		// Another origin, or none, gets no header, so the browser does not let
		// the page read the response.
		{"https://elsewhere.example.net", ""},
		{"https://testudo.example.net:8443", ""},
		{"", ""},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, "/options", nil)
		if tt.origin != "" {
			req.Header.Set("Origin", tt.origin)
		}
		rec := httptest.NewRecorder()
		s.handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != tt.want ||
			rec.Header().Get("Vary") != "Origin" {
			t.Errorf("origin %q: status = %d, Access-Control-Allow-Origin = %q, Vary = %q, want %q",
				tt.origin, rec.Code, rec.Header().Get("Access-Control-Allow-Origin"), rec.Header().Get("Vary"), tt.want)
		}
	}

	// Errors get the header too, so the page can show the message.
	req := httptest.NewRequest(http.MethodGet, "/find/persons?n=1", nil)
	req.Header.Set("Origin", "http://localhost:8081")
	rec := httptest.NewRecorder()
	s.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:8081" {
		t.Errorf("error: status = %d, Access-Control-Allow-Origin = %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestValidateOrigin(t *testing.T) {
	for _, origin := range []string{"https://testudo.example.net", "http://localhost:8081"} {
		if err := validateOrigin(origin); err != nil {
			t.Errorf("%q: %v", origin, err)
		}
	}
	for _, origin := range []string{"testudo.example.net", "https://testudo.example.net/", "https://testudo.example.net/page", "ftp://example.net", "*", ""} {
		if err := validateOrigin(origin); err == nil {
			t.Errorf("%q: no error", origin)
		}
	}
}

func TestServePathPrefix(t *testing.T) {
	s := testServer(nil, nil)
	s.pathPrefix = "/api"

	tests := []struct {
		target string
		status int
	}{
		{"/api/options", http.StatusOK},
		{"/api/find/persons?n=1", http.StatusBadRequest},
		{"/api/metrics", http.StatusOK},
		// Outside the prefix nothing is found, as Azure Static Web Apps
		// always passes /api on.
		{"/options", http.StatusNotFound},
		{"/apioptions", http.StatusNotFound},
		{"/api", http.StatusNotFound},
	}
	for _, tt := range tests {
		if rec := get(s, tt.target); rec.Code != tt.status {
			t.Errorf("%s: status = %d, want %d", tt.target, rec.Code, tt.status)
		}
	}

	// The metric names the endpoint without the prefix, as without one.
	body := get(s, "/api/metrics").Body.String()
	if want := `testudo_http_requests_total{code="200",handler="/options"} 1`; !strings.Contains(body, want) {
		t.Errorf("metrics do not have %s:\n%s", want, body)
	}
}

func TestValidatePathPrefix(t *testing.T) {
	for _, prefix := range []string{"", "/api", "/testudo/api"} {
		if err := validatePathPrefix(prefix); err != nil {
			t.Errorf("%q: %v", prefix, err)
		}
	}
	for _, prefix := range []string{"api", "/api/", "/", "/api?x", "/api#x"} {
		if err := validatePathPrefix(prefix); err == nil {
			t.Errorf("%q: no error", prefix)
		}
	}
}

func TestServeOptions(t *testing.T) {
	rec := get(testServer(nil, nil), "/options")
	var options formOptions
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" ||
		json.Unmarshal(rec.Body.Bytes(), &options) != nil {
		t.Fatalf("status = %d, content type = %q, body = %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}

	// The page offers what the endpoints accept, and checks the default
	// columns.
	if !slices.Contains(options.Environments, options.DefaultEnv) {
		t.Errorf("defaultEnv %q is not in environments %v", options.DefaultEnv, options.Environments)
	}
	if !slices.Equal(options.Persons.Columns, finder.PersonColumns) ||
		!slices.Equal(options.Persons.DefaultColumns, finder.DefaultPersonColumns) ||
		!slices.Equal(options.Persons.Personstatus, []string{"bosatt", "doed"}) ||
		len(options.Persons.Verge) != len(parties.VergeRoles) || !slices.Contains(options.Persons.Verge, "nav-pensjon") {
		t.Errorf("persons = %+v", options.Persons)
	}
	org := options.Organizations
	if !slices.Equal(org.Columns, finder.OrganizationColumns) ||
		!slices.Equal(org.DefaultColumns, finder.DefaultOrganizationColumns) ||
		!slices.Contains(org.UnitTypes, "ENK") || org.UnitTypeNames["ENK"] != "Enkeltpersonforetak" ||
		org.DefaultUnitType != "AS" ||
		!slices.Contains(org.Role, "styreleder") ||
		!slices.Contains(org.RoleByUnitType["ENK"], "innehaver") ||
		!slices.Equal(org.Rolleinnehaver[:3], []string{"revisor", "regnskapsforer", "forretningsforer"}) ||
		!slices.Contains(org.Rolleinnehaver, "konkursdebitor") ||
		len(org.RoleByRolleinnehaver) != len(parties.OrganizationRoles) ||
		!slices.Contains(org.RoleByRolleinnehaver["revisor"], "daglig-leder") {
		t.Errorf("organizations = %+v", org)
	}
	if !slices.Equal(options.Roles.Columns, finder.RoleColumns) ||
		!slices.Equal(options.Roles.DefaultColumns, finder.DefaultRoleColumns) {
		t.Errorf("roles = %+v", options.Roles)
	}

	// The page groups the columns by where they come from.
	for name, command := range map[string]commandOptions{"persons": options.Persons.commandOptions, "organizations": org.commandOptions, "roles": options.Roles} {
		if !maps.Equal(command.ColumnSources, finder.ColumnSources(command.Columns)) {
			t.Errorf("%s: columnSources = %v", name, command.ColumnSources)
		}
	}
	if org.ColumnSources["navn"] != finder.SourceTenor || org.ColumnSources["party.partyId"] != finder.SourceRegister {
		t.Errorf("organizations: columnSources = %v", org.ColumnSources)
	}
}
