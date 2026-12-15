#!/usr/bin/env bash
set -euo pipefail

archive=$(realpath -- "${1:?pass the Main Node archive}")
name=${archive##*/}
(cd -- "${archive%/*}" && sha256sum --strict -c "$name.sha256")

work=$(mktemp -d)
pid=
cleanup() {
  if [[ -n $pid ]]; then
    kill -TERM "$pid" 2>/dev/null || true
    wait "$pid" || true
  fi
  find "$work" -depth -delete
}
trap cleanup EXIT

tar -xzf "$archive" -C "$work"
test -s "$work/host.proto"
test -s "$work/papiliovpn-node-connector.service"
bash -n "$work/install.sh"
version=$("$work/papiliovpn-node" -version)
test -n "$version"
"$work/papiliovpn-node" -socket "$work/host.sock" -grpc-socket "$work/grpc.sock" \
  -engine-dir "$work/engines" >"$work/node.log" 2>&1 &
pid=$!

for ((attempt=0; attempt<60; attempt++)); do
  if [[ -S "$work/host.sock" && -S "$work/grpc.sock" ]] &&
    curl --disable --fail --silent --noproxy '*' --max-time 1 --unix-socket "$work/host.sock" \
      http://localhost/v1/host/health >"$work/health.json"; then
    break
  fi
  if ! kill -0 "$pid" 2>/dev/null; then break; fi
  sleep .1
done
if ! jq -e --arg version "$version" '.ready and .node_version == $version' "$work/health.json" >/dev/null; then
  cat "$work/node.log" >&2
  exit 1
fi

kill -TERM "$pid"
wait "$pid"
pid=
test ! -S "$work/host.sock"
test ! -S "$work/grpc.sock"
