# Install local Xray binaries

`node install-xray` uses two local Linux executables supplied by the operator.
It checks both against trusted SHA-256 digests and installs the pair into a new
directory. It does not import an engine, execute an artifact, download anything,
or start a service.

Build Node with Go 1.26.11 or newer. Supply the verified executables for the
destination system and obtain the expected digests from their trusted source.
Use an absolute destination inside an existing directory you control.

```sh
go build -o bin/node ./cmd/node
bin/node --version
bin/node install-xray \
  --dest "${HOME}/xray-install-1" \
  --xray-node /absolute/path/to/xray-node \
  --xray-node-sha256 "$XRAY_NODE_SHA256" \
  --xray /absolute/path/to/xray \
  --xray-sha256 "$XRAY_SHA256"
```

The digests are 64 hexadecimal characters. They describe the executable files,
not an archive containing them. On success stdout contains one JSON object with
the absolute paths under `xray_node` and `xray`. Each executable is accessible
to the installing user only. After installation, the installed Xray Node accepts
its own `--xray`, `--config`, `--id` and `--socket` arguments.

An existing destination is rejected rather than overwritten. Copy and hash
verification are a single pass per input, bounded to 128 MiB per artifact.
Final paths under `bin/` become visible together only once both copies are
verified. Failed requests attempt to remove their own staging and reservation.
This is not a power-loss durability guarantee. Abrupt termination before
publication can leave the reserved directory without `bin/`. Check that no
installation is in progress before removing it yourself or choosing a fresh
destination.

Verified on Linux amd64 with Xray Node 0.1.0-alpha.2 and official Xray v26.11.9,
including actual traffic via the installed pair. Binary provenance and
compatibility are separate from digest checking. No service activation, remote
installation, upgrade, host networking or management listener is implemented.
