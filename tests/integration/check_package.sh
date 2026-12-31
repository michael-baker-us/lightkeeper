#!/bin/sh
# Test the extracted archive without registering a background job.
set -eu
tmp=$(mktemp -d /tmp/portside-package.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
ditto -x -k build/Portside.zip "$tmp"
cd "$tmp/Portside"
plutil -lint Portside.app/Contents/Info.plist
test -x Portside.app/Contents/MacOS/Portside
test -x Portside.app/Contents/Helpers/portside
cmp portside Portside.app/Contents/Helpers/portside
Portside.app/Contents/Helpers/portside --demo projects --json | grep -q snowshift
./portside --demo inspect 5173 | grep -q 'feat/hollow-crown'
unset PORTSIDE_HOME XDG_CONFIG_HOME GIT_CONFIG_GLOBAL
export HOME="$tmp/test user"
mkdir "$HOME"
# Use the extracted helper and CLI interchangeably against an isolated home.
export HOME="$(cd "$HOME" && pwd -P)"
helper=Portside.app/Contents/Helpers/portside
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
before=$(./portside projects --json)
case "$before" in *"$repo"*) exit 1 ;; esac
./portside rescan | grep -q 'Indexed 1'
"$helper" projects --json | grep -Fq "$repo"
"$helper" folders exclude "$parent" | grep -q "Excluded folders"
after=$(./portside projects --json)
case "$after" in *"$repo"*) exit 1 ;; esac
./portside folders include "$parent"
./portside projects --json | grep -Fq "$repo"
./portside pin "$repo"
./portside hide "$repo"
"$helper" rescan
for view in projects git; do
  visible=$("$helper" "$view" --json)
  case "$visible" in *"$repo"*) exit 1 ;; esac
  "$helper" "$view" --show-hidden --json | grep -Fq "$repo"
done
"$helper" projects --json --workspace | grep -Fq '"hidden":["'"$repo"'"]'
./portside folders hide "$parent" | grep -q 'Hidden folders'
"$helper" unhide "$repo"
"$helper" rescan
for view in projects git; do
  visible=$(./portside "$view" --json)
  case "$visible" in *"$repo"*) exit 1 ;; esac
  "$helper" "$view" --show-hidden --json | grep -Fq "$repo"
done
"$helper" projects --json --workspace | grep -Fq '"hiddenFolders":["'"$parent"'"]'
"$helper" folders unhide "$parent"
./portside projects --json | grep -Fq "$repo"
./portside folders remove "$HOME"
./portside folders add "$parent" | grep -Fq "$parent"
./portside folders remove "$parent"
./portside projects --json | grep -Fq "$repo"
./portside unpin "$repo"
./portside folders reset | grep -q Automatic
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
dest="$HOME/Library/Application Support/Portside/portside"
cmp portside "$dest"
sh service.sh disable
test ! -f "$HOME/registered"
sh service.sh enable
sh service.sh uninstall
test ! -f "$HOME/registered"
test ! -f "$dest"
echo "Archive and isolated installation checks passed (launchctl stub)"
