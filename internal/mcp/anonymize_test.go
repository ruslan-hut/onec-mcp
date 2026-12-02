package mcp

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/mcp-sales-mvp/internal/config"
	"example.com/mcp-sales-mvp/internal/oauth"
	"example.com/mcp-sales-mvp/internal/onec"
)

const (
	anonUUID   = "11111111-2222-4333-8444-555555555555"
	anonUserID = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	// anonName — имя, которого не должно быть ни в одном ответе учётке «без имён».
	anonName = "Петренко Олена"
)

// anonFixture — ответ 1С, в котором имя лежит во всех известных местах сразу: ссылки на
// справочники с type и без, представление карточки справочника, свободный текст реквизитов
// и строк, журнал (автор, текст, объект, matched_users), телефон кандидата. Форма — объединение
// ответов всех инструментов, чтобы один фикстурный ответ годился для каждого из них.
var anonFixture = `{
  "candidates": [{"id": "` + anonUUID + `", "label": "ФОП ` + anonName + `", "phone": "+380 ` + anonName + `",
                  "city": "` + anonName + `", "code": "001", "archived": false,
                  "status": {"code": "active", "label": "Активна"}}],
  "columns": [{"name": "customer", "type": "ref", "types": ["Catalog.Контрагенты", "Строка"]}],
  "fields": ["Получатель", "Регистратор"],
  "rows": [[{"id": "` + anonUUID + `", "label": "` + anonName + `", "type": "Catalog.Контрагенты"}, "` + anonName + `", 12.5,
            {"label": "Придбання", "type": "Enum.ВидыОперацийПриходнойНакладной"}, "2026-12-01T16:27:00"]],
  "totals": {"amount": 12.5},
  "applied_filters": {"customers": [{"id": "` + anonUUID + `", "label": "` + anonName + `"}]},
  "id": "` + anonUUID + `",
  "object_type": "Catalog.Контрагенты",
  "presentation": "` + anonName + `",
  "header": {"code": "001", "description": "` + anonName + `", "number": "А-00000042", "date": "2026-12-01T16:27:00"},
  "attributes": {
    "Контрагент": {"id": "` + anonUUID + `", "label": "` + anonName + `", "type": "Catalog.Контрагенты"},
    "Фирма": {"id": "` + anonUUID + `", "label": "ФОП ` + anonName + `", "type": "Catalog.Фирмы"},
    "Автор": {"id": "` + anonUUID + `", "label": "` + anonName + `", "type": "Catalog.Пользователи"},
    "ТипЦены": {"id": "` + anonUUID + `", "label": "` + anonName + `", "type": "ChartOfCharacteristicTypes.ТипыЦен"},
    "Валюта": {"id": "` + anonUUID + `", "label": "грн.", "type": "Catalog.Валюты"},
    "ВидОперации": {"label": "Придбання", "type": "Enum.ВидыОперацийПриходнойНакладной"},
    "Основание": {"id": "` + anonUUID + `", "label": "Заявка на оплату №17 (01.12.2026)", "type": "Document.ЗаявкаНаОплату"},
    "ПримечаниеДокумента": "звонила ` + anonName + `",
    "Комментарий": "",
    "ДатаПоставки": "2026-12-08T00:00:00",
    "СуммаДокумента": 7036.5
  },
  "tables": {"Товары": {"total_rows": 1, "rows": [{"line": 1, "Артикул": "ART-001", "Примечание": "` + anonName + `",
             "Товар": {"id": "` + anonUUID + `", "label": "` + anonName + `", "type": "Catalog.Товары"}}]}},
  "records": [{"Получатель": "` + anonName + `", "Регистратор": {"id": "` + anonUUID + `", "label": "Чек №101 (01.12.2026)", "type": "Document.Чек"}}],
  "events": [{"date": "2026-12-01T16:32:59", "level": "information", "user": "` + anonName + `", "user_id": "` + anonUserID + `",
              "event": "_$Data$_.Update", "event_presentation": "Дані. Змінення", "comment": "змінено ` + anonName + `",
              "metadata": "Справочник. Контрагенты", "object": "` + anonName + `", "session": 3928}],
  "matched_users": ["` + anonName + `"],
  "jobs": [{"name": "Фискализация", "runs": [{"begin": "2026-12-01T16:00:00", "state": "Failed", "error": "чек ` + anonName + `"}]}],
  "doc_type": "Document.ПриходнаяНакладная",
  "count": 1
}`

