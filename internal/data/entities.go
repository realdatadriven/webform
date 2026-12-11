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
	fields, _, err := s.ListFieldsPage(ctx, entityID, 1, int(^uint(0)>>1))
	return fields, err
}

func (s *Service) ListFieldsPage(ctx context.Context, entityID int64, page, limit int) ([]Field, int, error) {
	if page < 1 || limit < 1 {
		return nil, 0, fmt.Errorf("page and limit must be positive")
	}
	var total int
	if err := s.db.SQL.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM data_fields WHERE entity_id = ?`, entityID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count fields: %w", err)
	}
	if total == 0 || page > (total-1)/limit+1 {
		return []Field{}, total, nil
	}
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT id, entity_id, name, label, field_type, required, unique_value,
		       COALESCE(default_value, ''), position
		FROM data_fields
		WHERE entity_id = ?
		ORDER BY position, id
		LIMIT ? OFFSET ?`, entityID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, fmt.Errorf("list fields: %w", err)
	}
	defer rows.Close()

	var fields []Field
	for rows.Next() {
		var field Field
		var required, uniqueValue int
		if err := rows.Scan(&field.ID, &field.EntityID, &field.Name, &field.Label,
			&field.FieldType, &required, &uniqueValue, &field.DefaultValue,
			&field.Position); err != nil {
			return nil, 0, fmt.Errorf("scan field: %w", err)
		}
		field.Required = required == 1
		field.Unique = uniqueValue == 1
		fields = append(fields, field)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate fields: %w", err)
	}
	return fields, total, nil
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

