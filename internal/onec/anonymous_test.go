package onec

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"example.com/mcp-sales-mvp/internal/oauth"
)

// TestResolveCacheSplitsAnonymous — в режиме «без имён» 1С отвечает иначе, поэтому выдача
// для такой учётки и для обычной не должна делить запись кэша.
func TestResolveCacheSplitsAnonymous(t *testing.T) {
	var (
		mu      sync.Mutex
		headers []string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		headers = append(headers, r.Header.Get(HeaderAnonymous))
		mu.Unlock()
		_, _ = io.WriteString(w, `{"candidates":[]}`)
	}))
	defer srv.Close()

	c := NewClient(Settings{BaseURL: srv.URL, Timeout: 2 * time.Second, ResolveCacheTTL: time.Minute},
		slog.New(slog.DiscardHandler))
	defer c.Close()

	anon := oauth.ContextWithAuth(context.Background(), &oauth.AuthInfo{Sub: "audit", Anonymous: true})
	plain := oauth.ContextWithAuth(context.Background(), &oauth.AuthInfo{Sub: "u1"})

	for _, ctx := range []context.Context{anon, anon, plain, plain} {
		if _, err := c.ResolveCustomer(ctx, "Петренко", 10, false); err != nil {
			t.Fatal(err)
		}
	}

	mu.Lock()
	defer mu.Unlock()
	if len(headers) != 2 || headers[0] != "1" || headers[1] != "" {
		t.Fatalf("1C calls with %s = %q, want [1 \"\"]", HeaderAnonymous, headers)
	}
}
