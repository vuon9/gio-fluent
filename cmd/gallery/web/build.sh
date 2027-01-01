#!/bin/sh
# build.sh puts the gallery as a web page in the folder given. It needs xz
# (brew install xz).
set -e
out=${1:?which folder}
web=$(dirname "$0")
mkdir -p "$out"
# Without the folder and the commit in it, the same code gives the same file,
# and browsers keep the one they have.
GOOS=js GOARCH=wasm go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$out/gallery.wasm" github.com/vuon9/rime/cmd/gallery
version=$(shasum "$out/gallery.wasm" | cut -c1-8)
xz -6e -f "$out/gallery.wasm"
sed "s/gallery\.wasm\.xz/&?v=$version/" "$web/index.html" >"$out/index.html"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$web/xz-decompress.min.js" "$out/"
