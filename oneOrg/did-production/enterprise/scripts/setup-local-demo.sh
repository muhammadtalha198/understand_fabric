#!/usr/bin/env bash
# Full local demo: platform network + 1mb-node + enterprise channel + chaincode.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
ONE_MB="$(cd "${ROOT}/../1mb-node" && pwd)"
export PRODUCTION_HOME="${ROOT}"
export ONE_MB_NODE_HOME="${ONE_MB}"

echo "=== Step 1: Platform network (did-production) ==="
cd "${ROOT}"
NETWORK_ENV_FILE="${ROOT}/.env.local" bash network.sh up -g couchdb createChannel
NETWORK_ENV_FILE="${ROOT}/.env.local" bash network.sh deployChaincodes

echo "=== Step 2: 1MB business node (CA + enroll) ==="
cd "${ONE_MB}"
[ -f .env.local ] || cp .env.example .env.local
docker compose -f compose/docker-compose.yaml --env-file .env.local up -d ca_1mborg
sleep 5
NETWORK_ENV_FILE="${ONE_MB}/.env.local" bash scripts/registerEnroll.sh

echo "=== Step 3: Start 1MB peer + CouchDB + API ==="
docker compose -f compose/docker-compose.yaml --env-file .env.local up -d onemb-couchdb onemb-peer0 onemb-blockchain-api

echo "=== Step 4: Enterprise consortium channel ==="
cp -n "${ROOT}/enterprise/.env.enterprise.example" "${ROOT}/enterprise/.env.enterprise" 2>/dev/null || true
NETWORK_ENV_FILE="${ROOT}/.env.local" bash "${ROOT}/enterprise/scripts/createEnterpriseChannel.sh"

echo "=== Step 5: 1MB joins channel ==="
cd "${ONE_MB}"
NETWORK_ENV_FILE="${ONE_MB}/.env.local" bash scripts/join-channel.sh

echo "=== Step 6: Deploy enterprise chaincode (both orgs) ==="
NETWORK_ENV_FILE="${ROOT}/.env.local" bash "${ROOT}/enterprise/scripts/deployEnterpriseChaincode.sh"

echo ""
echo "Done. Platform API: http://localhost:8080  |  1MB API: http://localhost:9080"
echo "Enterprise channel: business-1mb-channel  |  businessID: biz-1mb-001"
