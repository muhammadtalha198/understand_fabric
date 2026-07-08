/*
SPDX-License-Identifier: Apache-2.0
*/

package main

import (
	"log"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	businessprofile "github.com/one-main-boulevard/1mb-node/chaincode-go/business-profile"
)

func main() {
	businessChaincode, err := contractapi.NewChaincode(&businessprofile.BusinessProfileContract{})
	if err != nil {
		log.Panicf("Error creating business profile chaincode: %v", err)
	}

	if err := businessChaincode.Start(); err != nil {
		log.Panicf("Error starting business profile chaincode: %v", err)
	}
}
