#!/bin/sh
# Test the extracted archive without registering a background job.
set -eu
tmp=$(mktemp -d /tmp/lightkeeper-package.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
ditto -x -k build/Lightkeeper.zip "$tmp"
for doc in LICENSE THIRD_PARTY_NOTICES.md CONTRIBUTING.md SECURITY.md AGENTS.md; do
  cmp "$doc" "$tmp/Lightkeeper/$doc"
done
cd "$tmp/Lightkeeper"
for notice in LICENSE THIRD_PARTY_NOTICES.md; do
  test -s "$notice"
  cmp "$notice" "Lightkeeper.app/Contents/Resources/$notice"
done
plutil -lint Lightkeeper.app/Contents/Info.plist
codesign --verify --deep --strict Lightkeeper.app
test -s Lightkeeper.app/Contents/Resources/Lightkeeper.icns
test -x Lightkeeper.app/Contents/MacOS/Lightkeeper
test -x Lightkeeper.app/Contents/Helpers/lightkeeper
cmp lightkeeper Lightkeeper.app/Contents/Helpers/lightkeeper
Lightkeeper.app/Contents/Helpers/lightkeeper --demo projects --json | grep -q snowshift
./lightkeeper --demo inspect 5173 | grep -q 'feat/hollow-crown'
unset LIGHTKEEPER_HOME PORTSIDE_HOME XDG_CONFIG_HOME GIT_CONFIG_GLOBAL
unset CODEX_HOME CLAUDE_CONFIG_DIR COPILOT_HOME
export HOME="$tmp/test user"
mkdir "$HOME"
# Use the extracted helper and CLI interchangeably against an isolated home.
export HOME="$(cd "$HOME" && pwd -P)"
helper=Lightkeeper.app/Contents/Helpers/lightkeeper
# File commands share path-only preferences, independent of the service.
printf '%s\n' 'fixture-private-value' > "$HOME/.npmrc"
custom="$HOME/custom config"
printf '%s\n' 'fixture-private-value' > "$custom"
./lightkeeper files add "$custom" --json | grep -Fq "$HOME/.npmrc"
"$helper" files --json | grep -Fq "$custom"
if "$helper" files --json | grep -q 'fixture-private-value'; then exit 1; fi
if ./lightkeeper --demo files add "$custom" >/dev/null 2>&1; then exit 1; fi
"$helper" files remove "$custom" --json >/dev/null
if ./lightkeeper files | grep -Fq "$custom"; then exit 1; fi
cmp "$HOME/.npmrc" "$custom"
# Create through the same request as the app and manage it from the CLI.
skill="$HOME/.agents/skills/code-review/SKILL.md"
./lightkeeper files templates | grep -q shared-skill
if ./lightkeeper --demo files create shared-skill code-review >/dev/null 2>&1; then exit 1; fi
if ./lightkeeper --read-only files create shared-skill code-review >/dev/null 2>&1; then exit 1; fi
"$helper" files library --json create shared-skill code-review | grep -Fq "\"created\":\"$skill\""
test -s "$skill"
./lightkeeper files pin "$skill" >/dev/null
./lightkeeper files ai | grep -Fq '★ Shared Skills'
printf '%s\n' 'fixture-private-value' > "$skill"
if ./lightkeeper files create shared-skill code-review >/dev/null 2>&1; then exit 1; fi
cmp "$HOME/.npmrc" "$skill"
if "$helper" files library --json | grep -q 'fixture-private-value'; then exit 1; fi
./lightkeeper files create codex-instructions >/dev/null
test -f "$HOME/.codex/AGENTS.md"
if "$helper" files templates | grep -q codex-instructions; then exit 1; fi
parent="$HOME/unusual path/team/department"
repo="$parent/test-project"
"$helper" folders index | grep -q 'Indexed 0'
mkdir -p "$repo"
git init -q "$repo"
mkdir -p "$HOME/.config/git" "$repo/.claude"
printf '%s\n' '**/.claude/settings.local.json' > "$HOME/.config/git/ignore"
touch "$repo/.claude/settings.local.json"
"$helper" git details "$repo" --json | grep -q '"files":\[\]'
if "$helper" git fetch "$repo" origin "$tmp/other" >/dev/null 2>&1; then exit 1; fi
# A refresh uses the cached index until an explicit rescan.
before=$(./lightkeeper projects --json)
case "$before" in *"$repo"*) exit 1 ;; esac
./lightkeeper rescan | grep -q 'Indexed 1'
"$helper" projects --json | grep -Fq "$repo"
"$helper" folders exclude "$parent" | grep -q "Excluded folders"
after=$(./lightkeeper projects --json)
case "$after" in *"$repo"*) exit 1 ;; esac
./lightkeeper folders include "$parent"
./lightkeeper projects --json | grep -Fq "$repo"
./lightkeeper pin "$repo"
./lightkeeper hide "$repo"
"$helper" rescan
for view in projects git; do
  visible=$("$helper" "$view" --json)
  case "$visible" in *"$repo"*) exit 1 ;; esac
  "$helper" "$view" --show-hidden --json | grep -Fq "$repo"
done
"$helper" projects --json --workspace | grep -Fq '"hidden":["'"$repo"'"]'
./lightkeeper folders hide "$parent" | grep -q 'Hidden folders'
"$helper" unhide "$repo"
"$helper" rescan
for view in projects git; do
  visible=$(./lightkeeper "$view" --json)
  case "$visible" in *"$repo"*) exit 1 ;; esac
  "$helper" "$view" --show-hidden --json | grep -Fq "$repo"
done
"$helper" projects --json --workspace | grep -Fq '"hiddenFolders":["'"$parent"'"]'
"$helper" folders unhide "$parent"
./lightkeeper projects --json | grep -Fq "$repo"
./lightkeeper folders remove "$HOME"
./lightkeeper folders add "$parent" | grep -Fq "$parent"
./lightkeeper folders remove "$parent"
./lightkeeper projects --json | grep -Fq "$repo"
./lightkeeper unpin "$repo"
./lightkeeper folders reset | grep -q Automatic
test -d "$repo/.git"
cat >"$tmp/launchctl" <<'STUB'
#!/bin/sh
case "$1" in
  bootstrap) plutil -lint "$3" && touch "$HOME/registered" ;;
  print) test -f "$HOME/registered" ;;
  bootout) rm "$HOME/registered" ;;
  *) exit 1 ;;
esac
STUB
chmod +x "$tmp/launchctl"
export PATH="$tmp:/bin:/usr/bin"
test "$(command -v launchctl)" = "$tmp/launchctl"
sh service.sh enable
test -f "$HOME/registered"
dest="$HOME/Library/Application Support/Lightkeeper/lightkeeper"
cmp lightkeeper "$dest"
sh service.sh disable
test ! -f "$HOME/registered"
sh service.sh enable
sh service.sh uninstall
test ! -f "$HOME/registered"
test ! -f "$dest"
echo "Archive and isolated installation checks passed (launchctl stub)"
