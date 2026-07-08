package chaincode

import (
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// ============================================================
// DID Smart Contract — DID Platform
// Channel : didchannel
// Org     : DidMSP only (must match configtx peer org ID)
// DB      : CouchDB
// Keys    : Composite keys → "DIDUser~<did>"
// ============================================================

type UserProfileContract struct {
	contractapi.Contract
}

// DIDContract is kept as a compatibility alias because existing methods use this receiver name.
type DIDContract = UserProfileContract

// DIDUser and nested profile types are defined in didmodels.go

// ============================================================
// CONSTANTS
// ============================================================
const (
	docTypeUser = "DIDUser"
	orgMSP      = "DidMSP"

	// Event names emitted for off-chain consumers
	eventDeleteUser                   = "DeleteUser"
	eventRegisterUser                 = "RegisterUser"
	eventUpdateVisasByDID             = "UpdateVisasByDID"
	eventUpdateUserProfile            = "UpdateUserProfile"
	eventUpdateBasicInfoByDID         = "UpdateBasicInfoByDID"
	eventUpdateEducationsByDID        = "UpdateEducationsByDID"
	eventUpdateMembershipsByDID       = "UpdateMembershipsByDID"
	eventUpdateContactInfoByDID       = "UpdateContactInfoByDID"
	eventUpdateExperiencesByDID       = "UpdateExperiencesByDID"
	eventDeleteDocumentHashByDID      = "DeleteDocumentHashByDID"
	eventUpdatePassportInfoByDID      = "UpdatePassportInfoByDID"
	eventUpdateForeignVisitsByDID     = "UpdateForeignVisitsByDID"
	eventUpdateResidenceInfoByDID     = "UpdateResidenceInfoByDID"
	eventUpdateCertificationsByDID    = "UpdateCertificationsByDID"
	eventAddOrUpdateDocumentHashByDID = "AddOrUpdateDocumentHashByDID"
)

// 1. RegisterUser — Create a new DID user on the ledger
func (c *DIDContract) RegisterUser(ctx contractapi.TransactionContextInterface, inputJSON string) error {
	return c.registerUserFromJSON(ctx, inputJSON)
}

// 2. GetUser — Read a user from the ledger by DID

func (c *DIDContract) GetUser(ctx contractapi.TransactionContextInterface, did string) (*DIDUser, error) {
	return c.getUserByDIDInternal(ctx, did)
}

// 3. UpdateUserProfile — Update user profile by DID
func (c *DIDContract) UpdateUserProfile(ctx contractapi.TransactionContextInterface, did string, profileJSON string, expectedVersion int) error {
	return c.updateUserProfileByDID(ctx, did, profileJSON, expectedVersion)
}

// 4. DeleteUser — Delete a user from the ledger by DID
func (c *DIDContract) DeleteUser(ctx contractapi.TransactionContextInterface, did string) error {
	return c.deleteUserByDIDInternal(ctx, did)
}

// 5.UpdateBasicInfoByDID updates only the basicInfo section for a DID user.
func (c *DIDContract) UpdateBasicInfoByDID(ctx contractapi.TransactionContextInterface, did string, basicInfoJSON string, expectedVersion int) error {
	return c.updateBasicInfoByDID(ctx, did, basicInfoJSON, expectedVersion)
}

// 6. UpdateResidenceInfoByDID updates only the residenceInfo section for a DID user.
func (c *DIDContract) UpdateResidenceInfoByDID(ctx contractapi.TransactionContextInterface, did string, residenceInfoJSON string, expectedVersion int) error {
	return c.updateResidenceInfoByDID(ctx, did, residenceInfoJSON, expectedVersion)
}

// 7. UpdateContactInfoByDID updates only the contactInfo section for a DID user.
func (c *DIDContract) UpdateContactInfoByDID(ctx contractapi.TransactionContextInterface, did string, contactInfoJSON string, expectedVersion int) error {
	return c.updateContactInfoByDID(ctx, did, contactInfoJSON, expectedVersion)
}

// 8. UpdateEducationsByDID updates only the educations section for a DID user.
func (c *DIDContract) UpdateEducationsByDID(ctx contractapi.TransactionContextInterface, did string, educationsJSON string, expectedVersion int) error {
	return c.updateEducationsByDID(ctx, did, educationsJSON, expectedVersion)
}

// 9. UpdateExperiencesByDID updates only the experiences section for a DID user.
func (c *DIDContract) UpdateExperiencesByDID(ctx contractapi.TransactionContextInterface, did string, experiencesJSON string, expectedVersion int) error {
	return c.updateExperiencesByDID(ctx, did, experiencesJSON, expectedVersion)
}

// 10. UpdateCertificationsByDID updates only the certifications section for a DID user.
func (c *DIDContract) UpdateCertificationsByDID(ctx contractapi.TransactionContextInterface, did string, certificationsJSON string, expectedVersion int) error {
	return c.updateCertificationsByDID(ctx, did, certificationsJSON, expectedVersion)
}

// 11. UpdateMembershipsByDID updates only the memberships section for a DID user.
func (c *DIDContract) UpdateMembershipsByDID(ctx contractapi.TransactionContextInterface, did string, membershipsJSON string, expectedVersion int) error {
	return c.updateMembershipsByDID(ctx, did, membershipsJSON, expectedVersion)
}

// 12. UpdatePassportInfoByDID updates only the passport section for a DID user.
func (c *DIDContract) UpdatePassportInfoByDID(ctx contractapi.TransactionContextInterface, did string, passportInfoJSON string, expectedVersion int) error {
	return c.updatePassportInfoByDID(ctx, did, passportInfoJSON, expectedVersion)
}

// 13. UpdateVisasByDID updates only the visas section for a DID user.
func (c *DIDContract) UpdateVisasByDID(ctx contractapi.TransactionContextInterface, did string, visasJSON string, expectedVersion int) error {
	return c.updateVisasByDID(ctx, did, visasJSON, expectedVersion)
}

// 14. UpdateForeignVisitsByDID updates only the foreignVisits section for a DID user.
func (c *DIDContract) UpdateForeignVisitsByDID(ctx contractapi.TransactionContextInterface, did string, foreignVisitsJSON string, expectedVersion int) error {
	return c.updateForeignVisitsByDID(ctx, did, foreignVisitsJSON, expectedVersion)
}

// 15. AddOrUpdateDocumentHashByDID upserts a single document hash by document ID for a DID user.
func (c *DIDContract) AddOrUpdateDocumentHashByDID(ctx contractapi.TransactionContextInterface, did string, documentID string, documentHash string) error {
	return c.addOrUpdateDocumentHashByDID(ctx, did, documentID, documentHash)
}

// 16. DeleteDocumentHashByDID deletes a single document hash by document ID for a DID user.
func (c *DIDContract) DeleteDocumentHashByDID(ctx contractapi.TransactionContextInterface, did string, documentID string) error {
	return c.deleteDocumentHashByDID(ctx, did, documentID)
}

// 17. GetDocumentHashByDID reads a single document hash by document ID for a DID user.
func (c *DIDContract) GetDocumentHashByDID(ctx contractapi.TransactionContextInterface, did string, documentID string) (string, error) {
	return c.getDocumentHashByDID(ctx, did, documentID)
}
