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
	organizations, err := FindOrganizationRoles(context.Background(), tenortest.RolesClient(t), reg, organizationNumbers, "at23", &log)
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
	if o.OrganizationIdentifier != tenortest.RolesOrganization || o.Name != "FIRMA EN DA" ||
		o.UnitType != "DA" || o.UnitTypeDescription != "Ansvarlig selskap med delt ansvar" ||
		o.PostalArea != "VINJEØRA" || o.Municipality != "HEIM" ||
		o.IndustryCode != "95.310" || o.IndustryDescription != "Reparasjon og vedlikehold av motorvogner" ||
		o.FoundedDate != "2003-06-16" || !slices.Equal(o.Statuses, []string{"konkurs"}) ||
		o.Party == nil || o.Party.PartyUUID != "o-1" {
		t.Errorf("organization = %+v", o)
	}
	if RoleCount(organizations) != 7 {
		t.Errorf("RoleCount = %d, want 7", RoleCount(organizations))
	}

	type row struct{ group, role, personRole, holderType, identifier, name string }
	// The DAGL groups are put together, before STYR. The name is from freg,
	// and from Register for the person freg does not have.
	want := []row{
		{"DAGL", "DAGL", "daglig-leder", "person", tenortest.RolesPerson, "ANNE MARIE HANSEN"},
		{"DAGL", "DAGL", "daglig-leder", "person", tenortest.RolesPersonNotInFreg, "PERSON TO"},
		{"STYR", "LEDE", "styreleder", "person", tenortest.RolesPerson, "ANNE MARIE HANSEN"},
		{"STYR", "MEDL", "styremedlem", "person", tenortest.RolesPersonNotInFreg, "PERSON TO"},
		{"DELT", "DTPR", "deltaker-delt-ansvar", "person", tenortest.RolesPerson, "ANNE MARIE HANSEN"},
		{"REGN", "REGN", "", "organization", tenortest.RolesAccountant, "REGNSKAP AS"},
		{"SIGN", "SIGN", "", "", "", ""},
	}
	var got []row
	var roles []OrganizationRole
	for _, g := range o.Groups {
		for _, r := range g.Roles {
			got = append(got, row{g.Code, r.Code, r.PersonRole, r.Holder.PartyType, r.Holder.Identifier, r.Holder.Name})
			roles = append(roles, r)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("roles =\n%+v\nwant\n%+v", got, want)
	}
	if len(o.Groups) != 5 || o.Groups[1].Code != "STYR" || o.Groups[1].Description != "Styre" {
		t.Errorf("groups = %+v", o.Groups)
	}
	if len(roles) != len(want) {
		t.FailNow()
	}

	first, resigned, deltaker, accountant, rule := roles[0], roles[3], roles[4], roles[5], roles[6]
	if first.Description != "Daglig leder" || first.Resigned || first.Text != "" ||
		first.Holder.DateOfBirth != "1928-01-13" || first.Holder.PersonStatus != "bosatt" ||
		first.Holder.Party == nil || first.Holder.Party.User == nil || first.Holder.Party.User.UserID != 30001 {
		t.Errorf("first = %+v, holder = %+v", first, first.Holder)
	}
	if !resigned.Resigned || resigned.Description != "Styremedlem" {
		t.Errorf("resigned = %+v", resigned)
	}
	if deltaker.LiabilityShare != "50 %" {
		t.Errorf("deltaker = %+v", deltaker)
	}
	if accountant.Holder.UnitType != "AS" || !accountant.Holder.Deleted || accountant.Holder.Party != nil {
		t.Errorf("accountant holder = %+v", accountant.Holder)
	}
	if rule.Description != "Signatur" || rule.Text != "Styret i fellesskap" || rule.Holder.Party != nil {
		t.Errorf("rule = %+v", rule)
	}
	for _, want := range []string{"Not in Tenor: " + tenortest.RolesMissing, "Register (at23): 1 of the role holders do not exist"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log = %q, want %q", log.String(), want)
		}
	}
}

func TestFindOrganizationRolesNoneInTenor(t *testing.T) {
	var log bytes.Buffer
	organizations, err := FindOrganizationRoles(context.Background(), tenortest.RolesClient(t), registertest.Empty(t), []string{tenortest.RolesMissing}, "at23", &log)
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
		_, err := FindOrganizationRoles(context.Background(), nil, nil, organizationNumbers, "at23", &bytes.Buffer{})
		if !errors.Is(err, errs.Invalid) {
			t.Errorf("%d organization numbers: err = %v", len(organizationNumbers), err)
		}
	}
}
