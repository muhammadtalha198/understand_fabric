# did-fabric-service

DID platform backed by Hyperledger Fabric: chaincode on the ledger plus a Go REST API (`did-sdk-apis`) for your backend.

---

## Prerequisites (local Mac)

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) running
- Fabric CLI binaries on your `PATH` (e.g. from `fabric-samples`):

```bash
export PATH="$HOME/Documents/oneOrg/fabric-samples/bin:$PATH"
which peer configtxgen osnadmin fabric-ca-client jq
```

Adjust the path if your `fabric-samples` folder lives somewhere else.

---

## Quick Start Commands (Local + Server)

Use this section when you just need the exact commands in order.

### Local (Mac) — full flow

```bash
cd ~/Documents/oneOrg/did-production
export PATH="$HOME/Documents/oneOrg/fabric-samples/bin:$PATH"

# Optional full reset (destructive for local Docker volumes + generated crypto)
bash ./testnetwork.sh clean

# Network + channel
bash ./testnetwork.sh up -g couchdb createChannel

# DID chaincode
bash ./testnetwork.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 1

# API container
docker compose -f compose/docker-compose.yaml --env-file .env.local up -d --build --remove-orphans blockchain-api

# Quick checks
docker ps --format "table {{.Names}}\t{{.Status}}"
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/health
```

### Server (Ubuntu) — full flow

```bash
# 0) SSH
ssh did-fabric@36.50.13.13

# 1) Repo + PATH
cd /home/did-fabric/did-fabric-service
git checkout main
git pull origin main
export PATH="$HOME/fabric-bin:$PATH"

# 2) Optional full reset (destructive for server Docker volumes + generated crypto)
./network.sh clean

# If clean hits permission denied under organizations/, run once:
# sudo rm -rf organizations/peerOrganizations organizations/ordererOrganizations
# sudo chown -R did-fabric:did-fabric organizations

# 3) Network + channel
./network.sh up -g couchdb createChannel

# 4) DID chaincode
./network.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 1

# 5) API container
docker compose -f compose/docker-compose.yaml --env-file .env up -d --build --remove-orphans blockchain-api

# Optional Explorer (use && so compose does not run if profile generation fails)
./blockchain-explorer/scripts/generate-connection-profile.sh && \
  docker compose -f compose/docker-compose.yaml --env-file .env up -d --build explorer explorerdb

# Quick checks
docker ps --format "table {{.Names}}\t{{.Status}}"
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/health
```

Important:

- Local flow uses `.env.local`; server flow uses `.env`.
- Run `scp` uploads from your Mac terminal, not from inside an SSH session.

### Public URLs (any laptop — API, Swagger, and Explorer)

**Why this exists:** If you deploy on a server, anyone who should use the app from their own PC must reach it via the server’s **public IP** and the **ports you publish**. `127.0.0.1` / `localhost` only mean “this machine” — they are for quick checks **after SSH on the server**, not for sharing with a frontend team.

**Same rule for Explorer as for the API:** Hyperledger Explorer is a normal web UI in the `explorer` container. It is reachable from other computers **only if** (a) the `explorer` container is **Up/healthy**, (b) **`EXPLORER_UI_PORT`** is published (compose maps `0.0.0.0:<EXPLORER_UI_PORT>` → container), and (c) **host + cloud firewall** allow **inbound TCP** on that port. There is nothing special that limits Explorer to “only the server browser”; if it fails remotely, it is always networking or the container not running.

Read **`DID_API_PORT`** and **`EXPLORER_UI_PORT`** from `.env` (defaults are often `8080` and `8091`). Replace `<SERVER_PUBLIC_IP>` with your VM’s public IPv4.

| What | URL to share (any laptop on the internet, once firewalls allow it) |
|------|------------------------------------------------------------------------|
| Health | `http://<SERVER_PUBLIC_IP>:<DID_API_PORT>/health` |
| Swagger | `http://<SERVER_PUBLIC_IP>:<DID_API_PORT>/swagger/index.html` |
| REST API | `http://<SERVER_PUBLIC_IP>:<DID_API_PORT>/api/users/...` |
| **Hyperledger Explorer (UI)** | `http://<SERVER_PUBLIC_IP>:<EXPLORER_UI_PORT>/` |

