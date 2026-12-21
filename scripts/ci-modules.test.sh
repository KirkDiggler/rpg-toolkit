#!/usr/bin/env bash
# Exercise the same git ranges and matrix that Actions consumes.
set -euo pipefail
select_jobs=$(cd "$(dirname "$0")" && pwd)/ci-modules.sh
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
cd "$scratch"
git init -q -b main
git config user.name 'CI fixture'
git config user.email 'ci@example.invalid'
export SHARDED_MODULE=game/encounter
mkdir -p game/{encounter,session} tools .github/{workflows,testbudget/game} scripts
touch game/{,session/,encounter/}go.mod tools/go.mod game/session/old.go game/encounter/file.go
git add . && git commit -qm base
base=$(git rev-parse HEAD)

check() {
  local expected=$1
  shift
  local got
  got=$("$select_jobs" "$@")
  if ! jq -e "$expected" <<<"$got" >/dev/null; then
    echo "Expected $expected for $*, got $got" >&2
    exit 1
  fi
}

# CI and documentation alone must not schedule unrelated Go tests.
touch scripts/test-budget.sh .github/workflows/ci.yml README.md
git add . && git commit -qm infrastructure
check '.matrix == [] and .lint_all == false and .workflows == true' pull_request "$base"
infra=$(git rev-parse HEAD)
touch game/session/go.sum
printf 'module session\n' >game/session/go.mod
git add . && git commit -qm pins
check '.matrix == [{module:"game/session",shard:"all"}]' pull_request "$base"
# A push can contain more than one commit, even if the last is docs only.
touch notes.md
git add notes.md && git commit -qm docs
check '.matrix == [{module:"game/session",shard:"all"}] and .workflows == false' push "$infra"
check '.matrix == []' push HEAD^
# Include both ends of renames.
git mv game/session/old.go tools/new.go
git commit -qm move
check '[.matrix[].module] == ["game/session","tools"]' push HEAD^
check '[.matrix[].module] == ["game/session","tools"]' push "$infra"
rm game/encounter/file.go
touch .github/testbudget/game/session.allow .golangci.yml
git add -A && git commit -qm deletion
check '.lint_all and [.matrix[].shard] == ["heavy","rest","subpackages","all"] and .matrix[-1].module == "game/session"' push HEAD^
check '([.matrix[].module] | unique) == ["game","game/encounter","game/session","tools"] and (.matrix|length) == 6' all
if "$select_jobs" push nonexistent >/dev/null 2>&1; then
  echo 'A broken diff must not become a successful empty matrix' >&2
  exit 1
fi
echo 'CI module selection passed'
