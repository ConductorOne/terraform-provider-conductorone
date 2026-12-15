#!/usr/bin/env bash
set -euo pipefail

if ! git cat-file -e "$BASE_SHA:openapi-source.lock.json" &&
  git show "$BASE_SHA:openapi.yaml" | cmp -s - openapi.yaml &&
  jq -e '(.c1_revision == null) and (.overlays == [])' openapi-source.lock.json > /dev/null; then
  go run ./tools/specinputs verify
else
  go run ./tools/specinputs verify-deployed
fi
