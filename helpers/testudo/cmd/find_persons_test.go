package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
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
		opts personsOptions
		want string
	}{
		{"identifier", personsOptions{count: 2}, "00000000001\n00000000002\n"},
		// The name is from Register.
		{"name", personsOptions{count: 2, name: true}, "00000000001\tPERSON 00000000001\n00000000002\tPERSON 00000000002\n"},
	}
	for _, tt := range tests {
		var out, log bytes.Buffer
		if err := runPersons(context.Background(), c, registertest.Echo(t), &out, &log, &tt.opts); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if out.String() != tt.want {
			t.Errorf("%s: out = %q", tt.name, out.String())
		}
	}

	var out, log bytes.Buffer
	if err := runPersons(context.Background(), c, registertest.Echo(t), &out, &log, &personsOptions{count: 5, jsonOutput: true}); err != nil {
		t.Fatal(err)
	}
	var persons []map[string]any
	if err := json.Unmarshal(out.Bytes(), &persons); err != nil {
		t.Fatal(err)
	}
	if len(persons) != 2 || persons[0]["personIdentifier"] != "00000000001" || persons[0]["kildedata"] == nil {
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
	err := runPersons(context.Background(), tenor, reg, &out, &log, &personsOptions{count: 2, jsonOutput: true, env: "at23"})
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
	// The fields from Register are on the same level as kildedata from Tenor.
	first := rows[0]
	if first["personIdentifier"] != "00000000001" || first["kildedata"] == nil ||
		first["partyId"] != float64(501) || first["partyUuid"] != "u-1" ||
		first["user"].(map[string]any)["userId"] != float64(20001) {
		t.Errorf("first = %v", first)
	}
	// Nothing else from Tenor.
	for _, k := range []string{"foedselsnummer", "fornavn", "etternavn", "navn", "altinn"} {
		if _, exists := first[k]; exists {
			t.Errorf("%s should not be present: %v", k, first)
		}
	}
}

func TestRunPersonsNoneInRegister(t *testing.T) {
	tenor := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 2, 1, 1, 3))
	})
	err := runPersons(context.Background(), tenor, registertest.Empty(t), &bytes.Buffer{}, &bytes.Buffer{}, &personsOptions{count: 2, env: "at23"})
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "exist in Register for at23") {
		t.Errorf("err = %v", err)
	}
}

