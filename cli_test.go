package main

import (
	"path/filepath"
	"testing"

	"webform/internal/database"
)

func TestParseImportArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		path      string
		importing bool
		wantErr   bool
	}{
		{name: "not importing"},
		{name: "space-separated path", args: []string{"--import", "seed.sql"}, path: "seed.sql", importing: true},
		{name: "equals path", args: []string{"--import=seed.sql"}, path: "seed.sql", importing: true},
		{name: "missing path", args: []string{"--import"}, importing: true, wantErr: true},
		{name: "extra positional argument", args: []string{"--import", "seed.sql", "extra.sql"}, importing: true, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path, importing, err := parseImportArgs(test.args)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseImportArgs() error = %v, wantErr %v", err, test.wantErr)
			}
			if path != test.path || importing != test.importing {
				t.Fatalf("parseImportArgs() = (%q, %t), want (%q, %t)", path, importing, test.path, test.importing)
			}
		})
	}
}

func TestImportSQLFileRunsSeedAndIsIdempotent(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "webform.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	for range 2 {
		if err := importSQLFile(db, filepath.Join("scripts", "seed_visto.sql")); err != nil {
			t.Fatalf("import seed SQL: %v", err)
		}
	}

	var entityCount, fieldCount, formCount, mappingCount int
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM data_entities WHERE table_name = 'data_pedido_de_visto'`).Scan(&entityCount); err != nil {
		t.Fatalf("count seeded entities: %v", err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM data_fields f JOIN data_entities e ON e.id = f.entity_id WHERE e.table_name = 'data_pedido_de_visto'`).Scan(&fieldCount); err != nil {
		t.Fatalf("count seeded fields: %v", err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM website_forms WHERE name = 'Pedido de Visto'`).Scan(&formCount); err != nil {
		t.Fatalf("count seeded forms: %v", err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM field_mappings m JOIN website_forms f ON f.id = m.website_form_id WHERE f.name = 'Pedido de Visto'`).Scan(&mappingCount); err != nil {
		t.Fatalf("count seeded mappings: %v", err)
	}
	if entityCount != 1 || fieldCount != 80 || formCount != 1 || mappingCount != 65 {
		t.Fatalf("unexpected seed counts: entities=%d fields=%d forms=%d mappings=%d", entityCount, fieldCount, formCount, mappingCount)
	}
}
