# WebForm functionality

This document describes the functionality available in the current WebForm
application and separates it from planned automation capabilities.

For the intended end-to-end user journey, see [User workflow: from data to
website form](user-workflow.md).

## Current functionality

### Local application and database

- The application runs as a Wails desktop application.
- On startup, WebForm opens or creates a SQLite database in the current
  user's configuration directory, under `webform/webform.db`.
- The database schema is initialized safely on startup. System tables are
  created if they do not already exist.
- SQLite is embedded through a pure-Go driver; no separate database service
  is required.

### Data structures

From the **Data structures** panel, users can create named entities and add
fields to each one. An entity is a user-defined structure such as `Customer`
or `Subscription`.

The entity form currently supports:

- Entity name and description.
- Field name and display label.
- Field type.
- Required and unique constraints.
- Multiple fields per entity.

Creating an entity stores its metadata and creates a corresponding physical
SQLite table. The table name is generated from the entity name using the
`data_` prefix; for example, `Customer` becomes `data_customer`. Each table
also has an automatically generated ID, `created_at`, and `updated_at` columns.

Field names are normalized for use as database columns. Names that normalize
to the same column name are rejected, as are reserved names such as `id` and
the timestamp columns.

### Supported field types

The entity form offers these field types:

| Type | Storage | Current form control |
| --- | --- | --- |
| Text | SQLite text | Text input |
| Email | SQLite text | Text input |
| Phone | SQLite text | Text input |
| Date | SQLite text | Date input |
| Date and time | SQLite text | Date/time input |
| Boolean | SQLite integer | Checkbox |
| Integer | SQLite integer | Text input |
| Decimal | SQLite real | Text input |
| Lookup | SQLite text | Text input |
| Upload | SQLite text (local file path) | File path text input |

Email, phone, integer, decimal, and lookup values are stored using their
corresponding database type, but the current interface does not yet provide
specialized input validation or lookup choices for them.

### Records

After selecting an entity, users can:

- Create records using a form generated from the entity's fields.
- See required fields marked in the form.
- View saved records in a table, with columns based on the entity fields.

Required values are validated before a record is saved. Unique fields are
enforced by SQLite. Records are shown newest first.

### Website configuration and record filling

The **Websites** panel can register multiple sites with a name, base URL,
optional login URL, description, and named persistent Chrome profile. Profiles
are stored under the user's WebForm configuration directory and are kept
separate from the user's normal Chrome profile. A Chrome/Chromium browser must
be installed in a location chromedp can discover (usually through `PATH`) to
use the browser-filling feature.

Each website can have forms configured with:

- A target URL and associated data structure.
- CSS selectors mapped to fields in that data structure.
- Target element types: input, select, textarea, checkbox, or file input.
- Upload fields can map to a file input; their saved local file path is set
  through Chrome's file-upload support. The path must refer to a file available
  on the computer running WebForm.
- Required mappings, fallback values, and `trim`, `uppercase`, or `lowercase`
  text transformations.
- Optional submit and success CSS selectors, saved for future execution
  support; they are not currently used to submit or verify forms.

For a configured form, the user can choose a local record and open the site in
visible Chrome using its persistent profile. The user can sign in and complete
any human verification themselves, then navigate to the target form. **Fill
open form** applies the configured mappings to the current page. Missing
elements, unsupported element types, unavailable select options, and missing
required values are reported in WebForm.

WebForm does not submit the external form. The user reviews the populated page
and submits it manually.

## Development in a browser

Wails can open its development interface in a regular browser:

```sh
wails dev -browser
```

The Wails development server is normally available at
`http://localhost:34115`. In a remote development environment, forward port
`34115` to access it from your local browser. Browser mode is for development;
it does not turn the application into a separately deployable web service.
The host still needs the native development dependencies required by Wails.

## Not implemented yet

The following planned features are not available yet:

- Reusable navigation workflows and workflow steps.
- A separate selector-test/element-inspection tool.
- Automatic submission, submission verification, and execution history.
- Resumable automation checkpoints and batch execution.
- Editing or deleting entities, fields, or records.
- Entity relationship management and related-record selectors.
- Import/export, batch operations, or a standalone web deployment.

Website/form configurations currently support creation and use; editing and
deleting those configurations are not yet available.
