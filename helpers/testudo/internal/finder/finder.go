// Package finder runs the find commands: it checks the options, fetches the
// persons, organizations or roles, and writes them as text, JSON or CSV. The
// command line (cmd/find) and the API (cmd/serve) both use it, the one with
// flags and the other with query parameters of the same names.
package finder

import (
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/parties"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
)

// personPartyOf gives the party in Register of a person, or an empty party
// when the person or its party is missing.
func personPartyOf(p *parties.Person) register.Person {
	if p == nil || p.Party == nil {
		return register.Person{}
	}
	return *p.Party
}

// organizationPartyOf gives the party in Register of an organization, or an
// empty party when the organization or its party is missing.
func organizationPartyOf(o *parties.Organization) register.Organization {
	if o == nil || o.Party == nil {
		return register.Organization{}
	}
	return *o.Party
}

// enhetOf gives the document in Enhetsregisteret of an organization, or an
// empty one when the organization or its document is missing.
func enhetOf(o *parties.Organization) *brreg.Enhet {
	if o == nil || o.Enhet == nil {
		return &brreg.Enhet{}
	}
	return o.Enhet
}
