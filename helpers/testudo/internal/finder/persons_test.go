package finder

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

func TestRunPersonsOutput(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 2, 1, 1, 3))
	})
	tests := []struct {
		name string
		opts PersonsOptions
		want string
	}{
		{"identifier", PersonsOptions{Count: 2}, "00000000001\n00000000002\n"},
		// The name is from Register.
		{"name", PersonsOptions{Count: 2, Name: true}, "00000000001\tPERSON 00000000001\n00000000002\tPERSON 00000000002\n"},
	}
	for _, tt := range tests {
		var out, log bytes.Buffer
		if err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, &tt.opts); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if out.String() != tt.want {
			t.Errorf("%s: out = %q", tt.name, out.String())
		}
	}

	var out, log bytes.Buffer
	if err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, &PersonsOptions{Count: 5, JSONOutput: true}); err != nil {
		t.Fatal(err)
	}
	var persons []map[string]any
	if err := json.Unmarshal(out.Bytes(), &persons); err != nil {
		t.Fatal(err)
	}
	if len(persons) != 2 || persons[0]["party"].(map[string]any)["personIdentifier"] != "00000000001" || persons[0]["navn"] == nil {
		t.Errorf("json = %s", out.String())
	}
	if !strings.Contains(log.String(), "found only 2 of 5") {
		t.Errorf("log = %q", log.String())
	}
}

func TestRunPersonsJSONWithRegister(t *testing.T) {
	tenor := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 100, 1, 1, 3))
	})
	reg := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fields") != "party,person,org,user" {
			t.Errorf("fields = %q", r.URL.Query().Get("fields"))
		}
		var data []string
		for _, u := range registertest.ReadQuery(t, r) {
			switch u {
			case string(register.PersonURN("00000000001")):
				data = append(data, `{"partyUuid":"u-1","partyId":501,"partyType":"person","personIdentifier":"00000000001","user":{"userId":20001}}`)
			case string(register.PersonURN("00000000002")):
				data = append(data, `{"partyUuid":"u-2","partyId":502,"partyType":"person","personIdentifier":"00000000002","user":{"userId":20002}}`)
			}
		}
		w.Write([]byte(`{"data":[` + strings.Join(data, ",") + `]}`))
	})

	var out, log bytes.Buffer
	err := RunPersons(context.Background(), tenor, reg, &out, &log, &PersonsOptions{Count: 2, JSONOutput: true, Env: "at23"})
	if err != nil {
		t.Fatal(err)
	}

	var rows []map[string]any
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d", len(rows))
	}
	// The person is its document from Tenor, with the person from Register
	// under party.
	first := rows[0]
	party, _ := first["party"].(map[string]any)
	if first["navn"] == nil || party["personIdentifier"] != "00000000001" ||
		party["partyId"] != float64(501) || party["partyUuid"] != "u-1" ||
		party["user"].(map[string]any)["userId"] != float64(20001) {
		t.Errorf("first = %v", first)
	}
	// Nothing from Register on the top level, and no kildedata string.
	for _, k := range []string{"personIdentifier", "partyId", "partyUuid", "user", "kildedata"} {
		if _, exists := first[k]; exists {
			t.Errorf("%s should not be present: %v", k, first)
		}
	}
}

func TestRunPersonsNoneInRegister(t *testing.T) {
	tenor := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 2, 1, 1, 3))
	})
	err := RunPersons(context.Background(), tenor, registertest.Empty(t), &bytes.Buffer{}, &bytes.Buffer{}, &PersonsOptions{Count: 2, Env: "at23"})
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "exist in Register for at23") {
		t.Errorf("err = %v", err)
	}
}

func TestRunPersonsWithoutRegisterClient(t *testing.T) {
	err := RunPersons(context.Background(), nil, nil, &bytes.Buffer{}, &bytes.Buffer{}, &PersonsOptions{Count: 1})
	if !errors.Is(err, errs.Invalid) {
		t.Errorf("err = %v", err)
	}
}

