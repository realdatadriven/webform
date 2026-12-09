package data

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
)

func (s *Service) GetEntity(ctx context.Context, entityID int64) (Entity, error) {
	var entity Entity
	err := s.db.SQL.QueryRowContext(ctx, `
		SELECT id, name, COALESCE(singular_name, ''), table_name,
		       COALESCE(description, ''), active
		FROM data_entities
		WHERE id = ?`, entityID).
		Scan(&entity.ID, &entity.Name, &entity.SingularName,
			&entity.TableName, &entity.Description, &entity.Active)
	if err != nil {
		return Entity{}, fmt.Errorf("get entity: %w", err)
	}
	fields, err := s.ListFields(ctx, entityID)
	if err != nil {
		return Entity{}, err
	}
	entity.Fields = fields
	return entity, nil
}

func (s *Service) CreateRecord(ctx context.Context, entityID int64, values map[string]interface{}) (int64, error) {
	entity, err := s.GetEntity(ctx, entityID)
	if err != nil {
		return 0, err
	}

	names := make([]string, 0, len(values))
	for _, field := range entity.Fields {
		if value, exists := values[field.Name]; exists {
			if field.Required && (value == nil || strings.TrimSpace(fmt.Sprint(value)) == "") {
				return 0, fmt.Errorf("%s is required", field.Label)
			}
			names = append(names, field.Name)
		} else if field.Required {
			return 0, fmt.Errorf("%s is required", field.Label)
		}
	}
	sort.Strings(names)

	columns := make([]string, 0, len(names))
	placeholders := make([]string, 0, len(names))
	args := make([]interface{}, 0, len(names))
	for _, name := range names {
		columns = append(columns, quoteIdentifier(name))
		placeholders = append(placeholders, "?")
		args = append(args, values[name])
	}

	statement := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		quoteIdentifier(entity.TableName),
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))
	result, err := s.db.SQL.ExecContext(ctx, statement, args...)
	if err != nil {
		return 0, fmt.Errorf("create record: %w", err)
	}
	recordID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get record id: %w", err)
	}
	return recordID, nil
}

func (s *Service) ListRecords(ctx context.Context, entityID int64) ([]map[string]interface{}, error) {
	entity, err := s.GetEntity(ctx, entityID)
	if err != nil {
		return nil, err
	}

	columnNames := []string{"id", "created_at", "updated_at"}
	for _, field := range entity.Fields {
		columnNames = append(columnNames, field.Name)
	}
	quoted := make([]string, 0, len(columnNames))
	for _, name := range columnNames {
		quoted = append(quoted, quoteIdentifier(name))
	}

	statement := fmt.Sprintf("SELECT %s FROM %s ORDER BY id DESC",
		strings.Join(quoted, ", "), quoteIdentifier(entity.TableName))
	rows, err := s.db.SQL.QueryContext(ctx, statement)
	if err != nil {
		return nil, fmt.Errorf("list records: %w", err)
	}
	defer rows.Close()

	result := make([]map[string]interface{}, 0)
	for rows.Next() {
		values := make([]interface{}, len(columnNames))
		destinations := make([]interface{}, len(columnNames))
		for index := range values {
			destinations[index] = &values[index]
		}
		if err := rows.Scan(destinations...); err != nil {
			return nil, fmt.Errorf("scan record: %w", err)
		}
		record := make(map[string]interface{}, len(columnNames))
		for index, name := range columnNames {
			record[name] = normalizeValue(values[index])
		}
		result = append(result, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate records: %w", err)
	}
	return result, nil
}

func (s *Service) GetRecord(ctx context.Context, entityID, recordID int64) (map[string]interface{}, error) {
	entity, err := s.GetEntity(ctx, entityID)
	if err != nil {
		return nil, err
	}

	columnNames := []string{"id", "created_at", "updated_at"}
	for _, field := range entity.Fields {
		columnNames = append(columnNames, field.Name)
	}
	quoted := make([]string, 0, len(columnNames))
	for _, name := range columnNames {
		quoted = append(quoted, quoteIdentifier(name))
	}
	statement := fmt.Sprintf("SELECT %s FROM %s WHERE id = ?",
		strings.Join(quoted, ", "), quoteIdentifier(entity.TableName))

	values := make([]interface{}, len(columnNames))
	destinations := make([]interface{}, len(columnNames))
	for index := range values {
		destinations[index] = &values[index]
	}
	if err := s.db.SQL.QueryRowContext(ctx, statement, recordID).Scan(destinations...); err != nil {
		return nil, fmt.Errorf("get record: %w", err)
	}

	record := make(map[string]interface{}, len(columnNames))
	for index, name := range columnNames {
		record[name] = normalizeValue(values[index])
	}
	return record, nil
}

func normalizeValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case []byte:
		return string(typed)
	case sql.NullInt64:
		if typed.Valid {
			return typed.Int64
		}
		return nil
	case sql.NullString:
		if typed.Valid {
			return typed.String
		}
		return nil
	default:
		return typed
	}
}
