package parties

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

func TestFetchOrganizations(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/testnorge/v2/soek/brreg-er-fr" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if kql := r.URL.Query().Get("kql"); kql != `organisasjonsform.kode:"AS"` {
			t.Errorf("kql = %q", kql)
		}
		w.Write(tenortest.BrregResponse(t, 2, 1, 1, 3))
	})
	v, err := fetchOrganizations(context.Background(), c, OrganizationKQL(nil), nil, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 2 || v[0].organizationIdentifier != "000000001" || v[0].person != tenortest.LeaderSSN(1) || v[0].kildedata == nil {
		t.Errorf("organizations = %+v", v)
	}
}

func TestFetchOrganizationsRequiresDagligLeder(t *testing.T) {
	var seeds []string
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		seeds = append(seeds, q.Get("seed"))
		// With a filter at least 20 are fetched per call, even though we only
		// want 4.
		if q.Get("antall") != "20" {
			t.Errorf("antall = %q", q.Get("antall"))
		}
		// Each seed gives 3 new organizations: 1 and 2 have a leader, 3 does
		// not.
		seed := int32(10)
		if s := q.Get("seed"); s != "" {
			n, _ := strconv.Atoi(s)
			seed = int32(n)
		}
		start := int(seed-10)*3 + 1
		w.Write(tenortest.BrregResponse(t, 1000, seed, start, start+3))
	})

	v, err := fetchOrganizations(context.Background(), c, OrganizationKQL(nil), nil, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 4 {
		t.Fatalf("organizations = %d", len(v))
	}
	for _, x := range v {
		if x.person == "" {
			t.Errorf("organization without daglig leder: %+v", x)
		}
	}
	// 2 with a leader per call, so 2 calls for 4.
	if fmt.Sprint(seeds) != "[ 11]" {
		t.Errorf("seeds = %q", seeds)
	}
}

func TestFetchOrganizationsStopsWhenAllAreSeen(t *testing.T) {
	calls := 0
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		// 3 hits in total, only 2 have a daglig leder.
		w.Write(tenortest.BrregResponse(t, 3, 1, 1, 4))
	})
	v, err := fetchOrganizations(context.Background(), c, OrganizationKQL(nil), nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 2 || calls != 1 {
		t.Errorf("organizations = %d, calls = %d", len(v), calls)
	}
}

func TestFindOrganizationsRequiresDagligLederInRegister(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.BrregResponse(t, 2, 1, 1, 3))
	})
	reg := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		urns := registertest.ReadQuery(t, r)
		want := []string{
			"urn:altinn:organization:identifier-no:000000001", "urn:altinn:person:identifier-no:" + tenortest.LeaderSSN(1),
			"urn:altinn:organization:identifier-no:000000002", "urn:altinn:person:identifier-no:" + tenortest.LeaderSSN(2),
		}
		if fmt.Sprint(urns) != fmt.Sprint(want) {
			t.Errorf("urns = %v", urns)
		}
		// Organization 1 and its leader exist. For organization 2 only the
		// leader exists, so it is not included.
		fmt.Fprintf(w, `{"data":[
			{"partyUuid":"o-1","partyId":601,"organizationIdentifier":"000000001"},
			{"partyUuid":"p-1","partyId":701,"personIdentifier":"%s"},
			{"partyUuid":"p-2","partyId":702,"personIdentifier":"%s"}]}`,
			tenortest.LeaderSSN(1), tenortest.LeaderSSN(2))
	})

	var log bytes.Buffer
	v, err := FindOrganizations(context.Background(), c, reg, OrganizationQuery{Count: 2, Env: "at22"}, &log)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].OrganizationIdentifier != "000000001" || v[0].PartyUUID != "o-1" || v[0].Kildedata == nil ||
		v[0].PersonRole != "daglig-leder" || v[0].Person.PersonIdentifier != tenortest.LeaderSSN(1) || v[0].Person.PartyID != 701 {
		t.Fatalf("organizations = %+v", v)
	}
	if !strings.Contains(log.String(), "Register (at22): 1 organizations from Tenor, or their person, hovedenhet or client, do not exist") {
		t.Errorf("log = %q", log.String())
	}
}

