package mcp

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/mcp-sales-mvp/internal/config"
	"example.com/mcp-sales-mvp/internal/oauth"
	"example.com/mcp-sales-mvp/internal/onec"
)

// queryFake — заглушка 1С для query: health с заданным списком инструментов и ответ
// /mcp/admin/query, заданный тестом.
type queryFake struct {
	mu        sync.Mutex
	available []string
	status    int
	response  string
	bodies    []map[string]any
	scopes    []string
}

func (f *queryFake) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.URL.Path == "/mcp/health" {
		payload, _ := json.Marshal(map[string]any{
			"status": "ok",
			"capabilities": map[string]any{
				"version": onec.CapabilitiesVersion,
				"tools":   map[string]any{"available": f.available},
			},
		})
		_, _ = w.Write(payload)
		return
	}

	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)

	f.mu.Lock()
	f.bodies = append(f.bodies, body)
	f.scopes = append(f.scopes, r.Header.Get("X-MCP-Scopes"))
	status, resp := f.status, f.response
	f.mu.Unlock()

	if r.URL.Path != "/mcp/admin/query" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if status != 0 {
		w.WriteHeader(status)
	}
	_, _ = io.WriteString(w, resp)
}

func (f *queryFake) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.bodies)
}

func newQueryHandler(t *testing.T, fake *queryFake) *Handler {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(srv.Close)

	client := onec.NewClient(onec.Settings{
		BaseURL:       srv.URL,
		Timeout:       2 * time.Second,
		ReportTimeout: 2 * time.Second,
	}, slog.New(slog.DiscardHandler))

	cfg := &config.Config{}
	cfg.Limits.MaxRows = 5000
	cfg.Limits.ResolveLimit = 10

	return NewHandler(client, cfg, "", slog.New(slog.DiscardHandler))
}

// rpcAs выполняет JSON-RPC вызов от имени ключа с заданными scopes.
func rpcAs(t *testing.T, h *Handler, scopes []string, method string, params any) json.RawMessage {
	t.Helper()

	p, _ := json.Marshal(params)
	body, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  json.RawMessage(p),
	})

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req = req.WithContext(oauth.ContextWithAuth(req.Context(), &oauth.AuthInfo{
		Sub:    "user-1",
		Scopes: scopes,
		Scope:  strings.Join(scopes, " "),
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal %s: %v", rec.Body.String(), err)
	}
	if envelope.Error != nil {
		t.Fatalf("%s returned a JSON-RPC error: %s", method, envelope.Error.Message)
	}
	return envelope.Result
}

func listedTools(t *testing.T, h *Handler, scopes []string) map[string]bool {
	t.Helper()

	var res ListToolsResult
	if err := json.Unmarshal(rpcAs(t, h, scopes, "tools/list", map[string]any{}), &res); err != nil {
		t.Fatalf("unmarshal tools/list: %v", err)
	}
	names := make(map[string]bool, len(res.Tools))
	for _, tool := range res.Tools {
		names[tool.Name] = true
	}
	return names
}

func callQueryAs(t *testing.T, h *Handler, scopes []string, args map[string]any) CallToolResult {
	t.Helper()

	var res CallToolResult
	raw := rpcAs(t, h, scopes, "tools/call", map[string]any{"name": ToolQuery, "arguments": args})
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("unmarshal tools/call: %v", err)
	}
	return res
}

