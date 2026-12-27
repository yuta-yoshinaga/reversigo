#!/usr/bin/env bash
# Run an image and check that it serves the page and can store a game.
# Usage: smoke-image.sh <image>
set -euo pipefail

image=${1:?image is required}
id=$(docker run -d -p 127.0.0.1::8080 "$image")
trap 'docker logs "$id"; docker rm -f "$id" >/dev/null' EXIT
base="http://$(docker port "$id" 8080/tcp | head -n 1)"

# Read each reply in full first: with pipefail, "curl | grep -q" can fail when
# grep stops reading early.
expect() {
  local want=$1 body
  shift
  body=$(curl -fsS --max-time 10 "$@")
  [[ $body == *"$want"* ]] || { echo "no '$want' in the reply to: $*" >&2; return 1; }
}
expect 'Reversi.start(' --retry 10 --retry-delay 1 --retry-all-errors "$base/"
expect 'reversi_field' "$base/js/markup.js"
expect 'FrontController' "$base/js/func.js"
expect '[SUCCESS]' -d 'func=setSetting' --data-urlencode 'para={"Mode":1}' "$base/FrontController"
echo "$image serves the page and stores a game"
