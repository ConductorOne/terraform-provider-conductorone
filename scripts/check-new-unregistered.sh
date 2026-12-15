#!/usr/bin/env bash
set -euo pipefail

args=(-base "${REGISTRATION_BASE:-origin/main}" -strict unregistered)
if [[ -n "${REGISTRATION_REPORT:-}" ]]; then
  ./bin/check "${args[@]}" | tee -a "$REGISTRATION_REPORT"
else
  exec ./bin/check "${args[@]}"
fi
