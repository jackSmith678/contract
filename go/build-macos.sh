#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ -x "$HOME/Library/Caches/contractG-Go/go1.27.5/bin/go" ]]; then export PATH="$HOME/Library/Caches/contractG-Go/go1.27.5/bin:$PATH"; fi
app="$PWD/dist/contractG.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
go build -trimpath -ldflags="-s -w" -o "$app/Contents/MacOS/contractG" .
cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>contractG</string>
<key>CFBundleIdentifier</key><string>local.contractg.desktop</string>
<key>CFBundleName</key><string>contractG</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>1.0.0</string>
<key>CFBundleVersion</key><string>1</string>
<key>CFBundleIconFile</key><string>app</string>
<key>NSHighResolutionCapable</key><true/>
<key>NSAppTransportSecurity</key><dict><key>NSAllowsLocalNetworking</key><true/></dict>
</dict></plist>
PLIST
if [[ -f app.icns ]]; then cp app.icns "$app/Contents/Resources/"; fi
codesign --force --sign "${SIGN_IDENTITY:--}" "$app"
if [[ "${1:-}" == "--dmg" ]]; then
 hdiutil create -ov -volname contractG -srcfolder "$app" -format UDZO dist/contractG.dmg
fi
echo "$app"
