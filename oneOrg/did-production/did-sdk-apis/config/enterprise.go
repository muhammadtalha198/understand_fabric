package config

import "strings"

// EnterpriseChannelByBusinessID maps enterprise tenant businessID -> consortium channel name.
// Example env: FABRIC_ENTERPRISE_CHANNEL_MAP=biz-1mb-001:business-1mb-channel
var EnterpriseChannelByBusinessID = parseEnterpriseChannelMap(
	getEnv("FABRIC_ENTERPRISE_CHANNEL_MAP", ""),
)

// EnterpriseBusinessChaincodeName is the chaincode on consortium channels (may differ from didchannel businesscc).
var EnterpriseBusinessChaincodeName = getEnv("FABRIC_ENTERPRISE_BUSINESS_CHAINCODE_NAME", "entbusinesscc")

func parseEnterpriseChannelMap(raw string) map[string]string {
	out := make(map[string]string)
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		parts := strings.SplitN(pair, ":", 2)
		if len(parts) != 2 {
			continue
		}
		bid := strings.TrimSpace(parts[0])
		ch := strings.TrimSpace(parts[1])
		if bid != "" && ch != "" {
			out[bid] = ch
		}
	}
	return out
}

// ChannelForBusiness returns the Fabric channel for a businessID.
// Standard businesses use the default ChannelName (didchannel).
func ChannelForBusiness(businessID string) string {
	if ch, ok := EnterpriseChannelByBusinessID[businessID]; ok {
		return ch
	}
	return ChannelName
}

// BusinessChaincodeForBusiness returns chaincode name for reads/writes on that business.
func BusinessChaincodeForBusiness(businessID string) string {
	if _, ok := EnterpriseChannelByBusinessID[businessID]; ok {
		return EnterpriseBusinessChaincodeName
	}
	return BusinessProfileChaincodeName
}
