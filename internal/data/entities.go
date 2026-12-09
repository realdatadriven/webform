package data

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"webform/internal/database"
)

type Field struct {
	ID           int64  `json:"id"`
	EntityID     int64  `json:"entityId"`
	Name         string `json:"name"`
	Label        string `json:"label"`
	FieldType    string `json:"fieldType"`
	Required     bool   `json:"required"`
	Unique       bool   `json:"unique"`
	DefaultValue string `json:"defaultValue,omitempty"`
	Position     int    `json:"position"`
}

type Entity struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	SingularName string  `json:"singularName,omitempty"`
	TableName    string  `json:"tableName"`
	Description  string  `json:"description,omitempty"`
	Active       bool    `json:"active"`
	Fields       []Field `json:"fields,omitempty"`
}

type Service struct {
	db *database.DB
}

func NewService(db *database.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListEntities(ctx context.Context) ([]Entity, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT id, name, COALESCE(singular_name, ''), table_name,
		       COALESCE(description, ''), active
		FROM data_entities
		WHERE active = 1
		ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list entities: %w", err)
	}
	defer rows.Close()

	var entities []Entity
	for rows.Next() {
		var entity Entity
		if err := rows.Scan(&entity.ID, &entity.Name, &entity.SingularName,
			&entity.TableName, &entity.Description, &entity.Active); err != nil {
			return nil, fmt.Errorf("scan entity: %w", err)
		}
		entities = append(entities, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entities: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close entities: %w", err)
	}
	for index := range entities {
		fields, err := s.ListFields(ctx, entities[index].ID)
		if err != nil {
			return nil, err
		}
		entities[index].Fields = fields
	}
	return entities, nil
}

func (s *Service) ListFields(ctx context.Context, entityID int64) ([]Field, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT id, entity_id, name, label, field_type, required, unique_value,
		       COALESCE(default_value, ''), position
		FROM data_fields
		WHERE entity_id = ?
		ORDER BY position, id`, entityID)
	if err != nil {
		return nil, fmt.Errorf("list fields: %w", err)
	}
	defer rows.Close()

	var fields []Field
	for rows.Next() {
		var field Field
		var required, uniqueValue int
		if err := rows.Scan(&field.ID, &field.EntityID, &field.Name, &field.Label,
			&field.FieldType, &required, &uniqueValue, &field.DefaultValue,
			&field.Position); err != nil {
			return nil, fmt.Errorf("scan field: %w", err)
		}
		field.Required = required == 1
		field.Unique = uniqueValue == 1
		fields = append(fields, field)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fields: %w", err)
	}
	return fields, nil
}

func (s *Service) CreateEntity(ctx context.Context, entity Entity, fields []Field) (Entity, error) {
	name := strings.TrimSpace(entity.Name)
	if name == "" {
		return Entity{}, fmt.Errorf("entity name is required")
	}
	if len(fields) == 0 {
		return Entity{}, fmt.Errorf("at least one field is required")
	}

	tableName := "data_" + identifier(name)
	if tableName == "data_" {
		return Entity{}, fmt.Errorf("entity name must contain a letter or number")
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return Entity{}, fmt.Errorf("begin create entity: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO data_entities(name, singular_name, table_name, description)
		VALUES (?, ?, ?, ?)`,
		name, strings.TrimSpace(entity.SingularName), tableName,
		strings.TrimSpace(entity.Description))
	if err != nil {
		return Entity{}, fmt.Errorf("save entity metadata: %w", err)
	}
	entityID, err := result.LastInsertId()
	if err != nil {
		return Entity{}, fmt.Errorf("get entity id: %w", err)
	}

	columns := []string{"id INTEGER PRIMARY KEY AUTOINCREMENT", "created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP", "updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP"}
	usedNames := make(map[string]bool)
	for index, field := range fields {
		label := strings.TrimSpace(field.Label)
		if label == "" {
			label = strings.TrimSpace(field.Name)
		}
		fieldName := identifier(field.Name)
		if fieldName == "" {
			fieldName = identifier(label)
		}
		if fieldName == "" || fieldName == "id" || fieldName == "created_at" || fieldName == "updated_at" {
			return Entity{}, fmt.Errorf("invalid field name %q", field.Name)
		}
		if usedNames[fieldName] {
			return Entity{}, fmt.Errorf("duplicate field name %q", field.Name)
		}
		usedNames[fieldName] = true

		sqlType, ok := fieldSQLType(field.FieldType)
		if !ok {
			return Entity{}, fmt.Errorf("unsupported field type %q", field.FieldType)
		}
		required := field.Required
		unique := field.Unique
		_, err := tx.ExecContext(ctx, `
			INSERT INTO data_fields(entity_id, name, label, field_type, required, unique_value, default_value, position)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			entityID, fieldName, label, strings.ToLower(field.FieldType),
			boolToInt(required), boolToInt(unique),
			strings.TrimSpace(field.DefaultValue), index)
		if err != nil {
			return Entity{}, fmt.Errorf("save field metadata: %w", err)
		}

		column := quoteIdentifier(fieldName) + " " + sqlType
		if required {
			column += " NOT NULL"
		}
		if unique {
			column += " UNIQUE"
		}
		if strings.TrimSpace(field.DefaultValue) != "" {
			column += " DEFAULT " + sqlString(field.DefaultValue)
		}
		columns = append(columns, column)
	}

	physicalSQL := fmt.Sprintf("CREATE TABLE %s (%s)", quoteIdentifier(tableName), strings.Join(columns, ", "))
	if _, err := tx.ExecContext(ctx, physicalSQL); err != nil {
		return Entity{}, fmt.Errorf("create physical table: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Entity{}, fmt.Errorf("commit entity: %w", err)
	}

	entity.ID = entityID
	entity.TableName = tableName
	entity.Active = true
	entity.Fields, err = s.ListFields(ctx, entityID)
	if err != nil {
		return Entity{}, err
	}
	return entity, nil
}

func identifier(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	var b strings.Builder
	previousUnderscore := false
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			previousUnderscore = false
			continue
		}
		if !previousUnderscore {
			b.WriteRune('_')
			previousUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

func quoteIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func sqlString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func fieldSQLType(fieldType string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(fieldType)) {
	case "text", "email", "phone", "lookup", "relationship", "json":
		return "TEXT", true
	case "date", "datetime":
		return "TEXT", true
	case "boolean":
		return "INTEGER", true
	case "integer":
		return "INTEGER", true
	case "decimal", "number":
		return "REAL", true
	default:
		return "", false
	}
}
