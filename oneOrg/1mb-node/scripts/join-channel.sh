#!/usr/bin/env bash
set -euo pipefail

NODE_HOME="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${NETWORK_ENV_FILE:-${NODE_HOME}/.env.local}"
[ -f "${ENV_FILE}" ] || ENV_FILE="${NODE_HOME}/.env"
source "${ENV_FILE}"
. "${NODE_HOME}/scripts/utils.sh"
. "${NODE_HOME}/scripts/envVar.sh"

[ -f "${NODE_HOME}/connection/orderer.env" ] && source "${NODE_HOME}/connection/orderer.env"

: "${ENTERPRISE_CHANNEL_NAME:?Set ENTERPRISE_CHANNEL_NAME}"
BLOCKFILE="${NODE_HOME}/channel-artifacts/${ENTERPRISE_CHANNEL_NAME}.block"
ORDERER_TLS_CA="${NODE_HOME}/connection/orderer-tls-ca.pem"

[ -f "${BLOCKFILE}" ] || fatalln "Missing ${BLOCKFILE} — get this from the platform operator."
[ -f "${ORDERER_TLS_CA}" ] || fatalln "Missing ${ORDERER_TLS_CA}"

export FABRIC_CFG_PATH="${NODE_HOME}/config"
setGlobals

ORDERER_ADDR="${PLATFORM_ORDERER_ADDRESS:-localhost:7050}"
ORDERER_HOST="${PLATFORM_ORDERER_TLS_HOSTNAME:-didorderer.example.com}"

infoln "Joining ${ENTERPRISE_CHANNEL_NAME} via orderer ${ORDERER_ADDR}"
peer channel join -b "${BLOCKFILE}" >&"${NODE_HOME}/log.txt" || true
if grep -qiE "ledger \\[${ENTERPRISE_CHANNEL_NAME}\\] already exists|already exists with state" "${NODE_HOME}/log.txt"; then
  successln "Already joined ${ENTERPRISE_CHANNEL_NAME}"
  exit 0
fi
cat "${NODE_HOME}/log.txt"
verifyResult $? "Failed to join ${ENTERPRISE_CHANNEL_NAME}"

successln "Peer joined ${ENTERPRISE_CHANNEL_NAME}"
