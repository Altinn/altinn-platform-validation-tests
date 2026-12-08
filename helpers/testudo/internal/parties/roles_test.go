package parties

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

func TestFetchTilretteleggere(t *testing.T) {
	c := tenortest.AuditorClient(t)
	revisor, _ := FindRole("revisor")

	v, err := fetchTilretteleggere(context.Background(), c, revisor, nil, 5)
	if err != nil {
		t.Fatal(err)
	}
	// The revisor without a daglig leder is filtered out, and the order is
	// kept.
	if len(v) != 2 || v[0].organizationIdentifier != tenortest.AuditorWithLeader || v[1].organizationIdentifier != tenortest.AuditorWithLeader2 {
		t.Fatalf("v = %+v", v)
	}
	if v[0].role != "revisor" || v[0].person != "10000000001" {
		t.Errorf("first = %+v", v[0])
	}
	// Each keeps a client it was found through, one with a leader when there
	// is one, and the client's leader.
	if v[0].client != "100000012" || v[0].clientPerson != "10000000012" || v[0].clientPersonRole != "daglig-leder" {
		t.Errorf("first client = %q, %q, %q", v[0].client, v[0].clientPerson, v[0].clientPersonRole)
	}
	if v[1].client != "100000031" || v[1].clientPerson != "10000000031" {
		t.Errorf("second client = %q, %q", v[1].client, v[1].clientPerson)
	}

	v, _ = fetchTilretteleggere(context.Background(), c, revisor, nil, 1)
	if len(v) != 1 || v[0].organizationIdentifier != tenortest.AuditorWithLeader {
		t.Errorf("with count 1: %+v", v)
	}
}

func TestFindRole(t *testing.T) {
	if r, err := FindRole("regnskapsfoerer"); err != nil || r.Code != "REGN" || r.Field != "regnskapsfoerereOrgnr" {
		t.Errorf("r = %+v, err = %v", r, err)
	}
	if _, err := FindRole("advokat"); !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "revisor, regnskapsfoerer, forretningsfoerer") {
		t.Errorf("err = %v", err)
	}
}

func TestClientKQL(t *testing.T) {
	revisor, _ := FindRole("revisor")
	if got := revisor.ClientKQL(); got != "revisorerOrgnr:*" {
		t.Errorf("revisor: %s", got)
	}
	// Without a field, the clients are searched by unit type.
	eierkommune, _ := FindRole("eierkommune")
	if got, want := eierkommune.ClientKQL(), OrganizationKQL([]string{"KF", "FKF"}); got != want {
		t.Errorf("eierkommune: %s, want %s", got, want)
	}
}

func TestRoles(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Roles {
		if seen[r.Name] {
			t.Errorf("%s is there twice", r.Name)
		}
		seen[r.Name] = true
		// A role has a field on the client or unit types, not both.
		if r.Code == "" || (r.Field == "") == (len(r.UnitTypes) == 0) {
			t.Errorf("%+v", r)
		}
		for _, u := range r.UnitTypes {
			if !slices.Contains(UnitTypes, u) {
				t.Errorf("%s: unknown unit type %s", r.Name, u)
			}
		}
	}
}

func TestTilretteleggerFromClient(t *testing.T) {
	md := func(groups string) tenor.Metadata {
		return tenor.Metadata{Kildedata: `{"rollegrupper":` + groups + `}`}
	}
	tests := []struct {
		name, groups, code, want string
	}{
		{"REVI", `[{"type":{"kode":"REVI"},"roller":[{"virksomhet":{"organisasjonsnummer":"123456789"}}]}]`, "REVI", "123456789"},
		{"wrong code", `[{"type":{"kode":"REGN"},"roller":[{"virksomhet":{"organisasjonsnummer":"123456789"}}]}]`, "REVI", ""},
		{"FFØR", `[{"type":{"kode":"FFØR"},"roller":[{"virksomhet":{"organisasjonsnummer":"123456789"}}]}]`, "FFØR", "123456789"},
		{"resigned", `[{"type":{"kode":"REVI"},"roller":[{"virksomhet":{"organisasjonsnummer":"111111111"},"fratraadt":"J"},
			{"virksomhet":{"organisasjonsnummer":"123456789"},"fratraadt":"N"}]}]`, "REVI", "123456789"},
		{"empty organization", `[{"type":{"kode":"REVI"},"roller":[{"virksomhet":{}}]}]`, "REVI", ""},
		{"role code in another group", `[{"type":{"kode":"KONK"},"roller":[{"type":{"kode":"KDEB"},"virksomhet":{"organisasjonsnummer":"123456789"}}]}]`, "KDEB", "123456789"},
		{"other role in the group", `[{"type":{"kode":"REVI"},"roller":[{"type":{"kode":"READ"},"virksomhet":{"organisasjonsnummer":"111111111"}},
			{"type":{"kode":"REVI"},"virksomhet":{"organisasjonsnummer":"123456789"}}]}]`, "REVI", "123456789"},
	}
	for _, tt := range tests {
		if got := tilretteleggerFromClient(md(tt.groups), tt.code); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFetchTilretteleggereUnderenhet(t *testing.T) {
	// The revisoradressat is an office (BEDR) in the REVI group, next to the
	// revisor, as in Tenor. The office gets the daglig leder of its
	// hovedenhet.
	client := map[string]any{"tenorMetadata": map[string]any{"id": "100000001", "kildedata": `{"organisasjonsnummer":"100000001",
		"organisasjonsform":{"kode":"BRL"},"rollegrupper":[{"type":{"kode":"REVI"},"roller":[
		{"type":{"kode":"REVI"},"virksomhet":{"organisasjonsnummer":"900000005"},"fratraadt":"N"},
		{"type":{"kode":"READ"},"virksomhet":{"organisasjonsnummer":"800000001"},"fratraadt":"N"}]}]}`}}
	documents := map[string]map[string]any{
		"800000001": tenortest.SubunitDoc("800000001", "REVISOR EN AS AVD BERGEN", "900000009"),
		"900000009": tenortest.BrregDoc("900000009", "REVISOR EN AS", "10000000009", ""),
	}
	c := tenortest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		kql := r.URL.Query().Get("kql")
		switch {
		case strings.HasPrefix(kql, "organisasjonsform.kode:"):
			tenortest.Respond(w, 1, client)
		case strings.HasPrefix(kql, "organisasjonsnummer:("):
			var docs []map[string]any
			for _, id := range strings.Split(strings.Trim(strings.TrimPrefix(kql, "organisasjonsnummer:"), "()"), " or ") {
				if d, ok := documents[id]; ok {
					docs = append(docs, d)
				}
			}
			tenortest.Respond(w, len(docs), docs...)
		default:
			t.Errorf("unexpected kql %q", kql)
		}
	})
	revisoradressat, _ := FindRole("revisoradressat")

	v, err := fetchTilretteleggere(context.Background(), c, revisoradressat, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 1 || v[0].organizationIdentifier != "800000001" || v[0].hovedenhet != "900000009" ||
		v[0].person != "10000000009" || v[0].role != "revisoradressat" || v[0].client != "100000001" {
		t.Errorf("v = %+v", v)
	}
}