func TestQueryVisibility(t *testing.T) {
	cases := []struct {
		name      string
		available []string
		scopes    []string
		want      bool
	}{
		{"scope and profile", []string{ToolQuery, ToolDocumentCard}, []string{ScopeAdminQuery}, true},
		{"no scope", []string{ToolQuery, ToolDocumentCard}, []string{ScopeAdminData}, false},
		{"profile without query", []string{ToolDocumentCard}, []string{ScopeAdminQuery, ScopeAdminData}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newQueryHandler(t, &queryFake{available: tc.available})
			if got := listedTools(t, h, tc.scopes)[ToolQuery]; got != tc.want {
				t.Errorf("query listed = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestQueryRejectedWithoutScope(t *testing.T) {
	fake := &queryFake{available: []string{ToolQuery}, response: `{"rows":[]}`}
	h := newQueryHandler(t, fake)

	res := callQueryAs(t, h, []string{ScopeAdminData, "mcp:admin:eventlog"}, map[string]any{"query": "ВЫБРАТЬ 1"})
	if !res.IsError || !strings.Contains(resultText(t, res), ScopeAdminQuery) {
		t.Fatalf("expected scope denial, got %+v", res)
	}
	if n := fake.calls(); n != 0 {
		t.Errorf("1C got %d calls, want none", n)
	}
}

func TestQueryRejectedWhenProfileLacksIt(t *testing.T) {
	fake := &queryFake{available: []string{ToolDocumentCard}}
	h := newQueryHandler(t, fake)

	res := callQueryAs(t, h, []string{ScopeAdminQuery}, map[string]any{"query": "ВЫБРАТЬ 1"})
	if !res.IsError || !strings.Contains(resultText(t, res), "not available in this database") {
		t.Fatalf("expected profile rejection, got %+v", res)
	}
	if n := fake.calls(); n != 0 {
		t.Errorf("1C got %d calls, want none", n)
	}
}

func TestQueryForwardsParamsAndLimit(t *testing.T) {
	const text = "ВЫБРАТЬ К.Ссылка ИЗ Справочник.Контрагенты КАК К ГДЕ К.Наименование ПОДОБНО &Маска И К.Ссылка В (&Список)"
	const answer = `{"columns":[{"name":"Ссылка","types":["Справочник.Контрагенты"]}],"rows":[[{"id":"g1","label":"А?","type":"Справочник.Контрагенты"}]],"count":1,"truncated":false,"elapsed_ms":5}`

	cases := []struct {
		name      string
		limit     any
		wantLimit any
	}{
		{"explicit", 50, float64(50)},
		{"as string", "200", float64(200)},
		{"over max", 50000, float64(QueryMaxLimit)},
		{"omitted", nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &queryFake{available: []string{ToolQuery}, response: answer}
			h := newQueryHandler(t, fake)

			args := map[string]any{
				"query": text,
				"params": map[string]any{
					"Маска":  "%?%",
					"Список": []any{map[string]any{"type": "Справочник.Контрагенты", "id": "g1"}},
				},
			}
			if tc.limit != nil {
				args["limit"] = tc.limit
			}

			res := callQueryAs(t, h, []string{ScopeAdminQuery}, args)
			if res.IsError {
				t.Fatalf("query failed: %s", resultText(t, res))
			}
			if resultText(t, res) != answer {
				t.Errorf("result not passed through: %s", resultText(t, res))
			}

			body := fake.bodies[0]
			if body["query"] != text {
				t.Errorf("query = %v", body["query"])
			}
			if body["limit"] != tc.wantLimit {
				t.Errorf("limit = %v, want %v", body["limit"], tc.wantLimit)
			}
			params, _ := body["params"].(map[string]any)
			if params["Маска"] != "%?%" {
				t.Errorf("params.Маска = %v", params["Маска"])
			}
			list, _ := params["Список"].([]any)
			if len(list) != 1 {
				t.Fatalf("params.Список = %v", params["Список"])
			}
			if ref, _ := list[0].(map[string]any); ref["id"] != "g1" || ref["type"] != "Справочник.Контрагенты" {
				t.Errorf("reference param = %v", list[0])
			}
			if !strings.Contains(fake.scopes[0], ScopeAdminQuery) {
				t.Errorf("X-MCP-Scopes = %q", fake.scopes[0])
			}
		})
	}
}

// Параметры, присланные строкой JSON, разворачиваются; сам текст запроса — никогда.
func TestQueryUnstringifiesParamsOnly(t *testing.T) {
	fake := &queryFake{available: []string{ToolQuery}, response: `{"rows":[],"count":0}`}
	h := newQueryHandler(t, fake)

	res := callQueryAs(t, h, []string{ScopeAdminQuery}, map[string]any{
		"query":  `[1]`,
		"params": `{"Контрагент":{"type":"Справочник.Контрагенты","id":"g1"}}`,
	})
	if res.IsError {
		t.Fatalf("query failed: %s", resultText(t, res))
	}

	body := fake.bodies[0]
	if body["query"] != `[1]` {
		t.Errorf("query text was rewritten: %v", body["query"])
	}
	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("params reached 1C as %T", body["params"])
	}
	if ref, _ := params["Контрагент"].(map[string]any); ref["id"] != "g1" {
		t.Errorf("params.Контрагент = %v", params["Контрагент"])
	}
}

func TestQuery1CErrorReachesModel(t *testing.T) {
	const msg = "{(1, 1)}: Ошибка синтаксиса: ожидается ВЫБРАТЬ"
	fake := &queryFake{
		available: []string{ToolQuery},
		status:    http.StatusBadRequest,
		response:  `{"error":"` + msg + `"}`,
	}
	h := newQueryHandler(t, fake)

	res := callQueryAs(t, h, []string{ScopeAdminQuery}, map[string]any{"query": "ВЫБРАТ 1"})
	if !res.IsError {
		t.Fatal("1C 400 did not become a tool error")
	}
	if !strings.Contains(resultText(t, res), msg) {
		t.Errorf("1C error text lost: %s", resultText(t, res))
	}
}

func TestQueryEmptyTextNotSent(t *testing.T) {
	fake := &queryFake{available: []string{ToolQuery}}
	h := newQueryHandler(t, fake)

	res := callQueryAs(t, h, []string{ScopeAdminQuery}, map[string]any{"query": "  "})
	if !res.IsError {
		t.Fatal("empty query accepted")
	}
	if n := fake.calls(); n != 0 {
		t.Errorf("1C got %d calls, want none", n)
	}
}

// Аудит query пишет текст запроса целиком, число строк и truncated.
func TestQueryAudit(t *testing.T) {
	fake := &queryFake{available: []string{ToolQuery}, response: `{"rows":[[1],[2]],"count":2,"truncated":true}`}

	srv := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(srv.Close)

	var buf bytes.Buffer
	var mu sync.Mutex
	logger := slog.New(slog.NewJSONHandler(&lockedWriter{w: &buf, mu: &mu}, nil)).With("tenant", "rior")
	client := onec.NewClient(onec.Settings{BaseURL: srv.URL, Timeout: time.Second, ReportTimeout: time.Second}, slog.New(slog.DiscardHandler))
	h := NewHandler(client, &config.Config{}, "", logger)

	const text = "ВЫБРАТЬ К.Код ИЗ Справочник.Контрагенты КАК К"
	callQueryAs(t, h, []string{ScopeAdminQuery}, map[string]any{"query": text})

	mu.Lock()
	defer mu.Unlock()
	var entry map[string]any
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.Contains(line, "mcp.query.audit") {
			_ = json.Unmarshal([]byte(line), &entry)
		}
	}
	if entry == nil {
		t.Fatalf("no audit line in %s", buf.String())
	}
	if entry["query"] != text || entry["sub"] != "user-1" || entry["tenant"] != "rior" ||
		entry["rows"] != float64(2) || entry["truncated"] != true {
		t.Errorf("audit entry = %v", entry)
	}
}

type lockedWriter struct {
	w  io.Writer
	mu *sync.Mutex
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}
