/*
SPDX-License-Identifier: Apache-2.0
*/

package main

import (
	"log"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	businessprofile "github.com/swati-technologies/did-production/chaincode-go/business-profile"
	chaincode "github.com/swati-technologies/did-production/chaincode-go/user-profile"
)

func main() {
	didInfoChaincode, err := contractapi.NewChaincode(&chaincode.UserProfileContract{}, &businessprofile.BusinessProfileContract{})
	if err != nil {
		log.Panicf("Error creating did Info chaincode: %v", err)
	}

	if err := didInfoChaincode.Start(); err != nil {
		log.Panicf("Error starting did Info chaincode: %v", err)
	}
}
