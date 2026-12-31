# Lightkeeper

Find active projects, review local Git changes, see which TCP ports are listening on your Mac and choose when a process stops. Lightkeeper runs locally as your normal user.

## Upgrading from Portside

The app is now `Lightkeeper.app` and the command is `lightkeeper`. Use `./build/lightkeeper` to run this checkout without affecting any other command on your PATH. The service keeps the existing `~/.portside` data directory, socket and LaunchAgent label so active schedules, saved projects and folder settings stay in place. `LIGHTKEEPER_HOME` takes precedence over the legacy `PORTSIDE_HOME`. The older `PORTSIDE_ASCII` flag still works.

If you installed the Portside login service, use its original uninstall script before installing the Lightkeeper login service. The on-demand service needs no installation.

## Try it

Open one terminal at the repository root and run the built CLI.

```sh
./build/lightkeeper
```

The dashboard opens in **LIVE** mode. It reuses the local service or starts it in the background. No installation or second tab is needed. Press **m** to switch to read-only and **q** to quit. For the extracted archive, use `./lightkeeper` and `./Lightkeeper.app` in place of the paths under `build/`.

To explore without starting a service, use the demo, a read-only dashboard or a one-time query.

```sh
build/lightkeeper --demo
build/lightkeeper --read-only
build/lightkeeper ls
build/lightkeeper ls --json
build/lightkeeper inspect 5173
build/lightkeeper doctor
```

The demo starts at 16:00 in New York and selects Snowshift. Type `/snow`, Return, then Return again to see both addresses. Press Esc, type `l45m` and Return to move the deadline to the midpoint of the track. Type `c18:00`, review the local day and offset, then Return. Press `r` to leave the process running. Press Esc to clear the filter and try `x` on PostgreSQL. Press `q` to quit. All demo changes disappear at exit.

The dashboard and commands that change a schedule or stop a process start the service on demand. It keeps enforcing schedules after you quit, then exits after 15 seconds without clients, scheduled work or pending stop checks. Restarting the service rechecks any saved deadlines, including overdue ones. A redirected invocation prints a plain list.

Open the native app with `open build/Lightkeeper.app` while the service is running. The menu and desktop share the same service. For development, `./build/lightkeeper daemon` runs a foreground service until Ctrl-C. The optional login service is described below.

## Projects

**Projects** opens by default in the menu bar and desktop window. It lists running projects, local Git worktrees and pinned folders. **All** includes idle repositories. **Running** shows projects with visible listening ports. **Changed** shows worktrees with staged, modified, untracked or conflicted files, including idle repositories. **Pinned** shows your favorites. Expand a project to see its folder, change counts, upstream and listeners. Select a listener to inspect it in Ports, or open its folder in Finder, Terminal or VS Code when installed.

Open **Projects → View** in the menu bar or desktop window. **Sort by** offers Priority (pinned, then running, then idle), Name, Folder, Branch, Ports (count), Memory, Changes (local Git change count) and Last activity (latest commit time). The arrow reverses the order. **Group by** offers Folder, Activity (running or idle), Branch, Git status and None. Folder groups use the complete parent path, so identically named folders stay separate. Click a group heading to fold it or the double chevron to fold or expand all groups. Search and filter changes reveal matching rows. The two Mac views share these settings for the session, independently of Ports.

### Inspect a repository

Select a project in the desktop window to see its Git status and running ports side by side with the list. The menu bar and narrow windows expand details inline. Each row shows the age of the latest commit on the checked-out branch. For recent commits first, choose **View → Sort by → Last activity** and the down arrow.

- **↑** counts commits ahead of the local upstream ref. **↓** counts commits behind. Both together indicate diverging branches. A dashed circle means there is no upstream. Click the branch name in the inspector to copy it.
- Open **Changed files** for the file list and additions and deletions. Totals cover net tracked text edits against HEAD. Binary files, unresolved conflicts and untracked content are excluded from line totals. Before the first commit only staged lines count. The summary and expanded list count individual files, including untracked files inside new folders. The bar includes staged and unstaged edits to the same file in both categories.
- **M** means modified, **A** added, **D** deleted, **R** renamed, **?** untracked and **!** conflicted. Two letters indicate both index and working tree changes. Click an available file to open it in VS Code.
- Expand **Last commit** for the six most recent commits. Lightkeeper loads the file list and history together on request, with a four-second limit. Refresh to clear cached details.
- **GitHub** or **GitLab** opens the repository page for recognized remotes. **Fetch…** asks before contacting the displayed remote and updating its remote-tracking branches. It leaves local branches and the working tree alone. Fetch supports standard HTTPS, SSH and absolute local paths. It runs noninteractively with a 25-second timeout. For custom transports, credentials or an unknown SSH host, use Git in Terminal and refresh Projects.

