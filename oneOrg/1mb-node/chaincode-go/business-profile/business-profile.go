package businessprofile

import (
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

type BusinessProfileContract struct {
	contractapi.Contract
}

const (
	docTypeBusinessProfile = "BusinessProfile"
	orgMSP                 = "OneMbMSP"

	// Event names emitted for off-chain consumers
	eventCreateBusinessProfile = "CreateBusinessProfile"
	eventDeleteBusinessProfile = "DeleteBusinessProfile"
	eventUpdateBusinessProfile = "UpdateBusinessProfile"
	eventRepairBusinessIndex   = "RepairUserBusinessIndex"
)

func (c *BusinessProfileContract) CreateBusinessProfile(ctx contractapi.TransactionContextInterface, businessProfileJSON string) error {
	return c.createBusinessProfileFromInput(ctx, businessProfileJSON)
}

func (c *BusinessProfileContract) GetBusinessProfile(ctx contractapi.TransactionContextInterface, userdid string, businessID string) (*BusinessProfile, error) {
	return c.getBusinessProfileFromLedger(ctx, userdid, businessID)
}

func (c *BusinessProfileContract) GetBusinessesByUserDID(ctx contractapi.TransactionContextInterface, userdid string) ([]*BusinessProfile, error) {
	return c.getBusinessesByUserDID(ctx, userdid)
}

func (c *BusinessProfileContract) DeleteBusinessProfile(ctx contractapi.TransactionContextInterface, userdid string, businessID string) error {
	return c.deleteBusinessProfile(ctx, userdid, businessID)
}

func (c *BusinessProfileContract) UpdateBusinessProfile(ctx contractapi.TransactionContextInterface, userdid string, businessID string, businessProfileJSON string, expectedVersion int) error {
	return c.updateBusinessProfileFromInput(ctx, userdid, businessID, businessProfileJSON, expectedVersion)
}

func (c *BusinessProfileContract) RepairUserBusinessIndex(ctx contractapi.TransactionContextInterface, userdid string) (*RepairBusinessIndexResult, error) {
	return c.repairUserBusinessIndex(ctx, userdid)
}
