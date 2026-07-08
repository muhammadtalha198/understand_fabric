# Consortium Master Guide — From Zero to Building a New Business Node

**Audience:** Developers new to Hyperledger Fabric, shell scripts, Go chaincode, and SDKs — especially if your background is public blockchains (Ethereum, etc.).

**What this guide covers:** How we built the **1MB consortium node** (`1mb-node/`) on top of the **DID platform** (`did-production/`), every important file, why it exists, and **exact steps to onboard another business** (e.g. "Acme Corp") by yourself.

**Companion docs:**
- Platform operator: [`README.md`](README.md)
- Business operator: [`../../1mb-node/README.md`](../../1mb-node/README.md)

---

## Part 0 — Mental model: public blockchain vs Hyperledger Fabric

| Public blockchain (e.g. Ethereum) | Hyperledger Fabric (what you use) |
|-----------------------------------|-----------------------------------|
| One global ledger everyone shares | **Channels** = separate ledgers on same network |
| Smart contract on-chain | **Chaincode** = program on peers |
| Wallet / private key | **MSP + certificates** issued by Fabric CA |
| Miners / validators | **Orderer** orders transactions into blocks |
| Full nodes store everything | **Peers** store channels they joined |
| `msg.sender` | **Client identity** (X.509 cert → MSP ID) |
| Events from contract | **Chaincode events** (`SetEvent`) |

**Fabric is permissioned:** only enrolled identities with valid certs can submit transactions. That is why you have CAs, MSPs, and endorsement policies.

---

## Part 1 — The big picture (one paragraph)

You operate **did-production** — the main platform. Most businesses use your peer and `didchannel`. For **enterprise** customers who want their **own server**, you give them **1mb-node**: they run their **CA + peer + CouchDB + API**, but connect to **your orderer** and join a **shared consortium channel** (`business-1mb-channel`) where **both** your org (`DidMSP`) and their org (`OneMbMSP`) are members. When they write data, the block is ordered by you and **copied to both peers automatically** — no bridge, no dual sync.

---

## Part 2 — Architecture diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  DID PLATFORM (did-production) — YOU OPERATE                                 │
│                                                                              │
│  didorderer.example.com:7050  ← ORDERER (shared — all enterprise tenants)   │
│  peer0.didorg (DidMSP) + couchdb0                                           │
│  did-sdk-apis :8080                                                          │
│                                                                              │
│  Channels:                                                                   │
│    • didchannel          → 98% of users/businesses                           │
│    • business-1mb-channel → DidMSP + OneMbMSP only                          │
└───────────────────────────────┬─────────────────────────────────────────────┘
                                │
                    TLS :7050 (submit blocks)
                    gossip :7051 (peer discovery)
                                │
