package find

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/finder"
)

func TestDefaultEnvIsAt23(t *testing.T) {
	for _, cmd := range []*cobra.Command{newPersonsCmd(), newOrganizationsCmd(), newRolesCmd()} {
		if got := cmd.Flags().Lookup("env").DefValue; got != "at23" {
			t.Errorf("%s: --env defaults to %q", cmd.Name(), got)
		}
	}
}

func TestPersonRoleFlag(t *testing.T) {
	tests := []struct {
		args    []string
		want    []string
		wantErr string
	}{
		{nil, nil, ""},
		{[]string{"--role", "styreleder"}, []string{"styreleder"}, ""},
		{[]string{"--role", "daglig-leder,styreleder"}, []string{"daglig-leder", "styreleder"}, ""},
		{[]string{"--role", "daglig-leder", "--role", "styreleder"}, []string{"daglig-leder", "styreleder"}, ""},
		{[]string{"--role", "daglig-leder,"}, nil, "--role has an empty role"},
		{[]string{"--role", "daglig-leder,,styreleder"}, nil, "--role has an empty role"},
		{[]string{"--role", "daglig-leder,styreleder,daglig-leder"}, nil, `--role has "daglig-leder" more than once`},
		{[]string{"--role", "daglig-leder,sjef"}, nil, `unknown --role "sjef"`},
	}
	for _, tt := range tests {
		cmd := newOrganizationsCmd()
		if err := cmd.ParseFlags(tt.args); err != nil {
			t.Fatalf("%v: %v", tt.args, err)
		}
		personRoles, err := cmd.Flags().GetStringSlice("role")
		if err != nil {
			t.Fatal(err)
		}
		opts := finder.OrganizationsOptions{Count: 1, PersonRoles: personRoles}
		err = opts.Validate(false)
		if tt.wantErr != "" {
			if !errors.Is(err, errs.Invalid) || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("%v: err = %v, want %q", tt.args, err, tt.wantErr)
			}
			continue
		}
		if err != nil || !slices.Equal(personRoles, tt.want) {
			t.Errorf("%v: person roles = %q, err = %v", tt.args, personRoles, err)
		}
	}
}
