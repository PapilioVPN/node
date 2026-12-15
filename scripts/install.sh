#!/usr/bin/env bash
set -euo pipefail

src=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
binary=/usr/local/bin/papiliovpn-node
service=papiliovpn-node.service
unit=/etc/systemd/system/$service
socket=/run/papiliovpn-node/host.sock
upgrade=false
enrollment=()
if [[ ${1:-} == --upgrade ]]; then
  upgrade=true
  shift
fi
if [[ ${1:-} == --enroll ]]; then
  if (( $# < 3 )); then
    echo 'Use --enroll HTTPS_API_URL TOKEN_FILE before the engine names.' >&2
    exit 1
  fi
  enrollment=(--api "$2" --token-file "$3")
  shift 3
  if [[ ${1:-} == --api-ca ]]; then
    if (( $# < 2 )); then
      echo 'Use --api-ca CA_FILE for a private Core API HTTPS CA.' >&2
      exit 1
    fi
    enrollment+=(--api-ca "$2")
    shift 2
  fi
fi

if (( EUID != 0 )); then
  echo 'Run the Main Node installer with root privileges.' >&2
  exit 1
fi
if [[ $(uname -s)/$(uname -m) != Linux/x86_64 || ! -d /run/systemd/system ]]; then
  echo 'The service installer requires a Linux amd64 host running systemd.' >&2
  exit 1
fi
if [[ ! -f "$src/papiliovpn-node" || ! -f "$src/$service" ]]; then
  echo 'Extract the Main Node package before running the installer.' >&2
  exit 1
fi
connector_unit=papiliovpn-node-connector.service
if (( ${#enrollment[@]} > 0 )) && [[ ! -f "$src/$connector_unit" ]]; then
  echo 'The Main Node package is missing the connector unit.' >&2
  exit 1
fi
if ! command -v curl >/dev/null || ! command -v flock >/dev/null; then
  echo 'The service installer requires curl and flock.' >&2
  exit 1
fi
exec 9>/run/lock/papiliovpn-main-node.lock
flock -n 9

check_file() {
  local source=$1 destination=$2
  if [[ -L "$destination" || ( -e "$destination" && ! -f "$destination" ) ]]; then
    echo "Expected a regular file at $destination." >&2
    exit 1
  fi
  if [[ $upgrade == false && -e "$destination" ]] && ! cmp -s -- "$source" "$destination"; then
    echo "A different installation owns $destination. Use --upgrade to replace it." >&2
    exit 1
  fi
}

check_file "$src/papiliovpn-node" "$binary"
check_file "$src/$service" "$unit"
active=false
enabled=false
if systemctl is-active --quiet "$service"; then active=true; fi
if systemctl is-enabled --quiet "$service"; then enabled=true; fi
backup=$(mktemp -d)
pending=''
changed=false
service_touched=false

restore_file() {
  local destination=$1 saved="$backup/${1##*/}"
  if [[ -f "$saved" ]]; then
    pending=$(mktemp -- "${destination}.XXXXXXXX")
    cp -p -- "$saved" "$pending"
    mv -T -- "$pending" "$destination"
    pending=''
  else
    rm -f -- "$destination"
  fi
}

finish() {
  local status=$?
  trap - EXIT
  if [[ -n "$pending" ]]; then rm -f -- "$pending"; fi
  if (( status != 0 )) && [[ $changed == true || $service_touched == true ]]; then
    set +e
    echo 'Main Node failed readiness. Restoring the previous installation.' >&2
    systemctl stop "$service" >&2
    if [[ $enabled == false ]]; then systemctl disable "$service" >&2; fi
    if [[ $changed == true ]]; then
      restore_file "$binary"
      restore_file "$unit"
    fi
    systemctl daemon-reload >&2
    if [[ $active == true ]]; then systemctl start "$service" >&2; fi
  fi
  rm -rf -- "$backup"
  exit "$status"
}
trap finish EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

save_and_install() {
  local source=$1 destination=$2 mode=$3
  if ! cmp -s -- "$source" "$destination"; then
    pending=$(mktemp -- "${destination}.XXXXXXXX")
    install -m "$mode" -- "$source" "$pending"
    changed=true
    mv -T -- "$pending" "$destination"
    pending=''
  fi
}

for destination in "$binary" "$unit"; do
  if [[ -f "$destination" ]]; then
    cp -p -- "$destination" "$backup/${destination##*/}"
  fi
done
save_and_install "$src/papiliovpn-node" "$binary" 0755
save_and_install "$src/$service" "$unit" 0644
systemctl daemon-reload >&2
service_touched=true
systemctl enable "$service" >&2
if [[ $active == true && $changed == true ]]; then
  systemctl restart "$service" >&2
else
  systemctl start "$service" >&2
fi

ready=false
for (( attempt=0; attempt<12; ++attempt )); do
  if curl --disable --fail --silent --noproxy '*' --max-time 1 --unix-socket "$socket" \
      http://localhost/v1/host/health >/dev/null; then
    ready=true
    break
  fi
  sleep 0.5
done
if [[ $ready == false ]]; then
  echo 'Main Node did not return a ready host sample.' >&2
  exit 1
fi

trap - EXIT INT TERM
rm -rf -- "$backup"
exec 9>&-
if (( ${#enrollment[@]} > 0 )); then
  "$binary" enroll "${enrollment[@]}"
  install -m 0644 "$src/$connector_unit" "/etc/systemd/system/$connector_unit"
  systemctl daemon-reload >&2
  systemctl enable --now "$connector_unit" >&2
fi
if (( $# > 0 )); then
  exec "$binary" install "$@"
fi
"$binary" -version
