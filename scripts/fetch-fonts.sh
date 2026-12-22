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

# add_font PACKAGE VERSION FAMILY
# Versions are exact, so a new release is never picked up silently.
add_font() {
	id=$1
	version=$2
	family=$3

	(cd "$tmp" && npm pack --silent "@fontsource/$id@$version" > /dev/null)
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

add_font literata 5.3.1 'Literata'
add_font source-serif-4 5.3.2 'Source Serif 4'
add_font newsreader 5.3.1 'Newsreader'
add_font eb-garamond 5.3.1 'EB Garamond'
add_font crimson-pro 5.3.1 'Crimson Pro'
add_font libre-baskerville 5.3.1 'Libre Baskerville'
add_font spectral 5.3.1 'Spectral'
add_font alegreya 5.3.1 'Alegreya'
add_font gentium-book-plus 5.3.1 'Gentium Book Plus'
add_font lora 5.3.1 'Lora'
add_font merriweather 5.3.1 'Merriweather'
add_font inter 5.3.2 'Inter'
add_font ibm-plex-sans 5.3.1 'IBM Plex Sans'
add_font atkinson-hyperlegible 5.3.1 'Atkinson Hyperlegible'
add_font jetbrains-mono 5.3.1 'JetBrains Mono'

rm -rf "$tmp"
