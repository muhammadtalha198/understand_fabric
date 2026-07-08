#!/usr/bin/env bash
NODE_HOME="$(cd "$(dirname "$0")/.." && pwd)"
export CORE_PEER_TLS_ENABLED=true
export ORDERER_CA="${NODE_HOME}/connection/orderer-tls-ca.pem"

setGlobals() {
  export CORE_PEER_LOCALMSPID=OneMbMSP
  export CORE_PEER_TLS_ROOTCERT_FILE="${NODE_HOME}/organizations/peerOrganizations/1mborg.example.com/tlsca/tlsca.1mborg.example.com-cert.pem"
  export CORE_PEER_MSPCONFIGPATH="${NODE_HOME}/organizations/peerOrganizations/1mborg.example.com/users/Admin@1mborg.example.com/msp"
  export CORE_PEER_ADDRESS="localhost:${PEER_PORT:-8051}"
}

verifyResult() {
  if [ "$1" -ne 0 ]; then
    echo "ERROR: $2" >&2
    exit 1
  fi
}
