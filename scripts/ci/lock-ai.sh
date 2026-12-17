#!/usr/bin/env bash
# Run with uv. The optional lock must be resolved against the new base versions.
set -euo pipefail
cd "$(dirname "$0")/../../ai"
for name in requirements requirements-rag; do
  uv pip compile --universal --python-version 3.12 --upgrade \
    --custom-compile-command "bash scripts/ci/lock-ai.sh" \
    "$name.in" -o "$name.txt"
done
