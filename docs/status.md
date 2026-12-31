# Portside implementation status

Local macOS build, December 30, 2026. Mac15,13, macOS 26.7.3 arm64, Xcode 26.6, Swift 6.3.3, Go 1.26.12 and Node 22.13.1. The checkout began with no commits. Work is uncommitted. The local archive SHA-256 is `160025696c18d7667a19d7772711bdc89cb08ff3746a757aacca5a83b328c6f4`.

Run `build/portside --demo` directly. Go was absent from PATH, so the build used a checksum-verified temporary toolchain. In this workspace, while it exists, use `export PATH=/tmp/portside.nm0BVc/go/bin:$PATH` to rebuild. See [README](../README.md) for the live workflow.

## Checks passed

- `gofmt -l src/go`, `make test test-race` and `go -C src/go test ./...`. Includes ten kit cases, DST, restart, simulated wake, storage and identity failures, live Git changes, dual-port SIGTERM and reuse by another child. Real stop tests use a separate identity gate.
- `python3 tests/integration/check_terminal.py` covered PTY and piped output, edits, resize, interrupts, echo, cursor and screen restoration. `go -C src/go test -count=1 -run TestResponsive -v ./internal/tui` took 35.5 ms for 60 key, sort and render cycles with a blocked adapter and 200 rows. See [100×30](../src/go/internal/tui/testdata/100x30.txt), [80×24](../src/go/internal/tui/testdata/80x24.txt) and [60×20](../src/go/internal/tui/testdata/60x20.txt).
- `make test-cross` passed in 78.33 s with a fresh Swift build. Swift set a lease, the live TUI replaced it, the CLI released it and scheduled one minute. With clients closed, the private service terminated only the test child.
- `make -B test-package` and `unzip -t build/Portside.zip` passed. The package test uses a temporary HOME and stub launchctl. No user agent was registered.
- With a private temporary `PORTSIDE_HOME`, ran `build/portside daemon` and `PORTSIDE_TEST_SOCKET=1 PORTSIDE_CAPTURE="$PORTSIDE_HOME/screens" make test-app` after creating the capture directory. Four Swift tests passed. All four menu and desktop captures matched the pre-reorganization PNGs in `build/evidence/` byte for byte. The temporary service was stopped.

## Measurements before the repository reorganization

`python3 scripts/measure.py` used five owners on seven distinct ports. Median elapsed time across 16 CLI invocations including startup was 30.74 ms for direct discovery and 4.94 ms cached. The service ended the 31-second idle sample at 11.84 MiB RSS. With a true-color 100×30 TUI for 12 seconds, service and TUI ended at 13.58 and 19.44 MiB RSS, using 0.02 and 0.08 CPU seconds respectively.

Over 22 seconds after native launch, the app ended at 72.03 MiB and the service at 12.84 MiB. Each used 0.01 CPU seconds during the sample. These are short process samples and exclude child CPU. Scan intervals of 2 seconds visible, 20 seconds badge-only and 30 seconds idle are configured values. Actual subprocess counts and both native windows open together were not profiled.

## Next check

Use a disposable macOS login to run the real LaunchAgent enable, logout, login and uninstall cycle. Exercise menu and desktop controls with VoiceOver and a long list while checking the deadline from the CLI. The Swift integration test used the socket client and rendered views separately. Physical sleep, those manual UI interactions and distribution signing remain unverified. Eligibility is intentionally narrow. A small check-to-SIGTERM race remains on Darwin.
