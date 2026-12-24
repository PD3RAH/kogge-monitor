#!/bin/bash
# Bouwt KOGGE Monitor voor macOS (Apple-chip, arm64) als "KOGGE Monitor.app" in een zip.
# Geen Xcode nodig: het geluid loopt via purego rechtstreeks naar CoreAudio.
set -e
cd "$(dirname "$0")"
V=$(grep -oP 'const Versie = "\K[^"]+' main.go)
naam="KOGGE-Monitor-$V-macOS-arm64"
map="build/$naam"
app="$map/KOGGE Monitor.app"
rm -rf "$map" "build/$naam.zip"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$app/Contents/MacOS/kogge-monitor" .
python3 tools/maak_icns.py res/kogge.ico "$app/Contents/Resources/kogge.icns" >/dev/null
cat > "$app/Contents/Info.plist" <<PL
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>KOGGE Monitor</string>
	<key>CFBundleDisplayName</key><string>KOGGE Monitor</string>
	<key>CFBundleIdentifier</key><string>org.koggemode.monitor</string>
	<key>CFBundleExecutable</key><string>kogge-monitor</string>
	<key>CFBundleIconFile</key><string>kogge</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>$V</string>
	<key>CFBundleVersion</key><string>$V</string>
	<key>LSMinimumSystemVersion</key><string>12.0</string>
	<key>LSUIElement</key><true/>
	<key>NSMicrophoneUsageDescription</key><string>KOGGE Monitor luistert naar een ontvanger of SDR om uitzendingen te decoderen. / KOGGE Monitor listens to a receiver or SDR to decode transmissions.</string>
	<key>NSHumanReadableCopyright</key><string>© 2026 Richard A. Hendriksen, PD3RAH — MIT</string>
</dict>
</plist>
PL
cp LICENSE "$map/"
cp res/LEESMIJ-mac.txt "$map/LEESMIJ.txt"
(cd build && zip -qry "$naam.zip" "$naam")
echo "build/$naam.zip"
