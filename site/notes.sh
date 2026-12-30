#!/bin/sh
# notes.sh starts the notes of a version for the changelog: site/notes.sh v0.4.0
# Run it again before the release. It lists the changes since the last version
# again, and leaves what you wrote as it is.
set -e
version=${1:?which version, such as v0.4.0}
cd "$(dirname "$0")/changelog"
last=$(git describe --tags --abbrev=0 --match 'v*')
git log --format=%s "$last..HEAD" > "$version.txt"
[ -e "$version.html" ] || cat > "$version.html" <<'END'
draft A title of a few words
		<p class="lead">What this version is about, in one or two sentences.</p>

		<h3>Better</h3>
		<ul>
			<li>What an app gets.</li>
		</ul>

		<h3>Fixed</h3>
		<ul>
			<li>What works now.</li>
		</ul>

		<div class="change"><h3>What to change in your app</h3>
			<ul>
				<li>A name that is gone, and what to use instead.</li>
			</ul></div>
END
echo "site/changelog/$version.html: write the notes here. Changes since $last: $(grep -c '' "$version.txt")"
