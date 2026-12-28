#!/bin/sh
# Builds the installers in dist/: a .deb, and a Windows Setup.exe if NSIS
# (makensis) is available. Set MAKENSIS to use a copy that is not on PATH.
set -eu
cd "$(dirname "$0")"
VERSION=${VERSION:-1.4.0}
./build.sh
mkdir -p dist
pkg=$(mktemp -d)
trap 'rm -rf "$pkg"' EXIT
chmod 755 "$pkg"

driver=$pkg/usr/src/hp-rgb-lighting-2.8.2
doc=$pkg/usr/share/doc/kbdlight
install -Dm755 -t "$pkg/usr/bin" bin/kbdlight bin/kbdlight-gui
install -Dm644 -t "$pkg/usr/share/icons/hicolor/256x256/apps" packaging/linux/kbdlight.png
install -Dm644 -t "$pkg/usr/share/applications" packaging/linux/kbdlight.desktop
install -Dm644 -t "$pkg/usr/lib/udev/rules.d" packaging/linux/60-kbdlight.rules
install -Dm644 -t "$driver" third_party/hp-rgb-lighting/hp-rgb-lighting.c \
	third_party/hp-rgb-lighting/Makefile third_party/hp-rgb-lighting/dkms.conf
install -Dm644 third_party/hp-rgb-lighting/LICENSE "$doc/hp-rgb-lighting.LICENSE"
install -Dm755 -t "$pkg/DEBIAN" packaging/linux/deb/postinst packaging/linux/deb/prerm
sed "s/@VERSION@/$VERSION/" packaging/linux/deb/control >"$pkg/DEBIAN/control"
dpkg-deb --root-owner-group --build "$pkg" "dist/kbdlight_${VERSION}_amd64.deb"

stage=$(mktemp -d)
tarball=$stage/kbdlight-$VERSION
mkdir -p "$tarball"
cp bin/kbdlight bin/kbdlight-gui packaging/linux/kbdlight.png packaging/linux/kbdlight.desktop packaging/linux/install.sh "$tarball/"
cp third_party/hp-rgb-lighting/LICENSE "$tarball/hp-rgb-lighting.LICENSE"
tar -C "$stage" -czf "dist/kbdlight-$VERSION-linux-amd64.tar.gz" "kbdlight-$VERSION"
rm -rf "$stage"

MAKENSIS=${MAKENSIS:-makensis}
if command -v "$MAKENSIS" >/dev/null; then
	"$MAKENSIS" -V2 -DROOT="$PWD" -DVERSION="$VERSION" packaging/windows/installer.nsi
else
	echo "makensis not found: skipped the Windows installer (install the nsis package)." >&2
fi