### Project discovery

Lightkeeper includes projects with visible listening ports anywhere on your Mac. It uses the Git root when available and otherwise uses the working directory of an unprotected process.

On first launch, the Mac app and live dashboard look for Git worktrees throughout your home folder in the background. The read-only dashboard waits until you open Projects. Lightkeeper caches paths in the owner-only file `~/.portside/worktrees-v1.json`. Opening Projects checks the saved paths and reads Git status for visible worktrees. Discovery never runs on a timer.

Use **Folders** (the folder-plus icon in the menu bar) in Projects.

- **Rescan projects** finds new or moved repositories. A regular refresh reuses the cache.
- **Add project…** pins one Git worktree anywhere, including on an external drive.
- **Exclusions → Exclude folder…** skips a directory and its subfolders. Choose an excluded path to include it again. Running and pinned projects remain eligible.
- **Search locations** lets you add or remove whole directory trees. Changes to locations or exclusions rebuild the index on the next workspace load. Upgrades preserve custom lists, including an empty list. Choose **Use home folder only** to restore the default search location.

Lightkeeper skips `~/Library`, hidden directories including Trash, symlinks, cloud-only placeholders, inaccessible folders, and common app bundles, dependencies, caches and build output. It stops at a Git worktree, except for a home folder that tracks dotfiles. Discovery supports up to 4,096 worktrees. If a scan exceeds the limit, exclude large folders and rescan. The previous complete index stays on disk.

**Hide a folder** using the eye icon on a folder heading in **Projects → View → Group by → Folder**, or right-click the heading and choose **Hide folder**. You can also use **Folders → Hide folder…** without grouping. This hides current and future projects in the entire subtree, including pins and running projects. Click the eye beside the hidden count to reveal them temporarily. Use the eye on the folder heading or **Folders → Hidden folders** to restore a folder. Separately hidden projects and subfolders stay hidden.

To hide a project, right-click it and choose **Hide project**, or expand it and click **Hide**. The app, dashboard and both CLI reports share this preference. Click the eye button beside the hidden count to include hidden projects temporarily. Choose **Unhide** to restore one permanently. Hiding applies to the worktree path and leaves pins, files, ports and schedules alone. The protected port filter is independent.

Pinned worktrees appear first by default. The menu, window and CLI share up to 64 pins in `~/.portside/projects.json`. **Unpin** removes only that bookmark. Active and automatically discovered projects stay listed unless hidden. Linked worktrees are separate projects. Memory counts each process once across its ports.

```sh
./build/lightkeeper projects
./build/lightkeeper git details .  # One worktree, including files and recent history
./build/lightkeeper git details . --json
./build/lightkeeper git
./build/lightkeeper git --json
./build/lightkeeper rescan          # Find new and moved repositories
./build/lightkeeper folders         # List locations and exclusions
./build/lightkeeper folders hide ~/Downloads
./build/lightkeeper folders unhide ~/Downloads
./build/lightkeeper folders exclude ~/Downloads
./build/lightkeeper folders include ~/Downloads
./build/lightkeeper folders add /Volumes/Work
./build/lightkeeper folders remove /Volumes/Work
./build/lightkeeper folders reset   # Search the home folder only
./build/lightkeeper hide .          # Hide this project across views and reports
./build/lightkeeper projects --show-hidden
./build/lightkeeper git --show-hidden
./build/lightkeeper unhide .
./build/lightkeeper pin .           # Bookmark this working tree
./build/lightkeeper unpin .         # Remove its bookmark
./build/lightkeeper --demo=stack projects
```

In the terminal dashboard press **Tab** to switch between Ports and Projects. Use **↑↓** to choose a project and **Return** to jump to its first visible port. **Esc** returns to Ports. Use **f** for Finder, **t** for Terminal and **v** for VS Code. In Projects, **H** (Shift-H) hides or restores the selected project, **h** toggles showing hidden projects, **r** refreshes the workspace and **R** (Shift-R) rescans for repositories. In Ports, **r** still releases a schedule.

