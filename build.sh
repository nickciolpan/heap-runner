#!/usr/bin/env bash
# Build the Go game to WebAssembly into docs/ (served by GitHub Pages and serve.sh).
set -euo pipefail
cd "$(dirname "$0")"
export PATH="/opt/homebrew/bin:$PATH"
GOROOT="$(go env GOROOT)"
cp "$GOROOT/lib/wasm/wasm_exec.js" docs/wasm_exec.js
GOOS=js GOARCH=wasm go build -o docs/main.wasm .
echo "built docs/main.wasm ($(wc -c < docs/main.wasm | tr -d ' ') bytes)"
