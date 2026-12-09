# WebForm functionality

This document describes the functionality available in the current WebForm
application. It distinguishes working features from the planned website
automation capabilities so that the current state is clear.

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

The database schema includes tables intended for future integrations, but
there is not yet a user interface or working backend for:

- Website and browser-profile configuration.
- Navigation workflows and workflow steps.
- Website form definitions and field mappings.
- Chrome launch and browser automation.
- Authentication checkpoints or human verification workflows.
- Populating external forms, user submission confirmation, or success checks.
- Automation history and execution logs.
- Editing or deleting entities, fields, or records.
- Entity relationship management and related-record selectors.
- Import/export, batch operations, or a standalone web deployment.

These features remain part of the project plan and should not be assumed to
work in the current application.