In the terminal **Projects** tab, press **F** (Shift-F) to cycle All, Running, Changed and Pinned. The selected project shows the latest commit and sync status under the list. Press **d** to inspect recent commits and changed files. Use **↑↓** to scroll and **d** or **Esc** to return. Use **s** to cycle sort fields, **S** to reverse direction and **g** to cycle folder, activity, branch, Git status and ungrouped views. Use **←** to collapse the current group and **→** to open it. **Return** on a group heading toggles it. Press **H** on a folder heading to hide or restore its subtree. Press **h** to reveal hidden rows first.

The CLI also supports `lightkeeper git fetch PATH REMOTE DESTINATION --yes`. Use the exact `status.remote.name` and `status.remote.destination` from `git details PATH --json` after reviewing the destination. Lightkeeper rechecks the configured remote before fetching.

Use **⌘R** or the refresh arrow in Projects to update Git status on Mac. In the terminal dashboard press **r**. For scripts, `lightkeeper git --json` checks all visible repositories. The quick `lightkeeper projects` report skips status checks on idle, unpinned repositories and marks them with `—` or `git.pending` in JSON. The bundled CLI reads status on demand via the system Git executable. There is no background Git poll or automatic fetch. Ahead and behind counts compare against locally stored upstream refs. Lightkeeper honors Git’s global ignore file (normally `~/.config/git/ignore`), including `XDG_CONFIG_HOME` and `core.excludesFile` overrides. Only the resolved ignore path is passed to the isolated status check. Counts follow `git status --porcelain -uall --ignore-submodules=all`. A file with both staged and unstaged changes counts once in the total. The status check skips worktrees with local external clean filters or custom working directories, limits output to 1 MiB per command and times out after 1.5 seconds per worktree or 5 seconds overall. The ordinary port scan continues to read only branch metadata.

After rebuilding, quit the previous Mac client from **… → Quit Lightkeeper** before reopening `build/Lightkeeper.app`. Use `make build-app` to include the matching command-line helper.

## Mac menu bar

Click the lighthouse beside the port count to open Lightkeeper. Choose **Ports** to see listeners. In that tab, **All** shows **Scheduled** and **No limit** together. Click the magnifying glass or press **⌘F** to find a port, repo, process, PID or branch. Press **Escape** to clear and close search.

- **Inspect a port.** Click a row to see the PID, every port owned by the process and any scheduled stop. Choose **Inspect port** to open that listener in the desktop window. **Open Lightkeeper** opens the window without requesting a particular port.
- **Use quick actions.** Right-click a listener in the menu or desktop list to copy its URL or address, open a recognized local web server in your browser or reveal its project directory in Finder. Expand groups to choose a specific port. The desktop inspector offers the same actions.
- **Schedule a stop.** Choose **Set schedule** for a new Lease or Curfew. Check the proposed time before applying. Under **Edit schedule**, choose **No limit** and then **Remove stop** to keep a process running. **Cancel** discards the draft. **Stop now** is separate and asks for confirmation.
- **Reveal protected ports.** Click the shield to include read-only ports in **All**. Your search stays in place. Choose **Protected** to see only those ports. Click the shield again to hide them.
- **Arrange the list.** Open **View** to change the sort field, reverse the order with the arrow, group by repository or show full process names. Click **View** again to close the controls. In both the menu bar and the desktop window, **View** stays open or closed as you switch tabs. Each tab keeps its own sort and grouping settings. Desktop column headings also support sorting. Search and status filters are local to each view. Sorting, grouping, full names and protected visibility are shared.

Green means **No limit**, blue means **Lease**, violet means **Curfew**, and amber means **Protected**. In the final two minutes the badge turns red and shows a countdown. A dot appears on the menu bar lighthouse when the next scan shows a stop due within two minutes. An exclamation mark signals an offline service or partial scan.

Use the **…** menu for Settings and Quit. Closing the client leaves committed deadlines with the service.

### Network indicators

A globe beside an owner on Mac or an `*` before a terminal port means the listener binds to a non-loopback address, including wildcards such as `0.0.0.0` or `::`. Other devices may be able to reach it. Lightkeeper reads the existing socket addresses without probing the network or checking firewall rules. Protection and schedules are independent of network access. Use `ls` for the **BIND** column or `inspect PORT` for details.

