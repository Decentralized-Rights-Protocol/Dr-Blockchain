# API, Pagination and CORS Configuration (Go-Live Reference)

This document covers how the DRP chain's query surface is exposed to
applications and browsers, and what must be tightened before a node is
reachable beyond localhost.

## Enabled endpoints

| Service | Port | Enabled by |
| --- | --- | --- |
| CometBFT RPC (incl. WebSocket events) | 26657 | always on |
| gRPC | 9090 | `app.toml` `[grpc]` (default on) |
| REST / gRPC-gateway | 1317 | `scripts/localnet.sh` sets `[api] enable = true` |

`scripts/localnet.sh` (also the Docker image entrypoint) patches `app.toml`
and `config.toml` before node start:

- `app.toml [api]`: `enable = true`, `enabled-unsafe-cors = true`
- `config.toml [rpc]`: `cors_allowed_origins = ["*"]`

## State query compatibility fix (empty stores)

The DRP app wraps the node database (`chain/app/empty_value_db.go`) so that
keys persisted with a zero-length value read back as an empty non-nil slice.
Without this, goleveldb reads zero-length values as `nil`, iavl root keys of
empty trees (`authz`, `feegrant`, `params` on a fresh node) become invisible
to `db.Has`, and **every** live query at any height fails with
`failed to load state at height N; version does not exist` (upstream:
cosmos-sdk#14446, #14620). The wrapper changes only the read view of
empty-valued keys; state, app hashes and the write path are untouched. Do not
remove it.

## CORS hardening for production

`enabled-unsafe-cors = true` reflects **any** origin and must be disabled on
any node reachable from the internet. Note the SDK v0.47 REST API has no
origin allow-list: with `enabled-unsafe-cors = false` it sends **no** CORS
headers at all. Browser access to the REST API therefore needs CORS handled
at the reverse proxy (example below with Caddy), while the CometBFT RPC has
native per-origin CORS in `config.toml`:

1. In `app.toml` `[api]` set `enabled-unsafe-cors = false`.
2. In `config.toml` `[rpc]` replace `["*"]` with the exact frontend origin
   list, e.g. `cors_allowed_origins = ["https://decentralizedrights.com"]`.
3. At the reverse proxy, terminate TLS and inject CORS headers for the REST
   host (Caddy example; frontend served from `https://decentralizedrights.com`):

   ```
   api.example-host.org {
       @cors host api.example-host.org
       handle {
           @preflight method OPTIONS
           handle @preflight {
               header {
                   Access-Control-Allow-Origin "https://decentralizedrights.com"
                   Access-Control-Allow-Methods "GET, POST, OPTIONS"
                   Access-Control-Allow-Headers "Origin, Content-Type, Accept, X-Cosmos-Block-Height"
                   Access-Control-Max-Age "86400"
               }
               respond 204
           }
           header Access-Control-Allow-Origin "https://decentralizedrights.com"
           reverse_proxy 127.0.0.1:1317
       }
   }
   ```
4. Keep REST/RPC behind a reverse proxy with TLS; never expose the P2P port
   (26656) to browsers, and do not proxy gRPC (9090) to the public internet.

For the Docker deployment, override the entrypoint config after
`docker-compose -f docker/docker-compose.chain.yml up -d` by editing the
mounted volume's `config/*.toml` and restarting, or bake a production config
into a custom image.

## Paginated queries

Every DRP module exposes a list RPC using the standard
`cosmos.base.query.v1beta1.PageRequest`/`PageResponse` conventions:

| Module | gRPC method | REST path |
| --- | --- | --- |
| poat | `drp.poat.Query/ActivityProofs` | `GET /drp/poat/proofs/list` |
| post | `drp.post.Query/StatusRecords` | `GET /drp/post/records/list` |
| rights | `drp.rights.Query/Proposals` | `GET /drp/rights/proposals/list` |
| trust | `drp.trust.Query/TrustStates` | `GET /drp/trust/states/list` |
| evidence | `drp.evidence.Query/Commitments` | `GET /drp/evidence/commitments/list` |
| deri | `drp.deri.Query/Balances` | `GET /drp/deri/all_balances` |

Unfiltered list queries support offset, key (`next_key`), limit, reverse and
`count_total`. Filtered queries (poat `submitter`, post/evidence `subject`)
paginate by offset only; key-based requests are rejected with an explicit
error. Default limit is 100 (`query.DefaultLimit`).

CLI examples:

```bash
drpd query poat proofs --limit 50 --count-total --page 2
drpd query evidence commitments <bech32-submitter> --limit 100
drpd query deri balances --limit 100
```

REST example (api server on 1317):

```
GET http://localhost:1317/drp/poat/proofs/list?pagination.limit=50&pagination.count_total=true
```

List responses return `records_json`, a JSON array of the module's records,
plus `pagination.next_key`/`pagination.total` for cursor handling.
