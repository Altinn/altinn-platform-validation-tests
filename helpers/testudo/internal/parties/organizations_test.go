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
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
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
	v, err := fetchOrganizations(context.Background(), c, OrganizationKQL(nil), personRoleFilter{}, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 2 || v[0].organizationIdentifier != "000000001" || v[0].person != tenortest.LeaderSSN(1) || v[0].doc == nil {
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

	v, err := fetchOrganizations(context.Background(), c, OrganizationKQL(nil), personRoleFilter{}, 4)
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
	v, err := fetchOrganizations(context.Background(), c, OrganizationKQL(nil), personRoleFilter{}, 10)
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
			{"partyUuid":"o-1","partyId":601,"partyType":"organization","organizationIdentifier":"000000001"},
			{"partyUuid":"p-1","partyId":701,"partyType":"person","personIdentifier":"%s"},
			{"partyUuid":"p-2","partyId":702,"partyType":"person","personIdentifier":"%s"}]}`,
			tenortest.LeaderSSN(1), tenortest.LeaderSSN(2))
	})

	var log bytes.Buffer
	v, err := FindOrganizations(context.Background(), c, reg, OrganizationQuery{Count: 2, Env: "at22"}, &log)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].Party.OrganizationIdentifier != "000000001" || v[0].Party.PartyUUID != "o-1" || v[0].Enhet == nil ||
		personRoleOf(v[0]) != "daglig-leder" || personOf(v[0]).Party.PersonIdentifier != tenortest.LeaderSSN(1) || personOf(v[0]).Party.PartyID != 701 {
		t.Fatalf("organizations = %+v", v)
	}
	if !strings.Contains(log.String(), "Register (at22): 1 organizations from Tenor, or the parties in their externalRoles, do not exist") {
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
	if len(v) != 1 || v[0].Party.OrganizationIdentifier != tenortest.SubunitWithLeader {
		t.Fatalf("organizations = %+v", v)
	}
	// The underenhet has the role hovedenhet to its hovedenhet, which has the
	// role to the person.
	if u := v[0]; hovedenhetOf(u) == nil || hovedenhetOf(u).Party.OrganizationIdentifier != tenortest.MainUnitWithLeader ||
		u.ExternalRoles[0].Role.Identifier != "hovedenhet" || len(u.ExternalRoles) != 1 ||
		personOf(u).Party.PersonIdentifier != tenortest.MainUnitLeader || personRoleOf(u) != "daglig-leder" || u.Enhet == nil {
		t.Errorf("underenhet = %+v, hovedenhet = %+v", u, hovedenhetOf(u))
	}

	// Hovedenheter with at least two underenheter: only the one with a daglig
	// leder.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, Subunits: true, MinSubunits: 2}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || hovedenhetOf(v[0]) == nil || hovedenhetOf(v[0]).Party.OrganizationIdentifier != tenortest.MainUnitWithLeader {
		t.Fatalf("at least two: organizations = %+v, err = %v", v, err)
	}
	if v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, Subunits: true, MinSubunits: 3}, &bytes.Buffer{}); err != nil || len(v) != 0 {
		t.Fatalf("at least three: organizations = %+v, err = %v", v, err)
	}

	// Without Subunits the hovedenhet itself is fetched.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, MinSubunits: 2}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].Party.OrganizationIdentifier != tenortest.MainUnitWithLeader || hovedenhetOf(v[0]) != nil {
		t.Fatalf("hovedenheter with at least two: organizations = %+v, err = %v", v, err)
	}

	// Underenheter of ENK.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 3, Subunits: true, UnitTypes: []string{"enk"}}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || v[0].Party.OrganizationIdentifier != tenortest.SubunitOfENK ||
		personRoleOf(v[0]) != "innehaver" || personOf(v[0]).Party.PersonIdentifier != tenortest.MainUnitOwner {
		t.Fatalf("of ENK: organizations = %+v, err = %v", v, err)
	}

	// Without Subunits, underenheter are not fetched.
	if kql := OrganizationKQL(nil); strings.Contains(kql, "BEDR") {
		t.Errorf("kql = %q", kql)
	}

	// It also works with --orgno, whatever the organisasjonsform of the
	// hovedenhet.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{OrganizationNumbers: []string{tenortest.SubunitWithLeader2}}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || hovedenhetOf(v[0]) == nil || hovedenhetOf(v[0]).Party.OrganizationIdentifier != tenortest.MainUnitWithLeader {
		t.Fatalf("with organization number: organizations = %+v, err = %v", v, err)
	}

	// The hovedenhet must exist in Register.
	withoutHovedenhet := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		var data []string
		for _, u := range registertest.ReadQuery(t, r) {
			id := u[strings.LastIndex(u, ":")+1:]
			switch {
			case strings.HasSuffix(u, ":"+tenortest.MainUnitWithLeader):
			case strings.Contains(u, ":person:"):
				data = append(data, `{"partyUuid":"x","partyType":"person","personIdentifier":"`+id+`"}`)
			default:
				data = append(data, `{"partyUuid":"x","partyType":"organization","organizationIdentifier":"`+id+`"}`)
			}
		}
		w.Write([]byte(`{"data":[` + strings.Join(data, ",") + `]}`))
	})
	var log bytes.Buffer
	v, err = FindOrganizations(context.Background(), c, withoutHovedenhet, OrganizationQuery{Count: 3, Subunits: true, Env: "at23"}, &log)
	if err != nil || len(v) != 0 || !strings.Contains(log.String(), "1 organizations from Tenor, or the parties in their externalRoles, do not exist") {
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
	if len(v) != 1 || v[0].Party.OrganizationIdentifier != adosWithLeader {
		t.Fatalf("organizations = %+v", v)
	}
	if u := v[0]; hovedenhetOf(u) == nil || hovedenhetOf(u).Party.OrganizationIdentifier != kommuneWithLeader ||
		u.ExternalRoles[0].Role.Identifier != "administrativ-enhet-offentlig-sektor" ||
		personOf(u).Party.PersonIdentifier != kommuneLeader || personRoleOf(u) != "daglig-leder" {
		t.Errorf("ADOS unit = %+v, hovedenhet = %+v", u, hovedenhetOf(u))
	}

	// The same with --orgno.
	v, err = FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{OrganizationNumbers: []string{adosWithLeader}}, &bytes.Buffer{})
	if err != nil || len(v) != 1 || hovedenhetOf(v[0]) == nil || hovedenhetOf(v[0]).Party.OrganizationIdentifier != kommuneWithLeader {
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
	if len(v) != 3 || v[2].Party.OrganizationIdentifier != "000000003" || personRoleOf(v[2]) != "styreleder" ||
		personOf(v[2]).Party.PersonIdentifier != tenortest.ChairSSN(3) {
		t.Fatalf("organizations = %+v", v)
	}

	if _, err := FindOrganizations(context.Background(), c, registertest.Echo(t), OrganizationQuery{Count: 1, PersonRoles: []string{"styrekaptein"}}, &bytes.Buffer{}); !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "unknown") {
		t.Errorf("unknown person role: err = %v", err)
	}
}

// Without unit types, person roles search the unit types that have them.
func TestFindOrganizationsWithPersonRoleOfAnyUnitType(t *testing.T) {
	var kqls []string
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kqls = append(kqls, r.URL.Query().Get("kql"))
		w.Write(tenortest.BrregResponse(t, 3, 1, 1, 4))
	})
	find := func(q OrganizationQuery) error {
		kqls = nil
		_, err := FindOrganizations(context.Background(), c, registertest.Echo(t), q, &bytes.Buffer{})
		return err
	}

	if err := find(OrganizationQuery{Count: 1, PersonRoles: []string{"bostyrer"}}); err != nil {
		t.Fatal(err)
	}
	if want := `organisasjonsform.kode:"KBO"`; len(kqls) == 0 || kqls[0] != want {
		t.Errorf("bostyrer: kql = %q, want %q", kqls, want)
	}

	// No unit type has a bostyrer who is also styreleder, so Tenor is not
	// searched.
	err := find(OrganizationQuery{Count: 1, PersonRoles: []string{"bostyrer", "styreleder"}})
	if !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "no unit type has all of bostyrer, styreleder") || len(kqls) > 0 {
		t.Errorf("bostyrer and styreleder: err = %v, kql = %q", err, kqls)
	}
	// With a unit type, it is searched as asked.
	if err := find(OrganizationQuery{Count: 1, UnitTypes: []string{"as"}, PersonRoles: []string{"bostyrer", "styreleder"}}); err != nil {
		t.Fatal(err)
	}
	if want := `organisasjonsform.kode:"AS"`; len(kqls) == 0 || kqls[0] != want {
		t.Errorf("with a unit type: kql = %q, want %q", kqls, want)
	}
}

func TestUnitTypesWithPersonRoles(t *testing.T) {
	// Only a konkursbo has a bostyrer.
	if got := UnitTypesWithPersonRoles([]string{"bostyrer"}); !slices.Equal(got, []string{"KBO"}) {
		t.Errorf("bostyrer: got %v", got)
	}
	if got := UnitTypesWithPersonRoles([]string{"bostyrer", "styreleder"}); len(got) != 0 {
		t.Errorf("bostyrer and styreleder: got %v", got)
	}
	// ADOS has a kontaktperson in PersonRolesByUnitType, but in its
	// hovedenhet, so it is left out. ENK has none.
	got := UnitTypesWithPersonRoles([]string{"kontaktperson"})
	if !slices.Contains(got, "AS") || !slices.Contains(got, "NUF") || slices.Contains(got, "ADOS") || slices.Contains(got, "ENK") {
		t.Errorf("kontaktperson: got %v", got)
	}
	// Every unit type found has all the roles, in the order of UnitTypes.
	roles := []string{"styreleder", "prokurist"}
	got = UnitTypesWithPersonRoles(roles)
	if len(got) == 0 || !slices.IsSortedFunc(got, func(a, b string) int { return slices.Index(UnitTypes, a) - slices.Index(UnitTypes, b) }) {
		t.Errorf("styreleder and prokurist: got %v", got)
	}
	for _, unitType := range got {
		if !slices.Contains(PersonRolesByUnitType[unitType], "styreleder") || !slices.Contains(PersonRolesByUnitType[unitType], "prokurist") {
			t.Errorf("styreleder and prokurist: %s has %v", unitType, PersonRolesByUnitType[unitType])
		}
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
	if len(v) != 1 || v[0].Party.OrganizationIdentifier != both || personRoleOf(v[0]) != "daglig-leder,styreleder" || personOf(v[0]).Party.PersonIdentifier != leader {
		t.Errorf("daglig-leder and styreleder: organizations = %+v", v)
	}
	v = find(OrganizationQuery{Count: 3, PersonRoles: []string{"styreleder", "daglig-leder"}})
	if len(v) != 1 || v[0].Party.OrganizationIdentifier != both || personRoleOf(v[0]) != "styreleder,daglig-leder" {
		t.Errorf("styreleder and daglig-leder: organizations = %+v", v)
	}

	// The same with --orgno.
	v = find(OrganizationQuery{OrganizationNumbers: []string{different, both, resigned}, PersonRoles: []string{"daglig-leder", "styreleder"}})
	if len(v) != 1 || v[0].Party.OrganizationIdentifier != both || personOf(v[0]).Party.PersonIdentifier != leader {
		t.Errorf("with organization numbers: organizations = %+v", v)
	}

	// One role works as before: all three have an active styreleder.
	v = find(OrganizationQuery{Count: 3, PersonRoles: []string{"styreleder"}})
	if len(v) != 3 || v[2].Party.OrganizationIdentifier != resigned || personRoleOf(v[2]) != "styreleder" || personOf(v[2]).Party.PersonIdentifier != "66666666666" {
		t.Errorf("styreleder: organizations = %+v", v)
	}
}

// The roles are passed on to underenheter, which get the person from the
// hovedenhet, and to organization role holders. Their hovedenheter and the enheter
// they hold the role in only have a daglig leder.
func TestFindOrganizationsWithPersonRolesPassedOn(t *testing.T) {
	for name, q := range map[string]OrganizationQuery{
		"subunits":                  {Count: 3, Subunits: true},
		"organization role holders": {Count: 3, OrganizationRole: "revisor"},
	} {
		c := tenortest.SubunitClient(t)
		if q.OrganizationRole != "" {
			c = tenortest.AuditorClient(t)
		}
		q.PersonRoles = []string{"daglig-leder"}
		v, err := FindOrganizations(context.Background(), c, registertest.Echo(t), q, &bytes.Buffer{})
		if err != nil || len(v) == 0 || personRoleOf(v[0]) != "daglig-leder" {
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
		var groups []brreg.Rollegruppe
		if err := json.Unmarshal([]byte("["+strings.Join(tt.groups, ",")+"]"), &groups); err != nil {
			t.Fatal(err)
		}
		if got := personWithRoles(groups, tt.codes, false); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}

	// With exact, the person has no other roles.
	exactTests := []struct {
		name   string
		groups []string
		codes  []string
		want   string
	}{
		{"only the role", []string{group("KONT", role("KONT", a, "N"))}, []string{"KONT"}, a},
		{"another role", []string{group("DAGL", role("DAGL", a, "N")), group("KONT", role("KONT", a, "N"))}, []string{"KONT"}, ""},
		{"the second holder has no other role", []string{group("DAGL", role("DAGL", a, "N")), group("KONT", role("KONT", a, "N"), role("KONT", b, "N"))},
			[]string{"KONT"}, b},
		{"two roles and no others", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("LEDE", a, "N"), role("MEDL", b, "N"))},
			[]string{"DAGL", "LEDE"}, a},
		{"two roles and a third", []string{group("DAGL", role("DAGL", a, "N")), group("STYR", role("LEDE", a, "N")), group("SIGN", role("SIGN", a, "N"))},
			[]string{"DAGL", "LEDE"}, ""},
		{"a role that is not a person role counts", []string{group("KONT", role("KONT", a, "N")), group("MVAG", role("MVAG", a, "N"))}, []string{"KONT"}, ""},
		{"a resigned role does not count", []string{group("DAGL", role("DAGL", a, "J")), group("KONT", role("KONT", a, "N"))}, []string{"KONT"}, a},
		{"the same role in two groups", []string{group("KONT", role("KONT", a, "N")), group("KONT", role("KONT", a, "N"))}, []string{"KONT"}, a},
	}
	for _, tt := range exactTests {
		var groups []brreg.Rollegruppe
		if err := json.Unmarshal([]byte("["+strings.Join(tt.groups, ",")+"]"), &groups); err != nil {
			t.Fatal(err)
		}
		if got := personWithRoles(groups, tt.codes, true); got != tt.want {
			t.Errorf("exact, %s: got %q, want %q", tt.name, got, tt.want)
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

func TestFindOrganizationsWithOrganizationRole(t *testing.T) {
	q := OrganizationQuery{Count: 1, OrganizationRole: "revisor"}
	v, err := FindOrganizations(context.Background(), tenortest.AuditorClient(t), registertest.Echo(t), q, &bytes.Buffer{})
	if err != nil || len(v) != 1 {
		t.Fatalf("organizations = %+v, err = %v", v, err)
	}
	// The revisor has its daglig leder first, then the role revisor from the
	// client with a leader, which has the role to its daglig leder.
	o := v[0]
	role, client := roleFromOf(o)
	if o.Party.OrganizationIdentifier != tenortest.AuditorWithLeader || len(o.ExternalRoles) != 2 ||
		personRoleOf(o) != "daglig-leder" || personOf(o).Party.PersonIdentifier != "10000000001" ||
		role != "revisor" || o.ExternalRoles[1].Role.URN != "urn:altinn:external-role:ccr:revisor" || o.ExternalRoles[1].To != nil {
		t.Fatalf("revisor = %+v", o)
	}
	if client.Enhet == nil || client.Organisasjonsnummer != "100000012" || client.Party.OrganizationIdentifier != "100000012" ||
		personRoleOf(*client) != "daglig-leder" || personOf(*client).Party.PersonIdentifier != "10000000012" {
		t.Errorf("client = %+v", client)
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
	if len(v) != 2 || v[0].Party.OrganizationIdentifier != tenortest.AuditorWithLeader2 || v[1].Party.OrganizationIdentifier != tenortest.AuditorWithLeader {
		t.Fatalf("organizations = %+v", v)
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
		// Without unit types, the unit types that have the person roles.
		{OrganizationQuery{PersonRoles: []string{"bostyrer"}}, `organisasjonsform.kode:"KBO"`},
		{OrganizationQuery{PersonRoles: []string{"bostyrer"}, Subunits: true}, `(organisasjonsform.kode:"KBO") AND (antallUnderenheter>=1)`},
		{OrganizationQuery{PersonRoles: []string{"bostyrer"}, UnitTypes: []string{"as"}}, `organisasjonsform.kode:"AS"`},
	} {
		if got := tt.q.KQL(); got != tt.want {
			t.Errorf("%+v: got %q, want %q", tt.q, got, tt.want)
		}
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

// TestUnitTypeNames checks that every unit type has a name, and that there
// are no names for others.
func TestUnitTypeNames(t *testing.T) {
	for _, unitType := range UnitTypes {
		if UnitTypeNames[unitType] == "" {
			t.Errorf("%s has no name", unitType)
		}
	}
	if len(UnitTypeNames) != len(UnitTypes) {
		t.Errorf("%d names for %d unit types", len(UnitTypeNames), len(UnitTypes))
	}
}

func TestLeader(t *testing.T) {
	parse := func(s string) []brreg.Rollegruppe {
		var g []brreg.Rollegruppe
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
	k, ok := toOrganizationCandidate(tenor.Metadata{Kildedata: `{"organisasjonsnummer":"123456789","navn":"X AS"}`}, personRoleFilter{})
	if !ok || k.organizationIdentifier != "123456789" || k.person != "" || k.doc == nil {
		t.Errorf("k = %+v, ok = %v", k, ok)
	}
	// With a person role the person is the one with the role, and the role
	// gets the name from Access Management.
	source := `{"organisasjonsnummer":"123456789","rollegrupper":[{"type":{"kode":"STYR"},"roller":[{"type":{"kode":"NEST"},"person":{"foedselsnummer":"77777777777"}}]}]}`
	nest, _ := FindPersonRole("nestleder")
	if k, _ := toOrganizationCandidate(tenor.Metadata{Kildedata: source}, personRoleFilter{roles: []PersonRole{nest}}); k.person != "77777777777" || k.personRole != "nestleder" {
		t.Errorf("nestleder: %+v", k)
	}
	// Invalid kildedata, but a valid id.
	k, ok = toOrganizationCandidate(tenor.Metadata{ID: "123456789", Kildedata: "not json"}, personRoleFilter{})
	if !ok || k.organizationIdentifier != "123456789" || k.doc != nil {
		t.Errorf("invalid kildedata: %+v", k)
	}
	if _, ok := toOrganizationCandidate(tenor.Metadata{ID: "01010112345"}, personRoleFilter{}); ok {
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
		k, ok := toOrganizationCandidate(tenor.Metadata{Kildedata: tt.source}, personRoleFilter{})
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

func TestFindOrganizationsExactWithoutPersonRoles(t *testing.T) {
	_, err := FindOrganizations(context.Background(), nil, nil, OrganizationQuery{Count: 1, ExactPersonRoles: true}, &bytes.Buffer{})
	if !errors.Is(err, errs.Invalid) {
		t.Errorf("err = %v", err)
	}
}

// personRoleOf gives the roles an organization has to its person,
// comma-separated, or for an underenhet those of its hovedenhet.
func personRoleOf(o Organization) string {
	var identifiers []string
	for _, r := range o.ExternalRoles {
		switch to := r.To.(type) {
		case *Person:
			identifiers = append(identifiers, r.Role.Identifier)
		case *Organization:
			return personRoleOf(*to)
		}
	}
	return strings.Join(identifiers, ",")
}

// personOf gives the person an organization has its roles to, or for an
// underenhet its hovedenhet's, or an empty person when there is none.
func personOf(o Organization) *Person {
	for _, r := range o.ExternalRoles {
		switch to := r.To.(type) {
		case *Person:
			return to
		case *Organization:
			return personOf(*to)
		}
	}
	return &Person{Party: &register.Person{}}
}

// hovedenhetOf gives the hovedenhet of an underenhet, or nil.
func hovedenhetOf(o Organization) *Organization {
	for _, r := range o.ExternalRoles {
		if to, ok := r.To.(*Organization); ok {
			return to
		}
	}
	return nil
}

// roleFromOf gives the role assigned to an organization from another enhet,
// and that enhet, or nil.
func roleFromOf(o Organization) (string, *Organization) {
	for _, r := range o.ExternalRoles {
		if from, ok := r.From.(*Organization); ok {
			return r.Role.Identifier, from
		}
	}
	return "", nil
}
