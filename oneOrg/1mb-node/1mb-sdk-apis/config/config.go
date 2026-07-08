package config

import (
	"os"
	"path"
)

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func firstEnv(defaultValue string, keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return defaultValue
}

var (
	MSPID = getEnv("FABRIC_ONEMB_MSP_ID", "OneMbMSP")

	// Consortium channel (business-1mb-channel), not standalone onembchannel.
	ChannelName = getEnv("FABRIC_ONEMB_CHANNEL_NAME", "business-1mb-channel")

	BusinessProfileChaincodeName = getEnv("FABRIC_BUSINESS_CHAINCODE_NAME", "entbusinesscc")
	BusinessProfileContractName  = getEnv("FABRIC_BUSINESS_CONTRACT_NAME", "BusinessProfileContract")

	PeerEndpoint     = getEnv("FABRIC_ONEMB_PEER_ENDPOINT", "dns:///peer0.1mborg.example.com:7051")
	PeerHostOverride = getEnv("FABRIC_ONEMB_PEER_HOST_OVERRIDE", "peer0.1mborg.example.com")

	Port = firstEnv("9080", "ONEMB_API_PORT", "SERVER_PORT", "SERVER_DID_PORT")

	APIKey       = firstEnv("", "BLOCKCHAIN_ONEMB_API_KEY", "BLOCKCHAIN_API_KEY")
	APIKeyHeader = firstEnv("X-API-Key", "BLOCKCHAIN_ONEMB_API_KEY_HEADER", "BLOCKCHAIN_API_KEY_HEADER")

	CORSAllowedOrigins   = getEnv("CORS_ALLOWED_ORIGINS", "*")
	CORSAllowCredentials = getEnv("CORS_ALLOW_CREDENTIALS", "false") == "true"

	CryptoPath  = getEnv("FABRIC_ONEMB_CRYPTO_PATH", "/app/crypto")
	TLSCertPath = getEnv("FABRIC_ONEMB_TLS_CERT_PATH", path.Join(CryptoPath, "tlsca/tlsca.1mborg.example.com-cert.pem"))
	CertPath    = getEnv("FABRIC_ONEMB_CERT_PATH", path.Join(CryptoPath, "users/appUser/msp/signcerts"))
	KeyPath     = getEnv("FABRIC_ONEMB_KEY_PATH", path.Join(CryptoPath, "users/appUser/msp/keystore"))
)
