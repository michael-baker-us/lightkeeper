[Lightkeeper](../README.md)

# Projects and Git

Open **Projects** in the menu bar or desktop window, or press **Tab** in the [terminal dashboard](cli.md#project-keys). Projects are grouped by parent folder by default. Select a project to see its branch, Git changes and listening ports. Select a listener to inspect it in **Ports**. You can also open the project folder in Finder, Terminal or VS Code.

<img src="images/menu-projects.png" width="394" alt="Projects grouped by parent folder in the menu bar, with filters for running, changed and pinned projects.">

| Filter | Projects shown |
| --- | --- |
| All | Visible projects, including idle repositories |
| Running | Projects with visible listening ports |
| Changed | Repositories with staged, modified, untracked or conflicted files |
| Pinned | Bookmarked worktrees |

Open **Projects → View** in the menu bar or desktop window. The default sort is **Changes ↓**, which puts projects with the most local Git changes first within each folder. You can also sort by Name, Folder, Branch, Ports (count), Memory, Last activity (latest commit time) or whether a project has active ports (**Running first** or **Idle first**). Use **Group by** to switch from Folder to Activity, Branch, Git status or None for a flat list.

**Sort by** orders projects within each group. Grouping by Folder or Branch hides that sort field. Activity hides **Running first** and **Idle first** because it already separates running and idle projects. Last activity still sorts by commit time. When the selected sort is hidden, Projects uses Name and restores your previous sort when available unless you choose a new one.

Folder headings sort by full path (Z–A by default) and branches by name. In ascending order, Activity starts with running projects and Git status starts with conflicts. The arrow reverses both headings and rows. Pinned items and groups stay first. Missing values stay last within each set of pinned or unpinned rows.

Click a heading to toggle one group. The double chevron expands or collapses all groups across Projects, Ports and Files in both Mac views for the session. Search and filters reveal matching rows. Each tab keeps its own sort and grouping choices.

## Project size

Open a project and click **Calculate** beside **Folder size**, or press **z** on a project in the terminal. Use the circular arrow or **z** again to recalculate. The last result stays in memory for this session. Opening or refreshing Projects never starts a size scan.

The total sums logical file sizes, including `.git`, dependencies, ignored files and build output. It skips symbolic links and counts hard-linked files once. Actual disk usage can differ. An unreadable entry or the 20-second time limit makes the result **partial**.

## Inspect a repository

Select a project in the desktop window to see its Git status and running ports side by side with the list. The menu bar and narrow windows expand details inline. Hover over a row’s timestamp for the date and time. **Edited** shows the newest modification time among regular files in local Git changes. This can include changes made by tools. **Commit** shows the most recent commit on the current branch.

Lightkeeper checks up to 128 changed paths per project on refresh. It skips deleted files and symlinks. For larger change sets or when no edit time is available, the row shows the commit age if known. Expand **Changed files** for individual modification times. For recent commits first within each group, choose **View → Sort by → Last activity** and the down arrow.

![Projects grouped by Git status. Snowshift is two commits ahead with two modified files, one untracked file and a server on port 5173.](images/projects-git.png)

- **↑** counts commits ahead of the local upstream ref. **↓** counts commits behind. Both together indicate diverging branches. A dashed circle means there is no upstream. Click the branch name in the inspector to copy it.
- Open **Changed files** for the file list and additions and deletions. Totals cover net tracked text edits against HEAD. Binary files, unresolved conflicts and untracked content are excluded from line totals. Before the first commit only staged lines count. The summary and expanded list count individual files, including untracked files inside new folders. The bar includes staged and unstaged edits to the same file in both categories.
- **M** means modified, **A** added, **D** deleted, **R** renamed, **?** untracked and **!** conflicted. Two letters indicate both index and working tree changes. Click an available file to open it in VS Code.
- Expand **Last commit** for the six most recent commits. Lightkeeper loads the file list and history together on request, with a four-second limit. Refresh to clear cached details.
- **GitHub** or **GitLab** opens the repository page for recognized remotes. **Fetch…** asks before contacting the displayed remote and updating its remote-tracking branches. It leaves local branches and the working tree alone. Fetch supports standard HTTPS, SSH and absolute local paths. It runs noninteractively with a 25-second timeout. For custom transports, credentials or an unknown SSH host, use Git in Terminal and refresh Projects.

## Refresh Git status

Use **⌘R** or the refresh arrow in Projects to update Git status on Mac. In the terminal dashboard press **r**. For scripts, `lightkeeper git --json` checks all visible repositories. The quick `lightkeeper projects` report skips status checks on idle, unpinned repositories and marks them with `—` or `git.pending` in JSON.

The bundled CLI reads status on demand via the system Git executable. There is no background Git poll or automatic fetch. Ahead and behind counts compare against locally stored upstream refs. Lightkeeper honors Git’s global ignore file (normally `~/.config/git/ignore`), including `XDG_CONFIG_HOME` and `core.excludesFile` overrides. Only the resolved ignore path is passed to the isolated status check. Counts follow `git status --porcelain -uall --ignore-submodules=all`. A file with both staged and unstaged changes counts once in the total.

The status check skips worktrees with local external clean filters or custom working directories, limits output to 1 MiB per command and times out after 1.5 seconds per worktree or 5 seconds overall. The ordinary port scan continues to read only branch metadata.

## Project discovery

Lightkeeper includes projects with visible listening ports anywhere on your Mac. It uses the Git root when available and otherwise uses the working directory of an unprotected process.

On first launch, the Mac app and live dashboard look for Git worktrees throughout your home folder in the background. The read-only dashboard waits until you open Projects. Lightkeeper caches paths in the owner-only file `~/.portside/worktrees-v1.json`. Opening Projects checks the saved paths and reads Git status for visible worktrees. Discovery never runs on a timer.

Use **Folders** (the folder-plus icon in the menu bar) in Projects.

- **Rescan projects** finds new or moved repositories. A regular refresh reuses the cache.
- **Add project…** pins one Git worktree anywhere, including on an external drive.
- **Exclusions → Exclude folder…** skips a directory and its subfolders. Choose an excluded path to include it again. Running and pinned projects remain eligible.
- **Search locations** lets you add or remove whole directory trees. Changes to locations or exclusions rebuild the index on the next workspace load. Upgrades preserve custom lists, including an empty list. Choose **Use home folder only** to restore the default search location.

Lightkeeper skips `~/Library`, hidden directories including Trash, symlinks, cloud-only placeholders, inaccessible folders, and common app bundles, dependencies, caches and build output. It stops at a Git worktree, except for a home folder that tracks dotfiles. Discovery supports up to 4,096 worktrees. If a scan exceeds the limit, exclude large folders and rescan. The previous complete index stays on disk.

## Hide or pin projects

**Hide a folder** using the eye icon on a folder heading in **Projects → View → Group by → Folder**, or right-click the heading and choose **Hide folder**. You can also use **Folders → Hide folder…** without grouping. This hides current and future projects in the entire subtree, including pins and running projects. Click the eye beside the hidden count to reveal them temporarily. Use the eye on the folder heading or **Folders → Hidden folders** to restore a folder. Separately hidden projects and subfolders stay hidden.

To hide a project, right-click it and choose **Hide project**, or expand it and click **Hide**. The app, dashboard and both CLI reports share this preference. Click the eye button beside the hidden count to include hidden projects temporarily. Choose **Unhide** to restore one permanently. Hiding applies to the worktree path and leaves pins, files, ports and schedules alone. The protected port filter is independent.

Hover over a worktree and click the pin, or right-click and choose **Pin**. The **Pinned** filter shows your visible bookmarks. Project pins are independent of port and file pins. Pinned worktrees stay first with any sort. In grouped views, groups containing visible pins come first and pins lead each group. The menu, window and CLI share up to 64 pins in `~/.portside/projects.json`. **Unpin** removes only that bookmark. Active and automatically discovered projects stay listed unless hidden. Linked worktrees are separate projects. Memory counts each process once across its ports.

## Project commands

Run these examples individually from the repository root. In the extracted package, replace `./build/lightkeeper` with `./lightkeeper`.

```sh
./build/lightkeeper projects
./build/lightkeeper projects size . --json  # Bytes, file count and partial flag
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

The CLI also supports `lightkeeper git fetch PATH REMOTE DESTINATION --yes`. Use the exact `status.remote.name` and `status.remote.destination` from `git details PATH --json` after reviewing the destination. Lightkeeper rechecks the configured remote before fetching.
