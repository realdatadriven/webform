package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"webform/internal/data"
)

type webHandler struct {
	app *App
}

const defaultPageLimit = 10

func (h *webHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a := h.app
	if a.data == nil || a.views == nil {
		http.Error(w, "application is not initialized", http.StatusServiceUnavailable)
		return
	}

	path := strings.Trim(r.URL.Path, "/")
	if strings.HasPrefix(path, "websites") ||
		strings.HasPrefix(path, "website-forms/") ||
		strings.HasPrefix(path, "workflows/") ||
		strings.HasPrefix(path, "workflow-runs/") ||
		path == "workflow-step-row" ||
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
			a.renderRecordTable(w, r, entityID)
			return
		}
		if len(parts) == 3 && parts[2] == "fields" {
			a.renderFieldTable(w, r, entityID)
			return
		}
		if len(parts) == 4 && parts[2] == "fields" && parts[3] == "new" {
			a.renderFieldForm(w, entityID, nil)
			return
		}
		if len(parts) == 5 && parts[2] == "fields" && parts[4] == "edit" {
			fieldID, err := parseRouteID(parts, 3)
			if err != nil {
				http.Error(w, "invalid field id", http.StatusBadRequest)
				return
			}
			entity, err := a.data.GetEntity(a.ctx, entityID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			for _, field := range entity.Fields {
				if field.ID == fieldID {
					a.renderFieldForm(w, entityID, &field)
					return
				}
			}
			http.NotFound(w, r)
			return
		}
		if len(parts) == 3 && parts[2] == "edit" {
			a.renderEntityEditForm(w, entityID)
			return
		}
		if len(parts) == 5 && parts[2] == "records" && parts[4] == "edit" {
			recordID, err := parseRouteID(parts, 3)
			if err != nil {
				http.Error(w, "invalid record id", http.StatusBadRequest)
				return
			}
			a.renderRecordEditForm(w, entityID, recordID)
			return
		}
		if len(parts) == 2 {
			a.renderWorkspace(w, r, entityID)
			return
		}
		http.NotFound(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(path, "entities/"):
		parts := strings.Split(path, "/")
		if len(parts) == 3 && parts[2] == "records" {
			entityID, err := parseRouteID(parts, 1)
			if err != nil {
				http.Error(w, "invalid entity id", http.StatusBadRequest)
				return
			}
			a.createRecord(w, r, entityID)
			return
		}
		entityID, err := parseRouteID(parts, 1)
		if err != nil {
			http.Error(w, "invalid entity id", http.StatusBadRequest)
			return
		}
		switch {
		case len(parts) == 2:
			a.updateEntity(w, r, entityID)
		case len(parts) == 3 && parts[2] == "delete":
			a.deleteEntity(w, entityID)
		case len(parts) == 3 && parts[2] == "fields":
			a.saveField(w, r, entityID, 0)
		case len(parts) == 4 && parts[2] == "fields":
			fieldID, err := parseRouteID(parts, 3)
			if err != nil {
				http.Error(w, "invalid field id", http.StatusBadRequest)
				return
			}
			a.saveField(w, r, entityID, fieldID)
		case len(parts) == 5 && parts[2] == "fields" && parts[4] == "delete":
			fieldID, err := parseRouteID(parts, 3)
			if err != nil {
				http.Error(w, "invalid field id", http.StatusBadRequest)
				return
			}
			a.deleteField(w, r, entityID, fieldID)
		case len(parts) == 5 && parts[2] == "records" && parts[4] == "delete":
			recordID, err := parseRouteID(parts, 3)
			if err != nil {
				http.Error(w, "invalid record id", http.StatusBadRequest)
				return
			}
			a.deleteRecord(w, r, entityID, recordID)
		case len(parts) == 4 && parts[2] == "records":
			recordID, err := parseRouteID(parts, 3)
			if err != nil {
				http.Error(w, "invalid record id", http.StatusBadRequest)
				return
			}
			a.updateRecord(w, r, entityID, recordID)
		default:
			http.NotFound(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func pageQuery(r *http.Request) (int, int, error) {
	page, limit := 1, defaultPageLimit
	if raw := r.URL.Query().Get("page"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			return 0, 0, fmt.Errorf("invalid page")
		}
		page = value
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			return 0, 0, fmt.Errorf("invalid row limit")
		}
		if value > 100 {
			value = 100
		}
		limit = value
	}
	return page, limit, nil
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

func (a *App) renderWorkspace(w http.ResponseWriter, r *http.Request, entityID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	pageNumber, limit, err := pageQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	records, recordCount, err := a.data.ListRecordsPage(a.ctx, entityID, pageNumber, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fields, fieldCount, err := a.data.ListFieldsPage(a.ctx, entityID, pageNumber, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "workspace.html", map[string]interface{}{
		"Entity": entity,
		"RecordsView": map[string]interface{}{
			"Entity":  entity,
			"Records": records,
			"Page":    data.Page{Number: pageNumber, Limit: limit, Total: recordCount},
		},
		"FieldsView": map[string]interface{}{
			"Entity": entity,
			"Fields": fields,
			"Page":   data.Page{Number: pageNumber, Limit: limit, Total: fieldCount},
		},
	})
}

func (a *App) renderRecordForm(w http.ResponseWriter, entityID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	a.execute(w, "record-form.html", map[string]interface{}{
		"Entity": entity,
		"Record": map[string]interface{}{},
	})
}

func (a *App) renderRecordEditForm(w http.ResponseWriter, entityID, recordID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	record, err := a.data.GetRecord(a.ctx, entityID, recordID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	a.execute(w, "record-form.html", map[string]interface{}{
		"Entity": entity,
		"Record": record,
		"Edit":   true,
	})
}

func (a *App) renderRecordTable(w http.ResponseWriter, r *http.Request, entityID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	pageNumber, limit, err := pageQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	records, total, err := a.data.ListRecordsPage(a.ctx, entityID, pageNumber, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "record-table.html", map[string]interface{}{
		"Entity":  entity,
		"Records": records,
		"Page":    data.Page{Number: pageNumber, Limit: limit, Total: total},
	})
}

func (a *App) renderFieldTable(w http.ResponseWriter, r *http.Request, entityID int64) {
	pageNumber, limit, err := pageQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	fields, total, err := a.data.ListFieldsPage(a.ctx, entityID, pageNumber, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "field-table.html", map[string]interface{}{
		"Entity": entity,
		"Fields": fields,
		"Page":   data.Page{Number: pageNumber, Limit: limit, Total: total},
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
	a.renderWorkspace(w, r, created.ID)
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
	a.renderWorkspace(w, r, entityID)
}

func (a *App) renderEntityEditForm(w http.ResponseWriter, entityID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	a.execute(w, "entity-edit-form.html", entity)
}

func (a *App) updateEntity(w http.ResponseWriter, r *http.Request, entityID int64) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	updated, err := a.data.UpdateEntity(a.ctx, data.Entity{
		ID:           entityID,
		Name:         r.FormValue("name"),
		SingularName: r.FormValue("singular_name"),
		Description:  r.FormValue("description"),
	})
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	w.Header().Set("HX-Trigger", "refreshEntities")
	a.renderWorkspace(w, r, updated.ID)
}

func (a *App) deleteEntity(w http.ResponseWriter, entityID int64) {
	if err := a.data.DeleteEntity(a.ctx, entityID); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	w.Header().Set("HX-Trigger", "refreshEntities")
	a.execute(w, "automation-status.html", map[string]interface{}{
		"Message": "Data structure and its records were deleted.",
	})
}

func (a *App) renderFieldForm(w http.ResponseWriter, entityID int64, field *data.Field) {
	a.execute(w, "field-edit-form.html", map[string]interface{}{
		"EntityID": entityID,
		"Field":    field,
	})
}

func (a *App) saveField(w http.ResponseWriter, r *http.Request, entityID, fieldID int64) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	fields := entity.Fields
	field := data.Field{
		ID:           fieldID,
		EntityID:     entityID,
		Name:         r.FormValue("name"),
		Label:        r.FormValue("label"),
		FieldType:    r.FormValue("field_type"),
		Required:     r.FormValue("required") == "true",
		Unique:       r.FormValue("unique") == "true",
		DefaultValue: r.FormValue("default_value"),
	}
	if fieldID == 0 {
		fields = append(fields, field)
	} else {
		found := false
		for index := range fields {
			if fields[index].ID == fieldID {
				fields[index] = field
				found = true
				break
			}
		}
		if !found {
			a.renderHTMXError(w, fmt.Errorf("field not found"))
			return
		}
	}
	if err := a.data.UpdateFields(a.ctx, entityID, fields); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	a.renderWorkspace(w, r, entityID)
}

func (a *App) deleteField(w http.ResponseWriter, r *http.Request, entityID, fieldID int64) {
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	fields := make([]data.Field, 0, len(entity.Fields)-1)
	for _, field := range entity.Fields {
		if field.ID != fieldID {
			fields = append(fields, field)
		}
	}
	if len(fields) == len(entity.Fields) {
		a.renderHTMXError(w, fmt.Errorf("field not found"))
		return
	}
	if err := a.data.UpdateFields(a.ctx, entityID, fields); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	a.renderWorkspace(w, r, entityID)
}

func (a *App) recordValues(r *http.Request, entity data.Entity) map[string]interface{} {
	values := make(map[string]interface{})
	for _, field := range entity.Fields {
		key := "value_" + field.Name
		if field.FieldType == "boolean" {
			values[field.Name] = r.FormValue(key) == "true"
			continue
		}
		values[field.Name] = r.FormValue(key)
	}
	return values
}

func (a *App) updateRecord(w http.ResponseWriter, r *http.Request, entityID, recordID int64) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entity, err := a.data.GetEntity(a.ctx, entityID)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	if err := a.data.UpdateRecord(a.ctx, entityID, recordID, a.recordValues(r, entity)); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	a.renderWorkspace(w, r, entityID)
}

func (a *App) deleteRecord(w http.ResponseWriter, r *http.Request, entityID, recordID int64) {
	if err := a.data.DeleteRecord(a.ctx, entityID, recordID); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	a.renderWorkspace(w, r, entityID)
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