func TestRunPersonsCSV(t *testing.T) {
	tenor := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 3, 1, 1, 4))
	})
	reg := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		// Person 1 is complete, person 2 has no user, person 3 does not exist.
		w.Write([]byte(`{"data":[
			{"partyUuid":"u-1","partyId":501,"partyType":"person","personIdentifier":"00000000001","lastName":"NORDMANN","user":{"userId":20001}},
			{"partyUuid":"u-2","partyId":502,"partyType":"person","personIdentifier":"00000000002"}]}`))
	})

	var out, log bytes.Buffer
	opts := &PersonsOptions{Count: 3, Env: "at23", Output: output.Options{Format: "csv"}}
	if err := RunPersons(context.Background(), tenor, reg, &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if out.String() != "party.personIdentifier,party.user.userId,party.partyId,party.partyUuid\n00000000001,20001,501,u-1\n" {
		t.Errorf("csv = %q", out.String())
	}
	// Person 3 was replaced because it does not exist in Register, and person 2
	// was skipped in CSV because it has no user.
	if !strings.Contains(log.String(), "1 persons from Tenor do not exist") ||
		!strings.Contains(log.String(), "Skipped 1 persons") {
		t.Errorf("log = %q", log.String())
	}

	// The names are from Register, not from Tenor (Person 1).
	out.Reset()
	opts = &PersonsOptions{Count: 3, Output: output.Options{Format: "csv", Columns: "party.personIdentifier,party.firstName,party.lastName"}}
	if err := RunPersons(context.Background(), tenor, registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "party.personIdentifier,party.firstName,party.lastName\n00000000001,PERSON,00000000001\n") {
		t.Errorf("csv = %q", out.String())
	}
}

func TestRunPersonsDead(t *testing.T) {
	var kql string
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kql = r.URL.Query().Get("kql")
		w.Write(tenortest.FregResponse(t, 1, 1, 1, 2))
	})
	reg := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		registertest.ReadQuery(t, r)
		w.Write([]byte(`{"data":[{"partyUuid":"p-1","partyType":"person","personIdentifier":"00000000001","dateOfDeath":"2020-12-22"}]}`))
	})

	var out, log bytes.Buffer
	opts := &PersonsOptions{Count: 1, Personstatus: "doed", Env: "tt02", Output: output.Options{Format: output.FormatCSV, Columns: "party.personIdentifier,party.dateOfDeath"}}
	if err := RunPersons(context.Background(), c, reg, &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if want := "party.personIdentifier,party.dateOfDeath\n00000000001,2020-12-22\n"; out.String() != want {
		t.Errorf("csv = %q", out.String())
	}
	if !strings.Contains(log.String(), "Fetching 1 dead person(s) from Tenor with KQL: "+kql) {
		t.Errorf("log = %q", log.String())
	}

	// Alive in Register.
	err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, &PersonsOptions{Count: 1, Personstatus: "doed", Env: "at23"})
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "dead in both Tenor and Register for at23") {
		t.Errorf("err = %v", err)
	}
}

func TestRunPersonsWithoutRoles(t *testing.T) {
	var kql string
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kql = r.URL.Query().Get("kql")
		w.Write(tenortest.FregResponse(t, 1, 1, 1, 2))
	})

	var out, log bytes.Buffer
	if err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, &PersonsOptions{Count: 1, WithoutRoles: true, Env: "tt02"}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "00000000001\n" {
		t.Errorf("text = %q", out.String())
	}
	if !strings.Contains(kql, `personstatus:"bosatt"`) || !strings.Contains(kql, "NOT (tenorRelasjoner.brreg-er-fr:{tenorRelasjonsnavn:*})") {
		t.Errorf("kql = %q", kql)
	}
	if !strings.Contains(log.String(), "Fetching 1 person(s) without roles in Enhetsregisteret from Tenor with KQL: "+kql) {
		t.Errorf("log = %q", log.String())
	}
}