func TestFindOrganizationsUnderenheter(t *testing.T) {
	c := tenortest.SubunitClient(t)
	// The default is underenheter of AS, one per hovedenhet. The hovedenhet
	// with two underenheter gives the first one, the AS without a daglig
	// leder none, and the ENK is not in the search.
	v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, Subunits: true}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].OrganizationIdentifier != tenortest.SubunitWithLeader {
		t.Fatalf("organizations = %+v", v)
	}
	if u := v[0]; u.Hovedenhet == nil || u.Hovedenhet.OrganizationIdentifier != tenortest.MainUnitWithLeader ||
		u.Person.PersonIdentifier != tenortest.MainUnitLeader || u.PersonRole != "daglig-leder" || u.Kildedata == nil {
		t.Errorf("underenhet = %+v, hovedenhet = %+v", u, u.Hovedenhet)
	}

	// Hovedenheter with at least two underenheter: only the one with a daglig
	// leder.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, Subunits: true, MinSubunits: 2}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].Hovedenhet == nil || v[0].Hovedenhet.OrganizationIdentifier != tenortest.MainUnitWithLeader {
		t.Fatalf("at least two: organizations = %+v, err = %v", v, err)
	}
	if v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, Subunits: true, MinSubunits: 3}, &bytes.Buffer{}); err != nil || len(v) != 0 {
		t.Fatalf("at least three: organizations = %+v, err = %v", v, err)
	}

	// Without Subunits the hovedenhet itself is fetched.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, MinSubunits: 2}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].OrganizationIdentifier != tenortest.MainUnitWithLeader || v[0].Hovedenhet != nil {
		t.Fatalf("hovedenheter with at least two: organizations = %+v, err = %v", v, err)
	}

	// Underenheter of ENK.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, Subunits: true, UnitTypes: []string{"enk"}}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].OrganizationIdentifier != tenortest.SubunitOfENK ||
		v[0].PersonRole != "innehaver" || v[0].Person.PersonIdentifier != tenortest.MainUnitOwner {
		t.Fatalf("of ENK: organizations = %+v, err = %v", v, err)
	}

	// Without Subunits, underenheter are not fetched.
	if kql := OrganizationKQL(nil); strings.Contains(kql, "BEDR") {
		t.Errorf("kql = %q", kql)
	}

	// It also works with --orgno, whatever the organisasjonsform of the
	// hovedenhet.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{OrganizationNumbers: []string{tenortest.SubunitWithLeader2}}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].Hovedenhet == nil || v[0].Hovedenhet.OrganizationIdentifier != tenortest.MainUnitWithLeader {
		t.Fatalf("with organization number: organizations = %+v, err = %v", v, err)
	}

	// The hovedenhet must exist in Register.
	withoutHovedenhet := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		var data []string
		for _, u := range registertest.ReadQuery(t, r) {
			if !strings.HasSuffix(u, ":"+tenortest.MainUnitWithLeader) {
				data = append(data, `{"partyUuid":"x","personIdentifier":"`+u[strings.LastIndex(u, ":")+1:]+`","organizationIdentifier":"`+u[strings.LastIndex(u, ":")+1:]+`"}`)
			}
		}
		w.Write([]byte(`{"data":[` + strings.Join(data, ",") + `]}`))
	})
	var log bytes.Buffer
	v, err = FindOrganizations(context.Background(), c, withoutHovedenhet, OrganizationQuery{Count: 3, Subunits: true, Env: "at23"}, &log)
	if err != nil || len(v) != 0 || !strings.Contains(log.String(), "1 organizations from Tenor, or their person, hovedenhet or client, do not exist") {
		t.Errorf("without hovedenhet in Register: organizations = %+v, err = %v, log = %q", v, err, log.String())
	}
}

func TestFindOrganizationsADOS(t *testing.T) {
	const (
		adosWithLeader    = "800000011" // Under kommuneWithLeader.
		adosWithoutLeader = "800000012" // Under kommuneWithoutLeader.
		kommuneWithLeader = "910000011"
		kommuneNoLeader   = "910000012"
		kommuneLeader     = "10000000044"
	)
	doc := func(orgNumber, form string, groups ...string) map[string]any {
		source := fmt.Sprintf(`{"organisasjonsnummer":%q,"organisasjonsform":{"kode":%q},"rollegrupper":[%s]}`, orgNumber, form, strings.Join(groups, ","))
		return map[string]any{"tenorMetadata": map[string]any{"id": orgNumber, "kildedata": source}}
	}
	ados := func(orgNumber, hovedenhet string) map[string]any {
		return doc(orgNumber, "ADOS", fmt.Sprintf(`{"type":{"kode":"ADOS"},"roller":[{"type":{"kode":"ADOS"},"virksomhet":{"organisasjonsnummer":%q}}]}`, hovedenhet))
	}
	all := map[string]map[string]any{
		kommuneWithLeader: doc(kommuneWithLeader, "KOMM", fmt.Sprintf(`{"type":{"kode":"DAGL"},"roller":[{"type":{"kode":"DAGL"},"person":{"foedselsnummer":%q}}]}`, kommuneLeader)),
		kommuneNoLeader:   doc(kommuneNoLeader, "KOMM"),
		adosWithLeader:    ados(adosWithLeader, kommuneWithLeader),
		adosWithoutLeader: ados(adosWithoutLeader, kommuneNoLeader),
	}
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kql := r.URL.Query().Get("kql")
		switch {
		case kql == `organisasjonsform.kode:"ADOS"`:
			tenortest.Respond(w, 2, all[adosWithLeader], all[adosWithoutLeader])
		case strings.HasPrefix(kql, "organisasjonsnummer:("):
			var docs []map[string]any
			for _, id := range strings.Split(strings.Trim(strings.TrimPrefix(kql, "organisasjonsnummer:"), "()"), " or ") {
				if d, ok := all[id]; ok {
					docs = append(docs, d)
				}
			}
			tenortest.Respond(w, len(docs), docs...)
		default:
			t.Errorf("unexpected kql %q", kql)
		}
	})

	// The ADOS unit gets the hovedenhet from its ADOS role and the daglig
	// leder from the hovedenhet. The one under a kommune without a daglig
	// leder is left out.
	v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 2, UnitTypes: []string{"ados"}}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].OrganizationIdentifier != adosWithLeader {
		t.Fatalf("organizations = %+v", v)
	}
	if u := v[0]; u.Hovedenhet == nil || u.Hovedenhet.OrganizationIdentifier != kommuneWithLeader ||
		u.Person.PersonIdentifier != kommuneLeader || u.PersonRole != "daglig-leder" {
		t.Errorf("ADOS unit = %+v, hovedenhet = %+v", u, u.Hovedenhet)
	}

	// The same with --orgno.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{OrganizationNumbers: []string{adosWithLeader}}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].Hovedenhet == nil || v[0].Hovedenhet.OrganizationIdentifier != kommuneWithLeader {
		t.Fatalf("with organization number: organizations = %+v, err = %v", v, err)
	}
}

