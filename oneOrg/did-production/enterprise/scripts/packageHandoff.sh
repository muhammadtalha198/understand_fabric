#!/usr/bin/env bash
set -euo pipefail

PRODUCTION_HOME="${PRODUCTION_HOME:-$(cd "$(dirname "$0")/../.." && pwd)}"
ONE_MB_NODE_HOME="${ONE_MB_NODE_HOME:-$(cd "${PRODUCTION_HOME}/../1mb-node" && pwd)}"
OUT_DIR="${PRODUCTION_HOME}/enterprise/handoff-build"
STAMP=$(date +%Y%m%d)
ZIP="${PRODUCTION_HOME}/enterprise/handoff-1mb-node-${STAMP}.zip"

rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}/1mb-node"

copy_tree() {
  local src="$1"
  local dst="$2"
  mkdir -p "${dst}"
  tar -C "${src}" --exclude '.git' --exclude 'organizations/peerOrganizations' --exclude 'organizations/ordererOrganizations' -cf - . | tar -C "${dst}" -xf -
}

infoln "Staging 1mb-node handoff..."
copy_tree "${ONE_MB_NODE_HOME}" "${OUT_DIR}/1mb-node"

MB_PROD="${ONE_MB_NODE_HOME}/1mb-sdk-apis"
if [ -d "${ONE_MB_NODE_HOME}/1mb-sdk-apis" ]; then
  : # already in 1mb-node
elif [ -d "${PRODUCTION_HOME}/../1mb-production/1mb-sdk-apis" ]; then
  cp -R "${PRODUCTION_HOME}/../1mb-production/1mb-sdk-apis" "${OUT_DIR}/1mb-node/"
fi
if [ -d "${ONE_MB_NODE_HOME}/fabricsdk-final" ]; then
  : # already bundled
elif [ -d "${PRODUCTION_HOME}/fabricsdk-final" ]; then
  cp -R "${PRODUCTION_HOME}/fabricsdk-final" "${OUT_DIR}/1mb-node/"
fi

if [ -f "${ONE_MB_NODE_HOME}/channel-artifacts/business-1mb-channel.block" ]; then
  mkdir -p "${OUT_DIR}/1mb-node/channel-artifacts" "${OUT_DIR}/1mb-node/connection"
  cp "${ONE_MB_NODE_HOME}/channel-artifacts/"*.block "${OUT_DIR}/1mb-node/channel-artifacts/" 2>/dev/null || true
  cp -r "${ONE_MB_NODE_HOME}/connection/." "${OUT_DIR}/1mb-node/connection/" 2>/dev/null || true
fi

cp "${PRODUCTION_HOME}/enterprise/README.md" "${OUT_DIR}/README-PLATFORM.md"

(cd "${OUT_DIR}" && zip -rq "${ZIP}" .)
successln "Handoff package: ${ZIP}"
