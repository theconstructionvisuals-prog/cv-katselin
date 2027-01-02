#!/bin/sh
# Kokoaa Mac-ohjelman (Apple-siru) pakettiin. Käyttö: kokoa.sh ulos.zip /polku/ffmpeg /polku/rcodesign
# ffmpeg: npm-paketti @ffmpeg-installer/darwin-arm64. Vain omaan käyttöön, ei jaettavaksi eteenpäin.
set -e
cd "$(dirname "$0")"; ulos=$(realpath -m "$1"); t=$(mktemp -d); a="$t/Julkaisuohjelma.app/Contents"
sh sivu.sh
mkdir -p "$a/MacOS" "$a/Resources"
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags '-s -w' -o "$a/MacOS/Julkaisuohjelma" .
cp "$2" "$a/MacOS/ffmpeg"; chmod 755 "$a/MacOS/"*
python3 -c "
from PIL import Image;import sys
k=Image.open('../kuvake.png').convert('RGBA');k.thumbnail((720,720),Image.LANCZOS) if k.width>720 else None
if k.width<720: k=k.resize((720,round(720*k.height/k.width)),Image.LANCZOS)
p=Image.new('RGBA',(1024,1024),(0,0,0,0));from PIL import ImageDraw
ImageDraw.Draw(p).rounded_rectangle((100,100,924,924),185,fill=(21,23,26,255));k.thumbnail((560,560),Image.LANCZOS);p.alpha_composite(k,((1024-k.width)//2,(1024-k.height)//2));p.save(sys.argv[1])" "$a/Resources/kuvake.icns"
cat > "$a/Info.plist" <<'P'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Julkaisuohjelma</string>
<key>CFBundleDisplayName</key><string>Julkaisuohjelma</string>
<key>CFBundleIdentifier</key><string>fi.constructionvisuals.julkaisu</string>
<key>CFBundleExecutable</key><string>Julkaisuohjelma</string>
<key>CFBundleIconFile</key><string>kuvake</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>0.3</string>
<key>CFBundleVersion</key><string>3</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
<key>LSUIElement</key><true/>
<key>NSDocumentsFolderUsageDescription</key><string>Projektin kansiot luetaan ja tehdään tänne.</string>
<key>NSDesktopFolderUsageDescription</key><string>Projektin kansiot luetaan ja tehdään tänne.</string>
<key>NSDownloadsFolderUsageDescription</key><string>Projektin kansiot luetaan ja tehdään tänne.</string>
<key>NSRemovableVolumesUsageDescription</key><string>Projektin kansiot luetaan ja tehdään tälle levylle.</string>
</dict></plist>
P
"$3" sign "$t/Julkaisuohjelma.app"
rm -f "$ulos"; (cd "$t" && zip -qry "$ulos" Julkaisuohjelma.app); rm -rf "$t"
