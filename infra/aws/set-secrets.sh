#!/bin/bash
set -euo pipefail

secret="${1:?usage: set-secrets.sh <secret name>}"
keys=(google_client_id google_client_secret jev_api_key anthropic_api_key concierge_webhook_url)

current=$(aws secretsmanager get-secret-value --secret-id "$secret" --query SecretString --output text)

for key in "${keys[@]}"; do
	if jq -e --arg k "$key" '.[$k] // "" | length > 0' <<<"$current" >/dev/null; then
		state="set"
	else
		state="empty"
	fi

	read -rsp "${key} (${state}, Enter keeps it): " value
	echo

	if [ -n "$value" ]; then
		current=$(jq --arg k "$key" --arg v "$value" '.[$k] = $v' <<<"$current")
	fi
done

input=$(mktemp)
trap 'rm -f "$input"' EXIT
chmod 600 "$input"
jq -n --arg id "$secret" --arg s "$current" '{SecretId: $id, SecretString: $s}' >"$input"

aws secretsmanager put-secret-value --cli-input-json "file://${input}" --query VersionId --output text >/dev/null

echo "updated ${secret}"
