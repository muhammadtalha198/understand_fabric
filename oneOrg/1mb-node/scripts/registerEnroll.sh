#!/usr/bin/env bash
# Enroll OneMbMSP identities only (no orderer — consortium uses platform orderer).

ENV_FILE="${NETWORK_ENV_FILE:-$(dirname "$0")/../.env.local}"
if [ ! -f "${ENV_FILE}" ]; then
  ENV_FILE="$(dirname "$0")/../.env"
fi
source "${ENV_FILE}"
. "$(dirname "$0")/utils.sh"

set -euo pipefail
cd "$(dirname "$0")/.."

copyFirstFile() {
  local pattern="$1"
  local dest="$2"
  local matches=()
  matches=( $pattern )
  local newest="${matches[0]}"
  local f=""
  for f in "${matches[@]}"; do
    [ "${f}" -nt "${newest}" ] && newest="${f}"
  done
  cp "${newest}" "${dest}"
}

registerIfNotExists() {
  local label="$1"
  shift
  local out
  set +e
  out="$("$@" 2>&1)"
  local rc=$?
  set -e
  if [ $rc -eq 0 ]; then return 0; fi
  if echo "$out" | grep -qiE "already registered|Error Code: 74"; then
    warnln "${label} already registered (skipping)"
    return 0
  fi
  echo "$out" >&2
  return $rc
}

ensureCaCerts() {
  mkdir -p organizations/fabric-ca/oneMbOrg
  for _ in $(seq 1 15); do
    docker cp ca_1mborg:/etc/hyperledger/fabric-ca-server/ca-cert.pem \
      organizations/fabric-ca/oneMbOrg/ca-cert.pem >/dev/null 2>&1 && break
    sleep 1
  done
  [ -f organizations/fabric-ca/oneMbOrg/ca-cert.pem ] || fatalln "ca_1mborg not ready"
}

createoneMbOrg() {
  mkdir -p organizations/peerOrganizations/1mborg.example.com/
  export FABRIC_CA_CLIENT_HOME=${PWD}/organizations/peerOrganizations/1mborg.example.com/

  fabric-ca-client enroll \
    -u "https://${CA_ORG1_ADMIN_USER}:${CA_ORG1_ADMIN_PASS}@localhost:${CA_ORG1_PORT}" \
    --caname ca-1mborg \
    --tls.certfiles "${PWD}/organizations/fabric-ca/oneMbOrg/ca-cert.pem"

  local org1_ca_cert="localhost-${CA_ORG1_PORT}-ca-1mborg.pem"
  cat > organizations/peerOrganizations/1mborg.example.com/msp/config.yaml <<EOF
NodeOUs:
  Enable: true
  ClientOUIdentifier:
    Certificate: cacerts/${org1_ca_cert}
    OrganizationalUnitIdentifier: client
  PeerOUIdentifier:
    Certificate: cacerts/${org1_ca_cert}
    OrganizationalUnitIdentifier: peer
  AdminOUIdentifier:
    Certificate: cacerts/${org1_ca_cert}
    OrganizationalUnitIdentifier: admin
  OrdererOUIdentifier:
    Certificate: cacerts/${org1_ca_cert}
    OrganizationalUnitIdentifier: orderer
EOF

  mkdir -p organizations/peerOrganizations/1mborg.example.com/msp/tlscacerts
  mkdir -p organizations/peerOrganizations/1mborg.example.com/tlsca
  mkdir -p organizations/peerOrganizations/1mborg.example.com/ca
  cp organizations/fabric-ca/oneMbOrg/ca-cert.pem organizations/peerOrganizations/1mborg.example.com/ca/ca.1mborg.example.com-cert.pem

  registerIfNotExists peer0 fabric-ca-client register --caname ca-1mborg --id.name peer0 --id.secret "${PEER0_PW}" --id.type peer --tls.certfiles organizations/fabric-ca/oneMbOrg/ca-cert.pem
  registerIfNotExists appUser fabric-ca-client register --caname ca-1mborg --id.name appUser --id.secret "${APP_USER_PW}" --id.type client --tls.certfiles organizations/fabric-ca/oneMbOrg/ca-cert.pem
  registerIfNotExists 1mborgadmin fabric-ca-client register --caname ca-1mborg --id.name 1mborgadmin --id.secret "${ORG1_ADMIN_PW}" --id.type admin --tls.certfiles organizations/fabric-ca/oneMbOrg/ca-cert.pem

  fabric-ca-client enroll -u "https://peer0:${PEER0_PW}@localhost:${CA_ORG1_PORT}" --caname ca-1mborg \
    -M organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/msp \
    --tls.certfiles organizations/fabric-ca/oneMbOrg/ca-cert.pem
  cp organizations/peerOrganizations/1mborg.example.com/msp/config.yaml \
    organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/msp/config.yaml

  fabric-ca-client enroll -u "https://peer0:${PEER0_PW}@localhost:${CA_ORG1_PORT}" --caname ca-1mborg \
    -M organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls \
    --enrollment.profile tls --csr.hosts peer0.1mborg.example.com --csr.hosts localhost \
    --tls.certfiles organizations/fabric-ca/oneMbOrg/ca-cert.pem

  copyFirstFile "organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/tlscacerts/*" \
    organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/ca.crt
  copyFirstFile "organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/signcerts/*" \
    organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/server.crt
  copyFirstFile "organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/keystore/*" \
    organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/server.key
  copyFirstFile "organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/tlscacerts/*" \
    organizations/peerOrganizations/1mborg.example.com/msp/tlscacerts/ca.crt
  copyFirstFile "organizations/peerOrganizations/1mborg.example.com/peers/peer0.1mborg.example.com/tls/tlscacerts/*" \
    organizations/peerOrganizations/1mborg.example.com/tlsca/tlsca.1mborg.example.com-cert.pem

  fabric-ca-client enroll -u "https://appUser:${APP_USER_PW}@localhost:${CA_ORG1_PORT}" --caname ca-1mborg \
    -M organizations/peerOrganizations/1mborg.example.com/users/appUser/msp \
    --tls.certfiles organizations/fabric-ca/oneMbOrg/ca-cert.pem
  cp organizations/peerOrganizations/1mborg.example.com/msp/config.yaml \
    organizations/peerOrganizations/1mborg.example.com/users/appUser/msp/config.yaml

  fabric-ca-client enroll -u "https://1mborgadmin:${ORG1_ADMIN_PW}@localhost:${CA_ORG1_PORT}" --caname ca-1mborg \
    -M organizations/peerOrganizations/1mborg.example.com/users/Admin@1mborg.example.com/msp \
    --tls.certfiles organizations/fabric-ca/oneMbOrg/ca-cert.pem
  cp organizations/peerOrganizations/1mborg.example.com/msp/config.yaml \
    organizations/peerOrganizations/1mborg.example.com/users/Admin@1mborg.example.com/msp/config.yaml
}

ensureCaCerts
createoneMbOrg
successln "OneMbMSP identities created (consortium node — no local orderer)."
