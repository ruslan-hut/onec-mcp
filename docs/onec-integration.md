# 1C Integration Guide

This document describes the HTTP endpoints that must be implemented on the 1C side.

## Overview

The Go service acts as a gateway and expects 1C to provide the HTTP endpoints below. The
"Scope" column is the gate scope (`ToolScopes` in `internal/mcp/tools.go`) that closes the tool
behind the endpoint; 1C re-checks it from the `X-MCP-Scopes` header.

| Endpoint | Description | Scope |
|----------|-------------|-------|
| `POST /mcp/resolve/customer` | Search customers (production ones only with production access) | `mcp:resolve` |
| `POST /mcp/resolve/warehouse` | Search warehouses (production ones only with production access) | `mcp:resolve` |
| `POST /mcp/resolve/product` | Search products (materials only with production access) | `mcp:resolve` |
| `POST /mcp/resolve/material` | Search raw materials / components (items flagged `ДляПроизводства`) | `mcp:report:cost` |
| `POST /mcp/resolve/firm` | Search firms / legal entities (Фирмы / Организации) | `mcp:resolve` |
| `POST /mcp/resolve/sales_channel` | Search sales channels | `mcp:resolve` |
| `POST /mcp/resolve/cash` | Search cash desks (кассы) | `mcp:report:money` |
| `POST /mcp/resolve/cost_article` | Search cost articles | `mcp:report:money` |
| `POST /mcp/resolve/operation` | Search cash-flow operation types (виды движения денег) | `mcp:report:money` |
| `POST /mcp/reports/sales` | Generate sales report | `mcp:report:sales` |
| `POST /mcp/reports/top_products` | Product ranking | `mcp:report:sales` |
| `POST /mcp/reports/customer_summary` | One customer's summary | `mcp:report:sales` |
| `POST /mcp/reports/returns` | Customer returns over a period | `mcp:report:sales` |
| `POST /mcp/reports/stock` | Stock balance report | `mcp:report:stock` |
| `POST /mcp/reports/stock_turnover` | Goods turnover over a period (ОстаткиТоваров movements) | `mcp:report:stock` |
| `POST /mcp/reports/availability` | Availability (out-of-stock days) report | `mcp:report:stock` |
| `POST /mcp/reports/goods_in_transit` | Goods in transit balance (ОстаткиТоваровВПути) | `mcp:report:stock` |
| `POST /mcp/reports/reserves` | Stock reserves detail (РезервыТоваров) | `mcp:report:stock` |
| `POST /mcp/reports/product_details` | Batch product status attributes | `mcp:resolve` |
| `POST /mcp/reports/cash_balance` | Cash balance | `mcp:report:money` |
| `POST /mcp/reports/cash_flow` | Cash flow | `mcp:report:money` |
| `POST /mcp/reports/receivables` | Receivables balance (ДЗ) | `mcp:report:money` |
| `POST /mcp/reports/payables` | Payables balance (КЗ) | `mcp:report:money` |
| `POST /mcp/reports/purchases` | Purchases report | `mcp:report:money` |
| `POST /mcp/reports/<production>` | Nine production reports — see the table below | `mcp:report:cost` |
| `POST /mcp/reports/price_types` | Price types (resolve_price_type) | `mcp:report:prices` |
| `POST /mcp/reports/price_list` | Product prices as of a date for 1-10 price types | `mcp:report:prices` |
| `POST /mcp/reports/price_history` | Every price record in a period, with prev_price / change | `mcp:report:prices` |
| `POST /mcp/admin/eventlog` | Read the event log (журнал регистрации) | `mcp:admin:eventlog` |
| `POST /mcp/admin/find_document` | Resolve a document to its UUID | `mcp:admin:eventlog` |
| `POST /mcp/admin/document_card` | One document: header, tabular sections, movements, related documents | `mcp:admin:data` |
| `POST /mcp/admin/register_records` | Raw records of an information / accumulation register | `mcp:admin:data` |
| `POST /mcp/admin/catalog_item` | One catalog item with all its attributes | `mcp:admin:data` |
| `POST /mcp/admin/jobs_status` | Scheduled jobs: enabled flag, schedule, last runs | `mcp:admin:data` |
| `POST /mcp/admin/query` | Arbitrary read-only query in the 1C query language | `mcp:admin:query` |
| `POST /mcp/resolve/refs` | UUID → name for OpsCore | `mcp:resolve:refs` |
| `POST /mcp/auth/verify` | Verify an MCP key on the OAuth login form | — |
| `POST /mcp/auth/status` | Current state of an MCP account by `sub`, asked on token refresh (bare 404 = not implemented) | — |
| `GET /mcp/health` | Liveness + capabilities profile (see below) | — |

The base URL is the per-database **1C address** set at `/admin` (see "Connection settings"
below); the `/mcp/...` paths are appended to it.

Timeouts: `/mcp/resolve/*`, `/mcp/auth/*` and `/mcp/health` use the database's short
timeout (default 8000 ms); `/mcp/reports/*` **and `/mcp/admin/*`** use the report timeout
(default 45000 ms) — the event log is scanned sequentially and a day's selection easily
exceeds 8 s. `/mcp/resolve/refs` also runs on the report timeout: it carries up to 500 refs. `/mcp/admin/query` alone has its own timeout of 120 s (`onec.DefaultQueryTimeout`):
an arbitrary query can scan whole tables.

The production block is nine report endpoints, all gated by
`mcp:report:cost` and all passthrough — the gate forwards the body and returns the 1C response
as-is, so fields can be added on the 1C side without touching Go:

| Endpoint | Description |
|----------|-------------|
| `POST /mcp/reports/specification` | Bill of materials as of a date |
| `POST /mcp/reports/specification_cost` | Same, valued at material prices |
| `POST /mcp/reports/specification_explode` | Multi-level explosion down to raw materials |
| `POST /mcp/reports/specification_where_used` | Reverse explosion (material → products) |
| `POST /mcp/reports/specification_versions` | Change history of a composition, with diffs |
| `POST /mcp/reports/specification_list` | Compositions inventory / products produced without one |
| `POST /mcp/reports/production_output` | Manufacturing output turnover (ТЧ Продукция) |
| `POST /mcp/reports/production_consumption` | Material consumption turnover (ТЧ Материалы) |
| `POST /mcp/reports/production_document` | One production document with its actual movements |

See `api.md` for the argument reference; the 1C side lives in `CommonModules/MCP` (region
`Production`).

## Filters: never ignore one silently

A filter the gate forwards must be either **applied** or **rejected with 400**. Silently
ignoring an unsupported key is the one outcome that must not happen: 1C returns numbers for
the whole database, the agent believes the sample was narrowed, and nothing in the response
reveals the substitution. A refusal costs one retry; a silently ignored filter is a wrong
answer that looks right.

Two rules follow, one per side:

**Gate side.** Every `filters` object in a tool schema is closed
(`additionalProperties: false`), and `handleToolsCall` rejects a call whose `filters`
carries a key the tool's own `InputSchema` does not declare, naming the offending and the
supported keys. The schema sent in `tools/list` is the single source of truth, so the check
cannot drift from the advertised contract.

**1C side.** Whatever the gate declares for a report, the base must handle:

- implement the filter, or
- answer 400 explaining why this database cannot support it.

`product_status` in УПП is the model case for the second branch: the item catalog has no
lifecycle attribute there, so the report answers
`product_status is not supported: Номенклатура has no lifecycle status in this database`
instead of quietly returning unfiltered rows.

