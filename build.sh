#!/bin/sh
# Usage: ./build.sh [linux|windows|all]. Pure Go: no C compiler or Node.js needed.
set -eu
cd "$(dirname "$0")"
target=${1:-all}

# Go is often installed outside the default PATH, and sudo resets PATH.
if ! command -v go >/dev/null; then
	home=$HOME
	[ -z "${SUDO_USER:-}" ] || home=$(getent passwd "$SUDO_USER" | cut -d: -f6)
	for dir in /usr/local/go/bin "$home/go/bin" "$home/Softwares/go/bin"; do
		if [ -x "$dir/go" ]; then
			PATH=$PATH:$dir
			break
		fi
	done
fi
command -v go >/dev/null || {
	echo "Go 1.26 or newer is required. Install it from https://go.dev/dl/ or add it to PATH." >&2
	exit 1
}

case $target in linux|all)
	CGO_ENABLED=0 GOOS=linux go build -tags purego,gtk3,production -ldflags="-s -w" -o bin/kbdlight-gui .
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o bin/kbdlight ./cmd/kbdlight
esac
case $target in windows|all)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags production -ldflags="-s -w -H windowsgui" -o bin/kbdlight-gui.exe .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/kbdlight.exe ./cmd/kbdlight
esac
