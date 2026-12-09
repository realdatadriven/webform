# User workflow: from data to website form

This guide describes the intended journey for a user starting WebForm, adding
their information, configuring an external website, and preparing a website
form submission.

> **Implementation status:** The current application supports local data
> structures and record creation. Website configuration, browser automation,
> field mapping, and website submission are planned, but are not implemented
> yet. The steps below describe the target workflow; they are not all available
> as buttons in the current application.

## 1. Open WebForm

In the finished desktop application, the user opens WebForm and sees the
application window. At startup, WebForm opens its local SQLite database or
creates one if it does not exist.

During development, the UI can be opened in an external browser with
`wails dev -browser`. This still runs the Wails Go backend; it is not a
standalone hosted website. See [Frontend and application
logic](frontend-and-app-logic.md#browser-development-mode).

**Available now:** The Wails shell starts the current data-management UI and
initializes the database.

## 2. Define the information to collect

Before creating website mappings, the user defines the information the
website form needs. For example, a `Customer` data structure might contain:

| Field | Type | Example requirement |
| --- | --- | --- |
| Full name | Text | Required |
| Email | Email | Required |
| Phone | Phone | Optional |
| Date of birth | Date | Optional |
| Active customer | Boolean | Optional |

In the current UI, the user selects **New entity**, enters the entity name,
adds field rows, chooses field types, and sets required or unique flags.
Creating the entity saves its metadata and creates its SQLite table.

**Available now:** Creating entities and fields. Available field types and
their present limitations are listed in [WebForm
functionality](functionalities.md#supported-field-types).

## 3. Add a record

The user selects the entity, chooses **New record**, fills in the generated
fields, and saves. WebForm checks required values and stores the record in
the entity's local SQLite table. The user can then see it in the record list.

**Available now:** Creating and listing records. Editing and deleting records
are not currently supported.

## 4. Register the website

In the intended website-configuration screen, the user creates an integration
with details such as:

- A recognizable website name and base URL.
- The login URL, if authentication is needed.
- A dedicated browser profile for that website.
- A short description and whether the integration is active.

The profile is intended to keep that website's cookies and login session
separate from the user's normal browser profile.

**Planned:** Website and browser-profile screens, profile creation, and
visible Chrome management.

## 5. Describe how to reach the website form

If the form has a stable direct URL, the user can configure that target URL.
Otherwise, the user defines a reusable navigation workflow made up of
website actions, for example:

1. Navigate to the site's home page.
2. Click the account or service menu.
3. Wait for the next page or target element.
4. Pause for the user if a manual action is needed.
5. Validate that the expected page has loaded.

The planned action types include navigation, click, wait, validation, human
interaction, and screenshot.

**Planned:** Workflow editor, workflow execution, and selector testing.

## 6. Configure the target form and map its fields

The user creates a form configuration for the website, associates it with the
`Customer` entity, and selects a navigation workflow or target URL. For each
website field, the user associates a source field with a target selector.

Example:

| Local source | Website target |
| --- | --- |
| `Customer.full_name` | CSS selector `#customer_name` |
| `Customer.email` | CSS selector `input[name="email"]` |
| `Customer.phone` | CSS selector `#phone` |

The target configuration is intended to support selector type, target element
type, required values, defaults, and transformations such as translating a
stored code to a website dropdown option. The user can test selectors against
the open website before running an automation.

**Planned:** Form definitions, field mappings, transformations, and selector
testing. No website mapping interface is available in the current build.

## 7. Start an execution

The user selects the website, configured form, and local record to use. The
automation starts a visible browser using the website's dedicated profile.
It then opens the target URL or runs the configured navigation workflow.

**Planned:** Execution selection, browser launch, and workflow runner.

## 8. Authenticate manually when necessary

If the website requires login, the user enters credentials directly into the
visible browser. The user also completes CAPTCHA or any other human
verification challenge themselves, then tells WebForm to continue.

WebForm is not intended to bypass CAPTCHA or other verification mechanisms.
The authentication pause should be resumable as part of the same execution.

**Planned:** Manual-interaction checkpoint and resumable execution. The
current app does not open or control Chrome.

## 9. Populate, review, and confirm

After navigation and authentication, the automation loads the selected
record, resolves its field mappings, and fills the configured website
elements. The browser remains visible so the user can inspect the completed
form.

The intended safety boundary is:

1. WebForm fills the form but does not immediately submit it.
2. The user reviews the values in the actual website.
3. The user explicitly confirms before WebForm clicks the configured submit
   control.

**Planned:** Mapping resolution, browser field entry, user review, and
explicit submission confirmation. None of these actions are available in
the current build.

## 10. Verify and review the result

After confirmation, the automation submits the form and checks the configured
success condition, such as a confirmation message or reference number. The
execution history is intended to record the website, form, source record,
status, timestamps, completed steps, and any error.

If the website times out after a submission, the application should check
whether the website accepted it before offering a retry. This avoids
accidentally submitting the same information twice.

**Planned:** Submission, success verification, execution history, and
careful handling of uncertain outcomes.

## What works today

| User task | Current status |
| --- | --- |
| Open the application and initialize the local database | Implemented |
| Create a data structure and fields | Implemented |
| Create and list records | Implemented |
| Configure a website and browser profile | Not implemented |
| Configure a navigation workflow or website form | Not implemented |
| Map local fields to website selectors | Not implemented |
| Launch Chrome, fill a form, or submit it | Not implemented |
| Verify submissions and review execution history | Not implemented |

For details on current implementation boundaries, see [WebForm
functionality](functionalities.md), [Database model and
relationships](database-model.md), and [Frontend and application
logic](frontend-and-app-logic.md).