The Explorer **database** (`explorerdb`) is **not** meant to be exposed to the public internet; only the **Explorer web port** above should be opened. `compose/docker-compose.yaml` publishes the API and Explorer UI on **all interfaces** (`0.0.0.0`); you still must allow those ports through **Ubuntu `ufw`** and your **cloud security group**.

**1) Containers must be healthy.** On the server:

```bash
docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" | grep -E 'blockchain-api|explorer'
curl -sS -o /dev/null -w "API health HTTP %{http_code}\n" http://127.0.0.1:${DID_API_PORT:-8080}/health
curl -sS -o /dev/null -w "Explorer root HTTP %{http_code}\n" http://127.0.0.1:${EXPLORER_UI_PORT:-8091}/
```

(Export ports from `.env` first if those variables are not set in your shell: `set -a && source .env && set +a`.)

**2) Open the host firewall (Ubuntu `ufw`)** — use the **same** port numbers as in `.env`:

```bash
sudo ufw status verbose
sudo ufw allow 22/tcp
sudo ufw allow "${DID_API_PORT:-8080}"/tcp
sudo ufw allow "${EXPLORER_UI_PORT:-8091}"/tcp
sudo ufw reload
```

**3) Open the cloud “security group” / provider firewall:** inbound **TCP** for **`DID_API_PORT`**, **`EXPLORER_UI_PORT`**, and **22** (SSH). Without this step, laptops on the internet will never reach the server even if `ufw` is open.

**4) Verify from any external machine** (colleague’s laptop or your Mac, not over SSH):

```bash
curl -sS -o /dev/null -w "API health HTTP %{http_code}\n" http://<SERVER_PUBLIC_IP>:<DID_API_PORT>/health
curl -sS -o /dev/null -w "Explorer UI HTTP %{http_code}\n" http://<SERVER_PUBLIC_IP>:<EXPLORER_UI_PORT>/
```

If the first returns **200** but the second fails, open **`EXPLORER_UI_PORT`** in the cloud firewall too (not only the API port).

If curl works but the browser does not, use **`http://`** (not `https://`) unless you put nginx/Caddy with TLS in front.

**Browser vs API from another origin:** If a SPA on another origin calls the API, you may need **CORS** on the API — separate from opening ports.

**Production hardening:** Explorer shows ledger data; restrict by VPN, IP allowlist, or auth in front of Explorer if you do not want the whole internet to browse it.

---

## Local — full stack (network + channel + chaincode)

Run everything from the **repository root** (the folder that contains `testnetwork.sh`).

```bash
cd ~/Documents/oneOrg/did-production
export PATH="$HOME/Documents/oneOrg/fabric-samples/bin:$PATH"
```

If you hit stale channel / join errors, reset first:

```bash
bash ./testnetwork.sh clean
```

Start CAs, CouchDB, orderer, peer, and create the channel:

```bash
bash ./testnetwork.sh up -g couchdb createChannel
```

Deploy the DID chaincode (`didcc` on `didchannel`). Use **sequence 1** on a fresh channel (see `CHAINCODE_SEQUENCE` in `.env.local`):

```bash
bash ./testnetwork.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 1
```

If you see `requested sequence 2 is larger than the next available sequence number 1`, set `CHAINCODE_SEQUENCE=1` in `.env.local` or pass `-ccs 1` as above.

---

## Local — blockchain API

### Option A — API in Docker (recommended)

Same repo root; uses `compose/docker-compose.yaml` and `.env.local`.

```bash
cd ~/Documents/oneOrg/did-production

docker compose -f compose/docker-compose.yaml --env-file .env.local up -d --build blockchain-api
```

Useful commands:

```bash
docker ps --filter name=blockchain-api
docker logs -f blockchain-api
```

Default URL (from `DID_API_PORT` in `.env.local`, usually `8080`):