// anonFake — заглушка 1С: health с полным профилем, на всё остальное — anonFixture.
// Запоминает заголовок режима «без имён», с которым пришли вызовы.
type anonFake struct {
	mu      sync.Mutex
	headers []string
}

func (f *anonFake) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/mcp/health" {
		_, _ = io.WriteString(w, fullProfileHealth())
		return
	}
	f.mu.Lock()
	f.headers = append(f.headers, r.Header.Get(onec.HeaderAnonymous))
	f.mu.Unlock()
	_, _ = io.WriteString(w, anonFixture)
}

func newAnonHandler(t *testing.T, keep []string) (*Handler, *anonFake) {
	t.Helper()

	fake := &anonFake{}
	srv := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(srv.Close)

	client := onec.NewClient(onec.Settings{
		BaseURL:         srv.URL,
		Timeout:         2 * time.Second,
		ReportTimeout:   2 * time.Second,
		ResolveCacheTTL: time.Minute,
	}, slog.New(slog.DiscardHandler))

	cfg := &config.Config{}
	cfg.Limits.MaxRows = 5000
	cfg.Limits.ResolveLimit = 10

	return NewHandler(client, cfg, "", slog.New(slog.DiscardHandler)).WithAnonLabelTypes(keep), fake
}

// anonArgs — аргументы, которые проходят проверки гейта у любого инструмента: лишние ключи
// каждый инструмент игнорирует, а 1С здесь — заглушка.
var anonArgs = map[string]any{
	"query":       "Петренко",
	"period":      map[string]any{"from": "2026-11-01", "to": "2026-11-30"},
	"date":        "2026-11-30",
	"doc_type":    "ПриходнаяНакладная",
	"id":          anonUUID,
	"number":      "42",
	"register":    "Продажи",
	"catalog":     "Контрагенты",
	"product_id":  anonUUID,
	"product_ids": []any{anonUUID},
	"material_id": anonUUID,
	"object_type": "Catalog.Контрагенты",
	"object_id":   anonUUID,
}