Web actions use a loopback HTTP URL for a recognized web process with a supported local or wildcard binding on the selected port. Otherwise, copying uses the first bound address for that port. In the demo you can copy sample addresses, and browser and Finder launches are disabled.

### Check the service

Run `./build/lightkeeper doctor` for a one-time check of service directory permissions, saved schedules, socket connectivity, protocol and snapshot compatibility, and process discovery. It never starts a service or changes a schedule. An idle service with no saved schedules is normal. In that case, discovery runs directly and compatibility is checked the next time you run the command with a service connected. A failed check exits with status 1.

## Switch between read-only and live

Start with changes disabled, even when the service is running.

```sh
./build/lightkeeper --read-only
```

Press **m** in the dashboard to switch between **READ ONLY** and **LIVE**. The header shows the current mode. Read-only keeps refreshing, including schedules when connected. It hides and blocks lease, curfew, release and stop actions. The setting applies to this dashboard session only. Existing deadlines stay active.

Live mode requires a complete snapshot from the service. Press **m** to connect or start it. If startup fails, the dashboard stays read-only and shows the reason. A direct scan cannot show schedules. If a live connection drops, pending edits are discarded. Press **m** to reconnect and enable changes again. Demo sessions stay isolated.

## Hide protected ports

Press **h** in the dashboard to hide protected ports. Press **h** again to show them. Start with the filter enabled or apply it to a list from the repository root.

```sh
./build/lightkeeper --read-only --hide-protected
./build/lightkeeper ls --hide-protected --group
./build/lightkeeper ls --hide-protected --json
```

The CLI shows protected ports by default. The Mac app hides them by default and shares the shield setting between the menu and desktop window. You can also press **h** with the desktop list focused. The filter applies before search and grouping, so counts and memory totals exclude hidden processes. It leaves schedules and protections unchanged.

## Show full process names

Press **p** in the terminal dashboard to switch between compact and full executable names. The process column widens when space allows. Longer names wrap below the listener, with the PID in the process column. The plain `ls` output already includes full process names.

```sh
build/lightkeeper --full-process
build/lightkeeper --demo=stack --group --full-process
```

In the demo, press Return on Snowshift, then **p** to compare both layouts. Display options affect only the current session and never expose extra command arguments.

Click **View** and enable **Full names** in either Mac view. Hover over a compact process name for a tooltip. With the desktop list focused, **p** and **g** also toggle names and grouping.

## Group ports by project

Press **g** in the terminal dashboard to switch between individual listeners and groups. To start grouped, try one of these commands.

```sh
build/lightkeeper --demo=stack --group
build/lightkeeper --group
build/lightkeeper ls --group
```

The first command simulates ten Snowshift ports across three processes. Press **Return** to expand Snowshift, **↓** to select a listener and **←** to collapse the group. The second command opens your live dashboard. The third prints a grouped list. The default view stays flat and `ls --json` keeps its per-process format.

Ports in the same Git worktree share a row. Outside Git, only ports on the same process are grouped. Search filters listeners before grouping. A single match stays directly selectable. Each group shows the distinct ports, memory counted once per process and the earliest scheduled stop. A trailing `+` on memory means some measurements are unavailable.

Group headers are read-only. Select a port to schedule or stop its process. The action affects every port on that process, including any hidden by a filter.

## Keyboard

| Keys | Action |
|---|---|
| ↑ ↓ or j k | Select a listener |
| / | Filter by port, project, PID, command or branch |
| s | Sort by port, memory or expiry |
| m | Switch between read-only and live controls outside the demo |
| p | Toggle full process names |
| g | Toggle grouping by Git worktree |
| h | Hide or show protected ports |
| → / ← | Expand or collapse a group |
| Return | Toggle a group, expand details or confirm an edit |
| o / y / f | Open in browser, copy URL or address, reveal in Finder |
| l / c / r | Lease, Curfew or release to No limit |
| x | Review a graceful stop. Only y confirms |
| Space | Freeze only the memory chart |
| ? / Esc / q | Help, cancel or back, quit |

The scale runs from now to 90 minutes. An arrow marks a later deadline. A diamond marks a protected service. The chart keeps at most 60 two-second samples for the selection. Missing samples stay blank. Use `NO_COLOR=1` to disable colors and `LIGHTKEEPER_ASCII=1` for ASCII drawing. The source checkout includes text captures in `src/go/internal/tui/testdata/`.

