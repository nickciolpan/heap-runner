#!/usr/bin/env bash
# Serve the game locally (WASM must be served over HTTP, not file://).
set -euo pipefail
PORT="${1:-8088}"   # 8080 is often taken by Docker; override with ./serve.sh <port>
DIR="$(dirname "$0")/docs"
echo "HEAP RUNNER at http://localhost:$PORT  (Ctrl-C to stop)"
exec python3 -m http.server "$PORT" --directory "$DIR"
