# API Reference

## Paths

Every endpoint below except `/health` and `/admin/*` is scoped to a 1C database
and lives under that database's slug — `/{slug}/resolve/customer`,
`/{slug}/reports/sales`, `/{slug}/mcp`. Databases are created in the admin UI
(see [OAuth Setup & Admin Guide](oauth-setup.md)); an unknown, disabled, or
misspelled slug returns 404.

For brevity the sections below write the paths without the `/{slug}` prefix.

## Authentication

### REST API (`/{slug}/resolve/*`, `/{slug}/reports/*`)

Protected endpoints require Bearer token authentication:

```
Authorization: Bearer <api-token>
```

The token is the database's own API token, set in `/admin`. A database without
one does not expose REST endpoints at all.

### MCP Endpoint (`/{slug}/mcp`)

OAuth 2.0 is the primary authentication. LLM clients register dynamically,
obtain a per-user access token, and the token's granted scopes drive tool access:

```
Authorization: Bearer <oauth-access-token>
```

Each database runs its own authorization server, and tokens are bound to that
database's audience — a token issued for one slug is rejected on another.

When `oauth.enabled = false`, the endpoint falls back to the database's static
MCP token, set in `/admin` — intended only for local development and `curl`
tests:

```
Authorization: Bearer <mcp-token>
```

A database with neither OAuth nor a static token gets no MCP route, rather than
an unauthenticated one.

### Anonymous mode

An account flagged «анонимно» in 1C (`MCP_Accounts`, used by the audit agent) gets every tool
response without catalog names and user names: references to catalogs come back as
`{id, type}`, users as `user_id` (infobase user UUID), free text as `<text:N>`. Documents
(number + date), enum values, metadata, amounts and dates are kept; the database's classifiers
listed in `/admin` («Режим «без имён»») keep their names too. The flag lives in the token, not
in its scope — a narrower `scope` does not lift it. Rules: `docs/onec-integration.md`,
«Anonymous mode».

### Refs resolve (`/{slug}/refs/resolve`)

Authenticated with an **MCP key** of a 1C account (not an OAuth token, not the API token):

```
Authorization: Bearer <MCP key>
```

The key is checked against 1C (`/mcp/auth/verify`, cached 5 min). The account needs the scope
`mcp:resolve:refs` and must not be anonymous. Rate-limited per IP (`oauth.rate_limit.refs_per_minute`,
default 60).
Exists only when OAuth is on.

---

## REST API Endpoints

### Health Check (No Auth Required)

```
GET /health
```

**Response:**
```json
{"status": "ok"}
```

---

### Resolve Customer

Search customers by free-text query for disambiguation.

```
POST /resolve/customer
Content-Type: application/json
```