func TestFindOrganizationsWithPersonRole(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(tenortest.BrregResponse(t, 3, 1, 1, 4))
	})
	// Organization 3 has no daglig leder, but a styreleder, so all three are
	// included.
	v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, PersonRoles: []string{"styreleder"}}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 3 || v[2].OrganizationIdentifier != "000000003" || v[2].PersonRole != "styreleder" ||
		v[2].Person.PersonIdentifier != tenortest.ChairSSN(3) {
		t.Fatalf("organizations = %+v", v)
	}

	if _, err := FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 1, PersonRoles: []string{"styrekaptein"}}, &bytes.Buffer{}); !errors.Is(err, errs.Invalid) {
		t.Errorf("unknown person role: err = %v", err)
	}
}

func TestFindOrganizationsWithPersonRoles(t *testing.T) {
	const (
		both      = "000000001" // One person is daglig leder and styreleder.
		different = "000000002" // Two persons.
		resigned  = "000000003" // The daglig leder has resigned as styreleder.
		leader    = "11111111111"
	)
	role := func(code, personIdentifier, fratraadt string) string {
		return fmt.Sprintf(`{"type":{"kode":%q},"person":{"foedselsnummer":%q},"fratraadt":%q}`, code, personIdentifier, fratraadt)
	}
	group := func(code string, roles ...string) string {
		return fmt.Sprintf(`{"type":{"kode":%q},"roller":[%s]}`, code, strings.Join(roles, ","))
	}
	doc := func(orgNumber string, groups ...string) map[string]any {
		source := fmt.Sprintf(`{"organisasjonsnummer":%q,"organisasjonsform":{"kode":"AS"},"rollegrupper":[%s]}`, orgNumber, strings.Join(groups, ","))
		return map[string]any{"tenorMetadata": map[string]any{"id": orgNumber, "kildedata": source}}
	}
	all := map[string]map[string]any{
		both: doc(both, group("DAGL", role("DAGL", leader, "N")),
			group("STYR", role("MEDL", "22222222222", "N"), role("LEDE", leader, "N"))),
		different: doc(different, group("DAGL", role("DAGL", "33333333333", "N")),
			group("STYR", role("LEDE", "44444444444", "N"))),
		resigned: doc(resigned, group("DAGL", role("DAGL", "55555555555", "N")),
			group("STYR", role("LEDE", "55555555555", "J"), role("LEDE", "66666666666", "N"))),
	}
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kql := r.URL.Query().Get("kql")
		ids := []string{both, different, resigned}
		if strings.HasPrefix(kql, "organisasjonsnummer:(") {
			ids = strings.Split(strings.Trim(strings.TrimPrefix(kql, "organisasjonsnummer:"), "()"), " or ")
		}
		var docs []map[string]any
		for _, id := range ids {
			docs = append(docs, all[id])
		}
		tenortest.Respond(w, len(docs), docs...)
	})
	find := func(q OrganizationQuery) []Organization {
		t.Helper()
		v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), q, &bytes.Buffer{})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	// Only the organization where one person has both roles, and personRole
	// has both, in the order they were asked for.
	v := find(OrganizationQuery{Count: 3, PersonRoles: []string{"daglig-leder", "styreleder"}})
	if len(v) != 1 || v[0].OrganizationIdentifier != both || v[0].PersonRole != "daglig-leder,styreleder" || v[0].Person.PersonIdentifier != leader {
		t.Errorf("daglig-leder and styreleder: organizations = %+v", v)
	}
	v = find(OrganizationQuery{Count: 3, PersonRoles: []string{"styreleder", "daglig-leder"}})
	if len(v) != 1 || v[0].OrganizationIdentifier != both || v[0].PersonRole != "styreleder,daglig-leder" {
		t.Errorf("styreleder and daglig-leder: organizations = %+v", v)
	}

	// The same with --orgno.
	v = find(OrganizationQuery{OrganizationNumbers: []string{different, both, resigned}, PersonRoles: []string{"daglig-leder", "styreleder"}})
	if len(v) != 1 || v[0].OrganizationIdentifier != both || v[0].Person.PersonIdentifier != leader {
		t.Errorf("with organization numbers: organizations = %+v", v)
	}

	// One role works as before: all three have an active styreleder.
	v = find(OrganizationQuery{Count: 3, PersonRoles: []string{"styreleder"}})
	if len(v) != 3 || v[2].OrganizationIdentifier != resigned || v[2].PersonRole != "styreleder" || v[2].Person.PersonIdentifier != "66666666666" {
		t.Errorf("styreleder: organizations = %+v", v)
	}
}

