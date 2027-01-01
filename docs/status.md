# Lightkeeper implementation status

The local builds are `build/Lightkeeper.app`, `build/lightkeeper` and `build/Lightkeeper.zip`. See the [README](../README.md) for the current commands. The renamed clients share the original socket and saved settings. The app and menu bar use a lighthouse mark, with light and dark previews under `build/evidence/lightkeeper/`.

## December 31, 2026 · Lightkeeper interface review

Lightkeeper starts on Projects. The menu bar and desktop window share the active tab and the open or closed state of View. Each tab retains its search, filter, sort and grouping across both Mac views for the session. The terminal starts on Ports, cycles to Projects and Files with Tab, and keeps its own view settings.

The badge beside **View** names the current grouping. A filled filter icon indicates a search, a status filter, or a visibility change such as showing protected ports. Hover over **View** for the current settings. The terminal shows the selected filter and group in brackets.

| Workflow | Menu and desktop | Terminal dashboard |
| --- | --- | --- |
| Search and filter | Search field and filter counts | `/` and `F` |
| Sort and reverse | Sort by and the direction arrow | `s` and `S` |
| Group and fold | Group by, heading and double chevron | `g`, Return and `G` |
| Reveal protected ports or hidden projects | Shield or eye | `h` |
| Inspect a project’s listener | Select a port in project details | Return selects the first visible port |
| Manage file shortcuts | Add files or Remove from list | `lightkeeper files add PATH` or `lightkeeper files remove PATH` |

### Checks

- Reviewed light and dark renders of all three tabs, including narrow windows, grouped rows, empty results and offline states. Simulated clicks on the desktop and on the popover content hosted in a test window verified the shared group toggle.
- Ran the Swift suite with a local test service, the Go suite, the race detector, terminal interaction and startup checks. Tested the three terminal views at 46×10, 60×20, 80×24 and 100×30.
- Verified the Swift lease, terminal curfew, CLI release and scheduled stop on a disposable two-port process.
- Verified the local app signature and launched the app from the extracted archive. The installation test uses a launchctl stub. The build is ad hoc signed for local use.

A local run of `python3 scripts/measure.py` with 11 ports measured about 76 MiB resident memory for the Mac app after 22 seconds, 21 MiB for the terminal after 12 seconds and 15–16 MiB for the service with a client connected. Median list latency was 4.78 ms with the service and 30.83 ms with direct discovery. These are short samples from one Mac.

For manual sign-off, check the popover from the real menu bar, open a sample file in the preferred editor, and verify VoiceOver navigation. The automated checks do not cover those workflows.

## Portside build history

The paths, commands and checksums below describe earlier builds under the original name.

Local macOS build, December 30, 2026. Mac15,13, macOS 26.7.3 arm64, Xcode 26.6, Swift 6.3.3, Go 1.26.12 and Node 22.13.1. The local archive SHA-256 is `59fb035c607015544c8cd2848aba1a78841b8807f945528da65efdfafa586e93`.

Run `build/portside --demo` directly. Go was absent from PATH, so the build used a checksum-verified temporary toolchain. In this workspace, while it exists, use `export PATH=/tmp/portside.nm0BVc/go/bin:$PATH` to rebuild. See [README](../README.md) for the live workflow.

### Checks passed

- Expanding View adds a single 26 pt row in the menu and desktop. The sizing test checks the row and the menu height change. All 13 Swift tests and the isolated package check passed. See `build/evidence/slim/` for light and dark previews.

- Thirteen Swift tests passed with the live socket subscription enabled. All three 18 pt template images have distinct renderings. Light and dark SwiftUI previews are in `build/evidence/mark/menu-bar-light.png` and `build/evidence/mark/menu-bar-dark.png`. The package and archive checks passed.

- All 12 Swift tests passed. Pixel measurements across 14 light and dark captures confirmed aligned 88 pt status badges on group headers, children and standalone ports. The previous menu offset was 17 pt. See `build/evidence/pills/alignment.txt`.

- The menu separates list filters, View controls and port actions. The four-port preview is 268 pt tall. See `build/evidence/flow/` for light and dark examples. Twelve Swift tests and the isolated package check passed. A native test window verified ⌘F, Escape, grouping, protected rows, opening and canceling a draft, and selecting the same listener in the desktop with Inspect port. Direct interaction with the menu bar status item remains unverified.

- Twelve Swift tests passed with a live read-only subscription. The sizing test checks 26 pt click targets, badge size and the width of the filter and sort controls. The four-port preview now measures 300 pt tall. Light and dark renders are in `build/evidence/scale/`. A native test window verified the 30-minute preset, Cancel, View Options and opening the desktop. No schedule was applied.

- Eleven Swift tests passed with the socket subscription enabled, including independent sort field and direction changes. In a native test window the menu switched from Port descending to Memory descending across 11 live ports. The desktop reversed the order and retained selection. Light and dark captures under `build/evidence/sort/` include the compact toolbar.

- Ten Swift tests passed with a read-only service subscription, including light and dark badge contrast and the two-minute countdown boundary. All five badge text and fill pairs exceed 4.5:1 in both appearances. See `build/evidence/colors/` for 36 renders. A live native test window showed Pocket Lab in green and ten protected listeners in amber. The countdown check used demo data.

