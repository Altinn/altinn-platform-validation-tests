package register

// The parties as Register serves them, with the types and names in
// Altinn.Register.Contracts (altinn-register, src/pkgs/Altinn.Register.Contracts):
// Party has what every party has, and Person, Organization,
// SelfIdentifiedUser, SystemUser and EnterpriseUser add their own fields.
// partyType says which one a party is.

import (
	"encoding/json"
	"fmt"

	"github.com/Altinn/altinn-platform-validation-tests/helpers/testudo/internal/errs"
)

// Party types in partyType (PartyType). The list is not exhaustive.
const (
	PartyTypePerson             = "person"
	PartyTypeOrganization       = "organization"
	PartyTypeSelfIdentifiedUser = "self-identified-user"
	PartyTypeSystemUser         = "system-user"
	PartyTypeEnterpriseUser     = "enterprise-user"
)

// Sources in source: PersonSource for persons and OrganizationSource for
// organizations. The lists are not exhaustive.
const (
	// PersonSourceNPR is Folkeregisteret.
	PersonSourceNPR = "npr"
	// OrganizationSourceCCR is Enhetsregisteret.
	OrganizationSourceCCR = "ccr"
	// OrganizationSourceSIRE is the companies Skatteetaten registers (SIRE).
	OrganizationSourceSIRE = "sire"
)

// Types in selfIdentifiedUserType (SelfIdentifiedUserType). The list is not
// exhaustive.
const (
	SelfIdentifiedUserTypeLegacy        = "legacy"
	SelfIdentifiedUserTypeEdu           = "edu"
	SelfIdentifiedUserTypeIDPortenEmail = "idporten-email"
)

// Types in systemUserType (SystemUserType). The list is not exhaustive.
const (
	SystemUserTypeFirstParty  = "first-party-system-user"
	SystemUserTypeClientParty = "client-party-system-user"
)

// Party is what every party has, whatever its partyType. Which fields are set
// depends on which fields were requested.
type Party struct {
	PartyUUID   string     `json:"partyUuid"`
	VersionID   uint64     `json:"versionId,omitempty"`
	Urn         string     `json:"urn,omitempty"`
	ExternalUrn string     `json:"externalUrn,omitempty"`
	PartyID     uint32     `json:"partyId,omitempty"`
	PartyType   string     `json:"partyType,omitempty"`
	DisplayName string     `json:"displayName,omitempty"`
	CreatedAt   string     `json:"createdAt,omitempty"`
	ModifiedAt  string     `json:"modifiedAt,omitempty"`
	IsDeleted   bool       `json:"isDeleted,omitempty"`
	DeletedAt   string     `json:"deletedAt,omitempty"`
	User        *PartyUser `json:"user,omitempty"`
}

// Common gives the fields every party has. Through embedding, every kind of
// party has it, so they are all AnyParty.
func (p *Party) Common() *Party {
	return p
}

// AnyParty is a party of any kind: *Person, *Organization,
// *SelfIdentifiedUser, *SystemUser or *EnterpriseUser, or *Party for a
// partyType testudo does not know. It is never a nil pointer.
type AnyParty interface {
	Common() *Party
}

// Person is a party with partyType person.
//
// @Description	The person in Register.
type Person struct {
	Party
	// Source is where Register has the person from, e.g. npr.
	Source           string          `json:"source,omitempty"`
	MailingAddress   *MailingAddress `json:"mailingAddress,omitempty"`
	PersonIdentifier string          `json:"personIdentifier,omitempty"`
	FirstName        string          `json:"firstName,omitempty"`
	MiddleName       string          `json:"middleName,omitempty"`
	LastName         string          `json:"lastName,omitempty"`
	ShortName        string          `json:"shortName,omitempty"`
	Address          *StreetAddress  `json:"address,omitempty"`
	DateOfBirth      string          `json:"dateOfBirth,omitempty"`
	DateOfDeath      string          `json:"dateOfDeath,omitempty"`
}

// Organization is a party with partyType organization.
//
// @Description	The organization in Register.
type Organization struct {
	Party
	// Source is where Register has the organization from, e.g. ccr.
	Source                 string          `json:"source,omitempty"`
	MailingAddress         *MailingAddress `json:"mailingAddress,omitempty"`
	OrganizationIdentifier string          `json:"organizationIdentifier,omitempty"`
	UnitStatus             string          `json:"unitStatus,omitempty"`
	UnitType               string          `json:"unitType,omitempty"`
	TelephoneNumber        string          `json:"telephoneNumber,omitempty"`
	MobileNumber           string          `json:"mobileNumber,omitempty"`
	FaxNumber              string          `json:"faxNumber,omitempty"`
	EmailAddress           string          `json:"emailAddress,omitempty"`
	InternetAddress        string          `json:"internetAddress,omitempty"`
	BusinessAddress        *MailingAddress `json:"businessAddress,omitempty"`
}

