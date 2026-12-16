package finder

import "testing"

func TestColumnSource(t *testing.T) {
	for column, want := range map[string]string{
		"organisasjonsnummer":                             SourceTenor,
		"organisasjonsform.kode":                          SourceTenor,
		"party.partyId":                                   SourceRegister,
		"party.user.userId":                               SourceRegister,
		"externalRoles.role.identifier":                   SourceRegister,
		"externalRoles.to.party.personIdentifier":         SourceRegister,
		"externalRoles.to.navn":                           SourceTenor,
		"externalRoles[revisor].from.organisasjonsnummer": SourceTenor,
		"externalRoles[revisor].from.party.partyUuid":     SourceRegister,
		"rollegrupper.roller.type.kode":                   SourceTenor,
		"rollegrupper.roller.role.identifier":             SourceRegister,
		"rollegrupper.roller.person.foedselsnummer":       SourceTenor,
		"rollegrupper.roller.virksomhet.party.partyId":    SourceRegister,
	} {
		if got := ColumnSource(column); got != want {
			t.Errorf("ColumnSource(%q) = %q, want %q", column, got, want)
		}
	}
}

func TestColumnSources(t *testing.T) {
	// A person's columns are all from Register: testudo fetches no field of
	// the person's document in Folkeregisteret.
	for column, source := range ColumnSources(PersonColumns) {
		if source != SourceRegister {
			t.Errorf("person column %q is from %s", column, source)
		}
	}

	// Every column of each command has a source, and each command has
	// columns from Tenor or Register only.
	for name, columns := range map[string][]string{"persons": PersonColumns, "organizations": OrganizationColumns, "roles": RoleColumns} {
		sources := ColumnSources(columns)
		if len(sources) != len(columns) {
			t.Errorf("%s: %d sources for %d columns", name, len(sources), len(columns))
		}
		for column, source := range sources {
			if source != SourceTenor && source != SourceRegister {
				t.Errorf("%s: %q is from %q", name, column, source)
			}
		}
	}
}