// The roles are passed on to underenheter, which get the person from the
// hovedenhet, and to tilretteleggere. Their hovedenheter and tilretteleggere
// only have a daglig leder.
func TestFindOrganizationsWithPersonRolesPassedOn(t *testing.T) {
	for name, q := range map[string]OrganizationQuery{
		"subunits":        {Count: 3, Subunits: true},
		"tilretteleggere": {Count: 3, Role: "revisor"},
	} {
		c := tenortest.SubunitClient(t)
		if q.Role != "" {
			c = tenortest.AuditorClient(t)
		}
		q.PersonRoles = []string{"daglig-leder"}
		v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), q, &bytes.Buffer{})
		if err != nil || len(v) == 0 || v[0].PersonRole != "daglig-leder" {
			t.Errorf("%s with daglig-leder: organizations = %+v, err = %v", name, v, err)
		}
		q.PersonRoles = []string{"daglig-leder", "styreleder"}
		if v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), q, &bytes.Buffer{}); err != nil || len(v) != 0 {
			t.Errorf("%s with daglig-leder and styreleder: organizations = %+v, err = %v", name, v, err)
		}
	}
}

func TestPersonWithRoles(t *testing.T) {
	role := func(code, personIdentifier, fratraadt string) string {
		return fmt.Sprintf(`{"type":{"kode":%q},"person":{"foedselsnummer":%q},"fratraadt":%q}`, code, personIdentifier, fratraadt)
	}
	group := func(code string, roles ...string) string {
		return fmt.Sprintf(`{"type":{"kode":%q},"roller":[%s]}`, code, strings.Join(roles, ","))
	}
	const a, b, c = "11111111111", "22222222222", "33333333333"
	tests := []struct {
		name   string
		groups []string
		codes  []string
		want   string
	}{
		{"one role gives the first holder", []string{group("STYR", role("MEDL", a, "N"), role("MEDL", b, "N"))}, []string{"MEDL"}, a},
		{"one role skips a resigned holder", []string{group("STYR", role("MEDL", a, "J"), role("MEDL", b, "N"))}, []string{"MEDL"}, b},
		{"daglig leder and styreleder", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("MEDL", b, "N"), role("LEDE", a, "N"))},
			[]string{"DAGL", "LEDE"}, a},
		{"in any order", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("MEDL", b, "N"), role("LEDE", a, "N"))},
			[]string{"LEDE", "DAGL"}, a},
		{"no shared person", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("LEDE", b, "N"))}, []string{"DAGL", "LEDE"}, ""},
		{"resigned role does not count", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("LEDE", a, "J"), role("LEDE", b, "N"))},
			[]string{"DAGL", "LEDE"}, ""},
		// A role with several holders: the second styremedlem is the one who
		// is also signerer, whichever role comes first.
		{"second holder of the first role", []string{group("STYR", role("MEDL", a, "N"), role("MEDL", b, "N")), group("SIGN", role("SIGN", b, "N"))},
			[]string{"MEDL", "SIGN"}, b},
		{"second holder of the last role", []string{group("SIGN", role("SIGN", b, "N")), group("STYR", role("MEDL", a, "N"), role("MEDL", b, "N"))},
			[]string{"SIGN", "MEDL"}, b},
		{"resigned holder of both", []string{group("PROK", role("PROK", a, "J"), role("PROK", b, "N")), group("SIGN", role("SIGN", a, "N"), role("SIGN", b, "N"))},
			[]string{"PROK", "SIGN"}, b},
		{"three roles", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("LEDE", a, "N")), group("SIGN", role("SIGN", c, "N"), role("SIGN", a, "N"))},
			[]string{"DAGL", "LEDE", "SIGN"}, a},
		{"three roles, one missing", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("LEDE", a, "N")), group("SIGN", role("SIGN", c, "N"))},
			[]string{"DAGL", "LEDE", "SIGN"}, ""},
		{"no codes", []string{group("DAGL", role("DAGL", a, "N"))}, nil, ""},
	}
	for _, tt := range tests {
		var groups []rollegruppe
		if err := json.Unmarshal([]byte("["+strings.Join(tt.groups, ",")+"]"), &groups); err != nil {
			t.Fatal(err)
		}
		if got := personWithRoles(groups, tt.codes); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFindPersonRole(t *testing.T) {
	if r, err := FindPersonRole("styremedlem"); err != nil || r.Code != "MEDL" {
		t.Errorf("r = %+v, err = %v", r, err)
	}
	if _, err := FindPersonRole("MEDL"); !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "daglig-leder, innehaver, styreleder") {
		t.Errorf("err = %v", err)
	}
}

