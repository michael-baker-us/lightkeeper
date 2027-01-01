# Security

## Report a vulnerability

Use [GitHub’s private reporting form](https://github.com/michael-baker-us/lightkeeper/security/advisories/new) if available. If the form is unavailable, [open an issue](https://github.com/michael-baker-us/lightkeeper/issues/new) asking for a private contact method. Keep vulnerability details and reproduction steps private.

Include the Lightkeeper version or commit, macOS version, affected component, impact, and a minimal reproduction using disposable data. Redact usernames, local paths, repository URLs, credentials, and command arguments. Never attach your actual configuration files or service directory.

## Local data and controls

- Lightkeeper stores schedules, project and file paths, pins, and a local socket under `~/.portside` by default. Keep this directory private. See [service storage and overrides](docs/service.md#storage-and-development-overrides).
- Files checks metadata during discovery. Selecting a file opens it in an external editor. Treat configuration files as sensitive.
- Git status uses local information. Review the destination before confirming a fetch or opening a remote URL.
- Stopping a process affects all its listening ports. Closing Lightkeeper leaves saved deadlines active. Use `./build/lightkeeper --demo` for examples and disposable listeners for live tests.
