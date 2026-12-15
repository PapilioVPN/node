#!/usr/bin/env bash
set -euo pipefail

archive=$(realpath -- "${1:?pass the distribution tarball}")
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
mkdir "$work/package"
tar -xzf "$archive" -C "$work/package"
source_version=$(papiliovpn-node -version)
next_version="$source_version-ci"
invalid_version="$source_version-failure"
socket=/run/papiliovpn-node/host.sock
asset_dir=/var/lib/papiliovpn-node/maint/assets

build_bundle() {
  tar -czf "$work/test.tar.gz" -C "$work/package" \
    papiliovpn-node{,.service,-connector.service} papiliovpn-maint.{path,service} install.sh {host,maint}.proto
  local digest
  digest=$(sha256sum "$work/test.tar.gz" | cut -d' ' -f1)
  sudo install -m 0600 "$work/test.tar.gz" "$asset_dir/$digest"
  printf '%s\n' "$digest"
}

call() {
  sudo curl --disable -fsS --noproxy '*' --max-time 2 --unix-socket "$socket" "$@"
}

submit() {
  local id=$1 digest=$2 version=$3
  jq -nc --arg id "$id" --arg digest "$digest" --arg version "$version" \
    '{id:$id,kind:"node",bundle:$digest,version:$version}' |
    call -H 'Content-Type: application/json' --data-binary @- http://localhost/v1/maintenance
}

await_state() {
  local id=$1 state=$2 export_file=$3
  for ((attempt=0; attempt<80; ++attempt)); do
    if call "http://localhost/v1/maintenance/$id" >"$export_file" 2>/dev/null &&
      jq -e --arg state "$state" '.state == $state' "$export_file" >/dev/null; then
      return
    fi
    sleep .25
  done
  sudo journalctl -u papiliovpn-maint.service -u papiliovpn-node.service --no-pager -n 100 >&2
  return 1
}

CGO_ENABLED=0 go build -mod=readonly -p=2 -trimpath -ldflags "-X main.version=$next_version" \
  -o "$work/package/papiliovpn-node" ./cmd/node
id=$(openssl rand -hex 16)
digest=$(build_bundle)
submit "$id" "$digest" "$next_version" | jq -e '.state == "queued"'
await_state "$id" succeeded "$work/success.json"
jq -e --arg version "$next_version" --arg digest "$digest" \
  '.result.node_version == $version and .result.sha256.bundle == $digest' "$work/success.json"
submit "$id" "$digest" "$next_version" | jq -e '.state == "succeeded"'

cat >"$work/package/papiliovpn-node" <<EOF
#!/bin/sh
if [ "\$1" = -version ]; then echo "$invalid_version"; exit 0; fi
exit 1
EOF
chmod 0755 "$work/package/papiliovpn-node"
id=$(openssl rand -hex 16)
digest=$(build_bundle)
submit "$id" "$digest" "$invalid_version" | jq -e '.state == "queued"'
await_state "$id" failed "$work/failure.json"
test "$(papiliovpn-node -version)" = "$next_version"
call http://localhost/v1/host/health | jq -e --arg version "$next_version" '.ready and .node_version == $version'
