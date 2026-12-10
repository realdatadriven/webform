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

	"webform/internal/browser"
	"webform/internal/data"
	"webform/internal/database"
	"webform/internal/websites"
)

func TestWebsiteConfigurationAndRecordSelectionRoutes(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "website-routes.db"))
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
	dataService := data.NewService(db)
	entity, err := dataService.CreateEntity(ctx, data.Entity{Name: "Contact"}, []data.Field{
		{Name: "email", Label: "Email", FieldType: "email", Required: true},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	if _, err := dataService.CreateRecord(ctx, entity.ID, map[string]interface{}{
		"email": "ada@example.test",
	}); err != nil {
		t.Fatalf("create record: %v", err)
	}

	app := &App{
		ctx:      ctx,
		db:       db,
		data:     dataService,
		websites: websites.NewService(db, filepath.Join(t.TempDir(), "profiles")),
		browser:  browser.NewManager(),
		views:    views,
	}
	handler := app.handler()

	newWebsiteResponse := httptest.NewRecorder()
	handler.ServeHTTP(newWebsiteResponse, httptest.NewRequest(http.MethodGet, "/websites/new", nil))
	if newWebsiteResponse.Code != http.StatusOK ||
		!strings.Contains(newWebsiteResponse.Body.String(), "Configure website") {
		t.Fatalf("new website form: status=%d body=%s", newWebsiteResponse.Code, newWebsiteResponse.Body.String())
	}

	websiteForm := url.Values{
		"name":         {"Example portal"},
		"base_url":     {"https://example.test"},
		"login_url":    {"https://example.test/login"},
		"profile_name": {"Example profile"},
	}
	createWebsite := httptest.NewRequest(http.MethodPost, "/websites", strings.NewReader(websiteForm.Encode()))
	createWebsite.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	websiteResponse := httptest.NewRecorder()
	handler.ServeHTTP(websiteResponse, createWebsite)
	if websiteResponse.Code != http.StatusOK || !strings.Contains(websiteResponse.Body.String(), "Example portal") {
		t.Fatalf("create website response: status=%d body=%s", websiteResponse.Code, websiteResponse.Body.String())
	}

	websiteID := int64(1)
	websiteEditResponse := httptest.NewRecorder()
	handler.ServeHTTP(websiteEditResponse, httptest.NewRequest(http.MethodGet,
		"/websites/"+strconv.FormatInt(websiteID, 10)+"/edit", nil))
	if websiteEditResponse.Code != http.StatusOK ||
		!strings.Contains(websiteEditResponse.Body.String(), "Edit website") {
		t.Fatalf("website edit form: status=%d body=%s", websiteEditResponse.Code, websiteEditResponse.Body.String())
	}
	editorResponse := httptest.NewRecorder()
	handler.ServeHTTP(editorResponse, httptest.NewRequest(http.MethodGet,
		"/websites/"+strconv.FormatInt(websiteID, 10)+"/forms/new", nil))
	if editorResponse.Code != http.StatusOK || !strings.Contains(editorResponse.Body.String(), "Email") {
		t.Fatalf("form editor response: status=%d body=%s", editorResponse.Code, editorResponse.Body.String())
	}

	formValues := url.Values{
		"name":             {"Contact form"},
		"entity_id":        {strconv.FormatInt(entity.ID, 10)},
		"target_url":       {"https://example.test/contact"},
		"source_field_id":  {strconv.FormatInt(entity.Fields[0].ID, 10)},
		"target_selector":  {"#email"},
		"target_type":      {"input"},
		"required":         {strconv.FormatInt(entity.Fields[0].ID, 10)},
		"default_value":    {""},
		"transformation":   {"trim"},
		"submit_selector":  {"button[type=submit]"},
		"success_selector": {".success"},
	}
	createForm := httptest.NewRequest(http.MethodPost,
		"/websites/"+strconv.FormatInt(websiteID, 10)+"/forms",
		strings.NewReader(formValues.Encode()))
	createForm.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	formResponse := httptest.NewRecorder()
	handler.ServeHTTP(formResponse, createForm)
	if formResponse.Code != http.StatusOK || !strings.Contains(formResponse.Body.String(), "Contact form") {
		t.Fatalf("create form response: status=%d body=%s", formResponse.Code, formResponse.Body.String())
	}

	formEditResponse := httptest.NewRecorder()
	handler.ServeHTTP(formEditResponse, httptest.NewRequest(http.MethodGet,
		"/website-forms/1/edit", nil))
	if formEditResponse.Code != http.StatusOK ||
		!strings.Contains(formEditResponse.Body.String(), "#email") {
		t.Fatalf("form edit response: status=%d body=%s", formEditResponse.Code, formEditResponse.Body.String())
	}

	detailResponse := httptest.NewRecorder()
	handler.ServeHTTP(detailResponse, httptest.NewRequest(http.MethodGet, "/website-forms/1", nil))
	if detailResponse.Code != http.StatusOK ||
		!strings.Contains(detailResponse.Body.String(), "ada@example.test") ||
		!strings.Contains(detailResponse.Body.String(), "#email") {
		t.Fatalf("form detail response: status=%d body=%s", detailResponse.Code, detailResponse.Body.String())
	}

	fillValues := url.Values{"record_id": {"1"}}
	fillRequest := httptest.NewRequest(http.MethodPost, "/website-forms/1/fill", strings.NewReader(fillValues.Encode()))
	fillRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	fillResponse := httptest.NewRecorder()
	handler.ServeHTTP(fillResponse, fillRequest)
	if fillResponse.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(fillResponse.Body.String(), "open this website in Chrome") {
		t.Fatalf("fill without browser response: status=%d body=%s", fillResponse.Code, fillResponse.Body.String())
	}
}