// SelfIdentifiedUser is a party with partyType self-identified-user.
type SelfIdentifiedUser struct {
	Party
	SelfIdentifiedUserType string `json:"selfIdentifiedUserType,omitempty"`
	Email                  string `json:"email,omitempty"`
}

// SystemUser is a party with partyType system-user.
type SystemUser struct {
	Party
	Owner          *PartyRef `json:"owner,omitempty"`
	SystemUserType string    `json:"systemUserType,omitempty"`
}

// EnterpriseUser is a party with partyType enterprise-user.
type EnterpriseUser struct {
	Party
	Owner *PartyRef `json:"owner,omitempty"`
}

// PartyUser is the user of a party.
type PartyUser struct {
	UserID    uint32   `json:"userId,omitempty"`
	Username  string   `json:"username,omitempty"`
	UserIDs   []uint32 `json:"userIds,omitempty"`
	Usernames []string `json:"usernames,omitempty"`
}

// The sources of external roles in Register (ExternalRoleSource in
// Altinn.Register.Contracts).
const (
	// ExternalRoleSourceCCR is Enhetsregisteret, the Central Coordinating
	// Register: e.g. daglig-leder or revisor.
	ExternalRoleSourceCCR = "ccr"
	// ExternalRoleSourceCRA is Sivilrettsforvaltningen, the Civil Rights
	// Authority: what a verge may do for the ward, e.g. nav-pensjon.
	ExternalRoleSourceCRA = "cra"
)

// ExternalRoleRef is a role from another register, as in Register's
// ExternalRoleAssignment, e.g. source ccr and identifier daglig-leder.
type ExternalRoleRef struct {
	Source     string `json:"source"`
	Identifier string `json:"identifier"`
	URN        string `json:"urn"`
}

// NewExternalRoleRef gives the role with the identifier from the source, with
// its URN, e.g. urn:altinn:external-role:ccr:daglig-leder.
func NewExternalRoleRef(source, identifier string) ExternalRoleRef {
	return ExternalRoleRef{Source: source, Identifier: identifier, URN: "urn:altinn:external-role:" + source + ":" + identifier}
}

// PartyRef refers to another party, e.g. the owner of a system user.
type PartyRef struct {
	PartyUUID string `json:"partyUuid"`
	Urn       string `json:"urn,omitempty"`
}

// StreetAddress is the address of a person.
type StreetAddress struct {
	MunicipalNumber string `json:"municipalNumber,omitempty"`
	MunicipalName   string `json:"municipalName,omitempty"`
	StreetName      string `json:"streetName,omitempty"`
	HouseNumber     string `json:"houseNumber,omitempty"`
	HouseLetter     string `json:"houseLetter,omitempty"`
	PostalCode      string `json:"postalCode,omitempty"`
	City            string `json:"city,omitempty"`
}

// MailingAddress is a mailing address, or the business address of an
// organization.
type MailingAddress struct {
	Address    string `json:"address,omitempty"`
	PostalCode string `json:"postalCode,omitempty"`
	City       string `json:"city,omitempty"`
}

// DecodeParty decodes a party from Register into the type for its partyType.
// A partyType testudo does not know gives *Party, with only what every party
// has.
func DecodeParty(data []byte) (AnyParty, error) {
	var head struct {
		PartyType string `json:"partyType"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("%w: Register: %v", errs.InvalidResponse, err)
	}
	var p AnyParty
	switch head.PartyType {
	case PartyTypePerson:
		p = &Person{}
	case PartyTypeOrganization:
		p = &Organization{}
	case PartyTypeSelfIdentifiedUser:
		p = &SelfIdentifiedUser{}
	case PartyTypeSystemUser:
		p = &SystemUser{}
	case PartyTypeEnterpriseUser:
		p = &EnterpriseUser{}
	default:
		p = &Party{}
	}
	if err := json.Unmarshal(data, p); err != nil {
		return nil, fmt.Errorf("%w: Register: %v", errs.InvalidResponse, err)
	}
	return p, nil
}
