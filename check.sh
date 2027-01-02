#!/bin/sh
# check.sh tests all of rime before a release. The Release workflow runs it too,
# and makes no tag when it fails. It opens no window. With a folder it also draws
# every page of the gallery there, to look at: ./check.sh /tmp/shots
set -e
cd "$(dirname "$0")"
unformatted=$(gofmt -l *.go cmd site internal spotlight)
[ -z "$unformatted" ] || { echo "not formatted: $unformatted"; exit 1; }
go vet . ./cmd/... ./site/... ./internal/... ./spotlight
GOOS=js GOARCH=wasm go vet ./cmd/gallery
go test . ./cmd/... ./site/... ./internal/...
go test . -size=compact
go test . -size=dense
(cd gio && go test ./text ./gotext/font ./app ./gpu/headless ./widget/material)

# one after the other, so that nothing else slows what is timed
CHECK=1 go test -count=1 -v -run TestManyItems .
CHECK=1 go test -count=1 -v -run TestRandomUse ./cmd/gallery

if [ -n "$1" ]; then
	for size in "" compact dense; do # "" is roomy
		for wide in 1200 420; do
			to="$1/${size:-roomy} $wide"
			mkdir -p "$to"
			SHOTS="$(cd "$to" && pwd)" SIZE=$size WIDE=$wide go test -count=1 -run TestShots ./cmd/gallery
		done
	done
	echo "Look at the pictures in $1"
fi
