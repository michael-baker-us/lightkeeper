[Lightkeeper](../README.md)

# Build and test Lightkeeper

Build from the repository root on macOS 14 or later with Xcode and Go 1.26 with cgo enabled. Tests also use Node.js, Git and Python 3. The first build downloads the pinned Go dependencies.

| Command | Result |
| --- | --- |
| `make build-cli` | Build `build/lightkeeper` |
| `make demo` | Build the CLI and open the simulated dashboard |
| `make build-app` | Build the CLI and `build/Lightkeeper.app` with its matching helper |
| `make test` | Run Go vet, Go tests, terminal checks and startup checks |
| `make test-race` | Run Go tests with the race detector |
| `make test-app` | Run the Swift tests |
| `make test-cross` | Exercise scheduling across clients with a disposable listener |
| `make notices` | Refresh third-party notices from the Go build dependencies |
| `make check-notices` | Check that the committed notices match the current dependencies |
| `make package` | Create `build/Lightkeeper.zip` |
| `make test-package` | Build and test the extracted archive |

After rebuilding, quit the previous Mac client from **… → Quit Lightkeeper** before reopening `build/Lightkeeper.app`. Use `make build-app` to include the matching command-line helper.

Run Make targets from the repository root. For direct tool use, run `go -C src/go test ./...` and `swift test --package-path src/macos`.

The cross-client test takes about 65 seconds. Its private service can signal only the two-port child started by the test. The ordinary Swift suite skips the socket case without a test service. The cross-client suite exercises it automatically. The build applies an ad hoc signature to the assembled app for local use. Packaging writes `build/Lightkeeper.zip`. `make test-package` verifies the extracted app signature and checks installation in a temporary home with a stub for launchctl. Build and test targets do not install a LaunchAgent, publish, or sign for distribution.

## Repository map

| Path | Contents |
|---|---|
| `src/go/cmd/lightkeeper/` | Command dispatch, live client operations and daemon startup |
| `src/go/internal/model/`, `src/go/internal/demo/` | Shared Go types, time rules and the demo snapshot used by both languages |
| `src/go/internal/discovery/`, `src/go/internal/project/` | Darwin process inspection, TCP listeners and Git metadata |
| `src/go/internal/service/`, `src/go/internal/transport/` | Scheduling, persistence, Unix socket and wire protocol |
| `src/go/internal/tui/` | Terminal state, input, styling, table and inspector |
| `src/macos/` | Swift package with app entry point, shared store, service client, views and XCTest suite |
| `packaging/` | App metadata, icon generator and per-user service installer |
| `src/go/integration/` | Go test harness for disposable listeners and cross-client scheduling |
| `tests/integration/` | PTY and archive checks used by the harness and Make targets |
| `scripts/`, `docs/` | Performance measurement and implementation status |
| `build/` | Generated binaries, app bundle, release archive and local evidence |

Go unit tests and their `testdata/` directories live beside the code they exercise. Edit `src/go/internal/demo/snapshot.json` to update the shared demo, previews and fixture tests. Run `UPDATE=1 go -C src/go test -count=1 -run 'TestScreens|TestGroupedProcessScreen|TestDashboardWidths' ./internal/tui` to refresh terminal captures after intentional layout changes.

## Licenses and releases

Lightkeeper uses the [MIT license](../LICENSE). The app bundle and ZIP include the license and [third-party notices](../THIRD_PARTY_NOTICES.md). Keep both files with copies of the standalone CLI.

After changing Go dependencies, run `make notices` on macOS and review the diff. The generator groups identical license texts from the Go toolchain and modules used by the CLI. It also includes a local copy of the [Unicode license](https://www.unicode.org/license.txt). Review any additional notices for new assets, nested dependencies, or Swift packages separately. Run `make test-package` before distributing a build.
