#!/usr/bin/env bash
set -euo pipefail

repo=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
out=${1:-"$repo/bin"}
mkdir -p -- "$out"
out=$(cd -- "$out" && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cd -- "$repo"

GOMAXPROCS=${GOMAXPROCS:-2} GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go build -mod=readonly -p=2 -trimpath -o "$work/papiliovpn-node" ./cmd/node
install -m 0755 scripts/install.sh "$work/install.sh"
install -m 0644 deploy/papiliovpn-node.service "$work/papiliovpn-node.service"
install -m 0644 deploy/papiliovpn-node-connector.service "$work/papiliovpn-node-connector.service"
install -m 0644 deploy/papiliovpn-maint.{path,service} "$work/"
install -m 0644 internal/grpcapi/nodev1/{host,maint}.proto "$work/"

archive=papiliovpn-node-linux-amd64.tar.gz
tar -czf "$out/$archive" -C "$work" papiliovpn-node papiliovpn-node.service papiliovpn-node-connector.service \
  papiliovpn-maint.path papiliovpn-maint.service install.sh host.proto maint.proto
cd -- "$out"
sha256sum "$archive" > "$archive.sha256"
version=$("$work/papiliovpn-node" -version)
sed "s/^release_version='' .*/release_version='$version'/" "$repo/scripts/bootstrap.sh" > papiliovpn-node-linux-amd64-install.sh
chmod 0755 papiliovpn-node-linux-amd64-install.sh
sha256sum papiliovpn-node-linux-amd64-install.sh > papiliovpn-node-linux-amd64-install.sh.sha256
printf '%s\n' "$out/$archive"
