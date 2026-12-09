# Frontend and application logic

This document explains how the current Wails frontend communicates with the
Go application and how data operations flow through the backend.

## Application structure

```text
main.go
  └── Wails shell and embedded frontend assets
      └── app.go (App lifecycle, services, and bound Go methods)
          ├── web.go and website_http.go (HTMX routes and templates)
          ├── internal/database (SQLite open and schema initialization)
          ├── internal/data (entity and record operations)
          ├── internal/websites (sites, profiles, forms, and mappings)
          └── internal/browser (visible Chrome sessions and field filling)

frontend/
  ├── index.html
  ├── src/htmx.js (HTMX entry point and error response handling)
  ├── src/style.css (Tailwind CSS and DaisyUI)
  └── templates/ (Go-rendered HTML fragments)
  └── vite.config.js (Vite/Tailwind build integration)
```

## Startup and shutdown

1. `main.go` creates the `App` object and starts Wails.
2. Wails serves the embedded `frontend/dist` assets and binds the `App` methods
   for frontend calls.
3. The startup callback stores the Wails context.
4. `database.Open("")` opens or creates the user-local SQLite database and
   initializes its system schema.
5. The app initializes the data, website-configuration, and browser services.
6. During `wails dev`, a loopback-only Go handler serves HTMX requests; Vite
   proxies those routes to it.
7. On shutdown, Chrome sessions and the database connection are closed.

Database initialization errors currently stop startup with a panic. The
application logic is in Go, while Wails supplies the desktop shell and
frontend/backend bridge.

## Frontend

The interface uses server-rendered HTML fragments, HTMX, Tailwind CSS, and
DaisyUI. Go's `html/template` renders the entity, website, form, mapping, and
record views. HTMX loads and swaps those fragments without a frontend
framework or client-side application state.

The **Websites** panel supports website and profile configuration, form
definitions, CSS field mappings, record selection, opening a persistent Chrome
profile, and filling the current page. HTMX posts actions to the Go handler.
The bundled `htmx.org` package is used; runtime behavior does not depend on a
CDN.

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

The HTMX interface sends requests to Go HTTP handlers and receives rendered
HTML fragments. Wails also binds the following data methods for frontend
interop, though the current HTMX screens use the HTTP handlers:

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

`App` owns the lifecycle context, open database, and data, website, and browser
services. `web.go` and `website_http.go` route HTMX requests and render
templates.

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

### `websites` package

This package validates and persists websites, named browser profiles, website
forms, and source-field-to-CSS-selector mappings. It checks that mappings
belong to the form's selected data structure.

### `browser` package

The browser manager launches visible Chrome with an application-owned
persistent profile directory. It fills configured input, select, textarea,
and checkbox elements and reports selector/type/value errors. It never clicks
the site's submit control. Authentication and verification remain manual.

## Typical data flow

### Creating a data structure

1. The user fills out the entity form and adds field rows.
2. HTMX posts the form to the Go handler.
3. The handler calls the Go data service, which validates the entity and
   field definitions.
4. A transaction writes `data_entities` and `data_fields` metadata and creates
   the physical `data_<entity>` table.
5. The frontend reloads and displays the entity list.

### Creating and viewing a record

1. The user selects an entity; HTMX requests the workspace and the Go handler
   loads the entity and records through the data service.
2. The user enters values in controls generated from the entity's fields.
3. HTMX posts the record form; the Go handler calls `CreateRecord` with the
   entity ID and field-value map.
4. The data service checks required values and inserts into the entity's
   physical table.
5. The handler reloads the record table through the data service.

### Configuring a website and filling a record

1. The user registers a site with its base/login URLs and a named profile.
2. The user configures a form, associates a data structure, and enters CSS
   selectors for the website elements.
3. The user opens the site in Chrome and signs in or navigates manually.
4. The user selects a saved record and chooses **Fill open form**.
5. The Go handler loads the selected record. The browser service resolves
   mappings, applies configured defaults and basic text transformations, then
   dispatches input and change events on the mapped elements.
6. The user reviews and submits the site form manually.

## Browser development mode

Wails can open the development UI in an external browser with
`wails dev -browser`. Its development server is normally available at
`http://localhost:34115`. Vite proxies HTMX routes to a Go handler bound only
to `127.0.0.1:34116`; that second port does not need to be forwarded. The Go
backend remains part of the Wails development process.

This is a development convenience, not a standalone HTTP application. The
Go backend and Wails development process still need to run, and the native
dependencies required to build the Wails host still apply.

## Current limitations and extension points

- Reusable navigation workflows, visual selector testing, submit/result
  verification, and execution history are not implemented.
- Entities and records can be created and listed, but not edited or deleted.
- Record lists are unpaginated and have no search or sorting controls.
- Website and form configurations can be created and used but not edited or
  deleted yet.
- Field metadata is available to the backend for future generated forms and
  mappings, while validation and input controls remain basic.
