#!/usr/bin/env bash
set -euo pipefail

release_version='' # Set when packaging a release.
version=$release_version
archive=''
while (( $# )); do
  case "$1" in
    --version) version=${2:?pass a Node version}; shift 2 ;;
    --archive) archive=$(realpath -- "${2:?pass a release archive}"); shift 2 ;;
    *) break ;;
  esac
done

if [[ $(uname -s)/$(uname -m) != Linux/x86_64 ]]; then
  echo 'The Main Node package requires Linux amd64.' >&2
  exit 1
fi
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
asset=papiliovpn-node-linux-amd64.tar.gz
if [[ -z "$archive" ]]; then
  [[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || {
    echo 'Pass --version for an unpackaged installer.' >&2
    exit 1
  }
  base="https://github.com/PapilioVPN/node/releases/download/v$version"
  curl --disable -fsSL --proto '=https' --proto-redir '=https' --retry 2 --max-time 180 \
    "$base/$asset" -o "$work/$asset"
  curl --disable -fsSL --proto '=https' --proto-redir '=https' --retry 2 --max-time 30 \
    "$base/$asset.sha256" -o "$work/$asset.sha256"
else
  cp -- "$archive" "$work/$asset"
  cp -- "$archive.sha256" "$work/$asset.sha256"
fi
(
  cd -- "$work"
  read -r digest _ < "$asset.sha256"
  [[ $digest =~ ^[a-fA-F0-9]{64}$ ]]
  printf '%s  %s\n' "$digest" "$asset" | sha256sum --strict -c -
  tar -xzf "$asset"
)
bash "$work/install.sh" "$@"
