# Testing Guide

## Automated Tests

```bash
go test ./...
go test -race ./...
```

Tests live in these packages:

- `internal/mcp` — JSON-RPC handler, scope filtering of `tools/list` / `tools/call`, the
  capabilities profile (`testdata/upp_profile.json`) and `ToolScopes` consistency;
- `internal/oauth` — the authorization server end to end (DCR, authorize + PKCE, token, refresh, audience
  checks, tenant isolation, account re-check) and the SQLite storage;
- `internal/onec` — the 1C HTTP client, the resolve cache, capabilities parsing and request models;
- `internal/api` — `refs/resolve` and the client IP behind the rate limits;
- `internal/tenant` — the tenant store.

No real 1C is needed: 1C is replaced by `httptest` servers, SQLite is a temporary file under
`t.TempDir()` (pure-Go `modernc.org/sqlite`). No build tags, env vars or config files are
required. CI (`.github/workflows/deploy.yml`) runs `go test -v ./...` before every deploy.

---

## Testing Without 1C Backend

The following functionality can be tested without a real 1C backend.

### 1. Start the Server

```bash
go run ./cmd/server
```

**Expected output:**
```
time=2026-01-01T12:00:00.000+00:00 level=INFO msg="tenant registry reloaded" count=0
time=2026-01-01T12:00:00.000+00:00 level=INFO msg="admin UI enabled" path=/admin
time=2026-01-01T12:00:00.000+00:00 level=INFO msg="starting server" addr=0.0.0.0:8088
```

With `oauth.enabled = true` an `OAuth AS+RS enabled` line comes first.

---

### 2. Add a Database

A fresh install has no databases, so no `/{slug}/*` route exists yet. Open
<http://localhost:8088/admin> (Basic auth, `admin.username` / `admin.password` from
the config) and add one with slug `tenant1`, pointing at your 1C or a mock.

The examples below use that slug. With `oauth.enabled = false`, set the database's
static MCP token to `your-secret-token` so the `curl` calls below authenticate —
without a token and without OAuth the MCP route is deliberately not published.

For the REST examples (sections 9, 10 and "Testing With 1C Backend") also set the database's
API token to `your-api-token`. Without an API token the REST routes do not exist for that
database and every `/tenant1/resolve/*` / `/tenant1/reports/*` call returns 404:

```json
{"error":"not_found","message":"Endpoint not found"}
```

---

### 3. Health Check

```bash
curl http://localhost:8088/health
```

**Expected:**
```json
{"status":"ok"}
```

---

### 4. MCP Initialize

```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{"jsonrpc":"2.0","method":"initialize","id":1}'
```

**Expected:**
```json
{
  "jsonrpc": "2.0",
  "result": {
    "protocolVersion": "2024-11-05",
    "serverInfo": {"name": "mcp-sales-mvp", "version": "1.0.0"},
    "capabilities": {"tools": {}}
  },
  "id": 1
}
```

---

### 5. MCP List Tools

```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{"jsonrpc":"2.0","method":"tools/list","id":2}'
```

**Expected:** JSON with all tools from `GetTools()` in `internal/mcp/tools.go` and their
schemas — 43 at the time of writing (`resolve_customer`, `resolve_warehouse`, `sales_report`, …).

The list is not filtered by scopes here: a static token carries no scopes, scope filtering
applies only to OAuth tokens. It is narrowed only by the database's capabilities profile —
to the tools listed in `tools.available` of `GET /mcp/health`. Without a reachable 1C there is
no profile and the list is returned in full; against a real 1C expect fewer tools.

---

### 6. MCP Authentication

**Without token (should fail):**
```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"initialize","id":1}'
```

**Expected:**
```json
{"jsonrpc":"2.0","error":{"code":-32000,"message":"Unauthorized"},"id":null}
```

**With wrong token (should fail):**
```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer wrong-token' \
  -d '{"jsonrpc":"2.0","method":"initialize","id":1}'
```

**Expected:**
```json
{"jsonrpc":"2.0","error":{"code":-32000,"message":"Unauthorized"},"id":null}
```

---

### 7. JSON-RPC Error Handling

