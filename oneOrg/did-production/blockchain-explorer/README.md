# Blockchain Explorer Setup

Explorer is wired like **blockchain-api**: it joins the **same Docker network** as the peer so it can reach `peer0.didorg.example.com` and `didorderer.example.com` by name.

## Recommended: start with the main Fabric compose (same as API on 8080)

From the **repo root** (where `organizations/` and `compose/` live):

```bash
cd blockchain-explorer
chmod +x scripts/generate-connection-profile.sh
./scripts/generate-connection-profile.sh && cd .. && docker compose --env-file .env -f compose/docker-compose.yaml up -d
```

- API: `http://<SERVER_IP>:${DID_API_PORT}` (default **8080**)
- Explorer: `http://<SERVER_IP>:${EXPLORER_UI_PORT}` (default **8091** when Degree API uses **8081** on the same host; see root `.env`)

**Remote team / other laptops:** Those URLs use the server’s **public IP**, not `127.0.0.1`. You must allow inbound TCP on **`EXPLORER_UI_PORT`** (and **`DID_API_PORT`**) in **Ubuntu `ufw`** and in your **cloud security group** — same as for the REST API. See root **`README.md` → “Public URLs (any laptop — API, Swagger, and Explorer)”**.

`NETWORK_NAME` in `.env` is used automatically — no separate `FABRIC_NETWORK_NAME` to mismatch.

If Explorer was ever started from **this folder’s** `docker-compose.yaml`, stop it first (same container names `explorer` / `explorerdb`):

```bash
cd blockchain-explorer
docker compose --env-file .env -f docker-compose.yaml down
```

## Standalone Explorer (optional, not recommended on server)

Only if you must run Explorer **without** the main compose stack:

- Copy **`./.env.example`** → **`.env`**, then set **`FABRIC_NETWORK_NAME`** to the same value as root **`NETWORK_NAME`** (see comments in `.env.example` for **local** vs **server**).
- On a full stack where **Degree API** already uses **8081**, use a different **`EXPLORER_UI_PORT`** (e.g. **8091**) in both root `.env` and `blockchain-explorer/.env` so host ports do not clash.

```bash
cd blockchain-explorer
cp -n .env.example .env
# edit .env: FABRIC_NETWORK_NAME + ports
./scripts/generate-connection-profile.sh
docker compose --env-file .env -f docker-compose.yaml up -d
```

## Prerequisites

- Fabric peer/orderer running (or bring up full stack via `compose/docker-compose.yaml`)
- `organizations/` at repo root
- Docker + Docker Compose

## Connection profiles

`scripts/generate-connection-profile.sh` writes:

- `connection-profile/test-network.json`
- `connection-profile/server-network.json`

`blockchain-explorer/config.json` lists both; in the UI pick the profile that matches your deployment (Docker stack usually uses **server-network** or **test-network** — both use container DNS when Explorer runs inside the main compose network).

## Stop / cleanup

**Integrated (main compose):**

```bash
docker compose --env-file .env -f compose/docker-compose.yaml stop explorer explorerdb
docker compose --env-file .env -f compose/docker-compose.yaml rm -f explorer explorerdb
```

**Standalone folder:**

```bash
docker compose --env-file .env -f docker-compose.yaml down
docker compose --env-file .env -f docker-compose.yaml down -v
```
