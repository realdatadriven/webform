package websites

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"webform/internal/data"
	"webform/internal/database"
)

type Service struct {
	db          *database.DB
	profileRoot string
}

func NewService(db *database.DB, profileRoot string) *Service {
	return &Service{db: db, profileRoot: profileRoot}
}

func (s *Service) ListWebsites(ctx context.Context) ([]Website, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT w.id, w.name, COALESCE(w.base_url, ''), COALESCE(w.login_url, ''),
		       w.browser_profile_id, p.name, p.profile_directory,
		       COALESCE(w.description, ''), w.active
		FROM websites w
		JOIN browser_profiles p ON p.id = w.browser_profile_id
		WHERE w.active = 1
		ORDER BY w.name`)
	if err != nil {
		return nil, fmt.Errorf("list websites: %w", err)
	}
	defer rows.Close()

	result := make([]Website, 0)
	for rows.Next() {
		var website Website
		if err := rows.Scan(&website.ID, &website.Name, &website.BaseURL, &website.LoginURL,
			&website.BrowserProfileID, &website.BrowserProfileName, &website.BrowserProfileDir,
			&website.Description, &website.Active); err != nil {
			return nil, fmt.Errorf("scan website: %w", err)
		}
		result = append(result, website)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate websites: %w", err)
	}
	return result, nil
}

func (s *Service) GetWebsite(ctx context.Context, websiteID int64) (Website, error) {
	var website Website
	err := s.db.SQL.QueryRowContext(ctx, `
		SELECT w.id, w.name, COALESCE(w.base_url, ''), COALESCE(w.login_url, ''),
		       w.browser_profile_id, p.name, p.profile_directory,
		       COALESCE(w.description, ''), w.active
		FROM websites w
		JOIN browser_profiles p ON p.id = w.browser_profile_id
		WHERE w.id = ?`, websiteID).Scan(
		&website.ID, &website.Name, &website.BaseURL, &website.LoginURL,
		&website.BrowserProfileID, &website.BrowserProfileName, &website.BrowserProfileDir,
		&website.Description, &website.Active)
	if err != nil {
		return Website{}, fmt.Errorf("get website: %w", err)
	}
	return website, nil
}

func (s *Service) CreateWebsite(ctx context.Context, website Website, profileName string) (Website, error) {
	website.Name = strings.TrimSpace(website.Name)
	website.BaseURL = strings.TrimSpace(website.BaseURL)
	website.LoginURL = strings.TrimSpace(website.LoginURL)
	website.Description = strings.TrimSpace(website.Description)
	profileName = strings.TrimSpace(profileName)

	if website.Name == "" {
		return Website{}, fmt.Errorf("website name is required")
	}
	if err := validateURL(website.BaseURL, true); err != nil {
		return Website{}, fmt.Errorf("base URL: %w", err)
	}
	if err := validateURL(website.LoginURL, false); err != nil {
		return Website{}, fmt.Errorf("login URL: %w", err)
	}
	if profileName == "" {
		profileName = website.Name
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return Website{}, fmt.Errorf("begin create website: %w", err)
	}
	defer tx.Rollback()

	profileID, err := s.resolveProfile(ctx, tx, profileName)
	if err != nil {
		return Website{}, err
	}
	result, err := tx.ExecContext(ctx, `
		INSERT INTO websites(name, base_url, login_url, browser_profile_id, description, active)
		VALUES (?, ?, ?, ?, ?, 1)`,
		website.Name, website.BaseURL, website.LoginURL, profileID, website.Description)
	if err != nil {
		return Website{}, fmt.Errorf("create website: %w", err)
	}
	websiteID, err := result.LastInsertId()
	if err != nil {
		return Website{}, fmt.Errorf("get website id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Website{}, fmt.Errorf("commit website: %w", err)
	}
	return s.GetWebsite(ctx, websiteID)
}

func (s *Service) resolveProfile(ctx context.Context, tx *sql.Tx, profileName string) (int64, error) {
	var profileID int64
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM browser_profiles
		WHERE name = ? COLLATE NOCASE AND active = 1
		ORDER BY id LIMIT 1`, profileName).Scan(&profileID)
	if err != nil && err != sql.ErrNoRows {
		return 0, fmt.Errorf("find browser profile: %w", err)
	}
	if err == sql.ErrNoRows {
		result, err := tx.ExecContext(ctx, `
			INSERT INTO browser_profiles(name, profile_directory)
			VALUES (?, '')`, profileName)
		if err != nil {
			return 0, fmt.Errorf("create browser profile: %w", err)
		}
		profileID, err = result.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("get browser profile id: %w", err)
		}
		directory := filepath.Join(s.profileRoot, fmt.Sprintf("profile-%d", profileID))
		if _, err := tx.ExecContext(ctx, `
			UPDATE browser_profiles SET profile_directory = ? WHERE id = ?`,
			directory, profileID); err != nil {
			return 0, fmt.Errorf("set browser profile directory: %w", err)
		}
	}
	return profileID, nil
}