- The four-port menu preview measures 320 pt tall, down from 421 pt. Light and dark captures in `build/evidence/compact/` cover the menu, offline state, long process names, expanded schedules, the 940 × 530 desktop and smaller windows. All eight Swift tests passed with the live read-only subscription enabled. A native test window showed 11 live ports, hid 10 protected ports and let us cancel a Lease draft without changing the schedule.

- The Mac app starts with protected ports hidden. A live test window hosting the menu and desktop showed one port by default, revealed ten protected ports and returned to one after hiding them. The desktop kept its selected port and shared visibility with the menu. All eight Swift tests passed with the socket test enabled. See light and dark examples under `build/evidence/visibility/`.
- Eight Swift tests passed with `PORTSIDE_TEST_SOCKET=1 PORTSIDE_CAPTURE="$PWD/build/evidence/menu" make test-app` against the running service. The test window hosted the same menu panel with live data. Verified grouping, descending memory sort, No limit, Protected, combined search and disclosure of both ControlCenter ports. The release app reconnected. Direct status item interaction remains unverified. Light and dark captures are in `build/evidence/menu/`.
- `./build/portside --hide-protected` started live from the checkout with the default service directory, switched to read-only and back, and exited cleanly. The service retired after 15 idle seconds. Automated checks cover concurrent starts, passive discovery, menu subscriptions, startup failure and lease enforcement with all clients closed.
- Press **h** or start with `--hide-protected` to filter listeners before grouping. A live read-only check at 80 and 140 columns showed one visible development port and restored protected rows with **h**. Seven Swift tests passed with a test service in the build directory. Filtered desktop and menu captures are in `build/evidence/filter/`.
- The CLI supports `--read-only` and **m** to toggle live controls. Tests cover offline startup, blocked actions, reconnecting with edits disabled and switching modes against a private service.
- iTerm2 3.7.11 scrollback check in isolated windows. Three same-size resize signals and a width change left four dashboard copies on the prior build and zero after the fix. The grouped demo with search, sorting, expansion, rapid resizing and repeated refreshes also left zero copies. Live read-only discovery preserved the shell markers before and after exit. The PTY regression check in `make test` covers in-place updates, real resizes and terminal restoration.
- Run `build/portside --demo=stack --group --full-process`, expand Snowshift and toggle **p**. [Grouped terminal capture](../src/go/internal/tui/testdata/grouped-full-80x24.txt). Tests cover long Unicode names at widths 46–120 and ensure sorting, grouping and refresh preserve selection.
- CLI grouping with `build/portside --demo=stack --group` covers ten ports on three processes. Tests exercise grouping by worktree, fallback by process, sorting, filtering, port selection, protected listeners and stale confirmations. A live check with two temporary Python processes in separate subdirectories of one Git worktree matched all ten ports in `ls --json` to one row in `ls --group`.
- `gofmt -l src/go`, `make test test-race` and `go -C src/go test ./...`. Includes ten kit cases, DST, restart, simulated wake, storage and identity failures, live Git changes, dual-port SIGTERM and reuse by another child. Real stop tests use a separate identity gate.
- `python3 tests/integration/check_terminal.py` covered PTY and piped output, edits, resize, interrupts, echo, cursor and screen restoration. `go -C src/go test -count=1 -run TestResponsive -v ./internal/tui` took 57.4 ms for 60 key, sort and render cycles with a blocked adapter and 200 rows. See [100×30](../src/go/internal/tui/testdata/100x30.txt), [80×24](../src/go/internal/tui/testdata/80x24.txt) and [60×20](../src/go/internal/tui/testdata/60x20.txt).
- `make test-cross` passed in 66.98 s. Swift set a lease, the live TUI replaced it, the CLI released it and scheduled one minute. With clients closed, the private service terminated only the test child.
- `make test-package` and `unzip -t build/Portside.zip` passed. The package test uses a temporary HOME and stub launchctl. No user agent was registered.
- With a private temporary `PORTSIDE_HOME`, ran `build/portside daemon` and `PORTSIDE_TEST_SOCKET=1 PORTSIDE_CAPTURE="$PWD/build/evidence/names" make test-app` after creating the capture directory. Six Swift tests passed. The light and dark captures of the menu, desktop and narrow window are in `build/evidence/names/`. The grouped views show full process names. The temporary service was stopped.

## Measurements before the repository reorganization

`python3 scripts/measure.py` used five owners on seven distinct ports. Median elapsed time across 16 CLI invocations including startup was 30.74 ms for direct discovery and 4.94 ms cached. The service ended the 31-second idle sample at 11.84 MiB RSS. With a true-color 100×30 TUI for 12 seconds, service and TUI ended at 13.58 and 19.44 MiB RSS, using 0.02 and 0.08 CPU seconds respectively.

Over 22 seconds after native launch, the app ended at 72.03 MiB and the service at 12.84 MiB. Each used 0.01 CPU seconds during the sample. These are short process samples and exclude child CPU. Scan intervals of 2 seconds visible, 20 seconds badge-only and 30 seconds idle are configured values. Actual subprocess counts and both native windows open together were not profiled.

## Next check

Use a disposable macOS login to run the real LaunchAgent enable, logout, login and uninstall cycle. Exercise menu and desktop controls with VoiceOver and a long list while checking the deadline from the CLI. The Swift integration test used the socket client and rendered views separately. Physical sleep, those manual UI interactions and distribution signing remain unverified. Eligibility is intentionally narrow. A small check-to-SIGTERM race remains on Darwin.
