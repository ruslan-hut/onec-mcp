package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Режим «без имён» (учётка с признаком anonymous в 1С, см. oauth.AuthInfo.Anonymous).
//
// Учётке аудита справочники и пользователи видны только по UUID: ссылка {id,label,type}
// приходит как {id,type}, свободный текст — маской. Перечисления, ссылки на документы
// (номер и дата) и метаданные остаются с представлением — без них не понять логику.
//
// Чистка идёт одним проходом по JSON-ответу после вызова инструмента, а не в каждом
// инструменте: новый инструмент закрыт сразу, а где правило не узнаёт поле — имя убирается.
// 1С получает заголовок X-MCP-Anonymous и чистит у себя то, что гейт не распознает
// (тексты ошибок и т.п.); этот проход — вторая линия, а не единственная.

// anonMask — чем заменяется непустая строка: видно, что значение было и какой длины.
func anonMask(s string) string {
	if s == "" {
		return ""
	}
	return fmt.Sprintf("<text:%d>", utf8.RuneCountInString(s))
}

var (
	isoDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?)?(Z|[+-]\d{2}:?\d{2})?$`)
	uuidRe    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// maskString маскирует свободный текст, оставляя даты и UUID: имён в них нет, а без них
// не восстановить хронологию и не связать записи. Короткие латинские «коды» не исключение:
// так же выглядит логин или имя латиницей.
func maskString(s string) string {
	if s == "" || isoDateRe.MatchString(s) || uuidRe.MatchString(s) {
		return s
	}
	return anonMask(s)
}

// anonKeepKeys — строковые поля, которые в маскируемых поддеревьях остаются как есть: коды
// и номера, по которым агент связывает документы, но не узнаёт людей.
var anonKeepKeys = map[string]bool{
	"id":             true,
	"type":           true,
	"object_type":    true,
	"doc_type":       true,
	"register":       true,
	"number":         true,
	"date":           true,
	"code":           true,
	"unit":           true,
	"Артикул":        true,
	"Единица":        true,
	"НомерДокумента": true,
}

// anonTextKeys — свободный текст, который маскируется, где бы ни встретился: текст события
// журнала, ошибка регламентного задания. В нём бывают наименования из сообщений 1С.
var anonTextKeys = map[string]bool{
	"comment": true,
	"error":   true,
}

// anonMetaKeys — блоки метаданных ответа (колонки query и отчётов, поля регистра): имена
// колонок и типов, а не данные. Строки в них не маскируются даже при maskAll.
var anonMetaKeys = map[string]bool{
	"columns": true,
	"fields":  true,
}

// anonNameKeys — поля, в которых объект несёт своё наименование. У ссылки и карточки
// не-документа они удаляются целиком.
var anonNameKeys = []string{"label", "presentation", "name", "description", "full_name", "title"}

// anonKeepPrefixes — типы ссылок, у которых представление остаётся: документ — это номер и
// дата, перечисление — значение из метаданных.
var anonKeepPrefixes = []string{"Document.", "Enum."}

// anonMaskedKeys — ключи, под которыми у любого инструмента маскируются все строки (кроме
// anonKeepKeys, дат и UUID): реквизиты и строки карточек, записи регистров, кандидаты
// резолверов (телефон, город), строки отчётов и query. Правило общее, а не по инструменту:
// где бы 1С ни вернула такой блок, свободный текст из него не уйдёт.
var anonMaskedKeys = map[string]bool{
	"rows":       true,
	"attributes": true,
	"tables":     true,
	"records":    true,
	"header":     true,
	"candidates": true,
}

// anonTool — особые правила инструмента поверх общих.
type anonTool struct {
	// maskAll — маскировать строки во всём ответе (форма ответа заранее неизвестна).
	maskAll bool
	// keepUntyped — оставлять label у {id,label} без type (resolve_operation: виды движения
	// денег — это классификатор операций, а не контрагенты).
	keepUntyped bool
}

var anonTools = map[string]anonTool{
	ToolResolveOperation: {keepUntyped: true},
	// Инструменты чтения данных маскируют строки во всём ответе, а не только в известных
	// блоках: форма карточки и записи — целиком на стороне 1С, и поле name/description рядом
	// с id не должно пройти только потому, что гейт о нём не знает.
	ToolProductDetails:  {maskAll: true},
	ToolDocumentCard:    {maskAll: true},
	ToolCatalogItem:     {maskAll: true},
	ToolRegisterRecords: {maskAll: true},
	ToolQuery:           {maskAll: true},
}

// errAnonNotJSON — ответ, который нельзя разобрать, в режиме «без имён» не отдаётся:
// проверить, что в нём нет имён, нечем.
var errAnonNotJSON = errors.New("response withheld: anonymous mode cannot inspect a non-JSON response")

// anonymizer чистит ответы для учётки в режиме «без имён» одной базы.
type anonymizer struct {
	// keepTypes — классификаторы базы, чьи наименования видны и в этом режиме
	// (tenant.AnonLabelTypes).
	keepTypes map[string]bool
}

func newAnonymizer(keepTypes []string) *anonymizer {
	a := &anonymizer{keepTypes: make(map[string]bool, len(keepTypes))}
	for _, t := range keepTypes {
		if t = strings.TrimSpace(t); t != "" {
			a.keepTypes[t] = true
		}
	}
	return a
}

// apply чистит текстовые блоки результата. Ответ инструмента — всегда JSON; блок, который
// не разбирается, заменяется ошибкой.
func (a *anonymizer) apply(tool string, res *CallToolResult) (*CallToolResult, error) {
	if res == nil {
		return nil, nil
	}
	rules := anonTools[tool]
	out := &CallToolResult{IsError: res.IsError, Content: make([]ContentBlock, 0, len(res.Content))}
	for _, block := range res.Content {
		if block.Type != "text" {
			out.Content = append(out.Content, block)
			continue
		}
		clean, err := a.cleanJSON(rules, block.Text)
		if err != nil {
			return nil, err
		}
		block.Text = clean
		out.Content = append(out.Content, block)
	}
	return out, nil
}

func (a *anonymizer) cleanJSON(rules anonTool, text string) (string, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", errAnonNotJSON
	}
	if _, err := dec.Token(); err != io.EOF {
		return "", errAnonNotJSON
	}

	anonEventLog(v)
	v = a.walk(rules, v, rules.maskAll)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimRight(buf.String(), "\n"), nil
}

func (a *anonymizer) walk(rules anonTool, v any, mask bool) any {
	switch x := v.(type) {
	case map[string]any:
		return a.walkObject(rules, x, mask)
	case []any:
		for i := range x {
			x[i] = a.walk(rules, x[i], mask)
		}
		return x
	case string:
		if mask {
			return maskString(x)
		}
	}
	return v
}

func (a *anonymizer) walkObject(rules anonTool, m map[string]any, mask bool) map[string]any {
	_, hasID := m["id"]
	typ := refType(m)

	// Значение перечисления ({label,type:"Enum.…"}) и пара «код + метка» статуса
	// ({code,label}) — классификаторы из метаданных, их представление нужно для логики.
	if !hasID {
		if strings.HasPrefix(typ, "Enum.") {
			return m
		}
		if _, hasCode := m["code"]; hasCode && typ == "" {
			if _, hasLabel := m["label"]; hasLabel && len(m) == 2 {
				return m
			}
		}
	}

	// Ссылка — объект с id или с типом метаданных (Catalog.…). Колонка отчёта {name, type:"ref"}
	// ссылкой не является, её name — имя колонки.
	isRef := hasID || strings.Contains(typ, ".")
	keepLabel := false
	switch {
	case hasID && typ == "":
		keepLabel = rules.keepUntyped
	case isRef:
		keepLabel = a.keepType(typ)
	}
	if isRef && !keepLabel {
		for _, k := range anonNameKeys {
			delete(m, k)
		}
	}

	for k, val := range m {
		if keepLabel && (k == "label" || k == "presentation") {
			continue
		}
		childMask := (mask || anonMaskedKeys[k]) && !anonMetaKeys[k]
		if s, ok := val.(string); ok {
			switch {
			case anonTextKeys[k]:
				m[k] = anonMask(s)
			case childMask && !anonKeepKeys[k]:
				m[k] = maskString(s)
			}
			continue
		}
		m[k] = a.walk(rules, val, childMask)
	}
	return m
}

// refType — тип ссылки: type у ссылок ({id,label,type}), object_type у карточек и кандидатов.
func refType(m map[string]any) string {
	if t, ok := m["type"].(string); ok && t != "" {
		return t
	}
	if t, ok := m["object_type"].(string); ok {
		return t
	}
	return ""
}

func (a *anonymizer) keepType(typ string) bool {
	for _, p := range anonKeepPrefixes {
		if strings.HasPrefix(typ, p) {
			return true
		}
	}
	return a.keepTypes[typ]
}

// anonEventLog чистит ответ журнала регистрации (любой ответ с events — правило общее): автор события остаётся только UUID
// пользователя ИБ (user_id), текст события — маской, представление объекта — только у
// документов (у справочника это его наименование). matched_users — имена, совпавшие
// с фильтром user; в этом режиме список не отдаётся.
func anonEventLog(v any) {
	root, ok := v.(map[string]any)
	if !ok {
		return
	}
	if mu, ok := root["matched_users"].([]any); ok {
		ids := make([]any, 0, len(mu))
		for _, u := range mu {
			if um, ok := u.(map[string]any); ok {
				if id, ok := um["id"].(string); ok {
					ids = append(ids, map[string]any{"id": id, "type": "User"})
				}
			}
		}
		if len(ids) > 0 {
			root["matched_users"] = ids
		} else {
			delete(root, "matched_users")
		}
	}

	events, _ := root["events"].([]any)
	for _, e := range events {
		ev, ok := e.(map[string]any)
		if !ok {
			continue
		}
		delete(ev, "user")
		if c, ok := ev["comment"].(string); ok {
			ev["comment"] = anonMask(c)
		}
		if _, ok := ev["object"]; ok {
			ot, _ := ev["object_type"].(string)
			if !strings.HasPrefix(ot, "Document.") {
				delete(ev, "object")
			}
		}
	}
}
