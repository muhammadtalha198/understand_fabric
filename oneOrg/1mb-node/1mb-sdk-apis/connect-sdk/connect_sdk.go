// Package connectsdk holds shared Fabric gateway client wiring used by user and business chaincode layers.
package connectsdk

import (
	"errors"
	"log"
	"time"

	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/config"
	fabricsdk "github.com/muhammadtalha198/fabricsdk"
)

// SDKConfig builds a fabricsdk.Config for the shared peer with the given chaincode and contract names.
func SDKConfig(certPath, keyPath, chaincodeName, contractName string) fabricsdk.Config {
	return fabricsdk.Config{
		PeerEndpoint:        config.PeerEndpoint,
		PeerHostOverride:    config.PeerHostOverride,
		TLSCertPath:         config.TLSCertPath,
		CertPath:            certPath,
		KeyPath:             keyPath,
		MSPID:               config.MSPID,
		ChannelName:         config.ChannelName,
		ChaincodeName:       chaincodeName,
		ContractName:        contractName,
		EvaluateTimeout:     5 * time.Second,
		EndorseTimeout:      15 * time.Second,
		SubmitTimeout:       5 * time.Second,
		CommitStatusTimeout: time.Minute,
	}
}

// NewClient opens a Fabric client for the given credentials and chaincode contract targets.
func NewClient(certPath, keyPath, chaincodeName, contractName string) (*fabricsdk.FabricClient, error) {
	fc, err := fabricsdk.New(SDKConfig(certPath, keyPath, chaincodeName, contractName))
	if err != nil {
		return nil, apperrors.WrapFrom(apperrors.ErrorTypeSDK, apperrors.ErrorFromSDK, 500, "failed to initialize Fabric SDK client", err)
	}
	return fc, nil
}

// NewClientWithRetry calls NewClient until success or maxAttempts is reached.
// Use after docker compose up: the peer may need a short time before gRPC accepts the gateway.
func NewClientWithRetry(certPath, keyPath, chaincodeName, contractName string, maxAttempts int, delay time.Duration) (*fabricsdk.FabricClient, error) {
	var lastErr error
	for i := 1; i <= maxAttempts; i++ {
		fc, err := NewClient(certPath, keyPath, chaincodeName, contractName)
		if err == nil {
			return fc, nil
		}
		lastErr = err
		log.Printf("Fabric client not ready (attempt %d/%d): %v", i, maxAttempts, err)
		if i < maxAttempts {
			time.Sleep(delay)
		}
	}
	return nil, lastErr
}

// WithSDKClient runs op with a short-lived Fabric client for the given contract targets.
func WithSDKClient(certPath, keyPath, chaincodeName, contractName string, op func(*fabricsdk.FabricClient) error) error {
	fc, err := fabricsdk.New(SDKConfig(certPath, keyPath, chaincodeName, contractName))
	if err != nil {
		return apperrors.WrapFrom(apperrors.ErrorTypeSDK, apperrors.ErrorFromSDK, 500, "failed to initialize Fabric SDK client", err)
	}
	defer fc.Close()
	return op(fc)
}

// MapFabricError converts fabricsdk errors into apperrors.AppError values.
func MapFabricError(err error) error {
	if err == nil {
		return nil
	}

	var sdkErr *fabricsdk.Error
	if errors.As(err, &sdkErr) {
		if sdkErr.Source == fabricsdk.ErrorSourceChaincode {
			return apperrors.NewFrom(apperrors.ErrorTypeChaincode, apperrors.ErrorFromChaincode, sdkErr.Code, sdkErr.Message)
		}
		return apperrors.WrapFrom(apperrors.ErrorTypeSDK, apperrors.ErrorFromSDK, sdkErr.Code, sdkErr.Message, sdkErr.Cause)
	}
	return apperrors.WrapFrom(apperrors.ErrorTypeSDK, apperrors.ErrorFromSDK, 500, "", err)
}
