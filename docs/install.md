# Install Main Node

Download the Linux amd64 archive and checksum from a
[Main Node release](https://github.com/PapilioVPN/node/releases), or build
them from source.

The standalone installer downloads and checks the archive for its release.
Run it on a Linux amd64 host with systemd. To install Main Node and all
three supported engine packages, pass their names to the installer:

```sh
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -fsSL https://github.com/PapilioVPN/node/releases/download/v2.1.0/papiliovpn-node-linux-amd64-install.sh -o "$f" && sudo bash "$f" xray wireguard openvpn)
```

Pass `--upgrade` before the engine names to replace an installed Main Node.
Pass `--archive PATH` to the standalone installer to use a local archive
and its accompanying `.sha256` file.

Build the Linux amd64 package from the repository root with the Go toolchain
declared in `go.mod`.

```sh
./scripts/package.sh
cd bin
sha256sum -c papiliovpn-node-linux-amd64.tar.gz.sha256
install_dir="$(mktemp -d)"
tar -xzf papiliovpn-node-linux-amd64.tar.gz -C "$install_dir"
sudo bash "$install_dir/install.sh"
```

The packaged installer starts `papiliovpn-node.service` on a systemd host
with `curl` and `flock`, then waits for a ready host sample. Run the new
package's installer with `--upgrade` to replace Main Node. A failed
activation restores the previous service files and running state. The
service uses `/run/papiliovpn-node/host.sock` for HTTP and
`/run/papiliovpn-node/host-grpc.sock` for gRPC. Both sockets are in a
directory restricted to its owner. See the [Bridge guide](bridge.md).

## Install the health connector

For Core API enrollment, put the one-time token in a private file and pass
it to the packaged installer. This installs Main Node, provisions the
connector's credentials and enables the connector unit before installing
the selected engines.

```sh
sudo bash "$install_dir/install.sh" --enroll https://panel.example.net /run/node-enrollment.token xray wireguard
```

Use `--api-ca CA_FILE` after the token file if the Core API HTTPS listener
uses a private CA. The host generates its private key locally. Enrollment
creates `/etc/papiliovpn-node/connector/` and sets the registered port on the
connector listener. Protect the token file and remove it after activation.
Use `papiliovpn-node enroll --help` to provision credentials in a fresh
directory for manual service setup or planned certificate replacement.

The optional connector is part of the Main Node binary built from this
source. It accepts a Worker certificate issued by the configured client CA
and relays the `Health`, `Info` and `Stats` RPCs to Main Node's private gRPC socket.

Put the connector certificate chain, private key and Worker CA bundle
in `/etc/papiliovpn-node/connector/` as `server.pem`, `server.key` and
`worker-ca.pem`. Make the files readable by the service owner and restrict
the private key to that owner. The server certificate must identify the
DNS name or IP address Core API records for the connector.

The packaged connector unit defaults to `127.0.0.1:9443`. Set
`PAPILIOVPN_CONNECTOR_LISTEN` in `/etc/papiliovpn-node/connector.env` to
the desired management address and port. Install and start the unit from
the extracted package.

```sh
sudo install -m 0644 "$install_dir/papiliovpn-node-connector.service" /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now papiliovpn-node-connector.service
```

For a manual deployment, run `papiliovpn-node connector --help` for the
certificate and socket flags. Run it as the owner of the private Node
socket. The unit for the default systemd installation uses the same UID
as Main Node with its Linux capabilities removed.
Restart the connector after replacing its certificate files.

## Enable remote maintenance

Install or upgrade with `--maintenance` to enable `papiliovpn-maint.path`.
The path unit starts a separate oneshot service when a request enters the
queue. The service persists its result even when an upgrade restarts Main
Node and the connector.

Set `PAPILIOVPN_MAINT_CLIENT_SHA256` in
`/etc/papiliovpn-node/connector.env` to the SHA-256 fingerprint of the
Worker's leaf certificate in DER form. The certificate must also pass the
connector's normal client CA check. Reload the connector after changing
the pin.

```sh
openssl x509 -in worker.pem -outform DER | sha256sum
```

Stage approved files on the host as regular files named by their lowercase
SHA-256 digests under `/var/lib/papiliovpn-node/maint/assets/`. The directory
is private to its owner. The API accepts digests, and the executor verifies
the bytes before applying them. For geodata, stage both files. For an Xray
binary or Main Node archive, stage the single verified release artifact.
The Main Node archive also requires the expected executable version.

## Engine installation

Run the binary with the engines you want on this host. Select one or more
of `xray`, `wireguard` and `openvpn`.

```sh
sudo papiliovpn-node install xray wireguard
```

You can also pass the same engine names to the packaged host installer. The
binary uses the published Linux amd64 v1.0.0 installers and their matching
archives. It verifies the pinned SHA-256 digests before delegating the
Docker and Compose setup to each engine's installer. A supported release
that already answers on its local socket is reused. Pass `--replace` to
explicitly apply the pinned version over a different managed release.
The engine installer handles the switch and its native rollback.

For offline installation, put the `*-install.sh` and `*.tar.gz` assets for
the selected engines in one directory and pass `--bundle-dir` before the
engine names. Each installer receives a local archive with the correct
checksum file. Docker and Compose must already be available for a fully
offline installation.

```sh
sudo papiliovpn-node install --bundle-dir /srv/papilio-bundles xray openvpn
```

The command writes a JSON array with one result per selected engine to
stdout. Progress and diagnostics go to stderr. Outcomes are `installed`,
`already_current`, `repaired`, `replaced`, `failed` and `cancelled`. A successful install is verified
against the release marker and the engine's management response. An
installation can leave the actual tunnel core stopped until its own
configuration is supplied. Independent engines retain their own results
if another engine fails. The command exits nonzero on any failed or
cancelled item.

The default parent directory is `/opt`. Use `--engine-dir` on both the
installer command and the daemon if you use a different absolute parent.
Engine installers use separate child directories and keep their own logs.

## Update Xray components

Use a managed Xray installation with its tunnel runtime stopped. Main Node
verifies the supplied SHA-256 digests and applies read-only bind mounts to
the existing Xray Node container. The engine Node version and image stay
the same. An existing operator Compose override is applied alongside the
managed component file.

```sh
sudo papiliovpn-node update-xray --core /srv/xray --core-sha256 "$xray_sha"
sudo papiliovpn-node update-xray   --geoip /srv/geoip.dat --geoip-sha256 "$geoip_sha"   --geosite /srv/geosite.dat --geosite-sha256 "$geosite_sha"
```

The command returns the observed Xray and Node versions and the selected
file digests. It verifies the container mounts and tests a config using
the selected geodata entries through the released Xray Bridge and Xray Node's native validator. If
activation or validation fails, Main Node reapplies and verifies the
previous file selection. The `install` workflow reapplies that selection
when repairing or replacing the managed Xray package.

## Apply a tunnel GeoIP policy

Use the [GeoIP policy commands](geoip.md) to block a destination IP group
on selected WireGuard and OpenVPN tunnels.