func TestFindOrganizationsWithOrganizationNumbers(t *testing.T) {
	c := tenortest.AuditorClient(t)
	// The revisor without a daglig leder and the organization number that
	// does not exist in Tenor are not included.
	q := OrganizationQuery{Count: 1, OrganizationNumbers: []string{tenortest.AuditorWithLeader2, tenortest.AuditorWithoutLeader, "999999999", tenortest.AuditorWithLeader}}
	v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), q, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 2 || v[0].OrganizationIdentifier != tenortest.AuditorWithLeader2 || v[1].OrganizationIdentifier != tenortest.AuditorWithLeader {
		t.Fatalf("organizations = %+v", v)
	}
}

// deletedRegister is a Register where 000000001 and its leader exist and
// 000000001 is deleted, 000000002 exists and is not deleted, and nothing else
// exists.
func deletedRegister(t *testing.T) *register.Client {
	return registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		var data []string
		for _, u := range registertest.ReadQuery(t, r) {
			switch id := u[strings.LastIndex(u, ":")+1:]; id {
			case "000000001":
				data = append(data, `{"partyUuid":"o-1","organizationIdentifier":"000000001","isDeleted":true,"deletedAt":"2026-01-27T23:00:00+00:00"}`)
			case "000000002":
				data = append(data, `{"partyUuid":"o-2","organizationIdentifier":"000000002"}`)
			case tenortest.LeaderSSN(1):
				data = append(data, `{"partyUuid":"p-1","personIdentifier":"`+id+`"}`)
			}
		}
		w.Write([]byte(`{"data":[` + strings.Join(data, ",") + `]}`))
	})
}

func TestFindOrganizationsDeleted(t *testing.T) {
	var kqls []string
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kqls = append(kqls, r.URL.Query().Get("kql"))
		// The organizations have no roles in Tenor, as deleted ones do not.
		// 000000003 does not exist in Register. The fake gives the same for
		// the search for deleted ones and for the sample.
		tenortest.Respond(w, 3,
			tenortest.BrregDoc("000000001", "SLETTET 1 AS", "", ""),
			tenortest.BrregDoc("000000002", "SLETTET 2 AS", "", ""),
			tenortest.BrregDoc("000000003", "SLETTET 3 AS", "", ""))
	})

	var log bytes.Buffer
	v, err := FindOrganizations(context.Background(), c, deletedRegister(t), OrganizationQuery{Count: 3, Deleted: true, Env: "tt02"}, &log)
	if err != nil {
		t.Fatal(err)
	}
	// Those that are deleted in Tenor, and a sample, since Register decides.
	if !slices.Contains(kqls, `(organisasjonsform.kode:"AS") AND (slettetIEnhetsregisteret:true)`) || !slices.Contains(kqls, `organisasjonsform.kode:"AS"`) {
		t.Errorf("kqls = %q", kqls)
	}
	// Only the organization that is deleted in Register too, without a person.
	if len(v) != 1 || v[0].OrganizationIdentifier != "000000001" || !v[0].IsDeleted || v[0].DeletedAt == "" ||
		v[0].Person.PartyUUID != "" || v[0].PersonRole != "" {
		t.Fatalf("organizations = %+v", v)
	}
	for _, want := range []string{
		"Register (tt02): 1 organizations from Tenor, or their person, hovedenhet or client, do not exist",
		"Register (tt02): 1 organizations from Tenor are not deleted in Register",
	} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log = %q, want %q", log.String(), want)
		}
	}

	// A leader is kept when Tenor and Register have it.
	c = tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		tenortest.Respond(w, 1, tenortest.BrregDoc("000000001", "SLETTET 1 AS", tenortest.LeaderSSN(1), ""))
	})
	v, err = FindOrganizations(context.Background(), c, deletedRegister(t), OrganizationQuery{Count: 1, Deleted: true}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].Person.PartyUUID != "p-1" || v[0].PersonRole != "daglig-leder" {
		t.Fatalf("with leader: organizations = %+v, err = %v", v, err)
	}

	// Deleted underenheter are kept without a hovedenhet in Register.
	kqls = nil
	c = tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kqls = append(kqls, r.URL.Query().Get("kql"))
		tenortest.Respond(w, 1, tenortest.SubunitDoc("000000001", "SLETTET 1", "999999999"))
	})
	v, err = FindOrganizations(context.Background(), c, deletedRegister(t), OrganizationQuery{Count: 1, Deleted: true, Subunits: true}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].OrganizationIdentifier != "000000001" || v[0].Hovedenhet != nil {
		t.Fatalf("underenheter: organizations = %+v, err = %v", v, err)
	}
	if !slices.Contains(kqls, `(organisasjonsform.kode:("BEDR" or "AAFY")) AND (slettetIEnhetsregisteret:true)`) || !slices.Contains(kqls, `organisasjonsform.kode:("BEDR" or "AAFY")`) {
		t.Errorf("underenheter: kqls = %q", kqls)
	}

	for _, q := range []OrganizationQuery{
		{Deleted: true, OrganizationNumbers: []string{"000000001"}},
		{Count: 1, Deleted: true, Role: "revisor"},
		{Count: 1, Deleted: true, PersonRoles: []string{"styreleder"}},
		{Count: 1, Deleted: true, MinSubunits: 2},
	} {
		if _, err := FindOrganizations(context.Background(), c, deletedRegister(t), q, &bytes.Buffer{}); !errors.Is(err, errs.Invalid) {
			t.Errorf("%+v: err = %v", q, err)
		}
	}
}

