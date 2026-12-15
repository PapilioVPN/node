<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Node">
  </picture>
  <h1>PapilioVPN Node</h1>
  <p lang="en">The main PapilioVPN node for host operations and installation of selected engine components.</p>
  <p><a href="CONTRIBUTING.md">Contributing</a> · <strong lang="en">English</strong> · <a href="README.fa.md" lang="fa">فارسی</a> · <a href="README.ru.md" lang="ru">Русский</a> · <a href="README.zh-CN.md" lang="zh-CN">简体中文</a></p>
</div>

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
