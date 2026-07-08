# Enterprise Consortium — Platform Operator Guide

This folder implements the **consortium blockchain** model for paying business tenants (e.g. One Main Boulevard / 1MB).

**98% of businesses** stay on the default `didchannel` with no changes.

**Enterprise tenants** get:

- Their own **MSP** (`OneMbMSP`), **Fabric CA**, **peer**, **CouchDB**, and **API** on **their server**
- A **dedicated 2-org channel** (`business-1mb-channel`) on **your orderer**
- **Automatic ledger sync** — no Sync Gateway — because both peers are on the same channel

The handoff package they run is: [`../1mb-node/`](../1mb-node/) (not the standalone `1mb-production` satellite network).

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│ YOUR PLATFORM (did-production)                                           │
│                                                                          │
│  Orderer: didorderer.example.com:7050  ← shared by all enterprise tiers │
│  Peer:    peer0.didorg (DidMSP) + CouchDB                               │
│  API:     did-sdk-apis (marketplace + DID users)                        │
│  Channel: didchannel          ← 98% of businesses                        │
│  Channel: business-1mb-channel ← enterprise tenant 1MB only             │
└───────────────────────────────┬─────────────────────────────────────────┘
                                │ TLS :7050 (orderer)
                                │ gossip :7051 (peer ↔ peer)
                                ▼
┌─────────────────────────────────────────────────────────────────────────┐
│ 1MB SERVER (1mb-node) — they own 100% of this stack                     │
│                                                                          │
│  CA:     ca_1mborg (OneMbMSP identities)                                │
│  Peer:   peer0.1mborg + CouchDB                                         │
│  API:    1mb-sdk-apis (their admin panel backend)                       │
│  NO orderer on their side                                               │
└─────────────────────────────────────────────────────────────────────────┘
```

### Why this is not two blockchains

| Separate satellite (`1mb-production`) | Consortium (`1mb-node` + this folder) |
|-------------------------------------|----------------------------------------|
| Two orderers, two channels | **One orderer**, one enterprise channel |
| Needs Sync Gateway | **Ledger replication** to both CouchDBs |
| Fully isolated | Shared channel, separate orgs + peers |

### What 1MB owns vs what you operate

| 1MB owns (on their server) | You operate |
|---------------------------|-------------|
| Fabric CA admin keys | Orderer |
| Peer + CouchDB data | `didchannel` for everyone else |
| API + admin UI | Creating enterprise channel |
| All `OneMbMSP` identities | Your peer on enterprise channel |
| Network firewall to your orderer | Co-endorsement policy |

You **do not need SSH** to their server after onboarding.

---

## Repositories in this monorepo

| Path | Role |
|------|------|
| `did-production/` | Main platform network + API |
| `did-production/enterprise/` | Scripts to create channel, deploy chaincode, package handoff |
| `1mb-node/` | **Give this to the business** — peer + CA + API only |
| `1mb-production/` | Legacy **standalone** network (satellite). Use `1mb-node` for consortium instead. |

---

## Concepts

### 1. Organization (MSP)

- **DidMSP** — your platform org (`peer0.didorg.example.com`)
- **OneMbMSP** — enterprise tenant org (`peer0.1mborg.example.com`)

Each MSP has its own Certificate Authority. 1MB issues certs for their staff/apps without using your DID CA.

### 2. Channel

- **`didchannel`** — public marketplace + user DIDs + standard business profiles
- **`business-1mb-channel`** — only `DidMSP` + `OneMbMSP`; 1MB's products/orders/profiles for marketplace sync

Channel config is in [`configtx/configtx.yaml`](configtx/configtx.yaml) profile `Business1MbChannel`.

### 3. Orderer (yours)

All enterprise tenants connect their peer to **your** orderer. Their transactions are ordered by you, then replicated to every peer on the channel.

Configure public address in `enterprise/.env.enterprise`:

```bash
PLATFORM_ORDERER_ADDRESS=orderer.yourplatform.com:7050
PLATFORM_ORDERER_TLS_HOSTNAME=didorderer.example.com
```

### 4. Endorsement policy

Enterprise chaincode uses:

```text
AND('DidMSP.peer', 'OneMbMSP.peer')
```

Neither side can unilaterally commit a marketplace record.

### 5. Chaincode

- Same Go source: `did-production/chaincode-go/business-profile/`
- Consortium auth: `consortium_auth.go` allows `DidMSP` and `OneMbMSP`
- On enterprise channel deployed as: `entbusinesscc` (configurable)

### 6. businessID routing (platform API)

Set in `.env`:

```bash
FABRIC_ENTERPRISE_CHANNEL_MAP=biz-1mb-001:business-1mb-channel
FABRIC_ENTERPRISE_BUSINESS_CHAINCODE_NAME=entbusinesscc
```

Helper: `did-sdk-apis/config/enterprise.go` — `ChannelForBusiness(businessID)`.

Your platform peer must **join** `business-1mb-channel` to read enterprise data without a bridge.

---

## Onboarding a new enterprise tenant (production)

### Phase A — Platform (you)

1. Ensure main network is up: `./network.sh up -g couchdb createChannel`
2. Copy `enterprise/.env.enterprise.example` → `enterprise/.env.enterprise` and set tenant IDs
3. Send 1MB the `1mb-node/` folder (or wait until they enroll, then create channel)

### Phase B — Business (they run on their server)

```bash
cd 1mb-node
cp .env.example .env
# Edit secrets + PLATFORM_ORDERER_ADDRESS + PLATFORM_PEER_GOSSIP