func (s *Service) UpdateWebsite(ctx context.Context, website Website, profileName string) (Website, error) {
	website.Name = strings.TrimSpace(website.Name)
	website.BaseURL = strings.TrimSpace(website.BaseURL)
	website.LoginURL = strings.TrimSpace(website.LoginURL)
	website.Description = strings.TrimSpace(website.Description)
	profileName = strings.TrimSpace(profileName)
	if website.ID < 1 || website.Name == "" {
		return Website{}, fmt.Errorf("website id and name are required")
	}
	if err := validateURL(website.BaseURL, true); err != nil {
		return Website{}, fmt.Errorf("base URL: %w", err)
	}
	if err := validateURL(website.LoginURL, false); err != nil {
		return Website{}, fmt.Errorf("login URL: %w", err)
	}
	if profileName == "" {
		profileName = website.Name
	}
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return Website{}, fmt.Errorf("begin update website: %w", err)
	}
	defer tx.Rollback()
	profileID, err := s.resolveProfile(ctx, tx, profileName)
	if err != nil {
		return Website{}, err
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE websites
		SET name = ?, base_url = ?, login_url = ?, browser_profile_id = ?,
		    description = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		website.Name, website.BaseURL, website.LoginURL, profileID, website.Description, website.ID)
	if err != nil {
		return Website{}, fmt.Errorf("update website: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Website{}, fmt.Errorf("check updated website: %w", err)
	}
	if affected == 0 {
		return Website{}, fmt.Errorf("website not found")
	}
	if err := tx.Commit(); err != nil {
		return Website{}, fmt.Errorf("commit website update: %w", err)
	}
	return s.GetWebsite(ctx, website.ID)
}

func (s *Service) DeleteWebsite(ctx context.Context, websiteID int64) error {
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete website: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM workflows WHERE website_id = ?`, websiteID); err != nil {
		return fmt.Errorf("delete website workflows: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM field_mappings
		WHERE website_form_id IN (SELECT id FROM website_forms WHERE website_id = ?)`,
		websiteID); err != nil {
		return fmt.Errorf("delete website form mappings: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM website_forms WHERE website_id = ?`, websiteID); err != nil {
		return fmt.Errorf("delete website forms: %w", err)
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM websites WHERE id = ?`, websiteID)
	if err != nil {
		return fmt.Errorf("delete website: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted website: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("website not found")
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit website deletion: %w", err)
	}
	return nil
}

func (s *Service) ListForms(ctx context.Context, websiteID int64) ([]Form, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT id, website_id, name, COALESCE(target_url, ''),
		       COALESCE(submit_selector, ''), COALESCE(success_selector, ''),
		       confirmation_required, active
		FROM website_forms
		WHERE website_id = ? AND active = 1
		ORDER BY name`, websiteID)
	if err != nil {
		return nil, fmt.Errorf("list website forms: %w", err)
	}
	defer rows.Close()

	result := make([]Form, 0)
	for rows.Next() {
		var form Form
		if err := rows.Scan(&form.ID, &form.WebsiteID, &form.Name, &form.TargetURL,
			&form.SubmitSelector, &form.SuccessSelector, &form.ConfirmationRequired,
			&form.Active); err != nil {
			return nil, fmt.Errorf("scan website form: %w", err)
		}
		result = append(result, form)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate website forms: %w", err)
	}
	return result, nil
}

