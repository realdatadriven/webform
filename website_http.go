package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"webform/internal/data"
	"webform/internal/websites"
)

type recordOption struct {
	ID    int64
	Label string
}

func (a *App) serveWebsiteRequest(w http.ResponseWriter, r *http.Request, path string) {
	switch {
	case r.Method == http.MethodGet && path == "websites":
		a.renderWebsiteList(w)
	case r.Method == http.MethodGet && path == "websites/new":
		a.execute(w, "website-form.html", nil)
	case r.Method == http.MethodPost && path == "websites":
		a.createWebsite(w, r)
	case r.Method == http.MethodGet && path == "mapping-fields":
		a.renderMappingFields(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(path, "websites/"):
		parts := strings.Split(path, "/")
		websiteID, err := parseRouteID(parts, 1)
		if err != nil {
			http.Error(w, "invalid website id", http.StatusBadRequest)
			return
		}
		if len(parts) == 4 && parts[2] == "forms" && parts[3] == "new" {
			a.renderWebsiteFormEditor(w, websiteID)
			return
		}
		if len(parts) == 2 {
			a.renderWebsiteDetail(w, websiteID)
			return
		}
		http.NotFound(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(path, "websites/"):
		parts := strings.Split(path, "/")
		websiteID, err := parseRouteID(parts, 1)
		if err != nil {
			http.Error(w, "invalid website id", http.StatusBadRequest)
			return
		}
		if len(parts) == 3 && parts[2] == "forms" {
			a.createWebsiteForm(w, r, websiteID)
			return
		}
		http.NotFound(w, r)
	case strings.HasPrefix(path, "website-forms/"):
		parts := strings.Split(path, "/")
		formID, err := parseRouteID(parts, 1)
		if err != nil {
			http.Error(w, "invalid form id", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodGet && len(parts) == 2 {
			a.renderWebsiteFormDetail(w, formID)
			return
		}
		if r.Method == http.MethodPost && len(parts) == 3 && parts[2] == "open" {
			a.openWebsiteForm(w, formID)
			return
		}
		if r.Method == http.MethodPost && len(parts) == 3 && parts[2] == "fill" {
			a.fillWebsiteForm(w, r, formID)
			return
		}
		http.NotFound(w, r)
	default:
		http.NotFound(w, r)
	}
}

func parseRouteID(parts []string, index int) (int64, error) {
	if index >= len(parts) {
		return 0, fmt.Errorf("missing route id")
	}
	id, err := strconv.ParseInt(parts[index], 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("invalid route id")
	}
	return id, nil
}

func (a *App) renderWebsiteList(w http.ResponseWriter) {
	websites, err := a.websites.ListWebsites(a.ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "website-list.html", websites)
}

func (a *App) createWebsite(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	website, err := a.websites.CreateWebsite(a.ctx, websites.Website{
		Name:        r.FormValue("name"),
		BaseURL:     r.FormValue("base_url"),
		LoginURL:    r.FormValue("login_url"),
		Description: r.FormValue("description"),
	}, r.FormValue("profile_name"))
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	w.Header().Set("HX-Trigger", "refreshWebsites")
	a.renderWebsiteDetail(w, website.ID)
}

func (a *App) renderWebsiteDetail(w http.ResponseWriter, websiteID int64) {
	website, err := a.websites.GetWebsite(a.ctx, websiteID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	forms, err := a.websites.ListForms(a.ctx, websiteID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "website-detail.html", map[string]interface{}{
		"Website": website,
		"Forms":   forms,
	})
}

func (a *App) renderWebsiteFormEditor(w http.ResponseWriter, websiteID int64) {
	website, err := a.websites.GetWebsite(a.ctx, websiteID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	entities, err := a.data.ListEntities(a.ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var initialFields []data.Field
	if len(entities) > 0 {
		initialFields = entities[0].Fields
	}
	a.execute(w, "website-form-editor.html", map[string]interface{}{
		"Website":       website,
		"Entities":      entities,
		"InitialFields": initialFields,
	})
}

func (a *App) renderMappingFields(w http.ResponseWriter, r *http.Request) {
	entityID, err := strconv.ParseInt(r.URL.Query().Get("entity_id"), 10, 64)
	if err != nil || entityID < 1 {
		http.Error(w, "select a valid data structure", http.StatusBadRequest)
		return
	}
	fields, err := a.data.ListFields(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	a.execute(w, "mapping-fields.html", fields)
}

func (a *App) createWebsiteForm(w http.ResponseWriter, r *http.Request, websiteID int64) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entityID, err := strconv.ParseInt(r.FormValue("entity_id"), 10, 64)
	if err != nil || entityID < 1 {
		a.renderHTMXError(w, fmt.Errorf("select a data structure"))
		return
	}
	sourceIDs := r.Form["source_field_id"]
	selectors := r.Form["target_selector"]
	targetTypes := r.Form["target_type"]
	requiredIDs := r.Form["required"]
	defaultValues := r.Form["default_value"]
	transformations := r.Form["transformation"]
	mappings := make([]websites.FieldMapping, 0, len(sourceIDs))
	for index, sourceID := range sourceIDs {
		fieldID, err := strconv.ParseInt(sourceID, 10, 64)
		if err != nil {
			a.renderHTMXError(w, fmt.Errorf("invalid source field"))
			return
		}
		get := func(values []string) string {
			if index < len(values) {
				return values[index]
			}
			return ""
		}
		mappings = append(mappings, websites.FieldMapping{
			SourceFieldID:  fieldID,
			TargetSelector: get(selectors),
			SelectorType:   "css",
			TargetType:     get(targetTypes),
			Required:       containsString(requiredIDs, sourceID),
			DefaultValue:   get(defaultValues),
			Transformation: get(transformations),
		})
	}
	_, err = a.websites.CreateForm(a.ctx, websites.Form{
		WebsiteID:       websiteID,
		Name:            r.FormValue("name"),
		TargetURL:       r.FormValue("target_url"),
		SubmitSelector:  r.FormValue("submit_selector"),
		SuccessSelector: r.FormValue("success_selector"),
		Entity:          data.Entity{ID: entityID},
	}, mappings)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	w.Header().Set("HX-Trigger", "refreshWebsites")
	a.renderWebsiteDetail(w, websiteID)
}

func (a *App) renderWebsiteFormDetail(w http.ResponseWriter, formID int64) {
	form, err := a.websites.GetForm(a.ctx, formID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	records, err := a.data.ListRecords(a.ctx, form.Entity.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	options := make([]recordOption, 0, len(records))
	for _, record := range records {
		options = append(options, recordOption{
			ID:    recordID(record),
			Label: recordLabel(record, form.Entity.Fields),
		})
	}
	a.execute(w, "website-form-detail.html", map[string]interface{}{
		"Form":    form,
		"Records": options,
	})
}

func (a *App) openWebsiteForm(w http.ResponseWriter, formID int64) {
	form, err := a.websites.GetForm(a.ctx, formID)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	startURL := form.TargetURL
	if startURL == "" {
		startURL = form.Website.LoginURL
	}
	if startURL == "" {
		startURL = form.Website.BaseURL
	}
	if err := a.browser.Open(form.Website.BrowserProfileID, form.Website.BrowserProfileDir, startURL); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	a.execute(w, "automation-status.html", map[string]interface{}{
		"Message": "Chrome is open. Sign in or navigate to the target form; WebForm will not submit it.",
	})
}

func (a *App) fillWebsiteForm(w http.ResponseWriter, r *http.Request, formID int64) {
	if err := r.ParseForm(); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	recordID, err := strconv.ParseInt(r.FormValue("record_id"), 10, 64)
	if err != nil || recordID < 1 {
		a.renderHTMXError(w, fmt.Errorf("select a record"))
		return
	}
	form, err := a.websites.GetForm(a.ctx, formID)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	record, err := a.data.GetRecord(a.ctx, form.Entity.ID, recordID)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	if err := a.browser.Fill(form.Website.BrowserProfileID, form.Mappings, record); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	a.execute(w, "automation-status.html", map[string]interface{}{
		"Message": "Record fields filled. Review them in Chrome and submit the website form yourself.",
	})
}

func (a *App) renderHTMXError(w http.ResponseWriter, err error) {
	a.executeStatus(w, "automation-status.html", map[string]interface{}{
		"Error":   true,
		"Message": err.Error(),
	}, http.StatusUnprocessableEntity)
}

func recordID(record map[string]interface{}) int64 {
	id, _ := record["id"].(int64)
	return id
}

func recordLabel(record map[string]interface{}, fields []data.Field) string {
	parts := make([]string, 0, 3)
	for _, field := range fields {
		value := record[field.Name]
		if value == nil || fmt.Sprint(value) == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s: %v", field.Label, value))
		if len(parts) == 2 {
			break
		}
	}
	label := fmt.Sprintf("Record #%v", record["id"])
	if len(parts) > 0 {
		label += " — " + strings.Join(parts, " · ")
	}
	if len(label) > 100 {
		label = label[:97] + "..."
	}
	return label
}