┌───────────────────────────────▼─────────────────────────────────────────────┐
│  1MB NODE (1mb-node) — THEY OPERATE ON THEIR SERVER                          │
│                                                                              │
│  ca_1mborg (OneMbMSP CA)                                                     │
│  peer0.1mborg + onemb-couchdb                                                │
│  1mb-sdk-apis :9080                                                          │
│  NO orderer                                                                  │
└─────────────────────────────────────────────────────────────────────────────┘
```

**Data flow when 1MB creates a business profile:**

1. Their admin UI calls **their** API (`1mb-sdk-apis`)
2. API uses **appUser** cert → submits tx to **their peer**
3. Your peer **endorses** (policy: `AND(DidMSP.peer, OneMbMSP.peer)`)
4. **Your orderer** commits the block
5. Block replicates to **both** CouchDBs
6. Your marketplace API reads from **your** peer on the same channel

---

## Part 3 — Repository map (what lives where)

| Folder | Who runs it | Purpose |
|--------|-------------|---------|
| `did-production/` | You (platform) | Main network, orderer, `didchannel`, user DIDs, standard businesses |
| `did-production/enterprise/` | You (platform) | Scripts to create consortium channels and deploy multi-org chaincode |
| `1mb-node/` | Business (1MB) | Handoff package: their peer stack only |
| `1mb-node/chaincode-go/` | Both | Smart contract (business profiles) |
| `1mb-node/1mb-sdk-apis/` | Business | REST API their admin uses |
| `1mb-node/fabricsdk-final/` | Business (build time) | Go library to talk to Fabric from API |

**Important:** `1mb-node` is **not** a copy of all of `did-production`. It is a **slim slice**: peer side only + business chaincode + business API.

---

## Part 4 — Fabric concepts you must know

### 4.1 Organization (MSP)

- **MSP** = Membership Service Provider = "this org's identity root"
- **DidMSP** = your platform org
- **OneMbMSP** = 1MB's org
- Each MSP has its own **Fabric CA** that issues certificates

### 4.2 Certificate Authority (CA)

- Issues X.509 certificates for peers, admins, and API users
- **ca_didorg** on platform; **ca_1mborg** on 1MB server
- `registerEnroll.sh` registers identities and downloads certs into `organizations/`

### 4.3 Peer

- Stores blockchain blocks + runs chaincode
- Validates and **endorses** transactions
- Each peer has its own **CouchDB** for current world state (key-value)

### 4.4 Orderer

- Does **not** run chaincode
- Collects endorsed transactions, orders them into **blocks**
- **You keep the orderer** for consortium model

### 4.5 Channel

- A separate ledger
- Only orgs that **joined** the channel have a copy
- `didchannel` vs `business-1mb-channel` are two different ledgers on same orderer

### 4.6 Chaincode

- Go program (smart contract) installed on peers
- **Install** = copy package to peer
- **Approve + commit** = define which version runs on channel
- Your business logic: `CreateBusinessProfile`, `GetBusinessProfile`, etc.

### 4.7 Endorsement policy

- Rule for which orgs must sign a transaction before it is valid
- Enterprise: `AND('DidMSP.peer','OneMbMSP.peer')` — both must agree

### 4.8 userDID without user chaincode on 1MB

- Business profile stores `userDID` as a **string**
- User registration lives on **your** `didchannel` + `didcc`
- 1MB never runs user-profile chaincode — they only **reference** platform DIDs

---

## Part 5 — Every folder and file in `1mb-node/` (business package)

### Root

| File | Why it exists |
|------|----------------|
| `README.md` | Operator guide for 1MB team |
| `.env.example` | Template for secrets, ports, orderer address, channel name |
| `network.sh` | Simple commands: `up-ca`, `enroll`, `up`, `join`, `deploy-cc` |

### `compose/docker-compose.yaml`

Defines Docker services:

| Service | Role |
|---------|------|
| `ca_1mborg` | Fabric CA for OneMbMSP |
| `onemb-couchdb` | World state DB for their peer |
| `onemb-peer0` | Their Fabric peer (connects to remote orderer via network) |
| `onmb-blockchain-api` | Go REST API container |

**Not in compose:** orderer (uses yours).

Key peer env vars:
- `CORE_PEER_LOCALMSPID=OneMbMSP`
- `CORE_PEER_GOSSIP_BOOTSTRAP` → your platform peer (for discovery)
- CouchDB connection for state database

### `config/core.yaml`

Peer configuration (logging, gossip, etc.). Copied from platform pattern.

### `organizations/`

**Generated at runtime** by `registerEnroll.sh` — never commit secrets to git.

| Path | Contents |
|------|----------|
| `fabric-ca/oneMbOrg/` | CA server config |
| `peerOrganizations/1mborg.example.com/peers/peer0.../msp` | Peer identity |
| `.../users/Admin@...` | Admin cert (for `peer channel join`, chaincode approve) |
| `.../users/appUser/...` | API app identity (submits business txs) |

### `connection/` (from platform)

| File | Purpose |
|------|---------|
| `orderer-tls-ca.pem` | Trust your orderer's TLS certificate |
| `orderer.env` | `PLATFORM_ORDERER_ADDRESS`, channel name, gossip peer |
| `README.md` | Explains placeholders |

Created by platform script `createEnterpriseChannel.sh`.

### `channel-artifacts/`

| File | Purpose |
|------|---------|
| `business-1mb-channel.block` | Genesis block for joining the channel |

### `scripts/`

#### `registerEnroll.sh`

1. Pulls CA root cert from `ca_1mborg` container
2. Enrolls CA admin
3. Registers + enrolls: `peer0`, `appUser`, `1mborgadmin`
4. Writes all keys/certs under `organizations/`

**No orderer enrollment** — consortium model.

#### `join-channel.sh`

1. Sets peer CLI env (`envVar.sh`)
2. Runs `peer channel join -b channel-artifacts/....block`
3. Peer downloads channel ledger from orderer

#### `deploy-chaincode.sh`

1. Packages Go chaincode (`packageCC.sh` from platform)
2. `peer lifecycle chaincode install` on their peer
3. `peer lifecycle chaincode approveformyorg` with `AND` policy
4. Platform runs final **commit** (both orgs) via `deployEnterpriseChaincode.sh`

#### `envVar.sh`

Tells `peer` CLI:
- Which MSP (`OneMbMSP`)
- Which admin cert folder
- `localhost:8051` (host port mapped to peer)

#### `utils.sh`

Colored log helpers (`infoln`, `fatalln`) — copied from platform scripts.

### `chaincode-go/` (smart contract)

| File | Purpose |
|------|---------|
| `main.go` | Starts `BusinessProfileContract` as chaincode process |
| `go.mod` | Go module definition |
| `business-profile/business-profile.go` | Contract entry: function names Fabric calls |
| `business-profile/business_models.go` | Structs: `BusinessProfile`, `BusinessIdentity`, etc. |
| `business-profile/business_helper.go` | Create/update/delete/get logic |
| `business-profile/business_scndhelper.go` | Validation, trim, marshal helpers |
| `business-profile/universal_helper.go` | Ledger keys, events, composite keys |
| `business-profile/consortium_auth.go` | **Allows DidMSP and OneMbMSP to write** |
| `business-profile/business_profile_test.go` | Unit tests |

**Composite key pattern:** `BusinessProfile + userDID + businessID` = unique row in world state.

**Events:** After create/update, chaincode emits `CreateBusinessProfile` etc. API listens for UI updates.

### `1mb-sdk-apis/` (REST API)

| Folder/File | Purpose |
|-------------|---------|
| `main.go` | Connects to Fabric business chaincode only; starts HTTP server |
| `config/config.go` | Reads env: MSP, channel, peer address, API key, cert paths |
| `connect-sdk/connect_sdk.go` | Wraps `fabricsdk` — submit and evaluate transactions |
| `businessprofile/handlers/` | HTTP handlers (Gin): parse request → call service |
| `businessprofile/services/` | Validation before Fabric |
| `businessprofile/fabric/businessSdk.go` | Calls chaincode functions by name |
| `businessprofile/models/` | JSON structs matching chaincode |
| `events/hub.go` + `listener.go` | SSE / wait for chaincode events after tx |
| `middleware/api_key.go` | `X-API-Key` header check |
| `routes/routes.go` | URL routing — **business routes only** |
| `Dockerfile` | Builds static Go binary for container |
| `userprofile/` | **Leftover** from copy — only `Health` + `WaitTxEvent` used; no user chaincode |

**Request path example:**

```
POST /api/businessprofiles/CreateBusinessProfile
  → business_handler.go
  → business_services.go (validate)
  → businessSdk.go → Submit("CreateBusinessProfile", json)
  → Fabric peer → chaincode → ledger + event
