package tenant

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"example.com/mcp-sales-mvp/internal/store"
)

// TestAnonLabelTypesRoundTrip — список классификаторов для режима «без имён» сохраняется и
// читается, в том числе в БД, созданной до появления колонки.
func TestAnonLabelTypesRoundTrip(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "gw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	// БД старой версии: таблица без anon_label_types.
	if _, err := db.Exec(`CREATE TABLE tenants (
		slug TEXT PRIMARY KEY, name TEXT NOT NULL DEFAULT '', enabled INTEGER NOT NULL DEFAULT 1,
		base_url TEXT NOT NULL, username TEXT NOT NULL DEFAULT '', password TEXT NOT NULL DEFAULT '',
		timeout_ms INTEGER NOT NULL DEFAULT 8000, report_timeout_ms INTEGER NOT NULL DEFAULT 45000,
		resolve_cache_ttl_sec INTEGER NOT NULL DEFAULT 600, tenant_header TEXT NOT NULL DEFAULT '',
		default_tenant TEXT NOT NULL DEFAULT '', mcp_token TEXT NOT NULL DEFAULT '',
		api_token TEXT NOT NULL DEFAULT '', dev_access_key TEXT NOT NULL DEFAULT '',
		default_scopes TEXT NOT NULL DEFAULT '[]', supported_scopes TEXT NOT NULL DEFAULT '[]',
		created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO tenants (slug, base_url, username, created_at, updated_at)
		VALUES ('old', 'https://1c.example.com', 'u', 0, 0)`); err != nil {
		t.Fatal(err)
	}

	s, err := NewStore(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewStore(db); err != nil {
		t.Fatalf("second migration: %v", err)
	}

	ctx := context.Background()
	old, err := s.Get(ctx, "old")
	if err != nil {
		t.Fatal(err)
	}
	if len(old.AnonLabelTypes) != 0 {
		t.Fatalf("migrated row: %v", old.AnonLabelTypes)
	}

	want := []string{"Catalog.Валюты", "ChartOfCharacteristicTypes.ТипыЦен"}
	tn := &Tenant{Slug: "dark", BaseURL: "https://1c.example.com", Username: "u", Enabled: true,
		AnonLabelTypes: []string{" Catalog.Валюты ", "", "ChartOfCharacteristicTypes.ТипыЦен"}}
	if err := s.Create(ctx, tn); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, "dark")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.AnonLabelTypes, want) {
		t.Fatalf("after create: %v, want %v", got.AnonLabelTypes, want)
	}

	got.AnonLabelTypes = []string{"Catalog.Налоги"}
	if err := s.Update(ctx, got); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Get(ctx, "dark")
	if !reflect.DeepEqual(got.AnonLabelTypes, []string{"Catalog.Налоги"}) {
		t.Fatalf("after update: %v", got.AnonLabelTypes)
	}
}