## Scheduling

These examples affect a **real** eligible listener. Check the owner, PID and every affected port before confirming.

```sh
build/lightkeeper lease 5173 45m
build/lightkeeper at 5173 18:00
build/lightkeeper release 5173
build/lightkeeper stop 5173
```

**No limit** leaves the process alone. **Lease** counts whole minutes or hours from confirmation, from 1m through 8760h. **Curfew** resolves the next future local HH:MM once, rejects clock gaps and uses the first future occurrence in a repeated hour. Deadlines are absolute and include sleep. A new schedule replaces the previous one. Release removes it without sending a signal.

A port is only a lookup key. For shared ports choose `--target ID` from `ls --json`. Unattended lease, at and stop require both `--target ID` and `--yes`. They authorize **all** current endpoints of that process. A timeout can mean the service already committed. Refresh before deciding again. Exit codes are 0 success, 1 runtime failure, 2 bad input, 3 missing or ambiguous owner, 4 protected or stale, and 5 service unavailable.

## Safety and scope

The Go service reads listening sockets using the system lsof and enriches each PID with Darwin process metadata. Git HEAD is read directly. Command summaries use a short allowlist and omit arguments. Observability depends on macOS permissions. System processes, databases, other users, ambiguous shared sockets and unverified runtimes are read-only. The initial eligibility list covers recognized local Node server.js, server.cjs and server.mjs entry points, Vite, Next dev and Python http.server. A wrapper, renamed process, path with spaces or supervisor may prevent recognition. Detection works independently of eligibility.

The service checks the boot session, UID, PID, microsecond start time, executable path, working context, eligibility, revision and complete endpoint set. It persists a delivery marker before one SIGTERM to the verified positive PID. It never escalates, stops groups or follows replacements. There is a small race between final verification and PID signaling. Processes can ignore SIGTERM or restart under supervision. Check the reported outcome after five seconds.

The private socket, lock and active schedules live under `~/.portside`. A corrupt store prevents startup. Preserve it for inspection and move it aside only if you intend to discard the schedules. For development set `LIGHTKEEPER_HOME` to the same short absolute, private directory for all clients and the daemon. The app can be launched directly at `build/Lightkeeper.app/Contents/MacOS/Lightkeeper` to inherit this variable.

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

Go unit tests and their `testdata/` directories live beside the code they exercise. Edit `src/go/internal/demo/snapshot.json` to update the shared demo, previews and fixture tests. Run `UPDATE=1 go -C src/go test -count=1 -run TestScreens ./internal/tui` to refresh terminal captures after intentional layout changes.

## Build and test

Run Make targets from the repository root. For direct tool use, run `go -C src/go test ./...` and `swift test --package-path src/macos`.

Use macOS 14 or later with Xcode, Go 1.26 and cgo enabled. Tests also use Node.js, Git and Python 3. The release binaries need none of those development tools. First build downloads the pinned Go dependencies.

```sh
make build-cli
make demo
make test test-race
make build-app test-app
make test-cross
make package
make test-package
```

The cross-client test takes about 65 seconds. Its private service can signal only the two-port child started by the test. The ordinary Swift suite skips the socket case without a test service. The cross-client suite exercises it automatically. Packaging writes `build/Lightkeeper.zip`. `make test-package` builds the archive and checks installation in a temporary home with a stub for launchctl. Build and test targets do not install a LaunchAgent, publish, or sign for distribution.

## Optional per-user service

For a persistent service, close clients and let the on-demand service exit once any schedules have finished. Stop any foreground daemon first. From the checkout use `make install-service`, or from the extracted package run `sh service.sh enable`. This installs the CLI at `~/Library/Application Support/Lightkeeper/lightkeeper` and registers `~/Library/LaunchAgents/local.portside.service.plist` for your login. Keep the app and CLI from the same release. No root privileges are required.

Before uninstalling, review `ls --json`, release each outstanding target you want to cancel, and verify its schedule is none. Use `make disable-service` to unload the agent and remove the registration, or `make uninstall-service` to remove its executable too. In the archive use `sh service.sh disable` or `sh service.sh uninstall`. Quit and remove the app separately. These actions preserve `~/.portside`. A future service start may enforce retained schedules. Remove that directory only after stopping the service and deciding to discard its contents.
