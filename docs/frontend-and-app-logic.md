# Frontend and application logic

This document explains how the current Wails frontend communicates with the
Go application and how data operations flow through the backend.

## Application structure

```text
main.go
  └── Wails app, embedded frontend assets, bound Go application methods
      └── app.go (App)
          ├── internal/database (SQLite open and schema initialization)
          └── internal/data (entity and record operations)

frontend/
  ├── index.html
  ├── src/main.js (screens and user interactions)
  ├── src/style.css (Tailwind CSS and DaisyUI)
  └── vite.config.js (Vite/Tailwind build integration)
```

## Startup and shutdown

1. `main.go` creates the `App` object and starts Wails.
2. Wails serves the embedded `frontend/dist` assets and binds the `App` methods
   for frontend calls.
3. The startup callback stores the Wails context.
4. `database.Open("")` opens or creates the user-local SQLite database and
   initializes its system schema.
5. The app creates a `data.Service` backed by that database.
6. On shutdown, the app closes the database connection.

Database initialization errors currently stop startup with a panic. The
application logic is in Go, while Wails supplies the desktop shell and
frontend/backend bridge.

## Frontend

The frontend is a small vanilla JavaScript application. It does not currently
use HTMX or a JavaScript UI framework.

`frontend/src/main.js` builds the interface in the `#app` element and manages
the current screen:

- **Data structures** lists active entities and their field counts.
- **Create data structure** collects an entity name, description, and field
  definitions. Users can add field rows and set required/unique flags.
- **Entity records** displays a selected entity's records and opens a
  generated record form.

The frontend keeps the entity list and selected entity in JavaScript state.
After creating an entity, it reloads the list. After creating a record, it
refreshes the selected entity's record table. Dynamic display values are
escaped before being inserted into HTML.

### Styling and build

- Vite serves/builds the frontend.
- Tailwind CSS provides utility styles.
- DaisyUI provides component styles.
- `wails.json` invokes npm to install dependencies and build the frontend.
- Wails embeds the resulting `frontend/dist` directory for the desktop app.

The generated files under `frontend/wailsjs` provide frontend bindings to Go
methods and are maintained by Wails tooling; they should not be edited by
hand.

## Frontend-to-Go calls

The frontend calls bound methods through `window.go.main.App`. The current
application API is:

| Method | Purpose |
| --- | --- |
| `ListEntities()` | Return active entities and their fields. |
| `CreateEntity(entity, fields)` | Store entity/field metadata and create the physical SQLite table. |
| `ListFields(entityID)` | Return ordered field metadata for an entity. |
| `CreateRecord(entityID, values)` | Validate required values and insert a record. |
| `ListRecords(entityID)` | Return all records for an entity, newest first. |

Each bound method checks that the application service is initialized and
returns an error when it is not. Wails serializes results and errors across
the bridge. IDs are represented as integer values; record fields are passed
as a map keyed by normalized field names.

## Backend responsibilities

### `App` (`app.go`)

`App` owns the lifecycle context, open database, and data service. It exposes
the service operations to the frontend, but does not contain entity/record
SQL logic itself.

### `database` package

`database.Open` chooses the user configuration directory when no explicit
database path is provided, creates the application directory, opens SQLite,
sets the connection pool limit, and initializes schema. `DB.Initialize`
creates system tables and the initial setting.

### `data` package

`data.Service` implements the current data operations:

- Loads active entity metadata and associated fields.
- Normalizes entity and field identifiers for generated SQL table/column
  names.
- Creates an entity and its physical table in one transaction.
- Maps metadata field types to SQLite column types.
- Validates required fields when creating a record.
- Builds record queries using quoted generated identifiers and bound values.

## Typical data flow

### Creating a data structure

1. The user fills out the entity form and adds field rows.
2. The frontend calls `CreateEntity`.
3. The Go data service validates the entity and field definitions.
4. A transaction writes `data_entities` and `data_fields` metadata and creates
   the physical `data_<entity>` table.
5. The frontend reloads and displays the entity list.

### Creating and viewing a record

1. The user selects an entity; the frontend calls `ListRecords`.
2. The user enters values in controls generated from the entity's fields.
3. The frontend calls `CreateRecord` with the entity ID and field-value map.
4. The data service checks required values and inserts into the entity's
   physical table.
5. The frontend calls `ListRecords` again and displays the returned rows.

## Browser development mode

Wails can open the development UI in an external browser with
`wails dev -browser`. Its development server is normally available at
`http://localhost:34115`; the Wails bridge is part of that development
environment. In remote workspaces, the port must be forwarded.

This is a development convenience, not a standalone HTTP application. The
Go backend and Wails development process still need to run, and the native
dependencies required to build the Wails host still apply.

## Current limitations and extension points

- There are no frontend screens or backend services for websites, browser
  profiles, workflows, mappings, or automation.
- Entities and records can be created and listed, but not edited or deleted.
- Record lists are unpaginated and have no search or sorting controls.
- The frontend uses Wails bindings directly; there is no separate REST API.
- Field metadata is available to the backend for future generated forms and
  mappings, while validation and input controls remain basic.
- Browser automation should be added behind a separate service rather than
  mixing Chrome control into the frontend or data service.
