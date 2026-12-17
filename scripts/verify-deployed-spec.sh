#!/usr/bin/env bash
set -euo pipefail

base=${SPEC_BASE:-origin/main}
# A workflow-only PR can still verify its pin without requiring a fresh deploy.
if [[ -n "${SPEC_BASE:-}" ]] && git diff --quiet "$base" -- openapi.yaml openapi-source.lock.json c1-overlays; then
  exec bin/specinputs verify
fi

if ! git cat-file -e "$base:openapi-source.lock.json" &&
  git show "$base:openapi.yaml" | cmp -s - openapi.yaml &&
  jq -e '(.c1_revision == null) and (.overlays == [])' openapi-source.lock.json > /dev/null; then
  bin/specinputs verify
else
  bin/specinputs verify-deployed
fi
