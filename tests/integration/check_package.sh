#!/bin/sh
# Test the extracted archive without registering a background job.
set -eu
tmp=$(mktemp -d /tmp/portside-package.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
ditto -x -k build/Portside.zip "$tmp"
cd "$tmp/Portside"
plutil -lint Portside.app/Contents/Info.plist
test -x Portside.app/Contents/MacOS/Portside
./portside --demo inspect 5173 | grep -q 'feat/hollow-crown'
unset PORTSIDE_HOME
export HOME="$tmp/test user"
mkdir "$HOME"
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
