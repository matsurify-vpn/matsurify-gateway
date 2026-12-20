# متسوریفای برای سرور لینوکس

[فارسی](README.fa.md) · [English](README.md) · [دانلود](https://github.com/matsurify-vpn/matsurify-gateway/releases/latest) · [نصب آفلاین](docs/guide.fa.md#نصب-آفلاین) · [کوبرنتیز](docs/guide.fa.md#کوبرنتیز)

وقتی سرور ایران به مخزن بسته‌ها، ایمیج Docker یا API موردنیازتان دسترسی ندارد، می‌توانید درخواست همان برنامه را از مسیر اشتراک متسوریفای بفرستید. روی سرور نصب کنید، لینک را بدهید و اول فرمان دلخواهتان `matsurify run` بگذارید. بقیهٔ برنامه‌ها با تنظیمات قبلی کار می‌کنند.

[APT و Docker](#packages) · [Flutter و ابزارهای توسعه](#flutter) · [پایتون](#python) · [جاوااسکریپت](#javascript) · [Go](#go) · [تغییر و حذف](#remove) · [پنل](#panel)

## ۱. نصب با یک فرمان

روی **خود سرور** اوبونتو یا دبیان با `systemd`، `curl` و `sudo` اجرا کنید. [بررسی اسکریپت نصب](install.sh)

```sh
curl -fsSL https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/install.sh | sudo sh -s -- --ask
```

وقتی پیام `HTTPS subscription URL` را دیدید، لینک اشتراک [ربات متسوریفای](https://t.me/Matsurify_Bot) را بچسبانید و Enter بزنید. موقع تایپ چیزی نمایش داده نمی‌شود. هر لینک اشتراک HTTPS پذیرفته می‌شود. پیشنهاد ما اشتراک‌های متسوریفای است چون قالب و مسیرهای آن در این پروژه بیشتر تست شده‌اند. نصب‌کننده سرویس را می‌سازد و اجرای خودکار بعد از ری‌استارت سرور را فعال می‌کند. اگر سرویس‌دهنده اطلاعات حجم یا انقضا را نفرستد، برنامه همچنان کار می‌کند و حجم را نامشخص نشان می‌دهد.

اطلاعات ورود پنل را خصوصی نگه دارید. برای کار در ترمینال به پنل نیازی ندارید. اگر گیت‌هاب از روی سرور باز نمی‌شود، [نصب آفلاین](docs/guide.fa.md#نصب-آفلاین) را ببینید.

![نصب در ترمینال دبیان و فعال شدن سرویس با اطلاعات ورود پوشانده‌شده](docs/terminal-install.png)

<details>
<summary>داکر از قبل نصب است و می‌خواهم خود متسوریفای هم داخل کانتینر باشد</summary>

فقط این فرمان را به‌جای نصب بالا اجرا کنید. برای نصب خود Docker از بخش بعد استفاده کنید.

```sh
curl -fsSL https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/install.sh | sudo sh -s -- --docker --ask
```

نصب‌کننده سرویس Docker را موقع بوت فعال می‌کند و کانتینر را با `--restart=always` و فضای ذخیرهٔ پایدار می‌سازد. پروکسی و پنل روی `127.0.0.1` سرور در دسترس‌اند. برای دریافت اولیهٔ ایمیج باید به GHCR دسترسی داشته باشید یا [ایمیج را آفلاین منتقل کنید](docs/guide.fa.md#داکر).

</details>

## ۲. اتصال را بررسی کنید

چند ثانیه برای انتخاب مسیر صبر کنید و بعد اجرا کنید.

```sh
matsurify test
```

پاسخ `HTTP 200` یعنی سایت آزمایشی از مسیر پروکسی جواب داده است. دسترسی هر سرویس به مقصد و کشور مسیر انتخابی بستگی دارد. اگر هنوز وصل نشده‌اید، `sudo matsurify logs` را ببینید. با `Ctrl+C` از نمایش گزارش خارج شوید.

## ۳. فرمان خودتان را اجرا کنید

```sh
matsurify run curl -I https://example.com
matsurify run git clone https://github.com/octocat/Hello-World.git
matsurify run python3 -m pip install requests
matsurify run npm install axios
```

این روش برای ابزارهایی کار می‌کند که متغیرهای `HTTP_PROXY` و `HTTPS_PROXY` را می‌خوانند. با پایان فرمان، اثر آن تمام می‌شود. برای اجرای عادی، پیشوند `matsurify run` را بردارید. برای نصب پکیج پایتون بهتر است ابتدا محیط مجازی پروژه را فعال کنید.

<details>
<summary>چطور یک سرویس خودم همیشه از پروکسی استفاده کند؟</summary>

اگر برنامهٔ شما متغیرهای پروکسی را می‌خواند، می‌توانید آن را با `matsurify run` اجرا کنید. برای مثال، در سرویس systemd یک برنامهٔ پایتون، خط اجرای قبلی را با این الگو تغییر دهید. مسیرها را متناسب با پروژهٔ خودتان بگذارید.

```ini
ExecStart=/usr/local/bin/matsurify run /srv/myapp/.venv/bin/python /srv/myapp/app.py
```

سپس `sudo systemctl daemon-reload` و `sudo systemctl restart myapp` را با نام سرویس خودتان اجرا کنید. برای لغو، پیشوند `/usr/local/bin/matsurify run` را از همان خط حذف و این دو فرمان را تکرار کنید. قبل از حذف متسوریفای این تغییر را برگردانید.

</details>

<a id="packages"></a>
## نصب بسته با APT و نصب Docker

روی اوبونتو یا دبیان، برای نصب یک بسته از طریق پروکسی همین دو خط کافی است.

```sh
sudo matsurify run apt-get update
sudo matsurify run apt-get install -y jq
```

برای نصب **خود Docker** از مخزن توزیع، ابتدا متسوریفای را با روش اول و بدون کانتینر نصب کنید. اگر Docker را از قبل دارید، از این مرحله بگذرید.

```sh
sudo matsurify run apt-get update
sudo matsurify run apt-get install -y docker.io
sudo systemctl enable --now docker
```

اگر می‌خواهید همهٔ فرمان‌های APT از پروکسی استفاده کنند، `sudo matsurify apt on` را بزنید. برای برگشت به حالت قبلی `sudo matsurify apt off` را بزنید.

![بررسی اتصال و استفاده از APT در ترمینال سرور](docs/terminal-apt.png)

### دریافت ایمیج با docker pull

دانلود ایمیج را سرویس Docker انجام می‌دهد. **هر بار روشن یا خاموش کردن این تنظیم Docker را ری‌استارت می‌کند** و ممکن است کانتینرهای دیگر موقتاً متوقف شوند. روی سرور عملیاتی زمان مناسب را انتخاب کنید.

```sh
sudo matsurify docker-proxy on
sudo docker pull hello-world
```

برای حذف تنظیم پروکسی Docker این فرمان را اجرا کنید.

```sh
sudo matsurify docker-proxy off
```

![فعال کردن پروکسی داکر، دریافت ایمیج و بازگرداندن تنظیمات](docs/terminal-docker.png)

این گزینه برای سرویس سیستمی Docker است. تنظیمات شبکهٔ برنامه‌های داخل کانتینر جداست. [نمونهٔ اتصال از کانتینر دیگر](docs/guide.fa.md#auth)

<a id="flutter"></a>
## نصب Flutter و دریافت پکیج‌ها

برای نصب SDK روی لینوکس در پوشهٔ کاربر خودتان، این فرمان‌ها را به ترتیب اجرا کنید. اگر Flutter را دارید، مستقیم به مرحلهٔ `pub get` بروید.

```sh
sudo matsurify run apt-get update
sudo matsurify run apt-get install -y git curl unzip xz-utils zip libglu1-mesa
matsurify run git clone --depth 1 --branch stable https://github.com/flutter/flutter.git "$HOME/flutter"
export PATH="$HOME/flutter/bin:$PATH"
matsurify run flutter --version
```

داخل پوشهٔ پروژه، کنار فایل `pubspec.yaml`، اجرا کنید.

```sh
matsurify run flutter pub get
```

![اجرای Flutter و دریافت پکیج‌های پروژه](docs/terminal-flutter.png)

برای استفاده در ترمینال جدید، خط `export PATH` را دوباره اجرا کنید یا آن را به `~/.bashrc` اضافه کنید. ساخت خروجی Android به ابزارهای جداگانه مثل Android SDK نیاز دارد.

<a id="remove"></a>
## تغییر لینک و حذف

| کار | فرمان |
| --- | --- |
| جایگزین کردن لینک با ورودی مخفی | `sudo matsurify set-link` |
| پاک کردن لینک و قطع مسیر، با حفظ برنامه | `sudo matsurify clear-link` |
| وضعیت و گزارش | `sudo matsurify status` و `sudo matsurify logs` |
| راه‌اندازی دوباره | `sudo matsurify restart` |
| حذف پروکسی APT | `sudo matsurify apt off` |
| حذف پروکسی Docker و ری‌استارت آن | `sudo matsurify docker-proxy off` |
| حذف برنامه با حفظ تنظیمات و اشتراک برای نصب بعدی | `sudo matsurify uninstall` |
| حذف برنامه، تنظیمات، لینک و داده‌های ذخیره‌شده | `sudo matsurify uninstall --purge` |

قبل از حذف لینک یا برنامه، پروکسی‌های دائمی را خاموش کنید. برای حذف کامل، مستقیماً گزینهٔ `--purge` را انتخاب کنید. اگر اشتراک را از یک فایل جدا داده‌اید، آن فایل نزد خودتان باقی می‌ماند. حذف لینک از سرور اشتراک خریداری‌شده را لغو نمی‌کند.

<a id="apps"></a>
## آدرس پروکسی برای برنامه‌های روی سرور

| نوع | میزبان | پورت | آدرس کامل |
| --- | --- | --- | --- |
| HTTP و HTTPS | `127.0.0.1` | `8080` | `http://127.0.0.1:8080` |
| SOCKS5 | `127.0.0.1` | `1080` | `socks5h://127.0.0.1:1080` |

در نصب یک‌خطی، پروکسی محلی پیش‌فرض رمز ندارد. اگر سرور چند کاربر دارد، در [تنظیمات](docs/guide.fa.md#تنظیمات-محیطی) برای پروکسی رمز بگذارید. پورت `9090` برای مدیریت است.

```sh
curl -sS -x http://127.0.0.1:8080 -o /dev/null -w '%{http_code}\n' https://example.com
curl -sS -x socks5h://127.0.0.1:1080 -o /dev/null -w '%{http_code}\n' https://example.com
```

![پاسخ موفق HTTP و SOCKS5](docs/terminal-curl.png)

## استفاده در کد

نمونه‌ها را روی همان سرور اجرا کنید. هرکدام باید `200` چاپ کند. بعد از تست، `https://example.com` را با آدرس API خودتان عوض کنید. لینک اشتراک را داخل کد نگذارید.

### Python

در یک پوشهٔ جدید، این سه فرمان را اجرا کنید تا کتابخانهٔ `requests` فقط برای همین پروژه نصب شود.

```sh
python3 -m venv .venv
source .venv/bin/activate
matsurify run python3 -m pip install "requests[socks]"
```

کد زیر را در فایلی به نام [check.py](examples/check.py) ذخیره کنید.

```python
import os
import requests

proxy = os.getenv("PROXY_URL", "http://127.0.0.1:8080")
response = requests.get(
    "https://example.com",
    proxies={"http": proxy, "https": proxy},
    timeout=15,
)
print(response.status_code)
```

در پروژهٔ خودتان هم می‌توانید همین گزینهٔ `proxies` را به `requests.get` یا `requests.post` بدهید. برای HTTP خط اول را اجرا کنید. برای SOCKS5 همان فایل را با خط دوم اجرا کنید.

```sh
python3 check.py
PROXY_URL=socks5h://127.0.0.1:1080 python3 check.py
```

### JavaScript

این مثال را با **Node.js 24.5 یا جدیدتر** در ترمینال اجرا کنید. به نصب کتابخانه نیاز ندارید. کد را در [check.mjs](examples/check.mjs) ذخیره کنید.

```js
const response = await fetch("https://example.com", {
  signal: AbortSignal.timeout(15000),
})
console.log(response.status)
```

```sh
HTTPS_PROXY=http://127.0.0.1:8080 node --use-env-proxy check.mjs
```

اگر برنامهٔ خودتان از `fetch` استفاده می‌کند، به‌جای `check.mjs` نام فایل اصلی برنامه را بگذارید. برای تعیین پروکسی فقط روی یک درخواست، [نمونهٔ ProxyAgent](examples/proxy.mjs) را با `matsurify run npm install undici@7` و سپس `node proxy.mjs` اجرا کنید.

### Go

[فایل check.go](examples/check.go) را ذخیره کنید. اگر برنامه‌تان از کلاینت پیش‌فرض `net/http` استفاده می‌کند، با همین روش می‌توانید آن را هم اجرا کنید.

```sh
HTTPS_PROXY=http://127.0.0.1:8080 go run check.go
```

<details>
<summary>کد کامل Go را ببینید</summary>

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Get("https://example.com")
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()
	fmt.Println(response.StatusCode)
}
```

</details>

![خروجی اجرای پایتون، جاوااسکریپت و Go در ترمینال](docs/terminal-code.png)

<a id="panel"></a>
## پنل اختیاری و انتخاب مسیر

برای دیدن حجم، تغییر کشور یا تست سرعت، مشخصات ورود را با `sudo matsurify credentials` روی سرور بگیرید. اگر مرورگرتان روی دستگاه دیگری است، این فرمان را روی آن دستگاه با آدرس SSH خودتان اجرا کنید.

```sh
ssh -N -L 9090:127.0.0.1:9090 user@server
```

آدرس کامل `Panel` را با مسیر تصادفی و اسلش آخر در مرورگر باز کنید. اگر هنگام نصب لینک داده‌اید، مرحلهٔ ثبت اشتراک را رد کنید. بعد از بستن SSH، متسوریفای روی سرور به کار ادامه می‌دهد.

۱. با مشخصات چاپ‌شده در ترمینال وارد شوید. برای تغییر زبان روی **فارسی** بزنید.

۲. در قسمت **اشتراک** روی **مدیریت** بزنید. لینک خود را از [ربات متسوریفای](https://t.me/Matsurify_Bot) بگیرید و **ذخیره تغییرات** را بزنید. لینک‌های اشتراک HTTPS پذیرفته می‌شوند. اشتراک‌های متسوریفای پیشنهاد می‌شوند و معمولاً سازگاری بهتری دارند. لینک داخل عکس نمونه است.

<p dir="rtl">
  <img src="docs/login-fa.png" width="46%" alt="ورود به پنل با نام کاربری و رمز عبور">
  <img src="docs/subscription-fa.png" width="46%" alt="وارد کردن لینک اشتراک متسوریفای و ذخیرهٔ تغییرات">
</p>

وقتی کنار یک سرور **فعال** دیدید، پروکسی آماده است. در تصویر زیر، فرانکفورت فعال است و آمستردام هم در دسترس است. اطلاعات تصویر نمونه‌اند.

![پنل فارسی با مسیر فعال، حجم باقی‌مانده، پینگ و تست سرعت](docs/dashboard-fa.png)

## اگر وصل نشد

| مشکل | اولین کار |
| --- | --- |
| پنل باز نمی‌شود یا `404` می‌بینید | آدرس کامل `Panel` را با مسیر تصادفی کپی کنید و مطمئن شوید پنجرهٔ SSH باز است. |
| هیچ سروری فعال نیست | در پنل **به‌روزرسانی اشتراک** و بعد **تست پینگ** را بزنید. تاریخ انقضا را بررسی کنید. |
| خطای `407` می‌بینید | نام کاربری و رمز **پروکسی** را وارد کنید. |
| خطای `Connection refused` می‌بینید | روی سرور `sudo matsurify status` را اجرا کنید. باید `active` یا `running` ببینید. |

## چطور کشور را عوض کنم؟

برای انتخاب کشور، روی **کمترین پینگ** بزنید و **اولویت کشورها** را انتخاب کنید. مثلاً `DE, NL` یعنی اول آلمان و بعد هلند. اگر هیچ‌کدام وصل نشوند، برنامه بقیهٔ کشورها را امتحان می‌کند. برای محدود کردن مسیر به همین دو کشور، **فقط کشورهای انتخابی** را بزنید.

<img src="docs/routing-fa.png" width="410" alt="اولویت آلمان و سپس هلند در پنل">

[راهنمای کامل تنظیمات، دامنه و اعلان‌ها](docs/guide.fa.md) · [فایل‌های نمونه](examples/) · [مجوز MIT](LICENSE)
