package businessprofile

import (
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// platformMSP is the main DID platform organization on consortium channels.
const platformMSP = "DidMSP"

// enterprisePartnerMSPs lists business org MSP IDs allowed on enterprise consortium channels.
// Add new paying tenants here when onboarding (e.g. "BetaMSP").
var enterprisePartnerMSPs = map[string]struct{}{
	"OneMbMSP": {},
}

// verifyConsortiumWriter authorizes the platform org or an enrolled enterprise partner org.
// On the standard didchannel (DidMSP only), orgMSP == DidMSP and behavior is unchanged.
func verifyConsortiumWriter(ctx contractapi.TransactionContextInterface) error {
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("failed to get MSP ID: %w", err)
	}
	if mspID == orgMSP || mspID == platformMSP {
		return nil
	}
	if _, ok := enterprisePartnerMSPs[mspID]; ok {
		return nil
	}
	return fmt.Errorf("unauthorized: caller MSP %q is not permitted on this channel", mspID)
}
