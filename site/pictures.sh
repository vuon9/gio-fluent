#!/bin/sh
# pictures.sh draws the pictures of the site again. It needs a Mac, for its
# fonts, and cwebp (brew install webp).
set -e
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
PICTURES=$tmp go test -count=1 -run "TestPictures?$" ./site ./site/window
SHOTS=$tmp go test -count=1 -run TestShots ./cmd/gallery
LINK=$PWD/site/pictures/link.jpg go test -count=1 -run TestLinkPicture ./cmd/gallery # not every site takes a WebP
for page in "Agent chat" Table Code Form Settings "Command palette"; do # as in examplePages, main.go
	for theme in Dark Light; do
		mv "$tmp/$page $theme.png" "$tmp/$(echo "page $page $theme" | tr 'A-Z ' 'a-z-').png"
	done
done
for f in "$tmp"/*-dark.png "$tmp"/*-light.png; do
	cwebp -quiet -q 82 "$f" -o "site/pictures/$(basename "$f" .png).webp"
done
START=$tmp go test -count=1 -run TestStartPicture ./cmd/gallery
for f in start start-phone; do
	cwebp -quiet -q 82 "$tmp/$f.png" -o "site/pictures/$f.webp"
done
rm -r "$tmp"
