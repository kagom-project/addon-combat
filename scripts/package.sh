#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export GOWORK=off GOOS=linux GOARCH=amd64 CGO_ENABLED=0
version="${1:-1.0.0}"
damage="${2:-40}"
case "$version" in *[!0-9.]*) echo 'invalid runtime version' >&2; exit 1 ;; esac
case "$damage" in *[!0-9]*) echo 'invalid damage' >&2; exit 1 ;; esac
mkdir -p dist
stage="$(mktemp -d)"
trap 'rm -f "$stage/combat" "$stage/manifest.json"; rmdir "$stage"' EXIT
go build -trimpath -ldflags "-X main.version=$version -X main.damage=$damage" -o "$stage/combat" ./cmd/combat
checksum="$(sha256sum "$stage/combat" | cut -d ' ' -f 1)"
printf '{"addonId":"combat","version":"%s","protocolVersion":"2","os":"linux","arch":"amd64","executable":"combat","sha256":"%s","actions":["combat.attack"],"capabilities":["stats.read","stats.adjust"]}
' "$version" "$checksum" > "$stage/manifest.json"
archive="$PWD/dist/combat-linux-amd64-$version.zip"
if [ -e "$archive" ]; then echo "archive already exists: $archive" >&2; exit 1; fi
(cd "$stage" && zip -q -j "$archive" combat manifest.json)
printf '%s
' "$archive"
