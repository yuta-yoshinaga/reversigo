#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/../../../.."
BASE=${1:-develop}
THRESHOLD=80
list_go_files() {
  go list -f '{{range .GoFiles}}{{println .}}{{end}}' "$1"
}
if ! git rev-parse --verify --quiet "${BASE}^{commit}" >/dev/null; then
  echo "coverage-gate: base ref does not exist: $BASE" >&2
  exit 2
fi

tracked=$(git ls-files | grep -E '^internal/.*\.go$' | grep -v '^internal/infrastructure/' | grep -v '_test\.go$' || true)
if [ -z "$tracked" ]; then
  echo 'coverage-gate: no tracked in-scope Go files; check target configuration.' >&2
  exit 2
fi

changed=$( { git diff --name-only "${BASE}...HEAD"; git diff --name-only; git diff --cached --name-only; git ls-files --others --exclude-standard; } | sort -u | sed '/^$/d')
pkgs=$(printf '%s\n' "$changed" | grep -E '^internal/.*\.go$' | grep -v '^internal/infrastructure/' | grep -v '_test\.go$' | xargs -r -n1 dirname | sort -u)
if [ -z "$pkgs" ]; then echo 'no changed in-scope Go packages -- nothing to measure.'; exit 0; fi
fail=0
echo '== Go statement coverage =='
for p in $pkgs; do
  # Deleted files may leave a package path in the diff; there is nothing to test.
  [ -d "$p" ] || continue
  out=$(go test -cover "./$p" 2>&1); rc=$?
  pct=$(printf '%s' "$out" | sed -nE 's/.*coverage: ([0-9.]+)% of statements.*/\1/p' | tail -1)
  if [ "$rc" -ne 0 ]; then
    printf '  %-58s TEST FAILED -- %s\n' "$p" "$(printf '%s\n' "$out" | tail -1)"
    fail=1
    continue
  fi
  if [ -z "$pct" ]; then
    # A declarations-only package (for example, an interface package) has no
    # executable function body and therefore no meaningful coverage number.
    files=$(list_go_files "./$p" 2>/dev/null || true)
    has_func=0
    while IFS= read -r file; do
      [ -n "$file" ] && [ -f "$p/$file" ] || continue
      if grep -Eq '^[[:space:]]*func([[:space:]]|\()' "$p/$file"; then has_func=1; break; fi
    done <<< "$files"
    if [ "$has_func" -eq 0 ]; then
      printf '  %-58s no statements\n' "$p"
    else
      printf '  %-58s NO RESULT -- executable functions have no coverage result\n' "$p"
      fail=1
    fi
    continue
  fi
  verdict=OK
  if awk -v a="$pct" -v b="$THRESHOLD" 'BEGIN{exit !(a+0 < b+0)}'; then verdict="UNDER ${THRESHOLD}%"; fail=1; fi
  printf '  %-58s %6s%%  %s\n' "$p" "$pct" "$verdict"
done
if [ "$fail" -eq 0 ]; then echo "coverage-gate: PASS (every changed in-scope package at or above ${THRESHOLD}%, or no statements)"; else echo 'coverage-gate: FAIL'; fi
exit "$fail"