```

### `fabricsdk-final/`

Go wrapper around Hyperledger Fabric Gateway:
- Loads TLS cert + user cert + private key
- Connects to peer gRPC
- `Submit()` = write transaction
- `Evaluate()` = read without writing
- `Events()` = subscribe to chaincode events

---

## Part 6 — Every file in `did-production/enterprise/` (platform side)

| File | Purpose |
|------|---------|
| `README.md` | Operator onboarding, firewall, troubleshooting |
| `CONSORTIUM_MASTER_GUIDE.md` | This document |
| `.env.enterprise.example` | Tenant name, channel, chaincode, paths, endorsement policy |
| `configtx/configtx.yaml` | Defines `Business1MbChannel` profile: DidMSP + OneMbMSP |
| `scripts/createEnterpriseChannel.sh` | Generate block, create channel on orderer, join platform peer, copy handoff files to `1mb-node/` |
| `scripts/deployEnterpriseChaincode.sh` | Install/approve/commit on **both** orgs |
| `scripts/enterpriseEnvVar.sh` | `setGlobals 1` = DidMSP, `setGlobals 2` = OneMbMSP |
| `scripts/setup-local-demo.sh` | One command: platform + 1mb-node + channel + chaincode |
| `scripts/packageHandoff.sh` | Zip `1mb-node` for delivery to business |

### What `configtx.yaml` does

`configtxgen` reads this file to produce:
- Channel configuration: which orgs are members
- Anchor peers (for gossip)
- Policies

Profile `Business1MbChannel` lists:
- `DidMSP` → `../../organizations/peerOrganizations/didorg.example.com/msp`
- `OneMbMSP` → `../../../1mb-node/organizations/peerOrganizations/1mborg.example.com/msp`

**1MB MSP folder must exist before** you run `createEnterpriseChannel` (they enroll first, or you enroll locally for demo).

### Changes elsewhere in `did-production`

| Location | Change |
|----------|--------|
| `chaincode-go/business-profile/consortium_auth.go` | Multi-MSP write access |
| `chaincode-go/business-profile/business_helper.go` | Uses `verifyConsortiumWriter` |
| `did-sdk-apis/config/enterprise.go` | Maps `businessID` → enterprise channel |
| `.env.example` | `FABRIC_ENTERPRISE_CHANNEL_MAP` |
| `network.sh` | `enterprise createChannel`, `deployChaincode`, `setup-demo`, `package-handoff` |

---

## Part 7 — Shell scripts primer (for beginners)

```bash
#!/usr/bin/env bash    # run with bash
set -euo pipefail      # exit on error, undefined vars, pipe failures

