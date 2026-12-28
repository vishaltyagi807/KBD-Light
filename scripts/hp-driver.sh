#!/bin/sh
# Installs the community hp-rgb-lighting kernel driver for HP Omen/Victus
# keyboards. Run it again after any reboot it asks for.
#   sudo ./scripts/hp-driver.sh            install and load
#   sudo ./scripts/hp-driver.sh uninstall  remove everything it installed
set -eu

REPO=https://github.com/omenspace/hp-rgb-lighting
COMMIT=dffd47e1e4301ed4e636628225e7dec70eea1135 # the reviewed revision
NAME=hp-rgb-lighting
VERSION=2.8.2
SRC=/usr/src/$NAME-$VERSION
KEY=/var/lib/shim-signed/mok/MOK.der
AUTOLOAD=/etc/modules-load.d/$NAME.conf
RULES=/etc/udev/rules.d/60-kbdlight.rules
HERE=$(cd "$(dirname "$0")/.." && pwd)

[ "$(id -u)" = 0 ] || { echo "Run with sudo." >&2; exit 1; }

if [ "${1:-}" = uninstall ]; then
	rm -f "$AUTOLOAD" "$RULES"
	modprobe -r $NAME 2>/dev/null || true
	dkms remove -m $NAME -v $VERSION --all 2>/dev/null || true
	rm -rf "$SRC"
	echo "Removed. Build packages and any enrolled signing key were left in place."
	exit 0
fi

apt-get update
apt-get install -y dkms build-essential git "linux-headers-$(uname -r)"

if ! dkms status -m $NAME -v $VERSION -k "$(uname -r)" | grep -q installed; then
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	git clone -q $REPO "$tmp/src"
	git -C "$tmp/src" checkout -q $COMMIT
	dkms remove -m $NAME -v $VERSION --all 2>/dev/null || true
	rm -rf "$SRC"
	mkdir -p "$SRC"
	cp "$tmp/src/dkms.conf" "$tmp/src/Makefile" "$tmp/src/$NAME.c" "$SRC/"
	dkms add -m $NAME -v $VERSION
	dkms install -m $NAME -v $VERSION
fi

install -m 644 "$HERE/packaging/linux/60-kbdlight.rules" "$RULES"
udevadm control --reload

# With Secure Boot the kernel only loads modules signed by an enrolled key.
if mokutil --sb-state | grep -q "SecureBoot enabled" &&
	! mokutil --test-key $KEY 2>/dev/null | grep -q "already enrolled"; then
	echo
	echo "Secure Boot: choose a one-time password for enrolling the signing key."
	mokutil --import $KEY
	echo
	echo "Now reboot. On the blue screen choose: Enroll MOK > Continue > Yes,"
	echo "type that password, then Reboot. Afterwards run this script again."
	exit 0
fi

modprobe $NAME
udevadm settle
if ls -d /sys/class/leds/*kbd*backlight* >/dev/null 2>&1; then
	echo $NAME >"$AUTOLOAD"
	echo "Keyboard lighting is available. Start KbdLight as your normal user."
else
	echo "The driver loaded but found no keyboard lighting. Kernel messages:" >&2
	dmesg | grep -iE 'hp.rgb|keyboard' | tail -15 >&2
	exit 1
fi
