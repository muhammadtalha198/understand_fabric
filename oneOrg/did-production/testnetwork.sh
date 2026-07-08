#!/usr/bin/env bash

# Thin wrapper: runs ./network.sh with NETWORK_ENV_FILE=.env.local so local
# overrides match compose, Fabric, and chaincode deploy settings.
#
# Typical flow:
#   ./testnetwork.sh clean
#   ./testnetwork.sh up -g couchdb createChannel
#   ./testnetwork.sh deployChaincodes
#
# deployChaincodes reads CHANNEL_NAME, DID_CHAINCODE_*, and BUSINESS_CHAINCODE_*
# from .env.local (see .env.example).

set -euo pipefail

ROOTDIR="$(cd "$(dirname "$0")" && pwd)"
LOCAL_ENV="${ROOTDIR}/.env.local"

if [ ! -f "${LOCAL_ENV}" ]; then
  echo "Missing ${LOCAL_ENV}" >&2
  echo "Create it from template: cp .env.example .env.local  (then edit for local)" >&2
  echo "Ensure .env.local defines CHANNEL_NAME, DID_CHAINCODE_*, and BUSINESS_CHAINCODE_* for deployChaincodes." >&2
  exit 1
fi

NETWORK_ENV_FILE="${LOCAL_ENV}" bash "${ROOTDIR}/network.sh" "$@"