A filter whose ids resolve to nothing deserves the same treatment — see
`product_ids: no existing product resolved`. An empty filter set is not "no filter": a typo
in a UUID would otherwise return the full database as an honest-looking zero-filtered answer.

Echo what you applied. Every report response carries `applied_filters` with one key per
supported filter; the reader confirms the sample was narrowed by looking there, so a missing
key is itself a signal.

## Firms (multi-company) and the `X-MCP-Sub` header

A **firm** is the legal entity a document is issued by: `Справочник.Фирмы` in rior-cf,
`Справочник.Организации` in УПП. Every report accepts `filters.firm_ids` and offers `firm` as a
`group_by` dimension, and `POST /mcp/resolve/firm` resolves a firm by name or code.

### Endpoint: Resolve Firm

```
POST {base_url}/mcp/resolve/firm
{"query": "ТОВ Ромашка", "limit": 10}
```

Response — the usual candidate shape:

```json
{"candidates": [{"id": "…-uuid", "label": "ТОВ «Ромашка»", "code": "001", "archived": false}]}
```

### Per-key firm restriction

Alongside `X-MCP-Scopes` the gate sends **`X-MCP-Sub`** — the UUID of the MCP account, exactly the
`sub` value 1C itself returned from `/mcp/auth/verify`. This lets 1C restrict which firms a given
key may see **without the gate knowing anything about firms**.

Expected behaviour on the 1C side:

1. read `X-MCP-Sub`, find the account, take its list of allowed firms;
2. an empty list means **no restriction** — data is not sliced by firm at all. The restriction is
   switched on by the mere presence of rows on the account: one row, one firm; several rows,
   several firms. There is no "default firm" setting anywhere — the restriction lives on the
   account and nowhere else;
3. if `filters.firm_ids` is absent, substitute the allowed list (report is aggregated over the
   firms the key may see, not over the whole database);
4. if `filters.firm_ids` is present, intersect it with the allowed list;
5. if the ids in `filters.firm_ids` resolve to no existing firm at all, return **400** — silently
   replacing them with the allowed list would answer about firms nobody asked for;
6. an empty intersection must return **403** `{"error":"FORBIDDEN","message":"firm not allowed"}` —
   not an empty report, which an LLM would read as "there were no sales";
7. `resolve/firm` returns only allowed firms, so the list itself does not disclose the group
   structure;
8. no `X-MCP-Sub` (static-token mode, OAuth off) — no restriction either, for the same
   reason as an empty list: the restriction lives on the account, and without one there is
   nothing to restrict by.

Trust model is the same as for `X-MCP-Scopes`: the header is trusted because 1C is published only
for the gateway behind basic auth. The **request body is not trusted** — never take the list of
allowed firms from it.

Where firms are not used to separate access, implement step 1 as a stub returning an empty list;
everything else then degrades to a no-op.

## Production access (`ДляПроизводства`)

Raw-material suppliers, production warehouses and materials — items flagged `ДляПроизводства` —
are hidden from a key unless its account has **production access**. This is not a scope: 1C
decides it per account from `X-MCP-Sub`, by the infobase roles of the key's employee
(`ПолныеПрава`, `ПользовательПроизводство`, `ДополнительноПроизводство`), and applies it to
resolvers and reports alike. `mcp:report:cost` does not open it.

- without access such items do not exist: resolvers do not return them, reports exclude them;
- a `*_ids` filter none of whose ids resolves for the key fails with 400
  `<key>: no existing … resolved` — the report never runs unfiltered;
- the tools gated by `mcp:report:cost` as a whole (`resolve/material`, specifications,
  production reports) are closed by that scope alone.

A database without a production contour has nothing to implement here.

## Authentication

The Go service always authenticates to 1C with Basic auth — there is no other method:

```
Authorization: Basic base64(username:password)
```

Username and password are per-database settings (see below). With OAuth on, every call made on
behalf of a caller also carries `X-MCP-Sub` and `X-MCP-Scopes` (comma-separated); in
static-token mode neither header is sent.

## Endpoints: MCP account verification (OAuth)

Used only with `oauth.enabled = true`. The gate never stores the MCP key, so 1C is the only
place that knows whether an account is still allowed in.

### `POST /mcp/auth/verify` — key on the login form

Request `{"key": "<MCP key>"}`. A valid key returns `200`:

| Field | Type | Description |
|-------|------|-------------|
| `sub` | string | UUID of the MCP account; sent back later as `X-MCP-Sub` |
| `name` | string | Display name |
| `scopes` | string[] | OAuth scopes of the account |
| `key_version` | string, optional | Opaque marker of the current key (hash or issue date of `КлючДоступа`); must change when the key is reissued |
| `anonymous` | bool, optional | The account is in **anonymous mode** (see below). Absent = `false` |

Any non-2xx means "invalid key". The gate caches positive answers for 5 minutes per key.

### `POST /mcp/auth/status` — account re-check on token refresh

Request `{"sub": "<UUID>"}`, called on every refresh-token exchange (about once per access-token
TTL per session). Response `200`:

| Field | Type | Description |
|-------|------|-------------|
| `sub` | string | Echo of the request |
| `active` | bool | `false` for a deactivated, deleted **or unknown** account |
| `scopes` | string[] | Current scopes of the account |
| `key_version` | string, optional | Same marker as in `/auth/verify` |
| `anonymous` | bool, optional | Current anonymous-mode flag. **Always send it** for an account that has it set |

How the gate reacts:

- `active: false`, or a `key_version` different from the one seen at login — the whole token
  family is revoked; the user has to log in with a key again;
- `scopes` are intersected with the chain's scopes: removed rights disappear on the next
  refresh, added ones arrive only with a new login; an empty intersection is a revocation;
- a **bare 404** (no `{error, message}` body, i.e. the URL template is not published) — treated
  as "not implemented", refresh proceeds without the check and the gate logs
  `oauth.token.status_unsupported`. An unknown `sub` must therefore be `200 {"active": false}`,
  never 404;
- network error, 5xx or a structured 404 — the client gets `503 server_error` with
  `Retry-After: 30` and the refresh token is **not** spent.

A chain without a marker (1C did not send `key_version` at login) adopts it from the first
status that carries one; a key reissued before that goes unnoticed for such a chain.

`anonymous` on refresh: `true` / `false` replace the chain's flag; a **missing** field keeps the
flag the chain logged in with — a status that forgot the field must not lift the mode. To lift
it, send `false` (or let the user log in again).

## Anonymous mode (account flag)

An MCP account (`MCP_Accounts`) can carry the flag «анонимно». It is meant for the autonomous
audit agent: the agent must see 1C data **without catalog names and without user names** —
only UUIDs; amounts, enum values, operation kinds, metadata and document number + date stay.
People see the names later in OpsCore, which resolves the UUIDs through
`POST /mcp/resolve/refs` with its own key (below).

The flag is an **account attribute, not a scope**: it comes in `anonymous` of `/auth/verify`
and `/auth/status`, is stored in every token of the chain and checked on every call. A client
cannot drop it by requesting a narrower `scope`.

### `X-MCP-Anonymous: 1`

Every call made on behalf of an anonymous account carries this header (next to `X-MCP-Sub` /
`X-MCP-Scopes`). The gate cleans every tool response itself (rules below), so the header is the
**second** line of defence — for what the gate cannot recognise. With the header 1C must:

