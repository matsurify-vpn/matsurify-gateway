#!/bin/sh
set -eu
name=matsurify-gateway
dest=/opt/$name
state=/var/lib/$name
config=/etc/$name.env
marker=/etc/$name.install
helper=/usr/local/bin/matsurify
volume=$name-data
fail() { echo "$*" >&2; exit 1; }
mode=native
ask=no
link=${SUB_URL:-}
unset SUB_URL
for arg in "$@"; do
  case "$arg" in
    --docker) mode=docker ;;
    --ask) ask=yes ;;
    --help) echo 'Usage: install.sh [--docker] [--ask] (or supply SUB_URL_FILE)'; exit 0 ;;
    *) fail 'Unknown option. Use --ask or SUB_URL_FILE to supply a subscription privately.' ;;
  esac
done
[ "$(id -u)" = 0 ] && [ "$(uname -s)" = Linux ] || fail 'Run as root on Linux'
[ -d /run/systemd/system ] || fail 'This installer requires systemd. See the standalone and Compose guides.'
umask 077
if [ -e "$marker" ]; then
  [ "$(head -n 1 "$marker")" = "$mode" ] || fail 'Uninstall the other managed deployment first.'
elif [ -e "$helper" ] || [ -L "$helper" ]; then
  fail "Existing $helper found. No changes made."
fi
if [ -n "${SUB_URL_FILE:-}" ]; then
  [ "$ask" = no ] || fail 'Choose either --ask or SUB_URL_FILE'
  link=$(cat "$SUB_URL_FILE")
  [ -n "$link" ] || fail 'Empty subscription file'
fi
if [ "$ask" = yes ]; then
  saved=$(stty -g </dev/tty) || fail 'Use SUB_URL_FILE without a terminal'
  trap 'stty "$saved" </dev/tty' EXIT
  trap 'exit 1' INT TERM HUP
  printf 'HTTPS subscription URL (hidden): ' >/dev/tty
  stty -echo </dev/tty
  IFS= read -r link </dev/tty
  stty "$saved" </dev/tty
  trap - EXIT INT TERM HUP
  printf '\n' >/dev/tty
  [ -n "$link" ] || fail 'A subscription is required with --ask'
fi
if [ -n "$link" ]; then
  [ "$(printf '%s' "$link" | wc -l)" -eq 0 ] || fail 'Use one subscription per file'
  # Keep credentials and fragments out of the config. The gateway performs
  # the final URL parse and accepts any HTTPS provider endpoint.
  [ "$(printf '%s' "$link" | wc -c)" -le 4096 ] || fail 'Subscription URL exceeds 4096 bytes'
  printf '%s\n' "$link" | LC_ALL=C grep -Eiq '^https://[^/@?#[:space:][:cntrl:]]+([/?][^#[:space:][:cntrl:]]*)?$' ||
    fail 'Expected a valid HTTPS subscription URL'
fi
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  armv7*) arch=armv7 ;;
  i?86) arch=386 ;;
  riscv64) arch=riscv64 ;;
  *) fail 'Unsupported CPU' ;;
esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
base=${RELEASE_URL:-https://github.com/matsurify-vpn/matsurify-gateway/releases/latest/download}
file="$name-linux-$arch.tar.gz"
if [ "$mode" = docker ]; then
  [ ! -e "/etc/systemd/system/$name.service" ] || fail 'Native service already installed'
  command -v docker >/dev/null || fail 'Docker is required. Use the native installer to bootstrap Docker.'
  [ "$(docker context inspect --format '{{.Endpoints.docker.Host}}')" = unix:///var/run/docker.sock ] &&
    [ -z "${DOCKER_HOST:-}" ] || fail 'Use the local system Docker daemon'
  systemctl enable --now docker
  if docker volume inspect "$volume" >/dev/null 2>&1; then
    [ "$(docker volume inspect -f '{{index .Labels "org.matsurify.managed"}}' "$volume")" = true ] || fail 'Volume name already in use'
  else
    docker volume create --label org.matsurify.managed=true "$volume" >/dev/null
  fi
  if docker container inspect "$name" >/dev/null 2>&1; then
    [ -f "$marker" ] && [ "$(docker inspect -f '{{index .Config.Labels "org.matsurify.managed"}}' "$name")" = true ] ||
      fail 'Container name already in use'
  fi
  image=${GATEWAY_IMAGE:-ghcr.io/matsurify-vpn/matsurify-gateway:latest}
  if [ -z "${GATEWAY_IMAGE:-}" ]; then docker pull "$image"; fi
  # The host helper is copied out of the selected image, including offline installs.
  cid=$(docker create "$image")
  docker cp "$cid:/usr/local/bin/matsurify" "$tmp/matsurify.sh" || { docker rm "$cid" >/dev/null; fail 'Missing host helper'; }
  docker rm "$cid" >/dev/null
else
  if [ -n "${OFFLINE_DIR:-}" ]; then
    cp "$OFFLINE_DIR/$file" "$OFFLINE_DIR/SHA256SUMS" "$tmp/"
  else
    for asset in "$file" SHA256SUMS; do
      curl -fsSL --retry 3 "$base/$asset" -o "$tmp/$asset"
    done
  fi
  (cd "$tmp" && awk -v f="$file" '$2==f { print }' SHA256SUMS | sha256sum -c -)
  tar -xzf "$tmp/$file" -C "$tmp"
fi
[ -s "$tmp/matsurify.sh" ] || fail 'Unsupported release'
if [ ! -e "$config" ]; then
  if [ -n "${ENV_FILE:-}" ]; then
    install -m 600 "$ENV_FILE" "$config"
  elif [ "$mode" = native ]; then
    install -m 600 "$tmp/.env.example" "$config"
  else
    printf 'HTTP_PORT=8080\nSOCKS_PORT=1080\nWEB_PORT=9090\nWEB_ENABLED=true\n' >"$config"
  fi
fi
# The installer owns these paths. Keep the helper and service pointed at the same state.
if grep -Eq '^[[:space:]]*DATA_DIR=' "$config"; then fail 'Use the default DATA_DIR with the installer'; fi
port=$(sed -n 's/^HTTP_PORT=//p' "$config" | tail -1)
port=${port:-8080}
case "$port" in *[!0-9]*) fail 'Expected HTTP_PORT=number' ;; esac
[ "$port" -ge 1 ] && [ "$port" -le 65535 ] || fail 'Invalid HTTP_PORT'
[ -d /usr/local/bin ] || install -d -m 755 /usr/local/bin
install -m 755 "$tmp/matsurify.sh" "$helper"
if [ "$mode" = native ]; then
  if ! getent group "$name" >/dev/null; then groupadd --system "$name"; fi
  if ! id "$name" >/dev/null 2>&1; then
    useradd --system --gid "$name" --home-dir "$state" --shell /usr/sbin/nologin "$name"
  fi
  install -d -m 700 -o "$name" -g "$name" "$state"
  install -d -m 755 "$dest"
  install -m 755 "$tmp/$name" "$tmp/xray" "$dest/"
  install -m 644 "$tmp/$name.service" /etc/systemd/system/
  systemctl daemon-reload
  systemctl enable "$name"
  if [ -n "$link" ]; then
    systemctl stop "$name"
    printf '%s\n' "$link" | systemd-run --quiet --wait --pipe --collect \
      -p "User=$name" -p "Group=$name" -p "EnvironmentFile=$config" \
      -E "DATA_DIR=$state" "$dest/$name" set-link || { systemctl start "$name"; fail 'Cannot save subscription'; }
  fi
  systemctl restart "$name"
else
  if [ -z "$link" ]; then link=$(sed -n 's/^SUB_URL=//p' "$config" |tail -1); fi
  sed '/^SUB_URL=/d' "$config" >"$tmp/docker.env"
  if docker container inspect "$name" >/dev/null 2>&1; then
    docker stop "$name" >/dev/null
    docker rm "$name" >/dev/null
  fi
  if [ -n "$link" ]; then
    printf '%s\n' "$link" | docker run --rm -i --network none --read-only --cap-drop=ALL \
      --env-file "$tmp/docker.env" -v "$volume:/data" "$image" set-link
  fi
  docker run -d --name "$name" --restart=always --label org.matsurify.managed=true \
    --network host --read-only --cap-drop=ALL --security-opt=no-new-privileges \
    --env-file "$tmp/docker.env" -e PROXY_BIND=127.0.0.1 -e WEB_BIND=127.0.0.1 \
    -v "$volume:/data" "$image" >/dev/null
fi
if [ -n "$link" ] && grep -q '^SUB_URL=.' "$config"; then sed -i 's/^SUB_URL=.*/SUB_URL=/' "$config"; fi
printf '%s\n%s\n' "$mode" "$port" >"$marker"
chmod 644 "$marker"
sleep 2
if [ "$mode" = native ]; then
  systemctl is-active --quiet "$name" || fail 'Startup failed. See sudo matsurify logs'
else
  [ "$(docker inspect -f '{{.State.Status}}' "$name")" = running ] || fail 'Startup failed. See sudo matsurify logs'
fi
"$helper" credentials </dev/null
echo "Auto-start enabled ($mode). HTTP proxy: http://127.0.0.1:$port"
echo 'Test after route selection: matsurify test'
echo 'Change subscription: sudo matsurify set-link'
