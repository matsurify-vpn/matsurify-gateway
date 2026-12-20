#!/bin/sh
set -eu
name=matsurify-gateway
if [ "$(id -u)" != 0 ] || [ ! -d /run/systemd/system ]; then
  echo 'Run as root on Linux with systemd. See README for standalone mode.' >&2
  exit 1
fi
umask 077
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  armv7*) arch=armv7 ;;
  i?86) arch=386 ;;
  riscv64) arch=riscv64 ;;
  *) echo 'Unsupported CPU' >&2; exit 1 ;;
esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
base=${RELEASE_URL:-https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download}
file="$name-linux-$arch.tar.gz"
if [ -n "${OFFLINE_DIR:-}" ]; then
  cp "$OFFLINE_DIR/$file" "$OFFLINE_DIR/SHA256SUMS" "$tmp/"
else
  for asset in "$file" SHA256SUMS; do
    curl -fsSL --retry 3 "$base/$asset" -o "$tmp/$asset"
  done
fi
cd "$tmp"
awk -v f="$file" '$2==f { print }' SHA256SUMS | sha256sum -c -
tar -xzf "$file"
if ! getent group "$name" >/dev/null; then groupadd --system "$name"; fi
if ! id "$name" >/dev/null 2>&1; then
  useradd --system --gid "$name" --home-dir "/var/lib/$name" --shell /usr/sbin/nologin "$name"
fi
dest="/opt/$name"
install -d -m 755 "$dest"
install -m 755 "$name" xray "$dest/"
install -m 644 "$name.service" /etc/systemd/system/
if [ ! -e "/etc/$name.env" ]; then
  if [ -n "${ENV_FILE:-}" ]; then
    install -m 600 "$ENV_FILE" "/etc/$name.env"
  else
    install -m 600 .env.example "/etc/$name.env"
  fi
fi
systemctl daemon-reload
systemctl enable "$name"
systemctl restart "$name"
sleep 2
if ! systemctl is-active --quiet "$name"; then
  echo "Startup failed. See journalctl -u $name" >&2
  exit 1
fi
systemctl show "$name" -p MainPID
echo "Current access details (keep private)"
# Run in the service context so systemd parses the environment file.
systemd-run --quiet --wait --pipe --collect -p "User=$name" -p "Group=$name" \
  -p "EnvironmentFile=/etc/$name.env" -p "WorkingDirectory=/var/lib/$name" \
  -E "DATA_DIR=/var/lib/$name" "$dest/$name" credentials
