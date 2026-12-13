#!/bin/sh
set -eu

user=$1
dir=${2:-/test}
cards=${CARDS_URL:-http://mneme:8080}

call() {
	curl -fsS -H "X-User-ID: $user" "$@"
}

folder() {
	name=$1
	id=$(call "$cards/api/folders" | tr '{' '\n' | grep -F "\"name\":\"$name\"" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -n 1)
	if [ -z "$id" ]; then
		id=$(call -H "Content-Type: application/json" -d "{\"name\":\"$name\"}" "$cards/api/folders" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -n 1)
	fi
	printf '%s' "$id"
}

english=$(folder "Англійська")
erudition=$(folder "Ерудиція")
existing=$(call "$cards/api/decks")

for file in "$dir"/*.json; do
	name=$(sed -n 's/^    "name": "\(.*\)",$/\1/p' "$file" | head -n 1)
	if printf '%s' "$existing" | grep -qF "\"name\":\"$name\""; then
		echo "deck exists: $name"
		continue
	fi
	deck=$(call -H "Content-Type: application/json" --data-binary "@$file" "$cards/api/decks/import" | sed -n 's/.*"deckId":"\([^"]*\)".*/\1/p')
	case $(basename "$file") in
	english-*) target=$english ;;
	erudition-*) target=$erudition ;;
	*) target= ;;
	esac
	if [ -n "$target" ]; then
		call -o /dev/null -X PUT -H "Content-Type: application/json" -d "{\"folderId\":\"$target\"}" "$cards/api/decks/$deck/folder"
	fi
	echo "deck imported: $name"
done
