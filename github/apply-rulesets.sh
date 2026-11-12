#!/usr/bin/env bash
# Creates or updates every ruleset of rulesets/ in every repository of repos.json.
# The required status checks of the "main" ruleset come from repos.json.
# Usage: apply-rulesets.sh [--dry-run] [repo...]
set -euo pipefail

cd "$(dirname "$0")"

dry_run=false
if [ "${1:-}" = "--dry-run" ]; then
  dry_run=true
  shift
fi

owner=$(jq -r .owner repos.json)
if [ "$#" -gt 0 ]; then
  repos=("$@")
else
  mapfile -t repos < <(jq -r '.repos | keys[]' repos.json)
fi

github_actions_app_id=15368

for repo in "${repos[@]}"; do
  checks=$(jq -c --arg repo "$repo" '.repos[$repo] // error("unknown repo \($repo)")' repos.json)
  for file in rulesets/*.json; do
    name=$(jq -r .name "$file")
    body=$(jq --argjson checks "$checks" --argjson app "$github_actions_app_id" '
      .rules |= (
        map(if .type == "required_status_checks"
            then .parameters.required_status_checks = ($checks | map({context: ., integration_id: $app}))
            else . end)
        | map(select(.type != "required_status_checks" or (.parameters.required_status_checks | length) > 0))
      )' "$file")

    if $dry_run; then
      echo "== $owner/$repo: $name"
      echo "$body"
      continue
    fi

    id=$(gh api "repos/$owner/$repo/rulesets" --jq ".[] | select(.name == \"$name\") | .id")
    if [ -n "$id" ]; then
      gh api --method PUT "repos/$owner/$repo/rulesets/$id" --input - <<<"$body" >/dev/null
      echo "updated $owner/$repo: $name"
    else
      gh api --method POST "repos/$owner/$repo/rulesets" --input - <<<"$body" >/dev/null
      echo "created $owner/$repo: $name"
    fi
  done
done