- Health (no API key): `http://localhost:8080/health`
- User routes require header: `X-API-Key` (value from `BLOCKCHAIN_DID_API_KEY` in `.env.local`)

Example:

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/health
curl -s -H "X-API-Key: local-dev-api-key" http://localhost:8080/api/users/GetUser/example-id
```

Stop only the API container:

```bash
docker compose -f compose/docker-compose.yaml --env-file .env.local stop blockchain-api
```

### Option B — API on the host (`go run`)

Load env vars from `.env.local` (paths there point at your Mac repo). Run from `did-sdk-apis`:

```bash
cd ~/Documents/oneOrg/did-production/did-sdk-apis
set -a && source ../.env.local && set +a
go run ./cmd/server
```

Then call the same `curl` examples as above (adjust host/port if you changed `SERVER_PORT`).

**Note:** `set -a && source ../.env.local` does **not** start Docker; it only exports variables for the current shell.

---

## Local — tear down

```bash
cd ~/Documents/oneOrg/did-production
export PATH="$HOME/Documents/oneOrg/fabric-samples/bin:$PATH"
bash ./testnetwork.sh down
```

To remove volumes and generated crypto (full reset):

```bash
bash ./testnetwork.sh clean
```

---

## How to run on server (production)

Run this flow on a **fresh Ubuntu server** with SSH access. Replace `36.50.13.13` with your server IP and `did-fabric` with your SSH user if different.

`docker compose ... up` only starts containers from compose; it does **not** create the channel or install chaincode. Do **network → channel → deployCC → API** in order.

### Server startup (separate, copy-paste)

Use this exact sequence on server when you want to bring up everything from scratch.

```bash
# 0) SSH
ssh did-fabric@36.50.13.13

# 1) Repo sync
cd /home/did-fabric/did-fabric-service
git checkout main
git pull origin main

# 2) Fabric CLI on PATH (if setup-server already done)
export PATH="$HOME/fabric-bin:$PATH"
which peer fabric-ca-client

# 3) Network + channel + chaincode
chmod +x network.sh setup-server.sh
./network.sh up -g couchdb
./network.sh createChannel
./network.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 1

# 4) Connection profiles for Explorer (once per crypto / admin key change)
chmod +x blockchain-explorer/scripts/generate-connection-profile.sh
./blockchain-explorer/scripts/generate-connection-profile.sh

# 5) API + Explorer (same Docker network as the peer — same pattern as port 8080)
docker compose -f compose/docker-compose.yaml --env-file .env up -d --build blockchain-api explorer explorerdb
docker ps --format "table {{.Names}}\t{{.Status}}" | grep -E "blockchain-api|explorer"
curl -s http://localhost:8080/health
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8081/ || true
```

### Server startup — Blockchain Explorer (recommended: with main compose)

Explorer is defined in `compose/docker-compose.yaml` next to `blockchain-api`, so it joins **`NETWORK_NAME` automatically** (no separate `FABRIC_NETWORK_NAME` to get wrong).

If you previously started Explorer from `blockchain-explorer/docker-compose.yaml`, stop it first (`docker compose ... down` in that folder) to avoid duplicate container names.

```bash
cd /home/did-fabric/did-fabric-service
./blockchain-explorer/scripts/generate-connection-profile.sh
docker compose -f compose/docker-compose.yaml --env-file .env up -d explorer explorerdb
docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" | grep -E "explorer|explorerdb"
docker logs --tail 80 explorer
```

Open Explorer:

- `http://<SERVER_IP>:${EXPLORER_UI_PORT}` (default **8091** in `.env` when `DEGREE_API_PORT=8081`; open that port on the firewall)

**Optional — standalone Explorer folder** (only if you cannot use the main compose): see `blockchain-explorer/README.md`; `FABRIC_NETWORK_NAME` there must match `docker network ls` for your Fabric stack.

### Check if the Fabric network is already running (server)

SSH in, go to the repo root, then inspect Docker (uses the same compose file and `.env` as `network.sh`):

```bash
cd ~/did-fabric-service   # or your DEPLOY_PATH

docker compose -f compose/docker-compose.yaml --env-file .env ps
```

