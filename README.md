# <img src="docs/images/lightkeeper.png" width="32" height="32" alt=""> Lightkeeper

Lightkeeper is a macOS menu bar app and CLI for local development. Review Git changes, manage listening ports and open developer configuration files.

[Quick start](#quick-start) · [Menu bar](#menu-bar) · [CLI](#cli) · [Guides](#guides)

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/projects-git.png">
    <img src="docs/images/projects-git-light.png" width="760" alt="Lightkeeper desktop app with projects grouped by Git status. Snowshift has three changed files and a server on port 5173.">
  </picture><br>
  <a href="docs/images/menu-ports.png"><img src="docs/images/menu-ports.png" width="254" alt="The macOS menu bar shows a monochrome lighthouse and four ports. The open panel shows the purple app icon. Snowshift on port 5173 has 18 minutes left."></a>
  <a href="docs/images/terminal.png"><img src="docs/images/terminal.png" width="502" alt="Lightkeeper CLI showing four listening ports, scheduled stops and Snowshift’s memory history."></a>
</p>

## Quick start

Build from the repository root with macOS 14+, Xcode and Go 1.26. Try the demo with simulated projects and ports.

```sh
make build-app
./build/lightkeeper --demo
```

Press **Tab** to cycle through Ports, Projects and Files. Use **?** for help and **q** to quit.

Using `Lightkeeper.zip`? Skip the build and replace `./build/` with `./` in the commands below.

## Menu bar

Run `open ./build/Lightkeeper.app` and click the lighthouse. Choose **Open Lightkeeper** for the desktop app. If the menu shows **Offline**, run `./build/lightkeeper daemon` or [enable the service at login](docs/service.md#optional-per-user-service).

Hover over a project, port or file to pin it, or press **Shift+P** in the terminal. Select **Pinned** in any tab to see your favorites.

In **Ports**, set a **Lease** for a duration or a **Curfew** for a local time. A stop affects **every port on that process**. Protected processes are read-only. Saved schedules remain active after you quit.

In **[Files](docs/files.md)**, open configs like `~/.npmrc`, manage global instructions and skills under **AI Tools**, or use **+ Add** to save your own shortcuts.

## CLI

The live dashboard starts the local service automatically. Press **m** to switch between live and read-only mode.

| Task | Command |
| --- | --- |
| Inspect ports in read-only mode | `./build/lightkeeper --read-only` |
| Start the live dashboard | `./build/lightkeeper` |
| List projects with Git status | `./build/lightkeeper git` |
| List developer files | `./build/lightkeeper files` |

## Guides

- [Projects and Git](docs/projects.md) — discovery, filters and history
- [Ports and schedules](docs/ports.md) — grouping, network access and safeguards
- [Terminal and CLI](docs/cli.md) — shortcuts, commands and JSON output
- [Local service](docs/service.md) — setup, diagnostics and upgrading from Portside
- [Development](docs/development.md) — builds, tests and repository layout

## Project

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE) · [Third-party notices](THIRD_PARTY_NOTICES.md)
