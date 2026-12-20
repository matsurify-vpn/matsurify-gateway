# Matsurify Gateway

**[English](README.md) · [فارسی](README.fa.md)**

Run an Xray client on Linux and share its connection with local applications over HTTP CONNECT or SOCKS5 (TCP). One Go process serves the bilingual panel and manages one Xray process. No database, external fonts, browser runtime or Node.js is required on the server.

![English dashboard showing server latency, subscription balance and routing](docs/dashboard-en.png)

The screenshot uses sample subscription data in the running panel. Measurements depend on your network.

## Quick install

On a Linux host with systemd, curl, sudo, tar, CA certificates and sha256sum, run the following after a release is published. Review [install.sh](install.sh) before running downloaded code as root.

```sh
curl -fsSL https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download/install.sh | sudo sh
```

The installer selects your CPU architecture, checks the archive against the release checksum, installs both programs and starts a dedicated service. Save the **entire URL including its random path and trailing slash**, username and password printed in the terminal. The default panel and both proxies listen on the server's loopback interface.

From your laptop, keep this tunnel open, replacing `user@server` with your SSH destination.

```sh
ssh -N -L 9090:127.0.0.1:9090 -L 8080:127.0.0.1:8080 -L 1080:127.0.0.1:1080 user@server
```

1. Open the printed `http://127.0.0.1:9090/<random-path>/` URL and sign in.
2. Select **Manage** and paste the link from [@Matsurify_Bot](https://t.me/Matsurify_Bot). Only `https://sub.matsurify.com/<token>` is accepted. Do not paste individual node links. Other domains, redirects, extra path segments and query strings are rejected.
3. Wait for a server to show **Active**. Configure your application with HTTP `127.0.0.1:8080` or SOCKS5 `127.0.0.1:1080`. Use proxy-side DNS for SOCKS5.

```sh
curl -I -x http://127.0.0.1:8080 https://example.com
curl -I -x socks5h://127.0.0.1:1080 https://example.com
```

If authentication is enabled, add `--proxy-user USERNAME` to curl and enter the **proxy** password when prompted. Proxy and panel credentials are separate.

## Offline installation and standalone mode

If GitHub is inaccessible on the destination server, download the matching archive, `SHA256SUMS` and `install.sh` from the **same trusted release** elsewhere and transfer them together. For a local build these files are in `dist/`. The installer needs no internet connection in offline mode.

| Linux machine | Archive suffix |
| --- | --- |
| x86_64 | amd64 |
| aarch64 | arm64 |
| armv7l | armv7 |
| i686 | 386 |
| riscv64 | riscv64 |

```sh
sudo env OFFLINE_DIR="$PWD" sh ./install.sh
```

Alternatively, run without root, systemd or containers from a private writable directory. Adjust the archive name for your CPU.

```sh
grep '  matsurify-gateway-linux-amd64.tar.gz$' SHA256SUMS | sha256sum -c - && tar xzf matsurify-gateway-linux-amd64.tar.gz && ./matsurify-gateway
```

The adjacent Xray binary is discovered automatically. State lives under `./data`. Run `./matsurify-gateway credentials` in the same directory to recover access. Network access to the subscription, nodes and test endpoint is still required. Offline installation does not guarantee connectivity from a particular network.

## Docker

Once the package is public, this command starts the service and prints credentials. Named storage keeps your settings across restarts.

```sh
docker run -d --name matsurify --restart unless-stopped --read-only -v matsurify-data:/data -p 127.0.0.1:9090:9090 -p 127.0.0.1:8080:8080 -p 127.0.0.1:1080:1080 ghcr.io/matsurify-vpn/matsurify-gateway:latest && docker exec matsurify /usr/bin/matsurify-gateway credentials
```

From a source checkout, use `docker compose up -d --build` and `docker compose exec gateway /usr/bin/matsurify-gateway credentials`. Use `docker compose logs -f` for events. Set environment variables under `environment` in [compose.yaml](compose.yaml). Keep the in-container binds at `0.0.0.0` and publish only to host loopback. Change the host port on the left of each mapping if needed. The UI shows the internal listener ports.

For disconnected hosts, save the image for the target architecture on a connected machine using `docker save IMAGE | gzip > gateway.tar.gz`. Transfer it and use `docker load -i gateway.tar.gz`, then use the loaded tag in the command above. The container runs as UID 65532 and needs a writable `/data`.

## Kubernetes

Use a namespace with a default StorageClass and a public or preloaded image. For initial settings you may first run `kubectl create secret generic matsurify-gateway-env --from-env-file=container.env` with only the desired overrides. Do not copy loopback binds from the native example into a pod.

```sh
kubectl apply -f deploy/kubernetes.yaml && kubectl rollout status deployment/matsurify-gateway && kubectl exec deploy/matsurify-gateway -- /usr/bin/matsurify-gateway credentials && kubectl port-forward svc/matsurify-gateway 9090:9090 8080:8080 1080:1080
```

Keep port-forward running. The manifest uses one replica, a 64 MiB PVC, a ClusterIP service and a TCP check on the SOCKS listener. Readiness indicates process availability, not subscription health. If changing internal ports, adjust the service and readiness probe too. For offline clusters, import the image into each eligible node's runtime and set the matching image tag. Restrict service access with your cluster's network policy. Deleting the PVC can remove all saved data.

## Routing, quota and alerts

- **Lowest latency** sends a real HTTP request through each Xray SOCKS path. A 2xx response counts as available. Latency includes setup through the response headers. To avoid flapping, a healthy current node stays selected within 15 ms or 10% of the best latency, whichever is larger.
- **First available** uses feed order. **Prefer locations** tries country codes in order, then falls back to others. **Only selected locations** never falls back outside the list. **Pin** requires one exact node. Selecting a strict rule closes existing client connections. Automatic changes normally affect new connections. Replacing the core closes old connections.
- Country codes come from flag emoji or a standalone two-letter uppercase code in the node label. Unrecognized labels use `OTHER`. No IP geolocation is performed. Strict rules rely on the provider's labels.
- **Check latency** probes all nodes. **Test** downloads up to 4 MiB through one node and reports Mbps. It consumes quota and does not determine routing. The default download is 2 MB. Upload, download, total and expiry come from `Subscription-Userinfo`. Remaining GB uses decimal units. Missing or zero totals display as unavailable.
- **Notifications** accepts a Telegram bot token and chat ID, a private HTTPS webhook URL, or both. Start the bot in the destination chat and grant it permission to send. Save, then test the saved channels. Webhooks receive JSON such as `{"At":"2026-01-01T10:00:00Z","Message":"Disconnected"}`. Delivery is best effort from the host, including when a tunnel fails. Blocked Telegram endpoints require separate host connectivity. The most recent 100 events stay in memory.
- Supported inputs include plain or Base64 URI lists and inline Clash proxies for common VLESS, VMess, Trojan and Shadowsocks profiles. Xray transports include TCP, WS, gRPC, HTTPUpgrade and XHTTP, with TLS or REALITY where applicable. Unsupported options, plugins, provider references, TUIC, Hysteria2 and arbitrary Xray JSON are outside this parser. Up to 128 distinct nodes and 4 MiB per feed. A failed fetch keeps the current in-memory profiles until restart. Replacing the URL clears the previous subscription immediately.

## Configuration

See [.env.example](.env.example). For a custom first install, copy it to a private file, set mode 600, edit it and run `sudo env ENV_FILE="$PWD/gateway.env" sh ./install.sh`. For headless operation set `WEB_ENABLED=false` and provide `SUB_URL` on first start. The standalone binary reads process environment variables. It does not automatically source files.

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

Restart and use the domain with the original random path. In Docker, publish host 443 to container 9090, keep `WEB_PORT=9090` and use the external port in your browser. For existing certificates, disable automatic TLS and supply readable absolute paths to `TLS_CERT` and `TLS_KEY`, then restart after renewal. Keep plain HTTP on loopback or behind a trusted TLS terminator. Panel TLS does not encrypt proxy authentication. Use SSH, a private network and firewall rules for remote proxies.

## Operations

```sh
sudo systemctl status matsurify-gateway
sudo journalctl -u matsurify-gateway -f
sudo systemctl restart matsurify-gateway
sudo cat /var/lib/matsurify-gateway/credentials.json
```

The service reads `/etc/matsurify-gateway.env`. The credentials file also contains reserved proxy credentials. Explicit environment credentials take precedence. Rerun the installer to upgrade without overwriting existing state or configuration. To remove the service, stop and disable it with `sudo systemctl disable --now matsurify-gateway`, remove its unit from `/etc/systemd/system/` and binaries from `/opt/matsurify-gateway/`, then run `sudo systemctl daemon-reload`. Keep state and configuration until you no longer need them.

If no server becomes active, check the event log, expiry, server clock, DNS, access to the subscription host and probe URL, and strict routing rules. A host blocked from the default probe can use its own reliable 204 endpoint. For small machines try `WORKERS=2` and `CHECK_INTERVAL=2m`. Actual memory usage depends on connections and profile count.

## Development and releases

Use Go 1.26.12 or newer, curl, unzip and sha256sum. Run `go test -race ./...` with `TEST_XRAY` set to an absolute Xray executable for local VLESS integration tests. Run `VERSION=v0.1.0 scripts/package-all.sh` to create the five bundles and checksums. The [workflow](.github/workflows/release.yml) tests pushes and pull requests. A version tag such as `v0.1.0` builds the archives, publishes a three-platform GHCR image and creates a GitHub Release. Make the GHCR package public on first publication for anonymous pulls.

Gateway code is [MIT](LICENSE). The bundled unmodified Xray-core binary has its own license and [source](https://github.com/XTLS/Xray-core/tree/v26.11.9). See [NOTICE](NOTICE).
