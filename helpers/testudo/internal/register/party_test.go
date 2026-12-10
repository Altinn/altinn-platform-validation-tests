package register

import (
	"errors"
	"testing"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/jsontest"
)

// One party of each type, with every field in Altinn.Register.Contracts set,
// so a field its struct lacks makes the test fail.
var contractParties = map[string]string{
	PartyTypePerson: `{
		"partyUuid": "00000000-0000-0000-0000-000000000001", "versionId": 1,
		"urn": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000000001",
		"externalUrn": "urn:altinn:person:identifier-no:25871999336", "partyId": 50001,
		"partyType": "person", "displayName": "First Middle Last",
		"createdAt": "2020-01-02T03:04:05+00:00", "modifiedAt": "2022-05-06T07:08:09+00:00",
		"isDeleted": true, "deletedAt": "2024-01-02T03:04:05+00:00",
		"user": {"userId": 50, "username": "username", "userIds": [50, 30], "usernames": ["username"]},
		"personIdentifier": "25871999336", "source": "npr",
		"firstName": "First", "middleName": "Middle", "lastName": "Last", "shortName": "Last First Middle",
		"address": {"municipalNumber": "0301", "municipalName": "OSLO", "streetName": "Street", "houseNumber": "42",
			"houseLetter": "A", "postalCode": "0150", "city": "OSLO"},
		"mailingAddress": {"address": "Street 42A", "postalCode": "0150", "city": "OSLO"},
		"dateOfBirth": "1919-07-25", "dateOfDeath": "2020-01-02"
	}`,
	PartyTypeOrganization: `{
		"partyUuid": "00000000-0000-0000-0000-000000000002", "versionId": 2,
		"urn": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000000002",
		"externalUrn": "urn:altinn:organization:identifier-no:123456785", "partyId": 50002,
		"partyType": "organization", "displayName": "FIRMA AS",
		"createdAt": "2020-01-02T03:04:05+00:00", "modifiedAt": "2022-05-06T07:08:09+00:00",
		"isDeleted": true, "deletedAt": "2024-01-02T03:04:05+00:00",
		"organizationIdentifier": "123456785", "source": "ccr", "unitStatus": "N", "unitType": "AS",
		"telephoneNumber": "22000000", "mobileNumber": "90000000", "faxNumber": "22000001",
		"emailAddress": "post@firma.example.com", "internetAddress": "www.firma.example.com",
		"mailingAddress": {"address": "Postboks 1", "postalCode": "0101", "city": "OSLO"},
		"businessAddress": {"address": "Street 1", "postalCode": "0150", "city": "OSLO"}
	}`,
	PartyTypeSelfIdentifiedUser: `{
		"partyUuid": "00000000-0000-0000-0000-000000000003", "versionId": 3,
		"urn": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000000003", "partyId": 50003,
		"partyType": "self-identified-user", "displayName": "user@example.com",
		"createdAt": "2020-01-02T03:04:05+00:00", "modifiedAt": "2022-05-06T07:08:09+00:00",
		"user": {"userId": 51, "username": "epost:user@example.com"},
		"selfIdentifiedUserType": "idporten-email", "email": "user@example.com"
	}`,
	PartyTypeSystemUser: `{
		"partyUuid": "00000000-0000-0000-0000-000000000004", "versionId": 4,
		"urn": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000000004",
		"partyType": "system-user", "displayName": "System user",
		"createdAt": "2020-01-02T03:04:05+00:00", "modifiedAt": "2022-05-06T07:08:09+00:00",
		"owner": {"partyUuid": "00000000-0000-0000-0000-000000000002",
			"urn": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000000002"},
		"systemUserType": "client-party-system-user"
	}`,
	PartyTypeEnterpriseUser: `{
		"partyUuid": "00000000-0000-0000-0000-000000000005", "versionId": 5,
		"urn": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000000005", "partyId": 50005,
		"partyType": "enterprise-user", "displayName": "Enterprise user",
		"createdAt": "2020-01-02T03:04:05+00:00", "modifiedAt": "2022-05-06T07:08:09+00:00",
		"user": {"userId": 52, "username": "enterprise"},
		"owner": {"partyUuid": "00000000-0000-0000-0000-000000000002",
			"urn": "urn:altinn:party:uuid:00000000-0000-0000-0000-000000000002"}
	}`,
}

// Each kind of party has exactly the fields in the contract: its own and what
// every party has, and no fields of the other kinds.
func TestPartiesFollowContract(t *testing.T) {
	structs := map[string]AnyParty{
		PartyTypePerson:             &Person{},
		PartyTypeOrganization:       &Organization{},
		PartyTypeSelfIdentifiedUser: &SelfIdentifiedUser{},
		PartyTypeSystemUser:         &SystemUser{},
		PartyTypeEnterpriseUser:     &EnterpriseUser{},
	}
	for partyType, doc := range contractParties {
		t.Run(partyType, func(t *testing.T) {
			p := structs[partyType]
			jsontest.RoundTrip(t, []byte(doc), p)
			if p.Common().PartyType != partyType {
				t.Errorf("partyType = %q", p.Common().PartyType)
			}
		})
	}
}

func TestDecodePartyPicksTheTypeForPartyType(t *testing.T) {
	for partyType, doc := range contractParties {
		p, err := DecodeParty([]byte(doc))
		if err != nil {
			t.Fatalf("%s: %v", partyType, err)
		}
		var ok bool
		switch partyType {
		case PartyTypePerson:
			_, ok = p.(*Person)
		case PartyTypeOrganization:
			_, ok = p.(*Organization)
		case PartyTypeSelfIdentifiedUser:
			_, ok = p.(*SelfIdentifiedUser)
		case PartyTypeSystemUser:
			_, ok = p.(*SystemUser)
		case PartyTypeEnterpriseUser:
			_, ok = p.(*EnterpriseUser)
		}
		if !ok {
			t.Errorf("%s: got %T", partyType, p)
		}
	}

	// A partyType testudo does not know gives what every party has.
	p, err := DecodeParty([]byte(`{"partyUuid":"u-1","partyType":"unknown-party","displayName":"X","futureField":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if party, ok := p.(*Party); !ok || party.PartyUUID != "u-1" || party.DisplayName != "X" {
		t.Errorf("got %T %+v", p, p)
	}

	if _, err := DecodeParty([]byte(`not json`)); !errors.Is(err, errs.InvalidResponse) {
		t.Errorf("not json: err = %v", err)
	}
}
