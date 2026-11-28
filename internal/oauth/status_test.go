package oauth

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// loginAs проходит вход ключом, который 1С признаёт за учётку u1 с меткой ключа v1.
func loginAs(t *testing.T, srv *Server) (TokenResponse, string) {
	t.Helper()
	verifier, challenge := pkcePair("verifier-status-0123456789abcdefgh")
	clientID := registerClient(t, srv)
	code := codeFromRedirect(t, postAuthorize(srv, authorizeParams(clientID, challenge), "user-key"))
	return decodeTokens(t, exchangeCode(srv, code, clientID, verifier)), clientID
}

func TestRefreshRechecksAccount(t *testing.T) {
	tests := []struct {
		name      string
		status    *AccountStatus
		err       error
		wantCode  int
		wantScope string
		// tokenAlive — остаётся ли исходная цепочка рабочей после отказа.
		tokenAlive bool
	}{
		{name: "active", status: &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1"},
			wantCode: http.StatusOK, wantScope: "mcp:resolve mcp:report:sales mcp:report:cost"},
		{name: "scopes narrowed in 1C", status: &AccountStatus{Active: true, Scopes: []string{"mcp:resolve"}, KeyVersion: "v1"},
			wantCode: http.StatusOK, wantScope: "mcp:resolve"},
		{name: "scopes widened in 1C are not granted", status: &AccountStatus{Active: true, Scopes: append([]string{"mcp:admin:data"}, testScopes...), KeyVersion: "v1"},
			wantCode: http.StatusOK, wantScope: "mcp:resolve mcp:report:sales mcp:report:cost"},
		{name: "inactive", status: &AccountStatus{Active: false}, wantCode: http.StatusBadRequest},
		{name: "key rotated", status: &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v2"},
			wantCode: http.StatusBadRequest},
		{name: "no scopes left", status: &AccountStatus{Active: true, Scopes: []string{"mcp:report:money"}, KeyVersion: "v1"},
			wantCode: http.StatusBadRequest},
		{name: "1C without the endpoint", err: ErrStatusUnsupported,
			wantCode: http.StatusOK, wantScope: "mcp:resolve mcp:report:sales mcp:report:cost"},
		{name: "1C unavailable", err: errors.New("connection refused"),
			wantCode: http.StatusServiceUnavailable, tokenAlive: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServer(t, testStorage(t), "tenant1", func(ctx context.Context, key string) (*UserInfo, error) {
				return &UserInfo{Sub: "u1", Scopes: testScopes, KeyVersion: "v1"}, nil
			})
			tokens, clientID := loginAs(t, srv)

			var gotSub string
			srv.cfg.AccountStatus = func(ctx context.Context, sub string) (*AccountStatus, error) {
				gotSub = sub
				return tt.status, tt.err
			}

			rec := postRefresh(srv, tokens.RefreshToken, clientID, "")
			if gotSub != "u1" {
				t.Errorf("status asked for sub %q, want u1", gotSub)
			}
			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantCode, rec.Body.String())
			}
			if tt.wantCode == http.StatusOK {
				if got := decodeTokens(t, rec).Scope; got != tt.wantScope {
					t.Errorf("scope = %q, want %q", got, tt.wantScope)
				}
				return
			}

			srv.cfg.AccountStatus = nil
			again := postRefresh(srv, tokens.RefreshToken, clientID, "")
			if alive := again.Code == http.StatusOK; alive != tt.tokenAlive {
				t.Errorf("refresh after denial: status = %d, token alive = %v, want %v", again.Code, alive, tt.tokenAlive)
			}
			if !tt.tokenAlive {
				if r := callProtected(srv, tokens.AccessToken); r.Code != http.StatusUnauthorized {
					t.Errorf("access token after revoke: status = %d, want 401", r.Code)
				}
			}
		})
	}
}

func TestRefreshSkipsStatusForDevUser(t *testing.T) {
	srv := newTestServer(t, testStorage(t), "tenant1", nil)
	tokens, clientID := fullFlow(t, srv)
	srv.cfg.AccountStatus = func(ctx context.Context, sub string) (*AccountStatus, error) {
		t.Errorf("status asked for dev user %q", sub)
		return nil, errors.New("unexpected")
	}
	if rec := postRefresh(srv, tokens.RefreshToken, clientID, ""); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestRefreshKeepsKeyVersionAcrossRotations(t *testing.T) {
	srv := newTestServer(t, testStorage(t), "tenant1", func(ctx context.Context, key string) (*UserInfo, error) {
		return &UserInfo{Sub: "u1", Scopes: testScopes, KeyVersion: "v1"}, nil
	})
	tokens, clientID := loginAs(t, srv)
	version := "v1"
	srv.cfg.AccountStatus = func(ctx context.Context, sub string) (*AccountStatus, error) {
		return &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: version}, nil
	}

	next := decodeTokens(t, postRefresh(srv, tokens.RefreshToken, clientID, ""))
	version = "v2"
	if rec := postRefresh(srv, next.RefreshToken, clientID, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 — ключ перевыпущен после первой ротации", rec.Code)
	}
}

