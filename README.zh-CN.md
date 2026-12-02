<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img alt="PapilioVPN Node" src="assets/banner-light.png" width="100%">
  </picture>
</p>

<h1 align="center">PapilioVPN Node</h1>

<p align="center" lang="zh-CN">在 Linux 上通过 HTTP 和 gRPC 观察正在运行的 Xray。</p>

<p align="center">
  <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
  <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
  <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
  <strong lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</strong>
</p>

<p align="center">
  <a href="#quick-start">快速开始</a> ·
  <a href="#capabilities">功能</a> ·
  <a href="#management">管理 API</a> ·
  <a href="#benchmarks">基准测试</a> ·
  <a href="#development">开发</a>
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

<a name="quick-start"></a>

## 快速开始

此分支是 `2.0.0-alpha.1` 重写版，不包含安装程序或引擎生命周期管理。上一个可安装版本请参见 [v1.7.1](https://github.com/PapilioVPN/node/tree/v1.7.1)。

```bash
go build -o node ./cmd/node
./node --version
./node check-config --config config.yml
./node serve --config config.yml
```

<a name="capabilities"></a>
<a name="current-capabilities"></a>

## 功能

| 模块 | 已验证操作 |
| --- | --- |
| **主机** | 通过 `GetSystemStats` 获取 CPU、内存、网络计数器和引擎运行时间。 |
| **Xray** | 通过 `GetBackendStats` 和 `GetStats` 获取现有 Xray 进程的运行和流量统计。 |

<a name="management"></a>

[HTTP 和 gRPC 配置与操作](docs/host.md)

<a name="benchmarks"></a>

## 基准测试

[v1.7.1 基准测试存档](https://github.com/PapilioVPN/node/tree/v1.7.1/benchmarks) 描述的是上一版本，而不是此重写版本。

<a name="development"></a>

## 开发

运行 `go test -race ./...` 和 `go vet ./...`。请参阅[贡献指南](CONTRIBUTING.md)。

## 许可证

PapilioVPN Node 采用 [GNU 通用公共许可证第 3 版](LICENSE)。

<sub>“WireGuard” and the “WireGuard” logo are registered trademarks of Jason A. Donenfeld. OpenVPN® is a registered trademark of OpenVPN Inc. <a href="assets/engines/README.md">标志来源</a></sub>
