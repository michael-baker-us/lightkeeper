[Lightkeeper](../README.md)

# Local service

The Mac app and terminal dashboard share a local service. The live dashboard and commands that schedule or stop a process start it automatically. To run it in the foreground for the Mac app, use `./build/lightkeeper daemon` from the checkout or `./lightkeeper daemon` from the extracted package. Press **Ctrl-C** to stop a foreground service.

The on-demand service exits after 15 seconds without clients, scheduled work or pending stop checks. Closing a client leaves saved deadlines active. Restarting the service rechecks saved deadlines, including overdue ones.

## Check the service

Run `./build/lightkeeper doctor` for a one-time check of service directory permissions, saved schedules, socket connectivity, protocol and snapshot compatibility, and process discovery. It never starts a service or changes a schedule. An idle service with no saved schedules is normal. In that case, discovery runs directly and compatibility is checked the next time you run the command with a service connected. A failed check exits with status 1.

## Upgrading from Portside

The app is now `Lightkeeper.app` and the command is `lightkeeper`. Use `./build/lightkeeper` to run this checkout without affecting any other command on your PATH. The service keeps the existing `~/.portside` data directory, socket and LaunchAgent label so active schedules, saved projects and folder settings stay in place. `LIGHTKEEPER_HOME` takes precedence over the legacy `PORTSIDE_HOME`. The older `PORTSIDE_ASCII` flag still works.

If you installed the Portside login service, use its original uninstall script before installing the Lightkeeper login service. The on-demand service needs no installation.

## Optional per-user service

For a persistent service, close clients and let the on-demand service exit once any schedules have finished. Stop any foreground daemon first. From the checkout use `make install-service`, or from the extracted package run `sh service.sh enable`. This installs the CLI at `~/Library/Application Support/Lightkeeper/lightkeeper` and registers `~/Library/LaunchAgents/local.portside.service.plist` for your login. Keep the app and CLI from the same release. No root privileges are required.

Before uninstalling, review `ls --json`, release each outstanding target you want to cancel, and verify its schedule is none. Use `make disable-service` to unload the agent and remove the registration, or `make uninstall-service` to remove its executable too. In the archive use `sh service.sh disable` or `sh service.sh uninstall`. Quit and remove the app separately. These actions preserve `~/.portside`. A future service start may enforce retained schedules. Remove that directory only after stopping the service and deciding to discard its contents.

## Storage and development overrides

The private socket, lock and active schedules live under `~/.portside`. A corrupt store prevents startup. Preserve it for inspection and move it aside only if you intend to discard the schedules. For development set `LIGHTKEEPER_HOME` to the same short absolute, private directory for all clients and the daemon. The app can be launched directly at `build/Lightkeeper.app/Contents/MacOS/Lightkeeper` to inherit this variable.
