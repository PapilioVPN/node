<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img alt="PapilioVPN Node" src="assets/banner-light.png" width="100%">
  </picture>
</p>

<h1 align="center">PapilioVPN Node</h1>

<p align="center" lang="ru">Наблюдение за работающим Xray на Linux через HTTP и gRPC.</p>

<p align="center">
  <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
  <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
  <strong lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</strong> ·
  <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
</p>

<p align="center">
  <a href="#quick-start">Быстрый старт</a> ·
  <a href="#capabilities">Возможности</a> ·
  <a href="#management">API управления</a> ·
  <a href="#benchmarks">Бенчмарки</a> ·
  <a href="#development">Разработка</a>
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

## Быстрый старт

Эта ветка содержит переработанную версию `2.0.0-alpha.2` без установщика и управления жизненным циклом движков. Предыдущий установочный выпуск доступен в [v1.7.1](https://github.com/PapilioVPN/node/tree/v1.7.1).

```bash
go build -o node ./cmd/node
./node --version
./node check-config --config config.yml
./node serve --config config.yml
```

<a name="capabilities"></a>
<a name="current-capabilities"></a>

## Возможности

| Область | Проверенные операции |
| --- | --- |
| **Хост** | CPU, память и сетевые счётчики вместе со временем работы движка через `GetSystemStats`. |
| **Xray** | Метрики процесса и счётчики трафика работающего Xray через `GetBackendStats` и `GetStats`. |

<a name="management"></a>

[Настройка и операции HTTP и gRPC](docs/host.md)

<a name="benchmarks"></a>

## Бенчмарки

[Архив тестов v1.7.1](https://github.com/PapilioVPN/node/tree/v1.7.1/benchmarks) относится к предыдущему выпуску, а не к этой ветке.

<a name="development"></a>

## Разработка

Запустите `go test -race ./...` и `go vet ./...`. См. [руководство для участников](CONTRIBUTING.md).

## Лицензия

PapilioVPN Node распространяется по [GNU General Public License версии 3](LICENSE).

<sub>“WireGuard” and the “WireGuard” logo are registered trademarks of Jason A. Donenfeld. OpenVPN® is a registered trademark of OpenVPN Inc. <a href="assets/engines/README.md">Источники логотипов</a></sub>
