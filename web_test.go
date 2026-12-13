package main

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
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
		{Name: "identity_document", Label: "Identity document", FieldType: "upload"},
	})
	if err != nil {
		t.Fatalf("create test entity: %v", err)
	}
	recordID, err := service.CreateRecord(context.Background(), entity.ID, map[string]interface{}{
		"name":              "Ada Lovelace",
		"identity_document": "/tmp/identity.pdf",
	})
	if err != nil {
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
		"/entities/" + strconv.FormatInt(entity.ID, 10) + "/records/" + strconv.FormatInt(recordID, 10) + "/edit",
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
			if strings.HasSuffix(path, "/edit") &&
				(!strings.Contains(recorder.Body.String(), `name="value_identity_document"`) ||
					!strings.Contains(recorder.Body.String(), `value="/tmp/identity.pdf"`)) {
				t.Fatal("record form did not render the saved upload path")
			}
		})
	}
}

func TestPageQueryDefaultsToTenRows(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/entities/1/records", nil)
	page, limit, err := pageQuery(request)
	if err != nil {
		t.Fatalf("page query: %v", err)
	}
	if page != 1 || limit != 10 {
		t.Fatalf("unexpected defaults: page=%d limit=%d", page, limit)
	}

	request = httptest.NewRequest(http.MethodGet, "/entities/1/records?page=2&limit=50", nil)
	page, limit, err = pageQuery(request)
	if err != nil {
		t.Fatalf("page query with explicit values: %v", err)
	}
	if page != 2 || limit != 50 {
		t.Fatalf("explicit pagination values were not preserved: page=%d limit=%d", page, limit)
	}
}

func TestEntityEditAndDeleteRoutes(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "entity-crud.db"))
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
	entity, err := service.CreateEntity(context.Background(), data.Entity{Name: "Contact"}, []data.Field{
		{Name: "name", Label: "Name", FieldType: "text"},
		{Name: "notes", Label: "Notes", FieldType: "text"},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	recordID, err := service.CreateRecord(context.Background(), entity.ID, map[string]interface{}{
		"name": "Ada", "notes": "original",
	})
	if err != nil {
		t.Fatalf("create record: %v", err)
	}
	app := &App{ctx: context.Background(), db: db, data: service, views: views}
	handler := app.handler()
	entityPath := "/entities/" + strconv.FormatInt(entity.ID, 10)

	for _, path := range []string{
		entityPath + "/edit",
		entityPath + "/fields",
		entityPath + "/fields/new",
		entityPath + "/fields/" + strconv.FormatInt(entity.Fields[0].ID, 10) + "/edit",
		entityPath + "/records?page=1&limit=10",
		entityPath + "/records/" + strconv.FormatInt(recordID, 10) + "/edit",
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s: status=%d body=%s", path, recorder.Code, recorder.Body.String())
		}
	}

	updateField := url.Values{
		"name": {"full_name"}, "label": {"Full name"}, "field_type": {"text"},
		"default_value": {""}, "required": {"true"},
	}
	request := httptest.NewRequest(http.MethodPost,
		entityPath+"/fields/"+strconv.FormatInt(entity.Fields[0].ID, 10),
		strings.NewReader(updateField.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Full name") {
		t.Fatalf("update field: status=%d body=%s", response.Code, response.Body.String())
	}

	updateRecord := url.Values{"value_full_name": {"Ada Lovelace"}, "value_notes": {"updated"}}
	request = httptest.NewRequest(http.MethodPost,
		entityPath+"/records/"+strconv.FormatInt(recordID, 10),
		strings.NewReader(updateRecord.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Ada Lovelace") {
		t.Fatalf("update record: status=%d body=%s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost,
		entityPath+"/records/"+strconv.FormatInt(recordID, 10)+"/delete", nil))
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "Ada Lovelace") {
		t.Fatalf("delete record: status=%d body=%s", response.Code, response.Body.String())
	}
}
