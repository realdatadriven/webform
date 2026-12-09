package data

import (
	"context"
	"path/filepath"
	"testing"

	"webform/internal/database"
)

func TestCreateEntityAndRecord(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	service := NewService(db)
	entity, err := service.CreateEntity(context.Background(), Entity{
		Name:        "Customer",
		Description: "Customer contact",
	}, []Field{
		{Name: "full_name", Label: "Full name", FieldType: "text", Required: true},
		{Name: "email", Label: "Email", FieldType: "email", Required: true, Unique: true},
		{Name: "active", Label: "Active", FieldType: "boolean"},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	if entity.TableName != "data_customer" {
		t.Fatalf("unexpected table name: %s", entity.TableName)
	}

	recordID, err := service.CreateRecord(context.Background(), entity.ID, map[string]interface{}{
		"full_name": "Ada Lovelace",
		"email":     "ada@example.com",
		"active":    true,
	})
	if err != nil {
		t.Fatalf("create record: %v", err)
	}
	if recordID != 1 {
		t.Fatalf("unexpected record id: %d", recordID)
	}

	records, err := service.ListRecords(context.Background(), entity.ID)
	if err != nil {
		t.Fatalf("list records: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0]["full_name"] != "Ada Lovelace" {
		t.Fatalf("unexpected full name: %v", records[0]["full_name"])
	}
}

func TestCreateEntityRejectsDuplicateFields(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	service := NewService(db)
	_, err = service.CreateEntity(context.Background(), Entity{Name: "Product"}, []Field{
		{Name: "Name", Label: "Name", FieldType: "text"},
		{Name: " name ", Label: "Second name", FieldType: "text"},
	})
	if err == nil {
		t.Fatal("expected duplicate field error")
	}
}