func (s *Service) GetForm(ctx context.Context, formID int64) (Form, error) {
	var form Form
	var entityID int64
	err := s.db.SQL.QueryRowContext(ctx, `
		SELECT id, website_id, entity_id, name, COALESCE(target_url, ''),
		       COALESCE(submit_selector, ''), COALESCE(success_selector, ''),
		       confirmation_required, active
		FROM website_forms
		WHERE id = ?`, formID).Scan(
		&form.ID, &form.WebsiteID, &entityID, &form.Name, &form.TargetURL,
		&form.SubmitSelector, &form.SuccessSelector, &form.ConfirmationRequired,
		&form.Active)
	if err != nil {
		return Form{}, fmt.Errorf("get website form: %w", err)
	}
	form.Website, err = s.GetWebsite(ctx, form.WebsiteID)
	if err != nil {
		return Form{}, err
	}
	form.Entity, err = data.NewService(s.db).GetEntity(ctx, entityID)
	if err != nil {
		return Form{}, err
	}
	form.Mappings, err = s.listMappings(ctx, formID)
	if err != nil {
		return Form{}, err
	}
	return form, nil
}

func (s *Service) ListWorkflows(ctx context.Context, websiteID int64) ([]Workflow, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT id, website_id, name, COALESCE(description, '')
		FROM workflows WHERE website_id = ? ORDER BY name`, websiteID)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	defer rows.Close()
	workflows := make([]Workflow, 0)
	for rows.Next() {
		var workflow Workflow
		if err := rows.Scan(&workflow.ID, &workflow.WebsiteID, &workflow.Name, &workflow.Description); err != nil {
			return nil, fmt.Errorf("scan workflow: %w", err)
		}
		workflows = append(workflows, workflow)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workflows: %w", err)
	}
	for index := range workflows {
		steps, err := s.listWorkflowSteps(ctx, workflows[index].ID)
		if err != nil {
			return nil, err
		}
		workflows[index].Steps = steps
	}
	return workflows, nil
}

func (s *Service) GetWorkflow(ctx context.Context, workflowID int64) (Workflow, error) {
	var workflow Workflow
	err := s.db.SQL.QueryRowContext(ctx, `
		SELECT id, website_id, name, COALESCE(description, '')
		FROM workflows WHERE id = ?`, workflowID).Scan(
		&workflow.ID, &workflow.WebsiteID, &workflow.Name, &workflow.Description)
	if err != nil {
		return Workflow{}, fmt.Errorf("get workflow: %w", err)
	}
	workflow.Steps, err = s.listWorkflowSteps(ctx, workflowID)
	if err != nil {
		return Workflow{}, err
	}
	return workflow, nil
}

func (s *Service) CreateWorkflow(ctx context.Context, workflow Workflow, formIDs []int64) (Workflow, error) {
	workflow.Name = strings.TrimSpace(workflow.Name)
	workflow.Description = strings.TrimSpace(workflow.Description)
	if workflow.WebsiteID < 1 || workflow.Name == "" {
		return Workflow{}, fmt.Errorf("website and workflow name are required")
	}
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return Workflow{}, fmt.Errorf("begin create workflow: %w", err)
	}
	defer tx.Rollback()
	if err := validateWorkflowForms(ctx, tx, workflow.WebsiteID, formIDs); err != nil {
		return Workflow{}, err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO workflows(website_id, name, description) VALUES (?, ?, ?)`,
		workflow.WebsiteID, workflow.Name, workflow.Description)
	if err != nil {
		return Workflow{}, fmt.Errorf("create workflow: %w", err)
	}
	workflow.ID, err = result.LastInsertId()
	if err != nil {
		return Workflow{}, fmt.Errorf("get workflow id: %w", err)
	}
	for index, formID := range formIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO workflow_steps(workflow_id, position, form_id, action_type)
			VALUES (?, ?, ?, 'form')`, workflow.ID, index+1, formID); err != nil {
			return Workflow{}, fmt.Errorf("create workflow step: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Workflow{}, fmt.Errorf("commit workflow: %w", err)
	}
	return s.GetWorkflow(ctx, workflow.ID)
}

func (s *Service) UpdateWorkflow(ctx context.Context, workflow Workflow, formIDs []int64) (Workflow, error) {
	workflow.Name = strings.TrimSpace(workflow.Name)
	workflow.Description = strings.TrimSpace(workflow.Description)
	if workflow.ID < 1 || workflow.Name == "" {
		return Workflow{}, fmt.Errorf("workflow id and name are required")
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return Workflow{}, fmt.Errorf("begin update workflow: %w", err)
	}
	defer tx.Rollback()

	if err := tx.QueryRowContext(ctx, `SELECT website_id FROM workflows WHERE id = ?`, workflow.ID).
		Scan(&workflow.WebsiteID); err != nil {
		return Workflow{}, fmt.Errorf("get workflow for update: %w", err)
	}
	if err := validateWorkflowForms(ctx, tx, workflow.WebsiteID, formIDs); err != nil {
		return Workflow{}, err
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE workflows SET name = ?, description = ? WHERE id = ?`,
		workflow.Name, workflow.Description, workflow.ID); err != nil {
		return Workflow{}, fmt.Errorf("update workflow: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM workflow_steps WHERE workflow_id = ?`, workflow.ID); err != nil {
		return Workflow{}, fmt.Errorf("replace workflow steps: %w", err)
	}
	for index, formID := range formIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO workflow_steps(workflow_id, position, form_id, action_type)
			VALUES (?, ?, ?, 'form')`, workflow.ID, index+1, formID); err != nil {
			return Workflow{}, fmt.Errorf("update workflow step: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Workflow{}, fmt.Errorf("commit workflow update: %w", err)
	}
	return s.GetWorkflow(ctx, workflow.ID)
}

func validateWorkflowForms(ctx context.Context, tx *sql.Tx, websiteID int64, formIDs []int64) error {
	if len(formIDs) < 2 {
		return fmt.Errorf("a workflow needs at least two form steps")
	}
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM websites WHERE id = ? AND active = 1`, websiteID).
		Scan(&exists); err != nil {
		return fmt.Errorf("check workflow website: %w", err)
	}
	if exists == 0 {
		return fmt.Errorf("website not found")
	}
	for _, formID := range formIDs {
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM website_forms
			WHERE id = ? AND website_id = ? AND active = 1 AND target_url != '' AND submit_selector != ''`,
			formID, websiteID).Scan(&exists); err != nil {
			return fmt.Errorf("check workflow form: %w", err)
		}
		if exists == 0 {
			return fmt.Errorf("each workflow step needs an active form for this website with a target URL and submit selector")
		}
	}
	return nil
}

func (s *Service) listWorkflowSteps(ctx context.Context, workflowID int64) ([]WorkflowStep, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT id, position, form_id FROM workflow_steps
		WHERE workflow_id = ? AND action_type = 'form' AND form_id IS NOT NULL
		ORDER BY position, id`, workflowID)
	if err != nil {
		return nil, fmt.Errorf("list workflow steps: %w", err)
	}
	defer rows.Close()
	steps := make([]WorkflowStep, 0)
	formIDs := make([]int64, 0)
	for rows.Next() {
		var step WorkflowStep
		var formID int64
		if err := rows.Scan(&step.ID, &step.Position, &formID); err != nil {
			return nil, fmt.Errorf("scan workflow step: %w", err)
		}
		steps = append(steps, step)
		formIDs = append(formIDs, formID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workflow steps: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close workflow step rows: %w", err)
	}
	for index, formID := range formIDs {
		steps[index].Form, err = s.GetForm(ctx, formID)
		if err != nil {
			return nil, err
		}
	}
	return steps, nil
}

