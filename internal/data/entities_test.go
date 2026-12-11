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
		{Name: "identity_document", Label: "Identity document", FieldType: "upload"},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	if entity.TableName != "data_customer" {
		t.Fatalf("unexpected table name: %s", entity.TableName)
	}

	recordID, err := service.CreateRecord(context.Background(), entity.ID, map[string]interface{}{
		"full_name":         "Ada Lovelace",
		"email":             "ada@example.com",
		"active":            true,
		"identity_document": "/tmp/identity.pdf",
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
	if records[0]["identity_document"] != "/tmp/identity.pdf" {
		t.Fatalf("unexpected upload path: %v", records[0]["identity_document"])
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

func TestUpdateFieldsPreservesDataAndSupportsPagination(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "update-fields.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	service := NewService(db)
	entity, err := service.CreateEntity(context.Background(), Entity{Name: "Contact"}, []Field{
		{Name: "full_name", Label: "Full name", FieldType: "text"},
		{Name: "email", Label: "Email", FieldType: "email"},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	for _, name := range []string{"Ada", "Grace", "Katherine"} {
		if _, err := service.CreateRecord(context.Background(), entity.ID, map[string]interface{}{
			"full_name": name,
			"email":     name + "@example.test",
		}); err != nil {
			t.Fatalf("create record: %v", err)
		}
	}

	fields := entity.Fields
	fields[0].Name = "display_name"
	fields[0].Label = "Display name"
	fields = append(fields, Field{Name: "notes", Label: "Notes", FieldType: "text"})
	if err := service.UpdateFields(context.Background(), entity.ID, fields); err != nil {
		t.Fatalf("update fields: %v", err)
	}
	fieldPage, fieldTotal, err := service.ListFieldsPage(context.Background(), entity.ID, 2, 2)
	if err != nil {
		t.Fatalf("list fields page: %v", err)
	}
	if fieldTotal != 3 || len(fieldPage) != 1 {
		t.Fatalf("unexpected field page: total=%d fields=%d", fieldTotal, len(fieldPage))
	}
	page, total, err := service.ListRecordsPage(context.Background(), entity.ID, 2, 2)
	if err != nil {
		t.Fatalf("list records page: %v", err)
	}
	if total != 3 || len(page) != 1 {
		t.Fatalf("unexpected page result: total=%d records=%d", total, len(page))
	}
	if page[0]["display_name"] != "Ada" {
		t.Fatalf("renamed field value was not preserved: %v", page[0]["display_name"])
	}

	if err := service.UpdateFields(context.Background(), entity.ID, []Field{fields[0]}); err != nil {
		t.Fatalf("remove field: %v", err)
	}
	updated, err := service.GetRecord(context.Background(), entity.ID, int64(page[0]["id"].(int64)))
	if err != nil {
		t.Fatalf("get record after field removal: %v", err)
	}
	if _, exists := updated["email"]; exists {
		t.Fatal("removed field column is still present")
	}
}

func TestUpdateAndDeleteRecord(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "update-record.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	service := NewService(db)
	entity, err := service.CreateEntity(context.Background(), Entity{Name: "Contact"}, []Field{
		{Name: "name", Label: "Name", FieldType: "text", Required: true},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	recordID, err := service.CreateRecord(context.Background(), entity.ID, map[string]interface{}{"name": "Ada"})
	if err != nil {
		t.Fatalf("create record: %v", err)
	}
	if err := service.UpdateRecord(context.Background(), entity.ID, recordID, map[string]interface{}{"name": "Grace"}); err != nil {
		t.Fatalf("update record: %v", err)
	}
	record, err := service.GetRecord(context.Background(), entity.ID, recordID)
	if err != nil {
		t.Fatalf("get updated record: %v", err)
	}
	if record["name"] != "Grace" {
		t.Fatalf("unexpected updated value: %v", record["name"])
	}
	if err := service.DeleteRecord(context.Background(), entity.ID, recordID); err != nil {
		t.Fatalf("delete record: %v", err)
	}
	if _, err := service.GetRecord(context.Background(), entity.ID, recordID); err == nil {
		t.Fatal("expected deleted record to be absent")
	}
	if err := service.DeleteEntity(context.Background(), entity.ID); err != nil {
		t.Fatalf("delete entity: %v", err)
	}
	if _, err := service.GetEntity(context.Background(), entity.ID); err == nil {
		t.Fatal("expected deleted entity to be absent")
	}
}
