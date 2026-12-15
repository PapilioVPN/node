<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Node">
  </picture>
  <h1>PapilioVPN Node</h1>
  <p lang="zh-CN">PapilioVPN 的主节点，负责主机操作和安装选定的核心组件。</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <strong lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</strong>
  </p>
</div>

## 安装

在使用 systemd 的 Linux amd64 上安装 Main Node。要同时安装核心，请在命令末尾添加核心名称。

```sh
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -fsSL https://github.com/PapilioVPN/node/releases/download/v2.1.0/papiliovpn-node-linux-amd64-install.sh -o "$f" && sudo bash "$f")
```

注册、离线安装和维护请参阅[安装指南](docs/install.md)。

## 快速开始

在 Linux 上使用 Go 1.27.3 或更新版本构建，并将节点套接字放在私有目录中。

```sh
go build -o bin/node ./cmd/node
runtime_dir="$(mktemp -d)"
printf '%s\n' "$runtime_dir"
bin/node -socket "$runtime_dir/host.sock"
```

在另一个终端中，将 `runtime_dir` 设为打印的路径并读取主机统计。

```sh
curl --unix-socket "$runtime_dir/host.sock" http://localhost/v1/host/stats
```

首次采样完成后，响应中的 `sample_available` 为 `true`。字段和单位见[主机统计](docs/host-stats.md)。

## 许可证

[GNU General Public License version 3](LICENSE)
