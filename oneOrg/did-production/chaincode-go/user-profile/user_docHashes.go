package chaincode

import (
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

func (c *DIDContract) addOrUpdateDocumentHashByDID(ctx contractapi.TransactionContextInterface, did string, documentID string, documentHash string) error {

	did = strings.TrimSpace(did)
	documentID = strings.TrimSpace(documentID)
	documentHash = strings.TrimSpace(documentHash)

	if did == "" {
		return fmt.Errorf("did cannot be empty")
	}
	if documentID == "" {
		return fmt.Errorf("documentID cannot be empty")
	}
	if documentHash == "" {
		return fmt.Errorf("documentHash cannot be empty")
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

	if user.DocumentHashes == nil {
		user.DocumentHashes = map[string]string{}
	}
	user.DocumentHashes[documentID] = documentHash

	now, err := getTxTimestamp(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx timestamp: %w", err)
	}
	user.UpdatedAt = now
	user.Version++

	if err := addToLedger(ctx, compositeKey, user); err != nil {
		return err
	}

	return emitEvent(ctx, eventAddOrUpdateDocumentHashByDID, map[string]interface{}{
		"id":            user.ID,
		"did":           did,
		"documentId":    documentID,
		"changedFields": []string{"documentHashes"},
	})
}

func (c *DIDContract) deleteDocumentHashByDID(ctx contractapi.TransactionContextInterface, did string, documentID string) error {

	did = strings.TrimSpace(did)
	documentID = strings.TrimSpace(documentID)

	if did == "" {
		return fmt.Errorf("did cannot be empty")
	}
	if documentID == "" {
		return fmt.Errorf("documentID cannot be empty")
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

	if user.DocumentHashes == nil {
		return fmt.Errorf("document hash not found: %s", documentID)
	}

	if _, ok := user.DocumentHashes[documentID]; !ok {
		return fmt.Errorf("document hash not found: %s", documentID)
	}
	delete(user.DocumentHashes, documentID)

	now, err := getTxTimestamp(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx timestamp: %w", err)
	}
	user.UpdatedAt = now
	user.Version++

	if err := addToLedger(ctx, compositeKey, user); err != nil {
		return err
	}

	return emitEvent(ctx, eventDeleteDocumentHashByDID, map[string]interface{}{
		"id":            user.ID,
		"did":           did,
		"documentId":    documentID,
		"changedFields": []string{"documentHashes"},
	})
}

func (c *DIDContract) getDocumentHashByDID(ctx contractapi.TransactionContextInterface, did string, documentID string) (string, error) {

	did = strings.TrimSpace(did)
	documentID = strings.TrimSpace(documentID)

	if did == "" {
		return "", fmt.Errorf("did cannot be empty")
	}

	if documentID == "" {
		return "", fmt.Errorf("documentID cannot be empty")
	}

	if err := c.verifydidOrg(ctx); err != nil {
		return "", err
	}

	compositeKey, err := c.createCompositeKey(ctx, did)
	if err != nil {
		return "", fmt.Errorf("failed to create composite key: %w", err)
	}
	user, err := getUserFromLedger(ctx, compositeKey, did)
	if err != nil {
		return "", err
	}

	if user.DocumentHashes == nil {
		return "", fmt.Errorf("document hash not found: %s", documentID)
	}

	hash, ok := user.DocumentHashes[documentID]
	if !ok {
		return "", fmt.Errorf("document hash not found: %s", documentID)
	}

	return hash, nil
}
