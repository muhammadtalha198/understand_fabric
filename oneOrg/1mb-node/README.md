# 1MB Node — Consortium Handoff Package

Run this on **your own server**. You own the CA, peer, CouchDB, and API.

You connect to the **DID platform orderer** (not your own). Your data syncs to the marketplace automatically via a shared Hyperledger Fabric channel.

> **Do not use `1mb-production/`** for consortium mode — that repo is a standalone satellite network with its own orderer. This package (`1mb-node/`) is the correct handoff for enterprise tier.

---

## What you run

| Service | Container | Purpose |
|---------|-----------|---------|
| Fabric CA | `ca_1mborg` | Your identity root (`OneMbMSP`) |
| CouchDB | `onemb-couchdb` | Your copy of ledger world state |
| Peer | `peer0.1mborg.example.com` | Your blockchain node |
| API | `onemb-blockchain-api` | REST API for your admin panel |

**Not included:** orderer (operated by DID platform).

---

## What the platform gives you

Before `./network.sh join`, you need files in:

```
channel-artifacts/business-1mb-channel.block
connection/orderer-tls-ca.pem
connection/orderer.env
```

The platform team generates these with `did-production/network.sh enterprise createChannel`.

---

## Quick start

### 1. Configure

```bash
cp .env.example .env
```

Edit `.env`:

- Change all `change-me-*` passwords
- Set `PLATFORM_ORDERER_ADDRESS` to platform's public orderer (e.g. `orderer.didplatform.com:7050`)
- Set `PLATFORM_PEER_GOSSIP` to platform peer for gossip (e.g. `peer0.didplatform.com:7051`)
- Set `SERVER_IP` to your server's public IP

### 2. Start CA and create identities

```bash
chmod +x network.sh scripts/*.sh
./network.sh up-ca
./network.sh enroll
```

This creates `organizations/peerOrganizations/1mborg.example.com/` — **back up this folder**.

### 3. Start peer, database, API

```bash
./network.sh up
```

API: `http://<your-server>:9080/health`  
Swagger: `http://<your-server>:9080/swagger/index.html`

### 4. Join consortium channel

After receiving `channel-artifacts/` and `connection/` from platform:

```bash
./network.sh join
```

### 5. Chaincode

```bash
./network.sh deploy-cc
```

Platform operator runs the final commit step from their side (`deployEnterpriseChaincode.sh`) so both orgs approve.

---

## How it connects to the platform

```
Your admin UI
     │
     ▼
1mb-sdk-apis (your server)
     │
     ▼
Your peer (OneMbMSP) ──────► Platform orderer ◄────── Platform peer (DidMSP)
     │                              │
     ▼                              ▼
Your CouchDB                  Same channel ledger
                                     │
                                     ▼
                              Platform CouchDB
                                     │
                                     ▼
                              Marketplace API
```

When you create a business profile or product:

1. Your API submits a transaction to **your peer**
2. Platform peer endorses (policy requires both orgs)
3. **Platform orderer** commits the block
4. Block replicates to **your CouchDB** and **platform CouchDB**
5. Buyers see listings on the main marketplace — no manual sync

---

## API usage

Header: `X-API-Key: <BLOCKCHAIN_ONEMB_API_KEY from .env>`

| Method | Path |
|--------|------|
| POST | `/api/businessprofiles/CreateBusinessProfile` |
| GET | `/api/businessprofiles/GetBusinessProfile/{businessID}/{userDID}` |
| GET | `/api/businessprofiles/GetBusinessesByUserDID/{userDID}` |

Use the `businessID` assigned by the platform (e.g. `biz-1mb-001`).  
`userDID` references identities from the main DID platform (`did:...`).

Samples: see `1mb-sdk-apis/docs/SWAGGER_REQUEST_SAMPLES.md` (bundled in handoff zip).

---

## Firewall

**Outbound from your server (required):**

- TCP to platform orderer: `7050`
- TCP to platform peer: `7051` (gossip)

**Inbound (your choice):**

- `9080` — your API / admin
- `8051` — your peer gossip (if platform peer must reach you)

---

## Directory layout

```
1mb-node/
├── 1mb-sdk-apis/                 # REST API (real copy — business profiles only)
├── fabricsdk-final/              # Fabric Gateway Go SDK (bundled)
├── compose/docker-compose.yaml
├── scripts/
│   ├── registerEnroll.sh         # OneMbMSP crypto
│   ├── join-channel.sh           # Join consortium channel
│   └── deploy-chaincode.sh     # Install + approve chaincode
├── chaincode-go/                 # Business profile smart contract
├── 1mb-sdk-apis/                 # REST API source (included in handoff)
├── fabricsdk-final/              # Fabric SDK library (included in handoff)
├── channel-artifacts/            # From platform
├── connection/                   # Orderer TLS + address
├── organizations/                # Generated crypto (DO NOT share privately)
└── network.sh
```

---

## Key custody

You control:

- `CA_ORG1_ADMIN_PASS` — can issue/revoke all `OneMbMSP` identities
- `organizations/` folder — peer and appUser keys

If you lose CA admin credentials, you lose control of your org on the channel.

---

## Support checklist

| Issue | Action |
|-------|--------|
| Cannot join channel | Verify `channel-artifacts/*.block` and `connection/orderer-tls-ca.pem` |
| Orderer connection refused | Check `PLATFORM_ORDERER_ADDRESS` and firewall |
| Endorsement error | Ensure platform ran `deployEnterpriseChaincode` |
| API 401 | Set `X-API-Key` header |

Platform operator documentation: `did-production/enterprise/README.md`



// previous connection : https://github.com/muhammadtalha198/did_production/tree/start-consortium