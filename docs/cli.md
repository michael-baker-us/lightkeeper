[Lightkeeper](../README.md)

# Terminal dashboard and CLI

Run these examples from the repository root after `make build-cli`. In the extracted package, use `./lightkeeper` instead of `./build/lightkeeper`.

```sh
./build/lightkeeper
```

The dashboard starts in **LIVE** mode and starts the [local service](service.md) if needed. Press **Tab** to cycle through Ports, Projects and Files. **Shift+Tab** goes back. Press **?** for shortcuts in the current view or **q** to quit. Redirecting output prints a plain list. Use `./build/lightkeeper --help` for command syntax.

The list header shows active filters and grouping in brackets. For example, `[Scheduled] [by project]` means only scheduled ports are shown, grouped by project. Press **F** to cycle filters or **g** to change grouping.

## Try the demo

Run `./build/lightkeeper --demo` to explore simulated processes. Changes disappear when you quit.

![The terminal demo shows four listening ports, a timeline of scheduled stops and the memory history for Snowshift on port 5173.](images/terminal.png)

1. Type `/snow`, press Return, then Return again to see both addresses for Snowshift.
2. Press Esc, type `l45m` and press Return to set a 45-minute lease.
3. Type `c18:00`, check the local day and offset, then press Return to set a curfew. The demo clock starts at 16:00 in New York.
4. Press `r` to remove the schedule. Clear the filter with Esc, press `h` to reveal protected ports and try `x` on PostgreSQL to see how protection works.

## Switch between read-only and live

Start with changes disabled, even when the service is running.

```sh
./build/lightkeeper --read-only
```

Press **m** in the dashboard to switch between **READ ONLY** and **LIVE**. The header shows the current mode. Read-only keeps refreshing, including schedules when connected. It hides and blocks lease, curfew, release and stop actions. The setting applies to this dashboard session only. Existing deadlines stay active.

Live mode requires a complete snapshot from the service. Press **m** to connect or start it. If startup fails, the dashboard stays read-only and shows the reason. A direct scan cannot show schedules. If a live connection drops, pending edits are discarded. Press **m** to reconnect and enable changes again. Demo sessions stay isolated.

## Shared dashboard controls

Each view keeps its own search, filter, sort and grouping while you switch tabs. Projects start grouped by folder with the highest Git change counts first in each folder. In grouped Projects and Files, **s** cycles through useful sorts within each group. It skips the grouping field and skips the **Running first** sort when grouped by Activity. Reversing **Running first** changes it to **Idle first**. If the selected field becomes redundant, the list temporarily sorts by name. **S** reverses both the headings and the rows. Choose **None** for a single sorted list.

| Keys | Action |
|---|---|
| ↑ ↓ or j k | Move through the list |
| / | Search the current view. Return keeps the search and Esc restores it |
| F | Cycle filters, including Pinned |
| Shift+P | Pin or unpin the selected row |
| s / S | Change sort field or reverse direction |
| g | Change grouping |
| G | Collapse or expand every group across all three views for this session |
| ← / → | Collapse or expand one group |
| Esc | Close details or clear filters. From an unfiltered Projects or Files list, return to Ports |

## Pins

Select an individual row and press **Shift+P** to pin or unpin it. A star marks pinned rows. Pins stay at the top in either sort direction. When grouped, groups containing visible pins come first and pinned rows lead each group. A star on a collapsed heading indicates pins inside. The selected sort orders pinned and unpinned items separately. Press **F** to cycle to **Pinned**. Hidden projects and protected ports still follow their visibility settings.

Pins are shared with the menu bar and desktop. Reopen a tab to pick up changes from another client. The demo keeps pins in memory. Read-only mode shows your pins and disables changes.

```sh
./build/lightkeeper pin ~/work/example
./build/lightkeeper files pin ~/.npmrc
./build/lightkeeper ports pin 5173
./build/lightkeeper ports pins
```

Replace `pin` with `unpin` to remove a pin. For a shared port, specify `--target ID` from `ls --json`. Port edits use a currently listening port. The `ports pins` command includes saved pins for stopped listeners.

## Developer files

Press **Shift+Tab** from Ports. Files start grouped by tool and sorted by name. Press **F** twice from All to see **AI Tools**. The full cycle is All, Configs, AI Tools, Detected, Added and Pinned. Sort by Name, Folder, Tool, Source, Modified or Size, and group by Tool, Source, Folder or None.

At 72 columns or wider, **Modified** shows each file’s age. At 80 columns, **Size** also appears. Narrower windows show the selected file’s size beside its path. Use **s** to select that sort and **S** to reverse it. The selected path includes the timestamp when space permits. The plain `files` command lists local modification dates.

Press **Return** on a file to open it in the default text editor, **f** to reveal it in Finder or **y** to copy its path. **r** refreshes the list. The demo uses sample paths and disables these external actions. Read-only mode disables opening an editor and changing saved project visibility.

