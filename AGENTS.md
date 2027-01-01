# Repository Guidelines

## Project Structure

Lightkeeper combines a Go CLI and local service with a SwiftUI menu bar and desktop app.

- `src/go/cmd/lightkeeper/` handles commands and daemon startup. Under `src/go/internal/`, use `discovery/` for listeners, `project/` for Git and developer files, `service/` for scheduling, `transport/` for socket communication, and `tui/` for the terminal dashboard.
- `src/macos/Sources/Lightkeeper/` contains the SwiftUI views, shared store, and service client. Keep tab selection, filters, and view options in `Store` so both Mac views stay synchronized.
- `packaging/` contains app metadata, the icon generator, and the service installer. Screenshots live in `docs/images/`. Keep generated artifacts in `build/`.

## Build and Run

Run commands from the repository root on macOS 14+ with Xcode and Go 1.26 with cgo enabled. Tests also use Git, Node.js, and Python 3.

- `make demo` builds the CLI and opens the simulated dashboard.
- `make build-cli` builds `build/lightkeeper`. Run `./build/lightkeeper --read-only` to inspect live ports safely.
- `make build-app` bundles the matching CLI helper. Quit any previous instance, then run `open ./build/Lightkeeper.app`.

## Coding Style and Naming

Format Go with `gofmt`. Use lowercase package names, tabs for indentation, and mixed-case identifiers. In Swift, use two-space indentation, UpperCamelCase types, and lowerCamelCase members. Name view files after their main type, such as `MenuPanel.swift`.

## Testing

- `make test` runs `go vet`, Go tests, and terminal and startup checks from `tests/integration/`. Place `TestXxx` functions in adjacent `*_test.go` files. Use `make test-race` for concurrency changes.
- `make test-app` runs XCTest. Add `testXxx` methods in `src/macos/Tests/LightkeeperTests/`.
- Use `make test-cross` for scheduling changes. It exercises a disposable listener. Use `make test-package` for packaging changes.

Add regression tests for fixes. Both clients use `src/go/internal/demo/snapshot.json`. Review intentional terminal fixture changes using the [development guide](docs/development.md).

## Commits and Pull Requests

Use short, imperative commit subjects. History includes both plain subjects and prefixes such as `feat:` and `refactor:`. In pull requests, describe the behavior change, link relevant issues, list checks run, and include screenshots or terminal captures for affected views.
