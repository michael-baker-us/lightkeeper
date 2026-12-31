[Lightkeeper](../README.md)

# Developer files

Open **Files** in the menu bar or desktop window. Files are grouped by **Tool** by default. **Detected** lists common configuration files that exist on your Mac. **Added** shows shortcuts you saved. Search by filename, tool or path. Press **⌘R** to check again.

<img src="images/menu-files.png" width="394" alt="Files sorted by name and grouped by source, with an added .env.local file and five detected configs.">

Open **View** to sort by **Name**, **Folder**, **Tool** or **Source**. The arrow changes the direction for both groups and files. Groups follow the sort value of their first file, even when collapsed. For example, sorting by **Name** puts the tool with the alphabetically first filename at the top in ascending order. **Default** orders headings alphabetically and keeps the original file order within each group.

Use **Group by** to switch to **Folder** or **Source**. **Source** separates added files from detected ones. Choose **None** for a flat list. Click a heading to toggle one group. The double chevron expands or collapses all groups across Projects, Ports and Files in both Mac views for the session.

- **Add files…** opens a picker with hidden files visible. Select one or more files, including project-specific settings or files outside your home folder.
- Click a row to edit in VS Code when installed. Lightkeeper otherwise tries Cursor, Zed, Sublime Text and TextEdit in that order. Right-click or use **…** to choose an installed editor, reveal the file in Finder or copy its path.
- **Remove from list** forgets an added shortcut and leaves the file on disk. If you move a file, the old shortcut shows **Unavailable**. Add its new location and remove the old entry.

## Automatic discovery

Lightkeeper checks known paths when you open Files or refresh it. It stores custom paths in `files.json` in the [local data directory](service.md). It checks file metadata without reading configuration contents, running developer tools or scanning directory trees.

| Tool | Examples |
| --- | --- |
| npm | `~/.npmrc`, `/opt/homebrew/etc/npmrc`, `/usr/local/etc/npmrc`, `~/.npm-global/etc/npmrc` |
| Git, GitHub CLI and SSH | `~/.gitconfig`, `~/.config/git/ignore`, `~/.config/gh/config.yml`, `~/.ssh/config` |
| Shells | `~/.zshrc`, `~/.zprofile`, `~/.bashrc`, `~/.config/fish/config.fish` |
| Development tools | `~/.yarnrc.yml`, `~/.nvmrc`, `~/.tool-versions`, `~/.cargo/config.toml`, `~/.gradle/gradle.properties` |
| Infrastructure | `~/.docker/config.json`, `~/.kube/config`, `~/.aws/config` |
| Editors | `~/.editorconfig`, `~/.vimrc`, `~/.config/nvim/init.lua`, VS Code user settings and keybindings |

npm has separate [user and global configuration files](https://docs.npmjs.com/cli/v11/configuring-npm/npmrc/). Lightkeeper also checks absolute paths from `NPM_CONFIG_USERCONFIG`, `NPM_CONFIG_GLOBALCONFIG`, `NPM_CONFIG_PREFIX` and `NVM_BIN` when available. A Finder launch may lack shell variables. Use **Add files…** for custom installation paths.

## CLI

In the [terminal dashboard](cli.md#developer-files), press **Shift+Tab** from Ports to browse Files. The CLI and app share your added files without requiring the port service. From the repository root, replace the sample paths with existing files.

```sh
./build/lightkeeper files
./build/lightkeeper files --json
./build/lightkeeper files add ~/.config/example/config.toml ./local.env
./build/lightkeeper files remove ./local.env
```
