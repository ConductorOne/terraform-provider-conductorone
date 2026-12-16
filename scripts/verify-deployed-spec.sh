#!/usr/bin/env bash
set -euo pipefail

base=${SPEC_BASE:-origin/main}
if ! git cat-file -e "$base:openapi-source.lock.json" &&
  git show "$base:openapi.yaml" | cmp -s - openapi.yaml &&
  jq -e '(.c1_revision == null) and (.overlays == [])' openapi-source.lock.json > /dev/null; then
  bin/specinputs verify
else
  bin/specinputs verify-deployed
fi
