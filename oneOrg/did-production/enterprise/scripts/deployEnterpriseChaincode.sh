#!/usr/bin/env bash
set -euo pipefail

PRODUCTION_HOME="${PRODUCTION_HOME:-$(cd "$(dirname "$0")/../.." && pwd)}"
ENV_FILE="${NETWORK_ENV_FILE:-${PRODUCTION_HOME}/.env}"
ENTERPRISE_ENV="${PRODUCTION_HOME}/enterprise/.env.enterprise"

# shellcheck disable=SC1091
[ -f "${ENV_FILE}" ] && source "${ENV_FILE}"
[ -f "${ENTERPRISE_ENV}" ] && source "${ENTERPRISE_ENV}"

: "${ENTERPRISE_CHANNEL_NAME:?}"
: "${ENTERPRISE_BUSINESS_CHAINCODE_NAME:?}"
: "${ENTERPRISE_BUSINESS_CHAINCODE_PATH:?}"
: "${ENTERPRISE_BUSINESS_CHAINCODE_LANG:?}"
: "${ENTERPRISE_BUSINESS_CHAINCODE_VERSION:?}"
: "${ENTERPRISE_BUSINESS_CHAINCODE_SEQUENCE:?}"
: "${ENTERPRISE_ENDORSEMENT_POLICY:?}"

export CHANNEL_NAME="${ENTERPRISE_CHANNEL_NAME}"
export CC_NAME="${ENTERPRISE_BUSINESS_CHAINCODE_NAME}"
export CC_SRC_PATH="${PRODUCTION_HOME}/${ENTERPRISE_BUSINESS_CHAINCODE_PATH#./}"
export CC_SRC_LANGUAGE="${ENTERPRISE_BUSINESS_CHAINCODE_LANG}"
export CC_VERSION="${ENTERPRISE_BUSINESS_CHAINCODE_VERSION}"
export CC_SEQUENCE="${ENTERPRISE_BUSINESS_CHAINCODE_SEQUENCE}"
export CC_END_POLICY="--signature-policy \"${ENTERPRISE_ENDORSEMENT_POLICY}\""
export CC_INIT_FCN="NA"
export CC_COLL_CONFIG="NA"
export DELAY="3"
export MAX_RETRY="5"

export FABRIC_CFG_PATH="${PRODUCTION_HOME}/config"
. "${PRODUCTION_HOME}/enterprise/scripts/enterpriseEnvVar.sh"
. "${PRODUCTION_HOME}/scripts/ccutils.sh"

infoln "Packaging chaincode ${CC_NAME} for ${CHANNEL_NAME}"
bash "${PRODUCTION_HOME}/scripts/packageCC.sh" "${CC_NAME}" "${CC_SRC_PATH}" "${CC_SRC_LANGUAGE}" "${CC_VERSION}"

PACKAGE_ID=$(peer lifecycle chaincode calculatepackageid "${CC_NAME}.tar.gz")

installChaincode 1
installChaincode 2

queryInstalled 1
queryInstalled 2

approveForMyOrg 1
approveForMyOrg 2

checkCommitReadiness 1 "\"DidMSP\": true" "\"OneMbMSP\": true"
commitChaincodeDefinition 1 2
queryCommitted 1

successln "Enterprise chaincode ${CC_NAME} committed on ${CHANNEL_NAME} with policy ${ENTERPRISE_ENDORSEMENT_POLICY}"
