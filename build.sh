#!/bin/bash
# Bouwt KOGGEMonitor.exe en KOGGE-Monitor-Setup.exe (vanaf Linux).
# Benodigd: Go >= 1.22, nsis, binutils-mingw-w64-x86-64
set -e
cd "$(dirname "$0")"
# eerst de taalcontrole: geen installer met een onvertaalde tekst erin
python3 tools/taalcheck.py ui en de fr es it
printf '#!/bin/bash\nexec cat "${@: -1}"\n' > /tmp/rc-pp.sh && chmod +x /tmp/rc-pp.sh
(cd res && x86_64-w64-mingw32-windres --preprocessor=/tmp/rc-pp.sh -O coff -o ../rsrc_windows_amd64.syso kogge.rc)
mkdir -p build
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o build/KOGGEMonitor.exe .
makensis -V2 installer.nsi
ls -la build
# Op Windows zelf: go build -ldflags "-H windowsgui" -o KOGGEMonitor.exe .   (en installer.nsi met NSIS)
