#!/usr/bin/env bash
# commit-msg hook for nightshift
# Install: make install-hooks  (or: ln -sf ../../scripts/commit-msg.sh .git/hooks/commit-msg)
# Bypass:  SKIP_COMMIT_MSG=1 git commit ...
set -euo pipefail

MSG_FILE="$1"

if [[ "${SKIP_COMMIT_MSG:-0}" == "1" ]]; then
  echo "🪡 commit-msg check skipped (SKIP_COMMIT_MSG=1)"
  exit 0
fi

# First non-comment line is the header
HEADER=$(grep -v '^#' "$MSG_FILE" | head -n 1)

# Skip auto-generated messages: merges, reverts, fixup!/squash! (rebase autosquash)
case "$HEADER" in
  Merge\ *|Revert\ *|fixup!\ *|squash!\ *)
    exit 0
    ;;
esac

TYPES="feat|fix|docs|refactor|test|chore|perf|build|ci|style|revert"
PATTERN="^(${TYPES})(\([a-z0-9./#-]+\))?\!?: .+"

fail() {
  echo "🪡 commit-msg check"
  echo "  ✗ $1"
  echo ""
  echo "  Header: $HEADER"
  echo ""
  echo "  Expected: type(scope): subject   (scope optional, header ≤ 72 chars)"
  echo "  Types:    feat fix docs refactor test chore perf build ci style revert"
  echo ""
  echo "  Valid examples:"
  echo "    feat(tasks): add PII exposure scanner"
  echo "    fix: apply --max-projects limit after filter"
  echo "    docs: add commit conventions guide"
  echo ""
  echo "  See docs/commit-conventions.md. Bypass with SKIP_COMMIT_MSG=1."
  exit 1
}

if [[ -z "$HEADER" ]]; then
  fail "empty commit message"
fi

if [[ ! "$HEADER" =~ $PATTERN ]]; then
  fail "header does not match Conventional Commits format"
fi

if [[ ${#HEADER} -gt 72 ]]; then
  fail "header is ${#HEADER} chars (max 72)"
fi

# If there is a body, require a blank line between header and body
SECOND_LINE=$(grep -v '^#' "$MSG_FILE" | sed -n '2p')
if [[ -n "$SECOND_LINE" ]]; then
  fail "missing blank line between subject and body"
fi

echo "🪡 commit-msg check ✓"
