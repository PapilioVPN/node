<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Node">
  </picture>
  <h1>PapilioVPN Node</h1>
  <p lang="ru">Основной узел PapilioVPN для управления хостом и установки выбранных компонентов ядра.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <strong lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</strong> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Быстрый старт

Соберите на Linux с Go 1.27.3 или новее. Запустите узел с сокетом в закрытом каталоге.

```sh
go build -o bin/node ./cmd/node
runtime_dir="$(mktemp -d)"
printf '%s\n' "$runtime_dir"
bin/node -socket "$runtime_dir/host.sock"
```

Во втором терминале задайте `runtime_dir` равным выведенному пути и запросите статистику хоста.

```sh
curl --unix-socket "$runtime_dir/host.sock" http://localhost/v1/host/stats
```

После первого измерения поле `sample_available` принимает значение `true`. Поля и единицы описаны в [документации](docs/host-stats.md). Установка ядер пока недоступна.

## Лицензия

[GNU General Public License version 3](LICENSE)
