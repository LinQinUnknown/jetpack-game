#!/bin/sh
set -eu

GOOS=js GOARCH=wasm go build -o ./build_web/jetpackgame.wasm .

# Go 1.24 moved the WebAssembly runtime from misc/wasm to lib/wasm.
goroot=$(go env GOROOT)
runtime="$goroot/lib/wasm/wasm_exec.js"
if [ ! -f "$runtime" ]; then
    runtime="$goroot/misc/wasm/wasm_exec.js"
fi
cp "$runtime" ./build_web/
