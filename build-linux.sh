#!/bin/sh
# Bouwt KOGGE Monitor voor Linux, voor beide processortypen die in
# Chromebooks zitten: Intel/AMD (amd64) en ARM (arm64).
set -e
cd "$(dirname "$0")"
VERSIE=$(sed -n 's/^const Versie = "\(.*\)"/\1/p' main.go)
UIT=build/linux
rm -rf "$UIT"
mkdir -p "$UIT"

for ARCH in amd64 arm64; do
    MAP="$UIT/kogge-monitor-$VERSIE-$ARCH"
    mkdir -p "$MAP"
    echo "bouwen voor $ARCH..."
    CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -trimpath \
        -ldflags "-s -w" -o "$MAP/kogge-monitor" .
    cp res/LEESMIJ.txt "$MAP/LEESMIJ.txt"
    cp res/LEESMIJ-CHROMEBOOK.txt "$MAP/LEES-DIT-EERST.txt"

    # starter voor in het menu van ChromeOS
    cat > "$MAP/kogge-monitor.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=KOGGE Monitor
Comment=Meeluisteren met KOGGE Chat via een online SDR
Exec=/opt/kogge-monitor/kogge-monitor
Icon=/opt/kogge-monitor/kogge.png
Terminal=false
Categories=HamRadio;Network;
EOF

    cat > "$MAP/installeer.sh" <<'EOF'
#!/bin/sh
# Zet KOGGE Monitor in /opt en in het menu van ChromeOS.
set -e
MAP=$(cd "$(dirname "$0")" && pwd)
sudo mkdir -p /opt/kogge-monitor
sudo cp "$MAP/kogge-monitor" /opt/kogge-monitor/
sudo cp "$MAP/kogge.png" /opt/kogge-monitor/ 2>/dev/null || true
sudo chmod +x /opt/kogge-monitor/kogge-monitor
sudo mkdir -p /usr/share/applications
sudo cp "$MAP/kogge-monitor.desktop" /usr/share/applications/
echo
echo "Klaar. KOGGE Monitor staat nu in je menu, onder de Linux-apps."
echo
echo "Nog een ding, eenmalig: zet poort 47327 door."
echo "  Instellingen > Over ChromeOS > Ontwikkelaars > Linux-ontwikkelomgeving"
echo "  > Poorten doorsturen > Toevoegen > 47327 (TCP)"
echo "Daarna is de monitor te bereiken op http://localhost:47327"
EOF
    chmod +x "$MAP/installeer.sh"
    cp res/kogge.png "$MAP/kogge.png" 2>/dev/null || true

    tar -czf "$UIT/kogge-monitor-$VERSIE-linux-$ARCH.tar.gz" -C "$UIT" \
        "kogge-monitor-$VERSIE-$ARCH"
done

ls -la "$UIT"/*.tar.gz
