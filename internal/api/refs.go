package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"example.com/mcp-sales-mvp/internal/oauth"
	"example.com/mcp-sales-mvp/internal/onec"
)

// ScopeResolveRefs — право разворачивать UUID в наименования. Выдаётся в 1С только учётке
// OpsCore: она показывает людям имена в отчётах агента аудита, которому имена не видны.
// Ни один инструмент MCP этим правом не закрыт, поэтому в supported_scopes OAuth оно не попадает.
const ScopeResolveRefs = "mcp:resolve:refs"

// MaxResolveRefs — потолок ссылок в одном запросе.
const MaxResolveRefs = 500

var (
	refTypeRe = regexp.MustCompile(`^(Catalog|Document|ChartOfAccounts|ChartOfCharacteristicTypes|ChartOfCalculationTypes|ExchangePlan|BusinessProcess|Task)\.[\p{L}\p{N}_]+$`)
	refUUIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// refTypeUser — пользователь ИБ (автор события журнала регистрации), не элемент справочника.
const refTypeUser = "User"

// ResolveRefsRequest — тело POST /{slug}/refs/resolve.
type ResolveRefsRequest struct {
	Items []onec.Ref `json:"items"`
}

// ResolvedRef — ответ по одной ссылке, в порядке запроса.
type ResolvedRef struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Label string `json:"label"`
	Found bool   `json:"found"`
}

// ResolveRefsResponse — ответ POST /{slug}/refs/resolve.
type ResolveRefsResponse struct {
	Items []ResolvedRef `json:"items"`
}

// serveResolveRefs — пакетный разворот ссылок для OpsCore.
//
// Аутентификация — MCP-ключ учётки 1С в Bearer, проверенный через /mcp/auth/verify (с кэшем
// базы), а не OAuth: серверу OpsCore негде пройти интерактивный вход. Ключ живёт в 1С —
// отзыв и перевыпуск работают как у любой учётки, гейт его не хранит. Учётке в режиме
// «без имён» отказ всегда, какие бы права у неё ни были.
func serveResolveRefs(t *Tenant, w http.ResponseWriter, r *http.Request) {
	if t.Verifier == nil {
		notFoundHandler(w, r)
		return
	}
	log := t.Handler.logger

	key, ok := bearerToken(r)
	if !ok {
		writeUnauthorized(w)
		return
	}
	user, err := t.Verifier.Verify(r.Context(), key)
	if err != nil {
		if keyRejected(err) {
			log.Warn("refs.resolve.refused", "reason", "invalid_key", "remote", oauth.ClientIP(r))
			writeUnauthorized(w)
			return
		}
		log.Error("refs.resolve.verify_failed", "error", err)
		t.Handler.writeError(w, http.StatusServiceUnavailable, "onec_unavailable", "key verification is temporarily unavailable")
		return
	}

	info := &oauth.AuthInfo{
		Sub:       user.Sub,
		Scope:     oauth.ScopesToString(user.Scopes),
		Scopes:    user.Scopes,
		Tenant:    t.Slug,
		Anonymous: user.Anonymous,
	}
	if info.Anonymous {
		log.Warn("refs.resolve.refused", "reason", "anonymous_account", "sub", info.Sub)
		t.Handler.writeError(w, http.StatusForbidden, "forbidden", "account is in anonymous mode")
		return
	}
	if !info.HasScope(ScopeResolveRefs) {
		log.Warn("refs.resolve.refused", "reason", "scope_denied", "sub", info.Sub)
		t.Handler.writeError(w, http.StatusForbidden, "forbidden", "scope "+ScopeResolveRefs+" is required")
		return
	}

	var req ResolveRefsRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		t.Handler.writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	items, msg := normalizeRefs(req.Items)
	if msg != "" {
		t.Handler.writeError(w, http.StatusBadRequest, "invalid_request", msg)
		return
	}

	resp, err := t.Client.ResolveRefs(oauth.ContextWithAuth(r.Context(), info), items)
	if err != nil {
		log.Error("refs.resolve.failed", "sub", info.Sub, "items", len(items), "error", err)
		t.Handler.writeOneCError(w, err, "failed to resolve refs")
		return
	}

	found := make(map[onec.Ref]string, len(resp.Items))
	for _, it := range resp.Items {
		if (it.Found != nil && !*it.Found) || it.Label == "" {
			continue
		}
		found[onec.Ref{Type: it.Type, ID: strings.ToLower(it.ID)}] = it.Label
	}
	out := ResolveRefsResponse{Items: make([]ResolvedRef, 0, len(items))}
	for _, ref := range items {
		label, ok := found[ref]
		out.Items = append(out.Items, ResolvedRef{Type: ref.Type, ID: ref.ID, Label: label, Found: ok})
	}

	log.Info("refs.resolve", "sub", info.Sub, "items", len(items), "found", len(found))
	t.Handler.writeJSON(w, http.StatusOK, out)
}

// normalizeRefs проверяет формат и схлопывает дубли, сохраняя порядок. UUID приводится к
// нижнему регистру: 1С отдаёт его так, и сравнение ответа с запросом идёт по строке.
func normalizeRefs(in []onec.Ref) ([]onec.Ref, string) {
	if len(in) == 0 {
		return nil, "items is required"
	}
	seen := make(map[onec.Ref]bool, len(in))
	out := make([]onec.Ref, 0, len(in))
	for _, it := range in {
		ref := onec.Ref{Type: strings.TrimSpace(it.Type), ID: strings.ToLower(strings.TrimSpace(it.ID))}
		if ref.Type != refTypeUser && !refTypeRe.MatchString(ref.Type) {
			return nil, "invalid type: " + clip(it.Type)
		}
		if !refUUIDRe.MatchString(ref.ID) {
			return nil, "invalid id: " + clip(it.ID)
		}
		if seen[ref] {
			continue
		}
		seen[ref] = true
		out = append(out, ref)
	}
	if len(out) > MaxResolveRefs {
		return nil, "too many items: at most 500 per request"
	}
	return out, ""
}

// clip укорачивает эхо клиентского ввода в сообщении об ошибке.
func clip(s string) string {
	if r := []rune(s); len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

func bearerToken(r *http.Request) (string, bool) {
	parts := strings.SplitN(r.Header.Get("Authorization"), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}

// keyRejected — 1С ответила по существу (4xx): ключ не принят. Сеть и 5xx — сбой проверки,
// а не отказ, и клиенту это должно быть видно (повторить, а не перевыпускать ключ).
func keyRejected(err error) bool {
	var apiErr *onec.APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode >= 400 && apiErr.StatusCode < 500
	}
	var stErr *onec.HTTPStatusError
	if errors.As(err, &stErr) {
		return stErr.StatusCode >= 400 && stErr.StatusCode < 500
	}
	return false
}
