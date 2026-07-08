package businessprofile

import (
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

func (c *BusinessProfileContract) createBusinessProfileFromInput(ctx contractapi.TransactionContextInterface, businessProfileJSON string) error {

	if strings.TrimSpace(businessProfileJSON) == "" {
		return fmt.Errorf("businessProfileJSON JSON cannot be empty")
	}

	businessProfile, err := unmarshalBusinessProfile(businessProfileJSON)
	if err != nil {
		return err
	}

	trimBusinessProfile(businessProfile)
	if err := validateBusinessProfile(businessProfile); err != nil {
		return err
	}

	if err := verifyConsortiumWriter(ctx); err != nil {
		return err
	}

	compositeKey, err := createCompositeKey(ctx, businessProfile.UserDID, businessProfile.BusinessID)
	if err != nil {
		return err
	}

	businessAlreadyExists, err := businessAlreadyExists(ctx, compositeKey)
	if err != nil {
		return err
	}
	if businessAlreadyExists {
		return fmt.Errorf("business %s already exists", businessProfile.BusinessID)
	}

	if err := addBusinessInfo(ctx, compositeKey, businessProfile); err != nil {
		return err
	}

	if err := addToLedger(ctx, compositeKey, businessProfile); err != nil {
		return err
	}
	if err := addBusinessToUserIndex(ctx, businessProfile.UserDID, businessProfile.BusinessID); err != nil {
		return err
	}

	if err := emitEvent(ctx, eventCreateBusinessProfile, map[string]interface{}{
		"businessID": businessProfile.BusinessID,
		"userDID":    businessProfile.UserDID,
		"createdAt":  businessProfile.CreatedAt,
		"updatedAt":  businessProfile.UpdatedAt,
		"version":    businessProfile.Version,
	}); err != nil {
		return err
	}

	return nil
}

func (*BusinessProfileContract) getBusinessProfileFromLedger(ctx contractapi.TransactionContextInterface, userdid string, businessID string) (*BusinessProfile, error) {

	userdid = strings.TrimSpace(userdid)
	if userdid == "" {
		return nil, fmt.Errorf("did cannot be empty")
	}

	businessID = strings.TrimSpace(businessID)
	if businessID == "" {
		return nil, fmt.Errorf("businessID cannot be empty")
	}

	if err := verifyConsortiumWriter(ctx); err != nil {
		return nil, err
	}

	compositeKey, err := createCompositeKey(ctx, userdid, businessID)
	if err != nil {
		return nil, fmt.Errorf("failed to create composite key: %w", err)
	}

	businessProfile, err := getFromLedger(ctx, compositeKey, userdid, businessID)
	if err != nil {
		return nil, err
	}
	return businessProfile, nil
}

func (*BusinessProfileContract) getBusinessesByUserDID(ctx contractapi.TransactionContextInterface, userdid string) ([]*BusinessProfile, error) {
	userdid = strings.TrimSpace(userdid)
	if userdid == "" {
		return nil, fmt.Errorf("did cannot be empty")
	}

	if err := verifyConsortiumWriter(ctx); err != nil {
		return nil, err
	}

	idx, err := getUserBusinessIndex(ctx, userdid)
	if err != nil {
		return nil, err
	}
	businesses := make([]*BusinessProfile, 0)
	for _, businessID := range idx.BusinessIDs {
		compositeKey, keyErr := createCompositeKey(ctx, userdid, businessID)
		if keyErr != nil {
			return nil, fmt.Errorf("failed to create composite key: %w", keyErr)
		}
		bp, getErr := getFromLedger(ctx, compositeKey, userdid, businessID)
		if getErr != nil {
			continue
		}
		businesses = append(businesses, bp)
	}

	return businesses, nil
}

func (*BusinessProfileContract) deleteBusinessProfile(ctx contractapi.TransactionContextInterface, userdid string, businessID string) error {

	userdid = strings.TrimSpace(userdid)
	if userdid == "" {
		return fmt.Errorf("did cannot be empty")
	}

	businessID = strings.TrimSpace(businessID)
	if businessID == "" {
		return fmt.Errorf("businessID cannot be empty")
	}

	if err := verifyConsortiumWriter(ctx); err != nil {
		return err
	}

	compositeKey, err := createCompositeKey(ctx, userdid, businessID)
	if err != nil {
		return fmt.Errorf("failed to create composite key: %w", err)
	}

	_, err = getFromLedger(ctx, compositeKey, userdid, businessID)
	if err != nil {
		return err
	}

	if err := deleteFromLedger(ctx, compositeKey); err != nil {
		return err
	}
	if err := removeBusinessFromUserIndex(ctx, userdid, businessID); err != nil {
		return err
	}

	if err := emitEvent(ctx, eventDeleteBusinessProfile, map[string]interface{}{
		"businessID": businessID,
		"userDID":    userdid,
	}); err != nil {
		return err
	}

	return nil
}

func addBusinessToUserIndex(ctx contractapi.TransactionContextInterface, userdid string, businessID string) error {
	idx, err := getUserBusinessIndex(ctx, userdid)
	if err != nil {
		return err
	}
	for _, id := range idx.BusinessIDs {
		if id == businessID {
			return nil
		}
	}
	idx.BusinessIDs = append(idx.BusinessIDs, businessID)
	return putUserBusinessIndex(ctx, idx)
}

func removeBusinessFromUserIndex(ctx contractapi.TransactionContextInterface, userdid string, businessID string) error {
	idx, err := getUserBusinessIndex(ctx, userdid)
	if err != nil {
		return err
	}
	filtered := make([]string, 0, len(idx.BusinessIDs))
	for _, id := range idx.BusinessIDs {
		if id != businessID {
			filtered = append(filtered, id)
		}
	}
	idx.BusinessIDs = filtered
	return putUserBusinessIndex(ctx, idx)
}

func (c *BusinessProfileContract) updateBusinessProfileFromInput(ctx contractapi.TransactionContextInterface, userdid string, businessID string, businessProfileJSON string, expectedVersion int) error {

	if strings.TrimSpace(businessProfileJSON) == "" {
		return fmt.Errorf("businessProfileJSON JSON cannot be empty")
	}

	if strings.TrimSpace(userdid) == "" {
		return fmt.Errorf("did cannot be empty")
	}

	if strings.TrimSpace(businessID) == "" {
		return fmt.Errorf("businessID cannot be empty")
	}

	if err := verifyConsortiumWriter(ctx); err != nil {
		return err
	}

	compositeKey, err := createCompositeKey(ctx, userdid, businessID)
	if err != nil {
		return fmt.Errorf("failed to create composite key: %w", err)
	}

	businessProfile, err := getFromLedger(ctx, compositeKey, userdid, businessID)
	if err != nil {
		return err
	}

	if expectedVersion > 0 && businessProfile.Version != expectedVersion {
		return fmt.Errorf("version conflict: you read version %d but ledger has version %d — re-read and retry", expectedVersion, businessProfile.Version)
	}

	updatedBusinessProfile, err := unmarshalBusinessProfile(businessProfileJSON)
	if err != nil {
		return err
	}

	trimBusinessProfile(updatedBusinessProfile)
	if err := validateBusinessProfile(updatedBusinessProfile); err != nil {
		return err
	}

	// Path parameters are authoritative for record identity.
	if updatedBusinessProfile.BusinessID != businessID {
		return fmt.Errorf("businessID mismatch with requested resource")
	}
	if updatedBusinessProfile.UserDID != userdid {
		return fmt.Errorf("userDID mismatch with requested resource")
	}

	// Preserve immutable / server-managed fields from the existing ledger record.
	// Clients that omit these on PUT should not zero them; version + updatedAt are bumped below.
	updatedBusinessProfile.DocType = businessProfile.DocType
	updatedBusinessProfile.CreatedAt = businessProfile.CreatedAt
	updatedBusinessProfile.Version = businessProfile.Version

	err = updateBusinessProfileInfo(ctx, updatedBusinessProfile)
	if err != nil {
		return err
	}

	if err := addToLedger(ctx, compositeKey, updatedBusinessProfile); err != nil {
		return err
	}

	if err := emitEvent(ctx, eventUpdateBusinessProfile, map[string]interface{}{
		"businessID": updatedBusinessProfile.BusinessID,
		"userDID":    updatedBusinessProfile.UserDID,
		"updatedAt":  updatedBusinessProfile.UpdatedAt,
		"version":    updatedBusinessProfile.Version,
	}); err != nil {
		return err
	}

	return nil
}

func (*BusinessProfileContract) repairUserBusinessIndex(ctx contractapi.TransactionContextInterface, userdid string) (*RepairBusinessIndexResult, error) {
	userdid = strings.TrimSpace(userdid)
	if userdid == "" {
		return nil, fmt.Errorf("did cannot be empty")
	}

	if err := verifyConsortiumWriter(ctx); err != nil {
		return nil, err
	}

	currentIndex, err := getUserBusinessIndex(ctx, userdid)
	if err != nil {
		return nil, err
	}

	ledgerIDs, scanned, err := collectBusinessIDsFromLedger(ctx, userdid)
	if err != nil {
		return nil, err
	}

	before := append([]string{}, currentIndex.BusinessIDs...)
	after := append([]string{}, ledgerIDs...)
	added, removed := diffBusinessIDs(before, after)

	currentIndex.BusinessIDs = after
	if err := putUserBusinessIndex(ctx, currentIndex); err != nil {
		return nil, err
	}

	result := &RepairBusinessIndexResult{
		UserDID:        userdid,
		Before:         before,
		After:          after,
		Added:          added,
		Removed:        removed,
		Repaired:       len(added) > 0 || len(removed) > 0,
		ScannedRecords: scanned,
	}

	if err := emitEvent(ctx, eventRepairBusinessIndex, result); err != nil {
		return nil, err
	}
	return result, nil
}

func diffBusinessIDs(before, after []string) (added []string, removed []string) {
	beforeSet := make(map[string]struct{}, len(before))
	afterSet := make(map[string]struct{}, len(after))
	for _, id := range before {
		beforeSet[id] = struct{}{}
	}
	for _, id := range after {
		afterSet[id] = struct{}{}
	}

	for _, id := range after {
		if _, ok := beforeSet[id]; !ok {
			added = append(added, id)
		}
	}
	for _, id := range before {
		if _, ok := afterSet[id]; !ok {
			removed = append(removed, id)
		}
	}
	return added, removed
}
