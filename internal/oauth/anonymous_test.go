package oauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// anonymousOf предъявляет access-токен ресурсу и возвращает признак «без имён», который
// увидел обработчик инструмента.
func anonymousOf(t *testing.T, srv *Server, token string) bool {
	t.Helper()
	var info *AuthInfo
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info = FromContext(r.Context())
	})).ServeHTTP(rec, req)
	if info == nil {
		t.Fatalf("token rejected: %d %s", rec.Code, rec.Body.String())
	}
	return info.Anonymous
}

func boolPtr(b bool) *bool { return &b }

// anonServer — база, где 1С признаёт ключ за учётку аудита с признаком anonymous.
func anonServer(t *testing.T) *Server {
	t.Helper()
	return newTestServer(t, testStorage(t), "tenant1", func(ctx context.Context, key string) (*UserInfo, error) {
		return &UserInfo{Sub: "audit", Scopes: testScopes, KeyVersion: "v1", Anonymous: true}, nil
	})
}

// TestAnonymousFixedAtLogin — признак из 1С попадает в токен, а запрошенный клиентом scope
// на него не влияет: это не scope, его нельзя «не запросить».
func TestAnonymousFixedAtLogin(t *testing.T) {
	for _, scope := range []string{strings.Join(testScopes, " "), "mcp:resolve", ""} {
		t.Run("scope="+scope, func(t *testing.T) {
			srv := anonServer(t)
			verifier, challenge := pkcePair("verifier-anon-0123456789abcdefghijk")
			clientID := registerClient(t, srv)
			params := authorizeParams(clientID, challenge)
			if scope == "" {
				params.Del("scope")
			} else {
				params.Set("scope", scope)
			}
			code := codeFromRedirect(t, postAuthorize(srv, params, "audit-key"))
			tokens := decodeTokens(t, exchangeCode(srv, code, clientID, verifier))
			if !anonymousOf(t, srv, tokens.AccessToken) {
				t.Fatal("anonymous account got a token without the flag")
			}
		})
	}
}

// TestAnonymousSurvivesRefresh — на refresh признак берётся из свежего статуса 1С; клиент
// не может его снять ни сужением scope, ни чем-то ещё. Снимает только явный false из 1С.
func TestAnonymousSurvivesRefresh(t *testing.T) {
	tests := []struct {
		name    string
		status  *AccountStatus
		scope   string
		wantAno bool
	}{
		{name: "status keeps the flag", status: &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1", Anonymous: boolPtr(true)}, wantAno: true},
		{name: "narrowed scope keeps the flag", status: &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1", Anonymous: boolPtr(true)}, scope: "mcp:resolve", wantAno: true},
		{name: "status without the field keeps the flag", status: &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1"}, wantAno: true},
		{name: "1C without status endpoint keeps the flag", wantAno: true},
		{name: "explicit false from 1C clears it", status: &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1", Anonymous: boolPtr(false)}, wantAno: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := anonServer(t)
			tokens, clientID := loginAs(t, srv)
			srv.cfg.AccountStatus = func(ctx context.Context, sub string) (*AccountStatus, error) {
				if tt.status == nil {
					return nil, ErrStatusUnsupported
				}
				return tt.status, nil
			}

			rec := postRefresh(srv, tokens.RefreshToken, clientID, tt.scope)
			if rec.Code != http.StatusOK {
				t.Fatalf("refresh: %d %s", rec.Code, rec.Body.String())
			}
			next := decodeTokens(t, rec)
			if got := anonymousOf(t, srv, next.AccessToken); got != tt.wantAno {
				t.Fatalf("anonymous after refresh = %v, want %v", got, tt.wantAno)
			}

			// И на следующей ротации признак не теряется.
			rec = postRefresh(srv, next.RefreshToken, clientID, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("second refresh: %d %s", rec.Code, rec.Body.String())
			}
			if got := anonymousOf(t, srv, decodeTokens(t, rec).AccessToken); got != tt.wantAno {
				t.Fatalf("anonymous after second refresh = %v, want %v", got, tt.wantAno)
			}
		})
	}
}

// TestAnonymousSetByStatus — учётка, которой признак поставили в 1С после входа, получает
// его на ближайшем refresh.
func TestAnonymousSetByStatus(t *testing.T) {
	srv := newTestServer(t, testStorage(t), "tenant1", func(ctx context.Context, key string) (*UserInfo, error) {
		return &UserInfo{Sub: "u1", Scopes: testScopes, KeyVersion: "v1"}, nil
	})
	tokens, clientID := loginAs(t, srv)
	if anonymousOf(t, srv, tokens.AccessToken) {
		t.Fatal("regular account got the flag")
	}
	srv.cfg.AccountStatus = func(ctx context.Context, sub string) (*AccountStatus, error) {
		return &AccountStatus{Active: true, Scopes: testScopes, KeyVersion: "v1", Anonymous: boolPtr(true)}, nil
	}
	rec := postRefresh(srv, tokens.RefreshToken, clientID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh: %d %s", rec.Code, rec.Body.String())
	}
	if !anonymousOf(t, srv, decodeTokens(t, rec).AccessToken) {
		t.Fatal("flag set in 1C did not reach the chain")
	}
}