func TestFindOrganizationsLeavesOutDeleted(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		tenortest.Respond(w, 1, tenortest.BrregDoc("000000001", "SLETTET 1 AS", tenortest.LeaderSSN(1), ""))
	})
	var log bytes.Buffer
	v, err := FindOrganizations(context.Background(), c, deletedRegister(t), OrganizationQuery{Count: 1, Env: "tt02"}, &log)
	if err != nil || len(v) != 0 || !strings.Contains(log.String(), "Register (tt02): 1 organizations from Tenor are deleted in Register and were replaced") {
		t.Fatalf("organizations = %+v, err = %v, log = %q", v, err, log.String())
	}

	// Given organizations are fetched even when they are deleted.
	v, err = FindOrganizations(context.Background(), c, deletedRegister(t), OrganizationQuery{OrganizationNumbers: []string{"000000001"}}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || !v[0].IsDeleted {
		t.Fatalf("orgno: organizations = %+v, err = %v", v, err)
	}
}

func TestOrganizationKQL(t *testing.T) {
	for _, tt := range []struct {
		unitTypes []string
		want      string
	}{
		{nil, `organisasjonsform.kode:"AS"`},
		{[]string{"enk"}, `organisasjonsform.kode:"ENK"`},
		{[]string{"ENK", "NUF"}, `organisasjonsform.kode:("ENK" or "NUF")`},
	} {
		if got := OrganizationKQL(tt.unitTypes); got != tt.want {
			t.Errorf("%v: got %q, want %q", tt.unitTypes, got, tt.want)
		}
	}
}

func TestOrganizationQueryKQL(t *testing.T) {
	for _, tt := range []struct {
		q    OrganizationQuery
		want string
	}{
		{OrganizationQuery{}, `organisasjonsform.kode:"AS"`},
		{OrganizationQuery{MinSubunits: 2}, `(organisasjonsform.kode:"AS") AND (antallUnderenheter>=2)`},
		// Hovedenheter must have at least one underenhet.
		{OrganizationQuery{Subunits: true}, `(organisasjonsform.kode:"AS") AND (antallUnderenheter>=1)`},
		{OrganizationQuery{Subunits: true, MinSubunits: 3, UnitTypes: []string{"enk"}}, `(organisasjonsform.kode:"ENK") AND (antallUnderenheter>=3)`},
		// The deleted ones are checked in Register among these.
		{OrganizationQuery{Deleted: true, UnitTypes: []string{"as", "enk"}}, `organisasjonsform.kode:("AS" or "ENK")`},
		{OrganizationQuery{Deleted: true, Subunits: true}, `organisasjonsform.kode:("BEDR" or "AAFY")`},
	} {
		if got := tt.q.KQL(); got != tt.want {
			t.Errorf("%+v: got %q, want %q", tt.q, got, tt.want)
		}
	}
}

func TestOrganizationQueryTenorDeletedKQL(t *testing.T) {
	if got := (OrganizationQuery{Deleted: true, Subunits: true}).TenorDeletedKQL(); got != `(organisasjonsform.kode:("BEDR" or "AAFY")) AND (slettetIEnhetsregisteret:true)` {
		t.Errorf("got %q", got)
	}
}

