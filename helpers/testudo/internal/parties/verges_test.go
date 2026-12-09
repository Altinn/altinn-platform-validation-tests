package parties

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

func TestVergeRoles(t *testing.T) {
	if len(VergeRoles) != 45 {
		t.Errorf("%d roles, Access Management has 45", len(VergeRoles))
	}
	names, pairs := map[string]bool{}, map[VergeRole]bool{}
	for _, r := range VergeRoles {
		pair := VergeRole{Virksomhet: r.Virksomhet, Oppgave: r.Oppgave}
		if names[r.Name] || pairs[pair] || r.Virksomhet == "" || r.Oppgave == "" || r.Package == "" {
			t.Errorf("%+v", r)
		}
		names[r.Name], pairs[pair] = true, true
	}
}

func TestFindVergeRole(t *testing.T) {
	if r, err := FindVergeRole("nav-pensjon"); err != nil || r.Virksomhet != "nav" || r.Oppgave != "pensjon" {
		t.Errorf("r = %+v, err = %v", r, err)
	}
	if _, err := FindVergeRole("nav"); !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), "nav-pensjon") {
		t.Errorf("err = %v", err)
	}
}

func TestVergeKQL(t *testing.T) {
	pensjon, _ := FindVergeRole("nav-pensjon")
	skatt, _ := FindVergeRole("skatteetaten-skatt")
	if got, want := VergeKQL([]VergeRole{pensjon}), `(vergeTjenestevirksomhet:"nav") AND (vergeTjenesteoppgave:"pensjon")`; got != want {
		t.Errorf("one role: %s", got)
	}
	want := `((vergeTjenestevirksomhet:"nav") AND (vergeTjenesteoppgave:"pensjon")) AND ` +
		`((vergeTjenestevirksomhet:"skatteetaten") AND (vergeTjenesteoppgave:"skatt"))`
	if got := VergeKQL([]VergeRole{pensjon, skatt}); got != want {
		t.Errorf("two roles: %s", got)
	}
}