func (s *Service) CreateForm(ctx context.Context, form Form, mappings []FieldMapping) (Form, error) {
	form.Name = strings.TrimSpace(form.Name)
	form.TargetURL = strings.TrimSpace(form.TargetURL)
	form.SubmitSelector = strings.TrimSpace(form.SubmitSelector)
	form.SuccessSelector = strings.TrimSpace(form.SuccessSelector)
	if form.Name == "" {
		return Form{}, fmt.Errorf("form name is required")
	}
	if form.Entity.ID < 1 {
		return Form{}, fmt.Errorf("data entity is required")
	}
	if err := validateURL(form.TargetURL, false); err != nil {
		return Form{}, fmt.Errorf("target URL: %w", err)
	}

	validMappings, err := normalizeMappings(mappings)
	if err != nil {
		return Form{}, err
	}
	if len(validMappings) == 0 {
		return Form{}, fmt.Errorf("at least one field mapping is required")
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return Form{}, fmt.Errorf("begin create form: %w", err)
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM websites WHERE id = ? AND active = 1`,
		form.WebsiteID).Scan(&exists)
	if err != nil {
		return Form{}, fmt.Errorf("check website: %w", err)
	}
	if exists == 0 {
		return Form{}, fmt.Errorf("website not found")
	}
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM data_entities WHERE id = ? AND active = 1`,
		form.Entity.ID).Scan(&exists)
	if err != nil {
		return Form{}, fmt.Errorf("check data entity: %w", err)
	}
	if exists == 0 {
		return Form{}, fmt.Errorf("data entity not found")
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO website_forms
			(website_id, entity_id, name, target_url, submit_selector,
			 success_selector, confirmation_required, active)
		VALUES (?, ?, ?, ?, ?, ?, 1, 1)`,
		form.WebsiteID, form.Entity.ID, form.Name, form.TargetURL,
		form.SubmitSelector, form.SuccessSelector)
	if err != nil {
		return Form{}, fmt.Errorf("create website form: %w", err)
	}
	formID, err := result.LastInsertId()
	if err != nil {
		return Form{}, fmt.Errorf("get website form id: %w", err)
	}

	for _, mapping := range validMappings {
		err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM data_fields
			WHERE id = ? AND entity_id = ?`,
			mapping.SourceFieldID, form.Entity.ID).Scan(&exists)
		if err != nil {
			return Form{}, fmt.Errorf("check source field: %w", err)
		}
		if exists == 0 {
			return Form{}, fmt.Errorf("source field %d does not belong to the selected entity", mapping.SourceFieldID)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO field_mappings
				(website_form_id, source_field_id, target_selector, selector_type,
				 target_type, required, transformation, default_value)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			formID, mapping.SourceFieldID, mapping.TargetSelector, mapping.SelectorType,
			mapping.TargetType, boolToInt(mapping.Required), strings.TrimSpace(mapping.Transformation),
			strings.TrimSpace(mapping.DefaultValue)); err != nil {
			return Form{}, fmt.Errorf("create field mapping: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Form{}, fmt.Errorf("commit website form: %w", err)
	}
	return s.GetForm(ctx, formID)
}

func (s *Service) UpdateForm(ctx context.Context, form Form, mappings []FieldMapping) (Form, error) {
	form.Name = strings.TrimSpace(form.Name)
	form.TargetURL = strings.TrimSpace(form.TargetURL)
	form.SubmitSelector = strings.TrimSpace(form.SubmitSelector)
	form.SuccessSelector = strings.TrimSpace(form.SuccessSelector)
	if form.ID < 1 || form.Name == "" {
		return Form{}, fmt.Errorf("form id and name are required")
	}
	if form.Entity.ID < 1 {
		return Form{}, fmt.Errorf("data entity is required")
	}
	if err := validateURL(form.TargetURL, false); err != nil {
		return Form{}, fmt.Errorf("target URL: %w", err)
	}
	validMappings, err := normalizeMappings(mappings)
	if err != nil {
		return Form{}, err
	}
	if len(validMappings) == 0 {
		return Form{}, fmt.Errorf("at least one field mapping is required")
	}
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return Form{}, fmt.Errorf("begin update form: %w", err)
	}
	defer tx.Rollback()
	var exists int
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM website_forms
		WHERE id = ? AND website_id = ?`, form.ID, form.WebsiteID).Scan(&exists)
	if err != nil {
		return Form{}, fmt.Errorf("check website form: %w", err)
	}
	if exists == 0 {
		return Form{}, fmt.Errorf("website form not found")
	}
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM data_entities WHERE id = ? AND active = 1`,
		form.Entity.ID).Scan(&exists)
	if err != nil {
		return Form{}, fmt.Errorf("check data entity: %w", err)
	}
	if exists == 0 {
		return Form{}, fmt.Errorf("data entity not found")
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE website_forms
		SET entity_id = ?, name = ?, target_url = ?, submit_selector = ?,
		    success_selector = ?, active = 1
		WHERE id = ?`,
		form.Entity.ID, form.Name, form.TargetURL, form.SubmitSelector,
		form.SuccessSelector, form.ID); err != nil {
		return Form{}, fmt.Errorf("update website form: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM field_mappings WHERE website_form_id = ?`, form.ID); err != nil {
		return Form{}, fmt.Errorf("replace field mappings: %w", err)
	}
	if err := insertMappings(ctx, tx, form.ID, form.Entity.ID, validMappings); err != nil {
		return Form{}, err
	}
	if err := tx.Commit(); err != nil {
		return Form{}, fmt.Errorf("commit website form update: %w", err)
	}
	return s.GetForm(ctx, form.ID)
}

