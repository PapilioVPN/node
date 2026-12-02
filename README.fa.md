<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img alt="PapilioVPN Node" src="assets/banner-light.png" width="100%">
  </picture>
</p>

<h1 align="center">PapilioVPN Node</h1>

<p align="center" lang="fa" dir="rtl">پایش Xray در حال اجرا روی لینوکس از طریق HTTP و gRPC.</p>

<p align="center">
  <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
  <strong lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</strong> ·
  <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
  <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
</p>

<p align="center" dir="rtl">
  <a href="#quick-start">شروع سریع</a> ·
  <a href="#capabilities">قابلیت‌ها</a> ·
  <a href="#management">رابط‌های مدیریتی</a> ·
  <a href="#benchmarks">بنچمارک‌ها</a> ·
  <a href="#development">توسعه</a>
</p>

<div dir="rtl" lang="fa">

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

## شروع سریع

این شاخه بازسازی `2.0.0-alpha.3` است و نصاب یا مدیریت چرخهٔ عمر موتور ندارد. برای نسخهٔ قابل نصب قبلی به [v1.7.1](https://github.com/PapilioVPN/node/tree/v1.7.1) مراجعه کنید.

```bash
go build -o node ./cmd/node
./node --version
./node check-config --config config.yml
./node serve --config config.yml
```

<a name="capabilities"></a>
<a name="current-capabilities"></a>

## قابلیت‌ها

| مالک | عملیات تأییدشده |
| --- | --- |
| **میزبان** | آمار CPU، حافظه و شبکه همراه با زمان کارکرد موتور از طریق `GetSystemStats`. |
| **Xray** | آمار اجرا و ترافیک Xray در حال اجرا از طریق `GetBackendStats` و `GetStats`. |

<a name="management"></a>

[تنظیمات و عملیات HTTP و gRPC](docs/host.md)

<a name="benchmarks"></a>

## بنچمارک‌ها

[آرشیو بنچمارک v1.7.1](https://github.com/PapilioVPN/node/tree/v1.7.1/benchmarks) مربوط به نسخهٔ قبلی است و نتیجهٔ این بازسازی نیست.

<a name="development"></a>

## توسعه

`go test -race ./...` و `go vet ./...` را اجرا کنید. [راهنمای مشارکت](CONTRIBUTING.md) را هم ببینید.

## مجوز

PapilioVPN Node تحت [مجوز عمومی همگانی گنو نسخهٔ ۳](LICENSE) منتشر می‌شود.

<sub>“WireGuard” and the “WireGuard” logo are registered trademarks of Jason A. Donenfeld. OpenVPN® is a registered trademark of OpenVPN Inc. <a href="assets/engines/README.md">منبع لوگوها</a></sub>
