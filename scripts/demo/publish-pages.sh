#!/usr/bin/env bash
# Publish only the tested static file. Leave the main worktree and index alone.
set -euo pipefail
cd "$(dirname "$0")/../.."
if [[ ${1:-} != --publish ]]; then
  echo "Usage: bash scripts/demo/publish-pages.sh --publish" >&2
  exit 2
fi
git fetch origin main gh-pages
if [[ $(git branch --show-current) != main || $(git rev-parse HEAD) != "$(git rev-parse origin/main)" || -n $(git status --porcelain) ]]; then
  echo "Start from a clean main at origin/main." >&2
  exit 1
fi
parent=$(git rev-parse origin/gh-pages)
if [[ $(git ls-tree --name-only "$parent") != $'.nojekyll\nindex.html' ]]; then
  echo "Unexpected files on gh-pages. Review the branch before publishing." >&2
  exit 1
fi

python3 scripts/demo/build.py --pages
python3 scripts/demo/check-pages.py
html=$(git hash-object -w frontend/dist/pages/index.html)
empty=$(git hash-object -w --stdin </dev/null)
tree=$(printf '100644 blob %s\t.nojekyll\n100644 blob %s\tindex.html\n' "$empty" "$html" | git mktree)
if [[ $tree == "$(git rev-parse "$parent^{tree}")" ]]; then
  echo "Already up to date."
  exit 0
fi
commit=$(git commit-tree "$tree" -p "$parent" -m "Publish demo from $(git rev-parse --short HEAD)")
git push origin "$commit:refs/heads/gh-pages"
