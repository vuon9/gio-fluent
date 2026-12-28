#!/bin/sh
# build.sh puts the gallery as a web page in the folder given.
set -e
out=${1:?which folder}
web=$(dirname "$0")
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$out/gallery.wasm" github.com/vuon9/rime/cmd/gallery
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$web/index.html" "$out/"
