#!/usr/bin/env bash
set -euo pipefail

make check-new-unregistered | tee -a "$GITHUB_STEP_SUMMARY"
