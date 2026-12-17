#!/usr/bin/env bash
set -euo pipefail

: "${OUTPUT_BRANCH:?Set the branch for the regeneration PR}"
: "${C1_REVISION:?Set the C1 revision recorded by commit-refreshed-inputs}"

git diff --exit-code HEAD -- openapi.yaml openapi-source.lock.json overlay.yaml c1-overlays
bin/specinputs verify
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
./bin/check -base origin/main unregistered > "$scratch/report"
cat "$scratch/report" >> "${PR_SUMMARY:-/dev/stdout}"

git add -A
git commit --allow-empty -m "Regenerate Terraform provider and docs"
git push origin "HEAD:refs/heads/$OUTPUT_BRANCH"
{
  printf 'This PR pins the Insulator spec and companion overlays from C1 commit `%s` and regenerates the Terraform provider and docs in a separate commit.\n\n' "$C1_REVISION"
  printf '%s\n\n' 'Speakeasy leaves registration to maintainers. Register a listed constructor only if the resource or data source is intended for this release and has been reviewed for schema, lifecycle, and state-handling issues. Run `make generate-docs` after registration.'
  cat "$scratch/report"
} > "$scratch/body"
gh pr create --base main --head "$OUTPUT_BRANCH" --title "Regenerate Terraform provider from C1 ${C1_REVISION:0:12}" --body-file "$scratch/body"