func (s *Service) DeleteForm(ctx context.Context, formID int64) error {
	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete website form: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM workflows
		WHERE id IN (SELECT workflow_id FROM workflow_steps WHERE form_id = ?)`, formID); err != nil {
		return fmt.Errorf("delete workflows using website form: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM field_mappings WHERE website_form_id = ?`, formID); err != nil {
		return fmt.Errorf("delete website form mappings: %w", err)
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM website_forms WHERE id = ?`, formID)
	if err != nil {
		return fmt.Errorf("delete website form: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted website form: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("website form not found")
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit website form deletion: %w", err)
	}
	return nil
}

func normalizeMappings(mappings []FieldMapping) ([]FieldMapping, error) {
	validMappings := make([]FieldMapping, 0, len(mappings))
	for _, mapping := range mappings {
		mapping.TargetSelector = strings.TrimSpace(mapping.TargetSelector)
		if mapping.TargetSelector == "" {
			continue
		}
		if mapping.SelectorType == "" {
			mapping.SelectorType = "css"
		}
		if mapping.SelectorType != "css" {
			return nil, fmt.Errorf("unsupported selector type %q", mapping.SelectorType)
		}
		if mapping.TargetType == "" {
			mapping.TargetType = "input"
		}
		switch mapping.TargetType {
		case "input", "select", "textarea", "checkbox", "file":
		default:
			return nil, fmt.Errorf("unsupported target type %q", mapping.TargetType)
		}
		validMappings = append(validMappings, mapping)
	}
	return validMappings, nil
}

func insertMappings(ctx context.Context, tx *sql.Tx, formID, entityID int64, mappings []FieldMapping) error {
	for _, mapping := range mappings {
		var exists int
		err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM data_fields
			WHERE id = ? AND entity_id = ?`, mapping.SourceFieldID, entityID).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check source field: %w", err)
		}
		if exists == 0 {
			return fmt.Errorf("source field %d does not belong to the selected entity", mapping.SourceFieldID)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO field_mappings
				(website_form_id, source_field_id, target_selector, selector_type,
				 target_type, required, transformation, default_value)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			formID, mapping.SourceFieldID, mapping.TargetSelector, mapping.SelectorType,
			mapping.TargetType, boolToInt(mapping.Required), strings.TrimSpace(mapping.Transformation),
			strings.TrimSpace(mapping.DefaultValue)); err != nil {
			return fmt.Errorf("save field mapping: %w", err)
		}
	}
	return nil
}

