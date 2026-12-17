# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Workflow Settings

- **Always verify after code changes** - run `go build ./...` and `go test ./...` after every change
  and report the results; fix what the build or the tests report before handing work back
- `go vet ./...` is expected to pass too

## Project Overview

OneC MCP is a Go service that acts as a gateway between LLM/MCP clients and 1C ERP systems via HTTP. It exposes both REST API and MCP (Model Context Protocol) JSON-RPC 2.0 endpoints for customer/warehouse resolution and sales reporting.

## Common Commands

```bash
# Run the server
go run ./cmd/server

# Run with custom config
CONFIG_PATH=configs/config.local.yml go run ./cmd/server

# Build
go build -o bin/server ./cmd/server

# Test health endpoint
curl http://localhost:8088/health

# Test MCP endpoint (tenant1 is a database slug from `tenants` in the config)
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{"jsonrpc":"2.0","method":"tools/list","id":1}'
```

## Architecture

The service follows a layered architecture:

```
cmd/server/main.go          Entry point, wires dependencies, builds tenant runtimes
    ↓
internal/api/               HTTP layer (chi router)
├── router.go               Route definitions, middleware chain
├── registry.go             Slug → tenant runtime, rebuilt on every admin edit
├── handlers.go             REST endpoint handlers
├── refs.go                 POST /{slug}/refs/resolve: UUID → name for OpsCore (MCP key auth)
├── middleware.go           Bearer auth + request logging middleware
└── models.go               Request/response DTOs

internal/admin/             /admin web UI for managing 1C databases
├── admin.go                Basic auth, CSRF guard, CRUD handlers
└── views.go                HTML templates

internal/tenant/            1C database records
├── tenant.go               Record type, defaults, validation
└── store.go                SQLite CRUD

internal/mcp/               MCP protocol layer
├── handler.go              JSON-RPC request router, tool dispatcher
├── protocol.go             JSON-RPC types (Request, Response, errors)
├── jsonrpc.go              Error constructors (-32700, -32600, etc.)
├── args.go                 Tolerant argument types (numbers/objects sent as strings)
├── profile.go              Edits tool schemas to the database's capabilities profile
├── anonymize.go            Anonymous mode: strips catalog/user names from every tool response
└── tools.go                Tool definitions with JSON schemas, ToolScopes, CostMeasures

internal/onec/              1C integration layer
├── client.go               HTTP client for 1C backend, capabilities profile cache
├── cache.go                resolveCache (TTL cache of resolve_* answers)
└── models.go               1C request/response types

internal/oauth/             OAuth 2.1 AS+RS, one Server per database
├── server.go               Config, issuer/resource URLs
├── discovery.go            .well-known metadata
├── register.go             Dynamic client registration (RFC 7591)
├── authorize.go            Login form, key check, auth codes
├── token.go                Code exchange, refresh rotation, account re-check
├── middleware.go           Bearer validation + audience check for /{slug}/mcp
├── storage.go              SQLite tables (clients, codes, tokens), tenant-filtered
├── verify_cache.go         CachedVerifier (TTL cache of /mcp/auth/verify)
├── ratelimit.go            Per-IP limiters
└── models.go, util.go

internal/store/             Shared SQLite handle (tenants + OAuth tables)
internal/config/            Configuration (cleanenv + YAML)
internal/logger/            slog text handler to stdout
```

### Multi-database

The gateway fronts several 1C databases at once. A database is a row in the `tenants` SQLite
table, **not** a config entry — it is created and edited at `/admin` (Basic auth, credentials
from the config). Its slug is the first path segment: `/{slug}/mcp`, `/{slug}/oauth/*`,
`/{slug}/resolve/*`. Only `/health`, `/admin/*` and the canonical `.well-known/*` paths live at
the root.

Because databases change at runtime, routes cannot be registered per tenant at startup. The
router holds `{tenant}` patterns and resolves each request through `api.Registry`, which
`cmd/server/main.go` populates via a build function: one `onec.Client`, one
`oauth.CachedVerifier`, one `oauth.Server`, one `mcp.Handler`, one `api.Handler` per database.
Every admin mutation calls `Registry.Reload`, which rebuilds all runtimes and swaps the map.