**Request:**
```json
{
  "query": "Shatokhin",
  "limit": 10
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `query` | string | Yes | Search query (name, phone, etc.) |
| `limit` | integer | No | Max results (default: 10, max: `limits.resolve_limit`) |

**Response:**
```json
{
  "candidates": [
    {
      "id": "GUID-1",
      "label": "Shatokhin Andriy Petrovych",
      "phone": "+380501234567",
      "city": "Madrid",
      "archived": false
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `candidates` | array | List of matching customers |
| `candidates[].id` | string | Customer GUID |
| `candidates[].label` | string | Human-readable name |
| `candidates[].phone` | string | Phone number (optional) |
| `candidates[].city` | string | City (optional) |
| `candidates[].archived` | boolean | Archive status |

---

### Resolve Warehouse

Search warehouses by name or code for disambiguation.

```
POST /resolve/warehouse
Content-Type: application/json
```

**Request:**
```json
{
  "query": "Office",
  "limit": 10
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `query` | string | Yes | Search query (name or code) |
| `limit` | integer | No | Max results (default: 10, max: `limits.resolve_limit`) |

**Response:**
```json
{
  "candidates": [
    {
      "id": "W-GUID-1",
      "label": "Office Warehouse",
      "code": "WH-OFFICE",
      "archived": false
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `candidates` | array | List of matching warehouses |
| `candidates[].id` | string | Warehouse GUID |
| `candidates[].label` | string | Human-readable name |
| `candidates[].code` | string | Warehouse code (optional) |
| `candidates[].archived` | boolean | Archive status |

> The MCP tool `resolve_warehouse` additionally returns `for_production` (production warehouse —
> материалы списываются / продукция приходуется); see [Production Tools](#production-tools-bills-of-materials--manufacturing).
> The REST form does not carry it.

---

### Resolve Product

Search products by name or артикул (code) for disambiguation. Passing a UUID directly returns that product without searching.

```
POST /resolve/product
Content-Type: application/json
```

**Request:**
```json
{
  "query": "gel polish",
  "limit": 10
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `query` | string | Yes | Search query (product name or артикул) |
| `limit` | integer | No | Max results (default: 10, max: `limits.resolve_limit`) |

**Response:**
```json
{
  "candidates": [
    {
      "id": "P-GUID-1",
      "label": "Gel polish No.42",
      "code": "GP-042",
      "unit": "pcs",
      "archived": false,
      "is_group": false
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `candidates` | array | List of matching products |
| `candidates[].id` | string | Product GUID |
| `candidates[].label` | string | Human-readable name |
| `candidates[].code` | string | Артикул (optional) |
| `candidates[].unit` | string | Base unit of measure (optional) |
| `candidates[].archived` | boolean | Archive status |
| `candidates[].is_group` | boolean | Catalog group (folder) rather than a product |

> The REST form never searches groups and does not return lifecycle fields. The MCP tool
> `resolve_product` accepts `include_groups` and additionally returns `status`,
> `status_changed_at`, `markets` and `eu_certification` — see
> [Sales & Stock Tools](#sales--stock-tools).

---

### Resolve Sales Channel

Search sales channels by name for disambiguation.

```
POST /resolve/sales_channel
Content-Type: application/json
```

**Request:**
```json
{
  "query": "B2B",
  "limit": 10
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `query` | string | Yes | Search query (channel name) |
| `limit` | integer | No | Max results (default: 10, max: `limits.resolve_limit`) |

**Response:**
```json
{
  "candidates": [
    {
      "id": "SC-GUID-1",
      "label": "B2B Online",
      "archived": false
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `candidates` | array | List of matching sales channels |
| `candidates[].id` | string | Sales channel GUID |
| `candidates[].label` | string | Human-readable name |
| `candidates[].archived` | boolean | Archive status |

---

### Sales Report

Get sales report with filters, grouping, and sorting.

```
POST /reports/sales
Content-Type: application/json
```

**Request:**
```json
{
  "period": {
    "from": "2025-12-01",
    "to": "2025-12-31"
  },
  "filters": {
    "customer_ids": ["GUID-1"],
    "warehouse_ids": ["W-GUID-1"]
  },
  "group_by": ["warehouse"],
  "measures": ["amount", "qty"],
  "top": 50,
  "sort": [{"field": "amount", "dir": "desc"}]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `period.from` | string | Yes | Start date (YYYY-MM-DD) |
| `period.to` | string | Yes | End date (YYYY-MM-DD) |
| `filters.customer_ids` | array | No | Filter by customer GUIDs (leaf or group — IN HIERARCHY) |
| `filters.warehouse_ids` | array | No | Filter by warehouse GUIDs |
| `filters.sales_channel_ids` | array | No | Filter by sales channel GUIDs (leaf or parent node — IN HIERARCHY) |
| `group_by` | array | No | Grouping: `customer`, `warehouse`, `product`, `seller`, `sales_channel`, `day`, `week`, `month`, `cohort`, `product_group`, `customer_group`. Any other value is a 400 `validation_error`. |
| `measures` | array | No | Measures: `amount`, `qty`, `receipts`, `avg_check`, `customers`. Any other value is a 400 `validation_error`. |
| `top` | integer | No | Limit rows (max: `limits.max_rows`) |
| `sort` | array | No | Sort order |
| `sort[].field` | string | - | Field name |
| `sort[].dir` | string | - | Direction: `asc`, `desc` |

> Filtering by product (`product_ids`), firm (`firm_ids`), cohort and lifecycle status, the `firm`
> dimension and the `cost` / `profit` / `margin` measures exist only in the MCP tool
> `sales_report`; the REST body has no such keys.

**Response:**
```json
{
  "columns": [
    {"name": "warehouse", "type": "ref"},
    {"name": "qty", "type": "number"},
    {"name": "amount", "type": "number"}
  ],
  "rows": [
    ["W-GUID-1", 12, 340.50]
  ],
  "totals": {
    "qty": 12,
    "amount": 340.50
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| `columns` | array | Column definitions |
| `columns[].name` | string | Column name |
| `columns[].type` | string | Column type: `ref`, `number`, `string` |
| `rows` | array | Data rows (values match column order) |
| `totals` | object | Totals by measure (optional) |

---

### Stock Report

Get product stock balance as of a given date with filters, grouping, and sorting.

```
POST /reports/stock
Content-Type: application/json
```

**Request:**
```json
{
  "date": "2025-12-31",
  "filters": {
    "product_ids": ["P-GUID-1"],
    "warehouse_ids": ["W-GUID-1"]
  },
  "group_by": ["warehouse", "product"],
  "measures": ["qty"],
  "top": 50,
  "sort": [{"field": "qty", "dir": "desc"}]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `date` | string | No | Balance date (YYYY-MM-DD). Defaults to current moment. |
| `filters.product_ids` | array | No | Filter by product GUIDs |
| `filters.warehouse_ids` | array | No | Filter by warehouse GUIDs |
| `group_by` | array | No | Grouping: `warehouse`, `product`, `product_group` (default: `warehouse`, `product`). Any other value is a 400 `validation_error`. |
| `measures` | array | No | Measures: `qty`, `amount` (default: `qty`). Any other value is a 400 `validation_error`. |
| `top` | integer | No | Limit rows (max: `limits.max_rows`) |
| `sort` | array | No | Sort order (only fields from selected group_by/measures are honored) |

**Response:** same shape as `/reports/sales` — `columns`, `rows`, `totals`.

---

### Refs Resolve (UUID → name)

Batch-resolves references to their presentations. Made for OpsCore, which shows people the
names behind the UUIDs in the audit agent's reports (the agent itself never sees them).
Auth: MCP key of an account with `mcp:resolve:refs` (see Authentication); an anonymous account
is always refused.

```
POST /{slug}/refs/resolve
Authorization: Bearer <MCP key>
Content-Type: application/json
```

**Request:**
```json
{"items": [
  {"type": "Catalog.Контрагенты", "id": "11111111-2222-4333-8444-555555555555"},
  {"type": "Document.ПриходнаяНакладная", "id": "99999999-8888-4777-8666-555555555555"},
  {"type": "User", "id": "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"}
]}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `items[].type` | string | Yes | `Catalog.<Name>`, `Document.<Name>`, `ChartOfAccounts.`, `ChartOfCharacteristicTypes.`, `ChartOfCalculationTypes.`, `ExchangePlan.`, `BusinessProcess.`, `Task.` + name — exactly the `type` the tools return; or `User` for an infobase user (`user_id` of the event log). |
| `items[].id` | string | Yes | UUID, 36 chars with dashes, no braces; case-insensitive. |

1–500 items; duplicates are collapsed. The reference format in the agent's Markdown,
`<type>:<id>` (`Catalog.Контрагенты:11111111-…`, `User:aaaaaaaa-…`), splits on the last `:`
into exactly these two fields.

**Response:** one item per distinct requested ref, in request order:

```json
{"items": [
  {"type": "Catalog.Контрагенты", "id": "11111111-2222-4333-8444-555555555555", "label": "ФОП …", "found": true},
  {"type": "Document.ПриходнаяНакладная", "id": "99999999-8888-4777-8666-555555555555", "label": "Прибуткова накладна №А-0042 (01.12.2026)", "found": true},
  {"type": "User", "id": "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee", "label": "", "found": false}
]}
```

Not cached by the gate — cache on the caller's side. Errors: `400 invalid_request` (format,
empty, over 500), `401 unauthorized` (missing or rejected key), `403 forbidden` (no scope or
anonymous account), `503 onec_unavailable` (key check could not reach 1C — retry),
`502 onec_error` (1C failed the lookup).

---

## MCP Endpoint (JSON-RPC 2.0)

```
POST /mcp
Content-Type: application/json
Authorization: Bearer <token>
```

### Initialize

Get server info and capabilities.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "method": "initialize",
  "id": 1
}
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "protocolVersion": "2024-11-05",
    "serverInfo": {
      "name": "mcp-sales-mvp",
      "version": "1.0.0"
    },
    "capabilities": {
      "tools": {}
    }
  },
  "id": 1
}
```

---

### List Tools

Get available tools and their JSON schemas.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "method": "tools/list",
  "id": 2
}
```

**Response:**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "tools": [
      {
        "name": "resolve_customer",
        "description": "Search customers by name, phone, or other identifying information...",
        "inputSchema": { ... }
      },
      {
        "name": "resolve_warehouse",
        "description": "Search warehouses by name or code...",
        "inputSchema": { ... }
      },
      {
        "name": "resolve_product",
        "description": "Search products by name or артикул...",
        "inputSchema": { ... }
      },
      {
        "name": "sales_report",
        "description": "Get sales report for a specified period...",
        "inputSchema": { ... }
      },
      {
        "name": "stock_balance",
        "description": "Get product stock balance as of a given date...",
        "inputSchema": { ... }
      },
      {
        "name": "cash_balance",
        "description": "Cash-on-hand balance from ДеньгиВКассе as of a date, by cash desk...",
        "inputSchema": { ... }
      },
      {
        "name": "cash_flow",
        "description": "Cash flow (turnovers) from ДвижениеДенежныхСредств for a period...",
        "inputSchema": { ... }
      },
      {
        "name": "receivables_balance",
        "description": "Accounts-receivable balances from customers (ДЗ / advances), expanded...",
        "inputSchema": { ... }
      },
      {
        "name": "payables_balance",
        "description": "Accounts-payable balances to suppliers (КЗ / advances), expanded...",
        "inputSchema": { ... }
      },
      {
        "name": "purchases_report",
        "description": "Goods-purchase turnover from ПриходнаяНакладная, net of returns, incl. VAT...",
        "inputSchema": { ... }
      },
      {
        "name": "returns_report",
        "description": "Customer returns for a period — what came back, from whom, where and why...",
        "inputSchema": { ... }
      },
      {
        "name": "event_log",
        "description": "Read the 1C event log (журнал регистрации): errors/events for a period by level or type...",
        "inputSchema": { ... }
      },
      {
        "name": "object_history",
        "description": "Event log for a specific object or type — who created/changed/posted/deleted it...",
        "inputSchema": { ... }
      },
      {
        "name": "find_document",
        "description": "Find a document by type+number+date, returns its UUID for object_history...",
        "inputSchema": { ... }
      }
    ]
  },
  "id": 2
}
```

> The list above is abbreviated; every tool is described in the sections below. The set actually
> returned by `tools/list` is narrowed twice:
>
> 1. **By the caller's OAuth scopes** (when OAuth is enabled): a tool is shown only if its
>    required scope is granted. So `event_log`, `object_history` and `find_document` appear only
>    for tokens carrying `mcp:admin:eventlog`, the data tools (`document_card`,
>    `register_records`, `catalog_item`, `jobs_status`) only for `mcp:admin:data`, `query` only
>    for `mcp:admin:query`. Without `mcp:report:cost` the cost-valued measures are also stripped from the schemas:
>    `sales_report` `cost` / `profit` / `margin`, `stock_balance` `amount`, `stock_turnover`
>    `amount_in` / `amount_out` / `amount_net`, `goods_in_transit`
>    `amount` / `amount_in_currency`; without `mcp:report:prices` — `sales_report` `list_amount` /
>    `discount_amount` / `discount_pct`. With the static MCP token there is no scope filtering.
> 2. **By the database's capabilities profile** (published by 1C in `GET /mcp/health`, see
>    `onec-integration.md`): only tools the database lists in `tools.available` are returned, and
>    their schemas are edited to what the database supports — unsupported params, filters,
>    `group_by` values and measures are cut, profile-only facets (`extra`) are added, and a
>    resolver that always comes back empty in this database gets a note in its description.
>    While 1C has never answered, the profile is unknown and the list is not narrowed.
>
> `tools/call` applies the same checks: a tool outside the caller's scopes, a tool the profile
> does not confirm (`tool "<name>" is not available in this database`) or a cost measure requested
> without `mcp:report:cost` (`permission denied: measures [...] require scope "mcp:report:cost"`)
> is refused with an `isError` result before 1C is called.

---

### Call Tool

Execute a tool with arguments.

**Request:**
```json
{
  "jsonrpc": "2.0",
  "method": "tools/call",
  "params": {
    "name": "resolve_customer",
    "arguments": {
      "query": "Shatokhin",
      "limit": 5
    }
  },
  "id": 3
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `params.name` | string | Yes | Tool name |
| `params.arguments` | object | No | Tool-specific arguments |

**Response (success):**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"candidates\":[...]}"
      }
    ]
  },
  "id": 3
}
```

**Response (error):**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Error message..."
      }
    ],
    "isError": true
  },
  "id": 3
}
```

---

## Sales & Stock Tools

Resolvers are gated by **`mcp:resolve`**, sales tools by **`mcp:report:sales`**, stock tools by
**`mcp:report:stock`**. Report results come in `content[].text` as the standard envelope
`{columns, rows, totals}` (plus `period` / `applied_filters` where 1C echoes them); reference
cells come back as `{id,label}` objects. For every report `sort.field` must be one of the
selected `group_by` dimensions or `measures`, otherwise the entry is ignored.

### `resolve_customer` / `resolve_warehouse` / `resolve_product` / `resolve_sales_channel`

The MCP forms of the REST resolvers above.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `query` | string | Yes | Search query. `resolve_product` also looks up a UUID directly. |
| `limit` | integer | No | Max candidates (default 10, max `limits.resolve_limit`). |
| `include_groups` | boolean | No | `resolve_customer` / `resolve_product` only: also return catalog groups (folders). A group UUID passed into a report's `customer_ids` / `product_ids` is applied via IN HIERARCHY. |

Responses:

- `resolve_customer` — `{"candidates":[{"id","label","phone","city","archived","price_type"}]}`;
- `resolve_warehouse` — `{"candidates":[{"id","label","code","archived","for_production"}]}`;
  production warehouses are returned only to keys with production access (see Production Tools);
- `resolve_product` — `{"candidates":[{"id","label","code","unit","archived","is_group", …}]}`
  plus lifecycle fields: `status` `{code,label}` (`new`/`active`/`phasing_out`/`excluded`),
  `status_changed_at` (date), `markets` (subset of `UA`/`EU`/`OTHER`), `eu_certification`
  `{code,label}` (`certified`/`in_process`/`not_required`). They let a report separate an expected
  sales drop (product phased out / withdrawn from a market) from an anomaly. Codes:
  `onec-integration.md`, «Product status attributes»;
- `resolve_sales_channel` — `{"candidates":[{"id","label","archived"}]}`. The catalog is
  hierarchical: parent nodes (`B2B`, `B2C`) and their children both come back; a parent UUID in
  `sales_report.filters.sales_channel_ids` aggregates over all descendants.

### `product_details`

Batch lifecycle/status attributes for many products or product groups in one call — instead of
calling `resolve_product` per item. Requires **`mcp:resolve`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `product_ids` | array | Yes | Product or group UUIDs (from `resolve_product`). Groups are expanded via IN HIERARCHY; up to 500 products are returned. |
| `fields` | array | No | Subset of `label`, `code`, `group`, `status`, `status_changed_at`, `markets`, `eu_certification` (`id` is always included). Default: all. |

For each product: `id`, `label`, `code`, `group` `{id,label}`, `status`, `status_changed_at`,
`markets`, `eu_certification` — same codes as in `resolve_product`.

### `sales_report`

Sales from the «РеализацияТоваров» register for a period. The MCP form is wider than
[`POST /reports/sales`](#sales-report). Requires **`mcp:report:sales`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `filters.customer_ids` | array | No | Customer UUIDs (from `resolve_customer`); leaf or group — IN HIERARCHY. |
| `filters.warehouse_ids` | array | No | Warehouse UUIDs (from `resolve_warehouse`). |
| `filters.product_ids` | array | No | Product UUIDs (from `resolve_product`); leaf or group — IN HIERARCHY. Use it to report on a single SKU. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `filters.sales_channel_ids` | array | No | Sales channel UUIDs (from `resolve_sales_channel`); leaf or parent node — IN HIERARCHY. |
| `filters.customer_cohort` | string | No | `new` or `returning`. new = customer created within the calendar month preceding the period start. Omit for both. |
| `filters.product_status` | array | No | Lifecycle status: `new`, `active`, `phasing_out`, `excluded`. |
| `filters.price_type_ids` | array | No | Price types of the sales document (from `resolve_price_type`). |
| `group_by` | array | No | `warehouse`, `customer`, `product`, `seller`, `sales_channel`, `firm`, `price_type`, `day`, `week`, `month`, `cohort`, `product_group`, `customer_group` (default: `warehouse`, `customer`). day/week/month return ISO date strings; a leaf combined with its group (`customer`+`customer_group`, `product`+`product_group`) drops the redundant `*_group`. |
| `measures` | array | No | `amount`, `qty`, `receipts` (distinct documents), `avg_check` (amount / receipts), `customers` (distinct customers); with `mcp:report:cost` also `cost`, `profit` (amount − cost), `margin` (profit / amount, %); with `mcp:report:prices` also `list_amount`, `discount_amount`, `discount_pct` ([details](#sales_report--list-price-measures)). Default: `amount`, `qty`. |
| `top` | integer | No | Limit rows (max `limits.max_rows`). |
| `sort` | array | No | `[{field, dir}]`. |

To compare new vs returning customers side by side use `group_by: ["cohort"]` instead of the
`customer_cohort` filter. The response carries `period` and `applied_filters` — check it to
confirm a filter was actually applied. For correct `profit` / `margin` totals request them
together with `amount` and `cost`.

### `top_products`

Top-N best-selling products for a period — a thin wrapper over `sales_report` grouped by product.
Requires **`mcp:report:sales`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `filters.customer_ids` | array | No | Customer UUIDs. |
| `filters.warehouse_ids` | array | No | Warehouse UUIDs. |
| `filters.product_ids` | array | No | Product or group UUIDs (IN HIERARCHY) — pass a group to rank products inside one товарная группа. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `by` | string | No | Ranking metric: `amount` (default) or `qty`. |
| `top` | integer | No | Number of products (default 10). |

### `customer_summary`

Summary card for one customer over a period: total amount, qty, number of receipts, average
check, last purchase date and the top-N most bought products. With `mcp:report:cost` the totals
also include `cost`, `profit` and `margin`. Requires **`mcp:report:sales`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `customer_id` | string | Yes | Customer UUID (from `resolve_customer`). |
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `top_products` | integer | No | How many top products to include (default 5). |

### `stock_balance`

Stock balance from the «ОстаткиТоваров» register as of a date. The MCP form is wider than
[`POST /reports/stock`](#stock-report). Requires **`mcp:report:stock`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `date` | string | No | Balance date (YYYY-MM-DD). Defaults to current moment. |
| `filters.product_ids` | array | No | Product UUIDs (from `resolve_product`; with production access also `resolve_material`); leaf or group — IN HIERARCHY. |
| `filters.warehouse_ids` | array | No | Warehouse UUIDs. A production warehouse is accepted only with production access; if none of the ids resolves the call fails with 400. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `filters.product_status` | array | No | Lifecycle status: `new`, `active`, `phasing_out`, `excluded` — e.g. `["excluded"]` for frozen stock on withdrawn SKUs. |
| `group_by` | array | No | `warehouse`, `product`, `product_group`, `firm` (default: `warehouse`, `product`). `product` with `product_group` drops the redundant `product_group`. |
| `measures` | array | No | `qty` (default); `amount` — stock valued at purchase cost (себестоимость партий), requires `mcp:report:cost`. **Profile-only:** `min_qty`, `rec_qty`, `reserved_qty`, `free_qty` where the database lists them in `extra`. |
| `top` | integer | No | Limit rows (max `limits.max_rows`). |
| `sort` | array | No | `[{field, dir}]`. |

Without production access the report covers goods for sale on trading warehouses only; with it,
also materials on production warehouses.

### `availability_report`

Out-of-stock days over a period from the daily stock register — tells a demand-driven sales drop
from a supply problem. A day counts as out of stock when the end-of-day balance is ≤ 0. Requires
**`mcp:report:stock`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `filters.product_ids` | array | No | Product UUIDs (with production access also from `resolve_material`); leaf or group — IN HIERARCHY. |
| `filters.warehouse_ids` | array | No | Warehouse UUIDs; production warehouses only with production access. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `group_by` | array | No | `product`, `product_group`, `warehouse`, `week`, `firm` (default: `product`, `warehouse`). |
| `measures` | array | No | `oos_days`, `days` (calendar days in the period), `availability_pct` (0..1 = in-stock days / days), `avg_qty` (average daily balance). Default: all. |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]` (default: `oos_days` desc). |

Items never stocked are excluded. A SKU out of stock for the **entire** period (it dropped to zero
before the window) has no rows at all — combine with `resolve_product` status to spot active items
with zero availability.

### `stock_turnover`

Goods receipts and issues over a **period** from the «ОстаткиТоваров» register — the one
`stock_balance` reads as of a date. Requires **`mcp:report:stock`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD), inclusive. |
| `filters.product_ids` | array | No | Product UUIDs; leaf or group — IN HIERARCHY. |
| `filters.warehouse_ids` | array | No | Warehouse UUIDs. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `group_by` | array | No | `warehouse`, `product`, `doc_type`, `document` (default: `warehouse`, `product`). `doc_type` is returned as `{id,label,type}` with the document's metadata name in `id`; `document` as `{id,label,type,number,date,comment}`. |
| `measures` | array | No | `qty_in`, `qty_out` (positive), `qty_net` (= in − out) — the default; `amount_in`, `amount_out`, `amount_net` — the same at purchase cost, require `mcp:report:cost`. |
| `top` | integer | No | Limit rows. `totals` cover the returned rows only. |
| `sort` | array | No | `[{field, dir}]` (default: the first selected measure, desc). |

A customer return is recorded as a **negative issue**: it lowers `qty_out` and is absent from
`qty_in`. A transfer is an issue from one warehouse and a receipt to another, so without a
warehouse dimension or filter it counts in both `qty_in` and `qty_out`; `qty_net` stays correct.
An unknown `group_by` or `measures` value is a 400.

### `stock_reserves`

Reserved stock in detail — what is held, where, for whom and on which document. `stock_balance`
gives the single `reserved_qty` figure; this tool breaks it down. A reservation is a «Расходная
накладная» posted with operation type «Резерв». Requires **`mcp:report:stock`**.

The report is **always as of now**: the register keeps current state, not history, so there is no
`date` argument. Rows netting to zero (released reservations) are omitted.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `filters.product_ids` | array | No | Product UUIDs; leaf or group — IN HIERARCHY. |
| `filters.warehouse_ids` | array | No | Warehouse UUIDs. |
| `filters.customer_ids` | array | No | Customer UUIDs; leaf or group — IN HIERARCHY. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. |
| `filters.expires_before` | string | No | Reservations expiring on or before this date (YYYY-MM-DD). Pass today to list expired reservations still holding stock; open-ended ones are excluded. |
| `group_by` | array | No | `warehouse`, `product`, `product_group`, `customer`, `firm`, `document`, `reserved_at`, `reserved_until` (default: `warehouse`, `product`, `customer`, `document`). Date dims return ISO date strings; empty `reserved_until` = open-ended. |
| `measures` | array | No | `qty` (default), `documents` (distinct reserving documents). |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]` (default: `qty` desc). |

---

## Firms (multi-company)

A **firm** is the legal entity a document is issued by — `Справочник.Фирмы` in one database,
`Справочник.Организации` in another. It is a reporting dimension (`group_by: ["firm"]`) and a
filter (`filters.firm_ids`) available on every report.

### `resolve_firm`

Search firms by name or code.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `query` | string | Yes | Firm name or code. |
| `limit` | integer | No | Max candidates (default 10). |

**Response:** `{"candidates":[{"id","label","code","archived"}]}`

Requires the `mcp:resolve` permission.

### Access control

In a multi-company database an access key may be limited to a **subset of firms**. The limit lives
in 1C, on the key's own card — the gateway forwards the authenticated account (`X-MCP-Sub`) and 1C
applies the restriction itself. Consequences for a caller:

- `resolve_firm` returns only the firms the key may see;
- omitting `filters.firm_ids` means *all firms the key may see*, not all firms in the database;
- passing a firm the key may not see fails the whole call with **403 FORBIDDEN**, rather than
  silently returning an empty report;
- because the visible set depends on the key, `resolve_firm` results are cached **per account**.

In a single-company database, or where firms are not used to separate access, every key sees every
firm and the rules above are a no-op.

## Money Report Tools (cash, settlements & purchases)

Five report tools gated by the **`mcp:report:money`** scope (they expose money figures). Like other
report tools, the result `content[].text` is the standard report envelope — `{columns, rows, totals}`,
same shape as `sales_report` / `stock_balance`. Amounts are in the base currency, except
`cash_balance` (each cash desk's own currency — see its note) and `purchases_report.amount_currency`
(document currency). For all of them, `sort.field` must be one of the selected `group_by` dimensions or `measures`.

The three resolvers that feed them — `resolve_cash`, `resolve_cost_article`, `resolve_operation` —
are used only by the money reports and are therefore gated by the same **`mcp:report:money`**
scope, not by `mcp:resolve`: without access to money they are hidden together with the reports.

### `resolve_cash` / `resolve_cost_article` / `resolve_operation`

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `query` | string | Yes | Cash desk name or code / cost article name or code / operation type name. `resolve_cash` also looks up a UUID directly. |
| `limit` | integer | No | Max candidates (default 10, max `limits.resolve_limit`). |
| `include_groups` | boolean | No | `resolve_cost_article` only: also return cost-article groups (folders); a group UUID in `cash_flow.filters.cost_article_ids` is applied via IN HIERARCHY. |

**Response:**

- `resolve_cash` — `{"candidates":[{"id","label","code","archived"}]}`; ids go into
  `cash_balance` / `cash_flow` `filters.cash_ids`;
- `resolve_cost_article` — `{"candidates":[{"id","label","code","archived"}]}`; ids go into
  `cash_flow.filters.cost_article_ids`;
- `resolve_operation` — `{"candidates":[{"id","label","archived"}]}` (виды движения денег); ids go
  into `cash_flow.filters.operation_ids`.

### `cash_balance`

Cash-on-hand balance from the «ДеньгиВКассе» register as of a date, broken down by cash desk (касса).

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `date` | string | No | Balance date (YYYY-MM-DD). Defaults to current moment. |
| `filters.cash_ids` | array | No | Cash desk UUIDs (from `resolve_cash`). |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `group_by` | array | No | `cash`, `firm` (default: `cash`). firm = owning company of the cash desk (see `resolve_firm`). |
| `measures` | array | No | `balance` (default). |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]`. |

> NOTE: amounts are in **each cash desk's own currency** (the register has no currency dimension);
> the grand total simply sums them, so it is only meaningful when all selected cash desks share one
> currency.

### `cash_flow`

Cash flow (turnovers) from the «ДвижениеДенежныхСредств» register for a **period**. Net of the base
currency only (the register's duplicate management-accounting-currency row is excluded).

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `filters.cash_ids` | array | No | Cash desk / bank account UUIDs (from `resolve_cash`); applied to the `account` dimension. |
| `filters.operation_ids` | array | No | Operation type UUIDs (from `resolve_operation`); applied to the `ВидОперации` dimension. |
| `filters.cost_article_ids` | array | No | Cost article UUIDs (from `resolve_cost_article`); filters the `analytics` dimension via IN HIERARCHY. Combined with `customer_ids` via OR. |
| `filters.customer_ids` | array | No | Counterparty UUIDs (from `resolve_customer`); filters the `analytics` dimension. Combined with `cost_article_ids` via OR. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `group_by` | array | No | `account`, `operation`, `analytics`, `firm`, `day`, `week`, `month`, `document` (default: `operation`). `analytics` is composite, returned as `{id,label,kind}`; `document` is the document that made the movement, returned as `{id,label,type,number,date,comment}`; day/week/month return ISO date strings. |
| `measures` | array | No | `inflow` (gross in), `outflow` (gross out, positive), `net` (= inflow − outflow). Default: all three. |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]`. |

`receivables_balance` and `payables_balance` read the «Взаиморасчеты» register **as of a date** and
show the balance **expanded, not netted**: the receivable/payable and the advance are returned as
separate measures, split by the sign of each counterparty's net balance. The register has no
contract/order dimension, so for a single counterparty a receivable and an advance across different
deals are already netted into one figure — expansion is across counterparties, not within one.
Suppliers share the counterparty catalog with customers, so supplier UUIDs are resolved via
`resolve_customer`; firm UUIDs — via `resolve_firm`.

### `receivables_balance`

Accounts receivable from customers (ДЗ — what customers owe us) as of a date, broken down by customer.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `date` | string | No | Balance date (YYYY-MM-DD). Defaults to current moment. |
| `filters.customer_ids` | array | No | Customer UUIDs (from `resolve_customer`); accepts customer-group UUIDs — applied via IN HIERARCHY. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `group_by` | array | No | `customer`, `firm` (default: `customer`). |
| `measures` | array | No | `receivable` (ДЗ), `advance` (prepayments received), `net` (= receivable − advance). Default: all three. |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]`. |

### `payables_balance`

Accounts payable to suppliers (КЗ — what we owe suppliers) as of a date, broken down by supplier.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `date` | string | No | Balance date (YYYY-MM-DD). Defaults to current moment. |
| `filters.supplier_ids` | array | No | Supplier UUIDs (from `resolve_customer` — shared catalog); accepts group UUIDs — applied via IN HIERARCHY. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `group_by` | array | No | `supplier`, `firm` (default: `supplier`). |
| `measures` | array | No | `payable` (КЗ), `advance` (prepayments issued), `net` (= payable − advance). Default: all three. |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]`. |

### `purchases_report`

Goods-purchase turnover from posted «ПриходнаяНакладная» documents for a **period**. Amounts are net
of returns (`ВидОперации=Возврат` subtracted) and **include VAT** — the correct purchases base for a
DPO denominator.

**Currency.** Line amounts are stored in the document's currency, so `amount` is converted to the
base currency at the document's rate (`СуммаСНДС × Курс`; a zero rate on legacy documents is read as
1). `amount_currency` keeps the raw figure and is only meaningful together with
`group_by: ["currency"]`.

**In transit.** An invoice flagged «в пути» posts neither stock nor a payable — it only fills
«ОстаткиТоваровВПути». Such documents are therefore **excluded by default**; `in_transit: true`
returns exactly them (pair it with `delivery_date` for an arrival calendar), `"any"` returns both.
The flag is read from `ВПути` **or** `Статус.Предварительный`, whichever the document uses.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `filters.supplier_ids` | array | No | Supplier UUIDs (from `resolve_customer`); accepts group UUIDs — applied via IN HIERARCHY. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `filters.product_ids` | array | No | Product UUIDs; leaf or group — applied via IN HIERARCHY. |
| `filters.warehouse_ids` | array | No | Receiving warehouse UUIDs. |
| `in_transit` | boolean / string | No | `false` (default) — arrived goods only; `true` — in-transit only; `"any"` — both. |
| `group_by` | array | No | `supplier`, `firm`, `warehouse`, `product`, `product_group`, `currency`, `in_transit`, `day`, `week`, `month`, `delivery_date` (default: `supplier`, `month`; date dims return ISO date strings). |
| `measures` | array | No | `amount` (base currency, incl. VAT), `amount_currency`, `amount_without_vat`, `qty`, `documents` (default: `amount`). |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]`. |

Without production access the report covers goods for sale only — purchases of raw materials
(номенклатура с пометкой `ДляПроизводства`) are excluded from both rows and totals, exactly as in
`stock_balance`.

---

### `returns_report`

Customer returns (возвраты товаров от покупателей) from **posted** documents for a **period**.
`sales_report` and `top_products` are net of returns; this tool shows the returns themselves —
return rate, most-returned products, customers who return the most, return reasons. Requires
**`mcp:report:sales`**.

**Channels.** `retail` — returns processed in the stores' retail system; `other` — online orders and
wholesale. Retail returns carry no named customer: their `customer` cell is empty and a
`customer_ids` filter leaves them out.

**Amounts** are the refund value incl. VAT in the document currency; **qty** is in the product's
base unit.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `filters.customer_ids` | array | No | Customer UUIDs; leaf or group — IN HIERARCHY. Excludes retail returns. |
| `filters.warehouse_ids` | array | No | Receiving warehouse UUIDs. |
| `filters.product_ids` | array | No | Product UUIDs; leaf or group — IN HIERARCHY. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `filters.channel` | string | No | `retail` or `other`. Omit for both. |
| `filters.order_ids` | array | No | Customer order UUIDs. **Profile-only** — present where the database lists it in `extra`. |
| `filters.sale_document_ids` | array | No | Sale document UUIDs (from `find_document` or the `sale_document` dimension). **Profile-only.** |
| `group_by` | array | No | `customer`, `warehouse`, `product`, `product_group`, `firm`, `reason`, `channel`, `document`, `day`, `week`, `month` (default: `customer`, `product`; one period dimension at a time). Profile-only: `order`, `sale_document`. |
| `measures` | array | No | `qty`, `amount`, `documents` (default: `qty`, `amount`). |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]` (default: `amount` desc). |

**Document cells.** A document dimension (`document`, `order`, `sale_document`) comes as
`{id, label, type}`, where `type` is `"Document.<Name>"` (the gate passes the response through
as is). An empty reference has `id` and `type` equal to `""`.

**Link to the sale** (УПП). `order` is the order from the return's header (`Сделка`),
`sale_document` the sale from its lines (`Товары.ДокументПартии`). `sale_document` is filled only
for returns entered on the basis of a sale; returns against an order (web orders via `testAPI`),
manual ones and retail returns in the same shift show «(не указано)» — for them the link to the
sale is `order` only. "Were there returns for this sale": `find_document(doc_type=РеализацияТоваровУслуг,
number=…)` → `id` → `returns_report(filters.sale_document_ids=[id], period=…)`. The period must
cover the **return** dates, not the sale date: returns are selected by their own date.

**УПП 1.3 implementation.** Source: lines of `ВозвратТоваровОтПокупателя` plus negative lines of
`ОтчетОРозничныхПродажах` (a return made in the same shift as the sale). `retail` is a return
document whose number carries the retail exchange node prefix `00РТ`, or a retail-report line.

---

### `goods_in_transit`

Stock **in transit** as of a date: goods booked to the firm but not yet accepted at the warehouse.
They live in a separate register («ОстаткиТоваровВПути») and are invisible to `stock_balance` —
a purchase invoice flagged «в пути» posts here, and the same document moves the goods into the
normal stock register when it is re-posted as arrived. Requires **`mcp:report:stock`**.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `date` | string | No | Balance date (YYYY-MM-DD). Defaults to now. |
| `filters.product_ids` | array | No | Product UUIDs; leaf or group — IN HIERARCHY. |
| `filters.warehouse_ids` | array | No | Destination warehouse UUIDs. |
| `filters.firm_ids` | array | No | Firm (legal entity) UUIDs from `resolve_firm`. Omit = all firms the key may see. |
| `filters.status_ids` | array | No | Document status UUIDs (take them from `group_by: ["status"]` — there is no status resolver). |
| `filters.supplier_ids` | array | No | Supplier UUIDs (from `resolve_customer`) — matched against the source invoice, IN HIERARCHY. |
| `group_by` | array | No | `warehouse`, `product`, `product_group`, `firm`, `status`, `supplier`, `document`, `delivery_date` (default: `warehouse`, `product`). |
| `measures` | array | No | `qty`, `amount` (base currency), `amount_in_currency` (cost-accounting currency). Both amounts are the supplier's price, i.e. purchase cost, and require `mcp:report:cost`. Default: `qty`, `amount` with that scope, `qty` alone without it. |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]`. |

`delivery_date` is the **expected arrival** (`ДатаПоставки` of the source invoice) bucketed by day;
an empty value means no date was entered, not "no delivery". Supplier, document and delivery date
come from the register's recorder, so unlike the other stock reports this one reads register
records rather than the totals table — acceptable because the table only holds deliveries that are
still on their way. Rows whose balance nets to zero are dropped: that stock has already arrived.
Both amount measures are stored pre-converted by 1C, no rate handling is needed.

---

## Price Tools (price types & price lists)

Three tools (`resolve_price_type`, `price_list`, `price_history`) gated by **`mcp:report:prices`**. Every price type carries a category
(`purchase | cost | wholesale | retail | rrp | other`) kept in 1C; `purchase` and `cost` types
are visible only together with `mcp:report:cost`, and a type nobody has classified is closed to
everyone. The gate does not know categories — 1C filters `resolve_price_type` and refuses
`price_list` for a closed type with `permission_denied` (403), never with an empty result.

### `resolve_price_type`

`query` (name or code; empty lists all; a UUID looks up one type), `limit` (default 50),
`include_inactive`. Returns `{candidates:[{id, label, code, currency{code}, vat_included,
category, calculation, base_price_type, markup_percent, is_active, last_set_at}]}`.

### `price_list`

`price_type_ids` (1-10, required), `date`, `filters{product_ids, product_status, markets}`,
`only_with_price` (default true), `layout` (`long` | `wide`), `currency` (`native` | `base`),
`sort[{field, dir}]`, `top` (default 1000, max 5000), `offset`. Returns `date`,
`applied_filters`, `total_rows`, `has_more`, `rows`. Unknown price type ids fail with
`invalid_price_type` (400).

### `price_history`

`period{from,to}` and `price_type_ids` (1-10) required; `filters{product_ids}`, `include_opening`
(default true), `sort` (default date asc), `top` (max 5000), `offset`. One row per register record:
`product, price_type, date, price, currency, prev_price, change_abs, change_pct, is_opening,
document`. Opening rows are added only for product × type pairs that changed in the period.
A price of exactly 0, 0.01 or 0.1 is a placeholder (`is_placeholder`, `prev_is_placeholder`): when
either side is one, `change_abs` / `change_pct` are `null`. Sorting by them puts rows without a
change last in either direction.

### `sales_report` — list-price measures

`group_by` accepts `price_type` (price type of the sales document), `filters.price_type_ids` keeps
only documents with those types. Measures `list_amount` (qty × price of the document's price type
on the document date, in base currency), `discount_amount` (`list_amount − amount`) and
`discount_pct` need **`mcp:report:prices`** — the gate strips them from the schema and refuses the
call without it, 1C drops them on the `_allow_prices` flag. Lines without a list price are left
out of all three measures.

`resolve_customer` candidates and the `customer_summary` card carry `price_type {id,label}` —
the customer's default price type (`Контрагенты.ТипЦеныПриРеализации`), `null` when not set.

## Production Tools (bills of materials & manufacturing)

Ten tools gated by the **`mcp:report:cost`** scope — the same permission that unlocks the
cost-valued measures of other tools: `cost` / `profit` / `margin` of `sales_report`, `amount` of
`stock_balance`, `amount_*` of `stock_turnover`, `amount` / `amount_in_currency` of `goods_in_transit`. A bill of materials is the product's
recipe and the production reports expose the cost of raw material in every item, so they carry
the same sensitivity as purchase prices.

The production side of the shared tools is opened by **production access**, not by a scope: 1C
grants it to a key whose employee (`MCP_Accounts.Сотрудник` → `Пользователи` with login allowed →
infobase user) has the role `ПолныеПрава`, `ПользовательПроизводство` or `ДополнительноПроизводство`.
With it `resolve_customer` returns raw-material suppliers, `resolve_warehouse` returns production
warehouses (`for_production: true`), `resolve_product` returns materials, and the reports
(`stock_balance`, `availability_report`, `sales_report`, `purchases_report`, `payables_balance`,
`cash_flow`, …) stop filtering the contour out. Without it the production contour does not exist
as far as the API is concerned — 1C filters it out by the `ДляПроизводства` flag. A filter
(`*_ids`) none of whose ids resolves for the key — a production UUID without access, a typo, a
deleted item — fails with 400 `<key>: no existing … resolved`; the report never runs unfiltered.

A composition is identified by **four** keys: product + `matrix_id` (матрица) +
`composition_type_id` (тип состава) + `production_group_id` (группировка производства). Omit the
three modifiers and every variant comes back — each row carries them as columns, so check them
before summing. There are no resolvers for those three catalogs: take their UUIDs from a
`production_output` call with `group_by=["matrix"]` (etc.).

Known limits of the underlying configuration, worth stating before the user asks: there is no
waste accounting (the Отходы table of the production document carries no fields at all) and no
labour or overhead in production — the cost of output is materials only.

### `resolve_material`

Search raw materials and components by name or article — the counterpart of `resolve_product`.
Both read the same 1C item catalog, split by the `ДляПроизводства` flag: `resolve_material` returns
only flagged items, `resolve_product` returns them only to keys with production access.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `query` | string | Yes | Material name or article. A UUID is looked up directly. |
| `limit` | integer | No | Max results (default 10). |
| `include_groups` | boolean | No | Include catalog groups (folders). |

Response: `candidates[]` with `id`, `label`, `code` (артикул), `unit` (the unit the consumption
rates are expressed in) and `archived`. Feed `id` into `specification_where_used`,
`specification_explode`, `product_specification` or `production_consumption`.

### `product_specification`

Bill of materials as of a date: which materials go into a product and at what rate.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `product_id` | string | Yes\* | Product UUID (from `resolve_product`). |
| `product_ids` | array | Yes\* | Several products at once. Leaf products only — group UUIDs do not match. |
| `date` | string | No | Composition as of this date (YYYY-MM-DD). Defaults to now. |
| `qty` | number | No | Product quantity to scale `qty_total` by (default 1; may be fractional). |
| `matrix_id`, `composition_type_id`, `production_group_id` | string | No | Narrow to one variant of the composition. |

\* one of `product_id` / `product_ids`.

Columns: `product`, `material`, `article`, `unit`, `qty_per_unit`, `qty_total`, `is_main_raw`,
`matrix`, `composition_type`, `production_group`, `spec_date`, `spec_document`.

### `specification_cost`

The same rows valued at material prices: adds `price` and `amount` (= `qty_total` × `price`) with
an `amount` total. This is the **planned** cost from the composition — for the actual cost of a
run use `production_document`.

Arguments as in `product_specification`, plus `price_type_id` (defaults to «ЦенаЗакупки», the
same price type the production document itself uses).

### `specification_explode`

Multi-level explosion: any material that has its own composition is expanded further, down to raw
materials. Rows are flat with `level` (1 = direct materials) and `path` (chain from the top
product), plus `has_spec` — whether a material is itself expandable.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `product_id` | string | Yes | Product to explode. |
| `date` | string | No | Compositions as of this date. |
| `qty` | number | No | Quantity of the top product (default 1); scales `qty_total` on every level. |
| `max_depth` | integer | No | Levels to expand (default 3, max 10). |
| `with_cost` | boolean | No | Add `price` / `amount`. |
| `price_type_id` | string | No | Price type for `with_cost`. |
| `matrix_id`, `composition_type_id`, `production_group_id` | string | No | Applied to the **top level only**. |

The modifiers deliberately do not propagate: a semi-finished item may have its composition
registered under a different matrix, and filtering deeper levels would silently truncate the tree.
Recursion also stops on a cycle (a material already seen in the same branch) and at 2000 rows —
check the `truncated` flag.

### `specification_where_used`

Reverse explosion: which products contain a given material and at what rate. Use it for impact
questions ("this raw material got more expensive — what is affected"). Only **current**
compositions are returned: a material dropped by a newer «СпецификацияМатериалов» document does
not appear, even though its old record still lives in the register slice.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `material_id` / `material_ids` | string / array | Yes | Material UUIDs (from `resolve_material`). |
| `date` | string | No | Compositions as of this date. |
| `matrix_id`, `composition_type_id`, `production_group_id` | string | No | Narrow to one variant. |
| `limit` | integer | No | Max rows (default 100, max 500). |

### `specification_versions`

Change history of a composition — one version per «СпецификацияМатериалов» document, newest
first, each with its material list and a diff against the previous version **of the same
variant** (variants live in parallel; comparing across them is meaningless).

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `product_id` | string | Yes | Product UUID. |
| `period.from` / `period.to` | string | No | Window to limit history to. Omit for the whole history. |
| `matrix_id`, `composition_type_id`, `production_group_id` | string | No | Narrow to one variant. |
| `limit` | integer | No | Max versions (default 10, max 50). |

Unlike the rest, the result is not a `columns`/`rows` table but
`{product, total_versions, versions:[{date, document, matrix, composition_type, production_group, materials[], changes:{added,removed,changed}, is_first}]}`.

### `specification_list`

Inventory of compositions — one row per variant: `product`, `matrix`, `composition_type`,
`production_group`, `materials_count`, `spec_date`, `spec_document` (plus `total_variants` and
`truncated`).

With `missing_only: true` it flips around and lists products that were **produced in `period` but
have no composition** — the usual cause of the «Не задан состав для продукции» error when filling
materials in a production document. Columns then are `product`, `produced_qty`, `documents`,
`last_production_date`, and only assembly operations are counted.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `missing_only` | boolean | No | Switch to the "produced without a composition" mode. |
| `period.from` / `period.to` | string | No | Production period for `missing_only` (defaults to today — pass it explicitly). |
| `date` | string | No | Compositions as of this date. |
| `product_ids` | array | No | Narrow to these products. |
| `matrix_id`, `composition_type_id`, `production_group_id` | string | No | Narrow to one variant. |
| `limit` | integer | No | Max rows (default 200, max 500; 100 in `missing_only` mode). |

### `production_output` / `production_consumption`

Turnover from posted «Производство» documents for a period. `production_output` reads the
Продукция table (what was manufactured), `production_consumption` reads the Материалы table (what
was written off). The Материалы table carries both the material and the product it was consumed
for, so `material` + `product` in `group_by` gives material cost per manufactured item.

Both default to **assembly only**. Disassembly is the mirror operation — there the Продукция
table holds what was taken apart and Материалы is what came out — so summing both into one
"produced" figure is wrong. The effective value is always echoed in `applied_filters`.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `period.from` / `period.to` | string | Yes | Period bounds (YYYY-MM-DD). |
| `operation_type` | string | No | `assembly` (default), `disassembly`, `all`. |
| `filters.product_ids` | array | No | Manufactured item UUIDs; group UUIDs applied via IN HIERARCHY. In `production_consumption` this filters the product a material was consumed **for**. |
| `filters.material_ids` | array | No | `production_consumption` only. |
| `filters.warehouse_ids` | array | No | Склад продукции for output, склад материалов for consumption. |
| `filters.employee_ids` | array | No | `production_output` only. |
| `filters.matrix_ids`, `composition_type_ids`, `production_group_ids`, `firm_ids` | array | No | UUIDs from a prior call grouped by that dimension. |
| `group_by` | array | No | `product`, `product_group`, `warehouse`, `matrix`, `composition_type`, `production_group`, `firm`, `operation`, `document`, `day`, `week`, `month`; `employee` (output only); `material`, `material_group` (consumption only). Default: `product`/`material` + `month`. |
| `measures` | array | No | `qty`, `amount` (incl. VAT), `amount_novat`, `documents`; output also `qty_plan`, `raw_qty_plan`, `qty_variance` (fact − plan). Default: `qty`, `amount`. |
| `top` | integer | No | Limit rows. |
| `sort` | array | No | `[{field, dir}]`; field must be a selected dimension or measure. |

> NOTE: plan fields are not always filled in — a zero `qty_plan` means "not planned", not "zero
> output". Amounts are the sums entered in the document, **not** the FIFO cost batch accounting
> actually wrote off; for that use `production_document`.

### `production_document`

Full detail of one production run: header, both tables and its actual register movements. Get the
UUID from `production_output` / `production_consumption` with `group_by=["document"]`, or from
`find_document`.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `document_id` | string | Yes | UUID of the «Производство» document. |

Returns `{document, products[], materials[], movements[], summary}`. `movements` are the real
«ОстаткиТоваров» postings (`direction` expense/receipt, warehouse, product, batch, qty, amount).
In `summary`, `cost_written_off` is the **actual FIFO cost** of the materials consumed (computed
by batch accounting) and `cost_received` is what was capitalised for the output; `difference` is
the gap between them, while `output_amount` / `materials_amount` are the sums as typed into the
document. Those two pairs differing is normal, not an error.

---

## Admin Tools (event log, raw data, query)

Eight tools in three groups, each with its own scope. `query` is gated by
**`mcp:admin:query`**, which `mcp:admin:data` does not include: an arbitrary query reads any table. `event_log`, `object_history` and
`find_document` read the event log and are gated by **`mcp:admin:eventlog`** (the log contains
PII). `document_card`, `register_records`, `catalog_item` and `jobs_status` read the data itself
and are gated by **`mcp:admin:data`**: the log answers what PEOPLE did, these answer what the
ACCOUNTING says — different jobs, usually different people. They are visible in `tools/list` only for tokens that carry this scope. The tool
result `content[].text` is the JSON returned by 1C (see `onec-integration.md` for the full payload
shape). On the 1C side reads run in privileged mode, so the service user needs no extra rights.

### `event_log`

List events for a period, filtered by severity and/or technical event type, optionally by user or
session. All filters are independent and optional; `period` defaults to the current day. Events come
back chronological (oldest first).

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `level` | array | No | Severity: `error` / `warning` / `information` / `note`. e.g. `["error"]` for "errors today". |
| `events` | array | No | Technical event names: `_$Data$_.Post` (posting), `_$Data$_.New`, `_$Data$_.Update`, `_$Data$_.Delete`, `_$Session$_.Start` (login), … |
| `user` | string | No | Substring of the infobase user login / full name; resolved to all matching users. |
| `session` | integer | No | Session number — pull the full trace of one session (e.g. the one where an error occurred). |
| `period.from` / `period.to` | string | No | Window: `YYYY-MM-DD` or `YYYY-MM-DDTHH:MM:SS`; a bare date in `to` means the end of that day. Defaults to the current day. On a busy base a whole-day scan can time out — pass a narrow time window when the approximate time is known. |
| `limit` | integer | No | Max events (default 100, max 500). |

### `object_history`

Event log for one specific object or a whole object type — who created/changed/posted/unposted/deleted it, and when.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `object_type` | string | Yes | Full metadata name: `Document.<Name>` or `Catalog.<Name>`. |
| `object_id` | string | No | Object UUID (from `find_document` or a `resolve_*` tool). Omit for all objects of `object_type`. |
| `events` | array | No | Optional technical event names to narrow to. |
| `period.from` / `period.to` | string | No | Window: `YYYY-MM-DD` or `YYYY-MM-DDTHH:MM:SS`; a bare date in `to` means the end of that day. Defaults to the current day. |
| `limit` | integer | No | Max events (default 100, max 500). |

### `find_document`

Resolve a document to its UUID so it can be audited via `object_history`.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `doc_type` | string | Yes | Document metadata name (`ДокументОтгрузки`); `Document.` prefix optional. |
| `number` | string | No\* | Document number or substring. |
| `period.from` / `period.to` | string | No\* | Date window (YYYY-MM-DD). |
| `limit` | integer | No | Max candidates (default 20, max 100). |

\* At least one of `number` or `period` is required.

### `document_card`

Everything stored in ONE document — the tool for a single case the reports cannot explain (why a
document was skipped by a scheduled job, which cash order was entered against it). References come
back as `{id,label,type}`; string attributes whose name looks like a secret (password, token, key)
are masked. An ambiguous `number` is refused with the candidates and their ids.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `doc_type` | string | Yes | Document metadata name (`РасходнаяНакладная`); `Document.` prefix optional. |
| `id` | string | No\* | Document UUID — unambiguous, preferred. |
| `number` | string | No\* | Document number or substring, when the UUID is unknown. |
| `period.from` / `period.to` | string | No | Window narrowing the search by number. |
| `tables` | bool / array | No | `true` for all tabular sections, or a list of section names. |
| `table_rows` | integer | No | Rows per section (default 50, max 500). |
| `movements` | bool | No | Per-register summary of the document's postings. |
| `related` | bool | No | Documents entered on the basis of this one (`ДокументОснование`). |

\* Either `id`, or `number` (optionally with `period`).

### `register_records`

Raw records of one register under a filter — the facts as written, not aggregates. For balances and
turnovers use the stock / money reports instead.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `register` | string | Yes | Register metadata name (`ДанныеТТН`); `InformationRegister.` / `AccumulationRegister.` prefix only needed to disambiguate. |
| `filter` | object | No | Field name → value. Reference field: UUID, or `{"type":"Document.X","id":"<uuid>"}` for a composite type. Enum field: the value name. An unknown field name is refused. |
| `period.from` / `period.to` | string | No | Window on `Period` (periodic registers only). |
| `limit` | integer | No | Max records (default 50, max 500). |
| `order` | string | No | `desc` (default) or `asc` by `Period`. |

### `catalog_item`

One catalog item with every attribute — the settings behind a name that `resolve_*` does not show.
Catalogs holding nothing but credentials are not readable.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `catalog` | string | Yes | Catalog metadata name (`ShipmentService`); `Catalog.` prefix optional. |
| `id` | string | No\* | Item UUID (from `resolve_*`). |
| `code` | string | No\* | Item code, exact match. |
| `name` | string | No\* | Description or a substring of it. |
| `tables` | bool / array | No | Tabular sections, as in `document_card`. |
| `table_rows` | integer | No | Rows per section (default 50, max 500). |

\* Exactly one of `id`, `code` or `name`; an ambiguous `name` is refused with the candidates.

### `jobs_status`

Scheduled jobs as the infobase has them: whether each is switched on, its schedule and its last
runs. The enabled flag and the schedule live in the infobase, not in the configuration, so this is
the only way to tell a disabled job from a failing one. An empty `runs` list means the platform's
run history holds nothing, not that the job never ran.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `name` | string | No | Substring of the job name, synonym or description. |
| `runs` | bool | No | Include last runs (default `true`). |
| `runs_limit` | integer | No | Runs per job (default 3, max 20). |

### `query`

An arbitrary **read-only** query in the 1C query language against the live database, for data
questions no other tool answers. Metadata names are Russian, as in the configuration; values go
through `&Parameters`, not into the text. A batch (`;`, temporary tables) is allowed — only the
result of its last query is returned. Timeout 120 s.

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `query` | string | Yes | Query text, e.g. `ВЫБРАТЬ К.Код, К.Наименование ИЗ Справочник.Контрагенты КАК К ГДЕ К.Наименование ПОДОБНО &Маска`. Sent to 1C unchanged. |
| `params` | object | No | Name (without `&`) → value: string, number, boolean, date `YYYY-MM-DDTHH:MM:SS` (database local time), reference `{"type":"Справочник.Контрагенты","id":"<UUID>"}`, enum value `{"type":"Перечисление.X","value":"<name>"}`, or an array of these for `В (&Список)`. |
| `limit` | integer | No | Rows to return (default 1000, max 10000; larger values are clamped by the gate). |

Result: `{columns[{name, types[]}], rows[[...]], count, truncated, elapsed_ms}`. References come as
`{id,label,type}` with an English metadata prefix in `type` (`Catalog.Контрагенты`; params accept
both `Справочник.` and `Catalog.`), enum values as `{label,type}`, dates as stored. `truncated: true` — there were more
rows than `limit`. A syntax or execution error returns the 1C error text as a tool error
(`isError: true`).

Every call is audited in the log line `mcp.query.audit`: `tenant`, `sub`, `client_id`, the full
`query`, `params`, `limit`, `rows`, `truncated`, `duration_ms` and `error`, on top of the common
`mcp.tool.call` line.

**Example — "list errors today":**
```json
{
  "jsonrpc": "2.0",
  "method": "tools/call",
  "params": {
    "name": "event_log",
    "arguments": { "level": ["error"] }
  },
  "id": 4
}
```

---

## Error Responses

### REST API Errors

```json
{
  "error": "error_code",
  "message": "Human-readable message"
}
```

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `invalid_request` | Failed to parse request body |
| 400 | `validation_error` | Missing required fields or invalid values |
| 400 | `limit_exceeded` | Result exceeds max_rows limit |
| 401 | `unauthorized` | Missing, malformed or wrong Bearer token |
| 404 | `not_found` | Unknown route, unknown slug, or a database without an API token (REST is not exposed) |
| 400 / 401 / 502 | `onec_error` | 1C backend request failed — status is taken from 1C (400/401), otherwise 502. The `message` field mirrors 1C's `message` when the body is a structured `{error, message}` JSON. |

### Unsupported filter keys

A `filters` object is closed: every tool schema declares `additionalProperties: false`, and a
call carrying a key the tool does not declare is refused before it reaches 1C. The result is
an `isError` tool result naming both the offending and the supported keys:

```
unsupported filter [product_status sales_channel_ids] for tool "top_products";
supported filters: [customer_ids firm_ids product_ids warehouse_ids]
```

The refusal is deliberate. A key that is accepted and then dropped costs nothing to send and
everything to trust: 1C returns rows for the whole database, and the caller reads them as a
filtered sample with no way to tell the difference. Check `applied_filters` in a report
response to confirm which filters were actually applied.

### JSON-RPC Errors

| Code | Message | Description |
|------|---------|-------------|
| -32700 | Parse error | Request body is not valid JSON |
| -32600 | Invalid Request | `jsonrpc` is not `"2.0"` |
| -32601 | Method not found | Unknown method (`data` carries the method name) |
| -32602 | Invalid params | `tools/call` params cannot be parsed, or the tool name is unknown |
| -32000 | Unauthorized | Invalid/missing Bearer token — **static-token mode only** (`oauth.enabled = false`) |

`-32603 Internal error` is defined but never returned.

A request without `id` is a notification: it gets **HTTP 202** with no body, whatever its method.

Everything else that goes wrong inside `tools/call` is not a JSON-RPC error but a normal `result`
with `isError: true` and the reason in `content[].text`: arguments that do not fit the tool,
an unsupported filter key (see above), a scope the token lacks
(`permission denied: tool "<name>" requires scope "<scope>"`), cost measures without
`mcp:report:cost`, a tool the database's profile does not confirm
(`tool "<name>" is not available in this database`), and any 1C failure.

### OAuth Errors (MCP endpoint)

With OAuth enabled a missing, unknown, expired or wrong-audience token never reaches JSON-RPC.
The response is **HTTP 401** with a `WWW-Authenticate` header pointing the client at this
database's resource metadata, and an OAuth error body:

```
WWW-Authenticate: Bearer error="invalid_token", error_description="token is invalid or expired", resource_metadata="<public_url>/.well-known/oauth-protected-resource/<slug>/mcp"
```

```json
{"error": "invalid_token", "error_description": "token is invalid or expired"}
```

`error` is `invalid_token` (`missing bearer token`, `token is invalid or expired`,
`token audience does not match this resource`) or `server_error` when the token lookup itself
fails.
