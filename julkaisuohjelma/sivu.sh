#!/bin/sh
# Hakee projektisivun nykyisen version ohjelman esikatselua varten.
set -e
cd "$(dirname "$0")"; mkdir -p web/sivu
python3 ../tyokalu/siivoa.py ../sivu.html web/sivu/sivu.html
cp ../marzipano.js ../logo.png ../kuvake.png ../archivo.woff2 web/sivu/
