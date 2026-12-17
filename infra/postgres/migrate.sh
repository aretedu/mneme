#!/bin/sh
set -eu

database="${MNEME_MIGRATE_DATABASE_URL:?}"

run() {
	schema="$1"
	module="$2"
	path="$3"
	echo "migrate ${schema}.${module}"
	migrate -path "/src/${path}" -database "${database}&search_path=${schema}&x-migrations-table=${module}_schema_migrations" up
}

run users accounts internal/users/accounts/adapter/out/postgres/migrations
run users identity internal/users/identity/adapter/out/postgres/migrations
run users agents internal/users/agents/adapter/out/postgres/migrations
run users audit kit/audit/migrations

run cards decks internal/cards/decks/adapter/out/postgres/migrations
run cards cards internal/cards/cards/adapter/out/postgres/migrations
run cards review internal/cards/review/adapter/out/postgres/migrations
run cards plugins internal/cards/plugins/adapter/out/postgres/migrations
run cards audit kit/audit/migrations

run drive files internal/drive/files/adapter/out/postgres/migrations
run drive audit kit/audit/migrations

run billing subscriptions internal/billing/subscriptions/adapter/out/postgres/migrations
run billing audit kit/audit/migrations

run assistant concierge internal/assistant/concierge/adapter/out/postgres/migrations
run assistant usage internal/assistant/usage/adapter/out/postgres/migrations
run assistant audit kit/audit/migrations

run admin journal internal/admin/journal/adapter/out/postgres/migrations
run admin visits internal/admin/visits/adapter/out/postgres/migrations
