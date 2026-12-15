#!/usr/bin/env bash
set -euo pipefail

go run ./tools/specinputs install-speakeasy "$RUNNER_TEMP/speakeasy"
echo "$RUNNER_TEMP/speakeasy" >> "$GITHUB_PATH"
