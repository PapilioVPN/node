#!/usr/bin/env bash
set -euo pipefail

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
socket=/run/papiliovpn-node/host.sock
asset_dir=/var/lib/papiliovpn-node/maint/assets

sudo papiliovpn-node install xray wireguard openvpn >"$work/install.json"
jq -e 'length == 3 and all(.[]; .outcome == "installed" or .outcome == "already_current")' "$work/install.json"

call() {
  sudo curl --disable -fsS --noproxy '*' --max-time 2 --unix-socket "$socket" "$@"
}

xray_container() {
  sudo docker ps -q --filter label=com.docker.compose.project=papiliovpn-xray-node \
    --filter label=com.docker.compose.service=xray-node
}

stage() {
  local digest
  digest=$(sha256sum "$1" | cut -d' ' -f1)
  sudo install -m 0600 "$1" "$asset_dir/$digest"
  printf '%s\n' "$digest"
}

apply() {
  local expected=$1 request=$2 id
  id=$(jq -er .id <<< "$request")
  call -H 'Content-Type: application/json' --data "$request" http://localhost/v1/maintenance |
    jq -e --arg id "$id" '.request.id == $id'
  for ((attempt=0; attempt<100; ++attempt)); do
    if call "http://localhost/v1/maintenance/$id" >"$work/result.json" &&
      jq -e --arg state "$expected" '.state == $state' "$work/result.json" >/dev/null; then
      return
    fi
    sleep .25
  done
  sudo journalctl -u papiliovpn-maint.service --no-pager -n 100 >&2
  return 1
}

call http://localhost/v1/host/engines | jq -e 'length == 3 and all(.[]; .reachable)'
container=$(xray_container)
test -n "$container"
for asset in geoip.dat geosite.dat; do
  sudo docker cp "$container:/usr/local/share/xray/$asset" "$work/$asset"
done
sudo docker cp "$container:/bin/xray" "$work/xray"
sudo chown "$(id -u):$(id -g)" "$work"/{geoip.dat,geosite.dat,xray}
ip=$(stage "$work/geoip.dat")
site=$(stage "$work/geosite.dat")
binary=$(stage "$work/xray")

apply succeeded "$(jq -nc --arg id "$(openssl rand -hex 16)" --arg ip "$ip" --arg site "$site" \
  '{id:$id,kind:"geodata",geoip:$ip,geosite:$site}')"
jq -e --arg ip "$ip" --arg site "$site" \
  '.result.sha256["geoip.dat"] == $ip and .result.sha256["geosite.dat"] == $site and (.result.core_version | length > 0)' \
  "$work/result.json"

apply succeeded "$(jq -nc --arg id "$(openssl rand -hex 16)" --arg binary "$binary" \
  '{id:$id,kind:"xray",binary:$binary}')"
jq -e --arg binary "$binary" '.result.sha256.xray == $binary' "$work/result.json"

printf 'invalid geoip payload\n' >"$work/bad"
bad=$(stage "$work/bad")
apply failed "$(jq -nc --arg id "$(openssl rand -hex 16)" --arg ip "$bad" --arg site "$site" \
  '{id:$id,kind:"geodata",geoip:$ip,geosite:$site}')"
sudo docker cp "$(xray_container):/usr/local/share/xray/geoip.dat" "$work/restored-geoip.dat"
observed=$(sudo sha256sum "$work/restored-geoip.dat" | cut -d' ' -f1)
test "$observed" = "$ip"