Use `./build/lightkeeper files` to list detected and added files. Run `files ai` for AI tools or `files templates` to see what you can create. Use `files add PATH` or `files remove PATH` to manage shortcuts shared with the Mac app. Both accept multiple paths. See [Developer files](files.md) for discovery and examples.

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

Projects start grouped by parent folder. Press **g** to cycle through the other groupings or return to a flat list. At 80 columns or wider, **Activity** distinguishes local file edits from commits. The **checked** time shows when Git status was refreshed. See [Projects](projects.md#inspect-a-repository) for timestamp limits.

| Keys | Action |
|---|---|
| ↑ ↓ | Select a project or scroll through details |
| Return | Jump to the first visible port or toggle a group heading |
| d | Open or close changed files and recent commits |
| z | Measure or recheck the selected [project folder size](projects.md#project-size) |
| Esc | Close details or return to Ports |
| F | Cycle All, Running, Changed and Pinned |
| s / S | Change sort field or reverse direction |
| g | Cycle Folder, Activity, Branch, Git status and no grouping |
| ← / → | Collapse or expand a group |
| h / H | Reveal hidden rows or hide and restore the selected project or folder |
| r / R | Refresh Git status or rescan for repositories |
| f / t / v | Open Finder, Terminal or VS Code |

## Port keys

**Uptime** shows elapsed time since the owning process started. The dashboard shows it on individual rows at 60 columns or wider. In narrower terminals, check the selected process details. A dash means the start time is unavailable. The plain `lightkeeper ls` listing also includes uptime.

| Keys | Action |
|---|---|
| ↑ ↓ or j k | Select a listener |
| / | Filter by port, project, PID, command or branch |
| F | Cycle All, Scheduled, No limit, Protected (when visible) and Pinned |
| s / S | Sort by port, memory, stops, owner or process and reverse direction |
| m | Switch between read-only and live controls outside the demo |
| p | Toggle full process names |
| g | Toggle grouping by project |
| h | Hide or show protected ports |
| → / ← | Expand or collapse a group |
| Return | Toggle a group, expand details (including process start time when space permits) or confirm an edit |
| o / y / f | Open in browser, copy URL or address, reveal in Finder |
| l / c / r | Lease, Curfew or release to No limit |
| x | Review a graceful stop. Only y confirms. A looping bar clears when the listener disappears or the five-second check finishes |
| Space | Freeze only the memory chart |
| ? / Esc / q | Help, cancel or back, quit |

The scale runs from now to 90 minutes. An arrow marks a later deadline. A diamond marks a protected service. The chart keeps at most 60 two-second samples for the selection. Missing samples stay blank. Use `NO_COLOR=1` to disable colors and `LIGHTKEEPER_ASCII=1` for ASCII drawing. The source checkout includes text captures in `src/go/internal/tui/testdata/`.

## Hide protected ports

The dashboard and both Mac views hide protected ports by default. Press **h** in the terminal to reveal them or hide them again. Use `--show-protected` to launch the dashboard with protected ports visible.

```sh
./build/lightkeeper --read-only --show-protected
./build/lightkeeper ls --hide-protected --group
./build/lightkeeper ls --hide-protected --json
```

One-time reports and redirected output still include protected ports unless you pass `--hide-protected`. The menu and desktop window share the shield setting. You can also press **h** with the desktop list focused. The filter applies before search and grouping, so counts and memory totals exclude hidden processes. It leaves schedules and protections unchanged.

## Show full process names

Press **p** in the terminal dashboard to switch between compact and full executable names. The process column widens when space allows. Longer names wrap below the listener, with the PID in the process column. The plain `ls` output already includes full process names.

```sh
./build/lightkeeper --full-process
./build/lightkeeper --demo=stack --group --full-process
```

In the demo, press Return on Snowshift, then **p** to compare both layouts. Display options affect only the current session and never expose extra command arguments.

Click **View** and select the text alignment icon beside **Group by** in either Mac view. Hover over a compact process name for a tooltip. With the desktop list focused, **p** and **g** also toggle names and grouping.

## Group ports by project

The terminal dashboard groups ports by project by default. Press **g** for a flat list and press it again to restore grouping.

```sh
./build/lightkeeper --demo=stack
./build/lightkeeper
./build/lightkeeper ls --group
```

The first command simulates ten Snowshift ports across three processes. Groups start expanded. Press **↓** to select a Snowshift listener and **←** to collapse the group. Press **Return** on the heading to reopen it. The second command opens your live dashboard. The third prints a grouped list. Plain `ls` and redirected output stay flat unless you pass `--group`. The `ls --json` command keeps its per-process format.

Protected helpers from the same Mac app share one group, even when they run in different directories. Other ports group by Git worktree or, outside Git, by process. Search filters listeners before grouping. A single match stays directly selectable. Group headers show port and process counts. Expand a group to see each port’s status. Group memory counts each process once. A trailing `+` on memory means some measurements are unavailable.

Group headers are read-only. Select a port to schedule or stop its process. The action affects every port on that process, including any hidden by a filter.
