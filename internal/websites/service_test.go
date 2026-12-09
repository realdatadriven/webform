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
		WebsiteID: website.ID,
		Name:      "Register customer",
		TargetURL: "https://example.test/register",
		Entity:    entity,
	}, []FieldMapping{{
		SourceFieldID:  entity.Fields[0].ID,
		TargetSelector: "#email",
		SelectorType:   "css",
		TargetType:     "input",
		Required:       true,
	}})
	if err != nil {
		t.Fatalf("create website form: %v", err)
	}
	if len(form.Mappings) != 1 || form.Mappings[0].SourceFieldName != "email" {
		t.Fatalf("unexpected mappings: %#v", form.Mappings)
	}
	if form.Entity.ID != entity.ID {
		t.Fatalf("unexpected form entity: %d", form.Entity.ID)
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
