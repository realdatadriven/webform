package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"webform/internal/websites"
)

type workflowRun struct {
	ID         int64
	Workflow   websites.Workflow
	RecordIDs  []int64
	Current    int
	StepNumber int
	StepCount  int
	StepName   string
	State      string
	Message    string
}

type workflowSetupStep struct {
	Step    websites.WorkflowStep
	Records []recordOption
}

type workflowStepRowData struct {
	Index          int
	Forms          []websites.Form
	SelectedFormID int64
}

func (a *App) serveWorkflowRequest(w http.ResponseWriter, r *http.Request, path string) {
	parts := strings.Split(path, "/")
	workflowID, err := parseRouteID(parts, 1)
	if err != nil {
		http.Error(w, "invalid workflow id", http.StatusBadRequest)
		return
	}
	if r.Method == http.MethodGet && len(parts) == 3 && parts[2] == "run" {
		a.renderWorkflowSetup(w, workflowID)
		return
	}
	if r.Method == http.MethodPost && len(parts) == 3 && parts[2] == "run" {
		a.startWorkflowRun(w, r, workflowID)
		return
	}
	if r.Method == http.MethodGet && len(parts) == 3 && parts[2] == "edit" {
		a.renderWorkflowEditor(w, 0, workflowID)
		return
	}
	if r.Method == http.MethodPost && len(parts) == 2 {
		a.updateWorkflow(w, r, workflowID)
		return
	}
	http.NotFound(w, r)
}

func (a *App) serveWorkflowRunRequest(w http.ResponseWriter, r *http.Request, path string) {
	parts := strings.Split(path, "/")
	runID, err := parseRouteID(parts, 1)
	if err != nil {
		http.Error(w, "invalid workflow run id", http.StatusBadRequest)
		return
	}
	if len(parts) == 2 && r.Method == http.MethodGet {
		run, ok := a.getWorkflowRun(runID)
		if !ok {
			http.NotFound(w, r)
			return
		}
		a.renderWorkflowRun(w, run)
		return
	}
	if len(parts) != 3 || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	a.workflowRunMu.Lock()
	run, ok := a.workflowRuns[runID]
	if !ok {
		a.workflowRunMu.Unlock()
		http.NotFound(w, r)
		return
	}
	switch parts[2] {
	case "fill":
		if run.State != "ready" {
			run.Message = "This step is not ready to fill."
		} else if err := a.fillWorkflowStep(run); err != nil {
			run.Message = err.Error()
		} else {
			run.State = "review"
			run.Message = "This step is filled. Review it in Chrome before confirming submission."
		}
	case "confirm":
		if run.State != "review" {
			run.Message = "Fill and review this step before submitting it."
		} else if err := a.browser.Click(run.Workflow.Steps[run.Current].Form.Website.BrowserProfileID,
			run.Workflow.Steps[run.Current].Form.SubmitSelector); err != nil {
			run.Message = err.Error()
		} else if run.Current == len(run.Workflow.Steps)-1 {
			run.State = "complete"
			run.Message = "The final submit control was clicked. Check the visible page for the site's confirmation."
		} else {
			run.Current++
			run.State = "transition"
			run.Message = "Submitted this step. Waiting for the next configured form."
			if err := a.advanceWorkflowStep(run); err != nil {
				run.Message = fmt.Sprintf("%s You can complete any required verification in Chrome, then retry. %v", run.Message, err)
			} else {
				run.Message = "The next step is filled. Review it in Chrome before confirming submission."
			}
		}
	case "retry":
		if run.State != "transition" {
			run.Message = "There is no pending step transition to retry."
		} else if err := a.advanceWorkflowStep(run); err != nil {
			run.Message = err.Error()
		} else {
			run.State = "review"
			run.Message = "The next step is filled. Review it in Chrome before confirming submission."
		}
	default:
		a.workflowRunMu.Unlock()
		http.NotFound(w, r)
		return
	}
	runCopy := *run
	a.workflowRunMu.Unlock()
	a.renderWorkflowRun(w, runCopy)
}