**Invalid JSON:**
```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d 'not json'
```

**Expected:**
```json
{"jsonrpc":"2.0","error":{"code":-32700,"message":"Parse error"},"id":null}
```

**Unknown method:**
```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{"jsonrpc":"2.0","method":"unknown","id":1}'
```

**Expected:**
```json
{"jsonrpc":"2.0","error":{"code":-32601,"message":"Method not found","data":"unknown"},"id":1}
```

**Invalid jsonrpc version:**
```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{"jsonrpc":"1.0","method":"initialize","id":1}'
```

**Expected:**
```json
{"jsonrpc":"2.0","error":{"code":-32600,"message":"Invalid Request"},"id":1}
```

**Unknown tool:**
```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"unknown_tool"},"id":1}'
```

**Expected:**
```json
{"jsonrpc":"2.0","error":{"code":-32602,"message":"Invalid params","data":"unknown tool: unknown_tool"},"id":1}
```

---

### 8. Tool Calls (Requires 1C)

Calling `tools/call` will attempt to connect to the configured 1C backend.

```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{
    "jsonrpc": "2.0",
    "method": "tools/call",
    "params": {
      "name": "resolve_customer",
      "arguments": {"query": "test"}
    },
    "id": 3
  }'
```

**Expected (without 1C):** Error response with connection failure message:
```json
{
  "jsonrpc": "2.0",
  "result": {
    "content": [{"type": "text", "text": "request failed: ..."}],
    "isError": true
  },
  "id": 3
}
```

---

### 9. REST API Authentication

**Without token (should fail):**
```bash
curl -X POST http://localhost:8088/tenant1/resolve/customer \
  -H 'Content-Type: application/json' \
  -d '{"query": "test"}'
```

**Expected:**
```json
{"error":"unauthorized","message":"Invalid or missing Bearer token"}
```

**With wrong token (should fail):**
```bash
curl -X POST http://localhost:8088/tenant1/resolve/customer \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer wrong-token' \
  -d '{"query": "test"}'
```

**Expected:**
```json
{"error":"unauthorized","message":"Invalid or missing Bearer token"}
```

---

### 10. REST API Validation

**Missing required field:**
```bash
curl -X POST http://localhost:8088/tenant1/resolve/customer \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-api-token' \
  -d '{}'
```

**Expected:**
```json
{"error":"validation_error","message":"Query is required"}
```

**Invalid measure:**
```bash
curl -X POST http://localhost:8088/tenant1/reports/sales \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-api-token' \
  -d '{"period":{"from":"2025-01-01","to":"2025-01-31"},"measures":["invalid"]}'
```

**Expected:**
```json
{"error":"validation_error","message":"Invalid measure: invalid. Supported: amount, avg_check, customers, qty, receipts"}
```

---

### 11. Graceful Shutdown

Press `Ctrl+C` in the terminal running the server.

**Expected:**
```
level=INFO msg="shutting down server"
level=INFO msg="server stopped"
```

---

## Testing With 1C Backend

When a 1C backend is available, you can test the full flow:

### Resolve Customer
```bash
curl -X POST http://localhost:8088/tenant1/resolve/customer \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-api-token' \
  -d '{"query": "Shatokhin", "limit": 5}'
```

### Resolve Warehouse
```bash
curl -X POST http://localhost:8088/tenant1/resolve/warehouse \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-api-token' \
  -d '{"query": "Office", "limit": 5}'
```

### Sales Report
```bash
curl -X POST http://localhost:8088/tenant1/reports/sales \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-api-token' \
  -d '{
    "period": {"from": "2025-12-01", "to": "2025-12-31"},
    "group_by": ["customer"],
    "measures": ["amount", "qty"]
  }'
```

### MCP Tool Call
```bash
curl -X POST http://localhost:8088/tenant1/mcp \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer your-secret-token' \
  -d '{
    "jsonrpc": "2.0",
    "method": "tools/call",
    "params": {
      "name": "sales_report",
      "arguments": {
        "period": {"from": "2025-12-01", "to": "2025-12-31"},
        "group_by": ["warehouse"]
      }
    },
    "id": 1
  }'
```