func callToolAs(t *testing.T, h *Handler, auth *oauth.AuthInfo, tool string, args map[string]any) CallToolResult {
	t.Helper()

	p, _ := json.Marshal(map[string]any{"name": tool, "arguments": args})
	body, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": json.RawMessage(p),
	})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req = req.WithContext(oauth.ContextWithAuth(req.Context(), auth))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var envelope struct {
		Result CallToolResult `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal %s: %v", rec.Body.String(), err)
	}
	if envelope.Error != nil {
		t.Fatalf("%s: JSON-RPC error %s", tool, envelope.Error.Message)
	}
	return envelope.Result
}

func allScopes() []string {
	set := map[string]bool{}
	for _, s := range ToolScopes {
		set[s] = true
	}
	set[ScopeReportCost] = true
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func anonAuth(anonymous bool) *oauth.AuthInfo {
	scopes := allScopes()
	return &oauth.AuthInfo{Sub: "audit", Scopes: scopes, Scope: strings.Join(scopes, " "), Anonymous: anonymous}
}

// TestAnonymousNoNamesInAnyTool — главный критерий: под учёткой «без имён» ни один
// инструмент не отдаёт наименование справочника или имя пользователя, даже если 1С их прислала.
func TestAnonymousNoNamesInAnyTool(t *testing.T) {
	h, fake := newAnonHandler(t, nil)

	tools := make([]string, 0, len(ToolScopes))
	for name := range ToolScopes {
		tools = append(tools, name)
	}
	sort.Strings(tools)

	for _, tool := range tools {
		t.Run(tool, func(t *testing.T) {
			res := callToolAs(t, h, anonAuth(true), tool, anonArgs)
			text := resultText(t, res)
			if res.IsError {
				t.Fatalf("tool error: %s", text)
			}
			// resolve_operation намеренно отдаёт label: виды движения денег — классификатор
			// (см. TestAnonymousKeepsWhatLogicNeeds), а фикстура кладёт имя во все label.
			if tool == ToolResolveOperation {
				return
			}
			if strings.Contains(text, "Петренко") || strings.Contains(text, "Олена") {
				t.Fatalf("name leaked:\n%s", text)
			}
		})
	}

	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.headers) == 0 {
		t.Fatal("1C was never called")
	}
	for i, hv := range fake.headers {
		if hv != "1" {
			t.Fatalf("call %d: %s = %q, want 1", i, onec.HeaderAnonymous, hv)
		}
	}
}

// TestAnonymousOffKeepsNames — тот же ответ обычной учётке приходит без изменений, и
// заголовок режима в 1С не уходит.
func TestAnonymousOffKeepsNames(t *testing.T) {
	h, fake := newAnonHandler(t, nil)

	res := callToolAs(t, h, anonAuth(false), ToolDocumentCard, anonArgs)
	if text := resultText(t, res); !strings.Contains(text, anonName) {
		t.Fatalf("names are stripped for a regular account:\n%s", text)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if fake.headers[0] != "" {
		t.Fatalf("%s sent for a regular account", onec.HeaderAnonymous)
	}
}

func decodeResult(t *testing.T, res CallToolResult) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(resultText(t, res)), &m); err != nil {
		t.Fatalf("result is not JSON: %v", err)
	}
	return m
}

// TestAnonymousKeepsWhatLogicNeeds — чистка не должна выбивать то, без чего аудит не понять:
// UUID и тип ссылок, документы, перечисления, классификаторы из настройки базы, коды, даты,
// суммы, автора события как UUID пользователя ИБ.
func TestAnonymousKeepsWhatLogicNeeds(t *testing.T) {
	h, _ := newAnonHandler(t, []string{"Catalog.Валюты"})

	card := decodeResult(t, callToolAs(t, h, anonAuth(true), ToolDocumentCard, anonArgs))
	attrs := card["attributes"].(map[string]any)

	ref := attrs["Контрагент"].(map[string]any)
	if ref["id"] != anonUUID || ref["type"] != "Catalog.Контрагенты" {
		t.Fatalf("catalog ref lost id/type: %v", ref)
	}
	if _, ok := ref["label"]; ok {
		t.Fatalf("catalog ref kept label: %v", ref)
	}
	if l := attrs["Валюта"].(map[string]any)["label"]; l != "грн." {
		t.Fatalf("allowlisted classifier lost label: %v", l)
	}
	if l := attrs["ВидОперации"].(map[string]any)["label"]; l != "Придбання" {
		t.Fatalf("enum lost label: %v", l)
	}
	if l := attrs["Основание"].(map[string]any)["label"]; l != "Заявка на оплату №17 (01.12.2026)" {
		t.Fatalf("document ref lost presentation: %v", l)
	}
	if v := attrs["ПримечаниеДокумента"]; v != anonMask("звонила "+anonName) {
		t.Fatalf("free text not masked: %v", v)
	}
	if v := attrs["Комментарий"]; v != "" {
		t.Fatalf("empty text must stay empty: %v", v)
	}
	if v := attrs["ДатаПоставки"]; v != "2026-12-08T00:00:00" {
		t.Fatalf("date masked: %v", v)
	}
	if v := attrs["СуммаДокумента"]; v != 7036.5 {
		t.Fatalf("amount changed: %v", v)
	}
	header := card["header"].(map[string]any)
	if header["number"] != "А-00000042" || header["code"] != "001" {
		t.Fatalf("codes masked: %v", header)
	}
	row := card["tables"].(map[string]any)["Товары"].(map[string]any)["rows"].([]any)[0].(map[string]any)
	if row["Артикул"] != "ART-001" {
		t.Fatalf("SKU masked: %v", row)
	}
	if _, ok := card["presentation"]; ok {
		t.Fatal("catalog card kept its presentation")
	}
	rec := card["records"].([]any)[0].(map[string]any)["Регистратор"].(map[string]any)
	if rec["label"] != "Чек №101 (01.12.2026)" {
		t.Fatalf("recorder document lost presentation: %v", rec)
	}

	log := decodeResult(t, callToolAs(t, h, anonAuth(true), ToolEventLog, anonArgs))
	ev := log["events"].([]any)[0].(map[string]any)
	if ev["user_id"] != anonUserID {
		t.Fatalf("event lost user_id: %v", ev)
	}
	for _, k := range []string{"user", "object"} {
		if _, ok := ev[k]; ok {
			t.Fatalf("event kept %s: %v", k, ev)
		}
	}
	if ev["event_presentation"] != "Дані. Змінення" || ev["metadata"] != "Справочник. Контрагенты" {
		t.Fatalf("event metadata changed: %v", ev)
	}
	if _, ok := log["matched_users"]; ok {
		t.Fatal("matched_users with names kept")
	}

	q := decodeResult(t, callToolAs(t, h, anonAuth(true), ToolQuery, anonArgs))
	qrow := q["rows"].([]any)[0].([]any)
	if qrow[1] != anonMask(anonName) {
		t.Fatalf("query string not masked: %v", qrow[1])
	}
	if qrow[2] != 12.5 || qrow[4] != "2026-12-01T16:27:00" {
		t.Fatalf("query number/date changed: %v", qrow)
	}
	col := q["columns"].([]any)[0].(map[string]any)
	if col["name"] != "customer" || col["types"].([]any)[1] != "Строка" {
		t.Fatalf("query columns masked: %v", col)
	}
	if qrow[3].(map[string]any)["label"] != "Придбання" {
		t.Fatalf("query enum lost label: %v", qrow[3])
	}

	op := decodeResult(t, callToolAs(t, h, anonAuth(true), ToolResolveOperation, anonArgs))
	cand := op["candidates"].([]any)[0].(map[string]any)
	if cand["label"] == nil {
		t.Fatal("resolve_operation must keep labels: cash-flow operation types are a classifier")
	}

	cust := decodeResult(t, callToolAs(t, h, anonAuth(true), ToolResolveCustomer, anonArgs))
	c := cust["candidates"].([]any)[0].(map[string]any)
	if c["id"] != anonUUID {
		t.Fatalf("resolver lost id: %v", c)
	}
	if _, ok := c["label"]; ok {
		t.Fatalf("resolver kept label: %v", c)
	}
}

// TestEventLogKeepsDocumentObject — представление объекта события остаётся у документа
// (номер и дата), если 1С прислала его тип.
func TestEventLogKeepsDocumentObject(t *testing.T) {
	a := newAnonymizer(nil)
	in := `{"events":[{"object":"Чек №101 (01.12.2026)","object_type":"Document.Чек","object_id":"` + anonUUID + `"}],
	        "matched_users":[{"id":"` + anonUserID + `","label":"` + anonName + `"}]}`
	out, err := a.cleanJSON(anonTools[ToolEventLog], in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Чек №101") {
		t.Fatalf("document object dropped: %s", out)
	}
	if strings.Contains(out, "Петренко") || !strings.Contains(out, anonUserID) {
		t.Fatalf("matched_users not reduced to ids: %s", out)
	}
}

// TestAnonymousNonJSONWithheld — ответ, который нельзя разобрать, не отдаётся: проверить
// в нём отсутствие имён нечем.
func TestAnonymousNonJSONWithheld(t *testing.T) {
	a := newAnonymizer(nil)
	_, err := a.apply(ToolJobsStatus, &CallToolResult{Content: []ContentBlock{TextContent("Петренко Олена")}})
	if err == nil {
		t.Fatal("non-JSON response passed through")
	}
}
