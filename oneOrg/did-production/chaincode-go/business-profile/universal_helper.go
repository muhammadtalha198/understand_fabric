package businessprofile

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

func verifydidOrg(ctx contractapi.TransactionContextInterface) error {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("failed to get MSP ID: %w", err)
	}
	if mspID != orgMSP {
		return fmt.Errorf("unauthorized: caller is not permitted to perform this action")
	}
	return nil
}

func createCompositeKey(ctx contractapi.TransactionContextInterface, userdid string, businessID string) (string, error) {

	key, err := ctx.GetStub().CreateCompositeKey(docTypeBusinessProfile, []string{userdid, businessID})
	if err != nil {
		return "", fmt.Errorf("failed to create composite key: %w", err)
	}
	return key, nil
}

func getTxTimestamp(ctx contractapi.TransactionContextInterface) (string, error) {
	txTimestamp, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return "", fmt.Errorf("failed to get tx timestamp: %w", err)
	}
	return time.Unix(txTimestamp.Seconds, 0).UTC().Format(time.RFC3339), nil
}

func addToLedger(ctx contractapi.TransactionContextInterface, compositeKey string, businessProfile *BusinessProfile) error {
	businessProfileBytes, err := json.Marshal(businessProfile)
	if err != nil {
		return fmt.Errorf("failed to marshal businessProfile: %w", err)
	}
	err = ctx.GetStub().PutState(compositeKey, businessProfileBytes)
	if err != nil {
		return fmt.Errorf("failed to put state: %w", err)
	}

	return nil
}

func emitEvent(ctx contractapi.TransactionContextInterface, eventName string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	if err := ctx.GetStub().SetEvent(eventName, b); err != nil {
		return fmt.Errorf("failed to emit event %q: %w", eventName, err)
	}
	return nil
}

func getFromLedger(ctx contractapi.TransactionContextInterface, compositeKey string, userdid string, businessID string) (*BusinessProfile, error) {

	businessProfileBytes, err := ctx.GetStub().GetState(compositeKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get business profile from ledger: %w", err)
	}
	if businessProfileBytes == nil {
		return nil, fmt.Errorf("business profile not found")
	}

	var businessProfile BusinessProfile
	if err := json.Unmarshal(businessProfileBytes, &businessProfile); err != nil {
		return nil, fmt.Errorf("failed to unmarshal business profile: %w", err)
	}

	if businessProfile.UserDID != userdid {
		return nil, fmt.Errorf("business profile not found")
	}

	if businessProfile.BusinessID != businessID {
		return nil, fmt.Errorf("business profile not found")
	}

	if businessProfile.DocType != docTypeBusinessProfile {
		return nil, fmt.Errorf("business profile not found")
	}

	return &businessProfile, nil
}

func userBizIndexKey(ctx contractapi.TransactionContextInterface, userdid string) (string, error) {
	key, err := ctx.GetStub().CreateCompositeKey(docTypeBusinessProfile, []string{userdid})
	if err != nil {
		return "", fmt.Errorf("failed to create user business index key: %w", err)
	}
	return key, nil
}

func getUserBusinessIndex(ctx contractapi.TransactionContextInterface, userdid string) (*UserBusinessIndex, error) {
	key, err := userBizIndexKey(ctx, userdid)
	if err != nil {
		return nil, err
	}
	raw, err := ctx.GetStub().GetState(key)
	if err != nil {
		return nil, fmt.Errorf("failed to read user business index: %w", err)
	}
	if raw == nil {
		return &UserBusinessIndex{
			DocType:     docTypeBusinessProfile,
			UserDID:     userdid,
			BusinessIDs: []string{},
		}, nil
	}

	var idx UserBusinessIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user business index: %w", err)
	}
	if idx.DocType == "" {
		idx.DocType = docTypeBusinessProfile
	}
	if idx.UserDID == "" {
		idx.UserDID = userdid
	}
	if idx.BusinessIDs == nil {
		idx.BusinessIDs = []string{}
	}
	return &idx, nil
}

func putUserBusinessIndex(ctx contractapi.TransactionContextInterface, idx *UserBusinessIndex) error {
	key, err := userBizIndexKey(ctx, idx.UserDID)
	if err != nil {
		return err
	}
	idx.DocType = docTypeBusinessProfile
	b, err := json.Marshal(idx)
	if err != nil {
		return fmt.Errorf("failed to marshal user business index: %w", err)
	}
	if err := ctx.GetStub().PutState(key, b); err != nil {
		return fmt.Errorf("failed to persist user business index: %w", err)
	}
	return nil
}

func collectBusinessIDsFromLedger(ctx contractapi.TransactionContextInterface, userdid string) ([]string, int, error) {
	iter, err := ctx.GetStub().GetStateByPartialCompositeKey(docTypeBusinessProfile, []string{userdid})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query business profile state by userDID: %w", err)
	}
	defer iter.Close()

	ids := make([]string, 0)
	scanned := 0
	seen := map[string]struct{}{}

	for iter.HasNext() {
		kv, nextErr := iter.Next()
		if nextErr != nil {
			return nil, scanned, fmt.Errorf("failed to iterate business profile state: %w", nextErr)
		}
		scanned++

		_, attrs, splitErr := ctx.GetStub().SplitCompositeKey(kv.Key)
		if splitErr != nil {
			return nil, scanned, fmt.Errorf("failed to parse composite key %q: %w", kv.Key, splitErr)
		}

		// Shared objectType is used for both:
		// - index key: [userDID]
		// - profile key: [userDID, businessID]
		// We only want profile rows here.
		if len(attrs) != 2 {
			continue
		}
		businessID := attrs[1]
		if _, ok := seen[businessID]; ok {
			continue
		}
		seen[businessID] = struct{}{}
		ids = append(ids, businessID)
	}

	sort.Strings(ids)
	return ids, scanned, nil
}
