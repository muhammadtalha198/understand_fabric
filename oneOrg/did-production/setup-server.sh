#!/usr/bin/env bash
#
# One-time server setup — run this ONCE on the Ubuntu server.
#
# Prerequisites:
#   - Docker + Docker Compose installed
#   - Git installed
#   - Internet access (to download Fabric binaries and Docker images)
#
# Usage:
#   ssh did-fabric@36.50.13.24
#   curl -sSL https://raw.githubusercontent.com/Swati-Technologies/did-fabric-service/main/setup-server.sh | bash
#   OR: copy this file to the server and run: bash setup-server.sh
#

set -euo pipefail

FABRIC_VERSION="2.5.15"
CA_VERSION="1.5.15"
FABRIC_BIN="$HOME/fabric-bin"

echo "============================================"
echo " DID Production — One-Time Server Setup"
echo "============================================"

# ---------- 1. Install Fabric CLI binaries (Linux amd64) ----------
if [ -f "$FABRIC_BIN/peer" ]; then
  echo "[OK] Fabric binaries already installed at $FABRIC_BIN"
  "$FABRIC_BIN/peer" version 2>/dev/null || true
else
  echo "[1/4] Downloading Fabric ${FABRIC_VERSION} binaries..."
  mkdir -p "$FABRIC_BIN"
  mkdir -p /tmp/fabric-dl && cd /tmp/fabric-dl
  rm -rf bin config builders 2>/dev/null || true
  curl -sSL https://bit.ly/2ysbOFE | bash -s -- ${FABRIC_VERSION} ${CA_VERSION} -d -s
  cp -r bin/* "$FABRIC_BIN/"
  cd ~ && rm -rf /tmp/fabric-dl
  echo "[OK] Fabric binaries installed at $FABRIC_BIN"
fi

# ---------- 2. Add to PATH if not already ----------
if ! echo "$PATH" | grep -q "$FABRIC_BIN"; then
  echo "export PATH=\"$FABRIC_BIN:\$PATH\"" >> ~/.bashrc
  export PATH="$FABRIC_BIN:$PATH"
  echo "[OK] Added $FABRIC_BIN to PATH (in .bashrc)"
else
  echo "[OK] $FABRIC_BIN already in PATH"
fi

# ---------- 3. Pull Fabric Docker images ----------
echo "[2/4] Pulling Fabric Docker images..."
docker pull hyperledger/fabric-peer:${FABRIC_VERSION}
docker pull hyperledger/fabric-orderer:${FABRIC_VERSION}
docker pull hyperledger/fabric-ccenv:${FABRIC_VERSION}
docker pull hyperledger/fabric-baseos:${FABRIC_VERSION}
docker pull hyperledger/fabric-ca:${CA_VERSION}
docker pull couchdb:3.4.2
echo "[OK] Docker images pulled."

# ---------- 4. Verify ----------
echo ""
echo "[3/4] Verification:"
echo "  peer version:             $(peer version 2>&1 | head -1)"
echo "  configtxgen:              $(which configtxgen)"
echo "  fabric-ca-client:         $(which fabric-ca-client)"
echo "  docker:                   $(docker --version)"
echo "  docker compose:           $(docker compose version)"
echo ""

echo "[4/4] Server is ready."
echo ""
echo "Next steps:"
echo "  1. Clone your repo:    git clone <repo-url> ~/did-production"
echo "  2. Create .env:        cp ~/did-production/.env.example ~/did-production/.env"
echo "                         Then edit .env with passwords, SERVER_IP, DOCKER_SOCK_PATH, DID_API_PORT, etc."
echo "  3. Start network:      cd ~/did-production"
echo "                         ./network.sh up -g couchdb createChannel"
echo "                         ./network.sh deployChaincodes        # deploys DID + business chaincodes"
echo "  4. Start API:          docker compose -f compose/docker-compose.yaml --env-file .env up -d --build blockchain-api"
echo ""
echo "After that, CI/CD (GitHub Actions) handles all future deploys automatically."
