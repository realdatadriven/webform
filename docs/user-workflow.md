# User workflow: from data to website form

This guide describes the intended journey for a user starting WebForm, adding
their information, configuring an external website, and preparing a website
form submission.

> **Implementation status:** Local data management, website/form configuration,
> CSS field mappings, saved ordered flows of configured forms, per-step record
> selection, and user-confirmed step submission in visible Chrome are
> implemented. Generic navigation actions, submission verification, and
> execution history remain planned.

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

## 5. Configure a saved flow

Configure each website form with a target URL, field mappings, and a submit
button CSS selector. In the website detail, create a flow and add at least two
configured forms in the order they should run. Each step uses that form's
existing mappings and data structure. The forms must belong to the same
website, have target URLs, and have submit selectors.

**Available now:** Save ordered form-based flows. Arbitrary navigation actions
such as clicking site menus before the first form are not yet supported.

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

## 7. Select records and start the flow

Choose a saved flow. Before Chrome opens, select a local record for every
step; each record must match that step form's data structure. WebForm opens
the first form's target URL in visible Chrome using the website's dedicated
profile.

**Available now:** Select separate records per step and open the first form in
the configured persistent profile.

## 8. Authenticate manually when necessary

If the website requires login, the user enters credentials directly into the
visible browser and completes CAPTCHA or any other human verification
challenge themselves. The user then navigates to the configured target form.

WebForm is not intended to bypass CAPTCHA or other verification mechanisms.

## 9. Fill and confirm each step

After any sign-in or human verification, ask WebForm to fill the current step.
Review the visible page, then confirm submission in WebForm. WebForm clicks
that form's configured submit selector. For the next step, it waits for the
next form's first mapped element, fills it with the record selected for that
step, and pauses for review and confirmation again. If the expected next form
does not appear, retrying only waits and fills; it does not click the prior
submit control again.

**Available now:** Visible, per-step review and explicit confirmation before
each configured submit. The final result still needs to be checked on the
website.

## 10. Check the final result

After the final confirmed submit, WebForm reports that the submit control was
clicked. Check the visible page for the site's confirmation or reference
number. Configured success selectors are not yet checked, and flow progress is
not persisted as execution history; closing the app discards the active run.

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
| Save ordered flows of configured forms | Implemented |
| Select a separate record for every step | Implemented |
| Review and confirm each step's configured submit | Implemented |
| Verify final submission and save execution history | Not implemented |

For details on current implementation boundaries, see [WebForm
functionality](functionalities.md), [Database model and
relationships](database-model.md), and [Frontend and application
logic](frontend-and-app-logic.md).