func TestVergemaalOf(t *testing.T) {
	pensjon, _ := FindVergeRole("nav-pensjon")
	arbeid, _ := FindVergeRole("nav-arbeid")
	doc := func(vergemaal string) string {
		return `{"vergemaalEllerFremtidsfullmakt":[` + vergemaal + `]}`
	}
	const (
		withBoth   = `{"erGjeldende":true,"vergemaaltype":"voksen","verge":{"foedselsEllerDNummer":"11111111111","tjenesteomraade":[{"vergeTjenestevirksomhet":"nav","vergeTjenesteoppgave":"arbeid"},{"vergeTjenestevirksomhet":"nav","vergeTjenesteoppgave":"pensjon"}]}}`
		onlyArbeid = `{"erGjeldende":true,"verge":{"foedselsEllerDNummer":"22222222222","tjenesteomraade":[{"vergeTjenestevirksomhet":"nav","vergeTjenesteoppgave":"arbeid"}]}}`
		ended      = `{"erGjeldende":false,"verge":{"foedselsEllerDNummer":"33333333333","tjenesteomraade":[{"vergeTjenestevirksomhet":"nav","vergeTjenesteoppgave":"pensjon"}]}}`
		noNumber   = `{"erGjeldende":true,"verge":{"navnFoedselsdato":{},"tjenesteomraade":[{"vergeTjenestevirksomhet":"nav","vergeTjenesteoppgave":"pensjon"}]}}`
		// The pair is split across two pairs, as Tenor's search allows.
		crossed = `{"erGjeldende":true,"verge":{"foedselsEllerDNummer":"44444444444","tjenesteomraade":[{"vergeTjenestevirksomhet":"nav","vergeTjenesteoppgave":"skatt"},{"vergeTjenestevirksomhet":"skatteetaten","vergeTjenesteoppgave":"pensjon"}]}}`
	)
	tests := []struct {
		name, kildedata string
		roles           []VergeRole
		want            []vergemaal
	}{
		{"both roles", doc(withBoth), []VergeRole{pensjon, arbeid}, []vergemaal{{"11111111111", "voksen"}}},
		{"one of two verges", doc(onlyArbeid + "," + withBoth), []VergeRole{pensjon}, []vergemaal{{"11111111111", "voksen"}}},
		{"both verges", doc(onlyArbeid + "," + withBoth), []VergeRole{arbeid}, []vergemaal{{"22222222222", ""}, {"11111111111", "voksen"}}},
		{"ended", doc(ended), []VergeRole{pensjon}, nil},
		{"no fødselsnummer", doc(noNumber), []VergeRole{pensjon}, nil},
		{"crossed pairs", doc(crossed), []VergeRole{pensjon}, nil},
		{"no vergemål", `{}`, []VergeRole{pensjon}, nil},
		{"not JSON", `{`, []VergeRole{pensjon}, nil},
	}
	for _, tt := range tests {
		if got := vergemaalOf(tt.kildedata, tt.roles); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

func TestFindVerges(t *testing.T) {
	c := tenortest.VergeClient(t)
	pensjon, _ := FindVergeRole("nav-pensjon")

	var log bytes.Buffer
	verges, err := FindVerges(context.Background(), c, registertest.Echo(t), []VergeRole{pensjon}, 5, "at23", &log)
	if err != nil {
		t.Fatal(err)
	}
	// Ward2 has the same verge as Ward1, Ward3's verge has no fødselsnummer,
	// and Ward4's vergemål has ended.
	if len(verges) != 2 || verges[0].PersonIdentifier != tenortest.Verge1 || verges[1].PersonIdentifier != tenortest.Verge5 {
		t.Fatalf("verges = %+v", verges)
	}
	first := verges[0]
	if first.PartyUUID != "p-"+tenortest.Verge1 || first.Kildedata == nil || first.Ward == nil ||
		first.Ward.PersonIdentifier != tenortest.Ward1 || first.Ward.PartyUUID != "p-"+tenortest.Ward1 || first.Ward.Kildedata == nil ||
		first.Ward.VergemaalType != "voksen" || !slices.Equal(first.Ward.Roles, []string{"nav-pensjon"}) {
		t.Errorf("first = %+v, ward = %+v", first, first.Ward)
	}
	// Verge5 is not in freg, so it has no kildedata, and its ward is the
	// one with the role, not the first.
	if verges[1].Kildedata != nil || verges[1].Ward.PersonIdentifier != tenortest.Ward5 {
		t.Errorf("second = %+v, ward = %+v", verges[1], verges[1].Ward)
	}

	// Only the persons from the first ward exist in Register.
	reg := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		var data []string
		for _, u := range registertest.ReadQuery(t, r) {
			if u == string(register.PersonURN(tenortest.Verge1)) || u == string(register.PersonURN(tenortest.Ward1)) {
				id := u[strings.LastIndex(u, ":")+1:]
				data = append(data, `{"partyUuid":"p-`+id+`","personIdentifier":"`+id+`"}`)
			}
		}
		w.Write([]byte(`{"data":[` + strings.Join(data, ",") + `]}`))
	})
	log.Reset()
	verges, err = FindVerges(context.Background(), c, reg, []VergeRole{pensjon}, 5, "at23", &log)
	if err != nil {
		t.Fatal(err)
	}
	if len(verges) != 1 || verges[0].PersonIdentifier != tenortest.Verge1 {
		t.Errorf("verges = %+v", verges)
	}
	if !strings.Contains(log.String(), "Register (at23): 1 verges from Tenor, or their wards, do not exist") {
		t.Errorf("log = %q", log.String())
	}

	if _, err := FindVerges(context.Background(), c, reg, nil, 5, "at23", &log); !errors.Is(err, errs.Invalid) {
		t.Errorf("no roles: err = %v", err)
	}
}
