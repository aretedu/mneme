#!/usr/bin/env bash
set -euo pipefail

base=${MNEME_SMOKE_URL:-http://localhost}
oidc=${MNEME_SMOKE_OIDC:-oidc.localhost:8090}
decks=$(cd "$(dirname "$0")/../decks" && pwd)
work=$(mktemp -d)
run="$(date +%s)-$RANDOM"
signed_in=()

cleanup() {
	for jar in "${signed_in[@]}"; do
		curl -sS -o /dev/null -X DELETE -b "$jar" "$base/api/users/me" || true
	done
	rm -rf "$work"
}
trap cleanup EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

step() {
	echo "== $*"
}

call() {
	local jar=$1 method=$2 path=$3 want=$4
	shift 4
	local status
	status=$(curl -sS -o "$work/body" -w '%{http_code}' -X "$method" -b "$jar" -c "$jar" "$@" "$base$path")
	if [ "$status" != "$want" ]; then
		fail "$method $path: $status, want $want: $(head -c 400 "$work/body")"
	fi
	cat "$work/body"
}

sign_in() {
	local slug=$1 jar="$work/$1.jar" authorize callback
	authorize=$(curl -sS -o /dev/null -w '%{redirect_url}' -b "$jar" -c "$jar" "$base/auth/google/login")
	case $authorize in
	"http://$oidc/"*) ;;
	*) fail "sign-in did not go to the local provider: $authorize" ;;
	esac
	callback=$(curl -sS -o /dev/null -w '%{redirect_url}' --resolve "$oidc:127.0.0.1" \
		--data-urlencode "username=local-$slug" \
		--data-urlencode "claims={\"name\":\"$slug\",\"email\":\"$slug@mneme.local\"}" \
		"$authorize")
	case $callback in
	"$base/auth/google/callback?"*) ;;
	*) fail "provider did not return to the callback: $callback" ;;
	esac
	curl -sS -o /dev/null -b "$jar" -c "$jar" "$callback"
	echo "$jar"
}

step "public pages"
curl -sSf -o /dev/null "$base/"
curl -sSf "$base/auth/status" | jq -e '.authenticated == false' >/dev/null || fail "guest is signed in"
curl -sSf -o /dev/null "$base/skill/SKILL.md"
status=$(curl -sS -o /dev/null -w '%{http_code}' "$base/api/decks")
[ "$status" = 401 ] || fail "GET /api/decks without a session: $status, want 401"

step "sign in two people through the local provider"
author=$(sign_in "smoke-author-$run")
reader=$(sign_in "smoke-reader-$run")
signed_in=("$author" "$reader")
call "$author" GET /api/users/me 200 | jq -e --arg n "smoke-author-$run" '.displayName == $n' >/dev/null || fail "author profile"
call "$reader" GET /auth/status 200 | jq -e '.authenticated' >/dev/null || fail "reader session"

step "writes from a foreign origin are refused"
status=$(curl -sS -o /dev/null -w '%{http_code}' -X POST -b "$author" -H 'Origin: https://evil.example' -H 'Content-Type: application/json' -d '{"name":"x"}' "$base/api/decks")
[ "$status" = 403 ] || fail "foreign origin write: $status, want 403"

step "folders, decks and cards"
folder=$(call "$author" POST /api/folders 201 -H 'Content-Type: application/json' -d '{"name":"smoke"}' | jq -r .id)
deck=$(call "$author" POST /api/decks 201 -H 'Content-Type: application/json' -d '{"name":"smoke deck"}' | jq -r .id)
call "$author" PUT "/api/decks/$deck/folder" 200 -H 'Content-Type: application/json' -d "{\"folderId\":\"$folder\"}" >/dev/null
card=$(call "$author" POST /api/cards 201 -H 'Content-Type: application/json' \
	-d "{\"deckId\":\"$deck\",\"front\":{\"blocks\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"2 + 2\"}]}]},\"back\":{\"blocks\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"4\"}]}]}}" | jq -r .id)
call "$author" GET "/api/cards?deckId=$deck" 200 | jq -e --arg c "$card" '.cards | map(.id) | index($c) != null' >/dev/null || fail "card not listed"

step "photo through the library"
printf '%s' 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==' | base64 -d >"$work/photo.png"
call "$author" PUT "/api/cards/$card/image" 200 -H 'Content-Type: image/png' --data-binary "@$work/photo.png" >/dev/null
call "$author" GET "/api/cards/$card/image" 200 >/dev/null

step "import, export and the registry"
imported=$(call "$author" POST /api/decks/import 201 -H 'Content-Type: application/json' --data-binary "@$decks/english-idioms.json" | jq -r .deckId)
call "$author" GET "/api/decks/$imported/export" 200 | jq -e '.cards | length > 0' >/dev/null || fail "export has no cards"
call "$author" PUT "/api/decks/$imported/visibility" 200 -H 'Content-Type: application/json' -d '{"visibility":"public"}' >/dev/null
call "$reader" GET "/api/registry/decks/$imported" 200 >/dev/null
copy=$(call "$reader" POST "/api/registry/decks/$imported/copy" 201 | jq -r .deckId)

step "review"
next=$(call "$reader" GET "/api/review/queue?deckId=$copy&limit=1" 200 -H 'X-Timezone: Europe/Kyiv' | jq -r '.cards[0].id')
if [ -z "$next" ] || [ "$next" = null ]; then
	fail "review queue is empty"
fi
call "$reader" POST "/api/review/cards/$next" 200 -H 'X-Timezone: Europe/Kyiv' -H 'Content-Type: application/json' -d '{"grade":"good"}' >/dev/null
call "$reader" GET "/api/review/stats?deckId=$copy" 200 -H 'X-Timezone: Europe/Kyiv' >/dev/null

step "billing with the fake provider"
call "$reader" GET /api/billing/subscription 200 >/dev/null

step "account deletion"
for jar in "$author" "$reader"; do
	call "$jar" DELETE /api/users/me 204 >/dev/null
	status=$(curl -sS -o /dev/null -w '%{http_code}' -b "$jar" "$base/api/users/me")
	[ "$status" = 401 ] || fail "deleted account still signed in: $status"
done
signed_in=()

echo "smoke passed"
