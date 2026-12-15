#!/usr/bin/env bash
set -euo pipefail

src=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
binary=/usr/local/bin/papiliovpn-node
service=papiliovpn-node.service
unit=/etc/systemd/system/$service
socket=/run/papiliovpn-node/host.sock
upgrade=false
maintenance=false
expected=''
enrollment=()
while (( $# )); do
  case "$1" in
    --upgrade) upgrade=true; shift ;;
    --maintenance) maintenance=true; shift ;;
    --expect-version)
      expected=${2:?expected Node version is required}
      [[ $expected =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || exit 1
      shift 2 ;;
    *) break ;;
  esac
done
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
connector_path=/etc/systemd/system/$connector_unit
maint_path=/etc/systemd/system/papiliovpn-maint.path
maint_unit=/etc/systemd/system/papiliovpn-maint.service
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
destinations=("$binary" "$unit")
if [[ -f "$connector_path" || ${#enrollment[@]} -gt 0 ]]; then
  check_file "$src/$connector_unit" "$connector_path"
  destinations+=("$connector_path")
fi
if [[ -f "$maint_path" || $maintenance == true ]]; then
  check_file "$src/papiliovpn-maint.path" "$maint_path"
  check_file "$src/papiliovpn-maint.service" "$maint_unit"
  destinations+=("$maint_path" "$maint_unit")
fi
active=false
enabled=false
connector_active=false
previous_version=''
if systemctl is-active --quiet "$service"; then active=true; fi
if systemctl is-enabled --quiet "$service"; then enabled=true; fi
if systemctl is-active --quiet "$connector_unit"; then connector_active=true; fi
if [[ $active == true && -x "$binary" ]]; then
  previous_version=$("$binary" -version)
fi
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

wait_ready() {
  local expected_version=$1 sample attempt
  for (( attempt=0; attempt<12; ++attempt )); do
    if sample=$(curl --disable --fail --silent --noproxy '*' --max-time 1 --unix-socket "$socket" \
        http://localhost/v1/host/health) &&
        [[ -z "$expected_version" || $sample == *"\"node_version\":\"$expected_version\""* ]] &&
        { [[ $connector_active == false ]] || systemctl is-active --quiet "$connector_unit"; }; then
      return 0
    fi
    sleep 0.5
  done
  return 1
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
      for destination in "${destinations[@]}"; do restore_file "$destination"; done
    fi
    systemctl daemon-reload >&2
    systemctl reset-failed "$service" >&2
    if [[ $active == true ]]; then systemctl start "$service" >&2; fi
    if [[ $connector_active == true ]]; then
      systemctl reset-failed "$connector_unit" >&2
      systemctl start "$connector_unit" >&2
    fi
    if [[ $active == true ]] && ! wait_ready "$previous_version"; then
      echo 'The restored Main Node did not return a ready host sample.' >&2
      status=70
    fi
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

for destination in "${destinations[@]}"; do
  if [[ -f "$destination" ]]; then
    cp -p -- "$destination" "$backup/${destination##*/}"
  fi
done
for destination in "${destinations[@]}"; do
  mode=0644
  if [[ $destination == "$binary" ]]; then mode=0755; fi
  save_and_install "$src/${destination##*/}" "$destination" "$mode"
done
if [[ $maintenance == true ]]; then
  "$binary" maint prepare
  # Opening the maintenance queue is part of daemon startup.
  changed=true
fi
systemctl daemon-reload >&2
service_touched=true
systemctl enable "$service" >&2
if [[ $active == true && $changed == true ]]; then
  systemctl restart "$service" >&2
else
  systemctl start "$service" >&2
fi

if ! wait_ready "$expected"; then
  echo 'Main Node did not return a ready host sample.' >&2
  exit 1
fi

trap - EXIT INT TERM
rm -rf -- "$backup"
exec 9>&-
if (( ${#enrollment[@]} > 0 )); then
  "$binary" enroll "${enrollment[@]}"
  systemctl enable --now "$connector_unit" >&2
fi
if [[ $maintenance == true ]]; then
  systemctl enable --now papiliovpn-maint.path >&2
fi
if (( $# > 0 )); then
  exec "$binary" install "$@"
fi
"$binary" -version