func TestRunPersonsWithoutRegisterClient(t *testing.T) {
	err := runPersons(context.Background(), nil, nil, &bytes.Buffer{}, &bytes.Buffer{}, &personsOptions{count: 1})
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
			{"partyUuid":"u-1","partyId":501,"personIdentifier":"00000000001","lastName":"NORDMANN","user":{"userId":20001}},
			{"partyUuid":"u-2","partyId":502,"personIdentifier":"00000000002"}]}`))
	})

	var out, log bytes.Buffer
	opts := &personsOptions{count: 3, env: "at23", output: outputOptions{format: "csv"}}
	if err := runPersons(context.Background(), tenor, reg, &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if out.String() != "personIdentifier,userId,partyId,partyUuid\n00000000001,20001,501,u-1\n" {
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
	opts = &personsOptions{count: 3, output: outputOptions{format: "csv", columns: "personIdentifier,firstName,lastName"}}
	if err := runPersons(context.Background(), tenor, registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "personIdentifier,firstName,lastName\n00000000001,PERSON,00000000001\n") {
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
		w.Write([]byte(`{"data":[{"partyUuid":"p-1","personIdentifier":"00000000001","dateOfDeath":"2020-12-22"}]}`))
	})

	var out, log bytes.Buffer
	opts := &personsOptions{count: 1, dead: true, env: "tt02", output: outputOptions{format: formatCSV, columns: "personIdentifier,dateOfDeath"}}
	if err := runPersons(context.Background(), c, reg, &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if want := "personIdentifier,dateOfDeath\n00000000001,2020-12-22\n"; out.String() != want {
		t.Errorf("csv = %q", out.String())
	}
	if !strings.Contains(log.String(), "Fetching 1 dead person(s) from Tenor with KQL: "+kql) {
		t.Errorf("log = %q", log.String())
	}

	// Alive in Register.
	err := runPersons(context.Background(), c, registertest.Echo(t), &out, &log, &personsOptions{count: 1, dead: true, env: "at23"})
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "dead in both Tenor and Register for at23") {
		t.Errorf("err = %v", err)
	}
}

func TestValidatePersonsOptions(t *testing.T) {
	for _, tt := range []struct {
		name    string
		opts    personsOptions
		wantErr string
	}{
		{"default", personsOptions{count: 1}, ""},
		{"dead", personsOptions{count: 1, dead: true}, ""},
		{"kql", personsOptions{count: 1, kql: "x:y"}, ""},
		{"count 0", personsOptions{}, "--count must be at least 1"},
		{"dead and kql", personsOptions{count: 1, dead: true, kql: "x:y"}, "--dead and --kql cannot be used together"},
		{"verge", personsOptions{count: 1, verge: []string{"nav-pensjon", "skatteetaten-skatt"}}, ""},
		{"verge and dead", personsOptions{count: 1, verge: []string{"nav-pensjon"}, dead: true}, "--verge cannot be used with --dead or --kql"},
		{"verge and kql", personsOptions{count: 1, verge: []string{"nav-pensjon"}, kql: "x:y"}, "--verge cannot be used with --dead or --kql"},
		{"unknown verge role", personsOptions{count: 1, verge: []string{"nav"}}, "unknown --verge role \"nav\""},
		{"empty verge role", personsOptions{count: 1, verge: []string{"nav-pensjon", ""}}, "--verge has an empty role"},
		{"verge role twice", personsOptions{count: 1, verge: []string{"nav-pensjon", "nav-pensjon"}}, "--verge has \"nav-pensjon\" more than once"},
	} {
		err := tt.opts.validate()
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
	if err := runPersons(context.Background(), c, registertest.Echo(t), &out, &log, &personsOptions{count: 2, verge: []string{"nav-pensjon"}, env: "at23"}); err != nil {
		t.Fatal(err)
	}
	if want := verge1 + "\t" + ward1 + "\n" + verge5 + "\t" + ward5 + "\n"; out.String() != want {
		t.Errorf("text = %q", out.String())
	}
	if !strings.Contains(log.String(), `Fetching 2 verge(s) with nav-pensjon from Tenor through the wards, with KQL: (vergeTjenestevirksomhet:"nav") AND (vergeTjenesteoppgave:"pensjon")`) {
		t.Errorf("log = %q", log.String())
	}

	// With --name, the names after each.
	out.Reset()
	if err := runPersons(context.Background(), c, registertest.Echo(t), &out, &log, &personsOptions{count: 1, verge: []string{"nav-pensjon"}, name: true}); err != nil {
		t.Fatal(err)
	}
	if want := verge1 + "\tPERSON " + verge1 + "\t" + ward1 + "\tPERSON " + ward1 + "\n"; out.String() != want {
		t.Errorf("text with names = %q", out.String())
	}

	// CSV with the ward columns.
	out.Reset()
	opts := &personsOptions{count: 1, verge: []string{"nav-pensjon"}, output: outputOptions{format: formatCSV,
		columns: "personIdentifier,wardPersonIdentifier,wardDisplayName,wardUserId,wardPartyId,wardPartyUuid,vergemaalType,vergeRoles"}}
	if err := runPersons(context.Background(), c, registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	// Echo numbers the parties in the order they are asked for: the verge,
	// then the ward.
	want := "personIdentifier,wardPersonIdentifier,wardDisplayName,wardUserId,wardPartyId,wardPartyUuid,vergemaalType,vergeRoles\n" +
		verge1 + "," + ward1 + ",PERSON " + ward1 + ",2001,1001,p-" + ward1 + ",voksen,nav-pensjon\n"
	if out.String() != want {
		t.Errorf("csv = %q", out.String())
	}

	// JSON: the ward under ward, with its kildedata and party.
	out.Reset()
	if err := runPersons(context.Background(), c, registertest.Echo(t), &out, &log, &personsOptions{count: 1, verge: []string{"nav-pensjon"}, jsonOutput: true}); err != nil {
		t.Fatal(err)
	}
	var persons []map[string]any
	if err := json.Unmarshal(out.Bytes(), &persons); err != nil {
		t.Fatal(err)
	}
	ward, _ := persons[0]["ward"].(map[string]any)
	if len(persons) != 1 || persons[0]["personIdentifier"] != verge1 || ward["personIdentifier"] != ward1 ||
		ward["kildedata"] == nil || ward["vergemaalType"] != "voksen" || ward["partyUuid"] != "p-"+ward1 {
		t.Errorf("json = %s", out.String())
	}

	// Ward columns without --verge are empty, so the rows are skipped.
	out.Reset()
	log.Reset()
	fregOnly := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.FregResponse(t, 1, 1, 1, 2))
	})
	opts = &personsOptions{count: 1, output: outputOptions{format: formatCSV, columns: "personIdentifier,wardPersonIdentifier"}}
	if err := runPersons(context.Background(), fregOnly, registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	if out.String() != "personIdentifier,wardPersonIdentifier\n" || !strings.Contains(log.String(), "ward columns without --verge") {
		t.Errorf("csv = %q, log = %q", out.String(), log.String())
	}

	err := runPersons(context.Background(), c, registertest.Empty(t), &out, &log, &personsOptions{count: 1, verge: []string{"nav-pensjon"}, env: "at23"})
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "no verges with nav-pensjon who exist in Register for at23") {
		t.Errorf("err = %v", err)
	}
}
