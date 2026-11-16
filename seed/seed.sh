#!/bin/sh
set -eu

user=$1
dir=${2:-/seed}
cards=${CARDS_URL:-http://cards:8080}
audio=${AUDIO_URL:-http://audio:8080}

call() {
	curl -fsS -H "X-User-ID: $user" "$@"
}

existing=$(call "$cards/api/decks")
for file in "$dir"/decks/*.json; do
	name=$(sed -n 's/^    "name": "\(.*\)",$/\1/p' "$file" | head -n 1)
	if printf '%s' "$existing" | grep -qF "\"name\":\"$name\""; then
		echo "deck exists: $name"
		continue
	fi
	deck=$(call -H "Content-Type: application/octet-stream" --data-binary "@$file" "$cards/api/decks/import?format=json" | sed -n 's/.*"deckId":"\([^"]*\)".*/\1/p')
	call -o /dev/null -X PUT -H "Content-Type: application/json" -d '{"visibility":"public"}' "$cards/api/decks/$deck/visibility"
	echo "deck published: $name"
done

characters=$(call "$audio/api/audio/characters")
for file in "$dir"/characters/*.json; do
	name=$(sed -n 's/^  "name": "\(.*\)",$/\1/p' "$file" | head -n 1)
	if printf '%s' "$characters" | grep -qF "\"name\":\"$name\""; then
		echo "character exists: $name"
		continue
	fi
	id=$(call -H "Content-Type: application/json" --data-binary "@$file" "$audio/api/audio/characters" | sed -n 's/^{"id":"\([^"]*\)".*/\1/p')
	call -o /dev/null -X PUT -H "Content-Type: application/json" -d '{"public":true}' "$audio/api/audio/characters/$id/public"
	echo "character published: $name"
done
