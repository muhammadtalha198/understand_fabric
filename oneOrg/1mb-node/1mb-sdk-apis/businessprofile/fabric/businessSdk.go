package fabric

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/businessprofile/models"
	"github.com/muhammadtalha198/did-sdk-apis/config"
	connectsdk "github.com/muhammadtalha198/did-sdk-apis/connect-sdk"
	fabricsdk "github.com/muhammadtalha198/fabricsdk"
)

func CreateBusinessProfile(businessProfile *models.BusinessProfile) (string, error) {

	businessProfileJSON, err := json.Marshal(businessProfile)
	if err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to marshal business profile request", err)
	}

	var txID string
	err = connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.BusinessProfileChaincodeName, config.BusinessProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "CreateBusinessProfile", string(businessProfileJSON))
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}
	fmt.Println("*** CreateBusinessProfile committed successfully")
	return txID, nil
}

func GetBusinessProfile(userDID string, businessID string) (*models.BusinessProfile, error) {
	var result []byte
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.BusinessProfileChaincodeName, config.BusinessProfileContractName, func(fc *fabricsdk.FabricClient) error {
		evalResult, evalErr := fc.Evaluate(context.Background(), "GetBusinessProfile", userDID, businessID)
		if evalErr != nil {
			return connectsdk.MapFabricError(evalErr)
		}
		result = evalResult
		return nil
	})
	if err != nil {
		return nil, err
	}
	var businessProfile models.BusinessProfile
	if err := json.Unmarshal(result, &businessProfile); err != nil {
		return nil, apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to unmarshal GetBusinessProfile response", err)
	}
	return &businessProfile, nil
}

func GetBusinessesByUserDID(userDID string) ([]models.BusinessProfile, error) {
	var result []byte
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.BusinessProfileChaincodeName, config.BusinessProfileContractName, func(fc *fabricsdk.FabricClient) error {
		evalResult, evalErr := fc.Evaluate(context.Background(), "GetBusinessesByUserDID", userDID)
		if evalErr != nil {
			return connectsdk.MapFabricError(evalErr)
		}
		result = evalResult
		return nil
	})
	if err != nil {
		return nil, err
	}

	var businesses []models.BusinessProfile
	if err := json.Unmarshal(result, &businesses); err != nil {
		return nil, apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to unmarshal GetBusinessesByUserDID response", err)
	}
	return businesses, nil
}

func UpdateBusinessProfile(userDID string, businessID string, businessProfile *models.BusinessProfile, expectedVersion int) (string, error) {
	businessProfileJSON, err := json.Marshal(businessProfile)
	if err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromSDK, 500, "failed to marshal business profile request", err)
	}
	var txID string
	err = connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.BusinessProfileChaincodeName, config.BusinessProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(
			context.Background(),
			"UpdateBusinessProfile",
			userDID,
			businessID,
			string(businessProfileJSON),
			strconv.Itoa(expectedVersion),
		)
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}
	fmt.Println("*** UpdateBusinessProfile committed successfully")
	return txID, nil
}

func DeleteBusinessProfile(userDID string, businessID string) (string, error) {
	var txID string
	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.BusinessProfileChaincodeName, config.BusinessProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "DeleteBusinessProfile", userDID, businessID)
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}
	fmt.Println("*** DeleteBusinessProfile committed successfully")
	return txID, nil
}

func RepairUserBusinessIndex(userDID string) (string, error) {
	var txID string

	err := connectsdk.WithSDKClient(config.CertPath, config.KeyPath, config.BusinessProfileChaincodeName, config.BusinessProfileContractName, func(fc *fabricsdk.FabricClient) error {
		submitTxID, submitErr := fc.Submit(context.Background(), "RepairUserBusinessIndex", userDID)
		if submitErr != nil {
			return connectsdk.MapFabricError(submitErr)
		}
		txID = submitTxID
		return nil
	})
	if err != nil {
		return "", err
	}

	fmt.Println("*** RepairUserBusinessIndex committed successfully")
	return txID, nil
}
