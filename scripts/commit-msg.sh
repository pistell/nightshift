#!/usr/bin/env bash
# commit-msg hook for nightshift
# Normalizes the commit message to Conventional Commits format in place.
# Install: make install-commit-hook
#   (or: ln -sf ../../scripts/commit-msg.sh .git/hooks/commit-msg)
set -euo pipefail

MSG_FILE="$1"

# Prefer an installed binary; fall back to `go run` from the repo root so the
# hook works without a prior build.
if command -v commit-normalize >/dev/null 2>&1; then
  commit-normalize --write "$MSG_FILE"
else
  REPO_ROOT="$(git rev-parse --show-toplevel)"
  (cd "$REPO_ROOT" && go run ./cmd/commit-normalize --write "$MSG_FILE")
fi
