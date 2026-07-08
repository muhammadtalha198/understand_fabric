package config

import (
	"os"
	"path"
)

// getEnv reads environment variable
// if not set returns default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// firstEnv returns the value of the first set env key, falling back to defaultValue.
// Use for documented aliases (e.g. DID_API_PORT preferred, SERVER_PORT / SERVER_DID_PORT as fallbacks).
func firstEnv(defaultValue string, keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return defaultValue
}

var (
	// MSP ID must match configtx.yaml
	MSPID = getEnv("FABRIC_DID_MSP_ID", "DidMSP")

	// Channel name must match createChannel.sh
	ChannelName = getEnv("FABRIC_DID_CHANNEL_NAME", "didchannel")

	// Chaincode name must match deployCC.sh
	UserProfileChaincodeName     = getEnv("FABRIC_DID_CHAINCODE_NAME", "didcc")
	BusinessProfileChaincodeName = getEnv("FABRIC_BUSINESS_CHAINCODE_NAME", "businesscc")

	// Contract name inside chaincode
	UserProfileContractName     = getEnv("FABRIC_DID_CONTRACT_NAME", "UserProfileContract")
	BusinessProfileContractName = getEnv("FABRIC_BUSINESS_CONTRACT_NAME", "BusinessProfileContract")

	// Peer endpoint
	// In Docker: use container name NOT localhost
	// localhost inside container = the container itself
	PeerEndpoint = getEnv("FABRIC_DID_PEER_ENDPOINT", "dns:///peer0.didorg.example.com:7051")

	// Peer hostname for TLS verification
	PeerHostOverride = getEnv("FABRIC_DID_PEER_HOST_OVERRIDE", "peer0.didorg.example.com")

	// API port — DID_API_PORT is the documented env name in .env / .env.local / compose.
	// SERVER_PORT (compose) and SERVER_DID_PORT are kept as fallbacks so older deployments keep working.
	Port = firstEnv("8080", "DID_API_PORT", "SERVER_PORT", "SERVER_DID_PORT")

	// API key auth for server-to-server calls from your Web2 backend.
	// BLOCKCHAIN_DID_API_KEY is preferred; BLOCKCHAIN_API_KEY kept as legacy alias.
	APIKey = firstEnv("", "BLOCKCHAIN_DID_API_KEY", "BLOCKCHAIN_API_KEY")
	// Header to read API key from (override only if needed).
	APIKeyHeader = firstEnv("X-API-Key", "BLOCKCHAIN_DID_API_KEY_HEADER", "BLOCKCHAIN_API_KEY_HEADER")

	// CORS: comma-separated origins. Default "*" allows any origin (server-to-server is unaffected
	// — CORS is browser-only). When CORS_ALLOW_CREDENTIALS=true, list explicit origins instead of "*".
	CORSAllowedOrigins   = getEnv("CORS_ALLOWED_ORIGINS", "*")
	CORSAllowCredentials = getEnv("CORS_ALLOW_CREDENTIALS", "false") == "true"

	// Crypto path inside container
	// docker-compose mounts didorg crypto here:
	// /app/crypto
	CryptoPath = getEnv("FABRIC_DID_CRYPTO_PATH", "/app/crypto")

	// TLS certificate of peer0
	// Used to verify peer0 identity
	TLSCertPath = getEnv("FABRIC_DID_TLS_CERT_PATH", path.Join(CryptoPath, "peers/peer0.didorg.example.com/tls/ca.crt"))

	// appUser certificate
	// API uses this identity for transactions
	// NOT admin cert -> admin is for management only
	CertPath = getEnv("FABRIC_DID_CERT_PATH", path.Join(CryptoPath, "users/appUser/msp/signcerts"))

	// appUser private key
	KeyPath = getEnv("FABRIC_DID_KEY_PATH", path.Join(CryptoPath, "users/appUser/msp/keystore"))
)
