#!/bin/sh
# Kokoaa Hostingeriin vietävän paketin samasta katselimesta. Käyttö: tyokalu/kokoa_palvelin.sh paketti.zip
set -e
cd "$(dirname "$0")/.."
ulos=$(realpath -m "${1:?anna zip-tiedoston nimi}"); t=$(mktemp -d)
cp -r palvelin/. "$t"; cp index.html "$t/katselin.html"; cp marzipano.js logo.png kuvake.png archivo.woff2 archivo-LICENSE.txt "$t"
rm -f "$ulos" "$t"/tila/*.json; (cd "$t" && zip -qr "$ulos" .); rm -rf "$t"
