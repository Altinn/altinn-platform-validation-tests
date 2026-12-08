package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

func TestRunRolesText(t *testing.T) {
	var out, log bytes.Buffer
	opts := &rolesOptions{organizationNumbers: []string{tenortest.RolesOrganization}, env: "at23"}
	if err := runRoles(context.Background(), tenortest.RolesClient(t), registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	// The name is from Register for the person freg does not have.
	o, p1, p2 := tenortest.RolesOrganization, tenortest.RolesPerson, tenortest.RolesPersonNotInFreg
	want := o + "\tDAGL\tDaglig leder\t" + p1 + "\tANNE MARIE HANSEN\n" +
		o + "\tDAGL\tDaglig leder\t" + p2 + "\tPERSON " + p2 + "\n" +
		o + "\tLEDE\tStyrets leder\t" + p1 + "\tANNE MARIE HANSEN\n" +
		o + "\tMEDL\tStyremedlem\t" + p2 + "\tPERSON " + p2 + "\tresigned\n" +
		o + "\tDTPR\tDeltaker med proratarisk ansvar (delt ansvar)\t" + p1 + "\tANNE MARIE HANSEN\n" +
		o + "\tREGN\tRegnskapsfører\t" + tenortest.RolesAccountant + "\tREGNSKAP AS\n" +
		o + "\tSIGN\tSignatur\t\t\tStyret i fellesskap\n"
	if out.String() != want {
		t.Errorf("out = %q\nwant  %q", out.String(), want)
	}
	if !strings.Contains(log.String(), "-> 7 roles in 1 organization\n") {
		t.Errorf("log = %q", log.String())
	}
}

func TestRunRolesCSVAndJSON(t *testing.T) {
	c := tenortest.RolesClient(t)
	run := func(opts *rolesOptions) (string, string) {
		t.Helper()
		opts.organizationNumbers, opts.env = []string{tenortest.RolesOrganization}, "at23"
		var out, log bytes.Buffer
		if err := runRoles(context.Background(), c, registertest.Echo(t), &out, &log, opts); err != nil {
			t.Fatal(err)
		}
		return out.String(), log.String()
	}

	// The signing rule has no holder, so its row is left out.
	out, log := run(&rolesOptions{output: outputOptions{format: formatCSV}})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 7 || lines[0] != "organizationIdentifier,role,roleDescription,holderIdentifier,holderName,resigned" ||
		lines[4] != tenortest.RolesOrganization+",MEDL,Styremedlem,"+tenortest.RolesPersonNotInFreg+",PERSON "+tenortest.RolesPersonNotInFreg+",true" {
		t.Errorf("default columns = %s", out)
	}
	if !strings.Contains(log, "Skipped 1 rows") {
		t.Errorf("log = %q", log)
	}

	// Persons have a user and organizations a unit type.
	out, _ = run(&rolesOptions{output: outputOptions{format: formatCSV, columns: "personRole,holderIdentifier,userId,dateOfBirth"}})
	p1 := tenortest.RolesPerson
	want := "personRole,holderIdentifier,userId,dateOfBirth\ndaglig-leder," + p1 + ",2001,1928-01-13\n" +
		"styreleder," + p1 + ",2001,1928-01-13\ndeltaker-delt-ansvar," + p1 + ",2001,1928-01-13\n"
	if out != want {
		t.Errorf("person columns = %q", out)
	}
	out, _ = run(&rolesOptions{output: outputOptions{format: formatCSV, columns: "roleGroup,holderType,holderUnitType,partyUuid"}})
	if out != "roleGroup,holderType,holderUnitType,partyUuid\nREGN,organization,AS,o-"+tenortest.RolesOrganization+"\n" {
		t.Errorf("organization columns = %q", out)
	}
	out, _ = run(&rolesOptions{output: outputOptions{format: formatCSV, columns: "role,liabilityShare"}})
	if out != "role,liabilityShare\nDTPR,50 %\n" {
		t.Errorf("liabilityShare = %q", out)
	}

	// JSON has the organization with its roles in groups.
	out, _ = run(&rolesOptions{jsonOutput: true})
	var organizations []parties.OrganizationRoles
	if err := json.Unmarshal([]byte(out), &organizations); err != nil {
		t.Fatal(err)
	}
	if len(organizations) != 1 || organizations[0].Municipality != "HEIM" || len(organizations[0].Groups) != 5 ||
		organizations[0].Groups[0].Roles[0].Holder.Name != "ANNE MARIE HANSEN" || organizations[0].Groups[0].Roles[0].Holder.Party == nil {
		t.Errorf("json = %s", out)
	}
}

func TestRunRolesNotFound(t *testing.T) {
	var out, log bytes.Buffer
	opts := &rolesOptions{organizationNumbers: []string{tenortest.RolesMissing}, env: "at23"}
	err := runRoles(context.Background(), tenortest.RolesClient(t), registertest.Echo(t), &out, &log, opts)
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "Tenor has none of the organizations "+tenortest.RolesMissing) {
		t.Errorf("err = %v", err)
	}
}

func TestValidateRolesOptions(t *testing.T) {
	tests := []struct {
		organizationNumbers []string
		want                string
	}{
		{nil, "give the organizations with --orgno"},
		{[]string{"12345678"}, `--orgno "12345678" is not an organization number`},
		{[]string{tenortest.RolesOrganization}, ""},
	}
	for _, tt := range tests {
		err := (&rolesOptions{organizationNumbers: tt.organizationNumbers}).validate()
		if tt.want == "" && err != nil || tt.want != "" && (!errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%v: err = %v, want %q", tt.organizationNumbers, err, tt.want)
		}
	}
}
