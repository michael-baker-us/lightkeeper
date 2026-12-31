#!/bin/sh
# Run explicitly, from the checkout or the extracted local release.
set -eu
umask 077
label=local.portside.service
domain="gui/$(id -u)"
agents="$HOME/Library/LaunchAgents"
plist="$agents/$label.plist"
dest="$HOME/Library/Application Support/Lightkeeper"
base=$(CDPATH='' cd "$(dirname "$0")" && pwd)
source="$base/lightkeeper"
if [ ! -x "$source" ]; then source="$base/../build/lightkeeper"; fi
if [ "$(id -u)" = 0 ] || [ -n "${LIGHTKEEPER_HOME:-}" ] || [ -n "${PORTSIDE_HOME:-}" ]; then
  echo "Use the default service directory as a normal user." >&2
  exit 1
fi
stop_service() {
  if launchctl print "$domain/$label" >/dev/null 2>&1; then
    launchctl bootout "$domain/$label"
  fi
}
write_plist() {
  plutil -create xml1 "$1"
  plutil -insert Label -string "$label" "$1"
  plutil -insert ProgramArguments -array "$1"
  plutil -insert ProgramArguments.0 -string "$dest/lightkeeper" "$1"
  plutil -insert ProgramArguments.1 -string daemon "$1"
  plutil -insert RunAtLoad -bool YES "$1"
  plutil -insert KeepAlive -bool YES "$1"
  plutil -insert ThrottleInterval -integer 10 "$1"
  plutil -lint "$1"
}
case "${1:-}" in
  plist) write_plist "$2" ;;
  enable)
    test -x "$source"
    mkdir -p "$agents" "$dest"
    if [ -L "$dest" ] || [ -L "$plist" ]; then exit 1; fi
    if [ -e "$plist" ] || [ -L "$dest/lightkeeper" ]; then
      echo "Lightkeeper is already installed. Uninstall before replacing it." >&2
      exit 1
    fi
    if [ ! -f "$dest/lightkeeper" ]; then install -m 700 "$source" "$dest/lightkeeper"; fi
    write_plist "$plist"
    launchctl bootstrap "$domain" "$plist"
    ;;
  disable) stop_service; rm -f "$plist" ;;
  uninstall) stop_service; rm -f "$plist" "$dest/lightkeeper" ;;
  *) echo "Usage: sh service.sh enable | disable | uninstall" >&2; exit 2 ;;
esac
