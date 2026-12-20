package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/mcp-sales-mvp/internal/oauth"
)

// TestRateLimitClientIP: лимитер на OAuth-маршрутах считает по X-Real-IP только от nginx на
// loopback; True-Client-IP и X-Forwarded-For клиента лимит не обходят. Реестр пуст, поэтому
// пропущенный лимитером запрос получает 404, отбитый — 429.
func TestRateLimitClientIP(t *testing.T) {
	const limit = 3

	tests := []struct {
		name       string
		remoteAddr func(i int) string
		headers    func(i int) map[string]string
		wantLast   int
	}{
		{
			name:       "rotating True-Client-IP behind nginx",
			remoteAddr: func(int) string { return "127.0.0.1:40000" },
			headers: func(i int) map[string]string {
				return map[string]string{"X-Real-IP": "203.0.113.7", "True-Client-IP": fmt.Sprintf("198.51.100.%d", i+1)}
			},
			wantLast: http.StatusTooManyRequests,
		},
		{
			name:       "rotating X-Forwarded-For behind nginx",
			remoteAddr: func(int) string { return "127.0.0.1:40000" },
			headers: func(i int) map[string]string {
				return map[string]string{"X-Real-IP": "203.0.113.7", "X-Forwarded-For": fmt.Sprintf("198.51.100.%d, 203.0.113.7", i+1)}
			},
			wantLast: http.StatusTooManyRequests,
		},
		{
			name:       "rotating X-Real-IP from ipv6 loopback is honoured",
			remoteAddr: func(int) string { return "[::1]:40000" },
			headers: func(i int) map[string]string {
				return map[string]string{"X-Real-IP": fmt.Sprintf("198.51.100.%d", i+1)}
			},
			wantLast: http.StatusNotFound,
		},
		{
			name:       "rotating X-Real-IP from non-loopback peer is ignored",
			remoteAddr: func(int) string { return "192.0.2.10:40000" },
			headers: func(i int) map[string]string {
				return map[string]string{"X-Real-IP": fmt.Sprintf("198.51.100.%d", i+1)}
			},
			wantLast: http.StatusTooManyRequests,
		},
		{
			name:       "distinct direct peers have separate buckets",
			remoteAddr: func(i int) string { return fmt.Sprintf("192.0.2.%d:40000", i+1) },
			headers:    func(int) map[string]string { return nil },
			wantLast:   http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logger := slog.New(slog.DiscardHandler)
			limiters := &OAuthLimiters{Authorize: oauth.NewFixedWindowLimiter(limit, time.Minute)}
			router := NewRouter(NewRegistry(nil, logger), nil, limiters, logger)

			var last int
			for i := 0; i <= limit; i++ {
				req := httptest.NewRequest(http.MethodPost, "/dark/oauth/authorize", nil)
				req.RemoteAddr = tc.remoteAddr(i)
				for k, v := range tc.headers(i) {
					req.Header.Set(k, v)
				}
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if i < limit && rec.Code != http.StatusNotFound {
					t.Fatalf("request %d: status %d, want 404 (under limit)", i+1, rec.Code)
				}
				last = rec.Code
			}
			if last != tc.wantLast {
				t.Fatalf("request %d: status %d, want %d", limit+1, last, tc.wantLast)
			}
		})
	}
}
