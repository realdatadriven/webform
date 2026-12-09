package main

import (
	"net/http"
	"strconv"
	"strings"

	"webform/internal/data"
)

type webHandler struct {
	app *App
}

func (h *webHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a := h.app
	if a.data == nil || a.views == nil {
		http.Error(w, "application is not initialized", http.StatusServiceUnavailable)
		return
	}

	path := strings.Trim(r.URL.Path, "/")
	if strings.HasPrefix(path, "websites") ||
		strings.HasPrefix(path, "website-forms/") ||
		path == "mapping-fields" {
		a.serveWebsiteRequest(w, r, path)
		return
	}
	switch {
	case r.Method == http.MethodGet && path == "entities":
		a.renderEntityList(w)
	case r.Method == http.MethodGet && path == "entities/new":
		a.renderEntityForm(w)
	case r.Method == http.MethodGet && path == "fields/new":
		a.execute(w, "field-row.html", a.fieldIndex.Add(1))
	case r.Method == http.MethodPost && path == "entities":
		a.createEntity(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(path, "entities/"):
		parts := strings.Split(path, "/")
		if len(parts) < 2 {
			http.NotFound(w, r)
			return
		}
		entityID, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			http.Error(w, "invalid entity id", http.StatusBadRequest)
			return
		}
		if len(parts) == 3 && parts[2] == "record-form" {
			a.renderRecordForm(w, entityID)
			return
		}
		if len(parts) == 3 && parts[2] == "records" {
			a.renderRecordTable(w, entityID)
			return
		}
		if len(parts) == 2 {
			a.renderWorkspace(w, entityID)
			return
		}
		http.NotFound(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(path, "entities/"):
		parts := strings.Split(path, "/")
		if len(parts) == 3 && parts[2] == "records" {
			entityID, err := strconv.ParseInt(parts[1], 10, 64)
			if err != nil {
				http.Error(w, "invalid entity id", http.StatusBadRequest)
				return
			}
			a.createRecord(w, r, entityID)
			return
		}
		http.NotFound(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (a *App) renderEntityList(w http.ResponseWriter) {
	entities, err := a.data.ListEntities(a.ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "entity-list.html", entities)
}

func (a *App) renderEntityForm(w http.ResponseWriter) {
	a.fieldIndex.Store(0)
	a.execute(w, "entity-form.html", nil)
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func (a *App) renderWorkspace(w http.ResponseWriter, entityID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	records, err := a.data.ListRecords(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "workspace.html", map[string]interface{}{
		"Entity":  entity,
		"Records": records,
	})
}

func (a *App) renderRecordForm(w http.ResponseWriter, entityID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	a.execute(w, "record-form.html", entity)
}

func (a *App) renderRecordTable(w http.ResponseWriter, entityID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	records, err := a.data.ListRecords(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "record-table.html", map[string]interface{}{
		"Entity":  entity,
		"Records": records,
	})
}

func (a *App) createEntity(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entity := data.Entity{
		Name:         strings.TrimSpace(r.FormValue("name")),
		SingularName: strings.TrimSpace(r.FormValue("singular_name")),
		Description:  strings.TrimSpace(r.FormValue("description")),
	}
	names := r.Form["field_name"]
	labels := r.Form["field_label"]
	types := r.Form["field_type"]
	requiredIndexes := r.Form["field_required"]
	uniqueIndexes := r.Form["field_unique"]
	fields := make([]data.Field, 0, len(names))
	for index, name := range names {
		fieldType := ""
		if index < len(types) {
			fieldType = types[index]
		}
		label := ""
		if index < len(labels) {
			label = labels[index]
		}
		fields = append(fields, data.Field{
			Name:      name,
			Label:     label,
			FieldType: fieldType,
			Required:  containsString(requiredIndexes, strconv.Itoa(index)),
			Unique:    containsString(uniqueIndexes, strconv.Itoa(index)),
			Position:  index,
		})
	}
	created, err := a.data.CreateEntity(a.ctx, entity, fields)
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnprocessableEntity)
		a.execute(w, "error.html", err.Error())
		return
	}
	w.Header().Set("HX-Trigger", "refreshEntities")
	a.renderWorkspace(w, created.ID)
}

func (a *App) createRecord(w http.ResponseWriter, r *http.Request, entityID int64) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	values := make(map[string]interface{})
	for _, field := range entity.Fields {
		key := "value_" + field.Name
		if field.FieldType == "boolean" {
			values[field.Name] = r.FormValue(key) == "true"
			continue
		}
		values[field.Name] = r.FormValue(key)
	}
	if _, err := a.data.CreateRecord(a.ctx, entityID, values); err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnprocessableEntity)
		a.execute(w, "error.html", err.Error())
		return
	}
	a.renderRecordTable(w, entityID)
}

func (a *App) execute(w http.ResponseWriter, name string, data interface{}) {
	a.executeStatus(w, name, data, http.StatusOK)
}

func (a *App) executeStatus(w http.ResponseWriter, name string, data interface{}, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	if err := a.views.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