Nothing carrying database-specific state may be shared between tenants — in particular the
key-verification cache, since a shared one would let a key from one 1C unlock another.

Isolation rests on three independent mechanisms: a `tenant` column filtering every OAuth
storage lookup, an audience check in `oauth.Server.Middleware` (a token minted for
`<public_url>/<slug>/mcp` is rejected everywhere else), and per-database 1C credentials.

### Key Integration Points

- **MCP Handler** (`internal/mcp/handler.go`): Routes `initialize`, `tools/list`, `tools/call` methods. Its static Bearer is the database's MCP token, and is blanked when OAuth is on. A blank token means *no authentication at all*, so a database with neither OAuth nor a static token gets no MCP route (see the `switch` in `buildTenants`).
- **1C Client** (`internal/onec/client.go`): Calls 1C at `/mcp/resolve/*`, `/mcp/reports/*`, `/mcp/admin/*`, `/mcp/auth/verify`, `/mcp/auth/status` and `GET /mcp/health`; the full inventory is in `docs/onec-integration.md`. Basic auth only.
- **Revocation**: the gate never stores the MCP key, so the key is checked against 1C only at login. Every refresh asks `/mcp/auth/status` by `sub` (`recheckAccount` in `internal/oauth/token.go`): inactive account or changed `key_version` revokes the token family, 1C scopes narrow the chain (a requested `scope` can only narrow further), a bare 404 (`onec.IsNotImplemented`) skips the check, any other error returns 503 without spending the refresh token.
- **Dual Auth**: REST API uses the database's API token, the MCP endpoint uses OAuth (or its static MCP token when `oauth.enabled = false`).

### MCP Tools

Tools live in `internal/mcp/tools.go` (definitions + `ToolScopes`); the dispatch is the `switch`
in `handleToolsCall`. They come in families, each closed by one scope:
- resolvers (`resolve_customer`, `resolve_warehouse`, `resolve_product`, `resolve_sales_channel`, `resolve_firm`, `product_details`) — `mcp:resolve`
- sales (`sales_report`, `top_products`, `customer_summary`, `returns_report`) — `mcp:report:sales`
- stock (`stock_balance`, `availability_report`, `goods_in_transit`, `stock_reserves`) — `mcp:report:stock`
- money (`resolve_cash`, `resolve_cost_article`, `resolve_operation`, `cash_*`, `receivables_balance`, `payables_balance`, `purchases_report`) — `mcp:report:money`
- production (`resolve_material`, `product_specification`, `specification_*`, `production_*`) — `mcp:report:cost`
- prices (`resolve_price_type`, `price_list`, `price_history`) — `mcp:report:prices`; purchase and cost price types additionally need `mcp:report:cost`, decided by 1C from the price type category
- admin: event log (`event_log`, `object_history`, `find_document`) — `mcp:admin:eventlog`
- admin: data (`document_card`, `register_records`, `catalog_item`, `jobs_status`) — `mcp:admin:data`
- admin: query (`query`, arbitrary read-only 1C query, 120 s timeout, `mcp.query.audit` log line with the full text) — `mcp:admin:query`, not part of `mcp:admin:data`

`mcp:report:cost` is not only a tool-level gate: it strips the `CostMeasures` (`sales_report`
cost/profit/margin, `stock_balance.amount`, `goods_in_transit` amounts) from other families'
schemas.

The production contour (`ДляПроизводства`: raw-material suppliers, production warehouses,
materials) in the shared tools is NOT tied to a scope: 1C opens it per account, by the production
role of the key's employee (`X-MCP-Sub`). Anything whose *content* depends on the caller must carry
that fact in its `resolveCache` key — resolve_customer / product / warehouse / firm are keyed by
`sub` (`accountCacheScope` in `internal/onec/client.go`), otherwise one account's output poisons
the cache for everyone else until the TTL expires.

### Capabilities profile

