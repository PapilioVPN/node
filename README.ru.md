<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Node">
  </picture>
  <h1>PapilioVPN Node</h1>
  <p lang="ru">Основной узел PapilioVPN для управления хостом и установки выбранных компонентов ядра.</p>
  <p><a href="CONTRIBUTING.md">Участие в проекте</a> · <a href="README.md" lang="en">English</a> · <a href="README.fa.md" lang="fa">فارسی</a> · <strong lang="ru">Русский</strong> · <a href="README.zh-CN.md" lang="zh-CN">简体中文</a></p>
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
