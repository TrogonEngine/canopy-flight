#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o web/canopy.wasm .
install -m 644 "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/wasm_exec.js
