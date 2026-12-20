#!/bin/sh
set -eu
version=v26.11.9
case "$1" in
  amd64) arch=64; hash=b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82 ;;
  arm64) arch=arm64-v8a; hash=64ed6858982a7f5eb85d88b811089063bd4f17561f4c8f44e0f1dc8e6f6430be ;;
  armv7|arm) arch=arm32-v7a; hash=19c51e08a6562705fb1cb032a84fd87df21d7e27b194f035be7e754dbe3a97b3 ;;
  386) arch=32; hash=225343a01db48e23c1d3091e7fa45971b0d12c20943927846a4a87da374e384d ;;
  riscv64) arch=riscv64; hash=296884b8601ee95dba31e6664c6121d80e33697382a1f564f05b028e61601a84 ;;
  *) exit 1 ;;
esac
mkdir -p "$2"
cd "$2"
url="https://github.com/XTLS/Xray-core/releases/download/$version/Xray-linux-$arch.zip"
if command -v curl >/dev/null; then
  curl -fsSL --retry 3 "$url" -o core.zip
else
  wget -q -O core.zip "$url"
fi
echo "$hash  core.zip" | sha256sum -c -
unzip -p core.zip xray >xray.new
mv xray.new xray
unzip -p core.zip LICENSE >LICENSE.xray
chmod 755 xray
rm core.zip
