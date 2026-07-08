package chaincode

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// ============================================================
// HELPER — Composite ledger key → "DIDUser~<did>"
// ============================================================
func (c *DIDContract) createCompositeKey(ctx contractapi.TransactionContextInterface, did string) (string, error) {
	key, err := ctx.GetStub().CreateCompositeKey(docTypeUser, []string{did})
	if err != nil {
		return "", fmt.Errorf("failed to create composite key: %w", err)
	}
	return key, nil
}

// ============================================================
// HELPER — Fabric transaction timestamp (deterministic)
// Same value on all peers for the same transaction
// ============================================================
func getTxTimestamp(ctx contractapi.TransactionContextInterface) (string, error) {
	txTimestamp, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return "", fmt.Errorf("failed to get tx timestamp: %w", err)
	}
	return time.Unix(txTimestamp.Seconds, 0).UTC().Format(time.RFC3339), nil
}

// ============================================================
// HELPER — Verify caller is DidMSP
// ============================================================
func (c *DIDContract) verifydidOrg(ctx contractapi.TransactionContextInterface) error {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("failed to get MSP ID: %w", err)
	}
	if mspID != orgMSP {
		return fmt.Errorf("unauthorized: caller is not permitted to perform this action")
	}
	return nil
}

// ============================================================
// HELPER — Emit a chaincode event with a JSON payload
// Allows off-chain apps (event listeners) to react to changes
// ============================================================
func emitEvent(ctx contractapi.TransactionContextInterface, eventName string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	if err := ctx.GetStub().SetEvent(eventName, data); err != nil {
		return fmt.Errorf("failed to emit event %s: %w", eventName, err)
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func userAlreadyExisted(ctx contractapi.TransactionContextInterface, compositeKey string) (bool, error) {

	existing, err := ctx.GetStub().GetState(compositeKey)
	if err != nil {
		return false, fmt.Errorf("failed to read ledger: %w", err)
	}
	return existing != nil, nil
}

func addToLedger(ctx contractapi.TransactionContextInterface, compositeKey string, user *DIDUser) error {
	userBytes, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}
	if err := ctx.GetStub().PutState(compositeKey, userBytes); err != nil {
		return fmt.Errorf("failed to write to ledger: %w", err)
	}
	return nil
}

func getUserFromLedger(ctx contractapi.TransactionContextInterface, compositeKey string, did string) (*DIDUser, error) {

	userBytes, err := ctx.GetStub().GetState(compositeKey)

	if err != nil {
		return nil, fmt.Errorf("failed to read from ledger: %w", err)
	}
	if userBytes == nil {
		return nil, fmt.Errorf("user not found: %s", did)
	}

	user, err := unmarshalUser(userBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	if user.DocType != docTypeUser {
		return nil, fmt.Errorf("invalid document type: expected %s, got %s", docTypeUser, user.DocType)
	}

	if user.DID != did {
		return nil, fmt.Errorf("data integrity error: DID mismatch")
	}

	normalizeUserCollections(&user)

	return &user, nil
}

func unmarshalUser(data []byte) (DIDUser, error) {

	var user DIDUser

	if data == nil {
		return DIDUser{}, fmt.Errorf("data is nil")
	}
	if err := json.Unmarshal(data, &user); err != nil {
		return DIDUser{}, fmt.Errorf("failed to unmarshal user: %w", err)
	}
	return user, nil
}

func normalizeUserCollections(user *DIDUser) {

	if user.DocumentHashes == nil {
		user.DocumentHashes = map[string]string{}
	}
	if user.ContactInfo.PhoneNumbers == nil {
		user.ContactInfo.PhoneNumbers = []string{}
	}
	if user.ContactInfo.Websites == nil {
		user.ContactInfo.Websites = []string{}
	}
	if user.ContactInfo.Emails == nil {
		user.ContactInfo.Emails = []string{}
	}
	if user.Educations == nil {
		user.Educations = []Education{}
	}
	if user.Experiences == nil {
		user.Experiences = []Experience{}
	}
	if user.Certifications == nil {
		user.Certifications = []Certification{}
	}
	if user.Memberships == nil {
		user.Memberships = []Membership{}
	}
	if user.Visas == nil {
		user.Visas = []Visa{}
	}
	if user.ForeignVisits == nil {
		user.ForeignVisits = []ForeignVisit{}
	}
}
