#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# Exercise the command wrapper against a temporary install marker as a regular user.
sed "s|^marker=.*|marker=$tmp/installed|" scripts/matsurify.sh >"$tmp/helper"
for mode in native docker; do
  printf '%s\n8181\n' "$mode" >"$tmp/installed"
  sh "$tmp/helper" run sh -ec '
    for url in "$http_proxy" "$https_proxy" "$HTTP_PROXY" "$HTTPS_PROXY"; do
      test "$url" = http://127.0.0.1:8181
    done
    test "$1" = "argument with spaces"
  ' sh 'argument with spaces'
  if sh "$tmp/helper" run false; then echo 'Lost exit status'; exit 1; fi
done
