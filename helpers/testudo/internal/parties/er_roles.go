package parties

// The roles in organizations, for testudo find roles: the rollegrupper in
// Enhetsregisteret as Tenor has them, with the holder of each role in the
// role's person or virksomhet: the document from Tenor and the party in
// Register, when they exist there.

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/brreg"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/freg"
)

// ErRoleCount is the number of roles in the rollegrupper of the
// organizations.
func ErRoleCount(organizations []Organization) int {
	n := 0
	for _, o := range organizations {
		for _, g := range o.Rollegrupper {
			n += len(g.Roller)
		}
	}
	return n
}

// FindErRoles gives the organizations with their rollegrupper, in the order of
// organizationNumbers. Resigned roles are included. Organizations that do not
// exist in Tenor are written to log and left out. A role's person gets the
// holder's freg document, and its virksomhet the brreg document, when Tenor
// has it. The organizations and the holders get their
// parties in Register for env when they exist there, all in one call.
func FindErRoles(ctx context.Context, c *tenor.Client, reg *register.Client, organizationNumbers []string, env string, log io.Writer) ([]Organization, error) {
	organizationNumbers = unique(organizationNumbers)
	if len(organizationNumbers) < 1 || len(organizationNumbers) > MaxCount {
		return nil, fmt.Errorf("%w: give between 1 and %d organization numbers, got %d", errs.Invalid, MaxCount, len(organizationNumbers))
	}
	documents, err := fetchByOrganizationNumber(ctx, c, organizationNumbers)
	if err != nil {
		return nil, err
	}
	var organizations []Organization
	// found are the organization numbers of organizations, in the same order.
	var found, missing []string
	for _, organizationNumber := range organizationNumbers {
		md, ok := documents[organizationNumber]
		if !ok {
			missing = append(missing, organizationNumber)
			continue
		}
		if doc := decodeKildedata[brreg.Enhet](md.Kildedata); doc != nil {
			organizations = append(organizations, newOrganization(doc))
			found = append(found, organizationNumber)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(log, "Not in Tenor: %s\n", strings.Join(missing, ", "))
	}
	if len(organizations) == 0 {
		return nil, nil
	}

	// Every role held by a person or an organization, to fill in. The pointers
	// stay valid, since the slices are not changed from here on.
	var roles []*Rolle
	var persons, holderOrganizations []string
	for i := range organizations {
		for j := range organizations[i].Rollegrupper {
			for k := range organizations[i].Rollegrupper[j].Roller {
				r := &organizations[i].Rollegrupper[j].Roller[k]
				switch {
				case personIdentifierRe.MatchString(r.Person.Foedselsnummer):
					persons = append(persons, r.Person.Foedselsnummer)
				case organizationNumberRe.MatchString(r.Virksomhet.Organisasjonsnummer):
					holderOrganizations = append(holderOrganizations, r.Virksomhet.Organisasjonsnummer)
				default:
					// A rule, e.g. that the board signs jointly, or a holder
					// Tenor has no identifier for.
					continue
				}
				roles = append(roles, r)
			}
		}
	}
	persons, holderOrganizations = unique(persons), unique(holderOrganizations)
	personDocuments, err := fetchByPersonIdentifier(ctx, c, persons)
	if err != nil {
		return nil, err
	}
	organizationDocuments, err := fetchByOrganizationNumber(ctx, c, holderOrganizations)
	if err != nil {
		return nil, err
	}
	inRegister, err := reg.LookupIdentifiers(ctx, slices.Concat(found, persons, holderOrganizations), registerFields...)
	if err != nil {
		return nil, err
	}

	for i := range organizations {
		if p, ok := inRegister.Organizations[found[i]]; ok {
			organizations[i].Party = &p
		}
	}
	// Each holder once, shared by its roles.
	personHolders, organizationHolders := map[string]*Person{}, map[string]*Organization{}
	for _, id := range persons {
		h := &Person{}
		if md, ok := personDocuments[id]; ok {
			h.Folkeregisterperson = decodeKildedata[freg.Folkeregisterperson](md.Kildedata)
		}
		if p, ok := inRegister.Persons[id]; ok {
			h.Party = &p
		}
		if h.Folkeregisterperson != nil || h.Party != nil {
			personHolders[id] = h
		}
	}
	for _, id := range holderOrganizations {
		var doc *brreg.Enhet
		if md, ok := organizationDocuments[id]; ok {
			doc = decodeKildedata[brreg.Enhet](md.Kildedata)
		}
		h := newOrganization(doc)
		if p, ok := inRegister.Organizations[id]; ok {
			h.Party = &p
		}
		if h.Enhet != nil || h.Party != nil {
			organizationHolders[id] = &h
		}
	}
	notInRegister := 0
	for _, r := range roles {
		id := r.Person.Foedselsnummer
		if personIdentifierRe.MatchString(id) {
			r.Person.Person = personHolders[id]
		} else {
			id = r.Virksomhet.Organisasjonsnummer
			r.Virksomhet.Organization = organizationHolders[id]
		}
		if !inRegister.Has(id) {
			notInRegister++
		}
	}
	if notInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d of the role holders do not exist, so they have no party.\n", env, notInRegister)
	}
	return organizations, nil
}

// personsPerSearch is how many persons are fetched in one search with
// identifikator:(a or b ...).
const personsPerSearch = 50

// fetchByPersonIdentifier fetches the freg documents of the persons with the
// fødselsnumre, many at a time.
func fetchByPersonIdentifier(ctx context.Context, c *tenor.Client, personIdentifiers []string) (map[string]tenor.Metadata, error) {
	documents := make(map[string]tenor.Metadata, len(personIdentifiers))
	for start := 0; start < len(personIdentifiers); start += personsPerSearch {
		batch := personIdentifiers[start:min(start+personsPerSearch, len(personIdentifiers))]
		res, err := c.Search(ctx, tenor.SourceFreg, tenor.SearchParams{
			KQL:    "identifikator:(" + strings.Join(batch, " or ") + ")",
			Antall: tenor.Ptr(int32(len(batch))),
			Vis:    []string{"tenorMetadata"},
		})
		if err != nil {
			return nil, err
		}
		for _, d := range res.DokumentListe {
			md, err := tenor.ReadMetadata(d)
			if err == nil && md.ID != "" {
				documents[md.ID] = md
			}
		}
	}
	return documents, nil
}

// unique gives the values without repeats, in the order they first come in.
func unique(values []string) []string {
	seen := make(map[string]bool, len(values))
	var result []string
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
