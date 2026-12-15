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
		if err := importSQLFile(db, filepath.Join("scripts", "seed_test.sql")); err != nil {
			t.Fatalf("import seed SQL: %v", err)
		}
	}

	var entityCount, fieldCount, recordCount, siteCount, formCount, mappingCount int
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM data_entities WHERE table_name = 'data_cli_test_contacts'`).Scan(&entityCount); err != nil {
		t.Fatalf("count seeded entities: %v", err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM data_fields f JOIN data_entities e ON e.id = f.entity_id WHERE e.table_name = 'data_cli_test_contacts'`).Scan(&fieldCount); err != nil {
		t.Fatalf("count seeded fields: %v", err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM data_cli_test_contacts WHERE email = 'ada@example.test'`).Scan(&recordCount); err != nil {
		t.Fatalf("count seeded example records: %v", err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM websites WHERE name = 'CLI Test Site' AND base_url = 'http://localhost:4444'`).Scan(&siteCount); err != nil {
		t.Fatalf("count seeded test websites: %v", err)
	}
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM website_forms WHERE name = 'CLI Test Contact Form' AND target_url = 'http://localhost:4444'`).Scan(&formCount); err != nil {
		t.Fatalf("count seeded test forms: %v", err)
	}
	if err := db.SQL.QueryRow(`
		SELECT COUNT(*) FROM field_mappings m
		JOIN website_forms f ON f.id = m.website_form_id
		WHERE f.name = 'CLI Test Contact Form'
		  AND m.target_selector IN (
		      'input[name="first_name"]', 'input[name="last_name"]',
		      'input[name="email"]', 'input[name="phone"]', 'input[name="company"]'
		  )`).Scan(&mappingCount); err != nil {
		t.Fatalf("count seeded field mappings: %v", err)
	}
	if entityCount != 1 || fieldCount != 5 || recordCount != 1 ||
		siteCount != 1 || formCount != 1 || mappingCount != 5 {
		t.Fatalf("unexpected seed counts: entities=%d fields=%d records=%d sites=%d forms=%d mappings=%d",
			entityCount, fieldCount, recordCount, siteCount, formCount, mappingCount)
	}
}
