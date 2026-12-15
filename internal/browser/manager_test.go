package browser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"webform/internal/websites"

	"github.com/chromedp/chromedp"
)

func TestPrepareMappingsUsesDefaultsAndTransformations(t *testing.T) {
	mappings := []websites.FieldMapping{
		{
			SourceFieldName:  "name",
			SourceFieldLabel: "Name",
			TargetSelector:   "#name",
			TargetType:       "input",
			Required:         true,
			Transformation:   "trim",
		},
		{
			SourceFieldName:  "country",
			SourceFieldLabel: "Country",
			TargetSelector:   "select[name=country]",
			TargetType:       "select",
			DefaultValue:     "CV",
			Transformation:   "uppercase",
		},
	}
	prepared, err := prepareMappings(mappings, map[string]interface{}{
		"name": "  Ada Lovelace  ",
	})
	if err != nil {
		t.Fatalf("prepare mappings: %v", err)
	}
	if prepared[0].value != "Ada Lovelace" || prepared[1].value != "CV" {
		t.Fatalf("unexpected prepared mapping values: %#v", prepared)
	}
}

func TestPrepareMappingsRejectsMissingRequiredValue(t *testing.T) {
	_, err := prepareMappings([]websites.FieldMapping{{
		SourceFieldName:  "email",
		SourceFieldLabel: "Email",
		TargetSelector:   "#email",
		TargetType:       "input",
		Required:         true,
	}}, map[string]interface{}{})
	if err == nil || !strings.Contains(err.Error(), "Email is required") {
		t.Fatalf("expected required mapping error, got %v", err)
	}
}

func TestFillMappingRejectsMissingUploadFile(t *testing.T) {
	err := fillMapping(context.Background(), preparedMapping{
		selector: "#upload",
		target:   "file",
		value:    filepath.Join(t.TempDir(), "missing.pdf"),
	})
	if err == nil || !strings.Contains(err.Error(), "access upload file") {
		t.Fatalf("expected missing upload file error, got %v", err)
	}
}

func TestFillMappingsInChrome(t *testing.T) {
	chromePath, err := exec.LookPath("google-chrome")
	if err != nil {
		t.Skip("google-chrome is not installed")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write([]byte(`<input id="name"><select id="country"><option value="CV">Cape Verde</option></select><input id="active" type="checkbox"><input id="upload" type="file"><script>setTimeout(() => { const input = document.createElement("input"); input.id = "delayed"; document.body.append(input); }, 1200);</script>`)); err != nil {
			t.Errorf("write test page: %v", err)
		}
	}))
	defer server.Close()
	uploadPath := filepath.Join(t.TempDir(), "identity.pdf")
	if err := os.WriteFile(uploadPath, []byte("test document"), 0o600); err != nil {
		t.Fatalf("write upload test file: %v", err)
	}

	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	options = append(options, chromedp.ExecPath(chromePath), chromedp.Headless)
	allocatorContext, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	defer cancelAllocator()
	browserContext, cancelBrowser := chromedp.NewContext(allocatorContext)
	defer cancelBrowser()

	if err := chromedp.Do(browserContext, chromedp.Navigate(server.URL)); err != nil {
		t.Fatalf("launch test Chrome: %v", err)
	}
	mappings, err := prepareMappings([]websites.FieldMapping{
		{SourceFieldName: "delayed", TargetSelector: "#delayed", TargetType: "input"},
		{SourceFieldName: "name", TargetSelector: "#name", TargetType: "input"},
		{SourceFieldName: "country", TargetSelector: "#country", TargetType: "select"},
		{SourceFieldName: "active", TargetSelector: "#active", TargetType: "checkbox"},
		{SourceFieldName: "upload", TargetSelector: "#upload", TargetType: "file"},
	}, map[string]interface{}{
		"delayed": "ready",
		"name":    `Ada "A" Lovelace`,
		"country": "CV",
		"active":  int64(1),
		"upload":  uploadPath,
	})
	if err != nil {
		t.Fatalf("prepare mappings: %v", err)
	}
	for _, mapping := range mappings {
		if err := fillMapping(browserContext, mapping); err != nil {
			t.Fatalf("fill mapping %q: %v", mapping.selector, err)
		}
	}
	result, err := chromedp.Run(browserContext, chromedp.Evaluate[string](`JSON.stringify({
		name: document.querySelector("#name").value,
		delayed: document.querySelector("#delayed").value,
		country: document.querySelector("#country").value,
		active: document.querySelector("#active").checked,
		upload: document.querySelector("#upload").files[0].name
	})`))
	if err != nil {
		t.Fatalf("read filled values: %v", err)
	}
	expected := `{"name":"Ada \"A\" Lovelace","delayed":"ready","country":"CV","active":true,"upload":"identity.pdf"}`
	if result != expected {
		t.Fatalf("unexpected values: got %s want %s", result, expected)
	}
}
