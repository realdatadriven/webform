# Implementation status against the initial plan

Last reviewed: 2026-12-10

This tracker compares the current WebForm implementation with the initial
product plan supplied in the conversation. It is a status summary, not a
replacement for the detailed [functionality guide](functionalities.md) or
[user workflow](user-workflow.md).

## Status key

- `[x] Done`: implemented and available.
- `[~] Partial`: some of the planned behavior is available; remaining scope is
  called out.
- `[ ] Pending`: not implemented.

## Current summary

WebForm has a working Wails desktop application that starts fullscreen, local
SQLite data management with editable entities, fields, and records, editable
website/form/mapping configuration, paginated tables, CSS field mappings, and
visible Chrome autofill from a selected local record. Users authenticate,
navigate through saved ordered form flows, review each filled step, and confirm
each configured submit from WebForm.

The initial plan's full end-to-end automation MVP is **not complete**.
Arbitrary navigation actions, durable run progress, result verification, and
execution history are not implemented.

## Status by functional area

| Area | Status | Current implementation |
| --- | --- | --- |
| Desktop foundation | `[x] Done` | Fullscreen Wails v2 application, Go backend, HTML/HTMX/DaisyUI UI, and SQLite startup initialization. |
| Dynamic data management | `[~] Partial` | Metadata-defined entities and physical tables; entity/field/record create, edit, and delete interfaces. Record and field tables have configurable row limits and pagination. Relationship configuration/use and full type validation remain absent. |
| Website configuration | `[~] Partial` | Websites, persistent browser profiles, forms, field mappings, and ordered form-based flows can be configured. Mapping lists are paginated; saved flows cannot yet be edited or deleted. |
| Browser integration | `[~] Partial` | Visible Chrome opens with an app-owned profile, fills mapped controls, and advances through configured forms after confirmed submits. Arbitrary navigation before/between forms remains manual. |
| Mapping and preparation | `[~] Partial` | Direct source fields, required mappings, defaults, and trim/uppercase/lowercase transformations. Advanced mapping rules and selector inspection are absent. |
| Execution management | `[~] Partial` | Each flow run selects a record per form step and holds progress in memory. Runs are not durable or resumable after app shutdown. |
| Submission tracking | `[~] Partial` | WebForm clicks each configured submit selector only after user confirmation. It does not verify final outcomes or save execution history. |
| Usability and extensibility | `[~] Partial` | Basic UI and error reporting are available. Diagnostics, batch execution, configuration import/export, and visual element picking are absent. |

## Roadmap phases

### Phase 1 - Application foundation: done

- [x] Wails desktop shell and Go application lifecycle.
- [x] Start the Wails application in fullscreen mode.
- [x] SQLite open/create and repeatable system-schema initialization.
- [x] HTML templates, HTMX interactions, and DaisyUI styling without a
  JavaScript application framework.
- [x] Backend tests, frontend build, Wails build, and CI/release build setup.
- [~] Initial database setup inserts an initialization setting; a separate
  user-facing seed-data experience is not implemented.

### Phase 2 - Dynamic data management: partial

- [x] Define entities and fields in metadata.
- [x] Generate a physical SQLite table when an entity is created.
- [x] Generate record-entry controls from field metadata.
- [x] Create, edit, list, and delete records.
- [x] Edit entity details and add, edit, or remove fields while preserving
  retained record data.
- [x] Paginate records and fields with selectable row limits.
- [x] Enforce required and unique field constraints.
- [~] Field types exist, but specialized validation is incomplete; lookup
  fields currently behave like text fields.
- [ ] Configure and use one-to-many, many-to-one, and lookup relationships.
- [ ] Select related records in generated forms.

### Phase 3 - Chrome integration: partial

- [x] Launch visible Chrome with an application-owned persistent profile.
- [x] Open a configured starting URL.
- [x] Fill mapped input, select, textarea, and checkbox elements.
- [x] Report missing selectors, incompatible element types, unavailable select
  values, and missing required mapping values.
- [~] The user signs in and completes human verification manually. Navigation
  after opening the initial URL is also manual.
