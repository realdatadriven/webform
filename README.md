# WebForm

WebForm is a configurable desktop application for managing structured local data and, over time, automating web form submissions using a real browser.

The current implementation provides:

- Wails v2 desktop application foundation
- SQLite initialization and the system configuration schema
- Metadata-driven data entities and physical SQLite tables
- Automatically generated entity and record management UI
- A lightweight vanilla frontend using HTML and DaisyUI

See [docs/functionalities.md](docs/functionalities.md) for a detailed
description of current features, development browser access, and functionality
that is still planned.

Technical documentation:

- [User workflow: from data to website form](docs/user-workflow.md)
- [Database model and relationships](docs/database-model.md)
- [Frontend and application logic](docs/frontend-and-app-logic.md)
- [CI and release builds](docs/releases.md)

## Development

Requirements:

- Go 1.23 or newer
- Node.js and npm
- Wails CLI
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
