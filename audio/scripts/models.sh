#!/bin/sh
set -eu

dir=${1:-models}
catalog=${2:-internal/speech/catalog/voices.json}
mkdir -p "$dir"

jq -r '[.[] | {archive, sha256, model}] | unique_by(.archive) | .[] | "\(.archive) \(.sha256) \(.model)"' "$catalog" |
while read -r url sum model; do
	if [ -f "$dir/$model/tokens.txt" ]; then
		echo "have $model"
		continue
	fi
	tmp=$(mktemp)
	echo "get $model"
	curl -fsSL --retry 3 -o "$tmp" "$url"
	echo "$sum  $tmp" | sha256sum -c - >/dev/null
	tar -xjf "$tmp" -C "$dir" --no-same-owner --exclude='*/espeak-ng-data/*' --exclude='*/espeak-ng-data'
	rm -f "$tmp"
done
