package fabric

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/config"
	connectsdk "github.com/muhammadtalha198/did-sdk-apis/connect-sdk"
	"github.com/muhammadtalha198/did-sdk-apis/userprofile/models"
	fabricsdk "github.com/muhammadtalha198/fabricsdk"
)

// ============================================================
// CHAINCODE TRANSACTIONS
// ============================================================

// RegisterUser submits a transaction to register a new DID user on the ledger.
// Chaincode signature: RegisterUser(ctx, inputJSON string) error
func RegisterUser(req models.RegisterUserRequest) (string, error) {
	inputJSON, err := json.Marshal(req)
	if err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to marshal register request", err)
	}
	var txID string
	err = connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "RegisterUser", string(inputJSON))
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}

	fmt.Println("*** RegisterUser committed successfully")
	return txID, nil
}

// GetUser evaluates (read-only) the GetUser chaincode function.
// Chaincode signature: GetUser(ctx, did string) (*DIDUser, error)
func GetUser(did string) (*models.DIDUser, error) {
	var result []byte
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		evalResult, evalErr := fc.Evaluate(context.Background(), "GetUser", did)
		if evalErr != nil {
			return connectsdk.MapFabricError(evalErr)
		}
		result = evalResult
		return nil
	})
	if err != nil {
		return nil, err
	}

	var user models.DIDUser
	if err := json.Unmarshal(result, &user); err != nil {
		return nil, apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to unmarshal GetUser response", err)
	}

	return &user, nil
}

// UpdateUserProfile submits a profile patch update to an existing DID user.
// Chaincode signature: UpdateUserProfile(ctx, did, profileJSON string, expectedVersion int) error
func UpdateUserProfile(did string, patch models.UpdateUserRequest, expectedVersion int) (string, error) {
	patchJSON, err := json.Marshal(patch)
	if err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to marshal update patch", err)
	}
	var txID string
	err = connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "UpdateUserProfile", did, string(patchJSON), strconv.Itoa(expectedVersion))
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}

	fmt.Println("*** UpdateUserProfile committed successfully")
	return txID, nil
}

func submitSectionUpdate(functionName, did string, section interface{}, expectedVersion int) (string, error) {
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromSDK, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	sectionJSON, err := json.Marshal(section)
	if err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, fmt.Sprintf("failed to marshal %s payload", functionName), err)
	}
	var txID string
	err = connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), functionName, did, string(sectionJSON), strconv.Itoa(expectedVersion))
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}
	return txID, nil
}

func UpdateBasicInfoByDID(did string, input models.BasicInfo, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateBasicInfoByDID", did, input, expectedVersion)
}

func UpdateResidenceInfoByDID(did string, input models.ResidenceInfo, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateResidenceInfoByDID", did, input, expectedVersion)
}

func UpdateContactInfoByDID(did string, input models.ContactInfo, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateContactInfoByDID", did, input, expectedVersion)
}

func UpdateEducationsByDID(did string, input []models.Education, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateEducationsByDID", did, input, expectedVersion)
}

func UpdateExperiencesByDID(did string, input []models.Experience, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateExperiencesByDID", did, input, expectedVersion)
}

func UpdateCertificationsByDID(did string, input []models.Certification, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateCertificationsByDID", did, input, expectedVersion)
}

func UpdateMembershipsByDID(did string, input []models.Membership, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateMembershipsByDID", did, input, expectedVersion)
}

func UpdatePassportInfoByDID(did string, input models.Passport, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdatePassportInfoByDID", did, input, expectedVersion)
}

func UpdateVisasByDID(did string, input []models.Visa, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateVisasByDID", did, input, expectedVersion)
}

func UpdateForeignVisitsByDID(did string, input []models.ForeignVisit, expectedVersion int) (string, error) {
	return submitSectionUpdate("UpdateForeignVisitsByDID", did, input, expectedVersion)
}

func AddOrUpdateDocumentHashByDID(did string, documentID string, documentHash string) (string, error) {
	var txID string
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "AddOrUpdateDocumentHashByDID", did, documentID, documentHash)
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}
	return txID, nil
}

func DeleteDocumentHashByDID(did string, documentID string) (string, error) {
	var txID string
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "DeleteDocumentHashByDID", did, documentID)
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}
	return txID, nil
}

func GetDocumentHashByDID(did string, documentID string) (string, error) {
	var result []byte
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		evalResult, evalErr := fc.Evaluate(context.Background(), "GetDocumentHashByDID", did, documentID)
		if evalErr != nil {
			return connectsdk.MapFabricError(evalErr)
		}
		result = evalResult
		return nil
	})
	if err != nil {
		return "", err
	}

	var hash string
	if err := json.Unmarshal(result, &hash); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to unmarshal GetDocumentHashByDID response", err)
	}
	return hash, nil
}

// DeleteUser removes a DID user from world state.
// Chaincode signature: DeleteUser(ctx, did string) error
func DeleteUser(did string) (string, error) {
	fmt.Printf("--> Submit Transaction: DeleteUser | DID: %s\n", did)
	var txID string
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "DeleteUser", did)
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}

	fmt.Println("*** DeleteUser committed successfully")
	return txID, nil
}
