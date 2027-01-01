#!/bin/sh
# bench.sh measures one frame of each part, and the parts that hold or search a
# lot: how long it takes the CPU, and how often it asks for memory.
#   ./bench.sh                 lists all of them
#   ./bench.sh v0.5.1          compares with a tag, a branch or a commit, on this
#                              computer, and lists only what differs
#   ./bench.sh readme v0.6.0   puts the times in the README, for that version
set -e
cd "$(dirname "$0")"
benchstat() { go run golang.org/x/perf/cmd/benchstat@latest "$@"; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"; git worktree prune' EXIT

# build puts the benchmarks of the folder $2 in $tmp/$1.
build() {
	mkdir "$tmp/$1"
	(cd "$2" && go test -c -o "$tmp/$1/" . ./site)
}
bench() { "$tmp/$1.test" -test.run '^$' -test.bench "$2" -test.benchtime "$3" -test.benchmem; }
run() {
	{
		bench "$1/rime" . 10ms
		bench "$1/site" '/./again' 10ms
		bench "$1/site" '/./first' 3x # each reads the fonts again, which is slow on a Mac
	} >>"$tmp/$1.txt"
}

[ "$1" != readme ] || [ -n "$2" ] || { echo "for which version? ./bench.sh readme v0.6.0"; exit 1; }
build new .
if [ -z "$1" ] || [ "$1" = readme ]; then
	for _ in 1 2 3 4 5 6; do run new; done
	if [ -z "$1" ]; then
		benchstat -filter ".unit:(sec/op OR allocs/op)" "now=$tmp/new.txt"
		exit
	fi
	# a row of the table names its benchmarks in a comment: <!-- Table --> or <!-- Frame/menu -->
	benchstat -filter ".unit:sec/op" -format csv "$tmp/new.txt" >"$tmp/new.csv"
	cpu=$(sed -n 's/^cpu: //p' "$tmp/new.txt" | head -n 1)
	awk -F, -v "measured=Measured for $2 on $cpu." '
		function ms(s) { return sprintf(s < .0001 ? "%.2f ms" : s < .01 ? "%.1f ms" : "%.0f ms", s * 1000) }
		FNR == NR { sub(/-[0-9]+$/, "", $1); took[$1] = $2; next }
		/^\|.*<!-- .* -->/ {
			name = $0; sub(/.*<!-- /, "", name); sub(/ -->.*/, "", name)
			row = $0; sub(/-->.*/, "-->", row)
			if (name ~ /^Frame/) print row " | " ms(took[name "/again"]) " | " ms(took[name "/first"]) " |"
			else print row " | " ms(took[name]) " | |"
			next
		}
		/^Measured for / { sub(/^Measured for .* on .*\. `/, measured " `") }
		{ print }' "$tmp/new.csv" README.md >"$tmp/README.md"
	cat "$tmp/README.md" >README.md
	exit
fi
git worktree add -q --detach "$tmp/src" "$1"
cp site/bench_test.go "$tmp/src/site/" # it is measured in the same way
build old "$tmp/src"
for _ in 1 2 3 4 5 6 7 8 9 10; do # in turns, so that what else the computer does slows both
	run old
	run new
done
benchstat -alpha 0.001 -filter ".unit:(sec/op OR allocs/op)" "$1=$tmp/old.txt" "now=$tmp/new.txt" | grep -v ' ~ '
