#!/usr/bin/env bash
set -euo pipefail

plan=${1:?usage: plan-summary.sh <plan json>}

changes=$(jq -r '
  [.resource_changes[]? | select(.change.actions != ["no-op"] and .change.actions != ["read"])]
  | map("| `\(.change.actions | join(" → "))` | `\(.address)` |")
  | .[]' "$plan")

echo "### tofu plan"
echo
if [ -z "$changes" ]; then
	echo "No infrastructure changes."
	exit 0
fi

echo "$(grep -c . <<<"$changes") resources change. Attribute values are left out on purpose: the logs of a public repository are public."
echo
echo "| action | resource |"
echo "| --- | --- |"
echo "$changes"
