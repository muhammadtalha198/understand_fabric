#!/usr/bin/env bash

# Load all passwords and settings from selected env file
ENV_FILE="${NETWORK_ENV_FILE:-$(dirname "$0")/../.env}"
source "${ENV_FILE}"
. "$(dirname "$0")/utils.sh"

set -euo pipefail

PRODUCTION_HOME="$(cd "$(dirname "$0")/.." && pwd)"

copyFirstFile() {
  # copyFirstFile "<glob>" "<dest>"
  # Safely handles re-runs where folders may contain multiple files.
  local pattern="$1"
  local dest="$2"
  local matches=()
  # shellcheck disable=SC2206
  matches=( $pattern )
  if [ ${#matches[@]} -eq 0 ] || [ ! -e "${matches[0]}" ]; then
    fatalln "No files matched pattern: ${pattern}"
  fi

  # When a directory already has multiple artifacts (e.g. multiple re-enrolls),
  # selecting "the first" match can pair a cert with a non-matching key.
  # Pick the newest file deterministically by mtime instead.
  local newest="${matches[0]}"
  local f=""
  for f in "${matches[@]}"; do
    if [ "${f}" -nt "${newest}" ]; then
      newest="${f}"
    fi
  done

  cp "${newest}" "${dest}"
}

ensureCaCerts() {
  mkdir -p "${PRODUCTION_HOME}/organizations/fabric-ca/didOrg" "${PRODUCTION_HOME}/organizations/fabric-ca/didOrderer"

  infoln "Refreshing didOrg CA root cert from container..."
  for _ in $(seq 1 10); do
    if docker cp ca_didorg:/etc/hyperledger/fabric-ca-server/ca-cert.pem \
      "${PRODUCTION_HOME}/organizations/fabric-ca/didOrg/ca-cert.pem" >/dev/null 2>&1; then
      break
    fi
    sleep 1
  done

  infoln "Refreshing Orderer CA root cert from container..."
  for _ in $(seq 1 10); do
    if docker cp ca_orderer:/etc/hyperledger/fabric-ca-server/ca-cert.pem \
      "${PRODUCTION_HOME}/organizations/fabric-ca/didOrderer/ca-cert.pem" >/dev/null 2>&1; then
      break
    fi
    sleep 1
  done

  if [ ! -f "${PRODUCTION_HOME}/organizations/fabric-ca/didOrg/ca-cert.pem" ] || \
     [ ! -f "${PRODUCTION_HOME}/organizations/fabric-ca/didOrderer/ca-cert.pem" ]; then
    fatalln "Failed to fetch CA root certs from CA containers. Ensure ca_didorg/ca_orderer are running."
  fi
}

registerIfNotExists() {
  # Usage: registerIfNotExists "<label>" fabric-ca-client register ...
  local label="$1"
  shift

  local out
  set +e
  out="$("$@" 2>&1)"
  local rc=$?
  set -e

  if [ $rc -eq 0 ]; then
    return 0
  fi

  if echo "$out" | grep -qiE "already registered|is already registered|Error Code: 74"; then
    warnln "${label} already registered (skipping)"
    return 0
  fi

  echo "$out" >&2
  return $rc
}


function createdidOrg() {
  infoln "Enrolling the CA admin"
  mkdir -p organizations/peerOrganizations/didorg.example.com/

  export FABRIC_CA_CLIENT_HOME=${PWD}/organizations/peerOrganizations/didorg.example.com/

  fabric-ca-client enroll \
    -u "https://${CA_ORG1_ADMIN_USER}:${CA_ORG1_ADMIN_PASS}@localhost:${CA_ORG1_PORT}" \
    --caname ca-didorg \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  echo 'NodeOUs:
  Enable: true
  ClientOUIdentifier:
    Certificate: cacerts/localhost-7054-ca-didorg.pem
    OrganizationalUnitIdentifier: client
  PeerOUIdentifier:
    Certificate: cacerts/localhost-7054-ca-didorg.pem
    OrganizationalUnitIdentifier: peer
  AdminOUIdentifier:
    Certificate: cacerts/localhost-7054-ca-didorg.pem
    OrganizationalUnitIdentifier: admin
  OrdererOUIdentifier:
    Certificate: cacerts/localhost-7054-ca-didorg.pem
    OrganizationalUnitIdentifier: orderer' > "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/config.yaml"

  # Prepare folders; TLS CA files are populated after peer TLS enrollment below.
  mkdir -p "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/tlscacerts"
  mkdir -p "${PWD}/organizations/peerOrganizations/didorg.example.com/tlsca"

  # Copy didorg CA cert to ca
  mkdir -p "${PWD}/organizations/peerOrganizations/didorg.example.com/ca"
  cp "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem" "${PWD}/organizations/peerOrganizations/didorg.example.com/ca/ca.didorg.example.com-cert.pem"

  infoln "Registering peer0"
  registerIfNotExists "peer0" fabric-ca-client register \
    --caname ca-didorg \
    --id.name peer0 \
    --id.secret "${PEER0_PW}" \
    --id.type peer \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  infoln "Registering appUser"
  registerIfNotExists "appUser" fabric-ca-client register \
    --caname ca-didorg \
    --id.name appUser \
    --id.secret "${APP_USER_PW}" \
    --id.type client \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  infoln "Registering issuer1"
  registerIfNotExists "issuer1" fabric-ca-client register \
    --caname ca-didorg \
    --id.name issuer1 \
    --id.secret "${ISSUER1_PW}" \
    --id.type client \
    --id.attrs "role=issuer:ecert" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  infoln "Registering verifier1"
  registerIfNotExists "verifier1" fabric-ca-client register \
    --caname ca-didorg \
    --id.name verifier1 \
    --id.secret "${VERIFIER1_PW}" \
    --id.type client \
    --id.attrs "role=verifier:ecert" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  infoln "Registering the org admin"
  registerIfNotExists "didorgadmin" fabric-ca-client register \
    --caname ca-didorg \
    --id.name didorgadmin \
    --id.secret "${ORG1_ADMIN_PW}" \
    --id.type admin \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  infoln "Generating the peer0 msp"
  fabric-ca-client enroll \
    -u "https://peer0:${PEER0_PW}@localhost:${CA_ORG1_PORT}" \
    --caname ca-didorg \
    -M "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/msp" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  cp "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/config.yaml" "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/msp/config.yaml"

  infoln "Generating the peer0 TLS certificates"
  fabric-ca-client enroll \
    -u "https://peer0:${PEER0_PW}@localhost:${CA_ORG1_PORT}" \
    --caname ca-didorg \
    -M "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls" \
    --enrollment.profile tls \
    --csr.hosts peer0.didorg.example.com \
    --csr.hosts localhost \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  # Copy TLS certs to well known names
  copyFirstFile "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/tlscacerts/*" \
    "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/ca.crt"
  copyFirstFile "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/signcerts/*" \
    "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/server.crt"
  copyFirstFile "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/keystore/*" \
    "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/server.key"

  # Use the exact TLS CA emitted for peer TLS enrollment as the shared org TLS trust root.
  # This avoids stale/mismatched CA copies causing x509 unknown-authority handshake errors.
  copyFirstFile "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/tlscacerts/*" \
    "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/tlscacerts/ca.crt"
  copyFirstFile "${PWD}/organizations/peerOrganizations/didorg.example.com/peers/peer0.didorg.example.com/tls/tlscacerts/*" \
    "${PWD}/organizations/peerOrganizations/didorg.example.com/tlsca/tlsca.didorg.example.com-cert.pem"

  infoln "Generating the appUser msp"
  fabric-ca-client enroll \
    -u "https://appUser:${APP_USER_PW}@localhost:${CA_ORG1_PORT}" \
    --caname ca-didorg \
    -M "${PWD}/organizations/peerOrganizations/didorg.example.com/users/appUser/msp" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  cp "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/config.yaml" "${PWD}/organizations/peerOrganizations/didorg.example.com/users/appUser/msp/config.yaml"

  infoln "Generating the issuer1 msp"
  fabric-ca-client enroll \
    -u "https://issuer1:${ISSUER1_PW}@localhost:${CA_ORG1_PORT}" \
    --caname ca-didorg \
    -M "${PWD}/organizations/peerOrganizations/didorg.example.com/users/issuer1/msp" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  cp "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/config.yaml" "${PWD}/organizations/peerOrganizations/didorg.example.com/users/issuer1/msp/config.yaml"

  infoln "Generating the verifier1 msp"
  fabric-ca-client enroll \
    -u "https://verifier1:${VERIFIER1_PW}@localhost:${CA_ORG1_PORT}" \
    --caname ca-didorg \
    -M "${PWD}/organizations/peerOrganizations/didorg.example.com/users/verifier1/msp" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  cp "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/config.yaml" "${PWD}/organizations/peerOrganizations/didorg.example.com/users/verifier1/msp/config.yaml"

  infoln "Generating the org admin msp"
  fabric-ca-client enroll \
    -u "https://didorgadmin:${ORG1_ADMIN_PW}@localhost:${CA_ORG1_PORT}" \
    --caname ca-didorg \
    -M "${PWD}/organizations/peerOrganizations/didorg.example.com/users/Admin@didorg.example.com/msp" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrg/ca-cert.pem"

  cp "${PWD}/organizations/peerOrganizations/didorg.example.com/msp/config.yaml" "${PWD}/organizations/peerOrganizations/didorg.example.com/users/Admin@didorg.example.com/msp/config.yaml"
}

function createOrderer() {
  infoln "Enrolling the CA admin"
  mkdir -p organizations/ordererOrganizations/example.com

  export FABRIC_CA_CLIENT_HOME=${PWD}/organizations/ordererOrganizations/example.com

  fabric-ca-client enroll \
    -u "https://${CA_ORDERER_ADMIN_USER}:${CA_ORDERER_ADMIN_PASS}@localhost:${CA_ORDERER_PORT}" \
    --caname ca-orderer \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem"

  echo 'NodeOUs:
  Enable: true
  ClientOUIdentifier:
    Certificate: cacerts/localhost-9054-ca-orderer.pem
    OrganizationalUnitIdentifier: client
  PeerOUIdentifier:
    Certificate: cacerts/localhost-9054-ca-orderer.pem
    OrganizationalUnitIdentifier: peer
  AdminOUIdentifier:
    Certificate: cacerts/localhost-9054-ca-orderer.pem
    OrganizationalUnitIdentifier: admin
  OrdererOUIdentifier:
    Certificate: cacerts/localhost-9054-ca-orderer.pem
    OrganizationalUnitIdentifier: orderer' > "${PWD}/organizations/ordererOrganizations/example.com/msp/config.yaml"

  # Copy orderer CA cert to msp/tlscacerts
  mkdir -p "${PWD}/organizations/ordererOrganizations/example.com/msp/tlscacerts"
  cp "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem" "${PWD}/organizations/ordererOrganizations/example.com/msp/tlscacerts/tlsca.example.com-cert.pem"

  # Copy orderer CA cert to tlsca
  mkdir -p "${PWD}/organizations/ordererOrganizations/example.com/tlsca"
  cp "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem" "${PWD}/organizations/ordererOrganizations/example.com/tlsca/tlsca.example.com-cert.pem"

  # Register and enroll orderer
  # To add more orderers later just add them to this loop:
  # for ORDERER in orderer orderer2 orderer3; do
  for ORDERER in didorderer; do
    infoln "Registering ${ORDERER}"
    registerIfNotExists "${ORDERER}" fabric-ca-client register \
      --caname ca-orderer \
      --id.name "${ORDERER}" \
      --id.secret "${ORDERER_PW}" \
      --id.type orderer \
      --tls.certfiles "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem"

    infoln "Generating the ${ORDERER} MSP"
    fabric-ca-client enroll \
      -u "https://${ORDERER}:${ORDERER_PW}@localhost:${CA_ORDERER_PORT}" \
      --caname ca-orderer \
      -M "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/msp" \
      --tls.certfiles "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem"

    cp "${PWD}/organizations/ordererOrganizations/example.com/msp/config.yaml" "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/msp/config.yaml"

    # Rename signcert for consistency
    mv "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/msp/signcerts/cert.pem" "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/msp/signcerts/${ORDERER}.example.com-cert.pem"

    infoln "Generating the ${ORDERER} TLS certificates"
    fabric-ca-client enroll \
      -u "https://${ORDERER}:${ORDERER_PW}@localhost:${CA_ORDERER_PORT}" \
      --caname ca-orderer \
      -M "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls" \
      --enrollment.profile tls \
      --csr.hosts "${ORDERER}.example.com" \
      --csr.hosts localhost \
      --tls.certfiles "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem"

    # Copy TLS certs to well known names
    copyFirstFile "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls/tlscacerts/*" \
      "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls/ca.crt"
    copyFirstFile "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls/signcerts/*" \
      "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls/server.crt"
    copyFirstFile "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls/keystore/*" \
      "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls/server.key"

    # Copy CA cert to orderer msp/tlscacerts
    mkdir -p "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/msp/tlscacerts"
    copyFirstFile "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/tls/tlscacerts/*" \
      "${PWD}/organizations/ordererOrganizations/example.com/orderers/${ORDERER}.example.com/msp/tlscacerts/tlsca.example.com-cert.pem"
  done

  infoln "Registering the orderer admin"
  registerIfNotExists "ordererAdmin" fabric-ca-client register \
    --caname ca-orderer \
    --id.name ordererAdmin \
    --id.secret "${ORDERER_ADMIN_PW}" \
    --id.type admin \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem"

  infoln "Generating the orderer admin msp"
  fabric-ca-client enroll \
    -u "https://ordererAdmin:${ORDERER_ADMIN_PW}@localhost:${CA_ORDERER_PORT}" \
    --caname ca-orderer \
    -M "${PWD}/organizations/ordererOrganizations/example.com/users/Admin@example.com/msp" \
    --tls.certfiles "${PWD}/organizations/fabric-ca/didOrderer/ca-cert.pem"

  cp "${PWD}/organizations/ordererOrganizations/example.com/msp/config.yaml" "${PWD}/organizations/ordererOrganizations/example.com/users/Admin@example.com/msp/config.yaml"
}

# ─────────────────────────────────────────
# MAIN EXECUTION
# Call both functions to create
# all identities and certificates
# ─────────────────────────────────────────

# Must run from production folder
# so all paths resolve correctly
cd "$(dirname "$0")/.."

ensureCaCerts

infoln "Creating didOrg identities..."
createdidOrg

infoln "Creating Orderer identities..."
createOrderer

infoln "All identities created successfully!"