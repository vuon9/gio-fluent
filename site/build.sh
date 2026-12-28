#!/bin/sh
# build.sh puts all of rimeui.dev in the folder given.
set -e
out=${1:?which folder}
cd "$(dirname "$0")/.."
go run ./site "$out"
cmd/gallery/web/build.sh "$out/gallery"