func TestFindUnitType(t *testing.T) {
	if code, err := FindUnitType("esek"); err != nil || code != "ESEK" {
		t.Errorf("code = %q, err = %v", code, err)
	}
	if code, err := FindUnitType("sær"); err != nil || code != "SÆR" {
		t.Errorf("code = %q, err = %v", code, err)
	}
	// Underenheter are fetched with Subunits.
	if _, err := FindUnitType("BEDR"); !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "AS, ASA, BA") {
		t.Errorf("err = %v", err)
	}
}

func TestLeader(t *testing.T) {
	parse := func(s string) []rollegruppe {
		var g []rollegruppe
		if err := json.Unmarshal([]byte(s), &g); err != nil {
			t.Fatal(err)
		}
		return g
	}
	const board = `{"type":{"kode":"STYR"},"roller":[
		{"type":{"kode":"MEDL"},"person":{"foedselsnummer":"11111111111"}},
		{"type":{"kode":"LEDE"},"person":{"foedselsnummer":"55555555555"},"fratraadt":"N"}]}`
	dagl := func(personIdentifier string) string {
		return `{"type":{"kode":"DAGL"},"roller":[{"type":{"kode":"DAGL"},"person":{"foedselsnummer":"` + personIdentifier + `"},"fratraadt":"N"}]}`
	}
	tests := []struct {
		name, unitType, groups, want, code string
	}{
		{"DAGL", "AS", `[` + dagl("22222222222") + `]`, "22222222222", "DAGL"},
		{"INNH", "ENK", `[{"type":{"kode":"INNH"},"roller":[{"type":{"kode":"INNH"},"person":{"foedselsnummer":"33333333333"}}]}]`, "33333333333", "INNH"},
		{"DAGL before INNH", "ENK",
			`[{"type":{"kode":"INNH"},"roller":[{"type":{"kode":"INNH"},"person":{"foedselsnummer":"33333333333"}}]},` + dagl("22222222222") + `]`, "22222222222", "DAGL"},
		{"resigned is skipped", "AS",
			`[{"type":{"kode":"DAGL"},"roller":[{"type":{"kode":"DAGL"},"person":{"foedselsnummer":"44444444444"},"fratraadt":"J"},
			                                     {"type":{"kode":"DAGL"},"person":{"foedselsnummer":"22222222222"},"fratraadt":"N"}]}]`, "22222222222", "DAGL"},
		{"empty person is skipped", "AS", `[{"type":{"kode":"DAGL"},"roller":[{"type":{"kode":"DAGL"},"person":{},"fritekst":[]}]}]`, "", ""},
		{"styreleder in BRL", "BRL", `[` + board + `]`, "55555555555", "LEDE"},
		{"styreleder in ESEK", "ESEK", `[` + board + `]`, "55555555555", "LEDE"},
		{"DAGL before styreleder", "BRL", `[` + board + `,` + dagl("22222222222") + `]`, "22222222222", "DAGL"},
		{"only board in AS", "AS", `[` + board + `]`, "", ""},
		// A konkursbo has the bostyrer, and the konkursdebitor, which is an
		// organization.
		{"bostyrer in KBO", "KBO", `[{"type":{"kode":"BOBE"},"roller":[{"type":{"kode":"BOBE"},"person":{"foedselsnummer":"66666666666"},"fratraadt":"N"}]},
			{"type":{"kode":"KDEB"},"roller":[{"type":{"kode":"KDEB"},"virksomhet":{"organisasjonsnummer":"900000004"}}]}]`, "66666666666", "BOBE"},
		{"no bostyrer in AS", "AS", `[{"type":{"kode":"BOBE"},"roller":[{"type":{"kode":"BOBE"},"person":{"foedselsnummer":"66666666666"}}]}]`, "", ""},
		{"bestyrende reder in PRE", "PRE", `[` + dagl("22222222222") + `,{"type":{"kode":"BEST"},"roller":[{"type":{"kode":"BEST"},"person":{"foedselsnummer":"88888888888"},"fratraadt":"N"}]}]`, "88888888888", "BEST"},
		// A bestyrende reder that is an organization has no fødselsnummer.
		{"DAGL when the bestyrende reder is an organization", "PRE", `[{"type":{"kode":"BEST"},"roller":[{"type":{"kode":"BEST"},"virksomhet":{"organisasjonsnummer":"900000005"}}]},` + dagl("22222222222") + `]`, "22222222222", "DAGL"},
		{"no bestyrende reder in AS", "AS", `[{"type":{"kode":"BEST"},"roller":[{"type":{"kode":"BEST"},"person":{"foedselsnummer":"88888888888"}}]}]`, "", ""},
		{"no roles", "AS", `[]`, "", ""},
	}
	for _, tt := range tests {
		if personIdentifier, code := leader(tt.unitType, parse(tt.groups)); personIdentifier != tt.want || code != tt.code {
			t.Errorf("%s: got %q (%s), want %q (%s)", tt.name, personIdentifier, code, tt.want, tt.code)
		}
	}

	// With a chosen role the role code is used, whatever the role group.
	if personIdentifier := personWithRole(parse(`[`+board+`]`), "MEDL"); personIdentifier != "11111111111" {
		t.Errorf("styremedlem: %q", personIdentifier)
	}
}