func TestValidatePersonsOptions(t *testing.T) {
	for _, tt := range []struct {
		name    string
		opts    PersonsOptions
		wantErr string
	}{
		{"default", PersonsOptions{Count: 1}, ""},
		{"dead", PersonsOptions{Count: 1, Personstatus: "doed"}, ""},
		{"kql", PersonsOptions{Count: 1, KQL: "x:y"}, ""},
		{"count 0", PersonsOptions{}, "--count must be at least 1"},
		{"personstatus and kql", PersonsOptions{Count: 1, Personstatus: "doed", KQL: "x:y"}, "--personstatus and --kql cannot be used together"},
		{"bosatt", PersonsOptions{Count: 1, Personstatus: "bosatt"}, ""},
		{"unknown personstatus", PersonsOptions{Count: 1, Personstatus: "utflyttet"}, `unknown --personstatus "utflyttet", use bosatt or doed`},
		{"verge", PersonsOptions{Count: 1, Verge: []string{"nav-pensjon", "skatteetaten-skatt"}}, ""},
		{"verge and personstatus", PersonsOptions{Count: 1, Verge: []string{"nav-pensjon"}, Personstatus: "doed"}, "--verge cannot be used with --personstatus or --kql"},
		{"verge and kql", PersonsOptions{Count: 1, Verge: []string{"nav-pensjon"}, KQL: "x:y"}, "--verge cannot be used with --personstatus or --kql"},
		{"without roles", PersonsOptions{Count: 1, WithoutRoles: true}, ""},
		{"without roles and bosatt", PersonsOptions{Count: 1, WithoutRoles: true, Personstatus: "bosatt"}, ""},
		{"without roles and doed", PersonsOptions{Count: 1, WithoutRoles: true, Personstatus: "doed"}, "--without-roles cannot be used with --personstatus doed, --kql or --verge"},
		{"without roles and kql", PersonsOptions{Count: 1, WithoutRoles: true, KQL: "x:y"}, "--without-roles cannot be used with"},
		{"without roles and verge", PersonsOptions{Count: 1, WithoutRoles: true, Verge: []string{"nav-pensjon"}}, "--without-roles cannot be used with"},
		{"unknown verge role", PersonsOptions{Count: 1, Verge: []string{"nav"}}, "unknown --verge role \"nav\""},
		{"empty verge role", PersonsOptions{Count: 1, Verge: []string{"nav-pensjon", ""}}, "--verge has an empty role"},
		{"verge role twice", PersonsOptions{Count: 1, Verge: []string{"nav-pensjon", "nav-pensjon"}}, "--verge has \"nav-pensjon\" more than once"},
	} {
		err := tt.opts.Validate()
		if tt.wantErr == "" {
			if err != nil {
				t.Errorf("%s: %v", tt.name, err)
			}
			continue
		}
		if !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), tt.wantErr) {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
}