func (s *Service) ListMappingsPage(ctx context.Context, formID int64, page, limit int) ([]FieldMapping, int, error) {
	if page < 1 || limit < 1 {
		return nil, 0, fmt.Errorf("page and limit must be positive")
	}
	var total int
	if err := s.db.SQL.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM field_mappings WHERE website_form_id = ?`, formID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count field mappings: %w", err)
	}
	if total == 0 || page > (total-1)/limit+1 {
		return []FieldMapping{}, total, nil
	}
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT m.id, m.source_field_id, f.name, f.label, f.field_type,
		       m.target_selector, m.selector_type, m.target_type, m.required,
		       COALESCE(m.transformation, ''), COALESCE(m.default_value, '')
		FROM field_mappings m
		JOIN data_fields f ON f.id = m.source_field_id
		WHERE m.website_form_id = ?
		ORDER BY f.position, f.id
		LIMIT ? OFFSET ?`, formID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, fmt.Errorf("list field mappings page: %w", err)
	}
	defer rows.Close()
	mappings := make([]FieldMapping, 0)
	for rows.Next() {
		var mapping FieldMapping
		if err := rows.Scan(&mapping.ID, &mapping.SourceFieldID, &mapping.SourceFieldName,
			&mapping.SourceFieldLabel, &mapping.SourceFieldType, &mapping.TargetSelector,
			&mapping.SelectorType, &mapping.TargetType, &mapping.Required,
			&mapping.Transformation, &mapping.DefaultValue); err != nil {
			return nil, 0, fmt.Errorf("scan field mapping page: %w", err)
		}
		mappings = append(mappings, mapping)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate field mappings page: %w", err)
	}
	return mappings, total, nil
}

