package main

import (
	"context"
	"html/template"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"webform/internal/data"
	"webform/internal/database"
)

func TestWebHandlerServesTemplateFragments(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "web-test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	views, err := template.ParseFS(templates, "frontend/templates/*.html")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	service := data.NewService(db)
	entity, err := service.CreateEntity(context.Background(), data.Entity{
		Name: "Customer",
	}, []data.Field{
		{Name: "name", Label: "Name", FieldType: "text"},
	})
	if err != nil {
		t.Fatalf("create test entity: %v", err)
	}
	if _, err := service.CreateRecord(context.Background(), entity.ID, map[string]interface{}{
		"name": "Ada Lovelace",
	}); err != nil {
		t.Fatalf("create test record: %v", err)
	}

	app := &App{
		ctx:   context.Background(),
		db:    db,
		data:  service,
		views: views,
	}

	paths := []string{
		"/entities",
		"/entities/new",
		"/fields/new",
		"/entities/" + strconv.FormatInt(entity.ID, 10),
		"/entities/" + strconv.FormatInt(entity.ID, 10) + "/record-form",
		"/entities/" + strconv.FormatInt(entity.ID, 10) + "/records",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest("GET", path, nil)
			app.handler().ServeHTTP(recorder, request)

			if recorder.Code != 200 {
				t.Fatalf("unexpected status: %d; body: %s", recorder.Code, recorder.Body.String())
			}
			if strings.Contains(recorder.Body.String(), "<!DOCTYPE html>") {
				t.Fatal("expected an HTML fragment, got the full application page")
			}
			if strings.HasSuffix(path, "/records") && !strings.Contains(recorder.Body.String(), "Ada Lovelace") {
				t.Fatal("record table did not render the saved record")
			}
		})
	}
}
