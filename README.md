<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Node">
  </picture>
  <h1>PapilioVPN Node</h1>
  <p lang="en">The main PapilioVPN node for host operations and installation of selected engine components.</p>
  <p align="center">
    <strong lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</strong> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Install

Install Main Node on Linux amd64 with systemd. Add engine names after the command to install them with Main Node.

```sh
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -fsSL https://github.com/PapilioVPN/node/releases/download/v2.1.0/papiliovpn-node-linux-amd64-install.sh -o "$f" && sudo bash "$f")
```

See the [installation guide](docs/install.md) for enrollment, offline installation and maintenance.

## Quickstart

Build with Go 1.27.3 or newer on Linux. Start Main Node with its socket in a private directory.

```sh
go build -o bin/node ./cmd/node
runtime_dir="$(mktemp -d)"
printf '%s\n' "$runtime_dir"
bin/node -socket "$runtime_dir/host.sock"
```

In a second terminal, set `runtime_dir` to the printed path and read the host sample.

```sh
curl --unix-socket "$runtime_dir/host.sock" http://localhost/v1/host/stats
```

After the first sample, the response contains `"sample_available": true`. See
[host statistics and inventory](docs/host-stats.md) for field definitions
and units. Use [the install guide](docs/install.md) to build the service
package and install the Xray, WireGuard or OpenVPN components you select.

## License

[GNU General Public License version 3](LICENSE)
