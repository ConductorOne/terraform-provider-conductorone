#!/usr/bin/env bash
set -euo pipefail

git add -- openapi.yaml openapi-source.lock.json
if [[ -d c1-overlays ]] || [[ -n "$(git ls-files -- c1-overlays)" ]]; then
  git add -A -- c1-overlays
fi
if git diff --cached --quiet; then exit 0; fi
revision=$(jq -er .c1_revision openapi-source.lock.json)
digest=$(jq -er .openapi_sha256 openapi-source.lock.json)
branch="automation/terraform-spec-$revision-${digest:0:12}"
existing_pr=$(gh pr list --state all --head "$branch" --json number --jq '.[].number')
if [[ -n "$existing_pr" ]]; then exit 0; fi
git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
git commit -m "Pin Terraform inputs from C1 ${revision:0:12}"
printf 'branch=%s\nrevision=%s\n' "$branch" "$revision" >> "$GITHUB_OUTPUT"