func statusServer(t *testing.T, status func() (*AccountStatus, error)) (*Server, TokenResponse, string) {
	t.Helper()
	srv := newTestServer(t, testStorage(t), "tenant1", func(ctx context.Context, key string) (*UserInfo, error) {
		return &UserInfo{Sub: "u1", Scopes: testScopes, KeyVersion: "v1"}, nil
	})
	tokens, clientID := loginAs(t, srv)
	srv.cfg.AccountStatus = func(ctx context.Context, sub string) (*AccountStatus, error) { return status() }
	return srv, tokens, clientID
}

func TestRefreshRequestedScopeCannotUndoNarrowing(t *testing.T) {
	srv, tokens, clientID := statusServer(t, func() (*AccountStatus, error) {
		return &AccountStatus{Active: true, Scopes: []string{"mcp:resolve"}, KeyVersion: "v1"}, nil
	})
	rec := postRefresh(srv, tokens.RefreshToken, clientID, "mcp:resolve mcp:report:sales mcp:report:cost")
	if got := decodeTokens(t, rec).Scope; got != "mcp:resolve" {
		t.Errorf("scope = %q, want mcp:resolve — запрошенный scope вернул права, снятые в 1С", got)
	}
}

func TestRefreshRevokesLegacyChainWithoutFamily(t *testing.T) {
	srv, tokens, clientID := statusServer(t, func() (*AccountStatus, error) {
		return &AccountStatus{Active: false}, nil
	})
	if _, err := srv.storage.db.Exec(`UPDATE refresh_tokens SET family = ''`); err != nil {
		t.Fatal(err)
	}
	if rec := postRefresh(srv, tokens.RefreshToken, clientID, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	srv.cfg.AccountStatus = nil
	if rec := postRefresh(srv, tokens.RefreshToken, clientID, ""); rec.Code == http.StatusOK {
		t.Error("refresh цепочки без family пережил отзыв учётки")
	}
}

func TestRefreshPeekFailureDoesNotSkipCheck(t *testing.T) {
	srv, tokens, clientID := statusServer(t, func() (*AccountStatus, error) {
		return &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1"}, nil
	})
	if _, err := srv.storage.db.Exec(`ALTER TABLE refresh_tokens RENAME COLUMN key_version TO kv_broken`); err != nil {
		t.Fatal(err)
	}
	if rec := postRefresh(srv, tokens.RefreshToken, clientID, ""); rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

func TestRefreshAdoptsKeyVersionForLegacyChain(t *testing.T) {
	version := "v7"
	srv, tokens, clientID := statusServer(t, func() (*AccountStatus, error) {
		return &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: version}, nil
	})
	if _, err := srv.storage.db.Exec(`UPDATE refresh_tokens SET key_version = ''`); err != nil {
		t.Fatal(err)
	}
	next := decodeTokens(t, postRefresh(srv, tokens.RefreshToken, clientID, ""))
	version = "v8"
	if rec := postRefresh(srv, next.RefreshToken, clientID, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 — метка, принятая на первом refresh, должна сверяться дальше", rec.Code)
	}
}

func TestRefreshReplayRevokesFamilyWithoutAskingOneC(t *testing.T) {
	calls := 0
	srv, tokens, clientID := statusServer(t, func() (*AccountStatus, error) {
		calls++
		return &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1"}, nil
	})
	next := decodeTokens(t, postRefresh(srv, tokens.RefreshToken, clientID, ""))
	if rec := postRefresh(srv, tokens.RefreshToken, clientID, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("replay: status = %d, want 400", rec.Code)
	}
	if calls != 1 {
		t.Errorf("1C asked %d times, want 1 — replay не должен ходить в 1С", calls)
	}
	if rec := postRefresh(srv, next.RefreshToken, clientID, ""); rec.Code != http.StatusBadRequest {
		t.Errorf("token after replay: status = %d, want 400 — цепочка должна быть отозвана", rec.Code)
	}
}

func TestRefreshStatusUnavailableAsksToRetry(t *testing.T) {
	srv, tokens, clientID := statusServer(t, func() (*AccountStatus, error) { return nil, nil })
	rec := postRefresh(srv, tokens.RefreshToken, clientID, "")
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("status = %d, Retry-After = %q, want 503 with Retry-After", rec.Code, rec.Header().Get("Retry-After"))
	}
}
