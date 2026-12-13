#!/bin/sh
set -eu

out="${1:-data}"
commit="92544220a49018dc560d13c82cb8088f511f720b"
sha256="593cd3f9867b9403ad734d9b353ae2dea8a0cab02cfb84a06fbce0e0e48dba48"
url="https://raw.githubusercontent.com/lang-uk/ukrainian-word-stress-dictionary/${commit}/stress.txt"

mkdir -p "$out"
if [ -f "$out/stress.txt.gz" ]; then
  echo "stress dictionary already present in $out"
  exit 0
fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL --retry 3 -o "$tmp/stress.txt" "$url"
echo "$sha256  $tmp/stress.txt" | sha256sum -c -
gzip -9 -c "$tmp/stress.txt" > "$out/stress.txt.gz"
echo "stress dictionary saved to $out/stress.txt.gz"