source .env            # load variables into shell
export VAR=value       # pass to child processes (peer CLI)

./scripts/foo.sh       # run script
NETWORK_ENV_FILE=.env.local ./network.sh up   # override which env file
```

**Common Fabric CLI commands used:**

```bash
peer channel join -b ./channel-artifacts/mychannel.block
peer lifecycle chaincode install mycc.tar.gz
peer lifecycle chaincode approveformyorg --channelID ... --name ... --version ... --sequence ...
peer lifecycle chaincode commit ...
```

Scripts set `CORE_PEER_*` variables so `peer` knows **which identity and peer** to use.

---

## Part 8 — Complete workflow: onboard 1MB (first time)

### Phase A — Platform already running

```bash
cd did-production
./network.sh up -g couchdb createChannel
./network.sh deployChaincodes
```

This creates `didchannel`, `didcc`, `businesscc` for normal businesses.

### Phase B — 1MB prepares their server

```bash
cd 1mb-node
cp .env.example .env
# edit passwords + PLATFORM_ORDERER_ADDRESS

./network.sh up-ca
./network.sh enroll
./network.sh up
```

### Phase C — You create consortium channel

```bash
cd did-production
cp enterprise/.env.enterprise.example enterprise/.env.enterprise
./network.sh enterprise createChannel
```

Outputs to `1mb-node/channel-artifacts/` and `1mb-node/connection/`.

### Phase D — 1MB joins

```bash
cd 1mb-node
./network.sh join
./network.sh deploy-cc
```

### Phase E — You commit chaincode for both orgs

```bash
cd did-production
./network.sh enterprise deployChaincode
```

### Phase F — Test

- 1MB API: `POST http://their-server:9080/api/businessprofiles/CreateBusinessProfile`
- Platform peer should have same data on `business-1mb-channel`
- Marketplace uses `FABRIC_ENTERPRISE_CHANNEL_MAP=biz-1mb-001:business-1mb-channel`

### Local all-in-one demo

```bash
cd did-production
cp enterprise/.env.enterprise.example enterprise/.env.enterprise
./network.sh enterprise setup-demo
```

---

## Part 9 — Build a NEW consortium for "Acme Corp" (copy-paste checklist)

Use this when onboarding business #2.

### Step 1 — Copy handoff template

```bash
cp -R 1mb-node acme-node
```

### Step 2 — Rename identities in `acme-node`

| Was (1MB) | Becomes (Acme) |
|-----------|----------------|
| `OneMbMSP` | `AcmeMSP` |
| `1mborg.example.com` | `acmeorg.example.com` |
| `ca_1mborg` | `ca_acmeorg` |
| `onemb-*` containers | `acme-*` |
| `business-1mb-channel` | `business-acme-channel` |
| `biz-1mb-001` | `biz-acme-001` |
| `entbusinesscc` | can stay or `entbusinesscc-acme` |

Files to edit:
- `acme-node/.env.example`
- `acme-node/compose/docker-compose.yaml`
- `acme-node/organizations/fabric-ca/oneMbOrg/` → rename folder
- `acme-node/scripts/registerEnroll.sh` (CA name, domain)
- `acme-node/chaincode-go/business-profile/consortium_auth.go` → add `AcmeMSP` to map
- `acme-node/1mb-sdk-apis/config/config.go`

### Step 3 — Add Acme org to platform configtx

Copy `enterprise/configtx/configtx.yaml` → add `acmeOrg` anchor definition.

New profile:

