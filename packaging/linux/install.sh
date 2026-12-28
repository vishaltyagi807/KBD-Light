#!/bin/sh
# Installs KbdLight for the current user. No root needed: the app asks for your
# password itself if your keyboard needs a driver.
set -eu
cd "$(dirname "$0")"
[ "$(id -u)" != 0 ] || { echo "Run without sudo." >&2; exit 1; }
data=${XDG_DATA_HOME:-$HOME/.local/share}
bin=$HOME/.local/bin
install -Dm755 -t "$bin" kbdlight kbdlight-gui
install -Dm644 -t "$data/icons/hicolor/256x256/apps" kbdlight.png
mkdir -p "$data/applications"
sed "s|^Exec=.*|Exec=\"$bin/kbdlight-gui\"|" kbdlight.desktop >"$data/applications/kbdlight.desktop"
if ! /sbin/ldconfig -p | grep -q libwebkit2gtk-4.1; then
	echo "Also install WebKitGTK 4.1: webkit2gtk4.1 (Fedora), webkit2gtk-4.1 (Arch)." >&2
fi
echo "Installed. Open KbdLight from your app menu."
