package database

import (
	"context"
	"database/sql"
	"fmt"
)

func (db *DB) Initialize(ctx context.Context) error {
	statements := []string{
		`PRAGMA foreign_keys = ON;`,
		`CREATE TABLE IF NOT EXISTS app_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS browser_profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			profile_directory TEXT NOT NULL,
			active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS websites (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			base_url TEXT,
			login_url TEXT,
			browser_profile_id INTEGER,
			description TEXT,
			active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (browser_profile_id) REFERENCES browser_profiles(id)
		);`,
		`CREATE TABLE IF NOT EXISTS workflows (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			website_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (website_id) REFERENCES websites(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS workflow_steps (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			workflow_id INTEGER NOT NULL,
			position INTEGER NOT NULL,
			form_id INTEGER REFERENCES website_forms(id),
			action_type TEXT NOT NULL,
			selector TEXT,
			value TEXT,
			timeout_ms INTEGER,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS website_forms (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			website_id INTEGER NOT NULL,
			workflow_id INTEGER,
			entity_id INTEGER,
			name TEXT NOT NULL,
			target_url TEXT,
			submit_selector TEXT,
			success_selector TEXT,
			confirmation_required INTEGER NOT NULL DEFAULT 1,
			active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (website_id) REFERENCES websites(id) ON DELETE CASCADE,
			FOREIGN KEY (workflow_id) REFERENCES workflows(id),
			FOREIGN KEY (entity_id) REFERENCES data_entities(id)
		);`,
		`CREATE TABLE IF NOT EXISTS field_mappings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			website_form_id INTEGER NOT NULL,
			source_field_id INTEGER NOT NULL,
			target_selector TEXT NOT NULL,
			selector_type TEXT NOT NULL DEFAULT 'css',
			target_type TEXT NOT NULL DEFAULT 'input',
			required INTEGER NOT NULL DEFAULT 0,
			transformation TEXT,
			default_value TEXT,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (website_form_id) REFERENCES website_forms(id) ON DELETE CASCADE,
			FOREIGN KEY (source_field_id) REFERENCES data_fields(id)
		);`,
		`CREATE TABLE IF NOT EXISTS automation_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			website_id INTEGER,
			form_id INTEGER,
			entity_id INTEGER,
			record_id INTEGER,
			status TEXT NOT NULL DEFAULT 'pending',
			started_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			completed_at TEXT,
			error TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS automation_run_steps (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id INTEGER NOT NULL,
			position INTEGER NOT NULL,
			name TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (run_id) REFERENCES automation_runs(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS automation_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			run_id INTEGER NOT NULL,
			level TEXT NOT NULL,
			message TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (run_id) REFERENCES automation_runs(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS data_entities (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			singular_name TEXT,
			table_name TEXT NOT NULL UNIQUE,
			description TEXT,
			active INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS data_fields (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			entity_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			label TEXT NOT NULL,
			field_type TEXT NOT NULL,
			required INTEGER NOT NULL DEFAULT 0,
			unique_value INTEGER NOT NULL DEFAULT 0,
			default_value TEXT,
			position INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (entity_id) REFERENCES data_entities(id) ON DELETE CASCADE,
			UNIQUE(entity_id, name)
		);`,
		`CREATE TABLE IF NOT EXISTS entity_relations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_entity_id INTEGER NOT NULL,
			target_entity_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			relation_type TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (source_entity_id) REFERENCES data_entities(id) ON DELETE CASCADE,
			FOREIGN KEY (target_entity_id) REFERENCES data_entities(id) ON DELETE CASCADE
		);`,
	}

	tx, err := db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin schema transaction: %w", err)
	}
	defer tx.Rollback()

	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize schema: %w", err)
		}
	}
	if err := ensureWorkflowFormColumn(ctx, tx); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO app_settings(key, value) VALUES ('initialized', 'true')
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP;`,
	); err != nil {
		return fmt.Errorf("seed app settings: %w", err)
	}

	return tx.Commit()
}

func ensureWorkflowFormColumn(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `PRAGMA table_info(workflow_steps)`)
	if err != nil {
		return fmt.Errorf("inspect workflow steps schema: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return fmt.Errorf("read workflow steps schema: %w", err)
		}
		if name == "form_id" {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate workflow steps schema: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `ALTER TABLE workflow_steps ADD COLUMN form_id INTEGER REFERENCES website_forms(id)`); err != nil {
		return fmt.Errorf("add workflow form reference: %w", err)
	}
	return nil
}