You want core services **Up** (names depend on compose; typical set):

- `ca_didOrg`, `ca_orderer`
- `couchdb0`
- `orderer.example.com`
- `peer0.didOrg.example.com`

Quick filter:

```bash
docker ps --format "table {{.Names}}\t{{.Status}}" | grep -E "ca_didOrg|ca_orderer|orderer|peer0|couchdb"
```

- If those containers are missing or **Exited**, the stack is not running — start with `./network.sh up -g couchdb` (and `./network.sh createChannel` / `deployCC` if never done).
- If they are **Up**, the network containers are running. Channel + chaincode are separate: if APIs fail with ledger errors, you may still need `createChannel` / `deployCC` once.

### `network.sh` commands (server) — synced with script

Script path: `./network.sh` from repo root. It reads **`.env`** unless you override:

```bash
NETWORK_ENV_FILE=/path/to/.env ./network.sh <command>
```

| Command | Purpose |
|--------|---------|
| `./network.sh up -g couchdb` | Start CAs, enroll identities, start CouchDB + orderer + peer |
| `./network.sh up -g couchdb createChannel` | Same as `up`, then run `createChannel` in one go |
| `./network.sh createChannel` | Create/join channel (uses `scripts/createChannel.sh`) |
| `./network.sh deployCC -c <channel> -ccn <name> -ccp <path> -ccl go [-ccv <ver>] [-ccs <seq>]` | Package, install, approve, commit chaincode |
| `./network.sh down` | `docker compose down` (stops containers) |
| `./network.sh clean` | `compose down -v` + removes channel artifacts + generated org crypto (**destructive**) |
| `./network.sh restart` | `down` then `up -g couchdb` (does **not** recreate channel/chaincode) |

Requirements on `PATH` when using `network.sh`: `docker`, `peer`, `configtxgen`, `osnadmin`, `fabric-ca-client`, `jq` (see `./network.sh -h`).

### All production commands in order (server, copy-paste)

Run from a fresh shell on the server after SSH login. Adjust paths/user/repo URL if needed.

```bash
# --- 0) One-time: packages + Docker + Go (Go required for deployCC when SKIP_GO_VENDOR=true) ---
sudo apt update && sudo apt upgrade -y
sudo apt install -y git curl jq ca-certificates gnupg lsb-release golang-go
if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sudo sh
fi
sudo usermod -aG docker "$USER"
newgrp docker   # or log out and back in
go version
docker --version
docker compose version

# --- 1) Repo + production env ---
cd ~
git clone https://github.com/Swati-Technologies/did-fabric-service.git did-fabric-service
cd did-fabric-service
# If clone already exists: cd ~/did-fabric-service && git pull origin main
cp .env.example .env
nano .env   # SERVER_IP, DEPLOY_PATH, passwords, BLOCKCHAIN_API_KEY, FABRIC_* paths

# --- 2) One-time: Fabric peer/orderer/CA CLI binaries + pull Docker images ---
chmod +x network.sh setup-server.sh
bash setup-server.sh
source ~/.bashrc

# --- 3) Every new SSH session: put Fabric CLIs on PATH ---
export PATH="$HOME/fabric-bin:$PATH"
which peer fabric-ca-client

# --- 4) Bring up Fabric network, channel, deploy chaincode ---
cd ~/did-fabric-service
./network.sh up -g couchdb
./network.sh createChannel
./network.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 1

# --- 5) Build and run the Go REST API container (did-sdk-apis → service name: blockchain-api) ---
docker compose -f compose/docker-compose.yaml --env-file .env up -d --build blockchain-api
docker ps --filter name=blockchain-api
docker logs -f blockchain-api
```

### On your Mac (one-time SSH setup)

```bash
# A) Test SSH
ssh did-fabric@36.50.13.13

# B) Optional: key-based login (recommended)
ssh-keygen -t ed25519 -C "did-fabric-deploy"
ssh-copy-id did-fabric@36.50.13.13

# C) Verify
ssh did-fabric@36.50.13.13
```

