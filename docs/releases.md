# CI and release builds

WebForm uses GitHub Actions for continuous integration and tagged releases.
The release targets are the major desktop operating systems supported by the
Wails application:

| Platform | Architecture | Release file |
| --- | --- | --- |
| Linux | x86-64 (`amd64`) | `WebForm-linux-amd64.tar.gz` |
| Windows | x86-64 (`amd64`) | `WebForm-windows-amd64.zip` |
| macOS | Universal (Intel and Apple Silicon) | `WebForm-macos-universal.zip` |

The Linux archive contains the `webform` executable and the project license.
The Windows archive contains `webform.exe` and the license. The macOS archive
contains the `webform.app` bundle.

These are unsigned build artifacts: the workflow does not sign or notarize
the Windows or macOS application. Operating-system security prompts may appear
when users first run them. The Windows application also requires the WebView2
runtime.

## Continuous integration

The `CI` workflow runs on pull requests and pushes to `main`. It installs the
Ubuntu GTK/WebKit build dependencies, tests the Go packages, builds the
frontend from the committed npm lockfile, and builds the Linux desktop app.

## Publishing a release

1. Make sure the changes to release are merged into `main`.
2. Create and push a version tag, for example:

   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```

3. The `Release` workflow tests the tagged commit, builds all three platform
   artifacts on native GitHub-hosted runners, and creates a GitHub Release
   with generated release notes and SHA-256 checksums.

The workflow runs only for tags beginning with `v`. A failed validation or
platform build prevents publication.

## Build prerequisites

- Go version from `go.mod` and Node.js 22.
- Ubuntu latest release runner: GTK 3 and WebKit2GTK 4.1 development
  libraries. The project config enables Wails' `webkit2_41` tag by default.
- Windows release runner: MinGW-w64 GCC for CGO.
- macOS release runner: Xcode command-line tools, including `lipo` for the
  universal binary.

These are build-time prerequisites on the CI runners. Users installing the
Linux build also need compatible GTK/WebKit runtime libraries on their system.

## Workflow files

- [CI workflow](../.github/workflows/ci.yml)
- [Release workflow](../.github/workflows/release.yml)
