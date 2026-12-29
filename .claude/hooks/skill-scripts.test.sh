#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
REAL_GO=$(type -P go)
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
mkdir -p "$repo/.claude/skills/coverage-gate/scripts" "$repo/.claude/skills/land-pr/scripts" "$repo/.claude/skills/mutation-proof/scripts" "$repo/internal/domain" "$repo/internal/infrastructure/web" "$TMP/bin"
git -C "$repo" init -q -b develop
git -C "$repo" config user.name 'Hook Test'
git -C "$repo" config user.email 'hook-test@example.invalid'
cat > "$repo/internal/domain/base.go" <<'GO'
package domain
const base = 1
GO
cat > "$repo/main.go" <<'GO'
package main
func main() {}
GO
git -C "$repo" add internal/domain/base.go main.go
git -C "$repo" commit -qm base
cp "$ROOT/.claude/skills/coverage-gate/scripts/coverage-gate.sh" "$repo/.claude/skills/coverage-gate/scripts/"
cp "$ROOT/.claude/skills/land-pr/scripts/merge-gate.sh" "$repo/.claude/skills/land-pr/scripts/"
cp "$ROOT/.claude/skills/mutation-proof/scripts/mutate.sh" "$repo/.claude/skills/mutation-proof/scripts/"
chmod +x "$repo"/.claude/skills/*/scripts/*.sh
cat > "$TMP/bin/go" <<'GO'
#!/usr/bin/env bash
if [[ "$1" == list ]]; then
  pkg=${*: -1}; dir=${pkg#./}
  find "$dir" -maxdepth 1 -name '*.go' ! -name '*_test.go' -printf '%f\n' | sort
  exit 0
fi
printf '%s\n' "$*" >> "$GO_LOG"
if [[ ${NO_COVER:-0} == 1 ]]; then echo '? example/internal/domain [no test files]'; exit "${COVER_RC:-0}"; fi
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
# A committed domain change on a branch cut from develop must be found by the base...HEAD scan.
git -C "$repo" checkout -qb domain-change develop
echo 'package domain; const changed = 1' > "$repo/internal/domain/change.go"
git -C "$repo" add internal/domain/change.go
git -C "$repo" commit -qm 'change domain'
: > "$GO_LOG"
check 'coverage 80% passes' 0 env COVER_PCT=80 bash "$coverage"
grep -Fxq 'test -cover ./internal/domain' "$GO_LOG" && { echo 'ok - committed domain change invokes go ./internal/domain'; PASS=$((PASS+1)); } || { echo 'FAIL - committed domain change did not invoke go ./internal/domain'; FAIL=$((FAIL+1)); }
check 'coverage below 80% fails' 1 env COVER_PCT=79 bash "$coverage"
check 'failed test fails despite percentage' 1 env COVER_PCT=99 COVER_RC=1 bash "$coverage"
check 'missing base exits 2' 2 bash "$coverage" missing-base

# Infrastructure is outside the coverage gate.
echo 'package web; const webChange = 1' > "$repo/internal/infrastructure/web/worktree.go"
: > "$GO_LOG"
check 'infrastructure change is excluded' 0 bash "$coverage" HEAD
[ ! -s "$GO_LOG" ] && { echo 'ok - infrastructure does not invoke go'; PASS=$((PASS+1)); } || { echo 'FAIL - infrastructure invoked go'; FAIL=$((FAIL+1)); }

# A declarations-only changed package has no measurable statements.
mkdir -p "$repo/internal/domain/interfaces"
echo 'package interfaces; type Game interface { Play() }' > "$repo/internal/domain/interfaces/interface.go"
check 'declarations-only package passes without coverage number' 0 env NO_COVER=1 bash "$coverage" HEAD
grep -Fq 'no statements' "$TMP/case.out" && { echo 'ok - no statements reported'; PASS=$((PASS+1)); } || { echo 'FAIL - no statements message missing'; FAIL=$((FAIL+1)); }

# Use the real go list format with multiple source files. The package has a
# function in the second file, which exposes the old literal backslash-n bug.
realgo="$TMP/real-go-repo"
mkdir -p "$realgo/.claude/skills/coverage-gate/scripts" "$realgo/internal/domain/sample"
git -C "$realgo" init -q -b develop
git -C "$realgo" config user.name 'Hook Test'
git -C "$realgo" config user.email 'hook-test@example.invalid'
cat > "$realgo/go.mod" <<'MOD'
module example.invalid/coverage-check
go 1.23
MOD
cat > "$realgo/internal/domain/sample/a.go" <<'GO'
package sample
const Value = 1
GO
cat > "$realgo/internal/domain/sample/z.go" <<'GO'
package sample
func Run() {}
GO
git -C "$realgo" add go.mod internal/domain/sample/a.go internal/domain/sample/z.go
git -C "$realgo" commit -qm base
cp "$ROOT/.claude/skills/coverage-gate/scripts/coverage-gate.sh" "$realgo/.claude/skills/coverage-gate/scripts/"
echo 'package sample; const Changed = 1' > "$realgo/internal/domain/sample/change.go"
# Only `go test` is faked: it omits the percentage, so the verdict depends on the real `go list` output.
mkdir -p "$TMP/list-bin"
cat > "$TMP/list-bin/go" <<'GO'
#!/usr/bin/env bash
if [[ "$1" == test ]]; then echo '? example.invalid/sample [no test files]'; exit 0; fi
exec "$REAL_GO" "$@"
GO
chmod +x "$TMP/list-bin/go"
check 'real go list detects executable package without tests' 1 env REAL_GO="$REAL_GO" PATH="$TMP/list-bin:$PATH" bash "$realgo/.claude/skills/coverage-gate/scripts/coverage-gate.sh" HEAD
grep -Fq 'NO RESULT' "$TMP/case.out" && { echo 'ok - real go list did not classify executable package as no statements'; PASS=$((PASS+1)); } || { echo 'FAIL - real go list function detection assertion'; FAIL=$((FAIL+1)); }

# Executable functions without a coverage result are a failure.
mkdir -p "$repo/internal/domain/funcpkg"
cat > "$repo/internal/domain/funcpkg/run.go" <<'GO'
package funcpkg
func Run() {}
GO
check 'functions without coverage result fail' 1 env NO_COVER=1 bash "$coverage" HEAD

# Deleted package directory paths in the diff are skipped.
mkdir -p "$repo/internal/domain/gone"
echo 'package gone; const x = 1' > "$repo/internal/domain/gone/gone.go"
git -C "$repo" add internal/domain/gone/gone.go
git -C "$repo" commit -qm 'add package that will be removed'
rm -rf "$repo/internal/domain/gone"
git -C "$repo" add -u
: > "$GO_LOG"
check 'deleted package directory is skipped' 0 bash "$coverage" HEAD
grep -Fq './internal/domain/gone' "$GO_LOG" && { echo 'FAIL - deleted package invoked go'; FAIL=$((FAIL+1)); } || { echo 'ok - deleted package skipped'; PASS=$((PASS+1)); }

# A repository with no tracked in-scope Go file is a configuration error.
empty="$TMP/empty-repo"
mkdir -p "$empty/.claude/skills/coverage-gate/scripts"
git -C "$empty" init -q -b develop
git -C "$empty" config user.name 'Hook Test'
git -C "$empty" config user.email 'hook-test@example.invalid'
echo 'package main; func main() {}' > "$empty/main.go"
git -C "$empty" add main.go
git -C "$empty" commit -qm base
cp "$ROOT/.claude/skills/coverage-gate/scripts/coverage-gate.sh" "$empty/.claude/skills/coverage-gate/scripts/"
check 'zero tracked targets exits 2' 2 bash "$empty/.claude/skills/coverage-gate/scripts/coverage-gate.sh"

ghdir="$TMP/ghbin"
mkdir -p "$ghdir"
cat > "$ghdir/gh" <<'GH'
#!/usr/bin/env bash
set -euo pipefail
if [[ ${GH_MODE:-} == fail ]]; then exit 7; fi
# Every call fails the first time.
if [[ ${GH_MODE:-} == flaky ]]; then
  key="$GH_STATE/$(printf '%s' "$*" | md5sum | cut -c1-32)"
  [ -e "$key" ] || { touch "$key"; exit 7; }
fi
if [[ "$1 $2" == 'pr merge' ]]; then echo merge >> "$GH_STATE/merged"; exit 1; fi # The reply is lost.
if [[ "$*" == *mergeCommit* ]]; then
  [[ ${GH_MODE:-} != silent ]] || exit 7
  [ -e "$GH_STATE/merged" ] && jq -r "${*: -1}" <<< '{"state":"MERGED","mergeCommit":{"oid":"1111111111111111111111111111111111111111"}}' || jq -r "${*: -1}" <<< '{"state":"OPEN","mergeCommit":null}'
  exit 0
fi
if [[ "$1 $2" == 'pr view' ]]; then
  data='{}'
  if [[ "$*" == *headRefOid* ]]; then data="{\"headRefOid\":\"${GH_SHA:-abc123}\"}"; fi
  if [[ "$*" == *reviews* ]]; then data='{"reviews":[{"body":"review text"}]}' ; fi
  if [[ "$*" == *comments* ]]; then data='{"comments":[]}' ; fi
  jq -r "${*: -1}" <<< "$data"
elif [[ "$1 $2" == 'pr checks' ]]; then
  jobs='[{"bucket":"pass","name":"Hook Tests"},{"bucket":"pass","name":"Backend Lint"},{"bucket":"pass","name":"Backend Tests"},{"bucket":"pass","name":"Docker Image"},{"bucket":"pass","name":"Browser Tests"}]'
  case ${GH_MODE:-green} in
    pending) data=$(jq -c '.[0].bucket="pending"' <<< "$jobs") ;;
    failing) data=$(jq -c '.[0].bucket="fail"' <<< "$jobs") ;;
    cancel) data=$(jq -c '.[0].bucket="cancel"' <<< "$jobs") ;;
    four) data=$(jq -c '.[1:]' <<< "$jobs") ;;
    others) data='[{"bucket":"pass","name":"Analyze (go)"},{"bucket":"pass","name":"CodeQL"},{"bucket":"pass","name":"Build Godoc"},{"bucket":"skipping","name":"Publish Godoc"},{"bucket":"pass","name":"Govulncheck"}]' ;;
    aging) data=$(jq -c '.+[{"bucket":"pending","name":"renovate/stability-days"}]' <<< "$jobs") ;;
    aging-four) data=$(jq -c '.[1:]+[{"bucket":"pending","name":"renovate/stability-days"}]' <<< "$jobs") ;;
    *) data=$jobs ;;
  esac
  printf '%s\n' "$data"
elif [[ "$1" == api ]]; then
  jq -r "${*: -1}" <<< '[{"path":"internal/domain/Reversi.go","line":42,"user":{"login":"reviewer"}}]'
fi
GH
chmod +x "$ghdir/gh"
export GH_STATE="$TMP/gh-state" GATE_RETRY_WAIT=0
mkdir -p "$GH_STATE"
merge="$repo/.claude/skills/land-pr/scripts/merge-gate.sh"
check 'merge gate all green and reviews shown' 0 env PATH="$ghdir:$PATH" GH_MODE=green GH_SHA=abc123 bash "$merge" 12 abc123
# Assertions against observable output make the jq interpolation regression fail.
PATH="$ghdir:$PATH" GH_MODE=green GH_SHA=abc123 bash "$merge" 12 abc123 >"$TMP/gate.out" 2>&1 || true
grep -Fq '1 PR review(s)' "$TMP/gate.out" && { echo 'ok - PR review count shown'; PASS=$((PASS+1)); } || { echo 'FAIL - PR review count missing'; FAIL=$((FAIL+1)); }
grep -Fq 'inline: internal/domain/Reversi.go:42 reviewer' "$TMP/gate.out" && { echo 'ok - inline path and line shown'; PASS=$((PASS+1)); } || { echo 'FAIL - inline path and line missing'; FAIL=$((FAIL+1)); }
check 'merge gate pending blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=pending GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate failing blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=failing GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate cancel blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=cancel GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate SHA mismatch blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=green GH_SHA=different bash "$merge" 12 abc123
check 'merge gate four checks blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=four GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate blocks when only other workflows reported' 1 env PATH="$ghdir:$PATH" GH_MODE=others GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate gh failure blocks' 1 env PATH="$ghdir:$PATH" GH_MODE=fail GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate ignores the pending age of an update' 0 env PATH="$ghdir:$PATH" GH_MODE=aging GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate does not count the age of an update' 1 env PATH="$ghdir:$PATH" GH_MODE=aging-four GH_SHA=abc123 bash "$merge" 12 abc123
check 'merge gate survives a failed connection' 0 env PATH="$ghdir:$PATH" GH_MODE=flaky GH_SHA=abc123 bash "$merge" 12 abc123

# land.sh with a fake GitHub, site and browser.
mkdir -p "$repo/scripts" "$repo/e2e" "$TMP/landbin"
cp "$ROOT/scripts/land.sh" "$ROOT/scripts/verify-deploy.sh" "$repo/scripts/"
cat > "$TMP/landbin/node" <<'NODE'
#!/usr/bin/env bash
[[ ${LIVE:-works} != down ]] || exit 1
touch "$3/ready"
while [ ! -e "$3/deployed" ]; do sleep 0.1; done
[[ ${LIVE:-works} == works ]]
NODE
printf '#!/usr/bin/env bash\necho 1111111111111111111111111111111111111111\n' > "$TMP/landbin/curl"
chmod +x "$TMP"/landbin/*
land() {
  local name=$1 expected=$2 merges=$3; shift 3
  rm -f "$GH_STATE"/*
  check "$name" "$expected" env PATH="$ghdir:$TMP/landbin:$PATH" LAND_WAIT=0 LAND_TIMEOUT=1 GH_SHA=abc123 "$@" bash "$repo/scripts/land.sh" 12 abc123 https://site.invalid
  if [ "$(cat "$GH_STATE/merged" 2>/dev/null | wc -l)" = "$merges" ]; then echo "ok - $name: $merges merge(s)"; PASS=$((PASS+1)); else echo "FAIL - $name: want $merges merge(s)"; FAIL=$((FAIL+1)); fi
}
land 'land merges once although the reply is lost' 0 1 GH_MODE=green
land 'land does not deny a merge it cannot see' 1 5 GH_MODE=silent
grep -Fq 'may be merged' "$TMP/case.out" && { echo 'ok - unknown merge state reported'; PASS=$((PASS+1)); } || { echo 'FAIL - unknown merge state not reported'; FAIL=$((FAIL+1)); }
land 'land does not merge after a failed check' 1 0 GH_MODE=failing
land 'land does not merge while a check is pending' 1 0 GH_MODE=pending
land 'land does not merge when the site is down' 1 0 LIVE=down
land 'land reports a page that broke' 1 1 LIVE=broken

# verify-deploy.sh with a fake site, and commits that change the site or only a document.
site=$TMP/site
git init -q "$site"
commit_site() {
  mkdir -p "$site/$(dirname "$1")"
  echo "$2" > "$site/$1"
  git -C "$site" add -- "$1"
  git -C "$site" -c user.name=t -c user.email=t@example.invalid commit -qm "$1"
  git -C "$site" rev-parse HEAD
}
old=$(commit_site public/index.html one)
docs=$(commit_site README.md two)
new=$(commit_site internal/web/web.go three)
mkdir "$TMP/sitebin"
printf '#!/usr/bin/env bash\necho "$RUNS"\n' > "$TMP/sitebin/curl"
chmod +x "$TMP/sitebin/curl"
verify() { # name, exit code, running commit, wanted commit, expected output
  check "$1" "$2" env -C "$site" PATH="$TMP/sitebin:$PATH" RUNS="$3" bash "$ROOT/scripts/verify-deploy.sh" https://site.invalid "$4" 0
  if grep -Fq -- "$5" "$TMP/case.out"; then echo "ok - $1: output"; PASS=$((PASS+1)); else echo "FAIL - $1: no '$5' in the output"; FAIL=$((FAIL+1)); fi
}
verify 'verify-deploy accepts the commit itself' 0 "$new" "$new" "runs $new"
verify 'verify-deploy accepts an older commit with the same site' 0 "$old" "$docs" 'no deploy was needed'
verify 'verify-deploy refuses an older commit with another site' 1 "$docs" "$new" "want $new"
verify 'verify-deploy refuses a build without a commit' 1 unknown "$new" "runs 'unknown'"
verify 'verify-deploy refuses a commit it cannot find' 1 2222222222222222222222222222222222222222 "$new" "want $new"
verify 'verify-deploy refuses to compare with a commit it cannot find' 1 "$new" 3333333333333333333333333333333333333333 "runs '$new'"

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