```yaml
BusinessAcmeChannel:
  Application:
    Organizations:
      - *didOrg
      - *acmeOrg
```

### Step 4 — Platform enterprise env

Copy `enterprise/.env.enterprise` → `enterprise/.env.acme.enterprise`:

```bash
ENTERPRISE_TENANT_MSP=AcmeMSP
ENTERPRISE_CHANNEL_NAME=business-acme-channel
ENTERPRISE_BUSINESS_ID=biz-acme-001
ONE_MB_NODE_HOME=../acme-node   # rename var to ACME_NODE_HOME in script or override
```

### Step 5 — Run same script flow

1. Acme: `up-ca` → `enroll` → `up`
2. Platform: `createEnterpriseChannel` (point to Acme profile + MSP path)
3. Acme: `join` → `deploy-cc`
4. Platform: `deployEnterpriseChaincode`
5. Platform `.env`: add `biz-acme-001:business-acme-channel` to `FABRIC_ENTERPRISE_CHANNEL_MAP`

### Step 6 — Package handoff

```bash
./network.sh enterprise package-handoff
# send acme-node zip to Acme
```

---

## Part 10 — Go chaincode quick tour

```go
// Fabric calls this when client submits "CreateBusinessProfile"
func (c *BusinessProfileContract) CreateBusinessProfile(ctx, businessProfileJSON string) error {
    verifyConsortiumWriter(ctx)   // who is allowed?
    // parse JSON → validate → PutState(key, bytes) → SetEvent(...)
}
```

- `PutState` = write to world state (CouchDB on peer)
- `GetState` = read
- `GetStub().SetEvent` = emit event API can listen to
- `ctx.GetClientIdentity().GetMSPID()` = which org submitted (DidMSP vs OneMbMSP)

---

## Part 11 — Troubleshooting

| Symptom | Likely cause |
|---------|----------------|
| `configtxgen` fails MSP dir | Business `registerEnroll.sh` not run yet |
| `peer channel join` fails | Wrong block file, orderer unreachable, firewall |
| Endorsement policy failure | Other org peer down or chaincode not committed on both |
| API cannot connect | Wrong cert paths, peer not up, wrong `FABRIC_ONEMB_*` env |
| Data not on marketplace | Platform peer not joined enterprise channel; wrong `FABRIC_ENTERPRISE_CHANNEL_MAP` |

---

## Part 12 — What to learn next (ordered)

1. Run `./network.sh enterprise setup-demo` and watch Docker containers
2. Open CouchDB UI (`:5984`) on both sides — same keys after a write
3. Trace one API call through logs: API → peer → chaincode container
4. Read `business_helper.go` `CreateBusinessProfile` line by line
5. Change one validation rule → bump chaincode sequence → redeploy
6. Practice Acme copy with only renames (Part 9)

---

## Glossary

| Term | Meaning |
|------|---------|
| MSP | Organization identity |
| CA | Certificate Authority |
| Peer | Node that holds ledger + runs chaincode |
| Orderer | Node that creates blocks |
| Channel | Separate ledger |
| Chaincode | Smart contract |
| World state | Current key-values (CouchDB) |
| Endorse | Peer simulates tx and signs proposal |
| Commit | Orderer puts tx in block; peers update ledger |
| Consortium | Multiple orgs, shared channel, coordinated policies |

---

## Part 13 — The complete story (how everything works)

Read this as one continuous narrative from platform launch to a buyer purchase.

### Chapter 1 — The platform opens its doors

You deploy **did-production** on your cloud server. Docker starts:

- **ca_didorg** — your Fabric CA. This is the root of trust for the main platform. It will issue certificates for your peer, your API user, and your admins.
- **couchdb0** — database paired with your peer. It holds the *current* values of everything on the ledger (not full block history — that lives in peer block storage).
- **didorderer** — the ordering service. Every transaction on every channel you operate will eventually pass through here. Think of it as the single clock that stamps blocks in order.
- **peer0.didorg** — your blockchain node. It belongs to organization **DidMSP**.
- **blockchain-api** — your Go REST server (`did-sdk-apis`). Your web app and mobile app talk to this. It uses a certificate called **appUser** to submit transactions to Fabric on behalf of your backend.

You run scripts that create **didchannel** and deploy two chaincodes:

- **didcc** — user profiles and DIDs. When someone registers, their identity is created here.
- **businesscc** — business profiles for normal sellers who do *not* want their own server.

