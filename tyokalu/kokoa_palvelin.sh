#!/bin/sh
# Kokoaa Hostingeriin vietävän paketin. Käyttö: tyokalu/kokoa_palvelin.sh paketti.zip [paivitys]
# "paivitys" jättää asetukset.php:n pois, jotta palvelimella täytetyt tunnukset säilyvät.
set -e
cd "$(dirname "$0")/.."
ulos=$(realpath -m "${1:?anna zip-tiedoston nimi}"); t=$(mktemp -d)
cp -r palvelin/. "$t"; python3 tyokalu/siivoa.py sivu.html "$t/sivu.html"; cp marzipano.js logo.png kuvake.png archivo.woff2 archivo-LICENSE.txt "$t"
if [ "$2" = paivitys ]; then rm "$t/asetukset.php"; fi
rm -f "$ulos" "$t"/tila/*.json; (cd "$t" && zip -qr "$ulos" .); rm -rf "$t"
