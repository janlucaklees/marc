#!/usr/bin/env bash
# Renders docs/example/ with the current marc: the same report with and without
# pages, and the picture that compares them. Runs in Docker, see mise.toml.
set -euo pipefail

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export XDG_CONFIG_HOME=$work/config

go build -buildvcs=false -o "$work/marc" ./cmd/marc
"$work/marc" -o "$work/pages.pdf" docs/example/report.md
"$work/marc" -u -o docs/example/report.pdf docs/example/report.md

pdftoppm -r 110 -png "$work/pages.pdf" "$work/page"
pdftoppm -r 110 -png -singlefile docs/example/report.pdf "$work/unpaged"

{
	cat docs/example/comparison.html
	echo '<main><section><h2>marc report.md</h2><div class="sheets">'
	for page in "$work"/page-*.png; do
		echo "<img src='$page'>"
	done
	echo '</div></section><section><h2>marc -u report.md</h2><div class="sheets">'
	echo "<img src='$work/unpaged.png'></div></section></main>"
} >"$work/comparison.html"

chromium --headless --no-sandbox --disable-gpu --hide-scrollbars --allow-file-access-from-files \
	--force-device-scale-factor=2 --window-size=1000,1010 \
	--screenshot="$PWD/docs/example/comparison.png" "file://$work/comparison.html" 2>/dev/null
