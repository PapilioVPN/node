<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN Node">
  </picture>
  <h1>PapilioVPN Node</h1>
  <p lang="fa" dir="rtl">نود اصلی PapilioVPN برای عملیات میزبان و نصب اجزای انتخاب‌شدهٔ هسته‌ها.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <strong lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</strong> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

<div dir="rtl" lang="fa">

## شروع سریع

روی لینوکس با Go 1.27.3 یا جدیدتر بسازید و سوکت Node را در یک دایرکتوری خصوصی قرار دهید.

```sh
go build -o bin/node ./cmd/node
runtime_dir="$(mktemp -d)"
printf '%s\n' "$runtime_dir"
bin/node -socket "$runtime_dir/host.sock"
```

در ترمینال دوم، `runtime_dir` را روی مسیر چاپ‌شده بگذارید و آمار میزبان را بخوانید.

```sh
curl --unix-socket "$runtime_dir/host.sock" http://localhost/v1/host/stats
```

بعد از نخستین نمونه، مقدار `sample_available` در پاسخ `true` است. تعریف فیلدها در [مستند آمار میزبان](docs/host-stats.md) آمده است. نصب هسته در این نسخه هنوز در دسترس نیست.

## مجوز

[GNU General Public License version 3](LICENSE)

</div>
