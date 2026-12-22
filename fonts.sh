#!/bin/sh
# Downloads the fonts (Fontsource packages from npm) into the given folder and writes fonts.css.
# Used by the Docker build, so the running app makes no external requests.
set -eu
out=$1
mkdir -p "$out/fonts"
tmp=$(mktemp -d)
: > "$out/fonts.css"

for spec in literata:Literata source-serif-4:'Source Serif 4' lora:Lora merriweather:Merriweather \
	inter:Inter ibm-plex-sans:'IBM Plex Sans' atkinson-hyperlegible:'Atkinson Hyperlegible' \
	jetbrains-mono:'JetBrains Mono'; do
	id=${spec%%:*}
	family=${spec#*:}
	(cd "$tmp" && npm pack --silent "@fontsource/$id@5" >/dev/null)
	tar -xzf "$tmp"/fontsource-"$id"-*.tgz -C "$tmp"
	for variant in 400-normal 400-italic 700-normal; do
		file=$id-latin-$variant.woff2
		cp "$tmp/package/files/$file" "$out/fonts/"
		printf '@font-face { font-family:"%s"; font-weight:%s; font-style:%s; font-display:swap; src:url(fonts/%s); }\n' \
			"$family" "${variant%-*}" "${variant#*-}" "$file" >> "$out/fonts.css"
	done
	rm -rf "$tmp/package"
done
rm -rf "$tmp"
