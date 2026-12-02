package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

const (
	refA = "11111111-2222-4333-8444-555555555555"
	refB = "22222222-3333-4444-8555-666666666666"
	refU = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
)

// refsFake — 1С: /mcp/resolve/refs отдаёт имена для refA и пользователя, refB не находит.
type refsFake struct {
	mu      sync.Mutex
	calls   int
	headers http.Header
	body    onec.ResolveRefsRequest
}

func (f *refsFake) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/mcp/resolve/refs" {
		http.NotFound(w, r)
		return
	}
	raw, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.calls++
	f.headers = r.Header.Clone()
	_ = json.Unmarshal(raw, &f.body)
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"items":[
		{"type":"Catalog.Контрагенты","id":"`+strings.ToUpper(refA)+`","label":"ФОП Петренко Олена"},
		{"type":"Catalog.Склады","id":"`+refB+`","label":"","found":false},
		{"type":"User","id":"`+refU+`","label":"Коваленко Ірина"}]}`)
}

var refsKeys = map[string]*oauth.UserInfo{
	"opscore-key": {Sub: "opscore", Scopes: []string{ScopeResolveRefs}},
	"audit-key":   {Sub: "audit", Scopes: []string{"mcp:resolve", ScopeResolveRefs}, Anonymous: true},
	"plain-key":   {Sub: "plain", Scopes: []string{"mcp:resolve"}},
}

func newRefsTenant(t *testing.T, withVerifier bool) (*Tenant, *refsFake) {
	t.Helper()
	fake := &refsFake{}
	srv := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(srv.Close)

	logger := slog.New(slog.DiscardHandler)
	client := onec.NewClient(onec.Settings{BaseURL: srv.URL, Timeout: 2 * time.Second, ReportTimeout: 2 * time.Second}, logger)
	t.Cleanup(client.Close)

	tn := &Tenant{Slug: "dark", Handler: NewHandler(client, &config.Config{}, logger), Client: client}
	if withVerifier {
		tn.Verifier = oauth.NewCachedVerifier(func(ctx context.Context, key string) (*oauth.UserInfo, error) {
			if u, ok := refsKeys[key]; ok {
				return u, nil
			}
			if key == "down-key" {
				return nil, errors.New("connection refused")
			}
			return nil, &onec.APIError{StatusCode: http.StatusUnauthorized, Code: "unauthorized"}
		}, time.Minute)
	}
	return tn, fake
}

func postRefs(tn *Tenant, key string, body any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/dark/refs/resolve", bytes.NewReader(raw))
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	rec := httptest.NewRecorder()
	serveResolveRefs(tn, rec, req)
	return rec
}

func refsBody(refs ...onec.Ref) map[string]any {
	return map[string]any{"items": refs}
}

func TestResolveRefsForOpsCore(t *testing.T) {
	tn, fake := newRefsTenant(t, true)

	rec := postRefs(tn, "opscore-key", refsBody(
		onec.Ref{Type: "Catalog.Контрагенты", ID: refA},
		onec.Ref{Type: "Catalog.Склады", ID: strings.ToUpper(refB)},
		onec.Ref{Type: "Catalog.Контрагенты", ID: strings.ToUpper(refA)},
		onec.Ref{Type: "User", ID: refU},
	))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp ResolveRefsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	want := []ResolvedRef{
		{Type: "Catalog.Контрагенты", ID: refA, Label: "ФОП Петренко Олена", Found: true},
		{Type: "Catalog.Склады", ID: refB, Label: "", Found: false},
		{Type: "User", ID: refU, Label: "Коваленко Ірина", Found: true},
	}
	if fmt.Sprint(resp.Items) != fmt.Sprint(want) {
		t.Fatalf("items = %+v\nwant  %+v", resp.Items, want)
	}

	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.body.Items) != 3 {
		t.Fatalf("1C got %d items, want 3 (duplicates collapsed)", len(fake.body.Items))
	}
	if fake.headers.Get("X-MCP-Sub") != "opscore" || fake.headers.Get("X-MCP-Scopes") != ScopeResolveRefs {
		t.Fatalf("1C headers: sub=%q scopes=%q", fake.headers.Get("X-MCP-Sub"), fake.headers.Get("X-MCP-Scopes"))
	}
	if fake.headers.Get(onec.HeaderAnonymous) != "" {
		t.Fatal("anonymous header sent for OpsCore")
	}
}

func TestResolveRefsRefusals(t *testing.T) {
	tooMany := make([]onec.Ref, MaxResolveRefs+1)
	for i := range tooMany {
		tooMany[i] = onec.Ref{Type: "Catalog.Товары", ID: fmt.Sprintf("00000000-0000-0000-0000-%012d", i)}
	}
	ok := refsBody(onec.Ref{Type: "Catalog.Контрагенты", ID: refA})

	tests := []struct {
		name     string
		verifier bool
		key      string
		body     any
		want     int
	}{
		{name: "anonymous account, even with the scope", verifier: true, key: "audit-key", body: ok, want: http.StatusForbidden},
		{name: "account without the scope", verifier: true, key: "plain-key", body: ok, want: http.StatusForbidden},
		{name: "unknown key", verifier: true, key: "wrong", body: ok, want: http.StatusUnauthorized},
		{name: "no bearer", verifier: true, body: ok, want: http.StatusUnauthorized},
		{name: "1C unavailable", verifier: true, key: "down-key", body: ok, want: http.StatusServiceUnavailable},
		{name: "too many refs", verifier: true, key: "opscore-key", body: refsBody(tooMany...), want: http.StatusBadRequest},
		{name: "empty", verifier: true, key: "opscore-key", body: refsBody(), want: http.StatusBadRequest},
		{name: "bad type", verifier: true, key: "opscore-key", body: refsBody(onec.Ref{Type: "Справочник.Контрагенты", ID: refA}), want: http.StatusBadRequest},
		{name: "bad id", verifier: true, key: "opscore-key", body: refsBody(onec.Ref{Type: "Catalog.Контрагенты", ID: "{" + refA + "}"}), want: http.StatusBadRequest},
		{name: "oauth off", verifier: false, key: "opscore-key", body: ok, want: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tn, fake := newRefsTenant(t, tt.verifier)
			rec := postRefs(tn, tt.key, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("status %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if fake.calls != 0 {
				t.Fatalf("1C called %d times on a refused request", fake.calls)
			}
		})
	}
}
