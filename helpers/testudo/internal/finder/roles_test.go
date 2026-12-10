package finder

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/output"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register/registertest"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/tenortest"
)

func TestRunRolesText(t *testing.T) {
	var out, log bytes.Buffer
	opts := &RolesOptions{OrganizationNumbers: []string{tenortest.RolesOrganization}, Env: "at23"}
	if err := RunRoles(context.Background(), tenortest.RolesClient(t), registertest.Echo(t), &out, &log, opts); err != nil {
		t.Fatal(err)
	}
	// The roles come in Tenor's order. The name is from Tenor, and from
	// Register for the person freg does not have. A rule has the group's code
	// and free text.
	o, p1, p2 := tenortest.RolesOrganization, tenortest.RolesPerson, tenortest.RolesPersonNotInFreg
	want := o + "\tDAGL\tDaglig leder\t" + p1 + "\tANNE MARIE HANSEN\n" +
		o + "\tLEDE\tStyrets leder\t" + p1 + "\tANNE MARIE HANSEN\n" +
		o + "\tMEDL\tStyremedlem\t" + p2 + "\tPERSON " + p2 + "\tresigned\n" +
		o + "\tDAGL\tDaglig leder\t" + p2 + "\tPERSON " + p2 + "\n" +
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
	run := func(opts *RolesOptions) (string, string) {
		t.Helper()
		opts.OrganizationNumbers, opts.Env = []string{tenortest.RolesOrganization}, "at23"
		var out, log bytes.Buffer
		if err := RunRoles(context.Background(), c, registertest.Echo(t), &out, &log, opts); err != nil {
			t.Fatal(err)
		}
		return out.String(), log.String()
	}

	// The default columns are the roles persons hold, so the regnskapsfører,
	// an organization, and the signing rule, which has no holder, are left
	// out.
	out, log := run(&RolesOptions{Output: output.Options{Format: output.FormatCSV}})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 6 || lines[0] != "organisasjonsnummer,rollegrupper.roller.type.kode,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId" ||
		lines[3] != tenortest.RolesOrganization+",MEDL,"+tenortest.RolesPersonNotInFreg+",2002" {
		t.Errorf("default columns = %s", out)
	}
	if !strings.Contains(log, "Skipped 2 rows") {
		t.Errorf("log = %q", log)
	}

	// Persons have a user and organizations a unit type. Each role has the
	// role in Register.
	out, _ = run(&RolesOptions{Output: output.Options{Format: output.FormatCSV,
		Columns: "rollegrupper.roller.role.identifier,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId,rollegrupper.roller.fratraadt"}})
	p1 := tenortest.RolesPerson
	want := "rollegrupper.roller.role.identifier,rollegrupper.roller.person.foedselsnummer,rollegrupper.roller.person.party.user.userId,rollegrupper.roller.fratraadt\n" +
		"daglig-leder," + p1 + ",2001,N\nstyreleder," + p1 + ",2001,N\n" +
		"styremedlem," + tenortest.RolesPersonNotInFreg + ",2002,J\ndaglig-leder," + tenortest.RolesPersonNotInFreg + ",2002,N\n" +
		"deltaker-delt-ansvar," + p1 + ",2001,N\n"
	if out != want {
		t.Errorf("person columns = %q", out)
	}
	out, _ = run(&RolesOptions{Output: output.Options{Format: output.FormatCSV,
		Columns: "rollegrupper.type.kode,rollegrupper.roller.role.identifier,rollegrupper.roller.virksomhet.organisasjonsnummer,rollegrupper.roller.virksomhet.navn,rollegrupper.roller.virksomhet.organisasjonsform.kode,rollegrupper.roller.virksomhet.party.partyUuid,party.partyUuid"}})
	if out != "rollegrupper.type.kode,rollegrupper.roller.role.identifier,rollegrupper.roller.virksomhet.organisasjonsnummer,rollegrupper.roller.virksomhet.navn,rollegrupper.roller.virksomhet.organisasjonsform.kode,rollegrupper.roller.virksomhet.party.partyUuid,party.partyUuid\n"+
		"REGN,regnskapsforer,"+tenortest.RolesAccountant+",REGNSKAP AS,AS,o-"+tenortest.RolesAccountant+",o-"+tenortest.RolesOrganization+"\n" {
		t.Errorf("organization columns = %q", out)
	}
	out, _ = run(&RolesOptions{Output: output.Options{Format: output.FormatCSV, Columns: "rollegrupper.roller.type.kode,rollegrupper.roller.ansvarsandel"}})
	if out != "rollegrupper.roller.type.kode,rollegrupper.roller.ansvarsandel\nDTPR,50 %\n" {
		t.Errorf("ansvarsandel = %q", out)
	}
	// The group's free text is on one line.
	out, _ = run(&RolesOptions{Output: output.Options{Format: output.FormatCSV, Columns: "rollegrupper.type.kode,rollegrupper.fritekst.plassering"}})
	if out != "rollegrupper.type.kode,rollegrupper.fritekst.plassering\nSIGN,Styret i fellesskap\n" {
		t.Errorf("fritekst = %q", out)
	}

	// JSON is the organization's document with the rollegrupper as Tenor has
	// them. A role's person or virksomhet has the holder's document, with its
	// party from Register, read with DecodeParty, and the role its role in
	// Register.
	out, _ = run(&RolesOptions{JSONOutput: true})
	type holder struct {
		Foedselsnummer      string          `json:"foedselsnummer"`
		Organisasjonsnummer string          `json:"organisasjonsnummer"`
		Navn                json.RawMessage `json:"navn"`
		Party               json.RawMessage `json:"party"`
	}
	type rolle struct {
		Role       *struct{ Source, Identifier, URN string } `json:"role"`
		Person     holder                                    `json:"person"`
		Virksomhet holder                                    `json:"virksomhet"`
	}
	var organizations []struct {
		Organisasjonsnummer string `json:"organisasjonsnummer"`
		Rollegrupper        []struct {
			Type   struct{ Kode string } `json:"type"`
			Roller []rolle               `json:"roller"`
		} `json:"rollegrupper"`
	}
	if err := json.Unmarshal([]byte(out), &organizations); err != nil {
		t.Fatal(err)
	}
	if len(organizations) != 1 || organizations[0].Organisasjonsnummer != tenortest.RolesOrganization || len(organizations[0].Rollegrupper) != 6 {
		t.Fatalf("json = %s", out)
	}
	groups := organizations[0].Rollegrupper
	// A person in freg has navn as a list, an organization as text, and a rule
	// has no holder and no role.
	leader, accountant, rule := groups[0].Roller[0], groups[4].Roller[0], groups[5].Roller[0]
	person := leader.Person
	if person.Foedselsnummer != tenortest.RolesPerson || !strings.HasPrefix(string(person.Navn), "[") || leader.Virksomhet.Navn != nil ||
		leader.Role == nil || leader.Role.Source != "ccr" || leader.Role.Identifier != "daglig-leder" || leader.Role.URN != "urn:altinn:external-role:ccr:daglig-leder" ||
		accountant.Virksomhet.Organisasjonsnummer != tenortest.RolesAccountant || string(accountant.Virksomhet.Navn) != `"REGNSKAP AS"` ||
		accountant.Role == nil || accountant.Role.Identifier != "regnskapsforer" ||
		rule.Person.Foedselsnummer != "" || rule.Person.Party != nil || rule.Virksomhet.Organisasjonsnummer != "" || rule.Virksomhet.Party != nil || rule.Role != nil {
		t.Fatalf("json = %s", out)
	}
	if p, err := register.DecodeParty(person.Party); err != nil {
		t.Errorf("holder party: %v", err)
	} else if _, ok := p.(*register.Person); !ok {
		t.Errorf("holder party is %T, json = %s", p, out)
	}
}

func TestRunRolesNotFound(t *testing.T) {
	var out, log bytes.Buffer
	opts := &RolesOptions{OrganizationNumbers: []string{tenortest.RolesMissing}, Env: "at23"}
	err := RunRoles(context.Background(), tenortest.RolesClient(t), registertest.Echo(t), &out, &log, opts)
	if !errors.Is(err, errs.NotFound) || !strings.Contains(err.Error(), "Tenor has none of the organizations "+tenortest.RolesMissing) {
		t.Errorf("err = %v", err)
	}
}

func TestValidateRolesOptions(t *testing.T) {
	tests := []struct {
		organizationNumbers []string
		want                string
	}{
		{nil, "give the organizations with --organisasjonsnummer"},
		{[]string{"12345678"}, `--organisasjonsnummer "12345678" is not an organization number`},
		{[]string{tenortest.RolesOrganization}, ""},
	}
	for _, tt := range tests {
		err := (&RolesOptions{OrganizationNumbers: tt.organizationNumbers}).Validate()
		if tt.want == "" && err != nil || tt.want != "" && (!errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%v: err = %v, want %q", tt.organizationNumbers, err, tt.want)
		}
	}
}
