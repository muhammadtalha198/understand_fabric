#!/usr/bin/env bash

set -euo pipefail

ROOTDIR="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${ROOTDIR}/.env"
COMPOSE_FILE="${ROOTDIR}/compose/docker-compose.yaml"
FABRIC_BIN_DIR="${FABRIC_BIN_DIR:-$HOME/fabric-bin}"

WITH_EXPLORER="${WITH_EXPLORER:-true}"

# Production server URLs (reverse proxy → local API / Explorer ports).
SERVER_API_BASE_URL="https://blockchain-api.d-idconnect.com"
SERVER_EXPLORER_BASE_URL="https://blockchain-explorer.d-idconnect.com"

if [ ! -f "${ENV_FILE}" ]; then
  echo "Missing ${ENV_FILE}" >&2
  echo "Create/copy .env first, then rerun." >&2
  exit 1
fi

# shellcheck disable=SC1090
source "${ENV_FILE}"

# Auto-add common server Fabric binaries path when available.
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

echo "=== Reset & Start Server Stack ==="
echo "Repo: ${ROOTDIR}"
echo "Channel: ${CHANNEL_NAME:?Set CHANNEL_NAME in ${ENV_FILE}}"
echo "DID chaincode: ${DID_CHAINCODE_NAME:?Set DID_CHAINCODE_NAME in ${ENV_FILE}} (seq ${DID_CHAINCODE_SEQUENCE:?Set DID_CHAINCODE_SEQUENCE in ${ENV_FILE}})"
echo "Business chaincode: ${BUSINESS_CHAINCODE_NAME:?Set BUSINESS_CHAINCODE_NAME in ${ENV_FILE}} (seq ${BUSINESS_CHAINCODE_SEQUENCE:?Set BUSINESS_CHAINCODE_SEQUENCE in ${ENV_FILE}})"
echo "Explorer: ${WITH_EXPLORER}"

cd "${ROOTDIR}"

echo "=== Stop compose stack (best effort) ==="
docker compose -f "${COMPOSE_FILE}" --env-file "${ENV_FILE}" down -v --remove-orphans || true

echo "=== Remove generated org crypto with sudo ==="
sudo rm -rf "${ROOTDIR}/organizations/peerOrganizations" "${ROOTDIR}/organizations/ordererOrganizations"
sudo chown -R "$(id -un):$(id -gn)" "${ROOTDIR}/organizations"

echo "=== Bring Fabric up + create channel ==="
NETWORK_ENV_FILE="${ENV_FILE}" ./network.sh up -g couchdb createChannel

echo "=== Deploy chaincodes (DID + business on ${CHANNEL_NAME}) ==="
NETWORK_ENV_FILE="${ENV_FILE}" ./network.sh deployChaincodes -c "${CHANNEL_NAME}"

echo "=== Normalize didorg crypto permissions for API + Explorer ==="
# Keep ownership with deploy user for admin/Explorer tooling.
sudo chown -R "$(id -un):$(id -gn)" "${ROOTDIR}/organizations/peerOrganizations/didorg.example.com"
# Ensure containers (uid 1001) can read mounted crypto without flipping ownership.
sudo chmod -R a+rX "${ROOTDIR}/organizations/peerOrganizations/didorg.example.com"

echo "=== Recreate blockchain-api ==="
docker compose -f "${COMPOSE_FILE}" --env-file "${ENV_FILE}" up -d --build --force-recreate blockchain-api

if [ "${WITH_EXPLORER}" = "true" ]; then
  echo "=== Prepare explorer profile and start explorer ==="
  sudo chown -R "$(id -un):$(id -gn)" "${ROOTDIR}/organizations/peerOrganizations/didorg.example.com/users/Admin@didorg.example.com"
  sudo chmod -R u+rwX "${ROOTDIR}/organizations/peerOrganizations/didorg.example.com/users/Admin@didorg.example.com"
  ./blockchain-explorer/scripts/generate-connection-profile.sh
  docker compose -f "${COMPOSE_FILE}" --env-file "${ENV_FILE}" up -d --build explorer explorerdb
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
echo "  API health:  ${SERVER_API_BASE_URL}/health"
echo "  Swagger UI:  ${SERVER_API_BASE_URL}/swagger/index.html"
if [ "${WITH_EXPLORER}" = "true" ]; then
  echo "  Explorer UI: ${SERVER_EXPLORER_BASE_URL}/"
else
  echo "  Explorer UI: (set WITH_EXPLORER=true to start explorer)"
fi
echo ""
echo "Done."