func TestToOrganizationCandidate(t *testing.T) {
	// Organization number from kildedata when the id is missing.
	k, ok := toOrganizationCandidate(tenor.Metadata{Kildedata: `{"organisasjonsnummer":"123456789","navn":"X AS"}`}, nil)
	if !ok || k.organizationIdentifier != "123456789" || k.person != "" || k.kildedata == nil {
		t.Errorf("k = %+v, ok = %v", k, ok)
	}
	// With a person role the person is the one with the role, and the role
	// gets the name from Access Management.
	source := `{"organisasjonsnummer":"123456789","rollegrupper":[{"type":{"kode":"STYR"},"roller":[{"type":{"kode":"NEST"},"person":{"foedselsnummer":"77777777777"}}]}]}`
	nest, _ := FindPersonRole("nestleder")
	if k, _ := toOrganizationCandidate(tenor.Metadata{Kildedata: source}, []PersonRole{nest}); k.person != "77777777777" || k.personRole != "nestleder" {
		t.Errorf("nestleder: %+v", k)
	}
	// Invalid kildedata, but a valid id.
	k, ok = toOrganizationCandidate(tenor.Metadata{ID: "123456789", Kildedata: "not json"}, nil)
	if !ok || k.organizationIdentifier != "123456789" || k.kildedata != nil {
		t.Errorf("invalid kildedata: %+v", k)
	}
	if _, ok := toOrganizationCandidate(tenor.Metadata{ID: "01010112345"}, nil); ok {
		t.Error("fødselsnummer was accepted as organization number")
	}

	// Underenhet: the hovedenhet from the role, otherwise from
	// underenhet.hovedenhet, and no person.
	for name, tt := range map[string]struct{ source, want string }{
		"role": {`{"organisasjonsnummer":"800000001","organisasjonsform":{"kode":"AAFY"},"underenhet":{"hovedenhet":"900000009"},
			"rollegrupper":[{"type":{"kode":"AAFY"},"roller":[{"type":{"kode":"AAFY"},"virksomhet":{"organisasjonsnummer":"900000001"}}]}]}`, "900000001"},
		"field only": {`{"organisasjonsnummer":"800000001","organisasjonsform":{"kode":"BEDR"},"underenhet":{"hovedenhet":"900000002"}}`, "900000002"},
		// An ADOS unit has the hovedenhet in the role ADOS only, and a
		// kontaktperson who is not used.
		"ADOS": {`{"organisasjonsnummer":"800000001","organisasjonsform":{"kode":"ADOS"},"underenhet":{},
			"rollegrupper":[{"type":{"kode":"ADOS"},"roller":[{"type":{"kode":"ADOS"},"virksomhet":{"organisasjonsnummer":"900000003"}}]},
			{"type":{"kode":"KONT"},"roller":[{"type":{"kode":"KONT"},"person":{"foedselsnummer":"77777777777"}}]}]}`, "900000003"},
		"none": {`{"organisasjonsnummer":"800000001","organisasjonsform":{"kode":"BEDR"}}`, ""},
	} {
		k, ok := toOrganizationCandidate(tenor.Metadata{Kildedata: tt.source}, nil)
		if !ok || k.hovedenhet != tt.want || k.person != "" || k.hasPersonOrHovedenhet() != (tt.want != "") {
			t.Errorf("%s: k = %+v", name, k)
		}
	}
}

// The count comes from a flag or a query parameter, so it is limited before
// anything is fetched or allocated.
func TestFindPersonsAndOrganizationsLimitCount(t *testing.T) {
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Tenor was called: %s", r.URL)
	})
	reg := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Register was called: %s", r.URL)
	})
	tooMany := make([]string, MaxCount+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("%09d", i+1)
	}

	for _, count := range []int{0, -1, MaxCount + 1, math.MaxInt} {
		_, err := FindPersons(context.Background(), c, reg, "", false, count, "at23", &bytes.Buffer{})
		if !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "count must be between 1 and 1000") {
			t.Errorf("persons, count %d: err = %v", count, err)
		}
		_, err = FindOrganizations(context.Background(), c, reg, OrganizationQuery{Count: count, Env: "at23"}, &bytes.Buffer{})
		if !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "count must be between 1 and 1000") {
			t.Errorf("organizations, count %d: err = %v", count, err)
		}
	}

	// One organization per organization number, so the list is limited too.
	_, err := FindOrganizations(context.Background(), c, reg, OrganizationQuery{OrganizationNumbers: tooMany, Env: "at23"}, &bytes.Buffer{})
	if !errors.Is(err, errs.Invalid) {
		t.Errorf("1001 organization numbers: err = %v", err)
	}
}
