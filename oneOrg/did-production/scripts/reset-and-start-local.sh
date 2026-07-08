#!/usr/bin/env bash

set -euo pipefail

ROOTDIR="$(cd "$(dirname "$0")/.." && pwd)"
LOCAL_ENV="${ROOTDIR}/.env.local"
COMPOSE_FILE="${ROOTDIR}/compose/docker-compose.yaml"
FABRIC_BIN_DIR="${FABRIC_BIN_DIR:-$HOME/Documents/oneOrg/fabric-samples/bin}"

WITH_EXPLORER="${WITH_EXPLORER:-true}"

if [ ! -f "${LOCAL_ENV}" ]; then
  echo "Missing ${LOCAL_ENV}" >&2
  echo "Create it first: cp .env.example .env.local" >&2
  exit 1
fi

# shellcheck disable=SC1090
source "${LOCAL_ENV}"

# Auto-add common local Fabric binaries path when available.
if [ -d "${FABRIC_BIN_DIR}" ]; then
  case ":$PATH:" in
    *":${FABRIC_BIN_DIR}:"*) ;;
    *) export PATH="${FABRIC_BIN_DIR}:$PATH" ;;
  esac
fi

for bin in docker peer configtxgen osnadmin fabric-ca-client jq; do
  if ! command -v "$bin" >/dev/null 2>&1; then
    echo "Missing required binary in PATH: $bin" >&2
    echo "Tip: export PATH=\"${FABRIC_BIN_DIR}:\$PATH\"" >&2
    exit 1
  fi
done

echo "=== Reset & Start Local Stack ==="
echo "Repo: ${ROOTDIR}"
echo "Channel: ${CHANNEL_NAME:?Set CHANNEL_NAME in ${LOCAL_ENV}}"
echo "DID chaincode: ${DID_CHAINCODE_NAME:?Set DID_CHAINCODE_NAME in ${LOCAL_ENV}} (seq ${DID_CHAINCODE_SEQUENCE:?Set DID_CHAINCODE_SEQUENCE in ${LOCAL_ENV}})"
echo "Business chaincode: ${BUSINESS_CHAINCODE_NAME:?Set BUSINESS_CHAINCODE_NAME in ${LOCAL_ENV}} (seq ${BUSINESS_CHAINCODE_SEQUENCE:?Set BUSINESS_CHAINCODE_SEQUENCE in ${LOCAL_ENV}})"
echo "Explorer: ${WITH_EXPLORER}"

cd "${ROOTDIR}"

echo "=== Clean local network/artifacts ==="
bash ./testnetwork.sh clean

echo "=== Bring Fabric up + create channel ==="
bash ./testnetwork.sh up -g couchdb createChannel

echo "=== Deploy chaincodes (DID + business on ${CHANNEL_NAME}) ==="
NETWORK_ENV_FILE="${LOCAL_ENV}" bash ./network.sh deployChaincodes -c "${CHANNEL_NAME}"

echo "=== Recreate local blockchain-api ==="
docker compose -f "${COMPOSE_FILE}" --env-file "${LOCAL_ENV}" up -d --build --force-recreate blockchain-api

if [ "${WITH_EXPLORER}" = "true" ]; then
  echo "=== Prepare explorer profile and start explorer ==="
  ./blockchain-explorer/scripts/generate-connection-profile.sh
  docker compose -f "${COMPOSE_FILE}" --env-file "${LOCAL_ENV}" up -d --build explorer explorerdb
fi

echo "=== Status ==="
docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
echo ""
echo "Health checks:"
curl -sS -o /dev/null -w "API /health HTTP %{http_code}\n" "http://127.0.0.1:${DID_API_PORT:-8080}/health" || true
if [ "${WITH_EXPLORER}" = "true" ]; then
  curl -sS -o /dev/null -w "Explorer / HTTP %{http_code}\n" "http://127.0.0.1:${EXPLORER_UI_PORT:-8091}/" || true
fi

echo ""
echo "Open URLs:"
echo "  API health:  http://127.0.0.1:${DID_API_PORT:-8080}/health"
echo "  Swagger UI:  http://127.0.0.1:${DID_API_PORT:-8080}/swagger/index.html"
if [ "${WITH_EXPLORER}" = "true" ]; then
  echo "  Explorer UI: http://127.0.0.1:${EXPLORER_UI_PORT:-8091}/"
else
  echo "  Explorer UI: http://127.0.0.1:${EXPLORER_UI_PORT:-8091}/ (start with WITH_EXPLORER=true)"
fi
echo ""
echo "Done."
