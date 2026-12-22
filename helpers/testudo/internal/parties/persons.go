package parties

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/register"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/tenor/freg"
)

// personCandidate is a person from Tenor who has not been looked up in
// Register yet.
type personCandidate struct {
	personIdentifier string
	// doc is the freg document, or nil when it is not valid JSON.
	doc *freg.Folkeregisterperson
}

var personIdentifierRe = regexp.MustCompile(`^\d{11}$`)

// ageOfMajority is the age from which a person is considered an adult.
const ageOfMajority = 18

// DefaultPersonKQL gives persons with personstatus bosatt who have turned 18
// by the date now.
func DefaultPersonKQL(now time.Time) string {
	latest := now.UTC().AddDate(-ageOfMajority, 0, 0)
	return tenor.And(
		tenor.Eq(tenor.FregPersonstatus, tenor.PersonstatusBosatt),
		tenor.DateRange(tenor.FregFoedselsdato, time.Time{}, latest),
	)
}

// PersonWithoutRolesKQL gives the persons in DefaultPersonKQL who have no role
// in any enhet in Enhetsregisteret, so they can only act for themselves there.
func PersonWithoutRolesKQL(now time.Time) string {
	return tenor.And(
		DefaultPersonKQL(now),
		tenor.Not(tenor.Nested(tenor.FregEnhetsregisteretRelasjoner, tenor.Exists(tenor.FregTenorRelasjonsnavn))),
	)
}

// DeadPersonKQL gives persons with personstatus doed.
func DeadPersonKQL() string {
	return tenor.Eq(tenor.FregPersonstatus, tenor.PersonstatusDoed)
}

// FindPersons fetches count persons who match kql and exist both in Tenor and
// in Register for env. Empty kql gives DefaultPersonKQL, or DeadPersonKQL
// with dead. With dead, kql must be empty, and only persons who are dead in
// Register too (dateOfDeath) are kept. Persons who do not exist in Register,
// or with dead are alive there, are replaced with new ones from Tenor, in up
// to maxRegisterRounds rounds, and how many were replaced is written to log.
func FindPersons(ctx context.Context, c *tenor.Client, reg *register.Client, kql string, dead bool, count int, env string, log io.Writer) ([]Person, error) {
	if count < 1 || count > MaxCount {
		return nil, fmt.Errorf("%w: count must be between 1 and %d, got %d", errs.Invalid, MaxCount, count)
	}
	if dead && kql != "" {
		return nil, fmt.Errorf("%w: dead persons cannot be fetched with your own KQL", errs.Invalid)
	}
	if dead {
		kql = DeadPersonKQL()
	}
	seen := map[string]bool{}
	persons := make([]Person, 0, count)
	notInRegister, aliveInRegister := 0, 0
	for round := 0; round < maxRegisterRounds && len(persons) < count; round++ {
		candidates, err := fetchPersons(ctx, c, kql, count-len(persons))
		if err != nil {
			return nil, err
		}
		var unseen []personCandidate
		for _, k := range candidates {
			if !seen[k.personIdentifier] {
				seen[k.personIdentifier] = true
				unseen = append(unseen, k)
			}
		}
		if len(unseen) == 0 {
			break
		}

		ids := make([]string, len(unseen))
		for i, k := range unseen {
			ids[i] = k.personIdentifier
		}
		found, err := reg.LookupIdentifiers(ctx, ids, registerFields...)
		if err != nil {
			return nil, err
		}
		for _, k := range unseen {
			person, ok := found.Persons[k.personIdentifier]
			if !ok {
				notInRegister++
				continue
			}
			if dead && person.DateOfDeath == "" {
				aliveInRegister++
				continue
			}
			persons = append(persons, Person{Folkeregisterperson: k.doc, Party: &person})
			if len(persons) == count {
				break
			}
		}
	}
	if notInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d persons from Tenor do not exist and were replaced.\n", env, notInRegister)
	}
	if aliveInRegister > 0 {
		fmt.Fprintf(log, "Register (%s): %d persons who are dead in Tenor have no date of death in Register and were replaced.\n", env, aliveInRegister)
	}
	return persons, nil
}

// fetchPersons fetches count unique candidates from freg that match kql.
// Empty kql gives DefaultPersonKQL.
func fetchPersons(ctx context.Context, c *tenor.Client, kql string, count int) ([]personCandidate, error) {
	if kql == "" {
		kql = DefaultPersonKQL(time.Now())
	}
	documents, err := c.FetchMany(ctx, tenor.SourceFreg, kql, count)
	if err != nil {
		return nil, err
	}
	candidates := make([]personCandidate, 0, len(documents))
	for _, md := range documents {
		if k, ok := toPersonCandidate(md); ok {
			candidates = append(candidates, k)
		}
	}
	return candidates, nil
}

// toPersonCandidate turns a freg document into a candidate. Documents without
// a valid fødselsnummer are skipped, and kildedata that is not valid JSON is
// left out.
func toPersonCandidate(md tenor.Metadata) (personCandidate, bool) {
	if !personIdentifierRe.MatchString(md.ID) {
		return personCandidate{}, false
	}
	return personCandidate{personIdentifier: md.ID, doc: decodeKildedata[freg.Folkeregisterperson](md.Kildedata)}, true
}