./network.sh up-ca
./network.sh enroll
./network.sh up
```

They send you **only** their MSP TLS root if needed for channel config (already embedded if you use the standard `1mborg.example.com` profile).

### Phase C — Platform creates channel

Prerequisite: `1mb-node/organizations/peerOrganizations/1mborg.example.com/msp` exists (from their enroll, or local demo enroll).

```bash
cd did-production
cp enterprise/.env.enterprise.example enterprise/.env.enterprise
./network.sh enterprise createChannel
```

This:

1. Generates `business-1mb-channel.block`
2. Creates channel on your orderer
3. Joins **your** peer
4. Copies artifacts to `1mb-node/channel-artifacts/` and `1mb-node/connection/`

### Phase D — Business joins channel

On **their** server:

```bash
./network.sh join
./network.sh deploy-cc
```

### Phase E — Platform deploys chaincode (both orgs)

```bash
cd did-production
./network.sh enterprise deployChaincode
```

### Phase F — Handoff zip (optional)

```bash
./network.sh enterprise package-handoff
# → enterprise/handoff-1mb-node-YYYYMMDD.zip
```

---

## Local end-to-end demo (both on one machine)

Prerequisites: Docker, Fabric binaries in `PATH`, `.env.local` for `did-production`.

```bash
cd did-production
cp enterprise/.env.enterprise.example enterprise/.env.enterprise
./network.sh enterprise setup-demo
```

This runs platform network, 1mb-node, enterprise channel, and chaincode deploy.

- Platform API: http://localhost:8080
- 1MB API: http://localhost:9080
- Enterprise channel: `business-1mb-channel`
- Test businessID: `biz-1mb-001`

---

## Network connectivity (production)

Open on **your** firewall:

| Port | Service |
|------|---------|
| 7050 | Orderer (their peer submits here) |
| 7051 | Your peer gossip (if they need cross-org discovery) |

On **their** firewall:

| Port | Service |
|------|---------|
| 8051 (or chosen `PEER_PORT`) | Their peer gossip (your peer may need this) |
| 9080 | Their API (their admin only) |

Set in their `.env`:

```bash
PLATFORM_ORDERER_ADDRESS=<your-public-ip-or-dns>:7050
PLATFORM_PEER_GOSSIP=peer0.didplatform.com:7051
```

For local Docker Desktop, use `host.docker.internal:7050` in `1mb-node/.env.local`.

---

## File reference

| File | Purpose |
|------|---------|
| `enterprise/configtx/configtx.yaml` | 2-org channel profile |
| `enterprise/.env.enterprise.example` | Tenant + channel + chaincode settings |
| `enterprise/scripts/createEnterpriseChannel.sh` | Create channel + join platform peer |
| `enterprise/scripts/deployEnterpriseChaincode.sh` | Install/approve/commit on both orgs |
| `enterprise/scripts/packageHandoff.sh` | Zip `1mb-node` for delivery |
| `enterprise/scripts/setup-local-demo.sh` | Full local demo |
| `chaincode-go/business-profile/consortium_auth.go` | Multi-MSP write auth |

---

## Adding another enterprise tenant later

1. Copy `1mb-node` → `acme-node`, change MSP name in configtx + chaincode `enterprisePartnerMSPs`
2. Create new profile `BusinessAcmeChannel` or reuse shared consortium channel with PDCs (for many tenants)
3. For **2–5 tenants**: one channel per tenant is simplest
4. For **many tenants**: single consortium channel + Private Data Collections per org

---

## Troubleshooting

| Problem | Check |
|---------|--------|
| `configtxgen` MSP dir missing | Run `1mb-node/scripts/registerEnroll.sh` first |
| Peer cannot join | `channel-artifacts/*.block` and `orderer-tls-ca.pem` present |
| Endorsement failure | Both peers running; chaincode committed with `AND` policy |
| Platform cannot read 1MB data | Platform peer joined `business-1mb-channel` |
| 1MB cannot reach orderer | Firewall, `PLATFORM_ORDERER_ADDRESS`, TLS hostname |

---

## Related docs

- Business operator guide: [`../../1mb-node/README.md`](../../1mb-node/README.md)
- Main platform: [`../README.md`](../README.md)
