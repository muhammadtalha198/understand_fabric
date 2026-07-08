#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PEER_ORG_BASE="${ROOT_DIR}/../organizations/peerOrganizations"
DEFAULT_KEYSTORE="${PEER_ORG_BASE}/didorg.example.com/users/Admin@didorg.example.com/msp/keystore"

ORG1_KEY_DIR=""
if [ -d "${DEFAULT_KEYSTORE}" ]; then
  ORG1_KEY_DIR="${DEFAULT_KEYSTORE}"
else
  # Fallback if repo layout or casing differs slightly
  ORG1_KEY_DIR="$(find "${PEER_ORG_BASE}" -type d \( \
    -path '*/users/Admin@didorg.example.com/msp/keystore' \
    -o -path '*/users/admin@didorg.example.com/msp/keystore' \
    \) 2>/dev/null | head -1 || true)"
fi

if [ -z "${ORG1_KEY_DIR}" ] || [ ! -d "${ORG1_KEY_DIR}" ]; then
  echo "ERROR: didOrg admin keystore directory not found."
  echo "Expected (default):"
  echo "  ${DEFAULT_KEYSTORE}"
  echo "Run from repo root after a successful enroll:"
  echo "  ./network.sh up -g couchdb createChannel"
  echo "Then list what exists under users:"
  if [ -d "${PEER_ORG_BASE}/didorg.example.com/users" ]; then
    ls -la "${PEER_ORG_BASE}/didorg.example.com/users" 2>/dev/null || true
  else
    echo "  (no didorg.example.com/users yet — peer org not materialized)"
  fi
  exit 1
fi

ORG1_KEY_FILE=""
shopt -s nullglob
for f in "${ORG1_KEY_DIR}"/*; do
  [ -f "$f" ] || continue
  b="$(basename "$f")"
  [[ "${b}" =~ ^Issuer ]] && continue
  if [[ "${b}" == *_sk ]] || [[ "${b}" == "priv_sk" ]] || [[ "${b}" == "id_ecdsa" ]] || [[ "${b}" == "private_sk" ]]; then
    ORG1_KEY_FILE="${b}"
    break
  fi
done
# Newer enrollments may use a single PEM or other filename in keystore
if [ -z "${ORG1_KEY_FILE}" ]; then
  for f in "${ORG1_KEY_DIR}"/*; do
    [ -f "$f" ] || continue
    b="$(basename "$f")"
    [[ "${b}" =~ ^Issuer ]] && continue
    [[ "${b}" == *cert* ]] && continue
    ORG1_KEY_FILE="${b}"
    break
  done
fi

if [ -z "${ORG1_KEY_FILE}" ]; then
  echo "ERROR: No private key file found in:"
  echo "  ${ORG1_KEY_DIR}"
  ls -la "${ORG1_KEY_DIR}" 2>/dev/null || true
  exit 1
fi

for profile in test-network server-network; do
  TEMPLATE="${ROOT_DIR}/connection-profile/${profile}.template.json"
  OUTPUT="${ROOT_DIR}/connection-profile/${profile}.json"
  if [ ! -f "${TEMPLATE}" ]; then
    echo "WARN: Template not found, skipping ${TEMPLATE}"
    continue
  fi
  cp "${TEMPLATE}" "${OUTPUT}"
  sed -i.bak "s/__ORG1_ADMIN_KEY__/${ORG1_KEY_FILE}/g" "${OUTPUT}"
  rm -f "${OUTPUT}.bak"
  echo "Generated: ${OUTPUT}"
done

echo "Using didOrg admin key: ${ORG1_KEY_FILE}"
