#!/usr/bin/env bash
#
# Enterprise consortium env for peer CLI (2 orgs).
# Org 1 = DidMSP (platform). Org 2 = OneMbMSP (business node).
#

. "$(dirname "$0")/../../scripts/utils.sh"

PRODUCTION_HOME="${PRODUCTION_HOME:-$(cd "$(dirname "$0")/../.." && pwd)}"
ONE_MB_NODE_HOME="${ONE_MB_NODE_HOME:-$(cd "${PRODUCTION_HOME}/../1mb-node" && pwd)}"

export CORE_PEER_TLS_ENABLED=true
export ORDERER_CA="${PRODUCTION_HOME}/organizations/ordererOrganizations/example.com/tlsca/tlsca.example.com-cert.pem"
export PEER0_ORG1_CA="${PRODUCTION_HOME}/organizations/peerOrganizations/didorg.example.com/tlsca/tlsca.didorg.example.com-cert.pem"
export PEER0_ORG2_CA="${ONE_MB_NODE_HOME}/organizations/peerOrganizations/1mborg.example.com/tlsca/tlsca.1mborg.example.com-cert.pem"

setGlobals() {
  local USING_ORG=""
  if [ -n "${OVERRIDE_ORG:-}" ]; then
    USING_ORG="${OVERRIDE_ORG}"
  else
    USING_ORG="$1"
  fi
  infoln "Using organization ${USING_ORG}"

  if [ "${USING_ORG}" -eq 1 ]; then
    export CORE_PEER_LOCALMSPID=DidMSP
    export CORE_PEER_TLS_ROOTCERT_FILE="${PEER0_ORG1_CA}"
    export CORE_PEER_MSPCONFIGPATH="${PRODUCTION_HOME}/organizations/peerOrganizations/didorg.example.com/users/Admin@didorg.example.com/msp"
    export CORE_PEER_ADDRESS="localhost:7051"
  elif [ "${USING_ORG}" -eq 2 ]; then
    export CORE_PEER_LOCALMSPID=OneMbMSP
    export CORE_PEER_TLS_ROOTCERT_FILE="${PEER0_ORG2_CA}"
    export CORE_PEER_MSPCONFIGPATH="${ONE_MB_NODE_HOME}/organizations/peerOrganizations/1mborg.example.com/users/Admin@1mborg.example.com/msp"
    export CORE_PEER_ADDRESS="localhost:${ONE_MB_PEER_PORT:-8051}"
  else
    errorln "ORG Unknown: ${USING_ORG}"
    exit 1
  fi

  if [ "${VERBOSE:-false}" = "true" ]; then
    env | grep CORE || true
  fi
}

parsePeerConnectionParameters() {
  PEER_CONN_PARMS=()
  PEERS=""
  while [ "$#" -gt 0 ]; do
    setGlobals "$1"
    local peer_label="peer0.org$1"
    if [ "$1" -eq 1 ]; then
      peer_label="peer0.didorg.example.com"
    elif [ "$1" -eq 2 ]; then
      peer_label="peer0.1mborg.example.com"
    fi
    if [ -z "$PEERS" ]; then
      PEERS="$peer_label"
    else
      PEERS="$PEERS $peer_label"
    fi
    PEER_CONN_PARMS=("${PEER_CONN_PARMS[@]}" --peerAddresses "${CORE_PEER_ADDRESS}")
    local ca_var="PEER0_ORG${1}_CA"
  PEER_CONN_PARMS=("${PEER_CONN_PARMS[@]}" --tlsRootCertFiles "${!ca_var}")
    shift
  done
}

verifyResult() {
  if [ "$1" -ne 0 ]; then
    fatalln "$2"
  fi
}
