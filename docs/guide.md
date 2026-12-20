# Installation and settings

[Quick start](../README.md) · [فارسی](guide.fa.md) · [Latest release](https://github.com/matsurify-vpn/matsurify-gateway/releases/latest)

[Offline](#offline-installation) · [Docker](#docker) · [Kubernetes](#kubernetes) · [Configuration](#configuration) · [HTTPS](#domain-and-https)

Pick one installation method. Return to the [quick start](../README.md) to test the one-line install. With manual Docker, standalone or Kubernetes, add the subscription in the panel. Any safe HTTPS subscription URL is accepted. Matsurify subscriptions are recommended for the best tested compatibility. Missing quota or expiry metadata is treated as unavailable and does not stop routing.

## Install without the panel

For unattended installs, put one subscription URL in `/root/sub.url` with permissions 0600. The installer reads that file and saves the URL in Gateway settings. You manage the original input file.

```sh
curl -fsSL https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/install.sh | sudo env SUB_URL_FILE=/root/sub.url sh
```

To disable the panel set `WEB_ENABLED=false` in `/etc/matsurify-gateway.env`. Run `sudo matsurify restart` for native installs. For managed Docker installs rerun the installer with `--docker` and omit `--ask`. Clearing a subscription while the panel is disabled pauses the gateway until `sudo matsurify set-link`.

Omit `--ask` to install without a link. Rerunning the same installation method without specifying a replacement link upgrades Gateway and preserves your settings. The installer manages storage paths. Use standalone mode for a custom `DATA_DIR`.

## Offline installation

If GitHub is inaccessible on the destination server, download the matching archive, `SHA256SUMS` and `install.sh` from the **same trusted release** elsewhere and transfer them together. For a local build these files are in `dist/`. The installer needs no internet connection in offline mode.

| Linux machine | Archive suffix |
| --- | --- |
| x86_64 | amd64 |
| aarch64 | arm64 |
| armv7l | armv7 |
| i686 | 386 |
| riscv64 | riscv64 |

```sh
sudo env OFFLINE_DIR="$PWD" sh ./install.sh --ask
```

Alternatively, run without root, systemd or containers from a private writable directory. Adjust the archive name for your CPU.

```sh
grep '  matsurify-gateway-linux-amd64.tar.gz$' SHA256SUMS | sha256sum -c - && tar xzf matsurify-gateway-linux-amd64.tar.gz && ./matsurify-gateway
```

The adjacent Xray binary is discovered automatically. State lives under `./data`. Run `./matsurify-gateway credentials` in the same directory to recover access. Network access to the subscription, nodes and test endpoint is still required. Offline installation does not guarantee connectivity from a particular network.

## Docker

The one-line `--docker` installation uses the local system Docker daemon on Linux with systemd. It uses host networking with loopback listeners. Docker starts at boot and the `matsurify-gateway-data` volume persists across restarts.

For an offline installation, prepare an image on a connected machine with the same CPU architecture.

```sh
docker pull ghcr.io/matsurify-vpn/matsurify-gateway:v0.2.1
docker save ghcr.io/matsurify-vpn/matsurify-gateway:v0.2.1 | gzip > gateway.tar.gz
```

Copy it and the matching release’s `install.sh` to the server and run these commands.

```sh
sudo docker load -i gateway.tar.gz
sudo env GATEWAY_IMAGE=ghcr.io/matsurify-vpn/matsurify-gateway:v0.2.1 sh install.sh --docker --ask
```

### Manual Docker or Compose

These alternatives do not install the `matsurify` host command. On systemd hosts run `sudo systemctl enable --now docker` for startup at boot. To remove the manual container use `docker rm -f matsurify`. For Compose use `docker compose down`. Both retain stored data. Deleting the volume with `docker volume rm matsurify-data` or `docker compose down -v` is permanent.


Run this on the Docker host. It prints two sets of credentials. Use the panel login in your browser and the proxy login in your apps. Named storage keeps your settings across restarts.

```sh
docker run -d --name matsurify --restart always --read-only \
  -v matsurify-data:/data \
  -p 127.0.0.1:9090:9090 \
  -p 127.0.0.1:8080:8080 \
  -p 127.0.0.1:1080:1080 \
  ghcr.io/matsurify-vpn/matsurify-gateway:latest
docker exec matsurify /usr/bin/matsurify-gateway credentials
```

From a source checkout, use `docker compose up -d --build` and `docker compose exec gateway /usr/bin/matsurify-gateway credentials`. Use `docker compose logs -f` for events. Set environment variables under `environment` in [compose.yaml](../compose.yaml). Keep the in-container binds at `0.0.0.0` and publish only to host loopback. Change the host port on the left of each mapping if needed. The UI shows the internal listener ports.

For disconnected hosts, save the image for the target architecture on a connected machine using `docker save IMAGE | gzip > gateway.tar.gz`. Transfer it and use `docker load -i gateway.tar.gz`, then use the loaded tag in the command above. The container runs as UID 65532 and needs a writable `/data`.

## Kubernetes

Use a namespace with a default StorageClass and a public or preloaded image. For initial settings you may first run `kubectl create secret generic matsurify-gateway-env --from-env-file=container.env` with only the desired overrides. Do not copy loopback binds from the native example into a pod.

```sh
kubectl apply -f https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/kubernetes.yaml
kubectl rollout status deployment/matsurify-gateway
kubectl exec deploy/matsurify-gateway -- /usr/bin/matsurify-gateway credentials
kubectl port-forward svc/matsurify-gateway 9090:9090 8080:8080 1080:1080
```

Keep port-forward running. The manifest uses one replica, a 64 MiB PVC, a ClusterIP service and a TCP check on the SOCKS listener. Readiness indicates process availability, not subscription health. If changing internal ports, adjust the service and readiness probe too. For offline clusters, import the image into each eligible node's runtime and set the matching image tag. Restrict service access with your cluster's network policy. Deleting the PVC can remove all saved data.

<a id="auth"></a>
## When the proxy asks for a password

Manual Docker, Compose and Kubernetes generate two sets of credentials. Use **Proxy user** and **Proxy password** in your apps. To see them again, run the command for your setup.

```sh
# Docker
docker exec matsurify /usr/bin/matsurify-gateway credentials

# Kubernetes
kubectl exec deploy/matsurify-gateway -- /usr/bin/matsurify-gateway credentials
```

Replace `USERNAME` with your proxy username. Enter the password when curl asks for it.

```sh
curl -x http://127.0.0.1:8080 -U USERNAME -I https://example.com
```

To run the [Python example](../examples/check.py) with the generated credentials, use Bash. These prompts keep the password out of your shell history.

```bash
read -r -p "Proxy user: " proxy_user
read -r -s -p "Proxy password: " proxy_pass
echo
PROXY_URL="http://$proxy_user:$proxy_pass@127.0.0.1:8080" python3 check.py
unset proxy_user proxy_pass
```

For the [JavaScript example](../examples/proxy.mjs), replace `python3 check.py` with `node proxy.mjs`. If you chose a custom password with special characters like `@`, URL-encode it first.

**Running your app in another container?** Inside a container, `127.0.0.1` points to that container. On Linux, apps already using `--network host` can reach the one-line install at `127.0.0.1:8080`. Host networking removes network isolation. Use `gateway:8080` on the same Compose network or `matsurify-gateway:8080` in the same Kubernetes namespace. Keep proxy passwords out of your code and Git.

## Routing, quota and alerts

- **Lowest latency** sends a real HTTP request through each Xray SOCKS path. A 2xx response counts as available. Latency includes setup through the response headers. To avoid flapping, a healthy current node stays selected within 15 ms or 10% of the best latency, whichever is larger.
- **First available** uses feed order. **Prefer locations** tries country codes in order, then falls back to others. **Only selected locations** never falls back outside the list. **Pin** requires one exact node. Selecting a strict rule closes existing client connections. Automatic changes normally affect new connections. Replacing the core closes old connections.
- Country codes come from flag emoji or a standalone two-letter uppercase code in the node label. Unrecognized labels use `OTHER`. No IP geolocation is performed. Strict rules rely on the provider's labels.
- **Check latency** probes all nodes. **Test** downloads up to 4 MiB through one node and reports Mbps. It consumes quota and does not determine routing. The default download is 2 MB. Upload, download, total and expiry come from `Subscription-Userinfo`. Remaining GB uses decimal units. Missing or zero totals display as unavailable.
- **Notifications** accepts a Telegram bot token and chat ID, a private HTTPS webhook URL, or both. Start the bot in the destination chat and grant it permission to send. Save, then test the saved channels. Webhooks receive JSON such as `{"At":"2026-01-01T10:00:00Z","Message":"Disconnected"}`. Delivery is best effort from the host, including when a tunnel fails. Blocked Telegram endpoints require separate host connectivity. The most recent 100 events stay in memory.
- Supported inputs include plain or Base64 URI lists and inline Clash proxies for common VLESS, VMess, Trojan and Shadowsocks profiles. Xray transports include TCP, WS, gRPC, HTTPUpgrade and XHTTP, with TLS or REALITY where applicable. Unsupported options, plugins, provider references, TUIC, Hysteria2 and arbitrary Xray JSON are outside this parser. Up to 128 distinct nodes and 4 MiB per feed. A failed fetch keeps the current in-memory profiles until restart. Replacing the URL clears the previous subscription immediately.

### Set up notifications

Open **Notifications**. For Telegram, fill in the first two fields. For a webhook, enter an HTTPS URL that accepts POST requests. Choose **Save changes**, reopen the dialog and select **Test saved channels**.

<img src="alerts-en.png" width="420" alt="Telegram token, chat ID and webhook fields">

## Configuration

See [.env.example](../.env.example). For a custom first install, copy it to a private file, set mode 600, edit it and run `sudo env ENV_FILE="$PWD/gateway.env" sh ./install.sh`. For headless operation set `WEB_ENABLED=false` and provide `SUB_URL` on first start. The standalone binary reads process environment variables. It does not automatically source files.

| Variables | Default | Purpose |
| --- | --- | --- |
| `HTTP_PORT`, `SOCKS_PORT`, `PROXY_BIND` | 8080, 1080, 127.0.0.1 | TCP listeners |
| `PROXY_USER`, `PROXY_PASS` | empty | Supply both or neither. Non-loopback binds generate credentials automatically |
| `WEB_ENABLED`, `WEB_BIND`, `WEB_PORT` | true, 127.0.0.1, 9090 | Panel |
| `DOMAIN`, `AUTO_TLS`, `TLS_CERT`, `TLS_KEY` | empty, false, empty, empty | HTTPS |
| `CHECK_INTERVAL`, `REFRESH_INTERVAL`, `PROBE_TIMEOUT` | 1m, 30m, 6s | Minimums 5s, 1m, 1s |
| `PROBE_URL`, `SPEED_URL` | gstatic 204, Cloudflare download | Choose reachable trusted URLs |
| `WORKERS`, `XRAY_MEMORY` | 4, 48MiB | 1–16 concurrent checks and soft Go memory target for Xray |
| `DATA_DIR`, `XRAY_BIN` | ./data, adjacent xray or PATH | Storage and executable |
| `PRINT_ACCESS` | true standalone, false packaged | Print first-run secrets to stdout |
| `SUB_URL`, `MODE`, `LOCATIONS`, `PINNED` | empty, fastest, empty, empty | First start only. Modes are fastest, first, prefer, only, pin. Use e.g. DE,NL or a node ID |
| `TELEGRAM_TOKEN`, `TELEGRAM_CHAT_ID`, `WEBHOOK_URL` | empty | First start only |

The panel saves its settings to `settings.json`. To reseed the last two rows, stop the service, back up and move that file out of the state directory, update the environment and restart. Other options apply on restart. Store backup files privately. Secrets in the state files are plaintext with file mode 0600. To rotate generated access details, stop the service and move `credentials.json` aside, then restart and retrieve the new credentials. This also rotates generated proxy credentials.

### Domain and HTTPS

Point your domain's A/AAAA records to the host. For automatic Let's Encrypt certificates, allow direct inbound TCP 443 and set the following in `/etc/matsurify-gateway.env`. Enabling this accepts the ACME provider's terms. The first HTTPS visit triggers issuance via TLS-ALPN-01. Cache files live under the state directory.

```ini
DOMAIN=gateway.example.com
WEB_BIND=0.0.0.0
WEB_PORT=443
AUTO_TLS=true
```

Restart and use the domain with the original random path. In manual Docker, publish host 443 to container 9090, keep `WEB_PORT=9090` and use the external port in your browser. For existing certificates, disable automatic TLS and supply readable absolute paths to `TLS_CERT` and `TLS_KEY`, then restart after renewal. Keep plain HTTP on loopback or behind a trusted TLS terminator. Panel TLS does not encrypt proxy authentication. Use SSH, a private network and firewall rules for remote proxies.

## Operations

Use these commands for the one-line install. See [removal options](../README.md#remove). A purge removes the managed configuration and data. The disabled service account or cached Docker image remains.

```sh
sudo matsurify status
sudo matsurify credentials
sudo matsurify restart
sudo matsurify logs
```

Change `HTTP_PORT` in `/etc/matsurify-gateway.env`. Run `sudo matsurify restart` for native installs or rerun the Docker installer. Reapply persistent APT or Docker proxy settings after changing the port. If you enable custom proxy authentication, supply credentials in the client. The automatic APT and Docker settings assume the default local proxy without authentication.

If no server becomes active, check the event log, expiry, server clock, DNS, access to the subscription host and probe URL, and strict routing rules. A host blocked from the default probe can use its own reliable 204 endpoint. For small machines try `WORKERS=2` and `CHECK_INTERVAL=2m`. Actual memory usage depends on connections and profile count.

## Development and releases

Use Go 1.26.12 or newer, curl, unzip and sha256sum. Run `go test -race ./...` with `TEST_XRAY` set to an absolute Xray executable for local VLESS integration tests. Run `VERSION=v0.2.1 scripts/package-all.sh` to create the five bundles and checksums. The [workflow](../.github/workflows/release.yml) tests pushes and pull requests. A version tag such as `v0.2.1` builds the archives, publishes a three-platform GHCR image and creates a GitHub Release. The GHCR image is public.

Gateway code is [MIT](../LICENSE). The bundled unmodified Xray-core binary has its own license and [source](https://github.com/XTLS/Xray-core/tree/v26.11.9). See [NOTICE](../NOTICE).
