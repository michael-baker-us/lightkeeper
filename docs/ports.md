[Lightkeeper](../README.md)

# Ports and schedules

## Mac menu bar

Click the lighthouse to open Lightkeeper. When no unprotected ports are listening, the beams and count disappear, even if you reveal protected ports. Choose **Ports** to see listeners. In that tab, **All** shows **Scheduled** and **No limit** together. Click the magnifying glass or press **⌘F** to find a port, repo, process, PID or branch. Press **Escape** to clear and close search.

**Up** shows how long the process that owns a port has been running. Hover for its exact start time. A process can open a port after it starts, and all ports owned by that process share the same uptime. Group headings and processes with unknown start times omit the label.

- **Pin a port.** Hover over a listener and click the pin, or right-click and choose **Pin**. Pins stay first in both sort directions. Groups containing pins come first, with pinned listeners at the top of each group. Select **Pinned** to show only pinned listeners. A stopped port disappears until the same worktree listens on that port again. Outside Git, Lightkeeper matches the working directory, executable and port. Pinning requires a known location. It never grants permission to stop a protected process or carries a schedule over to a new process.
- **Inspect a port.** Click a row to see the PID, every port owned by the process and any scheduled stop. Hover over the expanded PID to see when the process started. Choose **Inspect port** to open that listener in the desktop window. **Open Lightkeeper** opens the window without requesting a particular port.
- **Use quick actions.** Expand a port in the menu bar to choose **Open in browser** or **Copy URL** next to the PID. Other listeners offer **Copy address**. These actions also appear in the desktop inspector. Right-click a port in either list for the same actions and **Reveal in Finder** when a directory is available.
- **Schedule a stop.** Choose **Set schedule** for a new Lease or Curfew. Check the proposed time before applying. Under **Edit schedule**, choose **No limit** and then **Remove stop** to keep a process running. **Cancel** discards the draft.
- **Stop a process now.** Choose **Stop now…** and check the PID and all affected ports. In the menu bar, choose **Stop process** or **Cancel** in the same row. The menu stays open. A looping bar shows that the stop is in progress. It clears when the listener disappears or the five-second check finishes. If the process is still shutting down after closing its ports, the footer reports the closure first and the process outcome afterward.
- **Reveal protected ports.** Click the shield to include read-only ports in **All**. Your search stays in place. Choose **Protected** to see only those ports. Click the shield again to hide them.
- **Arrange the list.** Open **View** to change the sort field, reverse the order with the arrow, group by project or show full process names. The text alignment icon beside **Group by** toggles full process names. Click **View** again to close the controls. The menu bar and desktop window share the active tab, whether **View** is open, full process names and protected visibility. Each tab keeps its own search, filter, sort and grouping across both views until you quit. Desktop column headings also support sorting.

Green means **No limit**, blue means **Lease**, violet means **Curfew**, and amber means **Protected**. In the final two minutes the badge turns red and shows a countdown. A dot appears on the menu bar lighthouse when the next scan shows a stop due within two minutes. An exclamation mark signals an offline service or partial scan.

Use the **…** menu for Settings and Quit. Closing the client leaves committed deadlines with the service.

## Network indicators

A globe beside an owner on Mac or an `*` before a terminal port means the listener binds to a non-loopback address, including wildcards such as `0.0.0.0` or `::`. Other devices may be able to reach it. Lightkeeper reads the existing socket addresses without probing the network or checking firewall rules. Protection and schedules are independent of network access. Use `ls` for the **BIND** column or `inspect PORT` for details.

Web actions use a loopback HTTP URL for a recognized web process with a supported local or wildcard binding on the selected port. Otherwise, copying uses the first bound address for that port. In the demo you can copy sample addresses, and browser and Finder launches are disabled.

## Group ports by project

The menu bar and desktop window group ports by project by default. Groups start expanded. Click a tinted header to toggle its ports. The double chevron expands or collapses all groups across Projects, Ports and Files in both Mac views for the session. Choose **View → Group by → None** for a flat list.

Protected helpers from the same Mac app share one group, even when they run in different directories. Other ports group by Git worktree or, outside Git, by process. Search filters listeners before grouping. A single match stays directly selectable. Group headers show port and process counts. Expand a group to see each port’s status. Group memory counts each process once. A trailing `+` on memory means some measurements are unavailable.

![The Ports tab with View open and Group by set to Project. Snowshift has three ports across two processes. Each port shows its own stop status.](images/ports-grouped.png)

Group headers are read-only. Select a port to schedule or stop its process. The action affects every port on that process, including any hidden by a filter.

## Scheduling

A schedule applies to the **whole process**, including any ports hidden by filters. Check the owner, PID and affected ports before confirming. The [local service](service.md) keeps enforcing saved deadlines after you close the app or dashboard.

**No limit** leaves the process alone. **Lease** counts whole minutes or hours from confirmation, from 1m through 8760h. **Curfew** resolves the next future local HH:MM once, rejects clock gaps and uses the first future occurrence in a repeated hour. Deadlines are absolute and include sleep. A new schedule replaces the previous one. Release removes it without sending a signal.

The following commands affect **real processes**. Run one at a time from the repository root. In the extracted package, use `./lightkeeper` instead of `./build/lightkeeper`.

```sh
./build/lightkeeper lease 5173 45m
./build/lightkeeper at 5173 18:00
./build/lightkeeper release 5173
./build/lightkeeper stop 5173
```

A port is only a lookup key. For shared ports choose `--target ID` from `ls --json`. Unattended lease, at and stop require both `--target ID` and `--yes`. They authorize **all** current endpoints of that process. A timeout can mean the service already committed. Refresh before deciding again.

Exit codes are 0 success, 1 runtime failure, 2 bad input, 3 missing or ambiguous owner, 4 protected or stale, and 5 service unavailable.

## Safety and scope

The Go service reads listening sockets using the system lsof and enriches each PID with Darwin process metadata. Git HEAD is read directly. Command summaries use a short allowlist and omit arguments. Observability depends on macOS permissions. System processes, databases, other users, ambiguous shared sockets and unverified runtimes are read-only. The initial eligibility list covers recognized local Node server.js, server.cjs and server.mjs entry points, Vite, Next dev and Python http.server. A wrapper, renamed process, path with spaces or supervisor may prevent recognition. Detection works independently of eligibility.

The service checks the boot session, UID, PID, microsecond start time, executable path, working context, eligibility, revision and complete endpoint set. It persists a delivery marker before one SIGTERM to the verified positive PID. It never escalates, stops groups or follows replacements. There is a small race between final verification and PID signaling. Processes can ignore SIGTERM or restart under supervision. Lightkeeper checks for exit for up to five seconds.
