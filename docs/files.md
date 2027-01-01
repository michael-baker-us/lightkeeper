[Lightkeeper](../README.md)

# Developer files

Open **Files** in the menu bar or desktop window. Files start grouped by **Tool** and sorted by **Name** (A–Z). **Detected** lists common configuration files that exist on your Mac. **Added** shows shortcuts you saved. Use **Configs** for files outside AI Tools. Search by filename, type, tool or path. Press **⌘R** to check again.

<img src="images/menu-files.png" width="394" alt="Files sorted by name and grouped by source, with an added .env.local file and five detected configs.">

Hover over a file and click the pin or choose **Pin** from its context menu. **Pinned** includes both detected and added files. Pins stay first for every sort. Groups containing pins come first, with pinned files at the top of each group. Pins follow the listed path, including symlinks. Unpinning keeps the shortcut and the file.

Each row shows the file size and time since its last modification. Hover for the exact byte count and timestamp. For a symlink, both refer to its target. Choose **Size ↓** to see the largest files first. Choose **Modified ↓** for newest first. Missing timestamps stay last within each set of pinned or unpinned files.

Open **View** to sort by **Name**, **Folder**, **Tool**, **Source**, **Modified** or **Size**. Headings sort by their own names. **Sort by** orders the files within each group and omits the grouping field. For example, with **Group by → Folder**, `kit2` comes before `kit10` even if `kit10` contains `alpha.txt`. The arrow reverses both levels. If you group by the current sort field, Files switches to **Name**. Changing groups restores the previous sort unless you choose another field.

Use **Group by** to switch to **Folder** or **Source**. **Source** separates added files from detected ones. Choose **None** for a flat list. Click a heading to toggle one group. The double chevron expands or collapses all groups across Projects, Ports and Files in both Mac views for the session.

- **+ Add → Add existing files…** opens a picker with hidden files visible. Select one or more files, including project-specific settings or files outside your home folder.
- Click a row to edit in VS Code when installed. Lightkeeper otherwise tries Cursor, Zed, Sublime Text and TextEdit in that order. Right-click or use **…** to choose an installed editor, reveal the file in Finder or copy its path.
- **Remove from list** forgets an added shortcut and leaves the file on disk. If you move a file, the old shortcut shows **Unavailable**. Add its new location and remove the old entry.

## Automatic discovery

Lightkeeper checks known paths when you open Files or refresh it. It stores custom paths in `files.json` in the [local data directory](service.md). It checks file metadata without reading file contents or running developer tools. Directory searches are limited to the AI rule and skill folders below.

| Tool | Examples |
| --- | --- |
| npm | `~/.npmrc`, `/opt/homebrew/etc/npmrc`, `/usr/local/etc/npmrc`, `~/.npm-global/etc/npmrc` |
| Git, GitHub CLI and SSH | `~/.gitconfig`, `~/.config/git/ignore`, `~/.config/gh/config.yml`, `~/.ssh/config` |
| Shells | `~/.zshrc`, `~/.zprofile`, `~/.bashrc`, `~/.config/fish/config.fish` |
| Development tools | `~/.yarnrc.yml`, `~/.nvmrc`, `~/.tool-versions`, `~/.cargo/config.toml`, `~/.gradle/gradle.properties` |
| Infrastructure | `~/.docker/config.json`, `~/.kube/config`, `~/.aws/config` |
| Editors | `~/.editorconfig`, `~/.vimrc`, `~/.config/nvim/init.lua`, VS Code user settings and keybindings |

npm has separate [user and global configuration files](https://docs.npmjs.com/cli/v11/configuring-npm/npmrc/). Lightkeeper also checks absolute paths from `NPM_CONFIG_USERCONFIG`, `NPM_CONFIG_GLOBALCONFIG`, `NPM_CONFIG_PREFIX` and `NVM_BIN` when available. A Finder launch may lack shell variables. Use **+ Add → Add existing files…** for custom installation paths.

## AI Tools

Choose **Files → AI Tools** to see global instructions, settings, rules and skills already on your Mac. Click a file to edit it. With **Group by → Tool**, each tool’s skills have a collapsible heading. Skills show their folder names. Links to the same skill appear once under **Shared Skills**.

<img src="images/menu-ai-tools.png" width="394" alt="AI Tools in the menu bar with a pinned code-review skill, global instructions, rules and settings.">

To create a file, choose **+ Add → [tool]**, select a template and check the destination. For rules and skills, enter a name like `code-review`. **Create & open** opens the new file in your editor. Fill in the description and instructions for a new skill. Lightkeeper never overwrites an existing file.

| Tool | Locations Lightkeeper checks |
| --- | --- |
| Shared skills | `~/.agents/skills/*/SKILL.md` |
| [Claude Code](https://code.claude.com/docs/en/memory) | `~/.claude/` — `CLAUDE.md`, `settings.json`, `rules/**/*.md`, [skills](https://code.claude.com/docs/en/skills) |
| [Codex](https://developers.openai.com/codex/guides/agents-md/) | `~/.codex/` — `AGENTS.md`, `AGENTS.override.md`, `config.toml`, `rules/**/*.rules`, skills. Use [shared skills](https://developers.openai.com/codex/skills/) for personal skills. |
| [GitHub Copilot](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-custom-instructions) | `~/.copilot/` — `copilot-instructions.md`, `instructions/**/*.instructions.md`, `settings.json`, `config.json`, [skills](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-skills) |
| Cursor | `~/.cursor/` — `cli-config.json`, `rules/**/*.mdc`, skills |
| [Gemini CLI](https://geminicli.com/docs/cli/gemini-md/) | `~/.gemini/` — `GEMINI.md`, `settings.json`, [skills](https://geminicli.com/docs/cli/skills/) |

Each tool’s skills use `skills/<name>/SKILL.md`. Lightkeeper skips hidden folders and skill assets. It checks up to 2,048 entries per rule or skill root and up to six levels below a rule folder. It honors absolute paths in `CODEX_HOME`, `CLAUDE_CONFIG_DIR` and `COPILOT_HOME` when available. There is no background scan.

## CLI

In the [terminal dashboard](cli.md#developer-files), press **Shift+Tab** from Ports to browse Files. The CLI and app share your added files without requiring the port service. From the repository root, replace the sample paths with existing files.

```sh
./build/lightkeeper files
./build/lightkeeper files --json
./build/lightkeeper files ai
./build/lightkeeper files templates
./build/lightkeeper files create codex-instructions
./build/lightkeeper files create shared-skill code-review
./build/lightkeeper files add ~/.config/example/config.toml ./local.env
./build/lightkeeper files remove ./local.env
```