### On the server — base OS, Docker, Go

Go must be on `PATH` when you run `./network.sh deployCC` with Go chaincode (especially if `SKIP_GO_VENDOR=true` in `.env`).

```bash
ssh did-fabric@36.50.13.13

sudo apt update && sudo apt upgrade -y
sudo apt install -y git curl jq ca-certificates gnupg lsb-release golang-go

if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sudo sh
fi
sudo usermod -aG docker "$USER"
# Log out and back in, or run: newgrp docker

docker --version
docker compose version
go version
```

### On the server — clone repo and configure `.env`

```bash
cd ~
git clone https://github.com/Swati-Technologies/did-fabric-service.git did-fabric-service
cd did-fabric-service

cp .env.example .env
nano .env   # or vim
```

Set at least:

- `SERVER_IP` — public IP of this server (e.g. `36.50.13.13`)
- `SERVER_USER` — deploy user (e.g. `did-fabric`)
- `DEPLOY_PATH` — absolute path to this clone (e.g. `/home/did-fabric/did-fabric-service`)
- `DOCKER_SOCK_PATH=/var/run/docker.sock`
- `BLOCKCHAIN_API_KEY` — strong secret (not committed)
- All `CHANGE_ME` / CA / CouchDB / identity passwords — production values

Ensure `FABRIC_*` paths under `DEPLOY_PATH` match where crypto will live after enrollment (see `.env.example` comments).

If the directory already exists:

```bash
cd ~/did-fabric-service
git pull origin main
```

### On the server — Fabric CLI binaries and images (one-time)

```bash
cd ~/did-fabric-service
chmod +x network.sh setup-server.sh
bash setup-server.sh
source ~/.bashrc   # pick up PATH for peer/fabric-ca-client if script added it
which peer fabric-ca-client
```

### On the server — network, channel, chaincode, then API

All from the repo root, using **`.env`** (not `.env.local`):

```bash
cd ~/did-fabric-service

export PATH="$HOME/fabric-bin:$PATH"

./network.sh up -g couchdb
./network.sh createChannel
./network.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 1

docker compose -f compose/docker-compose.yaml --env-file .env up -d --build blockchain-api
docker ps
docker logs -f blockchain-api
```

Smoke test (from server or your Mac; replace IP and API key):

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://36.50.13.13:8080/health
curl -s -H "X-API-Key: YOUR_BLOCKCHAIN_API_KEY" http://36.50.13.13:8080/api/users/GetUser/did:example:user-1001
```

### If `deployCC` fails with `go: executable file not found`

Install Go and retry `deployCC`:

```bash
sudo apt install -y golang-go
go version
cd ~/did-fabric-service
export PATH="$HOME/fabric-bin:$PATH"
./network.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 1
```

On a **fresh** channel use `-ccs 1`. For upgrades, bump `-ccs` (and usually `-ccv`) per Fabric lifecycle.

### Updates after code push (no full reset)

```bash
cd ~/did-fabric-service
git pull origin main
docker compose -f compose/docker-compose.yaml --env-file .env up -d --build blockchain-api
```

---

## REST API — Postman (production/local)

Use Postman for API testing (recommended).

**Base URL:** `http://<SERVER_IP>:<API_PORT>`  
Local example: `http://localhost:8080`  
Server example: `http://36.50.13.13:8080`

**Health check** (no API key): `GET /health`

For all `/api/users/*` and `/api/events/*` routes, set these Postman headers:

| Header | Value |
|--------|--------|
| `X-API-Key` | value from `BLOCKCHAIN_API_KEY` in `.env`, or `BLOCKCHAIN_DID_API_KEY` in `.env.local` |
| `Content-Type` | `application/json` (for `POST` / `PUT`) |

---

### 1) Register user — `POST /api/users/RegisterUser`

**URL:** `http://<SERVER_IP>:<API_PORT>/api/users/RegisterUser`

**Body (raw JSON):**