At this point the world is simple: **one org, one channel, one API.** Ninety-eight out of a hundred businesses will stay in this world forever.

---

### Chapter 2 — A normal business joins (no consortium)

Sarah registers on your marketplace. Your app calls `POST /api/users/RegisterUser`. The API submits to **didcc** on **didchannel**. A DID is born: `did:platform:sarah-abc`.

Sarah creates her bakery business profile. Your app calls `CreateBusinessProfile` on **businesscc**. The record is stored with keys `userDID + businessID`. Only **DidMSP** can write — your chaincode checks the caller's MSP.

Sarah adds products (future chaincode). Buyers search your marketplace. Your API reads from **your peer** on **didchannel**. Sarah never runs Docker. She never sees Fabric. This is the default product.

---

### Chapter 3 — One Main Boulevard wants "their own blockchain"

**One Main Boulevard (1MB)** is large. They pay for the **enterprise tier**. They want:

- Their own server in their datacenter
- Their own admin panel
- Their own certificates and identity control
- Confidence that *they* hold a copy of their business data

They do **not** want a disconnected island — their listings must still appear on your marketplace.

You explain the **consortium model**:

- They run a **peer + CA + database + API** on their hardware
- They connect to **your orderer** (you still operate the shared "post office")
- You create a **private two-party channel**: `business-1mb-channel` with only **DidMSP** and **OneMbMSP**
- Both peers receive the same blocks automatically

No Sync Gateway. No two ledgers to reconcile.

You hand them the **`1mb-node`** folder — a self-contained package. It deliberately does **not** include an orderer.

---

### Chapter 4 — 1MB sets up their server (their side)

Their DevOps engineer Ali copies `1mb-node` to a Ubuntu machine.

**Day 1 — Identity foundation**

Ali runs `./network.sh up-ca`. Container **ca_1mborg** starts. This CA will issue every certificate for organization **OneMbMSP**. Only 1MB controls the CA admin password.

Ali runs `./network.sh enroll`. Script **registerEnroll.sh** talks to the CA and creates:

- **peer0** identity — for the blockchain node
- **1mborgadmin** — for administrative commands (join channel, approve chaincode)
- **appUser** — for the REST API to submit business transactions

All files land in `organizations/peerOrganizations/1mborg.example.com/`. Ali backs up this folder to encrypted storage. Losing it means losing control of their org.

**Day 2 — Node online**

Ali runs `./network.sh up`. CouchDB, peer, and API containers start. Their API listens on port **9080**. Their peer listens internally; port **8051** is exposed for gossip.

The peer is running but is **not yet on any channel**. It is an empty node waiting for an invitation.

Ali configures firewall **outbound** to your orderer at `orderer.yourplatform.com:7050` and gossip to your peer at `peer0.yourplatform.com:7051`.

---

### Chapter 5 — You wire them into the network (your side)

Your engineer runs enterprise onboarding on **did-production**.

First, 1MB's MSP folder must exist (from their enroll). Your **configtx** profile `Business1MbChannel` lists both orgs: DidMSP and OneMbMSP.

You run `./network.sh enterprise createChannel`. Behind the scenes:

1. **configtxgen** builds `business-1mb-channel.block` — a file that describes "this channel exists and these two orgs are members"
2. **orderer.sh** registers the channel with your orderer
3. Your **peer0.didorg** runs `peer channel join` — your platform is now a member of `business-1mb-channel`
4. Scripts copy the block file and orderer TLS certificate into `1mb-node/channel-artifacts/` and `connection/` for Ali to download securely

You send Ali a zip: channel block + `orderer.env` + TLS CA. No secrets from your side — only public connection material.

---

### Chapter 6 — 1MB joins the channel

Ali places files in `channel-artifacts/` and `connection/`, then runs `./network.sh join`.

His peer contacts **your orderer**, presents **OneMbMSP** credentials, and downloads the channel genesis. For the first time, his peer has a ledger.

He runs `./network.sh deploy-cc` — installs the business chaincode package on his peer and **approves** the definition with endorsement policy `AND('DidMSP.peer','OneMbMSP.peer')`.

You run `./network.sh enterprise deployChaincode` — install on your peer too, approve, and **commit** so the chaincode goes live on the channel for both orgs.

Now both peers run the same Go program (**entbusinesscc**). Both CouchDBs are ready. The consortium is alive.

---

### Chapter 7 — Story: 1MB creates a business profile

