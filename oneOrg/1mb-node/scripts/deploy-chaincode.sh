#!/usr/bin/env bash
set -euo pipefail

NODE_HOME="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${NETWORK_ENV_FILE:-${NODE_HOME}/.env.local}"
[ -f "${ENV_FILE}" ] || ENV_FILE="${NODE_HOME}/.env"
source "${ENV_FILE}"
. "${NODE_HOME}/scripts/utils.sh"
. "${NODE_HOME}/scripts/envVar.sh"

export FABRIC_CFG_PATH="${NODE_HOME}/config"
setGlobals

CC_NAME="${BUSINESS_CHAINCODE_NAME}"
CC_SRC_PATH="${NODE_HOME}/${BUSINESS_CHAINCODE_PATH#./}"
CC_VERSION="${BUSINESS_CHAINCODE_VERSION}"
CC_SEQUENCE="${BUSINESS_CHAINCODE_SEQUENCE}"
CHANNEL_NAME="${ENTERPRISE_CHANNEL_NAME}"
ORDERER_ADDR="${PLATFORM_ORDERER_ADDRESS:-localhost:7050}"
ORDERER_HOST="${PLATFORM_ORDERER_TLS_HOSTNAME:-didorderer.example.com}"
ENDORSE_POLICY='--signature-policy "AND('\''DidMSP.peer'\'','\''OneMbMSP.peer'\'')"'

PLATFORM_HOME="$(cd "${NODE_HOME}/../did-production" && pwd)"
bash "${PLATFORM_HOME}/scripts/packageCC.sh" "${CC_NAME}" "${CC_SRC_PATH}" go "${CC_VERSION}"

peer lifecycle chaincode install "${CC_NAME}.tar.gz" >&"${NODE_HOME}/log.txt" || true
if ! grep -q "installed" "${NODE_HOME}/log.txt" && ! grep -qi "exists" "${NODE_HOME}/log.txt"; then
  cat "${NODE_HOME}/log.txt"
  fatalln "chaincode install failed"
fi

PACKAGE_ID=$(peer lifecycle chaincode calculatepackageid "${CC_NAME}.tar.gz")

peer lifecycle chaincode approveformyorg \
  -o "${ORDERER_ADDR}" \
  --ordererTLSHostnameOverride "${ORDERER_HOST}" \
  --tls --cafile "${ORDERER_CA}" \
  --channelID "${CHANNEL_NAME}" \
  --name "${CC_NAME}" \
  --version "${CC_VERSION}" \
  --package-id "${PACKAGE_ID}" \
  --sequence "${CC_SEQUENCE}" \
  ${ENDORSE_POLICY}

successln "Installed and approved ${CC_NAME} on OneMbMSP (sequence ${CC_SEQUENCE})."
infoln "Commit requires both orgs — run did-production/enterprise/scripts/deployEnterpriseChaincode.sh on platform."
