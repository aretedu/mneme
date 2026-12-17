#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
dir=${TOFU_DIR:-infra/aws}

exec docker run --rm -i --user "$(id -u):$(id -g)" \
	-v "$root:/repo" -w "/repo/$dir" \
	-e HOME=/tmp -e TF_IN_AUTOMATION=1 -e TF_INPUT=0 \
	-e AWS_ACCESS_KEY_ID -e AWS_SECRET_ACCESS_KEY -e AWS_SESSION_TOKEN -e AWS_REGION -e AWS_DEFAULT_REGION \
	-e CLOUDFLARE_API_TOKEN \
	"ghcr.io/opentofu/opentofu:${TOFU_VERSION:-1.13}" "$@"
