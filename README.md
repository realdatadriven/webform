# WebForm

WebForm is a configurable desktop application for managing structured local
data and filling mapped fields on external websites using a real browser.

The current implementation provides:

- Wails v2 desktop application foundation
- SQLite initialization and the system configuration schema
- Metadata-driven data entities and physical SQLite tables
- Generated entity and record creation/listing UI
- A lightweight HTML/HTMX/DaisyUI frontend using Go-rendered templates
- Website, browser-profile, form, and CSS field-mapping configuration
- Visible Chrome record filling with persistent profiles and manual submission

See [docs/functionalities.md](docs/functionalities.md) for a detailed
description of current features, development browser access, and functionality
that is still planned.

Track implementation progress against the original product plan in
[docs/implementation-status.md](docs/implementation-status.md).

Technical documentation:

- [User workflow: from data to website form](docs/user-workflow.md)
- [Database model and relationships](docs/database-model.md)
- [Frontend and application logic](docs/frontend-and-app-logic.md)
- [CI and release builds](docs/releases.md)

The standalone Chrome form inspector and draft-filling extension is in
[extension/](extension/README.md). It stores profile data locally and supports
JSON transfer; it does not share the desktop application's SQLite database.

## Development

Requirements:

- Go 1.26 or newer
- Node.js and npm
- Wails CLI
- Google Chrome or Chromium discoverable by chromedp (usually through `PATH`)
  for website form filling
- On Ubuntu, GTK 3 and WebKit2GTK 4.1 development packages:
  `sudo apt-get install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`

Install the Wails CLI if needed:

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Run in development mode:

```sh
wails dev
```

Build the desktop application:

```sh
wails build
```

Build the frontend:

```sh
cd frontend
npm ci
npm run build
```

Run backend tests after building the frontend, because Go embeds
`frontend/dist`:

```sh
go test ./...
```