- render references to catalogs and other non-document objects as `{id, type}` without
  `label` — everywhere, including `applied_filters`, report cells and `query` values;
  `Document.*` keeps its presentation (number + date), enum values keep `{label, type}`;
- not put names into error texts (`{error, message}`): an ambiguous `catalog_item` /
  `document_card` lookup lists the candidates' ids only, posting errors quoted from the event
  log do not reach the message;
- event log / object history: return the author as `user_id` (UUID of the **infobase user**,
  `ПользователиИнформационнойБазы`) without `user`; `matched_users` as `[{id}]` or not at all;
  `comment` empty or omitted; for `object` also return `object_type` (`Document.<Name>`,
  `Catalog.<Name>`, …) and `object_id` — the gate keeps the presentation only for documents;
- free-text attributes (Комментарий, Примечание, Описание, addresses, phones, names of
  recipients/drivers, ИНН/ЕДРПОУ…) — empty or omitted;
- resolvers: search by name still works, candidates come back without `label` / `phone` / `city`.

Users are identified by the **infobase user UUID** (the id the event log stores). Document
attributes that point at `Catalog.Пользователи` (Автор, Изменил) are ordinary catalog
references `{id, type: "Catalog.Пользователи"}`; both kinds can be resolved by
`/mcp/resolve/refs` (`type: "User"` for the infobase user).

### What the gate does regardless of 1C

In anonymous mode the gate passes every tool response through one filter (`internal/mcp/anonymize.go`):

| Where | Rule |
|-------|------|
| any `{id, label, type}` / `{id, presentation, object_type}` | `label`, `presentation`, `name`, `description`, `full_name`, `title` removed unless `type` is `Document.*`, `Enum.*` or in the database's allowlist of classifiers (admin: «Режим «без имён»») |
| any `{id, label}` without `type` (resolver candidates, `applied_filters`) | `label` removed; exception: `resolve_operation` (виды движения денег) |
| strings under `attributes`, `tables`, `records`, `header`, `candidates`, `rows` | masked as `<text:N>` (empty stays empty); kept: dates, UUIDs and the keys `number`, `date`, `code`, `unit`, `Артикул`, `Единица`, `НомерДокумента` |
| `document_card`, `catalog_item`, `register_records`, `query`, `product_details` | every string of the response masked by the same rule, except `columns` / `fields` (metadata) |
| `comment`, `error` anywhere | masked |
| `events[]` | `user` removed, `user_id` kept, `comment` masked, `object` kept only with `object_type: Document.*` |
| `matched_users` | reduced to `[{id, type: "User"}]` when 1C sends ids, removed otherwise |
| a response that is not JSON | withheld (tool error) |

Error texts from 1C are not JSON and pass through as they are — keeping names out of them is
1C's part.

## Endpoint: Resolve refs (UUID → name, for OpsCore)

```
POST {base_url}/mcp/resolve/refs
Content-Type: application/json
X-MCP-Sub: <sub of the OpsCore account>
X-MCP-Scopes: mcp:resolve:refs
```

Turns references from the audit agent's reports back into names for people in OpsCore. Called
by the gate for `POST /{slug}/refs/resolve` (see `docs/api.md`); the gate has already checked
the key, the scope `mcp:resolve:refs` and that the account is **not** anonymous. 1C re-checks
the scope from `X-MCP-Scopes` and must refuse (`403`) when the calling account is anonymous.

Request:

```json
{"items": [
  {"type": "Catalog.Контрагенты", "id": "11111111-2222-4333-8444-555555555555"},
  {"type": "Document.ПриходнаяНакладная", "id": "99999999-8888-4777-8666-555555555555"},
  {"type": "User", "id": "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"}
]}
```

- `type` — the English metadata prefix as in `document_card` / `query` (`Catalog.`, `Document.`,
  `ChartOfAccounts.`, `ChartOfCharacteristicTypes.`, `ChartOfCalculationTypes.`, `ExchangePlan.`,
  `BusinessProcess.`, `Task.`) + metadata name, or `User` for an infobase user;
- `id` — UUID, lower case, 36 chars; up to 500 items, already de-duplicated by the gate.

Response `200`:

```json
{"items": [
  {"type": "Catalog.Контрагенты", "id": "11111111-2222-4333-8444-555555555555", "label": "ФОП …"},
  {"type": "Document.ПриходнаяНакладная", "id": "99999999-…", "label": "Прибуткова накладна №А-0042 (01.12.2026)"},
  {"type": "User", "id": "aaaaaaaa-…", "label": "Коваленко Ірина"}
]}
```

`label` — the object's presentation (`Представление`), for a user — its full name. An unknown
type, a missing object or an empty ref may be omitted or returned with `"found": false`; the
gate reports it to OpsCore as `found: false`. Do not fail the whole batch because of one bad item.
Group by type and read each type with one query (`ГДЕ Ссылка В (&Список)`).

## Tenant Header

If configured, the service sends a tenant header with each request:
```
X-Tenant: main
```

Header name and value are per-database settings; the header is sent only when **both** are set.

## Connection settings

There is no `onec:` block in the YAML config. Each 1C database is a row in the gateway's SQLite
`tenants` table, created and edited at `/admin` (changes apply without a restart):

| Field (`/admin` form) | Default | Meaning |
|-----------------------|---------|---------|
| `base_url` — Адрес базы | — (required) | Absolute `http`/`https` URL of the 1C HTTP service, without the trailing `/mcp` — the gate appends `/mcp/...` itself. |
| `username` — Пользователь | — (required) | Basic auth user. |
| `password` — Пароль | — (required for a new database) | Basic auth password; empty on edit keeps the current one. Stored in plain text. |
| `timeout_ms` — Таймаут | 8000 | `/mcp/resolve/*`, `/mcp/auth/*`, `/mcp/health`. |
| `report_timeout_ms` — Таймаут отчётов | 45000 | `/mcp/reports/*` and `/mcp/admin/*`. |
| `resolve_cache_ttl_sec` — TTL кэша резолвов | 600 | Gateway resolve cache, see below. `0` falls back to the default; a negative value disables the cache. |
| `tenant_header` / `default_tenant` | empty | Tenant header name and value; sent only when both are set. |

The same record also holds the gateway-side access settings (slug, name, enabled flag, static
MCP token, REST API token, dev access key, default / supported scopes); they do not change what
1C receives.

## Gateway resolve cache

The gate caches `/mcp/resolve/*` responses per database, so **changes in 1C catalogs (a new
customer, a renamed product, an archived warehouse) show up in resolve results only after the
TTL expires** (default 600 s, `resolve_cache_ttl_sec`; negative disables). Reports, admin
endpoints, `auth/*` and `health` are never cached here.

- Key: entity + `lowercase(trim(query))` + `limit`. Queries differing only in case or surrounding
  spaces share one entry, so 1C search must not depend on them.
- `include_groups=true` gets its own entry (customer, product, material, cost_article).
- `customer`, `product`, `warehouse` and `firm` are split by the caller's `sub`: production
  access and the allowed firm list are per account. Static-token mode has one shared entry.
- Anonymous accounts have entries of their own.
- No other split: `material`, `sales_channel`, `cash`, `cost_article` and `operation` are shared
  by all accounts. If the answer of one of them starts to depend on the caller, the gate's cache
  key has to be extended first.