func (s *Service) listMappings(ctx context.Context, formID int64) ([]FieldMapping, error) {
	rows, err := s.db.SQL.QueryContext(ctx, `
		SELECT m.id, m.source_field_id, f.name, f.label, f.field_type,
		       m.target_selector, m.selector_type, m.target_type, m.required,
		       COALESCE(m.transformation, ''), COALESCE(m.default_value, '')
		FROM field_mappings m
		JOIN data_fields f ON f.id = m.source_field_id
		WHERE m.website_form_id = ?
		ORDER BY f.position, f.id`, formID)
	if err != nil {
		return nil, fmt.Errorf("list field mappings: %w", err)
	}
	defer rows.Close()

	mappings := make([]FieldMapping, 0)
	for rows.Next() {
		var mapping FieldMapping
		if err := rows.Scan(&mapping.ID, &mapping.SourceFieldID, &mapping.SourceFieldName,
			&mapping.SourceFieldLabel, &mapping.SourceFieldType, &mapping.TargetSelector,
			&mapping.SelectorType, &mapping.TargetType, &mapping.Required,
			&mapping.Transformation, &mapping.DefaultValue); err != nil {
			return nil, fmt.Errorf("scan field mapping: %w", err)
		}
		mappings = append(mappings, mapping)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate field mappings: %w", err)
	}
	return mappings, nil
}

func validateURL(raw string, required bool) error {
	if raw == "" {
		if required {
			return fmt.Errorf("is required")
		}
		return nil
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("must be an absolute http or https URL")
	}
	return nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
