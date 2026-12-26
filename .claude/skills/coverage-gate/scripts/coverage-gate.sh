#!/usr/bin/env bash
set -uo pipefail
cd "$(dirname "$0")/../../../.."
BASE=${1:-develop}
THRESHOLD=80
if ! git rev-parse --verify --quiet "${BASE}^{commit}" >/dev/null; then
  echo "coverage-gate: base ref does not exist: $BASE" >&2
  exit 2
fi
changed=$( { git diff --name-only "${BASE}...HEAD"; git diff --name-only; git diff --cached --name-only; git ls-files --others --exclude-standard; } | sort -u | sed '/^$/d')
pkgs=$(printf '%s\n' "$changed" | grep -E '^model/.*\.go$' | grep -v '_test\.go$' | xargs -r -n1 dirname | sort -u)
if [ -z "$pkgs" ]; then echo "no changed model Go packages -- nothing to measure."; exit 0; fi
fail=0
echo '== Go statement coverage =='
for p in $pkgs; do
  out=$(go test -cover "./$p" 2>&1); rc=$?
  line=$(printf '%s\n' "$out" | tail -1)
  pct=$(printf '%s' "$out" | sed -nE 's/.*coverage: ([0-9.]+)% of statements.*/\1/p' | tail -1)
  if [ "$rc" -ne 0 ] || [ -z "$pct" ]; then
    printf '  %-58s NO RESULT -- %s\n' "$p" "$line"
    fail=1
    continue
  fi
  verdict=OK
  if awk -v a="$pct" -v b="$THRESHOLD" 'BEGIN{exit !(a+0 < b+0)}'; then verdict="UNDER ${THRESHOLD}%"; fail=1; fi
  printf '  %-58s %6s%%  %s\n' "$p" "$pct" "$verdict"
done
if [ "$fail" -eq 0 ]; then echo "coverage-gate: PASS (every changed model package at or above ${THRESHOLD}%)"; else echo 'coverage-gate: FAIL'; fi
exit "$fail"
