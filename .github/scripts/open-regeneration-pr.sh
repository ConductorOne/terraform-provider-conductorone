#!/usr/bin/env bash
set -euo pipefail

git diff --exit-code HEAD -- openapi.yaml openapi-source.lock.json overlay.yaml c1-overlays
bin/specinputs verify
report=$(mktemp)
./bin/check -base origin/main unregistered > "$report"
cat "$report" >> "$GITHUB_STEP_SUMMARY"

git add -A
git commit --allow-empty -m "Regenerate Terraform provider and docs"
git push origin "HEAD:refs/heads/$OUTPUT_BRANCH"
body=$(mktemp)
{
  printf 'This PR pins the Insulator spec and companion overlays from C1 commit `%s` and regenerates the Terraform provider and docs in a separate commit.\n\n' "$C1_REVISION"
  printf '%s\n\n' 'Speakeasy leaves registration to maintainers. Register any resources or data sources listed below before merging, then rerun `make generate-docs`. For integrations, update `getIntegrationResources()`.'
  cat "$report"
} > "$body"
gh pr create --base main --head "$OUTPUT_BRANCH" --title "Regenerate Terraform provider from C1 ${C1_REVISION:0:12}" --body-file "$body"
