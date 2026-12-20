# Matsurify Gateway

[English](README.md) · [فارسی](README.fa.md) · [Downloads](https://github.com/matsurify-vpn/matsurify-gateway/releases/latest) · [Offline install](docs/guide.md#offline-installation) · [Docker](docs/guide.md#docker) · [Kubernetes](docs/guide.md#kubernetes)

Add your Matsurify subscription once. Gateway tests the servers, chooses a working route and gives your apps a local HTTP or SOCKS5 proxy. Your apps keep using the same address when Gateway switches servers.

**Already installed?** Jump to [Python](#python), [JavaScript](#javascript), [Go](#go) or [app settings](#apps).

## 1. Install on Linux

Use the copy button to copy the full command. Run it in your **server terminal**. It works on Linux systems with `systemd`, such as Debian and Ubuntu. You need `curl` and `sudo`. [Read the installer](install.sh)

```sh
curl -fsSL https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/install.sh | sudo sh
```

Save the last three lines of the installer output somewhere private. You’ll use the full `Panel` URL, `Username` and `Password` to sign in. The screenshot uses a sample path and username and hides the password.

![Installer output on Debian and a check that the service is active](docs/terminal-install.png)

## 2. Open the panel

**Using a browser on the same machine?** Open the full `Panel` URL, including its random path and trailing slash.

**Using a remote server?** Open a new terminal **on your laptop**. Replace `user@server` with your SSH login, for example `ali@203.0.113.10`.

```sh
ssh -N -L 9090:127.0.0.1:9090 -L 8080:127.0.0.1:8080 -L 1080:127.0.0.1:1080 user@server
```

The terminal may stay blank after you sign in. Leave it open. It connects your laptop to the panel and both proxies over SSH. Open the original `Panel` URL in your laptop’s browser, keeping `127.0.0.1` in the address.

## 3. Add your subscription

1. Sign in with the username and password from step 1.
2. Under **Subscription**, click **Manage**. Paste your link from [@Matsurify_Bot](https://t.me/Matsurify_Bot) and click **Save changes**. Only `https://sub.matsurify.com/<token>` links work. Use your own link in place of the demo.

<p>
  <img src="docs/login-en.png" width="46%" alt="Sign in with the generated username and password">
  <img src="docs/subscription-en.png" width="46%" alt="Paste a Matsurify subscription URL and save changes">
</p>

When a server shows **Active**, you’re ready. In this example, Frankfurt handles requests and Amsterdam is available as a backup. The panel screenshots use sample data.

![Dashboard showing the active server, remaining data, latency and speed tests](docs/dashboard-en.png)

## 4. Send your first request

Run these commands on the server or in a **second terminal** on your connected laptop. The first uses HTTP and the second uses SOCKS5. Two `200` responses mean the test site answered through both proxies.

```sh
curl -sS -x http://127.0.0.1:8080 -o /dev/null -w '%{http_code}\n' https://example.com
curl -sS -x socks5h://127.0.0.1:1080 -o /dev/null -w '%{http_code}\n' https://example.com
```

![Both curl requests return HTTP 200](docs/terminal-curl.png)

<a id="apps"></a>
## Connect an app

Open your app’s **Network** or **Proxy** settings and choose manual setup. If you see one field, paste the full URL. If you see separate fields, use the type, host and port.

| Type | Host | Port | Full URL |
| --- | --- | --- | --- |
| HTTP | `127.0.0.1` | `8080` | `http://127.0.0.1:8080` |
| SOCKS5 | `127.0.0.1` | `1080` | `socks5h://127.0.0.1:1080` |

For example, in **Firefox** go to `Settings → Network Settings → Settings → Manual proxy configuration`. Enter `127.0.0.1` under **SOCKS Host** and `1080` under **Port**. Select **SOCKS v5** and **Proxy DNS when using SOCKS v5**.

The same `http://127.0.0.1:8080` address works for HTTPS sites. If the app doesn’t accept `socks5h://`, select SOCKS5 and enter the host and port separately.

Leave the proxy login blank for the default Linux install. **Port 9090 and the panel password are for administration only.** Docker and Kubernetes users need the [separate proxy login](docs/guide.md#auth).

## Use the proxy in your code

Run these examples on your server or on the laptop connected over SSH. Each should print `200`. Then replace `https://example.com` with your API URL. Keep the subscription link in the panel.

### Python

Run these commands in a new folder to install Requests for this project.

```sh
python3 -m venv .venv
source .venv/bin/activate
python3 -m pip install "requests[socks]"
```

Save this as [check.py](examples/check.py).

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

In your own app, pass the same `proxies` option to `requests.get` or `requests.post`. Use the first command for HTTP or the second for SOCKS5.

```sh
python3 check.py
PROXY_URL=socks5h://127.0.0.1:1080 python3 check.py
```

### JavaScript

Use **Node.js 24.5 or newer** in your terminal. No extra packages are needed. Save this as [check.mjs](examples/check.mjs).

```js
const response = await fetch("https://example.com", {
  signal: AbortSignal.timeout(15000),
})
console.log(response.status)
```

```sh
HTTPS_PROXY=http://127.0.0.1:8080 node --use-env-proxy check.mjs
```

If your Node app uses `fetch`, replace `check.mjs` with your app’s entry file. To proxy just one request, try the [ProxyAgent example](examples/proxy.mjs). Run `npm install undici@7` and then `node proxy.mjs`.

### Go

Save [check.go](examples/check.go) and run the command below. You can use the same approach in apps that use the default `net/http` client.

```sh
HTTPS_PROXY=http://127.0.0.1:8080 go run check.go
```

<details>
<summary>Show the full Go example</summary>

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

![Python, Node.js and Go examples returning 200 in the terminal](docs/terminal-code.png)

## Troubleshooting

| What happened? | Try this first |
| --- | --- |
| The panel won’t open or shows `404` | Copy the entire `Panel` URL with its random path. Check that the SSH terminal is still open. |
| No server is active | Click **Sync subscription**, then **Check latency**. Check your expiry date. |
| You see `407` | Enter your **proxy** username and password. |
| You see `Connection refused` | Run `systemctl is-active matsurify-gateway` on the server. You should see `active`. |

## Choose a country

To choose a country, click **Lowest latency** and select **Prefer locations**. For example, `DE, NL` tries Germany before the Netherlands, then other countries if necessary. Choose **Only selected locations** to stay within those two countries.

<img src="docs/routing-en.png" width="410" alt="Prefer Germany before the Netherlands">

[Settings, HTTPS and notifications](docs/guide.md) · [Example files](examples/) · [MIT license](LICENSE)
