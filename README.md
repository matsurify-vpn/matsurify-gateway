# Matsurify Gateway for Linux servers

[English](README.md) · [فارسی](README.fa.md) · [Downloads](https://github.com/matsurify-vpn/matsurify-gateway/releases/latest) · [Offline install](docs/guide.md#offline-installation) · [Kubernetes](docs/guide.md#kubernetes)

If a server in Iran can’t reach a package repository, Docker image or API, use a Matsurify subscription to route requests from that server. Install once, paste your subscription and put `matsurify run` before a command. Other processes keep their existing network settings.

[APT and Docker](#packages) · [Flutter](#flutter) · [Python](#python) · [JavaScript](#javascript) · [Go](#go) · [Change or remove](#remove) · [Panel](#panel)

## 1. Install with one command

Run this **on the server**. Use Debian or Ubuntu with `systemd`, `curl` and `sudo`. [Read the installer](install.sh)

```sh
curl -fsSL https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/install.sh | sudo sh -s -- --ask
```

At the `HTTPS subscription URL` prompt, paste the link from [@Matsurify_Bot](https://t.me/Matsurify_Bot) and press Enter. Input stays hidden. Any HTTPS subscription URL is accepted. Matsurify links are recommended because the gateway is tested with their formats and routing data. The installer creates a system service and enables automatic startup after reboot. If a provider does not send volume or expiry headers, the gateway keeps working and shows the quota as unavailable.

Save the panel credentials privately. You can do everything below from the server terminal. If GitHub is unreachable, use the [offline install](docs/guide.md#offline-installation).

![Debian installation and automatic startup with credentials hidden](docs/terminal-install.png)

<details>
<summary>I already have Docker and want Gateway in a container</summary>

Use this command instead of the native install. If you need Docker itself, see the next section.

```sh
curl -fsSL https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/install.sh | sudo sh -s -- --docker --ask
```

This enables Docker at boot and creates a container with `--restart=always` and persistent storage. The proxy and panel listen on the server’s `127.0.0.1`. The first pull requires access to GHCR. You can also [transfer the image offline](docs/guide.md#docker).

</details>

## 2. Check the connection

Give Gateway a few seconds to choose a route. Then run this on the server.

```sh
matsurify test
```

`HTTP 200` means the test site answered through the proxy. Each destination can have different access limits depending on the selected country. If the check fails, run `sudo matsurify logs`. Press `Ctrl+C` to leave the logs.

## 3. Run a command through the proxy

```sh
matsurify run curl -I https://example.com
matsurify run git clone https://github.com/octocat/Hello-World.git
matsurify run python3 -m pip install requests
matsurify run npm install axios
```

This works with tools that read `HTTP_PROXY` and `HTTPS_PROXY`. The setting ends when the command exits. Omit `matsurify run` for a normal request. Activate your project’s virtual environment before installing Python packages.

<details>
<summary>How can I keep one of my own services on the proxy?</summary>

If your app reads proxy environment variables, start it with `matsurify run`. For example, change the existing startup line in a Python app’s systemd unit using your own executable and script paths.

```ini
ExecStart=/usr/local/bin/matsurify run /srv/myapp/.venv/bin/python /srv/myapp/app.py
```

Run `sudo systemctl daemon-reload` and `sudo systemctl restart myapp` with your own service name. To undo, remove the `/usr/local/bin/matsurify run` prefix and repeat both commands. Undo this change before uninstalling Gateway.

</details>

<a id="packages"></a>
## Install packages and Docker with APT

To install one package through the proxy on Ubuntu or Debian, run these two commands.

```sh
sudo matsurify run apt-get update
sudo matsurify run apt-get install -y jq
```

To install **Docker itself** from the distribution repository, use the native Gateway installer above first. Skip this step if Docker is already installed.

```sh
sudo matsurify run apt-get update
sudo matsurify run apt-get install -y docker.io
sudo systemctl enable --now docker
```

For all APT commands, run `sudo matsurify apt on` once. Undo this with `sudo matsurify apt off`.

![Testing the proxy and using APT in the server terminal](docs/terminal-apt.png)

### Pull Docker images

The Docker daemon downloads images. **Switching this setting on or off restarts Docker** and may interrupt other containers. Choose an appropriate maintenance window on production servers.

```sh
sudo matsurify docker-proxy on
sudo docker pull hello-world
```

To remove the Docker proxy setting, run the following.

```sh
sudo matsurify docker-proxy off
```

![Enabling the Docker proxy, pulling an image and turning it off](docs/terminal-docker.png)

This applies to the system Docker service. Programs running inside containers have their own network settings. See [connecting from another container](docs/guide.md#auth).

<a id="flutter"></a>
## Install Flutter and fetch dependencies

To install the SDK in your home directory on Linux, run these commands in order. If Flutter is already installed, skip to `pub get`.

```sh
sudo matsurify run apt-get update
sudo matsurify run apt-get install -y git curl unzip xz-utils zip libglu1-mesa
matsurify run git clone --depth 1 --branch stable https://github.com/flutter/flutter.git "$HOME/flutter"
export PATH="$HOME/flutter/bin:$PATH"
matsurify run flutter --version
```

In the project directory containing `pubspec.yaml`, run the following.

```sh
matsurify run flutter pub get
```

![Flutter SDK version and successful package download](docs/terminal-flutter.png)

Run the `export PATH` line again in new terminals or add it to `~/.bashrc`. Android builds also need the Android SDK and related tools.

<a id="remove"></a>
## Change your subscription or remove Gateway

| Task | Command |
| --- | --- |
| Replace the link using a hidden prompt | `sudo matsurify set-link` |
| Delete the saved link and disconnect | `sudo matsurify clear-link` |
| Check status and logs | `sudo matsurify status` and `sudo matsurify logs` |
| Restart Gateway | `sudo matsurify restart` |
| Remove the APT proxy | `sudo matsurify apt off` |
| Remove the Docker proxy and restart Docker | `sudo matsurify docker-proxy off` |
| Uninstall and keep settings and subscription for reinstall | `sudo matsurify uninstall` |
| Uninstall and delete settings, credentials and saved subscription | `sudo matsurify uninstall --purge` |

Turn off persistent proxy settings before removing the subscription or app. For complete removal, choose `--purge` directly. If you supplied a separate input file, you retain that file. Removing the link does not cancel your subscription.

<a id="apps"></a>
## Proxy addresses for server apps

| Type | Host | Port | Full URL |
| --- | --- | --- | --- |
| HTTP and HTTPS | `127.0.0.1` | `8080` | `http://127.0.0.1:8080` |
| SOCKS5 | `127.0.0.1` | `1080` | `socks5h://127.0.0.1:1080` |

The one-line installs default to local access without a proxy password. On shared servers, set [proxy credentials](docs/guide.md#configuration). Port `9090` is for administration.

```sh
curl -sS -x http://127.0.0.1:8080 -o /dev/null -w '%{http_code}\n' https://example.com
curl -sS -x socks5h://127.0.0.1:1080 -o /dev/null -w '%{http_code}\n' https://example.com
```

![Both HTTP and SOCKS5 return 200](docs/terminal-curl.png)

## Use the proxy in your code

Run the examples on the same server. Each should print `200`. Then replace `https://example.com` with your API URL. Keep the subscription link out of your code.

### Python

Run these commands in a new folder to install Requests for this project.

```sh
python3 -m venv .venv
source .venv/bin/activate
matsurify run python3 -m pip install "requests[socks]"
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

If your Node app uses `fetch`, replace `check.mjs` with your app’s entry file. To proxy just one request, try the [ProxyAgent example](examples/proxy.mjs). Run `matsurify run npm install undici@7` and then `node proxy.mjs`.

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

<a id="panel"></a>
## Optional web panel

To view quota, change countries or test download speed, run `sudo matsurify credentials` on the server. If your browser is on a different device, run this command on that device with your SSH login.

```sh
ssh -N -L 9090:127.0.0.1:9090 user@server
```

Open the full `Panel` URL with its random path and trailing slash. If you already supplied a link during installation, skip the subscription step. Gateway keeps running on the server after you close SSH.

1. Sign in with the username and password printed by the installer.
2. Under **Subscription**, click **Manage**. Paste your link from [@Matsurify_Bot](https://t.me/Matsurify_Bot) and click **Save changes**. HTTPS subscription URLs are accepted. Matsurify subscriptions are recommended and usually have the best compatibility. Use your own link in place of the demo.

<p>
  <img src="docs/login-en.png" width="46%" alt="Sign in with the generated username and password">
  <img src="docs/subscription-en.png" width="46%" alt="Paste a Matsurify subscription URL and save changes">
</p>

When a server shows **Active**, you’re ready. In this example, Frankfurt handles requests and Amsterdam is available as a backup. The panel screenshots use sample data.

![Dashboard showing the active server, remaining data, latency and speed tests](docs/dashboard-en.png)

## Troubleshooting

| What happened? | Try this first |
| --- | --- |
| The panel won’t open or shows `404` | Copy the entire `Panel` URL with its random path. Check that the SSH terminal is still open. |
| No server is active | Click **Sync subscription**, then **Check latency**. Check your expiry date. |
| You see `407` | Enter your **proxy** username and password. |
| You see `Connection refused` | Run `sudo matsurify status` on the server. Look for `active` or `running`. |

## Choose a country

To choose a country, click **Lowest latency** and select **Prefer locations**. For example, `DE, NL` tries Germany before the Netherlands, then other countries if necessary. Choose **Only selected locations** to stay within those two countries.

<img src="docs/routing-en.png" width="410" alt="Prefer Germany before the Netherlands">

[Settings, HTTPS and notifications](docs/guide.md) · [Example files](examples/) · [MIT license](LICENSE)
