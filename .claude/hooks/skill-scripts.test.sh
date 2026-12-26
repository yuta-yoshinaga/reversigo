#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
PASS=0
FAIL=0
check() {
  local name=$1 expected=$2; shift 2
  local rc=0
  "$@" >"$TMP/case.out" 2>&1 || rc=$?
  if [ "$rc" -eq "$expected" ]; then echo "ok - $name"; PASS=$((PASS+1)); else echo "FAIL - $name (expected $expected, got $rc)"; cat "$TMP/case.out"; FAIL=$((FAIL+1)); fi
}
repo="$TMP/repo"
mkdir -p "$repo/.claude/skills/coverage-gate/scripts" "$repo/.claude/skills/land-pr/scripts" "$repo/.claude/skills/mutation-proof/scripts" "$repo/model" "$TMP/bin"
git -C "$repo" init -q -b develop
git -C "$repo" config user.name 'Hook Test'
git -C "$repo" config user.email 'hook-test@example.invalid'
cat > "$repo/model/base.go" <<'GO'
package model
const base = 1
GO
cat > "$repo/main.go" <<'GO'
package main
func main() {}
GO
git -C "$repo" add model/base.go main.go
git -C "$repo" commit -qm base
cp "$ROOT/.claude/skills/coverage-gate/scripts/coverage-gate.sh" "$repo/.claude/skills/coverage-gate/scripts/"
cp "$ROOT/.claude/skills/land-pr/scripts/merge-gate.sh" "$repo/.claude/skills/land-pr/scripts/"
cp "$ROOT/.claude/skills/mutation-proof/scripts/mutate.sh" "$repo/.claude/skills/mutation-proof/scripts/"
chmod +x "$repo"/.claude/skills/*/scripts/*.sh
cat > "$TMP/bin/go" <<'GO'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GO_LOG"
echo "ok fake/model coverage: ${COVER_PCT:-80}.0% of statements"
exit "${COVER_RC:-0}"
GO
chmod +x "$TMP/bin/go"
export PATH="$TMP/bin:$PATH" GO_LOG="$TMP/go.log"
coverage="$repo/.claude/skills/coverage-gate/scripts/coverage-gate.sh"
# No diff from develop must not invoke go.
: > "$GO_LOG"
check 'coverage no changes passes' 0 bash "$coverage"
grep -Fq 'nothing to measure' "$TMP/case.out" && [ ! -s "$GO_LOG" ] && { echo 'ok - no changes does not invoke go'; PASS=$((PASS+1)); } || { echo 'FAIL - no changes invoked go or omitted message'; FAIL=$((FAIL+1)); }
# main.go alone is outside the model coverage gate.
printf 'package main\nfunc main() { _ = 2 }\n' > "$repo/main.go"
git -C "$repo" add main.go
git -C "$repo" commit -qm 'change main only'
: > "$GO_LOG"
check 'main.go only passes' 0 bash "$coverage"
grep -Fq 'nothing to measure' "$TMP/case.out" && [ ! -s "$GO_LOG" ] && { echo 'ok - main only does not invoke go'; PASS=$((PASS+1)); } || { echo 'FAIL - main only invoked go or omitted message'; FAIL=$((FAIL+1)); }
# A committed model change on a branch cut from develop must be found by the base...HEAD scan.
git -C "$repo" checkout -qb model-change develop
echo 'package model; const changed = 1' > "$repo/model/change.go"
git -C "$repo" add model/change.go
git -C "$repo" commit -qm 'change model'
: > "$GO_LOG"
check 'coverage 80% passes' 0 env COVER_PCT=80 bash "$coverage"
grep -Fxq 'test -cover ./model' "$GO_LOG" && { echo 'ok - committed model change invokes go ./model'; PASS=$((PASS+1)); } || { echo 'FAIL - committed model change did not invoke go ./model'; FAIL=$((FAIL+1)); }
check 'coverage below 80% fails' 1 env COVER_PCT=79 bash "$coverage"
check 'failed test fails despite percentage' 1 env COVER_PCT=99 COVER_RC=1 bash "$coverage"
check 'missing base exits 2' 2 bash "$coverage" missing-base

# Make a separate dirty model edit for checks that inspect the worktree.
echo 'package model; const worktreeChange = 1' > "$repo/model/worktree.go"

ghdir="$TMP/ghbin"
mkdir -p "$ghdir"
cat > "$ghdir/gh" <<'GH'
#!/usr/bin/env bash
set -euo pipefail
if [[ ${GH_MODE:-} == fail ]]; then exit 7; fi
if [[ "$1 $2" == 'pr view' ]]; then
  data='{}'
  if [[ "$*" == *headRefOid* ]]; then data="{\"headRefOid\":\"${GH_SHA:-abc123}\"}"; fi
  if [[ "$*" == *reviews* ]]; then data='{"reviews":[{"body":"review text"}]}' ; fi
  if [[ "$*" == *comments* ]]; then data='{"comments":[]}' ; fi
  jq -r "${*: -1}" <<< "$data"
elif [[ "$1 $2" == 'pr checks' ]]; then
  case ${GH_MODE:-green} in
    pending) data='[{"bucket":"pending","name":"one"},{"bucket":"pass","name":"two"},{"bucket":"pass","name":"three"},{"bucket":"pass","name":"four"},{"bucket":"pass","name":"five"}]' ;;
    failing) data='[{"bucket":"fail","name":"broken"},{"bucket":"pass","name":"two"},{"bucket":"pass","name":"three"},{"bucket":"pass","name":"four"},{"bucket":"pass","name":"five"}]' ;;
    cancel) data='[{"bucket":"cancel","name":"stopped"},{"bucket":"pass","name":"two"},{"bucket":"pass","name":"three"},{"bucket":"pass","name":"four"},{"bucket":"pass","name":"five"}]' ;;
    four) data='[{"bucket":"pass","name":"one"},{"bucket":"pass","name":"two"},{"bucket":"pass","name":"three"},{"bucket":"pass","name":"four"}]' ;;
    *) data='[{"bucket":"pass","name":"one"},{"bucket":"pass","name":"two"},{"bucket":"pass","name":"three"},{"bucket":"pass","name":"four"},{"bucket":"pass","name":"five"}]' ;;
  esac
  printf '%s\n' "$data"
elif [[ "$1" == api ]]; then
  jq -r "${*: -1}" <<< '[{"path":"model/Reversi.go","line":42,"user":{"login":"reviewer"}}]'
fi
GH
chmod +x "$ghdir/gh"
merge="$repo/.claude/skills/land-pr/scripts/merge-gate.sh"
check 'merge gate all green and reviews shown' 0 env PATH="$ghdir:$PATH" GH_MODE=green GH_SHA=abc123 bash "$merge" 12 abc123
# Assertions against observable output make the jq interpolation regression fail.
PATH="$ghdir:$PATH" GH_MODE=green GH_SHA=abc123 bash "$merge" 12 abc123 >"$TMP/gate.out" 2>&1 || true
grep -Fq '1 PR review(s)' "$TMP/gate.out" && { echo 'ok - PR review count shown'; PASS=$((PASS+1)); } || { echo 'FAIL - PR review count missing'; FAIL=$((FAIL+1)); }
grep -Fq 'inline: model/Reversi.go:42 reviewer' "$TMP/gate.out" && { echo 'ok - inline path and line shown'; PASS=$((PASS+1)); } || { echo 'FAIL - inline path and line missing'; FAIL=$((FAIL+1)); }
check 'merge gate pending blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=pending GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate failing blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=failing GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate cancel blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=cancel GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate SHA mismatch blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=green GH_SHA=different bash "$merge" 12 abc123
check 'merge gate four checks blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=four GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate gh failure blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=fail GH_SHA=abc123 bash "$merge" 12 abc123

mutate="$repo/.claude/skills/mutation-proof/scripts/mutate.sh"
printf 'const state = "ORIGINAL"\n' > "$TMP/sample.go"
check 'mutation PROVEN' 0 bash "$mutate" "$TMP/sample.go" ORIGINAL MUTATED -- bash -c 'if grep -q MUTATED "$1"; then echo "--- FAIL: TestMutation"; exit 1; fi' _ "$TMP/sample.go"
if grep -q ORIGINAL "$TMP/sample.go" && ! grep -q MUTATED "$TMP/sample.go"; then echo 'ok - mutation restores file after PROVEN'; PASS=$((PASS+1)); else echo 'FAIL - mutation restores file after PROVEN'; FAIL=$((FAIL+1)); fi
check 'mutation NOT PROVEN' 1 bash "$mutate" "$TMP/sample.go" ORIGINAL MUTATED -- true
if grep -q ORIGINAL "$TMP/sample.go" && ! grep -q MUTATED "$TMP/sample.go"; then echo 'ok - mutation restores file after NOT PROVEN'; PASS=$((PASS+1)); else echo 'FAIL - mutation restores file after NOT PROVEN'; FAIL=$((FAIL+1)); fi
printf 'ORIGINAL ORIGINAL\n' > "$TMP/twice.go"
check 'mutation duplicate literal aborts' 3 bash "$mutate" "$TMP/twice.go" ORIGINAL MUTATED -- true
if [ "$(cat "$TMP/twice.go")" = 'ORIGINAL ORIGINAL' ]; then echo 'ok - duplicate literal leaves file unchanged'; PASS=$((PASS+1)); else echo 'FAIL - duplicate literal leaves file unchanged'; FAIL=$((FAIL+1)); fi

echo "$PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
