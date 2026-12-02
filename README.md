<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img alt="PapilioVPN Node" src="assets/banner-light.png" width="100%">
  </picture>
</p>

<h1 align="center">PapilioVPN Node</h1>

<p align="center" lang="en">Linux Node for observing an existing Xray process over HTTP and gRPC.</p>

<p align="center">
  <strong lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</strong> ·
  <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
  <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
  <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#capabilities">Capabilities</a> ·
  <a href="#management">Management APIs</a> ·
  <a href="#benchmarks">Benchmarks</a> ·
  <a href="#development">Development</a>
</p>

<p align="center">
  <a href="https://xtls.github.io/en/"><img src="assets/engines/xray.png" height="34" alt="Xray"></a>
  &nbsp;&nbsp;
  <a href="https://www.wireguard.com/"><img src="assets/engines/wireguard.svg" width="128" alt="WireGuard"></a>
  &nbsp;&nbsp;
  <a href="https://openvpn.net/community-docs/openvpn-project/"><img src="assets/engines/openvpn.png" height="34" alt="OpenVPN"></a>
  &nbsp;&nbsp;
  <a href="https://hysteria.network/"><img src="assets/engines/hysteria.svg" height="34" alt="Hysteria 2"></a>
</p>

## Quick start

This branch is the `2.0.0-alpha.1` rebuild. It does not include an installer or engine lifecycle management. For the previous installable release, use [v1.7.1](https://github.com/PapilioVPN/node/tree/v1.7.1).

```bash
go build -o node ./cmd/node
./node --version
./node check-config --config config.yml
./node serve --config config.yml
```

<a name="capabilities"></a>
<a name="current-capabilities"></a>

## Capabilities

| Owner | Verified operations |
| --- | --- |
| **Host** | CPU, RAM and network counters with engine uptime via `GetSystemStats`. |
| **Xray** | Runtime and traffic statistics for an existing Xray process via `GetBackendStats` and `GetStats`. |

<a name="management"></a>

[HTTP and gRPC setup and operations](docs/host.md)

<a name="benchmarks"></a>

## Benchmarks

The [v1.7.1 benchmark archive](https://github.com/PapilioVPN/node/tree/v1.7.1/benchmarks) describes the previous release, not this rebuild.

<a name="development"></a>

## Development

Run `go test -race ./...` and `go vet ./...`. See the [contribution guide](CONTRIBUTING.md).

## License

PapilioVPN Node is licensed under the [GNU General Public License version 3](LICENSE).

<sub>“WireGuard” and the “WireGuard” logo are registered trademarks of Jason A. Donenfeld. OpenVPN® is a registered trademark of OpenVPN Inc. <a href="assets/engines/README.md">Upstream artwork</a></sub>