The common contract is wider than any single database: `cash_flow.cost_article_ids` works in
rior (cost articles sit in the ДДС analytics dimension) and is rejected with a 400 in УПП.
Without help, the model sees the filter, calls it and burns a turn on an error that reads
like a breakage.

So 1C publishes a **capabilities profile** in `GET /mcp/health` (format: `docs/onec-integration.md`),
and `applyProfile` in `internal/mcp/profile.go` edits the schemas before `tools/list` returns
them: keeping only the tools the database confirms in `tools.available` (**opt-in** — a new
gate tool is invisible everywhere until a database lists it), cutting unsupported params /
filters / group_by / measures, adding facets the database supports beyond the common schema,
and marking resolvers that always come back empty. `handleToolsCall` rejects an unconfirmed
tool before calling 1C. It runs **after** the scope filter — scopes decide what the caller
may see at all, the profile what of that this database can do.

The profile is authored in 1C on purpose: the differences come from its accounting model, and
a list kept here would go stale silently. It is cached per tenant for `onec.CapabilitiesTTL`.
A `health` without a profile or with an unknown version confirms nothing — no tools. An
unreachable 1C keeps the last received profile; with none received yet the profile is unknown
(`nil`) and the list is not narrowed. Version 1 (opt-out, `tools.unavailable`) is still read
during the migration — see `onec.MinCapabilitiesVersion`. The profile sharpens the tool
surface; it is **not** access control, which stays with scopes and the checks inside 1C.

Adding a tool means: a constant, a `ToolScopes` entry (a tool missing from the map is rejected as
unknown), a definition in `GetTools`, a `case` in the dispatch, and the matching branch in the 1C
side's `ScopeForReport` / `ScopeForEntity` — the gate's scope map and 1C's must agree, since 1C
re-checks the `X-MCP-Scopes` header. The tool then reaches a database only once that database
lists it in `tools.available` of its profile. See `docs/api.md` for the user-facing argument reference.

### Anonymous mode

An account flagged `anonymous` in 1C (the audit agent) must never see catalog names or user
names — only UUIDs. The flag comes from `/mcp/auth/verify` / `/mcp/auth/status`, is stored in
`auth_codes` / `access_tokens` / `refresh_tokens` (column `anonymous`) and reaches
`oauth.AuthInfo.Anonymous` on every call. It is deliberately **not a scope**: a client can narrow
scopes, it must not be able to lift this. On refresh a missing `anonymous` in the status keeps
the chain's flag; only an explicit `false` from 1C clears it.

`handleToolsCall` passes every successful result through `anonymizer.apply` — one rule set for
all tools (refs lose `label` unless `Document.*` / `Enum.*` / the tenant's `AnonLabelTypes`,
free text under `attributes` / `tables` / `records` / `header` / `candidates` / `rows` is masked,
event-log authors are reduced to `user_id`), so a new tool is covered without changes. The
`X-MCP-Anonymous: 1` header lets 1C clean what the gate cannot parse (error texts). The resolve
cache keys carry the mode (`cacheEntity`).

UUIDs are turned back into names only for OpsCore: `POST /{slug}/refs/resolve`, Bearer = MCP key
of an account with `mcp:resolve:refs`, refused for anonymous accounts; 1C side is
`POST /mcp/resolve/refs`.

## Configuration

Config loaded from `configs/config.yml` (override with `CONFIG_PATH` env var). Create `configs/config.local.yml` for local development.

The config holds only what is needed to boot and open `/admin`. Per-database settings (1C URL,
Basic credentials, timeouts, tokens, scope overrides) are **not** here — they are rows in SQLite,
edited through the admin UI.

Key settings:
- `database.path` - single SQLite file: tenants + OAuth clients/tokens
- `admin.username` / `admin.password` - credentials for `/admin`; the gateway refuses to start without them when admin is enabled
- `oauth.public_url` - external **root** URL of the gateway, without the slug
- `limits.resolve_limit` - Max candidates returned (default: 10)
- `limits.max_rows` - Max report rows (default: 5000)
