package websites

import (
	"context"
	"path/filepath"
	"testing"

	"webform/internal/data"
	"webform/internal/database"
)

func TestCreateWebsiteFormAndFieldMapping(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "websites.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	entity, err := data.NewService(db).CreateEntity(ctx, data.Entity{Name: "Customer"}, []data.Field{
		{Name: "email", Label: "Email", FieldType: "email", Required: true},
		{Name: "identity_document", Label: "Identity document", FieldType: "upload"},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	profileRoot := filepath.Join(t.TempDir(), "profiles")
	service := NewService(db, profileRoot)

	website, err := service.CreateWebsite(ctx, Website{
		Name:     "Example portal",
		BaseURL:  "https://example.test",
		LoginURL: "https://example.test/login",
	}, "Example profile")
	if err != nil {
		t.Fatalf("create website: %v", err)
	}
	if website.BrowserProfileName != "Example profile" {
		t.Fatalf("unexpected profile name: %q", website.BrowserProfileName)
	}
	if !filepath.IsAbs(website.BrowserProfileDir) {
		t.Fatalf("expected absolute browser profile path, got %q", website.BrowserProfileDir)
	}

	form, err := service.CreateForm(ctx, Form{
		WebsiteID:      website.ID,
		Name:           "Register customer",
		TargetURL:      "https://example.test/register",
		SubmitSelector: "#submit",
		Entity:         entity,
	}, []FieldMapping{{
		SourceFieldID:  entity.Fields[0].ID,
		TargetSelector: "#email",
		SelectorType:   "css",
		TargetType:     "input",
		Required:       true,
	}, {
		SourceFieldID:  entity.Fields[1].ID,
		TargetSelector: "#identity-document",
		SelectorType:   "css",
		TargetType:     "file",
	}})
	if err != nil {
		t.Fatalf("create website form: %v", err)
	}
	if len(form.Mappings) != 2 || form.Mappings[0].SourceFieldName != "email" ||
		form.Mappings[1].SourceFieldName != "identity_document" || form.Mappings[1].TargetType != "file" {
		t.Fatalf("unexpected mappings: %#v", form.Mappings)
	}
	if form.Entity.ID != entity.ID {
		t.Fatalf("unexpected form entity: %d", form.Entity.ID)
	}
	secondForm, err := service.CreateForm(ctx, Form{
		WebsiteID:      website.ID,
		Name:           "Confirm customer",
		TargetURL:      "https://example.test/confirm",
		SubmitSelector: "#continue",
		Entity:         entity,
	}, []FieldMapping{{
		SourceFieldID:  entity.Fields[0].ID,
		TargetSelector: "#email",
		TargetType:     "input",
	}})
	if err != nil {
		t.Fatalf("create second website form: %v", err)
	}
	workflow, err := service.CreateWorkflow(ctx, Workflow{
		WebsiteID: website.ID,
		Name:      "Customer registration",
	}, []int64{form.ID, secondForm.ID})
	if err != nil {
		t.Fatalf("create workflow: %v", err)
	}
	if len(workflow.Steps) != 2 || workflow.Steps[0].Position != 1 ||
		workflow.Steps[0].Form.ID != form.ID || workflow.Steps[1].Form.ID != secondForm.ID {
		t.Fatalf("workflow steps did not preserve form order: %#v", workflow.Steps)
	}
	workflow, err = service.UpdateWorkflow(ctx, Workflow{
		ID:          workflow.ID,
		Name:        "Updated customer registration",
		Description: "Updated description",
	}, []int64{secondForm.ID, form.ID})
	if err != nil {
		t.Fatalf("update workflow: %v", err)
	}
	if workflow.Name != "Updated customer registration" ||
		workflow.Description != "Updated description" ||
		len(workflow.Steps) != 2 || workflow.Steps[0].Position != 1 ||
		workflow.Steps[0].Form.ID != secondForm.ID || workflow.Steps[1].Form.ID != form.ID {
		t.Fatalf("workflow update did not persist name, description, and step order: %#v", workflow)
	}
	if err := service.DeleteForm(ctx, secondForm.ID); err != nil {
		t.Fatalf("delete workflow form: %v", err)
	}
	if _, err := service.GetWorkflow(ctx, workflow.ID); err == nil {
		t.Fatal("expected workflow with a deleted form step to be removed")
	}
}

func TestCreateWebsiteRejectsNonHTTPURL(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "invalid-website.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	service := NewService(db, t.TempDir())
	_, err = service.CreateWebsite(context.Background(), Website{
		Name:    "Invalid",
		BaseURL: "file:///tmp/site",
	}, "Default")
	if err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestUpdateAndDeleteWebsiteFormMappings(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "update-website.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	entity, err := data.NewService(db).CreateEntity(ctx, data.Entity{Name: "Contact"}, []data.Field{
		{Name: "email", Label: "Email", FieldType: "email"},
		{Name: "name", Label: "Name", FieldType: "text"},
	})
	if err != nil {
		t.Fatalf("create entity: %v", err)
	}
	service := NewService(db, filepath.Join(t.TempDir(), "profiles"))
	website, err := service.CreateWebsite(ctx, Website{
		Name: "Portal", BaseURL: "https://example.test",
	}, "Portal profile")
	if err != nil {
		t.Fatalf("create website: %v", err)
	}
	website, err = service.UpdateWebsite(ctx, Website{
		ID: website.ID, Name: "Updated portal", BaseURL: "https://example.test",
	}, "Portal profile")
	if err != nil {
		t.Fatalf("update website: %v", err)
	}
	if website.Name != "Updated portal" {
		t.Fatalf("unexpected updated website name: %q", website.Name)
	}
	form, err := service.CreateForm(ctx, Form{
		WebsiteID: website.ID,
		Name:      "Contact",
		Entity:    entity,
	}, []FieldMapping{{
		SourceFieldID: entity.Fields[0].ID, TargetSelector: "#email", TargetType: "input",
	}})
	if err != nil {
		t.Fatalf("create form: %v", err)
	}
	updated, err := service.UpdateForm(ctx, Form{
		ID: form.ID, WebsiteID: website.ID, Name: "Updated contact",
		Entity: entity,
	}, []FieldMapping{
		{SourceFieldID: entity.Fields[0].ID, TargetSelector: "#email-address", TargetType: "input"},
		{SourceFieldID: entity.Fields[1].ID, TargetSelector: "#full-name", TargetType: "input"},
	})
	if err != nil {
		t.Fatalf("update form: %v", err)
	}
	if updated.Name != "Updated contact" || len(updated.Mappings) != 2 ||
		updated.Mappings[0].TargetSelector != "#email-address" {
		t.Fatalf("unexpected updated form: %#v", updated)
	}
	mappingPage, mappingTotal, err := service.ListMappingsPage(ctx, form.ID, 1, 1)
	if err != nil {
		t.Fatalf("list mappings page: %v", err)
	}
	if mappingTotal != 2 || len(mappingPage) != 1 {
		t.Fatalf("unexpected mapping page: total=%d mappings=%d", mappingTotal, len(mappingPage))
	}
	if err := service.DeleteForm(ctx, form.ID); err != nil {
		t.Fatalf("delete form: %v", err)
	}
	if _, err := service.GetForm(ctx, form.ID); err == nil {
		t.Fatal("expected deleted form not to exist")
	}
	if err := service.DeleteWebsite(ctx, website.ID); err != nil {
		t.Fatalf("delete website: %v", err)
	}
	if _, err := service.GetWebsite(ctx, website.ID); err == nil {
		t.Fatal("expected deleted website not to exist")
	}
}
