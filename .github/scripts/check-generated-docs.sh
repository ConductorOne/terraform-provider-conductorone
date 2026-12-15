#!/usr/bin/env bash
set -euo pipefail

git diff --compact-summary --exit-code || \
  (echo "*** Unexpected differences after code generation. Run 'make generate-docs' and commit."; exit 1)