1MB's operations manager logs into **their** admin panel (a React app Ali built). The app calls **their** API at `https://api.1mb.com:9080`, not yours.

She clicks "Create business profile" and submits JSON:

```json
{
  "businessID": "biz-1mb-001",
  "userDID": "did:platform:owner-xyz",
  "businessIdentity": { "businessName": "One Main Boulevard", ... }
}
```

**Step by step inside the machine:**

1. **HTTP** hits `1mb-sdk-apis` → `business_handler.go`
2. Handler calls **business_services.go** — validates required fields
3. **businessSdk.go** marshals JSON and calls `Submit("CreateBusinessProfile", json)`
4. **fabricsdk** loads **appUser** cert + private key, opens gRPC to **peer0.1mborg** (local container)
5. Fabric asks **chaincode** (running in its own container on 1MB's server) to execute `CreateBusinessProfile`
6. Chaincode **consortium_auth.go** checks: caller MSP is `OneMbMSP`? Allowed.
7. Chaincode validates data, builds composite key, **PutState** writes to world state, **SetEvent** emits `CreateBusinessProfile`
8. Fabric needs a second signature — sends proposal to **your peer** (DidMSP) because of `AND` policy
9. Your peer simulates same chaincode, agrees, endorses
10. Endorsed transaction goes to **your orderer**
11. Orderer batches it into **Block #N** on `business-1mb-channel`
12. Block delivered to **both peers**
13. Both CouchDBs now contain `biz-1mb-001`

**Ali's admin** shows success immediately. **Your marketplace indexer** (listening to events on your peer, or polling) sees the new profile without 1MB calling your API.

The `userDID` field points to a user who registered on **didchannel** — 1MB did not create that user. They only referenced your platform's identifier, like citing someone else's passport number.

---

### Chapter 8 — Story: a buyer purchases on your marketplace

Buyer Tom (registered on **didchannel**) browses **your** marketplace website — your UI, your domain.

He finds a product listed by 1MB (data read from **your peer** on `business-1mb-channel` because you configured `FABRIC_ENTERPRISE_CHANNEL_MAP=biz-1mb-001:business-1mb-channel`).

Tom clicks Buy. **Your** backend calls **your** `did-sdk-apis`:

1. Order chaincode (future) or business flow submits transaction on `business-1mb-channel`
2. **DidMSP** peer endorses
3. Proposal goes to **OneMbMSP** peer for second endorsement — 1MB cannot be bypassed
4. Orderer commits
5. Order appears in **your** CouchDB (marketplace fulfillment) and **1MB's** CouchDB (their admin order queue)

Tom never knew two companies ran infrastructure. He used one website. Behind the scenes, two orgs co-signed one ledger entry.

---

### Chapter 9 — What each party sees day to day

**Sarah (normal business):** Only your website and your API. No Fabric knowledge.

**1MB operations team:** Their admin → their API → their peer. They manage staff certs via their CA. They see orders and profiles in their CouchDB. They can prove data integrity from their own copy of the ledger.

**Your platform team:** You operate orderer + main channel + join enterprise channels. You add new tenants by repeating enterprise scripts with a new `acme-node` package. You do not SSH into 1MB's server.

**Buyers and sellers on marketplace:** One unified experience. Enterprise inventory is indistinguishable from standard inventory in the UI.

---

### Chapter 10 — Why this design wins

If 1MB had a **fully separate blockchain** (old `1mb-production` style), every product update would be:

- Write on their chain → bridge watches → write on your chain → pray they stay in sync

With **consortium channel**, there is **one write, one block, two copies**. The "sync" is Fabric's core protocol — the same thing that makes multiple peers in one org consistent, extended to two orgs.

The tradeoff: 1MB trusts your **orderer** for ordering (not for reading their data — they have their own copy). You never hold their private keys.

---

### Chapter 11 — Adding Acme Corp later (same story, new names)

Acme wants the same tier. You copy `1mb-node` → `acme-node`, rename MSP to `AcmeMSP`, create `business-acme-channel`, run the same join/deploy dance, add `biz-acme-001:business-acme-channel` to your env map. Acme gets their zip. The story repeats. Your orderer serves multiple enterprise channels.

That is the whole system — from first deploy to enterprise sovereignty to marketplace unity.

---

*Last updated: consortium build for 1MB on did-production. For questions, start with `enterprise/setup-local-demo.sh` and follow logs in `did-production/log.txt` and `1mb-node/log.txt`.*
