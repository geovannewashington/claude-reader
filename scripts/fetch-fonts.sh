#!/bin/sh
# Downloads the fonts (Fontsource packages from npm) and writes fonts.css.
# The Docker build runs this, so the app makes no external requests.
#
# Usage: fetch-fonts.sh OUTPUT_DIR
set -eu

out=$1
tmp=$(mktemp -d)

mkdir -p "$out/fonts"
: > "$out/fonts.css"

# add_font PACKAGE FAMILY
add_font() {
	id=$1
	family=$2

	(cd "$tmp" && npm pack --silent "@fontsource/$id@5" > /dev/null)
	tar -xzf "$tmp"/fontsource-"$id"-*.tgz -C "$tmp"

	for variant in 400-normal 400-italic 700-normal; do
		file=$id-latin-$variant.woff2
		weight=${variant%-*}
		style=${variant#*-}

		cp "$tmp/package/files/$file" "$out/fonts/"

		cat >> "$out/fonts.css" <<CSS
@font-face {
  font-family: "$family";
  font-weight: $weight;
  font-style: $style;
  font-display: swap;
  src: url(fonts/$file);
}

CSS
	done

	rm -rf "$tmp/package"
}

add_font literata 'Literata'
add_font source-serif-4 'Source Serif 4'
add_font lora 'Lora'
add_font merriweather 'Merriweather'
add_font inter 'Inter'
add_font ibm-plex-sans 'IBM Plex Sans'
add_font atkinson-hyperlegible 'Atkinson Hyperlegible'
add_font jetbrains-mono 'JetBrains Mono'

rm -rf "$tmp"
