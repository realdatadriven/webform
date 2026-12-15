# Database model and relationships

This document describes the SQLite schema currently initialized by WebForm,
including the metadata tables, generated record tables, and the intended
relationships between them.

## Database lifecycle and location

At application startup, `database.Open("")` resolves the user's configuration
directory and opens `webform/webform.db` inside a `webform` subdirectory. The
directory is created when needed. `DB.Initialize` creates system tables using
`CREATE TABLE IF NOT EXISTS` and inserts the `initialized` app setting.

The database uses SQLite through `database/sql` and the pure-Go
`modernc.org/sqlite` driver. The connection pool is limited to one connection.
Entity metadata and its physical table are created in a single transaction.

## Model overview

The schema has three logical parts:

1. **Application and integration configuration** — settings, browser profiles,
   websites, workflows, forms, and field mappings.
2. **Data-structure metadata** — entities, field definitions, and entity
   relationship definitions.
3. **User records** — one generated SQLite table for each entity.

The diagram shows the foreign-key relationships declared by the schema.

```mermaid
erDiagram
    BROWSER_PROFILES o|--o{ WEBSITES : selected_by
    WEBSITES ||--o{ WORKFLOWS : owns
    WORKFLOWS ||--o{ WORKFLOW_STEPS : contains
    WEBSITES ||--o{ WEBSITE_FORMS : offers
    WORKFLOWS o|--o{ WEBSITE_FORMS : navigates_to
    DATA_ENTITIES o|--o{ WEBSITE_FORMS : supplies_data
    WEBSITE_FORMS ||--o{ FIELD_MAPPINGS : maps
    DATA_FIELDS ||--o{ FIELD_MAPPINGS : sources
    DATA_ENTITIES ||--o{ DATA_FIELDS : defines
    DATA_ENTITIES ||--o{ ENTITY_RELATIONS : source_entity
    DATA_ENTITIES ||--o{ ENTITY_RELATIONS : target_entity
    AUTOMATION_RUNS ||--o{ AUTOMATION_RUN_STEPS : records
    AUTOMATION_RUNS ||--o{ AUTOMATION_LOGS : records
```

`AUTOMATION_RUN_STEPS.run_id` and `AUTOMATION_LOGS.run_id` have declared
foreign keys to `AUTOMATION_RUNS`. By contrast, the website, form, entity, and
record IDs on `AUTOMATION_RUNS` do not have declared foreign-key constraints.
The website, workflow, and entity IDs on `WEBSITE_FORMS` do have declared
foreign keys and are shown in the diagram.

## System tables

| Table | Purpose and key columns |
| --- | --- |
| `app_settings` | Key/value application settings. `key` is the primary key. |
| `browser_profiles` | Named browser profile directories and an active flag. |
| `websites` | Website name, base/login URLs, optional browser profile, description, active flag. |
| `workflows` | A named ordered form flow belonging to a website. |
| `workflow_steps` | Ordered steps; form-based steps reference a configured `website_forms` row. |
| `website_forms` | Website form configuration, optional workflow/entity IDs, target URL, submit/success selectors, confirmation flag. |
| `field_mappings` | Source data-field ID mapped to a target selector and target type, with required, transformation, and default-value metadata. |
| `automation_runs` | Run status, selected website/form/entity/record identifiers, timestamps, and error text. |
| `automation_run_steps` | Ordered status entries associated by `run_id`. |
| `automation_logs` | Level/message entries associated by `run_id`. |

Website, browser-profile, form, field-mapping, workflow, and form-step rows are
created and read by the current application. Active flow record selections and
progress are currently held in application memory; automation-run tables
remain reserved for durable execution history.

## Entity and field metadata

### `data_entities`

Each user-defined data structure has one row containing:

- `id`: integer primary key.
- `name`: display name.
- `singular_name`: optional singular label.
- `table_name`: generated physical table name; unique.
- `description`, `active`, and creation/update timestamps.

The physical table name is generated from the entity name by lowercasing and
normalizing its characters, then adding `data_`. For example, `Customer` maps
to `data_customer`.

### `data_fields`

Each field definition belongs to an entity through `entity_id`. The
`UNIQUE(entity_id, name)` constraint prevents duplicate normalized field names
within one entity. Field metadata includes:

- `name` and display `label`.
- `field_type`.
- `required` and `unique_value` flags.
- Optional `default_value`.
- Display `position`.

Field types are metadata values translated to SQLite storage types when the
physical table is created:

| Metadata types | SQLite column type |
| --- | --- |
| `text`, `email`, `phone`, `lookup`, `relationship`, `json`, `upload`, `date`, `datetime` | `TEXT` |
| `boolean`, `integer` | `INTEGER` |
| `decimal`, `number` | `REAL` |

The required and unique flags become `NOT NULL` and `UNIQUE` constraints on the
generated columns. A non-empty default value is added as a SQL default.
Metadata validation does not currently validate that entered values conform
to their declared type.

An `upload` field stores a local file path as text. The path is not copied into
WebForm-managed storage; it must remain available on the computer running
WebForm when the associated website form is filled.

## Generated record tables

Every entity gets a physical SQLite table with:

- `id INTEGER PRIMARY KEY AUTOINCREMENT`.
- `created_at` and `updated_at` timestamp columns.
- One column per field, using its generated `name` and the mapped SQLite type.

Field values are stored directly in those tables rather than as one JSON
document. `CreateRecord` accepts a map of field names to values, checks that
required values are present, and inserts the record. `ListRecords` reads the
record columns and returns rows newest-first.

Currently, there are no record update/delete operations, no pagination, and no
automatically generated foreign keys between record tables.

## Relationship metadata

`entity_relations` records a source entity, target entity, relation name, and
relation type. The source and target IDs have foreign keys to
`data_entities(id)`. This is relationship metadata only: it does not create a
column on either generated record table or connect individual records.

The `relationship` field type is stored as text. Related-record selection,
referential integrity between dynamic record tables, and relationship-aware
queries are not implemented yet.

## Foreign-key enforcement

The schema contains foreign-key declarations, and initialization attempts to
enable SQLite foreign-key enforcement with `PRAGMA foreign_keys = ON`.
SQLite does not change this setting while a transaction is active; the current
initializer executes that pragma inside its schema transaction. As a result,
foreign-key enforcement should not be assumed to be active for the current
connection until this initialization detail is corrected and verified.

## Current database boundaries

- Entity and field metadata plus generated record tables are implemented.
- Website, profile, form, and mapping tables are used by the current
  configuration and record-filling workflow.
- Workflow and automation-run tables are not yet used.
- `entity_relations` stores entity-to-entity metadata, not record-to-record
  links.
- No migration or schema-upgrade framework is included.

## Portuguese visa form seed

[`scripts/seed_visto.sql`](../scripts/seed_visto.sql) seeds an entity,
website, form, browser profile, record table, and CSS field mappings for the
Portuguese visa-request form snapshot. Import it with the application binary
to apply it to WebForm's default database without opening the GUI:

```sh
webform --import scripts/seed_visto.sql
```

Alternatively, run it directly against an initialized WebForm database:

```sh
sqlite3 ~/.config/webform/webform.db < scripts/seed_visto.sql
```

The seed stores field names from the form's `name` attributes and maps them
with selectors under `#vistoForm`. Readonly controls are represented in the
entity but are not autofill mappings; session tokens, hidden configuration
values, and values from the provided example record are not seeded. The script
uses the current Linux config directory for its browser profile path, which
should be adjusted if WebForm's config directory differs.
