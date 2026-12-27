#!/usr/bin/env bash
# Merge a pull request once every check has passed, and prove that the site runs it.
# Run it only after an explicit instruction to merge: a merge to master deploys production.
# Usage: land.sh <pr-number> <head-sha> <base-url of the site that the merge deploys>
set -euo pipefail

pr=${1:?pull request number is required}
head=${2:?head commit SHA is required}
url=${3:?base URL is required}
wait=${LAND_WAIT:-10}
cd "$(dirname "${BASH_SOURCE[0]}")/.."
flags=$(mktemp -d)
live=
trap '[ -z "$live" ] || kill "$live" 2>/dev/null || true; rm -rf "$flags"' EXIT

# state prints "<state> <merge commit>", also after a merge whose reply was lost.
state() { gh pr view "$pr" --json state,mergeCommit --jq '.state+" "+(.mergeCommit.oid // "")' 2>/dev/null; }

deadline=$((SECONDS + ${LAND_TIMEOUT:-1500}))
until gate=$(bash .claude/skills/land-pr/scripts/merge-gate.sh "$pr" "$head" 2>&1); do
  # Waiting cannot repair a failed check or another head commit.
  if grep -qE 'failing/cancelled/unknown:|PR head .+ != expected' <<<"$gate" || [ "$SECONDS" -ge "$deadline" ]; then
    echo "$gate"
    exit 1
  fi
  sleep "$wait"
done
echo "$gate"

# A page that is open during the deploy must keep its game. Opening it also wakes a sleeping site.
node e2e/live.js "$url" "$flags" &
live=$!
until [ -e "$flags/ready" ]; do
  kill -0 "$live" 2>/dev/null || { echo "STOP: $url does not work, so nothing was merged" >&2; exit 1; }
  sleep 1
done

merged= now=
for _ in 1 2 3 4 5; do
  gh pr merge "$pr" --merge --match-head-commit "$head" || true
  now= commit=
  read -r now commit < <(state) || true
  if [ "${now:-}" = MERGED ] && [ -n "${commit:-}" ]; then merged=$commit; break; fi
  sleep "$wait"
done
if [ -z "$merged" ]; then
  case "$now" in
    OPEN | CLOSED) echo "STOP: #$pr is not merged" ;;
    *) echo "STOP: GitHub does not answer, so #$pr may be merged. Check it before another try" ;;
  esac >&2
  exit 1
fi
echo "merged as $merged"

scripts/verify-deploy.sh "$url" "$merged"
touch "$flags/deployed"
wait "$live" || { live=; echo "STOP: the site runs $merged, but the check of the page failed" >&2; exit 1; }
live=
echo "landed #$pr"
