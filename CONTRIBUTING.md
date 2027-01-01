# Contributing to Lightkeeper

For a bug, share the affected view, macOS version, steps to reproduce, and expected and actual behavior. Use demo data for screenshots and terminal captures. See [Security](SECURITY.md) for private reports.

## Local development

Start with the [repository guidelines](AGENTS.md) and [build instructions](docs/development.md). Run `make demo` to try the terminal with simulated listeners. Use `make build-app` to build the Mac app and its matching helper.

## Pull requests

- Keep changes focused. Describe the user-visible result, link relevant issues, and list the checks you ran.
- Add a regression test for a fix. Run `make test` for Go changes and `make test-app` for Swift changes. For service or scheduling changes, run `make test-cross` with its disposable listener.
- Check the menu bar, desktop window, and CLI when changing shared behavior. Include captures of affected views and update the relevant guide.
- For dependency updates, run `make notices`, review the changes in [third-party notices](THIRD_PARTY_NOTICES.md), then run `make test-package`.
- Contribute only material you can share under the [MIT license](LICENSE). Identify third-party work and keep its original notices.
