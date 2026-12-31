# <img src="docs/images/lightkeeper.png" width="32" height="32" alt=""> Lightkeeper

Lightkeeper is a macOS menu bar app and CLI for local development. Review Git changes across projects, find which process owns a port, and schedule a server to stop.

<p align="center">
  <img src="docs/images/menu-projects.png" width="380" alt="Projects in light mode with five local repositories, their branches and Git changes.">
  <img src="docs/images/menu-ports.png" width="380" alt="Ports in dark mode with Snowshift expanded on port 5173 and 18 minutes left on its lease.">
</p>

## Quick start

Build from the repository root with macOS 14+, Xcode and Go 1.26. Try the demo with simulated projects and ports.

```sh
make build-app
./build/lightkeeper --demo
```

Press **Tab** to switch between Ports and Projects, **?** for help and **q** to quit.

Using `Lightkeeper.zip`? Skip the build and replace `./build/` with `./` in the commands below.

## Run locally

| Task | Command |
| --- | --- |
| Open the menu bar app | `open ./build/Lightkeeper.app` |
| Inspect ports in read-only mode | `./build/lightkeeper --read-only` |
| Start the live dashboard | `./build/lightkeeper` |
| List projects with Git status | `./build/lightkeeper git` |

The live dashboard starts the local service automatically. If the menu bar shows **Offline**, run `./build/lightkeeper daemon` or [enable the service at login](docs/service.md#optional-per-user-service).

In **Ports**, set a **Lease** for a duration or a **Curfew** for a local time. A stop affects **every port on that process**. Protected processes are read-only. Saved schedules remain active after you quit.

## Guides

- [Projects and Git](docs/projects.md) — discovery, filters and history
- [Ports and schedules](docs/ports.md) — grouping, network access and safeguards
- [Terminal and CLI](docs/cli.md) — shortcuts, commands and JSON output
- [Local service](docs/service.md) — setup, diagnostics and upgrading from Portside
- [Development](docs/development.md) — builds, tests and repository layout
