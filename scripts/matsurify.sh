#!/bin/sh
# Matsurify Gateway host helper
set -eu
name=matsurify-gateway
dest=/opt/$name
state=/var/lib/$name
config=/etc/$name.env
marker=/etc/$name.install
volume=$name-data
fail() { echo "$*" >&2; exit 1; }
usage() {
  echo 'matsurify run COMMAND [ARGS...] | test'
  echo 'sudo matsurify status | logs | credentials | restart | set-link | clear-link'
  echo 'sudo matsurify apt on|off | docker-proxy on|off | uninstall [--purge]'
}
if [ "$#" = 0 ] || [ "$1" = --help ]; then usage; exit 0; fi
[ -r "$marker" ] || fail 'No managed installation found'
mode=$(sed -n '1p' "$marker")
port=$(sed -n '2p' "$marker")
case "$mode" in native|docker) ;; *) fail 'Invalid installation mode' ;; esac
case "$port" in ''|*[!0-9]*) fail 'Invalid HTTP port' ;; esac
proxy=http://127.0.0.1:$port
action=$1
shift
case "$action" in
  run)
    [ "$#" -gt 0 ] || fail 'Usage: matsurify run COMMAND [ARGS...]'
    proxy=${MATSURIFY_PROXY:-$proxy}
    bypass=${NO_PROXY:-${no_proxy:-localhost,127.0.0.1,::1}}
    export http_proxy="$proxy" https_proxy="$proxy" HTTP_PROXY="$proxy" HTTPS_PROXY="$proxy"
    export NO_PROXY="$bypass" no_proxy="$bypass"
    exec "$@"
    ;;
  test)
    exec curl --noproxy '' --proxy "${MATSURIFY_PROXY:-$proxy}" -fsS --max-time 15 \
      -o /dev/null -w 'HTTP %{http_code}\n' https://example.com/
    ;;
esac
[ "$(id -u)" = 0 ] || fail "Run sudo matsurify $action"
umask 077

container_check() {
  [ "$(docker context inspect --format '{{.Endpoints.docker.Host}}')" = unix:///var/run/docker.sock ] &&
    [ -z "${DOCKER_HOST:-}" ] || fail 'Use the local system Docker daemon'
  [ "$(docker inspect -f '{{index .Config.Labels "org.matsurify.managed"}}' "$name")" = "true" ] ||
    fail 'No managed container found'
}

native_command() {
  systemd-run --quiet --wait --pipe --collect -p "User=$name" -p "Group=$name" \
    -p "EnvironmentFile=$config" -p "WorkingDirectory=$state" \
    -E "DATA_DIR=$state" "$dest/$name" "$1"
}

write_link() {
  if [ "$mode" = docker ]; then
    image=$(docker inspect -f '{{.Image}}' "$name") || return 1
    docker run --rm -i --network none --read-only --cap-drop=ALL \
      --env-file "$config" -v "$volume:/data" "$image" "$1"
  else
    native_command "$1"
  fi
}

change_link() {
  link=''
  if [ "$action" = set-link ]; then
    if [ -t 0 ]; then
      saved=$(stty -g)
      trap 'stty "$saved"' EXIT
      trap 'exit 1' INT TERM HUP
      printf 'HTTPS subscription URL (hidden): ' >&2
      stty -echo
      IFS= read -r link || [ -n "$link" ] || fail 'Missing URL'
      stty "$saved"
      trap - EXIT INT TERM HUP
      printf '\n' >&2
    else
      IFS= read -r link || [ -n "$link" ] || fail 'Missing URL'
    fi
    [ "$(printf '%s' "$link" | wc -c)" -le 4096 ] || fail 'Subscription URL exceeds 4096 bytes'
    printf '%s\n' "$link" | LC_ALL=C grep -Eiq '^https://[^/@?#[:space:][:cntrl:]]+([/?][^#[:space:][:cntrl:]]*)?$' ||
      fail 'Expected a valid HTTPS subscription URL'
  fi
  if [ "$mode" = docker ]; then
    container_check
    docker stop "$name" >/dev/null
  else
    systemctl stop "$name"
  fi
  result=0
  printf '%s\n' "$link" | write_link "$action" || result=$?
  if [ "$result" = 0 ] && grep -q '^SUB_URL=.' "$config"; then
    sed -i 's/^SUB_URL=.*/SUB_URL=/' "$config"
  fi
  if [ "$result" = 0 ] && [ "$action" = clear-link ] && grep -qx WEB_ENABLED=false "$config"; then
    if [ "$mode" = docker ]; then docker update --restart=no "$name" >/dev/null
    else systemctl disable "$name"; fi
    echo 'Subscription removed. Headless gateway paused until set-link.'
    return
  fi
  if [ "$mode" = docker ]; then
    docker update --restart=always "$name" >/dev/null
    docker start "$name" >/dev/null
  else
    systemctl enable --now "$name"
  fi
  [ "$result" = 0 ] || fail 'Failed to update subscription'
  echo 'Subscription settings updated.'
}

# Only remove files created by these commands. A pre-existing file is never overwritten.
signature='# Managed by Matsurify Gateway'
aptfile=/etc/apt/apt.conf.d/90matsurify
dockerfile=/etc/systemd/system/docker.service.d/90-matsurify.conf
manage_proxy() {
  case "$1" in
    apt) file=$aptfile; [ -d /etc/apt/apt.conf.d ] || fail 'APT is not installed' ;;
    docker-proxy) file=$dockerfile; systemctl cat docker.service >/dev/null || fail 'Docker system service not found' ;;
  esac
  if [ -L "$file" ] || { [ -e "$file" ] && [ "$(head -n 1 "$file")" != "$signature" ]; }; then
    fail "Refusing to overwrite $file"
  fi
  case "$2" in
    on)
      mkdir -p "$(dirname "$file")"
      tmp=$(mktemp "$file.XXXXXX")
      {
        echo "$signature"
        if [ "$1" = apt ]; then
          printf 'Acquire::http::Proxy "%s";\nAcquire::https::Proxy "%s";\n' "$proxy" "$proxy"
        else
          printf '[Service]\nEnvironment="HTTP_PROXY=%s" "HTTPS_PROXY=%s" "NO_PROXY=localhost,127.0.0.1,::1"\n' "$proxy" "$proxy"
        fi
      } >"$tmp"
      chmod 644 "$tmp"
      mv "$tmp" "$file"
      ;;
    off) if [ -e "$file" ]; then rm "$file"; else return; fi ;;
    *) fail "Usage: sudo matsurify $1 on|off" ;;
  esac
  if [ "$1" = docker-proxy ]; then
    systemctl daemon-reload
    systemctl restart docker
  fi
  echo "$1: $2"
}