- [x] Run an ordered sequence of configured forms, waiting for the next form's
  first mapped element after a confirmed submit.
- [ ] Run configurable navigation actions such as navigate, click, wait,
  validate, and pause for user interaction.
- [ ] Persist workflow execution progress and resume interrupted runs.
- [ ] Capture screenshots and provide a selector/element inspection tool.

### Phase 4 - Website configuration: partial

- [x] Create website definitions with base/login URLs and descriptions.
- [x] Create or reuse named persistent browser profiles.
- [x] Create forms associated with a website and data entity.
- [x] Configure target URLs and CSS field mappings.
- [x] Configure target control type, required mapping, default value, and basic
  text transformations.
- [x] Edit and delete website and form configurations from the UI.
- [x] Edit and remove form field mappings; mapping lists have selectable row
  limits and pagination.
- [x] Configure saved form flows with ordered form steps.
- [ ] Configure/test selectors against the currently open page.
- [ ] Add static/conditional/concatenated mappings, date formatting,
  dropdown-value translations, and configurable validation rules.
- [ ] Provide a visual element picker.

### Phase 5 - Automation engine: partial

- [x] Select a configured form and local record.
- [x] Retrieve the selected record, resolve mappings, apply supported defaults
  and transformations, and fill the current page.
- [x] Select a record per flow step and hold flow progress in memory.
- [x] Leave the browser visible for user review and click a configured submit
  selector only after per-step confirmation.
- [ ] Persist execution status, selected records, timestamps, and step errors.
- [ ] Verify configured success conditions and submission references.
- [ ] Resume after app shutdown and safely handle uncertain submissions.
- [ ] Support batch execution with individual confirmations.

### Phase 6 - Usability and extensibility: partial

- [x] Provide basic configuration forms, data tables, and visible error
  feedback.
- [ ] Add execution diagnostics and screenshots.
- [ ] Add configuration export/import.
- [ ] Add batch operations and further responsive/accessibility polish.
- [ ] Validate an architecture or interface for future mobile/remote execution.

## MVP acceptance criteria

| Plan criterion | Status | Notes |
| --- | --- | --- |
| Create a website configuration | `[x] Done` | Website configuration supports editing and deletion. |
| Define a data structure and generate its table/interface | `[~] Partial` | Entity, field, and record CRUD is available; relationships are not. Records and fields use paginated tables. |
| Create a local record | `[x] Done` | Records can be edited and deleted; required and unique constraints are enforced. |
| Configure a website form and CSS selectors | `[x] Done` | Forms and mappings support editing and deletion; mapping lists are paginated. |
| Map local fields to website fields | `[x] Done` | Direct fields, required checks, defaults, and basic text transforms are supported. |
| Start an execution and open the configured profile | `[~] Partial` | The record is selected and Chrome can be opened; there is no persisted execution lifecycle. |
| Authenticate and complete CAPTCHA manually | `[x] Done` | User performs these actions directly in Chrome. |
| Navigate automatically to the target form | `[ ] Pending` | Only the configured starting URL opens; further navigation is manual. |
| Retrieve the selected record and populate the form | `[x] Done` | Supported controls are filled in the current page. |
| Review and confirm submission | `[~] Partial` | Review is supported; the user submits manually, without an app-level confirmation step. |
| Submit, verify, and record the result | `[ ] Pending` | No automatic submission, outcome verification, or execution history. |
| Add another integration through configuration only | `[~] Partial` | Direct-URL forms can be configured without website-specific Go code; workflow-dependent sites and advanced mappings are not covered. |

## Suggested next implementation sequence

1. Implement reusable workflow definitions and safe browser actions, including
   explicit human-interaction pauses.
2. Add a persisted execution lifecycle and user confirmation boundary.
3. Implement outcome verification and execution history, with duplicate-
   submission safeguards.
4. Expand data relationships and mapping capabilities, then add diagnostics,
   import/export, and visual selector tooling.

For current operational details and limitations, see
[WebForm functionality](functionalities.md), [Database model and
relationships](database-model.md), and [Frontend and application
logic](frontend-and-app-logic.md).
