package websites

import "webform/internal/data"

type Website struct {
	ID                 int64
	Name               string
	BaseURL            string
	LoginURL           string
	BrowserProfileID   int64
	BrowserProfileName string
	BrowserProfileDir  string
	Description        string
	Active             bool
}

type Form struct {
	ID                   int64
	WebsiteID            int64
	Name                 string
	TargetURL            string
	SubmitSelector       string
	SuccessSelector      string
	ConfirmationRequired bool
	Active               bool
	Website              Website
	Entity               data.Entity
	Mappings             []FieldMapping
}

type FieldMapping struct {
	ID               int64
	SourceFieldID    int64
	SourceFieldName  string
	SourceFieldLabel string
	SourceFieldType  string
	TargetSelector   string
	SelectorType     string
	TargetType       string
	Required         bool
	Transformation   string
	DefaultValue     string
}

type Workflow struct {
	ID          int64
	WebsiteID   int64
	Name        string
	Description string
	Steps       []WorkflowStep
}

type WorkflowStep struct {
	ID       int64
	Position int
	Form     Form
}
