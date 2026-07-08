package chaincode

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// ====================== Register User Helper ======================

func (c *DIDContract) registerUserFromJSON(ctx contractapi.TransactionContextInterface, inputJSON string) error {

	if strings.TrimSpace(inputJSON) == "" {
		return fmt.Errorf("inputJSON JSON cannot be empty")
	}

	registerInfo, err := unmarshalUserRegisterInfo([]byte(inputJSON))
	if err != nil {
		return err
	}

	trimUserRegisterInfo(registerInfo)
	if err := validateUserRegisterInfo(registerInfo); err != nil {
		return err
	}

	user := userRegisterInfoToDIDUser(registerInfo)

	if err := c.verifydidOrg(ctx); err != nil {
		return err
	}

	compositeKey, err := c.createCompositeKey(ctx, user.DID)
	if err != nil {
		return err
	}

	existing, err := userAlreadyExisted(ctx, compositeKey)
	if err != nil {
		return err
	}
	if existing {
		return fmt.Errorf("user already registered: %s", user.DID)
	}

	if err := addUserRegisterInfo(ctx, &user); err != nil {
		return err
	}

	if err := addToLedger(ctx, compositeKey, &user); err != nil {
		return err
	}

	if err := emitEvent(ctx, eventRegisterUser, map[string]string{
		"id":  user.ID,
		"did": user.DID,
	}); err != nil {
		return err
	}

	return nil
}

func unmarshalUserRegisterInfo(data []byte) (*RegisterInfo, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("input data cannot be empty")
	}

	var registerInfo RegisterInfo
	if err := json.Unmarshal(data, &registerInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal register info: %w", err)
	}

	return &registerInfo, nil
}

func trimUserRegisterInfo(info *RegisterInfo) {
	info.ID = strings.TrimSpace(info.ID)
	info.DID = strings.TrimSpace(info.DID)
	info.FirstName = strings.TrimSpace(info.FirstName)
	info.LastName = strings.TrimSpace(info.LastName)
	info.Email = strings.ToLower(strings.TrimSpace(info.Email))
	info.PhoneNumber = strings.TrimSpace(info.PhoneNumber)
	info.NationalID = strings.TrimSpace(info.NationalID)
	info.WalletPublicKey = strings.TrimSpace(info.WalletPublicKey)
}

func validateUserRegisterInfo(info *RegisterInfo) error {

	if info.ID == "" {
		return fmt.Errorf("id is required")
	}
	if info.DID == "" {
		return fmt.Errorf("did is required")
	}
	if info.FirstName == "" {
		return fmt.Errorf("userNameFirstName is required")
	}
	if info.LastName == "" {
		return fmt.Errorf("userNameLastName is required")
	}
	if info.Email == "" {
		return fmt.Errorf("email is required")
	}
	if info.PhoneNumber == "" {
		return fmt.Errorf("phoneNumber is required")
	}
	if info.NationalID == "" {
		return fmt.Errorf("nationalId is required")
	}
	if info.WalletPublicKey == "" {
		return fmt.Errorf("walletPublicKey is required")
	}
	return nil
}

func userRegisterInfoToDIDUser(info *RegisterInfo) DIDUser {
	return DIDUser{
		ID:        info.ID,
		DID:       info.DID,
		PublicKey: info.WalletPublicKey,
		BasicInfo: BasicInfo{
			FirstName:  info.FirstName,
			LastName:   info.LastName,
			NationalID: info.NationalID,
		},
		ContactInfo: ContactInfo{
			PhoneNumbers: []string{info.PhoneNumber},
			Emails:       []string{info.Email},
		},
	}
}

func addUserRegisterInfo(ctx contractapi.TransactionContextInterface, user *DIDUser) error {

	now, err := getTxTimestamp(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx timestamp: %w", err)
	}
	// Registration accepts RegisterInfo-only payload.
	normalizeUserCollections(user)

	user.DocType = docTypeUser
	// Off-chain verification is required before this transaction; on-chain record reflects verified status.
	user.IsVerified = true
	user.Version = 1
	user.CreatedAt = now
	user.UpdatedAt = now
	return nil
}

// =========================== Get User by DID ===========================

func (c *DIDContract) getUserByDIDInternal(ctx contractapi.TransactionContextInterface, did string) (*DIDUser, error) {

	did = strings.TrimSpace(did)
	if did == "" {
		return nil, fmt.Errorf("did cannot be empty")
	}

	if err := c.verifydidOrg(ctx); err != nil {
		return nil, err
	}

	compositeKey, err := c.createCompositeKey(ctx, did)
	if err != nil {
		return nil, fmt.Errorf("failed to create composite key: %w", err)
	}

	user, err := getUserFromLedger(ctx, compositeKey, did)
	if err != nil {
		return nil, err
	}

	return user, nil
}

////////////////////////// Delete User by DID //////////////////////////

func (c *DIDContract) deleteUserByDIDInternal(ctx contractapi.TransactionContextInterface, did string) error {
	did = strings.TrimSpace(did)
	if did == "" {
		return fmt.Errorf("did cannot be empty")
	}

	if err := c.verifydidOrg(ctx); err != nil {
		return err
	}

	compositeKey, err := c.createCompositeKey(ctx, did)
	if err != nil {
		return fmt.Errorf("failed to create composite key: %w", err)
	}

	user, err := getUserFromLedger(ctx, compositeKey, did)
	if err != nil {
		return err
	}

	if err := deleteUserFromLedger(ctx, compositeKey); err != nil {
		return err
	}
	if err := emitEvent(ctx, eventDeleteUser, map[string]string{
		"id":  user.ID,
		"did": did,
	}); err != nil {
		return err
	}

	return nil
}

func deleteUserFromLedger(ctx contractapi.TransactionContextInterface, compositeKey string) error {
	if err := ctx.GetStub().DelState(compositeKey); err != nil {
		return fmt.Errorf("failed to delete from ledger: %w", err)
	}
	return nil
}
