package finder

import "strings"

// The sources a column's value comes from, as ColumnSource gives them.
const (
	// SourceTenor is a document in Tenor, from Enhetsregisteret or
	// Folkeregisteret, with Tenor's names.
	SourceTenor = "Tenor"
	// SourceRegister is Altinn Register: a party, or a role between parties.
	SourceRegister = "Register"
)

// ColumnSource is where the value of a CSV column comes from. The JSON has
// Register's data only under party, a party in Register, and role, a role in
// Register, and everything else is from Tenor. A column is its path in the
// JSON, so it is from Register when a part of the path is party or role,
// e.g. externalRoles.to.party.partyId, and from Tenor otherwise, e.g.
// externalRoles.to.navn, the name in Enhetsregisteret of the organization the
// role is to. A role picked with its identifier in brackets, e.g.
// externalRoles[revisor], counts as its name.
func ColumnSource(column string) string {
	for part := range strings.SplitSeq(column, ".") {
		name, _, _ := strings.Cut(part, "[")
		if name == "party" || name == "role" {
			return SourceRegister
		}
	}
	return SourceTenor
}

// ColumnSources gives the source of each column, by name.
func ColumnSources(columns []string) map[string]string {
	sources := make(map[string]string, len(columns))
	for _, column := range columns {
		sources[column] = ColumnSource(column)
	}
	return sources
}