```json
{
  "id": "user-1001",
  "did": "did:example:user-1001",
  "userNameFirstName": "Danish",
  "userNameLastName": "Mughal",
  "email": "danish@example.com",
  "phoneNumber": "+923001234567",
  "nationalId": "12345-6789012-3",
  "walletPublicKey": "pk_test_abc_123"
}
```

---

### 2) Get user by DID — `GET /api/users/GetUser/:did`

**URL:** `http://<SERVER_IP>:<API_PORT>/api/users/GetUser/did:example:user-1001`

No body.

---

### 3) Update user by DID — `PUT /api/users/UpdateUser/:did?version=<n>`

**URL:** `http://<SERVER_IP>:<API_PORT>/api/users/UpdateUser/did:example:user-1001?version=0`

- `version` is required.
- Use `0` to skip version conflict check, or pass the latest returned `version`.

**Body (raw JSON)** — include one or more patch sections:

```json
{
  "basicInfo": {
    "middleName": "Ahmad",
    "gender": "Male"
  },
  "contactInfo": {
    "websites": ["https://example.com"]
  },
  "passport": {
    "passportNumber": "AB1234567",
    "type": "Ordinary",
    "nationality": "Pakistani",
    "issuingCountry": "Pakistan",
    "issuingDate": "2025-01-01",
    "expiryDate": "2030-01-01",
    "valid": true
  }
}
```

Supported patch keys:
`basicInfo`, `residenceInfo`, `contactInfo`, `educations`, `experiences`, `certifications`, `memberships`, `passport`, `visas`, `foreignVisits`.

---

### 4) Delete user by DID — `DELETE /api/users/DeleteUser/:did`

**URL:** `http://<SERVER_IP>:<API_PORT>/api/users/DeleteUser/did:example:user-1001`

No body.

---

### 5) Wait for transaction event — `GET /api/events/WaitTxEvent/:txId`

After a write call returns `txId`, poll this endpoint once:

**URL:**  
`http://<SERVER_IP>:<API_PORT>/api/events/WaitTxEvent/<txId>?eventName=RegisterUser&timeoutSec=30`

No body.

---

## Release checklist: merge, push, redeploy chaincode

Use this when you ship **chaincode changes** (and usually **API changes** in the same repo) so production stays in sync.

1. **Finish on a branch**, review, then **merge into `main`** (via PR or local merge).
2. **Push `main`** to GitHub (`git push origin main`). That triggers CI to update the server clone and rebuild **`blockchain-api`** if your workflow is enabled—**but CI does not upgrade chaincode** (see below).
3. **On the server**, ensure the repo matches `main` (CI often does `git reset --hard origin/main`; otherwise `git pull` from the deploy path).
4. **Redeploy chaincode** so peers run the new package. From the repo root on the server, bump **sequence** (`-ccs`) to the **next** integer after the last committed definition (e.g. was `1` → use `-ccs 2`):

   ```bash
   cd ~/did-fabric-service   # or your DEPLOY_PATH
   export PATH="$PATH:/path/to/fabric-samples/bin"   # peer CLI on PATH; match your setup
   ./network.sh deployCC -c didchannel -ccn didcc -ccp ./chaincode/chaincode-go -ccl go -ccs 2
   ```

   Adjust channel name (`-c`), chaincode name (`-ccn`), and path if yours differ. If `deployCC` errors on sequence, the peer message will say what the next allowed sequence is—use that value.

5. **Smoke-test** a write (e.g. `RegisterUser`) and optional `WaitTxEvent` with the new payload shapes. You usually **do not** need to restart `blockchain-api` only because chaincode changed; restart if you changed env or see stale connection issues.

**Summary:** `main` + push updates **app** code; **`./network.sh deployCC ...`** is required separately whenever the **chaincode** binary or definition changes.

---

## CI/CD — auto-deploy on push to `main`

Workflow file: [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml).

On every **push** to `main`, GitHub Actions runs **chaincode tests**, **API build**, then SSHs into your server, **`git reset --hard origin/main`**, and **`docker compose ... up -d --build blockchain-api`**.

Pull requests to `main` only run tests (no deploy). You can also run deploy manually: **Actions → Test & Deploy → Run workflow**.