func (s *Service) UpdateEntity(ctx context.Context, entity Entity) (Entity, error) {
	entity.Name = strings.TrimSpace(entity.Name)
	if entity.Name == "" {
		return Entity{}, fmt.Errorf("entity name is required")
	}
	if entity.ID < 1 {
		return Entity{}, fmt.Errorf("invalid entity id")
	}
	result, err := s.db.SQL.ExecContext(ctx, `
		UPDATE data_entities
		SET name = ?, singular_name = ?, description = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		entity.Name, strings.TrimSpace(entity.SingularName),
		strings.TrimSpace(entity.Description), entity.ID)
	if err != nil {
		return Entity{}, fmt.Errorf("update entity: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Entity{}, fmt.Errorf("check updated entity: %w", err)
	}
	if affected == 0 {
		return Entity{}, fmt.Errorf("entity not found")
	}
	return s.GetEntity(ctx, entity.ID)
}

func (s *Service) UpdateFields(ctx context.Context, entityID int64, fields []Field) error {
	if entityID < 1 {
		return fmt.Errorf("invalid entity id")
	}
	if len(fields) == 0 {
		return fmt.Errorf("at least one field is required")
	}
	entity, err := s.GetEntity(ctx, entityID)
	if err != nil {
		return err
	}
	existingByID := make(map[int64]Field, len(entity.Fields))
	for _, field := range entity.Fields {
		existingByID[field.ID] = field
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update fields: %w", err)
	}
	defer tx.Rollback()

	usedNames := make(map[string]bool, len(fields))
	seenIDs := make(map[int64]bool, len(fields))
	for index := range fields {
		field := &fields[index]
		label := strings.TrimSpace(field.Label)
		if label == "" {
			label = strings.TrimSpace(field.Name)
		}
		field.Name = identifier(field.Name)
		if field.Name == "" {
			field.Name = identifier(label)
		}
		if field.Name == "" || field.Name == "id" || field.Name == "created_at" || field.Name == "updated_at" {
			return fmt.Errorf("invalid field name %q", field.Name)
		}
		if usedNames[field.Name] {
			return fmt.Errorf("duplicate field name %q", field.Name)
		}
		usedNames[field.Name] = true
		_, ok := fieldSQLType(field.FieldType)
		if !ok {
			return fmt.Errorf("unsupported field type %q", field.FieldType)
		}
		field.Label = label
		field.FieldType = strings.ToLower(strings.TrimSpace(field.FieldType))
		field.DefaultValue = strings.TrimSpace(field.DefaultValue)
		field.Position = index
		if field.ID != 0 {
			if _, exists := existingByID[field.ID]; !exists || seenIDs[field.ID] {
				return fmt.Errorf("field does not belong to this entity")
			}
			seenIDs[field.ID] = true
			if _, err := tx.ExecContext(ctx, `
				UPDATE data_fields
				SET name = ?, label = ?, field_type = ?, required = ?, unique_value = ?,
				    default_value = ?, position = ?
				WHERE id = ? AND entity_id = ?`,
				field.Name, field.Label, field.FieldType, boolToInt(field.Required),
				boolToInt(field.Unique), field.DefaultValue, field.Position,
				field.ID, entityID); err != nil {
				return fmt.Errorf("update field metadata: %w", err)
			}
			continue
		}
		result, err := tx.ExecContext(ctx, `
			INSERT INTO data_fields
				(entity_id, name, label, field_type, required, unique_value, default_value, position)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			entityID, field.Name, field.Label, field.FieldType, boolToInt(field.Required),
			boolToInt(field.Unique), field.DefaultValue, field.Position)
		if err != nil {
			return fmt.Errorf("create field metadata: %w", err)
		}
		field.ID, err = result.LastInsertId()
		if err != nil {
			return fmt.Errorf("get field id: %w", err)
		}
		field.EntityID = entityID
	}

	for id := range existingByID {
		if seenIDs[id] {
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM field_mappings WHERE source_field_id = ?`, id); err != nil {
			return fmt.Errorf("delete mappings for removed field: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM data_fields WHERE id = ?`, id); err != nil {
			return fmt.Errorf("delete field metadata: %w", err)
		}
	}

	var recordCount int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM "+quoteIdentifier(entity.TableName)).Scan(&recordCount); err != nil {
		return fmt.Errorf("count entity records: %w", err)
	}
	for _, field := range fields {
		if _, wasExisting := existingByID[field.ID]; !wasExisting &&
			field.Required && field.DefaultValue == "" && recordCount > 0 {
			return fmt.Errorf("new required field %q needs a default while records exist", field.Label)
		}
	}

	tempTable := entity.TableName + "__rebuild"
	for {
		var exists int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`,
			tempTable).Scan(&exists); err != nil {
			return fmt.Errorf("check temporary entity table name: %w", err)
		}
		if exists == 0 {
			break
		}
		tempTable += "_"
	}
	columns := []string{
		"id INTEGER PRIMARY KEY AUTOINCREMENT",
		"created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP",
		"updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP",
	}
	for _, field := range fields {
		sqlType, _ := fieldSQLType(field.FieldType)
		column := quoteIdentifier(field.Name) + " " + sqlType
		if field.Required {
			column += " NOT NULL"
		}
		if field.Unique {
			column += " UNIQUE"
		}
		if field.DefaultValue != "" {
			column += " DEFAULT " + sqlString(field.DefaultValue)
		}
		columns = append(columns, column)
	}
	createSQL := fmt.Sprintf("CREATE TABLE %s (%s)",
		quoteIdentifier(tempTable), strings.Join(columns, ", "))
	if _, err := tx.ExecContext(ctx, createSQL); err != nil {
		return fmt.Errorf("create updated entity table: %w", err)
	}

	targetColumns := []string{"id", "created_at", "updated_at"}
	sourceColumns := []string{"id", "created_at", "updated_at"}
	for _, field := range fields {
		if old, exists := existingByID[field.ID]; exists {
			targetColumns = append(targetColumns, field.Name)
			sourceColumns = append(sourceColumns, old.Name)
		}
	}
	quotedTargets := quoteIdentifiers(targetColumns)
	quotedSources := quoteIdentifiers(sourceColumns)
	copySQL := fmt.Sprintf("INSERT INTO %s (%s) SELECT %s FROM %s",
		quoteIdentifier(tempTable), quotedTargets, quotedSources, quoteIdentifier(entity.TableName))
	if _, err := tx.ExecContext(ctx, copySQL); err != nil {
		return fmt.Errorf("copy entity records: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE "+quoteIdentifier(entity.TableName)); err != nil {
		return fmt.Errorf("replace entity table: %w", err)
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s RENAME TO %s",
		quoteIdentifier(tempTable), quoteIdentifier(entity.TableName))); err != nil {
		return fmt.Errorf("rename updated entity table: %w", err)
	}
	return tx.Commit()
}

func (s *Service) DeleteEntity(ctx context.Context, entityID int64) error {
	entity, err := s.GetEntity(ctx, entityID)
	if err != nil {
		return err
	}
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete entity: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM field_mappings
		WHERE website_form_id IN (SELECT id FROM website_forms WHERE entity_id = ?)`,
		entityID); err != nil {
		return fmt.Errorf("delete entity form mappings: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM website_forms WHERE entity_id = ?`, entityID); err != nil {
		return fmt.Errorf("delete entity forms: %w", err)
	}
	for _, field := range entity.Fields {
		if _, err := tx.ExecContext(ctx, `DELETE FROM field_mappings WHERE source_field_id = ?`, field.ID); err != nil {
			return fmt.Errorf("delete field mappings: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM entity_relations WHERE source_entity_id = ? OR target_entity_id = ?`,
		entityID, entityID); err != nil {
		return fmt.Errorf("delete entity relationships: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE "+quoteIdentifier(entity.TableName)); err != nil {
		return fmt.Errorf("drop entity records table: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM data_entities WHERE id = ?`, entityID); err != nil {
		return fmt.Errorf("delete entity metadata: %w", err)
	}
	return tx.Commit()
}

func quoteIdentifiers(names []string) string {
	quoted := make([]string, len(names))
	for index, name := range names {
		quoted[index] = quoteIdentifier(name)
	}
	return strings.Join(quoted, ", ")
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
	case "text", "email", "phone", "lookup", "relationship", "json", "upload":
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
