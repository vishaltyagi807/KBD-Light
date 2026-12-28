# Runs as root through pkexec. Usage: sh -c "$(this file)" kbdlight driver|permissions|openrgb
# For "driver", the driver sources arrive as a tar archive on stdin, so that no
# other program can change them between being sent and being compiled.
# Exit codes: 3 unsupported system, 4 key enrolment needed (password on stdout).
set -eu
PATH=${KBD_PATH:-/usr/sbin:/usr/bin:/sbin:/bin}
ROOT=${KBD_ROOT:-}
NAME=hp-rgb-lighting
VERSION=2.8.2
kernel=$(uname -r)
has() { command -v "$1" >/dev/null 2>&1; }

permissions() {
	group=$(id -gn "${PKEXEC_UID:-0}")
	mkdir -p "$ROOT/etc/udev/rules.d"
	cat >"$ROOT/etc/udev/rules.d/60-kbdlight.rules" <<RULE
# Lets the KbdLight user control keyboard backlight LEDs.
ACTION=="add", SUBSYSTEM=="leds", KERNEL=="*kbd*backlight*", RUN+="/bin/sh -c 'for f in brightness multi_intensity; do [ -e /sys%p/\$\$f ] && chgrp $group /sys%p/\$\$f && chmod g+w /sys%p/\$\$f; done'"
RULE
	udevadm control --reload
	udevadm trigger -s leds -c add
	udevadm settle
}

build_tools() {
	if has dkms && has make && has gcc && [ -e "$ROOT/lib/modules/$kernel/build" ]; then
		return
	fi
	if has apt-get; then
		apt-get update >&2
		apt-get install -y dkms build-essential mokutil "linux-headers-$kernel" >&2
	elif has dnf; then
		dnf install -y dkms gcc make mokutil "kernel-devel-$kernel" >&2
	elif has pacman; then
		base=$(cat "$ROOT/usr/lib/modules/$kernel/pkgbase" 2>/dev/null || echo linux)
		pacman -S --needed --noconfirm dkms base-devel "$base-headers" >&2
	elif has zypper; then
		zypper -n install dkms gcc make mokutil kernel-default-devel >&2
	else
		echo "No supported package manager (apt, dnf, pacman or zypper)." >&2
		exit 3
	fi
}

driver() {
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	tar -xf - -C "$tmp"
	build_tools
	src=$ROOT/usr/src/$NAME-$VERSION
	mkdir -p "$src"
	cp "$tmp"/* "$src/"
	[ -n "$(dkms status -m $NAME -v $VERSION)" ] || dkms add -m $NAME -v $VERSION >&2
	dkms install -m $NAME -v $VERSION -k "$kernel" --force >&2
	mkdir -p "$ROOT/etc/modules-load.d"
	echo $NAME >"$ROOT/etc/modules-load.d/$NAME.conf"
	permissions
	if modprobe $NAME; then
		permissions
		return
	fi
	# Secure Boot refuses modules signed by a key the firmware does not know.
	has mokutil && mokutil --sb-state 2>/dev/null | grep -q "SecureBoot enabled" || exit 1
	for key in "$ROOT/var/lib/shim-signed/mok/MOK.der" "$ROOT/var/lib/dkms/mok.pub"; do
		[ -e "$key" ] || continue
		state=$(mokutil --test-key "$key" 2>/dev/null || true)
		case $state in
		*"already enrolled"*) exit 1 ;;
		*"enrollment request"*) mokutil --revoke-import >&2 ;;
		esac
		# Digits only: the enrolment screen assumes a US keyboard.
		password=$(od -An -N4 -tu4 /dev/urandom | tr -dc 0-9)
		password=$(printf '%08d' "$password" | tail -c 8)
		printf '%s\n%s\n' "$password" "$password" | mokutil --import "$key" >&2
		echo "$password"
		exit 4
	done
	exit 1
}

# Loads the given drivers until one provides a keyboard backlight. Names come
# from the fixed catalogue in KbdLight.
kernel_driver() {
	for module in "$@"; do
		modprobe "$module" >&2 || continue
		udevadm settle
		for led in "$ROOT"/sys/class/leds/*kbd*backlight*; do
			[ -e "$led" ] || continue
			mkdir -p "$ROOT/etc/modules-load.d"
			echo "$module" >"$ROOT/etc/modules-load.d/kbdlight-$module.conf"
			permissions
			return 0
		done
	done
	exit 5
}

openrgb() {
	if has apt-get; then
		apt-get install -y openrgb >&2
	elif has dnf; then
		dnf install -y openrgb >&2
	elif has pacman; then
		pacman -S --needed --noconfirm openrgb >&2
	elif has zypper; then
		zypper -n install OpenRGB >&2
	else
		exit 3
	fi
}

case ${1:-} in
driver | permissions | openrgb) "$1" ;;
kernel)
	shift
	kernel_driver "$@"
	;;
*) exit 2 ;;
esac
