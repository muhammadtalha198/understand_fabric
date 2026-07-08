#!/usr/bin/env bash
set -euo pipefail

ROOTDIR="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${ROOTDIR}/compose/docker-compose.yaml"
ENV_FILE="${NETWORK_ENV_FILE:-${ROOTDIR}/.env.local}"

if [ ! -f "${ENV_FILE}" ]; then
  echo "Copy .env.example to .env.local first" >&2
  exit 1
fi

# shellcheck disable=SC1091
source "${ENV_FILE}"

compose() {
  docker compose -f "${COMPOSE_FILE}" --env-file "${ENV_FILE}" "$@"
}

case "${1:-}" in
  up-ca)
    compose up -d ca_1mborg
    echo "Wait for CA, then: ./scripts/registerEnroll.sh"
    ;;
  enroll)
    NETWORK_ENV_FILE="${ENV_FILE}" bash scripts/registerEnroll.sh
    ;;
  up)
    compose up -d onemb-couchdb onemb-peer0 onemb-blockchain-api
    ;;
  join)
    NETWORK_ENV_FILE="${ENV_FILE}" bash scripts/join-channel.sh
    ;;
  deploy-cc)
    NETWORK_ENV_FILE="${ENV_FILE}" bash scripts/deploy-chaincode.sh
    ;;
  down)
    compose down
    ;;
  *)
    cat <<EOF
1MB consortium node (no local orderer — uses platform orderer).

  ./network.sh up-ca      Start Fabric CA
  ./network.sh enroll     Create OneMbMSP crypto
  ./network.sh up         Start peer + CouchDB + API
  ./network.sh join       Join consortium channel (needs channel-artifacts from platform)
  ./network.sh deploy-cc  Install + approve chaincode on your peer
  ./network.sh down       Stop containers
EOF
    ;;
esac
