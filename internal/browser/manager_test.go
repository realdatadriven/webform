package browser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"webform/internal/websites"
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

func TestFillScriptInChrome(t *testing.T) {
	chromePath, err := exec.LookPath("google-chrome")
	if err != nil {
		t.Skip("google-chrome is not installed")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write([]byte(`<input id="name"><select id="country"><option value="CV">Cape Verde</option></select><input id="active" type="checkbox">`)); err != nil {
			t.Errorf("write test page: %v", err)
		}
	}))
	defer server.Close()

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
		{SourceFieldName: "name", TargetSelector: "#name", TargetType: "input"},
		{SourceFieldName: "country", TargetSelector: "#country", TargetType: "select"},
		{SourceFieldName: "active", TargetSelector: "#active", TargetType: "checkbox"},
	}, map[string]interface{}{
		"name":    `Ada "A" Lovelace`,
		"country": "CV",
		"active":  int64(1),
	})
	if err != nil {
		t.Fatalf("prepare mappings: %v", err)
	}
	for _, mapping := range mappings {
		script, err := fillScript(mapping)
		if err != nil {
			t.Fatalf("create fill script: %v", err)
		}
		message, err := chromedp.Run(browserContext, chromedp.Evaluate[string](script))
		if err != nil {
			t.Fatalf("run fill script: %v", err)
		}
		if message != "" {
			t.Fatalf("fill script returned error: %s", message)
		}
	}
	result, err := chromedp.Run(browserContext, chromedp.Evaluate[string](`JSON.stringify({
		name: document.querySelector("#name").value,
		country: document.querySelector("#country").value,
		active: document.querySelector("#active").checked
	})`))
	if err != nil {
		t.Fatalf("read filled values: %v", err)
	}
	expected := `{"name":"Ada \"A\" Lovelace","country":"CV","active":true}`
	if result != expected {
		t.Fatalf("unexpected values: got %s want %s", result, expected)
	}
}
