package parties

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

func TestFindOrganizationRoles(t *testing.T) {
	registerCalls := 0
	// The organization and both persons exist in Register, the regnskapsfører
	// does not.
	reg := registertest.NewClient(t, func(w http.ResponseWriter, r *http.Request) {
		registerCalls++
		registertest.ReadQuery(t, r)
		fmt.Fprintf(w, `{"data":[
			{"partyUuid":"o-1","partyId":601,"partyType":"organization","organizationIdentifier":"%s"},
			{"partyUuid":"p-1","partyId":701,"partyType":"person","personIdentifier":"%s","displayName":"HANSEN ANNE","user":{"userId":30001}},
			{"partyUuid":"p-2","partyId":702,"partyType":"person","personIdentifier":"%s","displayName":"PERSON TO","user":{"userId":30002}}]}`,
			tenortest.RolesOrganization, tenortest.RolesPerson, tenortest.RolesPersonNotInFreg)
	})

	var log bytes.Buffer
	organizationNumbers := []string{tenortest.RolesOrganization, tenortest.RolesMissing, tenortest.RolesOrganization}
	organizations, err := FindErRoles(context.Background(), tenortest.RolesClient(t), reg, organizationNumbers, "at23", &log)
	if err != nil {
		t.Fatal(err)
	}
	if registerCalls != 1 {
		t.Errorf("Register was called %d times, want 1", registerCalls)
	}
	if len(organizations) != 1 {
		t.Fatalf("got %d organizations, want 1: %+v", len(organizations), organizations)
	}

	o := organizations[0]
	// The organization is its document in Enhetsregisteret as Tenor has it,
	// line break in the name included.
	if o.Enhet == nil || o.Organisasjonsnummer != tenortest.RolesOrganization || o.Navn != "FIRMA\nEN  DA" ||
		o.Organisasjonsform.Kode != "DA" || o.Konkurs != "J" || o.Stiftelsesdato != "2003-06-16" ||
		o.Party == nil || o.Party.PartyUUID != "o-1" {
		t.Errorf("organization = %+v", o)
	}
	if ErRoleCount(organizations) != 7 {
		t.Errorf("RoleCount = %d, want 7", ErRoleCount(organizations))
	}

	type row struct{ group, role, registerRole, holder, identifier string }
	// The groups come as Tenor has them, the second DAGL group too. Each role
	// has the role in Register for its code, but a rule.
	want := []row{
		{"DAGL", "DAGL", "daglig-leder", "person", tenortest.RolesPerson},
		{"STYR", "LEDE", "styreleder", "person", tenortest.RolesPerson},
		{"STYR", "MEDL", "styremedlem", "person", tenortest.RolesPersonNotInFreg},
		{"DAGL", "DAGL", "daglig-leder", "person", tenortest.RolesPersonNotInFreg},
		{"DELT", "DTPR", "deltaker-delt-ansvar", "person", tenortest.RolesPerson},
		{"REGN", "REGN", "regnskapsforer", "organization", tenortest.RolesAccountant},
		{"SIGN", "", "", "", ""},
	}
	var got []row
	var roles []Rolle
	for _, g := range o.Rollegrupper {
		for _, r := range g.Roller {
			holder, registerRole := "", ""
			switch {
			case r.Person.Person != nil:
				holder = "person"
			case r.Virksomhet.Organization != nil:
				holder = "organization"
			}
			if r.Role != nil {
				if r.Role.Source != register.ExternalRoleSourceCCR || r.Role.URN != "urn:altinn:external-role:ccr:"+r.Role.Identifier {
					t.Errorf("role = %+v", r.Role)
				}
				registerRole = r.Role.Identifier
			}
			got = append(got, row{g.Type.Kode, r.Type.Kode, registerRole, holder, r.Person.Foedselsnummer + r.Virksomhet.Organisasjonsnummer})
			roles = append(roles, r)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("roles =\n%+v\nwant\n%+v", got, want)
	}
	if len(o.Rollegrupper) != 6 || o.Rollegrupper[1].Type.Beskrivelse != "Styre" {
		t.Errorf("rollegrupper = %+v", o.Rollegrupper)
	}
	if len(roles) != len(want) {
		t.FailNow()
	}

	first, resigned, notInFreg, deltaker, accountant, rule := roles[0], roles[2], roles[3], roles[4], roles[5], roles[6]
	// A person in freg has the document and the party.
	if p := first.Person.Person; first.Type.Beskrivelse != "Daglig leder" || first.Fratraadt != "N" ||
		p.Folkeregisterperson == nil || len(p.Navn) != 2 || p.Navn[1].Etternavn != "HANSEN" ||
		p.Party == nil || p.Party.User == nil || p.Party.User.UserID != 30001 {
		t.Errorf("first = %+v, holder = %+v", first, p)
	}
	if resigned.Fratraadt != "J" || resigned.Type.Beskrivelse != "Styremedlem" {
		t.Errorf("resigned = %+v", resigned)
	}
	// A person freg does not have has only the party.
	if p := notInFreg.Person.Person; p.Folkeregisterperson != nil || p.Party == nil || p.Party.DisplayName != "PERSON TO" {
		t.Errorf("holder not in freg = %+v", p)
	}
	if deltaker.Ansvarsandel != "50 %" {
		t.Errorf("deltaker = %+v", deltaker)
	}
	// An organization that is not in Register has only the document.
	if h := accountant.Virksomhet.Organization; h.Enhet == nil || h.Organisasjonsform.Kode != "AS" ||
		h.SlettetIEnhetsregisteret != "J" || h.Party != nil {
		t.Errorf("accountant holder = %+v", h)
	}
	// A rule has no holder; its text is in the group.
	if fritekst := o.Rollegrupper[5].Fritekst; rule.Person.Person != nil || rule.Virksomhet.Organization != nil || rule.Role != nil || len(fritekst) != 1 || fritekst[0].Plassering != "Styret i\nfellesskap" {
		t.Errorf("rule = %+v, fritekst = %+v", rule, fritekst)
	}
	for _, want := range []string{"Not in Tenor: " + tenortest.RolesMissing, "Register (at23): 1 of the role holders do not exist"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log = %q, want %q", log.String(), want)
		}
	}
}

func TestFindOrganizationRolesNoneInTenor(t *testing.T) {
	var log bytes.Buffer
	organizations, err := FindErRoles(context.Background(), tenortest.RolesClient(t), registertest.Empty(t), []string{tenortest.RolesMissing}, "at23", &log)
	if err != nil || len(organizations) != 0 {
		t.Errorf("organizations = %+v, err = %v", organizations, err)
	}
	if !strings.Contains(log.String(), "Not in Tenor: "+tenortest.RolesMissing) {
		t.Errorf("log = %q", log.String())
	}
}

func TestFindOrganizationRolesCount(t *testing.T) {
	tooMany := make([]string, MaxCount+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("%09d", i)
	}
	for _, organizationNumbers := range [][]string{nil, tooMany} {
		_, err := FindErRoles(context.Background(), nil, nil, organizationNumbers, "at23", &bytes.Buffer{})
		if !errors.Is(err, errs.Invalid) {
			t.Errorf("%d organization numbers: err = %v", len(organizationNumbers), err)
		}
	}
}
