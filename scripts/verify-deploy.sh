#!/usr/bin/env bash
# Wait until a site runs the expected commit, and fail if it does not in time.
# Usage: verify-deploy.sh <base-url> <commit-sha> [timeout-seconds]
set -euo pipefail

url=${1:?base URL is required}
want=${2:?commit SHA is required}
timeout=${3:-600}
[[ $want =~ ^[0-9a-f]{40}$ ]] || { echo "not a full commit SHA: $want" >&2; exit 2; }

deadline=$((SECONDS + timeout))
while :; do
  # Without -f, a build that has no /version would look like a revision.
  got=$(curl -fsS --max-time 60 "$url/version" 2>/dev/null) || got="no answer"
  if [ "$got" = "$want" ]; then
    echo "$url runs $want"
    exit 0
  fi
  if [ "$SECONDS" -ge "$deadline" ]; then
    echo "$url runs '$got', want $want" >&2
    exit 1
  fi
  sleep 10
done
