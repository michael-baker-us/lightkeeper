[Lightkeeper](../README.md)

# Terminal dashboard and CLI

Run these examples from the repository root after `make build-cli`. In the extracted package, use `./lightkeeper` instead of `./build/lightkeeper`.

```sh
./build/lightkeeper
```

The dashboard starts in **LIVE** mode and starts the [local service](service.md) if needed. Press **Tab** to switch between Ports and Projects, **?** for help or **q** to quit. Redirecting output prints a plain list. Use `./build/lightkeeper --help` for command syntax.

## Try the demo

Run `./build/lightkeeper --demo` to explore simulated processes. Changes disappear when you quit.

![The terminal demo shows six listening ports, a timeline of scheduled stops and the memory history for Snowshift on port 5173.](images/terminal.png)

1. Type `/snow`, press Return, then Return again to see both addresses for Snowshift.
2. Press Esc, type `l45m` and press Return to set a 45-minute lease.
3. Type `c18:00`, check the local day and offset, then press Return to set a curfew. The demo clock starts at 16:00 in New York.
4. Press `r` to remove the schedule. Clear the filter with Esc and try `x` on PostgreSQL to see how protection works.

## Switch between read-only and live

Start with changes disabled, even when the service is running.

```sh
./build/lightkeeper --read-only
```

Press **m** in the dashboard to switch between **READ ONLY** and **LIVE**. The header shows the current mode. Read-only keeps refreshing, including schedules when connected. It hides and blocks lease, curfew, release and stop actions. The setting applies to this dashboard session only. Existing deadlines stay active.

Live mode requires a complete snapshot from the service. Press **m** to connect or start it. If startup fails, the dashboard stays read-only and shows the reason. A direct scan cannot show schedules. If a live connection drops, pending edits are discarded. Press **m** to reconnect and enable changes again. Demo sessions stay isolated.

## Developer files

Use `./build/lightkeeper files` to list detected and added files. Use `files add PATH` or `files remove PATH` to manage shortcuts shared with the Mac app. Both accept multiple paths. See [Developer files](files.md) for discovery and examples.

## One-time queries

These commands do not start the service. Replace `5173` with a port from the list.

```sh
./build/lightkeeper ls
./build/lightkeeper ls --json
./build/lightkeeper inspect 5173
./build/lightkeeper doctor
```

See [project commands](projects.md#project-commands) for Git and folder management, and [scheduling](ports.md#scheduling) for commands that affect running processes.

## Project keys

| Keys | Action |
|---|---|
| ↑ ↓ | Select a project or scroll through details |
| Return | Jump to the first visible port or toggle a group heading |
| d | Open or close changed files and recent commits |
| Esc | Close details or return to Ports |
| F | Cycle All, Running, Changed and Pinned |
| s / S | Change sort field or reverse direction |
| g | Cycle Folder, Activity, Branch, Git status and no grouping |
| ← / → | Collapse or expand a group |
| h / H | Reveal hidden rows or hide and restore the selected project or folder |
| r / R | Refresh Git status or rescan for repositories |
| f / t / v | Open Finder, Terminal or VS Code |

## Port keys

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
./build/lightkeeper --full-process
./build/lightkeeper --demo=stack --group --full-process
```

In the demo, press Return on Snowshift, then **p** to compare both layouts. Display options affect only the current session and never expose extra command arguments.

Click **View** and enable **Full names** in either Mac view. Hover over a compact process name for a tooltip. With the desktop list focused, **p** and **g** also toggle names and grouping.

## Group ports by project

Press **g** in the terminal dashboard to switch between individual listeners and groups. To start grouped, try one of these commands.

```sh
./build/lightkeeper --demo=stack --group
./build/lightkeeper --group
./build/lightkeeper ls --group
```

The first command simulates ten Snowshift ports across three processes. Press **Return** to expand Snowshift, **↓** to select a listener and **←** to collapse the group. The second command opens your live dashboard. The third prints a grouped list. The default view stays flat and `ls --json` keeps its per-process format.

Ports in the same Git worktree share a row. Outside Git, only ports on the same process are grouped. Search filters listeners before grouping. A single match stays directly selectable. Each group shows the distinct ports, memory counted once per process and the earliest scheduled stop. A trailing `+` on memory means some measurements are unavailable.

Group headers are read-only. Select a port to schedule or stop its process. The action affects every port on that process, including any hidden by a filter.