func (a *App) renderWorkflowEditor(w http.ResponseWriter, websiteID, workflowID int64) {
	var workflow websites.Workflow
	edit := workflowID > 0
	if edit {
		var err error
		workflow, err = a.websites.GetWorkflow(a.ctx, workflowID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		websiteID = workflow.WebsiteID
	}
	website, err := a.websites.GetWebsite(a.ctx, websiteID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	forms, err := eligibleWorkflowForms(a, websiteID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows := make([]workflowStepRowData, 0, len(workflow.Steps))
	if edit {
		for _, step := range workflow.Steps {
			rows = append(rows, workflowStepRowData{
				Index:          step.Position,
				Forms:          forms,
				SelectedFormID: step.Form.ID,
			})
		}
	} else {
		rows = []workflowStepRowData{
			{Index: 1, Forms: forms},
			{Index: 2, Forms: forms},
		}
	}
	a.execute(w, "workflow-editor.html", map[string]interface{}{
		"Website":  website,
		"Workflow": workflow,
		"Edit":     edit,
		"Forms":    forms,
		"Rows":     rows,
	})
}

func (a *App) renderWorkflowStepRow(w http.ResponseWriter, r *http.Request) {
	websiteID, err := strconv.ParseInt(r.URL.Query().Get("website_id"), 10, 64)
	if err != nil || websiteID < 1 {
		http.Error(w, "select a valid website", http.StatusBadRequest)
		return
	}
	index, err := strconv.Atoi(r.URL.Query().Get("index"))
	if err != nil || index < 1 {
		http.Error(w, "invalid workflow step index", http.StatusBadRequest)
		return
	}
	forms, err := eligibleWorkflowForms(a, websiteID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.execute(w, "workflow-step-row.html", workflowStepRowData{Index: index, Forms: forms})
}

func eligibleWorkflowForms(a *App, websiteID int64) ([]websites.Form, error) {
	listedForms, err := a.websites.ListForms(a.ctx, websiteID)
	if err != nil {
		return nil, err
	}
	eligible := make([]websites.Form, 0, len(listedForms))
	for _, listedForm := range listedForms {
		form, err := a.websites.GetForm(a.ctx, listedForm.ID)
		if err != nil {
			return nil, err
		}
		if form.TargetURL != "" && form.SubmitSelector != "" && len(form.Mappings) > 0 {
			eligible = append(eligible, form)
		}
	}
	return eligible, nil
}

func (a *App) createWorkflow(w http.ResponseWriter, r *http.Request, websiteID int64) {
	if err := r.ParseForm(); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	formIDs, err := parseWorkflowFormIDs(r)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	_, err = a.websites.CreateWorkflow(a.ctx, websites.Workflow{
		WebsiteID:   websiteID,
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
	}, formIDs)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	w.Header().Set("HX-Trigger", "refreshWebsites")
	a.renderWebsiteDetail(w, websiteID)
}

func (a *App) updateWorkflow(w http.ResponseWriter, r *http.Request, workflowID int64) {
	if err := r.ParseForm(); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	formIDs, err := parseWorkflowFormIDs(r)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	workflow, err := a.websites.UpdateWorkflow(a.ctx, websites.Workflow{
		ID:          workflowID,
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
	}, formIDs)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	w.Header().Set("HX-Trigger", "refreshWebsites")
	a.renderWebsiteDetail(w, workflow.WebsiteID)
}

func parseWorkflowFormIDs(r *http.Request) ([]int64, error) {
	formIDs := make([]int64, 0, len(r.Form["form_id"]))
	for _, rawID := range r.Form["form_id"] {
		formID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || formID < 1 {
			return nil, fmt.Errorf("select a valid form for each workflow step")
		}
		formIDs = append(formIDs, formID)
	}
	return formIDs, nil
}

func (a *App) renderWorkflowSetup(w http.ResponseWriter, workflowID int64) {
	workflow, err := a.websites.GetWorkflow(a.ctx, workflowID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	steps := make([]workflowSetupStep, 0, len(workflow.Steps))
	for _, step := range workflow.Steps {
		records, err := a.data.ListRecords(a.ctx, step.Form.Entity.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		options := make([]recordOption, 0, len(records))
		for _, record := range records {
			options = append(options, recordOption{ID: recordID(record), Label: recordLabel(record, step.Form.Entity.Fields)})
		}
		steps = append(steps, workflowSetupStep{Step: step, Records: options})
	}
	a.execute(w, "workflow-run-setup.html", map[string]interface{}{
		"Workflow": workflow,
		"Steps":    steps,
	})
}

func (a *App) startWorkflowRun(w http.ResponseWriter, r *http.Request, workflowID int64) {
	if err := r.ParseForm(); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	workflow, err := a.websites.GetWorkflow(a.ctx, workflowID)
	if err != nil {
		a.renderHTMXError(w, err)
		return
	}
	selected := r.Form["record_id"]
	if len(selected) != len(workflow.Steps) {
		a.renderHTMXError(w, fmt.Errorf("choose a record for every workflow step"))
		return
	}
	recordIDs := make([]int64, len(selected))
	for index, rawID := range selected {
		recordID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || recordID < 1 {
			a.renderHTMXError(w, fmt.Errorf("choose a valid record for every workflow step"))
			return
		}
		if _, err := a.data.GetRecord(a.ctx, workflow.Steps[index].Form.Entity.ID, recordID); err != nil {
			a.renderHTMXError(w, fmt.Errorf("record for step %d: %w", index+1, err))
			return
		}
		recordIDs[index] = recordID
	}
	firstForm := workflow.Steps[0].Form
	if err := a.browser.Open(firstForm.Website.BrowserProfileID, firstForm.Website.BrowserProfileDir, firstForm.TargetURL); err != nil {
		a.renderHTMXError(w, err)
		return
	}
	run := &workflowRun{
		ID:        a.workflowRunID.Add(1),
		Workflow:  workflow,
		RecordIDs: recordIDs,
		State:     "ready",
		Message:   "Chrome opened at the first step. Sign in or complete verification if needed, then fill the step.",
	}
	a.workflowRunMu.Lock()
	if a.workflowRuns == nil {
		a.workflowRuns = make(map[int64]*workflowRun)
	}
	a.workflowRuns[run.ID] = run
	a.workflowRunMu.Unlock()
	a.renderWorkflowRun(w, *run)
}

func (a *App) fillWorkflowStep(run *workflowRun) error {
	step := run.Workflow.Steps[run.Current]
	record, err := a.data.GetRecord(a.ctx, step.Form.Entity.ID, run.RecordIDs[run.Current])
	if err != nil {
		return err
	}
	return a.browser.Fill(step.Form.Website.BrowserProfileID, step.Form.Mappings, record)
}

func (a *App) advanceWorkflowStep(run *workflowRun) error {
	step := run.Workflow.Steps[run.Current]
	if len(step.Form.Mappings) == 0 {
		return fmt.Errorf("workflow step %d has no mapped fields", run.Current+1)
	}
	if err := a.browser.WaitVisible(step.Form.Website.BrowserProfileID, step.Form.Mappings[0].TargetSelector); err != nil {
		return err
	}
	if err := a.fillWorkflowStep(run); err != nil {
		return err
	}
	run.State = "review"
	return nil
}

func (a *App) getWorkflowRun(runID int64) (workflowRun, bool) {
	a.workflowRunMu.Lock()
	defer a.workflowRunMu.Unlock()
	run, ok := a.workflowRuns[runID]
	if !ok {
		return workflowRun{}, false
	}
	return *run, true
}

func (a *App) renderWorkflowRun(w http.ResponseWriter, run workflowRun) {
	if run.Current < len(run.Workflow.Steps) {
		run.StepNumber = run.Current + 1
		run.StepCount = len(run.Workflow.Steps)
		run.StepName = run.Workflow.Steps[run.Current].Form.Name
	}
	a.execute(w, "workflow-run.html", run)
}