- At most 10000 entries per database; beyond that entries are evicted at random.

---

## Endpoint: Resolve Customer

```
POST {base_url}/mcp/resolve/customer
Content-Type: application/json
```

### Request

```json
{
  "query": "Shatokhin",
  "limit": 10
}
```

| Field | Type | Description |
|-------|------|-------------|
| `query` | string | Search query (name, phone, etc.) |
| `limit` | integer | Maximum results to return |
| `include_groups` | boolean | Optional, sent only when `true`: also return catalog groups (folders). A group UUID passed to `filters.customer_ids` is applied `IN HIERARCHY`. |

### Response

```json
{
  "candidates": [
    {
      "id": "e5d7a8b2-1234-5678-9abc-def012345678",
      "label": "Shatokhin Andriy Petrovych",
      "phone": "+380501234567",
      "city": "Madrid",
      "archived": false
    },
    {
      "id": "f6e8b9c3-2345-6789-abcd-ef0123456789",
      "label": "Shatokhin Ivan Sergiyovych",
      "phone": "+380509876543",
      "city": "Kyiv",
      "archived": false
    }
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `candidates` | array | Yes | List of matching customers |
| `candidates[].id` | string | Yes | Customer GUID (unique identifier) |
| `candidates[].label` | string | Yes | Human-readable name for display |
| `candidates[].phone` | string | No | Phone number for disambiguation |
| `candidates[].city` | string | No | City for disambiguation |
| `candidates[].archived` | boolean | No | Whether customer is archived |
| `candidates[].price_type` | object | No | Default price type of the customer `{id,label}`; `null` when not set |

### Notes

- `label` should be human-readable for AI disambiguation
- Include distinguishing fields (phone, city, type) when available
- Return empty `candidates` array if no matches found
- Respect the `limit` parameter

---

## Endpoint: Resolve Warehouse

```
POST {base_url}/mcp/resolve/warehouse
Content-Type: application/json
```

### Request

```json
{
  "query": "Office",
  "limit": 10
}
```

| Field | Type | Description |
|-------|------|-------------|
| `query` | string | Search query (name or code) |
| `limit` | integer | Maximum results to return |

No `include_groups`. Production warehouses are returned only with
[production access](#production-access-дляпроизводства).

### Response

```json
{
  "candidates": [
    {
      "id": "a1b2c3d4-5678-90ab-cdef-123456789012",
      "label": "Office Warehouse",
      "code": "WH-OFFICE",
      "archived": false,
      "for_production": false
    },
    {
      "id": "b2c3d4e5-6789-01bc-def0-234567890123",
      "label": "Office Storage Room",
      "code": "WH-OFFICE-2",
      "archived": false,
      "for_production": false
    }
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `candidates` | array | Yes | List of matching warehouses |
| `candidates[].id` | string | Yes | Warehouse GUID |
| `candidates[].label` | string | Yes | Human-readable name |
| `candidates[].code` | string | No | Warehouse code |
| `candidates[].archived` | boolean | No | Whether warehouse is archived |
| `candidates[].for_production` | boolean | Yes | Production warehouse (реквизит `ДляПроизводства`). Always sent: `false` is a meaningful answer ("trading warehouse"). |

---

## Endpoint: Resolve Product

```
POST {base_url}/mcp/resolve/product
Content-Type: application/json
```

### Request

```json
{
  "query": "gel polish",
  "limit": 10
}
```

| Field | Type | Description |
|-------|------|-------------|
| `query` | string | Search query (product name or артикул) |
| `limit` | integer | Maximum results to return |
| `include_groups` | boolean | Optional, sent only when `true`: also return product groups (товарные группы). A group UUID passed to `filters.product_ids` is applied `IN HIERARCHY`. |

### Response

```json
{
  "candidates": [
    {
      "id": "p1q2r3s4-5678-90ab-cdef-123456789012",
      "label": "Gel polish No.42",
      "code": "GP-042",
      "unit": "шт",
      "archived": false,
      "is_group": false,
      "status": { "code": "active", "label": "Активна" },
      "status_changed_at": "2026-05-06",
      "markets": ["UA", "EU", "OTHER"],
      "eu_certification": { "code": "certified", "label": "Є" }
    }
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `candidates` | array | Yes | List of matching products |
| `candidates[].id` | string | Yes | Product GUID |
| `candidates[].label` | string | Yes | Human-readable name |
| `candidates[].code` | string | No | Артикул (product code) |
| `candidates[].unit` | string | No | Base unit of measure (БазоваяЕдиницаИзмерения) — the unit of stock / availability quantities |
| `candidates[].archived` | boolean | No | Whether product is archived |
| `candidates[].is_group` | boolean | Yes | The item is a catalog group (ЭтоГруппа), not a product. Appears only with `include_groups=true`, but always sent: `false` is meaningful. |
| `candidates[].status` | object | No | Lifecycle status `{code,label}`, see below |
| `candidates[].status_changed_at` | string | No | Date of the last status change (YYYY-MM-DD); empty when the status history has no record |
| `candidates[].markets` | array | No | Markets the product may be sold in: subset of `UA` \| `EU` \| `OTHER` |
| `candidates[].eu_certification` | object | No | EU certification `{code,label}`, see below |

### Product status attributes

1C derives them from the item card; the gate passes them through without interpreting. The codes
are part of the contract and never translated — the display text goes into `label`. All four
attributes are optional: a database without them omits the fields. The same attributes come from
`product_details`; the `status` codes are also the values of `filters.product_status`.

| Attribute | Code | Meaning |
|-----------|------|---------|
| `status` | `new` | New item |
| | `active` | Regular item; also when the status is not set |
| | `phasing_out` | Being withdrawn, still offered on the site |
| | `excluded` | Withdrawn, no longer offered on the site |
| `eu_certification` | `not_required` | Certification is not needed |
| | `certified` | Certified |
| | `in_process` | Needed but not obtained |

### Notes

- Если `query` похож на UUID и соответствует существующему товару — возвращается один кандидат с этим UUID, без полнотекстового поиска.
- Товары с пометкой `ДляПроизводства` возвращаются только учёткам с доступом к производству.

---

## Endpoint: Resolve Material

```
POST {base_url}/mcp/resolve/material
Content-Type: application/json
```

The counterpart of `resolve/product`: the same item catalog, but only items **with** the
`ДляПроизводства` flag (сырьё, комплектующие). Gated by `mcp:report:cost`; without production
access `resolve/product` never returns these items.

Request: `{query, limit, include_groups}` — same fields as Resolve Product.

Response:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `candidates[].id` | string | Yes | Material GUID |
| `candidates[].label` | string | Yes | Human-readable name |
| `candidates[].code` | string | No | Артикул |
| `candidates[].unit` | string | No | Unit the specification rates are expressed in |
| `candidates[].archived` | boolean | No | Whether the item is archived |

No status attributes — lifecycle, markets and certification do not apply to materials.

## Other resolvers

`/mcp/resolve/sales_channel`, `/mcp/resolve/cash`, `/mcp/resolve/cost_article`,
`/mcp/resolve/operation` take `{query, limit}`; `cost_article` additionally takes
`include_groups` (boolean, sent only when `true`). Candidates are `{id, label, archived}`, plus
`code` for `cash` and `cost_article`.

---

## Endpoint: Sales Report

```
POST {base_url}/mcp/reports/sales
Content-Type: application/json
```

### Request

```json
{
  "period": {
    "from": "2025-12-01",
    "to": "2025-12-31"
  },
  "filters": {
    "customer_ids": ["e5d7a8b2-1234-5678-9abc-def012345678"],
    "product_ids": ["p1q2r3s4-5678-90ab-cdef-123456789012"],
    "warehouse_ids": ["a1b2c3d4-5678-90ab-cdef-123456789012"]
  },
  "group_by": ["warehouse", "customer"],
  "measures": ["amount", "qty"],
  "top": 100,
  "sort": [
    {"field": "amount", "dir": "desc"}
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `period.from` | string | Yes | Start date (YYYY-MM-DD) |
| `period.to` | string | Yes | End date (YYYY-MM-DD) |
| `filters.customer_ids` | array | No | Filter by customer GUIDs. Leaf or group UUID — apply via `IN HIERARCHY` so a group matches everyone inside it. |
| `filters.product_ids` | array | No | Filter by product GUIDs. Leaf or product-group UUID, also `IN HIERARCHY`. This is what answers "sales of one SKU over time" — without it the report can only rank products, never restrict to one. |
| `filters.warehouse_ids` | array | No | Filter by warehouse GUIDs |
| `filters.firm_ids` | array | No | Filter by firm GUIDs (from `/mcp/resolve/firm`). Absent = all firms the key may see — see the firms section above. |
| `filters.sales_channel_ids` | array | No | Filter by sales channel GUIDs (from `/mcp/resolve/sales_channel`), `IN HIERARCHY` — a parent node (`B2B`) matches all descendant channels. |
| `filters.customer_cohort` | string | No | `new` \| `returning`. New = customer `ДатаСоздания` >= start of the month preceding `period.from`. Absent = both. |
| `filters.product_status` | array | No | Lifecycle status: subset of `new` \| `active` \| `phasing_out` \| `excluded` (same as in Stock Report). |
| `filters.price_type_ids` | array | No | Price types of the sales document (from `/mcp/reports/price_types`). A type closed to the key is refused with 403. |
| `group_by` | array | No | Grouping dimensions |
| `measures` | array | No | Measures to calculate |
| `top` | integer | No | Max rows to return |
| `sort` | array | No | Sort specification |
| `sort[].field` | string | - | Field to sort by |
| `sort[].dir` | string | - | `asc` or `desc` |

### Supported Values

**group_by:**
- `warehouse`, `customer`, `product`, `seller`, `sales_channel`, `firm`, `price_type`
- `day`, `week`, `month` - bucket by document date (ISO date strings `YYYY-MM-DD`)
- `cohort` - `new` / `returning` customers
- `product_group`, `customer_group` - parent group of the hierarchical catalog; dropped when
  combined with its leaf dimension (`product`, `customer`)

**measures:**
- `amount` - sales amount (sum)
- `qty` - quantity (sum)
- `receipts` - COUNT(DISTINCT document)
- `avg_check` - `amount / receipts`
- `customers` - COUNT(DISTINCT customer)
- `cost`, `profit` (`amount - cost`), `margin` (`profit / amount`, percent) - only for keys with
  `mcp:report:cost`; the gate removes them from the schema otherwise
- `list_amount`, `discount_amount`, `discount_pct` - only for keys with `mcp:report:prices`,
  removed the same way

Default: `group_by` = `warehouse`, `customer`; `measures` = `amount`, `qty`.

### Response

```json
{
  "columns": [
    {"name": "warehouse", "type": "ref"},
    {"name": "customer", "type": "ref"},
    {"name": "qty", "type": "number"},
    {"name": "amount", "type": "number"}
  ],
  "rows": [
    ["a1b2c3d4-5678-90ab-cdef-123456789012", "e5d7a8b2-1234-5678-9abc-def012345678", 15, 450.00],
    ["a1b2c3d4-5678-90ab-cdef-123456789012", "f6e8b9c3-2345-6789-abcd-ef0123456789", 8, 240.50]
  ],
  "totals": {
    "qty": 23,
    "amount": 690.50
  }
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `columns` | array | Yes | Column definitions |
| `columns[].name` | string | Yes | Column name |
| `columns[].type` | string | Yes | Column type |
| `rows` | array | Yes | Data rows |
| `totals` | object | No | Totals for measures |
| `period` | object | No | Effective period as parsed by 1C (`{from, to}`) |
| `date` | string | No | Effective balance date (stock-type reports) |
| `role` | string | No | Role in a settlements report (receivables / payables) |
| `applied_filters` | object | No | Echo of the filters actually applied (see Notes) |

`period` / `date` / `role` / `applied_filters` are kept by the gate for every typed report —
sales, stock, cash, receivables / payables, purchases — and passed through unchanged; their
inner shape is up to 1C. Passthrough reports return the 1C body as-is anyway.

### Column Types

- `ref` - reference (GUID)
- `number` - numeric value
- `string` - text value
- `date` - date value

### Notes

- Row values must match column order
- If `group_by` is empty, return aggregated totals only
- If `measures` is empty, include all available measures
- Apply `top` limit after sorting
- `totals` should contain sums for numeric measures
- Echo the applied filters in `applied_filters` — one key per supported filter
  (`customers`, `products`, `warehouses`, `firms`, …), each an array of `{id, label}`.
  This is how the caller tells a narrowed sample from a full one; see the filters section above

---

## Endpoint: Stock Report

```
POST {base_url}/mcp/reports/stock
Content-Type: application/json
```

### Request

```json
{
  "date": "2025-12-31",
  "filters": {
    "product_ids": ["p1q2r3s4-5678-90ab-cdef-123456789012"],
    "warehouse_ids": ["a1b2c3d4-5678-90ab-cdef-123456789012"],
    "product_status": ["excluded"]
  },
  "group_by": ["warehouse", "product"],
  "measures": ["qty", "amount"],
  "top": 100,
  "sort": [
    {"field": "qty", "dir": "desc"}
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `date` | string | No | Balance date (YYYY-MM-DD). Defaults to current moment on the 1C side. |
| `filters.product_ids` | array | No | Filter by product GUIDs |
| `filters.warehouse_ids` | array | No | Filter by warehouse GUIDs |
| `filters.firm_ids` | array | No | Filter by firm GUIDs (from `/mcp/resolve/firm`). Absent = all firms the key may see — see the firms section above. |
| `filters.product_status` | array | No | Фильтр по статусу ЖЦ: подмножество `new` \| `active` \| `phasing_out` \| `excluded`. Коды — «Product status attributes» выше. |
| `group_by` | array | No | Grouping dimensions |
| `measures` | array | No | Measures to calculate |
| `top` | integer | No | Max rows to return |
| `sort` | array | No | Sort specification |

### Supported Values

**group_by:** `warehouse`, `product`, `product_group`, `firm` (`product_group` is dropped when combined with `product`)
**measures:** `qty` (Количество), `amount` (Сумма — себестоимость партий, only for keys with `mcp:report:cost`); a database may add `min_qty`, `rec_qty`, `reserved_qty`, `free_qty` via `extra` in its capabilities profile

### Response

Same shape as Sales Report — `{columns, rows, totals}` plus `date` and `applied_filters`.

### Notes

- Goods and warehouses flagged `ДляПроизводства` are covered only with production access (see above).
- Default group_by is both `warehouse` and `product`; default measure is `qty` only.
- Resource fields map to virtual table balance fields: `qty` → `КоличествоBalance`, `amount` → `СуммаBalance`.

---

## Endpoint: Availability Report

Backs `availability_report` — out-of-stock days over a period, from a daily stock register.
Gated by `mcp:report:stock`; the gate returns the 1C response as-is.

```
POST {base_url}/mcp/reports/availability
Content-Type: application/json
```

```json
{
  "period": {"from": "2026-06-01", "to": "2026-06-30"},
  "filters": {"product_ids": ["..."], "warehouse_ids": ["..."], "firm_ids": ["..."]},
  "group_by": ["product", "week"],
  "measures": ["oos_days", "days", "availability_pct", "avg_qty"],
  "sort": [{"field": "oos_days", "dir": "desc"}],
  "top": 100
}
```

Argument reference: `availability_report` in `api.md`. Response:
`{columns, rows, totals, period, days, applied_filters}` — the Sales Report shape plus `days`, the
number of calendar days in the period. `totals` cover the whole selection, not only the `top` rows.

- `days` is counted by the calendar, not by register rows; `oos_days` = `days` − days in stock;
  `availability_pct` = (`days` − `oos_days`) / `days`.
- The selection is the product × warehouse pairs that have register rows in the period. An item
  never stocked, or at zero for the whole period, therefore does not appear.
- The report is only as good as the register: a gap in its history reads as out-of-stock days.
- A database whose daily register has no firm removes `firm_ids` / `firm` through
  `unsupported.availability_report` in its profile and answers 400 to them.

---

## Endpoint: Product Details

Backs `product_details` — status attributes for a list of products or groups. Gated by
`mcp:resolve`; the gate returns the 1C response as-is.

```
POST {base_url}/mcp/reports/product_details
Content-Type: application/json
```

```json
{ "product_ids": ["<uuid|group-uuid>", "..."], "fields": ["status", "markets"] }
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `product_ids` | array | Yes | Products or groups; groups are expanded `IN HIERARCHY`. At most 500 products are returned. |
| `fields` | array | No | Subset of the fields below; `id` is always returned. Absent = all. |

Response: `{"products": [{id, label, code, group{id,label}, status{code,label}, status_changed_at,
markets[], eu_certification{code,label}}]}` — codes as in «Product status attributes».

---

## Admin Endpoints

Administrative tools in two families:

- event-log analysis — `event_log`, `object_history`, `find_document` → `/mcp/admin/eventlog`,
  `/mcp/admin/find_document`, gated by **`mcp:admin:eventlog`**. The event log contains PII —
  grant this scope only to trusted accounts;
- reading the database's primary data — `document_card`, `register_records`, `catalog_item`,
  `jobs_status` → `/mcp/admin/{same name}`, gated by **`mcp:admin:data`**;
- arbitrary read-only query — `query` → `/mcp/admin/query`, gated by **`mcp:admin:query`**.
  It is not part of `mcp:admin:data`: a query reads any table, not one card or register.

The gate hides each tool from users without its scope (filtered out of `tools/list`) and
forwards the resolved scopes to 1C via the `X-MCP-Scopes` header, where the `/admin/{action}`
handler re-checks the scope (defense in depth).

All admin endpoints are **passthrough**: the gate sends the tool arguments as the request body
without repacking (only JSON objects / arrays that the model double-encoded as strings are
unwrapped), and returns the 1C response body to the model as-is. The fields below are therefore
the tool schema (`internal/mcp/tools.go`); 1C parses and validates them, and new response fields
need no gate change. The action segment of the path comes only from gate constants — it is never
taken from the caller. Admin endpoints use the report timeout (see Overview).

On the 1C side the export and document lookup run in **privileged mode**, so the service's
infobase user does **not** need the "event log" administrative right.

---

## Endpoint: Health & capabilities profile

```
GET {base_url}/mcp/health
```

Liveness plus the **capabilities profile**: a machine-readable description of which tools this
particular database implements and how it differs from the common contract. The gate reads it
and edits the tool list and schemas before showing them to the model.

**The tool set is opt-in.** The gate carries the full set of tools, but a database sees only the
tools it names in `tools.available`. A tool added to the gate later stays invisible to every
database until that database implements it and lists it. A database that publishes no profile
confirms nothing and gets no tools.

Why the profile lives in 1C and not in the tenant record: the differences are produced by the
accounting model of the database, and the code that relies on that model is the code that
knows about them. A list kept in the gate's settings would silently go stale on every change
made on the 1C side.

```json
{
  "status": "ok",
  "time": "2026-09-03T10:00:00",
  "capabilities": {
    "profile": "upp-1.3",
    "version": 2,
    "unsupported": {
      "cash_flow": { "filters": ["cost_article_ids"] },
      "stock_balance": { "filters": ["firm_ids", "product_status"], "group_by": ["firm"] },
      "specification_explode": { "params": ["matrix_id", "composition_type_id"] }
    },
    "extra": {
      "production_consumption": { "group_by": ["cost_article"] },
      "returns_report": { "group_by": ["order", "sale_document"], "filters": ["order_ids", "sale_document_ids"] }
    },
    "tools": { "available": ["resolve_customer", "resolve_product", "stock_balance", "sales_report", "cash_flow", "specification_explode", "production_consumption"] },
    "resolvers": { "always_empty": ["sales_channel", "material"] }
  }
}
```

| Field | Meaning |
|-------|---------|
| `profile` | Human-readable database identifier; logging only. |
| `version` | Version of the profile **structure**, not its contents. Current: `2`. An unknown version is not applied half-way — it is treated as "nothing confirmed". |
| `unsupported.<tool>` | Facets to remove from that tool's schema: `params`, `filters`, `group_by`, `measures`. Keys are **gate tool names** (`product_specification`), not 1C report types (`specification`). |
| `extra.<tool>` | Facets to add: things this database supports that the common schema does not declare — `group_by`, `measures`, `filters`. A silently hidden capability is the same mistake as a promised missing one, only quieter. An `extra` filter is always an **array of UUIDs** (like `customer_ids`); the profile carries only names, and the gate supplies the description if it knows the facet (`extraFacetNotes`), a generic one otherwise. A filter call is checked against the profiled schema: a filter declared nowhere — in the common schema or in `extra` — is rejected by the gate. |
| `tools.available` | **Gate tool names** this database implements. Everything else is dropped from `tools/list`, and a call to it is rejected by the gate without reaching 1C. |
| `resolvers.always_empty` | Entity names whose resolver always returns an empty list here. The tool is **kept** — it works, it just finds nothing — and its description gains a note. |

Both sides must move together: the profile and the 400s in 1C describe the same thing. The
refusals stay as the last line of defence — `health` may be unreachable, and then the call
must hit a clear error, not silence.

Gate behaviour depends on what 1C answered:

| 1C answer | Result |
|-----------|--------|
| Profile of a known version | Applied. |
| `health` without a profile, or an unknown version | Nothing is confirmed: no tools. Logged as `onec.capabilities.missing` / `version_mismatch`. |
| No answer (network, 5xx) | The last received profile stays in force. If none was ever received, the profile is unknown and the tool list is not narrowed — calls would hit the unavailable 1C anyway, and are checked against the profile once it arrives. Retried after 30 s (`onec.CapabilitiesRetryTTL`). |

The profile sharpens the tool surface; it is not an access control. Access is held by scopes and
by the checks inside 1C. A received profile is cached per tenant for 5 minutes
(`onec.CapabilitiesTTL`).

---

## Endpoint: Event Log

Backs both `event_log` and `object_history` — they POST to the same endpoint; 1C reads
whichever filter fields are present. `event_log` leads with `level` / `events` filtering
('errors today', 'postings today'), with `user` / `session` as optional filters; `object_history`
is the object-centric framing. Events are returned in chronological order (oldest first),
which is what you want when reconstructing a session trace up to an error.

```
POST {base_url}/mcp/admin/eventlog
Content-Type: application/json
```

### Request

```json
{
  "user": "Ivanov",
  "session": 1234,
  "level": ["error", "warning"],
  "events": ["_$Data$_.Post"],
  "object_type": "Document.ДокументОтгрузки",
  "object_id": "e5d7a8b2-1234-5678-9abc-def012345678",
  "period": { "from": "2026-06-01", "to": "2026-06-19" },
  "limit": 100
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user` | string | No | Substring of the infobase user login / full name; resolved to all matching users' UUIDs, events are then filtered strictly by those UUIDs. If none match, an empty result with a `note` is returned (not the whole log). |
| `session` | integer | No | Session number — pull the full action trace of one session (e.g. the one in which an error occurred). |
| `level` | array | No | `error` / `warning` / `information` / `note`. Omit for all levels. |
| `events` | array | No | Technical event names: `_$Data$_.New`, `_$Data$_.Update`, `_$Data$_.Post`, `_$Data$_.Unpost`, `_$Data$_.Delete`, `_$Session$_.Start`, … |
| `object_type` | string | No | Full metadata name (`Document.<Name>` / `Catalog.<Name>`). With `object_id` → the specific object; alone → all objects of that type. |
| `object_id` | string | No | UUID of a specific object (used together with `object_type`). |
| `period.from` / `period.to` | string | No | Window: `YYYY-MM-DD` or `YYYY-MM-DDTHH:MM:SS`; a date with no time as `to` means end of that day. Defaults to the current day. |
| `limit` | integer | No | Max events (default 100, max 500). If exceeded, the earliest events in the window are returned — narrow the period or add filters. |

### Response

```json
{
  "period": { "from": "2026-06-01T00:00:00", "to": "2026-06-19T23:59:59" },
  "count": 1,
  "events": [
    {
      "date": "2026-06-18T14:03:21",
      "level": "error",
      "user": "Ivanov Petro",
      "user_id": "c3d4e5f6-3456-7890-abcd-ef0123456789",
      "event": "_$Data$_.Post",
      "event_presentation": "Проведение",
      "comment": "Не удалось провести документ: ...",
      "metadata": "Документ отгрузки",
      "object": "Отгрузка 00-000123 от 18.06.2026",
      "session": 1234,
      "transaction_status": "RolledBack",
      "computer": "POS-01"
    }
  ],
  "matched_users": ["Ivanov Petro"]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `period` | object | Effective window (ISO 8601). |
| `count` | integer | Number of events returned. |
| `events` | array | Log records, chronological (oldest first). |
| `events[].user` / `user_id` | string | Author of the event and their IB-user UUID (the id the log stores as the author). In anonymous mode — `user_id` only. |
| `events[].event` | string | Technical event name (e.g. `_$Data$_.Post`). |
| `events[].event_presentation` | string | Human-readable action (Создание / Изменение / Проведение / Отмена проведения / Удаление). |
| `events[].object` | string | Presentation of the affected data. |
| `events[].object_type` / `object_id` | string | Full metadata name (`Document.<Name>`, `Catalog.<Name>`) and UUID of the affected data, when it is a reference. Needed for anonymous mode: the gate keeps `object` only for documents. |
| `matched_users` | array | Present only when `user` was given — the users the filter matched. |
| `note` | string | Present when nothing matched (e.g. unknown user). |

---

## Endpoint: Find Document

Backs `find_document` — resolves a document to its UUID so it can be audited via the event-log
endpoint (`object_type` + `object_id`).

```
POST {base_url}/mcp/admin/find_document
Content-Type: application/json
```

### Request

```json
{
  "doc_type": "ДокументОтгрузки",
  "number": "000123",
  "period": { "from": "2026-06-01", "to": "2026-06-19" },
  "limit": 20
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `doc_type` | string | Yes | Document metadata name (`ДокументОтгрузки`); the `Document.` prefix is optional. Validated against `Metadata.Documents` on the 1C side. |
| `number` | string | No\* | Document number or a substring of it. |
| `period.from` / `period.to` | string | No\* | Date window (YYYY-MM-DD). |
| `limit` | integer | No | Max candidates (default 20, max 100). |

\* At least one of `number` or `period` is required — otherwise the whole document flow would be returned.

### Response

```json
{
  "doc_type": "Document.ДокументОтгрузки",
  "candidates": [
    {
      "id": "e5d7a8b2-1234-5678-9abc-def012345678",
      "object_type": "Document.ДокументОтгрузки",
      "number": "00-000123",
      "date": "2026-06-18T14:03:00",
      "posted": true,
      "deletion_mark": false,
      "presentation": "Отгрузка 00-000123 от 18.06.2026"
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `doc_type` | string | Normalized full type name. |
| `candidates[].id` | string | Document UUID — pass as `object_id` to the event-log endpoint. |
| `candidates[].object_type` | string | Ready-to-use `object_type` for the event-log endpoint. |
| `candidates[].number` / `date` | string | Document number and date (ISO 8601). |
| `candidates[].posted` | boolean | Whether the document is posted (Проведен). |
| `candidates[].deletion_mark` | boolean | Deletion mark. |

---

## Endpoint: Document Card

Backs `document_card` — the full card of one document. Gated by `mcp:admin:data`.

```
POST {base_url}/mcp/admin/document_card
Content-Type: application/json
```

### Request

```json
{
  "doc_type": "РасходнаяНакладная",
  "number": "000123",
  "period": { "from": "2026-06-01", "to": "2026-06-19" },
  "tables": ["Товары"],
  "table_rows": 50,
  "movements": true,
  "related": true
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `doc_type` | string | Yes | Document metadata name; the `Document.` prefix is optional. |
| `id` | string | No\* | Document UUID (from `find_document` or a report's document dimension). Preferred. |
| `number` | string | No\* | Document number or a substring of it, when the UUID is unknown. |
| `period.from` / `period.to` | string | No | Date window (YYYY-MM-DD) narrowing the search by number. |
| `tables` | `true` \| array | No | `true` = all tabular sections, or an array of section names. Absent = header only. |
| `table_rows` | integer | No | Max rows per tabular section (default 50, max 500). |
| `movements` | boolean | No | Add the per-register summary of this document's postings. |
| `related` | boolean | No | Add documents whose `ДокументОснование` points at this one. |

\* Identify the document by `id` or by `number`. An ambiguous number must be refused with the
list of candidates and their ids.

### Response

`{id, object_type, presentation, header{number, date, posted, deletion_mark}, attributes{...}}`,
plus `tables` / `movements` / `related` when asked.

- `attributes` — every header attribute of the document type under its 1C name; references as
  `{id, label, type}`. String attributes whose name looks like a secret (password, token, key)
  are masked.
- `movements` — per register: record count and summed resources; for balance registers receipt
  and expense are netted.

---

## Endpoint: Register Records

Backs `register_records` — raw records of one information or accumulation register under a
filter, not aggregates. Gated by `mcp:admin:data`.

```
POST {base_url}/mcp/admin/register_records
Content-Type: application/json
```

### Request

```json
{
  "register": "ДанныеТТН",
  "filter": { "Документ": "e5d7a8b2-1234-5678-9abc-def012345678" },
  "period": { "from": "2026-06-01", "to": "2026-06-19" },
  "limit": 50,
  "order": "desc"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `register` | string | Yes | Register metadata name; the `InformationRegister.` / `AccumulationRegister.` prefix is needed only when the name exists in both. |
| `filter` | object | No | Field name (dimension, resource or attribute) → value: a plain string / number / boolean for simple types, a UUID for a single-type reference, the **value name** for an enum, `{"type":"Document.X","id":"<uuid>"}` for a composite type. An unknown field name must be refused (400), not ignored. |
| `period.from` / `period.to` | string | No | Window on the `Period` field (YYYY-MM-DD), periodic registers only. |
| `limit` | integer | No | Max records (default 50, max 500). |
| `order` | string | No | By `Period`: `desc` (default, newest first) or `asc`. |

### Response

`{register, periodic, fields[], count, truncated, records[]}` — every field of each record
(Period, Recorder, dimensions, resources, attributes), references as `{id, label, type}`.

---

## Endpoint: Catalog Item

Backs `catalog_item` — the full card of one catalog item. Gated by `mcp:admin:data`.

```
POST {base_url}/mcp/admin/catalog_item
Content-Type: application/json
```

### Request

```json
{
  "catalog": "Склады",
  "name": "Office",
  "tables": true,
  "table_rows": 50
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `catalog` | string | Yes | Catalog metadata name; the `Catalog.` prefix is optional. |
| `id` | string | No\* | Item UUID (from `resolve_*`). Preferred. |
| `code` | string | No\* | Item code, exact match. |
| `name` | string | No\* | Item description or a substring of it. |
| `tables` | `true` \| array | No | `true` = all tabular sections, or an array of section names. |
| `table_rows` | integer | No | Max rows per tabular section (default 50, max 500). |

\* Identify the item by `id`, `code` or `name`. An ambiguous name must be refused with the
candidates and their ids.

### Response

`{id, object_type, presentation, header{...}, attributes{...}}`, plus `tables` when asked:
code, description, parent, owner and deletion mark in the header, every attribute as stored,
references as `{id, label, type}`. String attributes whose name looks like a secret are masked;
catalogs that hold nothing but credentials must not be readable at all.

---

## Endpoint: Jobs Status

Backs `jobs_status` — state of the scheduled jobs (регламентные задания). Gated by
`mcp:admin:data`.

```
POST {base_url}/mcp/admin/jobs_status
Content-Type: application/json
```

### Request

```json
{ "name": "Фискализация", "runs": true, "runs_limit": 3 }
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | No | Substring of the job name, synonym or description. Absent = all jobs. |
| `runs` | boolean | No | Include the last runs of each job (default `true`). |
| `runs_limit` | integer | No | Runs per job (default 3, max 20). |

### Response

`{count, jobs[{name, synonym, description, method, use, key, schedule, runs[{begin, end, state, error}]}]}`.
`use` is the enabled flag stored in the infobase. An empty `runs` list means the platform's run
history holds nothing, not that the job never ran.

---

## Endpoint: Query

Backs `query` — an arbitrary query in the 1C query language. Gated by `mcp:admin:query`. Runs in
privileged mode like the other admin endpoints; the access boundary is the OAuth scope. The query
language itself only reads data. Unlike the other admin endpoints the gate does not forward the
arguments as-is: it builds the body below, clamps `limit` to 10000 and never touches the query
text. Timeout: 120 s.

```
POST {base_url}/mcp/admin/query
Content-Type: application/json
```

### Request

```json
{
  "query": "ВЫБРАТЬ К.Ссылка, К.Наименование ИЗ Справочник.Контрагенты КАК К ГДЕ К.Наименование ПОДОБНО &Маска",
  "params": {
    "Маска": "%?%",
    "Контрагент": {"type": "Справочник.Контрагенты", "id": "<GUID>"},
    "Начало": "2026-11-01T00:00:00",
    "Вид": {"type": "Перечисление.ВидДвиженияДенег", "value": "Приход"}
  },
  "limit": 1000
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `query` | string | Yes | Query text. A batch (`;`, temporary tables) is allowed; the result of its last query is returned. |
| `params` | object | No | Name (without `&`) → value: string, number, boolean, date (ISO string without zone, database local time), reference `{type,id}`, enum value `{type,value}`, or an array of these (for `В (&Список)`). |
| `limit` | integer | No | Rows to return, default 1000, max 10000. Rows are read with `Выбрать()` up to `limit`; the query text is not rewritten. |

### Response

```json
{
  "columns": [{"name": "Ссылка", "types": ["Catalog.Контрагенты"]}, {"name": "Наименование", "types": ["Строка"]}],
  "rows": [[{"id": "<GUID>", "label": "…", "type": "Catalog.Контрагенты"}, "…"]],
  "count": 1,
  "truncated": false,
  "elapsed_ms": 123
}
```

Values are rendered by `MCP.RenderAny`: a reference is `{id,label,type}` with the English metadata
prefix (`Catalog.Контрагенты`, as in `document_card`), an enum value `{label,type}` (label is the
value's presentation), a date as stored (no zone conversion). `columns[].types` holds metadata
names for references and the type presentation for primitives (`Строка`, `Число`, `Дата`, `Null`).
Params accept both `Справочник.` and `Catalog.` prefixes. `truncated` is `true` when the query has more rows than
`limit`.

Errors: `400 {"error": "<1C error text: syntax or execution>"}` (the gate passes the text to the
model as a tool error), `403` when the key lacks the scope.

---

## Error Handling

1C should return appropriate HTTP status codes:

| Status | Description |
|--------|-------------|
| 200 | Success |
| 400 | Bad request (invalid parameters) |
| 401 | Unauthorized (invalid credentials) |
| 500 | Internal server error |

Error response format (optional):
```json
{
  "error": "error_code",
  "message": "Human-readable error description"
}
```

---

## Example 1C Implementation (Pseudocode)

```bsl
// HTTP Service: mcp

// Method: POST /mcp/resolve/customer
Function ResolveCustomer(Request)
    Query = Request.Body.query;
    Limit = Request.Body.limit;

    Selection = Catalogs.Customers.Select();
    Selection.Filter("Description LIKE %Query%");
    Selection.Top(Limit);

    Candidates = New Array;
    While Selection.Next() Do
        Candidate = New Structure;
        Candidate.Insert("id", String(Selection.Ref.UUID()));
        Candidate.Insert("label", Selection.Description);
        Candidate.Insert("phone", Selection.Phone);
        Candidate.Insert("city", Selection.City);
        Candidate.Insert("archived", Selection.DeletionMark);
        Candidates.Add(Candidate);
    EndDo;

    Response = New Structure("candidates", Candidates);
    Return HTTPResponse(200, JSON(Response));
EndFunction

// Method: POST /mcp/resolve/warehouse
Function ResolveWarehouse(Request)
    // Similar to ResolveCustomer
EndFunction

// Method: POST /mcp/reports/sales
Function SalesReport(Request)
    Period = Request.Body.period;
    Filters = Request.Body.filters;
    GroupBy = Request.Body.group_by;

    // Build and execute query based on parameters
    // Return columns, rows, totals
EndFunction
```
