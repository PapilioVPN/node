# Install Main Node

Download the Linux amd64 archive and checksum from a
[Main Node release](https://github.com/PapilioVPN/node/releases), or build
them from source.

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