### GitHub repository secrets

In the repo on GitHub: **Settings → Secrets and variables → Actions → New repository secret**.

| Secret | Required | Description |
|--------|----------|-------------|
| `SERVER_IP` | Yes | Server host, e.g. `36.50.13.13` |
| `SERVER_USER` | Yes | SSH user, e.g. `did-fabric` |
| `SERVER_SSH_KEY` | Yes | **Private** SSH key (full PEM, including `BEGIN` / `END` lines) |
| `SERVER_SSH_PORT` | No | SSH port; defaults to **22** if omitted |
| `DEPLOY_PATH` | No | Absolute path to the clone on the server; defaults to **`$HOME/did-fabric-service`** |

### One-time: SSH key for GitHub → server

On your laptop:

```bash
ssh-keygen -t ed25519 -C "github-actions-deploy" -f ./gha-deploy-key -N ""
```

On the **server** (as the deploy user):

```bash
mkdir -p ~/.ssh
chmod 700 ~/.ssh
echo 'PASTE_CONTENT_OF_gha-deploy-key.pub_HERE' >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
```

In GitHub, create secret **`SERVER_SSH_KEY`** with the **private** file contents (`gha-deploy-key`), not the `.pub` file.

### One-time: server must be able to `git pull`

The workflow runs `git fetch` / `git reset --hard origin/main` on the server.

- **Public repo:** usually works as-is with the default `origin` remote.
- **Private repo:** add a read-only **Deploy key** (GitHub repo → Settings → Deploy keys) and on the server configure `~/.ssh` for `github.com`, or use HTTPS with a credential / PAT.

### One-time: Docker without password

The deploy user must run Docker non-interactively:

```bash
sudo usermod -aG docker "$USER"
# then log out and back in
```

### Test server run

SSH into server:

```bash
ssh -i ./gha-did-deploy did-fabric@36.50.13.13
```

Check containers from compose:

```bash
cd ~/did-fabric-service
docker compose -f compose/docker-compose.yaml --env-file .env ps
```

Check key services quickly:

```bash
docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" | grep -E "blockchain-api|peer0|orderer|couchdb"
```

Check API logs:

```bash
docker logs --tail 100 blockchain-api
docker logs -f blockchain-api
```

Check API response from server:

```bash
curl -i http://localhost:8080/health
curl -i http://localhost:8080/
```

Confirm latest deployed commit:

```bash
cd ~/did-fabric-service
git rev-parse --short HEAD
git log -1 --oneline
```

### What deploy does **not** do

It does **not** recreate the Fabric network, channel, or chaincode. It only updates **application code** and rebuilds **`blockchain-api`**. For chaincode or network changes, run `./network.sh` steps on the server manually (or extend the workflow).

Step-by-step for a normal release (**merge → push → redeploy chaincode**) is in **[Release checklist: merge, push, redeploy chaincode](#release-checklist-merge-push-redeploy-chaincode)** above.

---

## Enterprise consortium (optional paid tier)

For businesses that run their **own peer + CA + API** on their server but share **your orderer** and a **2-org channel** (automatic marketplace sync, no Sync Gateway):

- **Platform operator guide:** [`enterprise/README.md`](enterprise/README.md)
- **Business handoff package:** [`../1mb-node/`](../1mb-node/) (give this to the tenant — not `1mb-production`)

```bash
./network.sh enterprise setup-demo      # local end-to-end test
./network.sh enterprise createChannel   # after tenant enrolled OneMbMSP
./network.sh enterprise deployChaincode
./network.sh enterprise package-handoff # zip for delivery
```

---

## Configuration reference

| Purpose | Local file | Notes |
|--------|------------|--------|
| Network + compose + API env | `.env.local` | Used with `testnetwork.sh` and `docker compose --env-file .env.local` |
| Server deployment | `.env` | Production values; keep out of git if it holds secrets |

Fabric connection settings for the Go API (`FABRIC_DID_*`, `BLOCKCHAIN_DID_API_*`, `DID_API_PORT` and legacy fallbacks) are documented in those files.