func TestRunPersonsVerge(t *testing.T) {
	c := tenortest.VergeClient(t)
	ward1, ward5 := tenortest.Ward1, tenortest.Ward5
	verge1, verge5 := tenortest.Verge1, tenortest.Verge5

	// Text: the verge, then the ward.
	var out, log bytes.Buffer
	if err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, &PersonsOptions{Count: 2, Verge: []string{"nav-pensjon"}, Env: "at23"}); err != nil {
		t.Fatal(err)
	}
	if want := verge1 + "\t" + ward1 + "\n" + verge5 + "\t" + ward5 + "\n"; out.String() != want {
		t.Errorf("text = %q", out.String())
	}
	if !strings.Contains(log.String(), `Fetching 2 verge(s) with nav-pensjon from Tenor through the persons with a vergemål, with KQL: (vergeTjenestevirksomhet:"nav") AND (vergeTjenesteoppgave:"pensjon")`) {
		t.Errorf("log = %q", log.String())
	}

	// With --name, the names after each.
	out.Reset()
	if err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, &PersonsOptions{Count: 1, Verge: []string{"nav-pensjon"}, Name: true}); err != nil {
		t.Fatal(err)
	}
	if want := verge1 + "\tPERSON " + verge1 + "\t" + ward1 + "\tPERSON " + ward1 + "\n"; out.String() != want {
		t.Errorf("text with names = %q", out.String())
	}

	// CSV with the columns of the role and the person it is from.
	out.Reset()
	opts := &PersonsOptions{Count: 1, Verge: []string{"nav-pensjon"}, Output: output.Options{Format: output.FormatCSV,
		Columns: "party.personIdentifier,externalRoles.from.party.personIdentifier,externalRoles.from.party.displayName,externalRoles.from.party.user.userId,externalRoles.from.party.partyId,externalRoles.from.party.partyUuid,externalRoles[nav-pensjon].role.identifier"}}
	if err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	// Echo numbers the parties in the order they are asked for: the verge,
	// then the person the role is from.
	want := "party.personIdentifier,externalRoles.from.party.personIdentifier,externalRoles.from.party.displayName,externalRoles.from.party.user.userId,externalRoles.from.party.partyId,externalRoles.from.party.partyUuid,externalRoles[nav-pensjon].role.identifier\n" +
		verge1 + "," + ward1 + ",PERSON " + ward1 + ",2001,1001,p-" + ward1 + ",nav-pensjon\n"
	if out.String() != want {
		t.Errorf("csv = %q", out.String())
	}

	// JSON: the role in externalRoles, from the person, with the person's
	// document and party.
	out.Reset()
	if err := RunPersons(context.Background(), c, registertest.Echo(t), &out, &log, &PersonsOptions{Count: 1, Verge: []string{"nav-pensjon"}, JSONOutput: true}); err != nil {
		t.Fatal(err)
	}
	var persons []map[string]any
	if err := json.Unmarshal(out.Bytes(), &persons); err != nil {
		t.Fatal(err)
	}
	partyOf := func(m map[string]any) map[string]any { p, _ := m["party"].(map[string]any); return p }
	roles, _ := persons[0]["externalRoles"].([]any)
	if len(persons) != 1 || len(roles) != 1 {
		t.Fatalf("json = %s", out.String())
	}
	role, _ := roles[0].(map[string]any)
	ref, _ := role["role"].(map[string]any)
	ward, _ := role["from"].(map[string]any)
	if partyOf(persons[0])["personIdentifier"] != verge1 || partyOf(ward)["personIdentifier"] != ward1 ||
		ref["source"] != "cra" || ref["identifier"] != "nav-pensjon" || ref["urn"] != "urn:altinn:external-role:cra:nav-pensjon" || role["to"] != nil ||
		ward["vergemaalEllerFremtidsfullmakt"] == nil || partyOf(ward)["partyUuid"] != "p-"+ward1 {
		t.Errorf("json = %s", out.String())
	}

	// externalRoles columns without --verge are empty, so the rows are skipped.
	out.Reset()
	log.Reset()
	fregOnly := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 1, 1, 1, 2))
	})
	opts = &PersonsOptions{Count: 1, Output: output.Options{Format: output.FormatCSV, Columns: "party.personIdentifier,externalRoles.from.party.personIdentifier"}}
	if err := RunPersons(context.Background(), fregOnly, registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if out.String() != "party.personIdentifier,externalRoles.from.party.personIdentifier\n" || !strings.Contains(log.String(), "externalRoles columns without --verge") {
		t.Errorf("csv = %q, log = %q", out.String(), log.String())
	}

	err := RunPersons(context.Background(), c, registertest.Empty(t), &out, &log, &PersonsOptions{Count: 1, Verge: []string{"nav-pensjon"}, Env: "at23"})
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "no verges with nav-pensjon who exist in Register for at23") {
		t.Errorf("err = %v", err)
	}
}
