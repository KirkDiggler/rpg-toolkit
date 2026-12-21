#!/usr/bin/env bash
# Run at the checked-out repository root. Print a compact Actions matrix.
# PRs compare against the merge base; pushes cover every commit since before.
set -euo pipefail
paths=$(mktemp)
trap 'rm -f "$paths"' EXIT
case ${1:-} in
  all) git ls-files -z -- 'go.mod' '*/go.mod' ':!vendor/**' ':!**/vendor/**' >"$paths" ;;
  pull_request) git diff --no-renames --name-only -z "${2:?missing PR base}...HEAD" -- >"$paths" ;;
  push) git diff --no-renames --name-only -z "${2:?missing push base}" HEAD -- >"$paths" ;;
  *) echo 'usage: ci-modules.sh all | pull_request BASE | push BEFORE' >&2; exit 2 ;;
esac

workflows=false
if [[ $1 == all ]]; then workflows=true; fi
lint_all=false
modules=()
while IFS= read -r -d '' file; do
  case "$file" in
    vendor/*|*/vendor/*) continue ;;
    .github/workflows/*) workflows=true; continue ;;
    .golangci-version|.golangci.yml|.golangci.yaml|*/.golangci.yml|*/.golangci.yaml|scripts/install-golangci-lint.sh)
      # Exercise shared lint policy without scheduling the Go regression suite.
      lint_all=true
      continue ;;
    .github/testbudget/*.allow)
      dir=${file#.github/testbudget/}
      dir=${dir%.allow} ;;
    *.go|go.mod|go.sum|*/go.mod|*/go.sum)
      dir=$(dirname "$file")
      while [[ $dir != . && ! -f $dir/go.mod ]]; do dir=$(dirname "$dir"); done ;;
    *) continue ;;
  esac
  if [[ -f $dir/go.mod ]]; then modules+=("$dir"); fi
done <"$paths"

# Always return valid JSON, including when a PR only changes infrastructure.
printf '%s\0' "${modules[@]}" | jq -Rsc --arg sharded "${SHARDED_MODULE:?}" --argjson lint "$lint_all" --argjson workflows "$workflows" '
  {lint_all: $lint, workflows: $workflows, matrix: [split("\u0000") | unique[] | select(length > 0) |
    {module: ., shard: (if . == $sharded then "heavy", "rest", "subpackages" else "all" end)}]}'
