# User workflow: from data to website form

This guide describes the intended journey for a user starting WebForm, adding
their information, configuring an external website, and preparing a website
form submission.

> **Implementation status:** Local data management, website/form configuration,
> CSS field mappings, and filling a visible Chrome page from a selected local
> record are implemented. WebForm does not submit the external form. Reusable
> workflows, automatic submission, and execution history remain planned.

## 1. Open WebForm

In the finished desktop application, the user opens WebForm and sees the
application window. At startup, WebForm opens its local SQLite database or
creates one if it does not exist.

During development, the UI can be opened in an external browser with
`wails dev -browser`. This still runs the Wails Go backend; it is not a
standalone hosted website. See [Frontend and application
logic](frontend-and-app-logic.md#browser-development-mode).

**Available now:** The Wails shell starts the data-management and Websites UI
and initializes the database.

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
| Identity document | Upload | Optional; enter a local file path |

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

In the **Websites** panel, the user creates an integration with:

- A recognizable website name and base URL.
- The login URL, if authentication is needed.
- A dedicated browser profile for that website.
- An optional short description.

The profile is intended to keep that website's cookies and login session
separate from the user's normal browser profile.

**Available now:** Create website configurations and named persistent browser
profiles. Chrome uses a profile directory dedicated to WebForm; it does not
use the user's regular Chrome profile. New websites are active by default;
there is not yet a UI to edit or deactivate them.

## 5. Describe how to reach the website form

If the form has a stable direct URL, the user can configure that target URL.
Reusable navigation workflows are planned for sites where the user must move
through multiple pages. Such a workflow could include:

1. Navigate to the site's home page.
2. Click the account or service menu.
3. Wait for the next page or target element.
4. Pause for the user if a manual action is needed.
5. Validate that the expected page has loaded.

The planned action types include navigation, click, wait, validation, human
interaction, and screenshot.

**Available now:** Set a direct target URL, or open the base/login URL and
navigate manually in Chrome. Reusable navigation workflows are planned.

## 6. Configure the target form and map its fields

The user creates a form configuration for the website, associates it with the
`Customer` entity, and optionally enters a target URL. For each website field,
the user associates a source field with a target selector.

Example:

| Local source | Website target |
| --- | --- |
| `Customer.full_name` | CSS selector `#customer_name` |
| `Customer.email` | CSS selector `input[name="email"]` |
| `Customer.phone` | CSS selector `#phone` |

The form configuration supports CSS selectors, target element types, required
mapping values, defaults, and basic trim/uppercase/lowercase transformations.
While filling the page, WebForm reports missing or mismatched selectors.

**Available now:** Form definitions and field mappings. Visual selector
inspection and dropdown value translation tables are planned.

## 7. Start an execution

The user selects the website, configured form, and local record to use. The
user opens visible Chrome using the website's dedicated profile. Chrome opens
the target URL when configured, otherwise the login or base URL.

**Available now:** Select a saved record and open the website in visible Chrome
with its configured persistent profile. The user can sign in and complete
human verification directly in Chrome.

## 8. Authenticate manually when necessary

If the website requires login, the user enters credentials directly into the
visible browser and completes CAPTCHA or any other human verification
challenge themselves. The user then navigates to the configured target form.

WebForm is not intended to bypass CAPTCHA or other verification mechanisms.

## 9. Populate, review, and confirm

After navigation and authentication, WebForm retrieves the selected record,
resolves its field mappings, and fills the configured website elements. The
browser remains visible so the user can inspect the completed form.

The current safety boundary is:

1. WebForm fills only the configured fields in the current Chrome page.
2. The user reviews the values in the actual website.
3. The user submits the website form manually.

**Available now:** Record selection, mapping resolution, browser field entry,
and user review. WebForm does not click the site's submit control.

## 10. Verify and review the result

When submission automation is implemented, it can submit after user
confirmation and check a configured success condition, such as a confirmation
message or reference number. Execution history is also planned to record the
website, form, source record, status, timestamps, completed steps, and errors.

If the website times out after a submission, the application should check
whether the website accepted it before offering a retry. This avoids
accidentally submitting the same information twice.

**Available now:** The user submits the external form manually.

**Planned:** Automatic submission, success verification, and execution
history. There is currently no automation run log.

## What works today

| User task | Current status |
| --- | --- |
| Open the application and initialize the local database | Implemented |
| Create a data structure and fields | Implemented |
| Create and list records | Implemented |
| Configure a website and persistent browser profile | Implemented |
| Configure a website form and map local fields to CSS selectors | Implemented |
| Select a local record and fill the current Chrome form | Implemented |
| Sign in/complete human verification manually | Supported |
| Submit the external form automatically | Not implemented; user submits manually |
| Reusable workflows, verify submissions, and execution history | Not implemented |

For details on current implementation boundaries, see [WebForm
functionality](functionalities.md), [Database model and
relationships](database-model.md), and [Frontend and application
logic](frontend-and-app-logic.md).