uninstall() {
  case "$1" in ''|--purge) ;; *) fail 'Usage: sudo matsurify uninstall [--purge]' ;; esac
  if [ -f "$dockerfile" ] && [ "$(head -n 1 "$dockerfile")" = "$signature" ]; then
    fail 'First run sudo matsurify docker-proxy off (restarts Docker).'
  fi
  if [ -f "$aptfile" ] && [ "$(head -n 1 "$aptfile")" = "$signature" ]; then
    manage_proxy apt off
  fi
  if [ "$mode" = docker ]; then
    container_check
    docker stop "$name" >/dev/null
    docker rm "$name" >/dev/null
    if [ "$1" = --purge ]; then docker volume rm "$volume"; fi
  else
    systemctl disable --now "$name"
    rm -f "/etc/systemd/system/$name.service" "$dest/$name" "$dest/xray"
    systemctl daemon-reload
    rmdir "$dest" 2>/dev/null || true
    if [ "$1" = --purge ]; then
      rm -rf -- "$state"
    fi
  fi
  if [ "$1" = --purge ]; then rm -f "$config"; else echo 'Kept configuration and data for reinstall.'; fi
  rm -f "$marker" /usr/local/bin/matsurify
  echo 'Matsurify Gateway uninstalled.'
}

case "$action" in
  set-link|clear-link) [ "$#" = 0 ] || fail 'Pass the link on standard input, not as an argument'; change_link ;;
  apt|docker-proxy) manage_proxy "$action" "${1:-}" ;;
  uninstall) uninstall "${1:-}" ;;
  credentials|restart|logs|status)
    if [ "$mode" = docker ]; then
      container_check
      case "$action" in
        credentials) docker exec "$name" /usr/bin/matsurify-gateway credentials ;;
        restart) docker restart "$name" ;;
        logs) docker logs --tail 50 -f "$name" ;;
        status) docker inspect -f '{{.State.Status}} (restart={{.HostConfig.RestartPolicy.Name}})' "$name" ;;
      esac
    else
      case "$action" in
        credentials) native_command credentials </dev/null ;;
        restart)
          new_port=$(sed -n 's/^HTTP_PORT=//p' "$config" | tail -1)
          new_port=${new_port:-8080}
          case "$new_port" in *[!0-9]*) fail 'Expected HTTP_PORT=number' ;; esac
          [ "$new_port" -ge 1 ] && [ "$new_port" -le 65535 ] || fail 'Invalid HTTP_PORT'
          systemctl restart "$name"
          if [ "$new_port" != "$port" ]; then
            printf '%s\n%s\n' "$mode" "$new_port" >"$marker"
            echo 'HTTP port changed. Reapply any persistent APT or Docker proxy settings.'
          fi
          ;;
        logs) journalctl -u "$name" -n 50 -f ;;
        status) systemctl --no-pager status "$name" ;;
      esac
    fi
    ;;
  *) usage; exit 1 ;;
esac
