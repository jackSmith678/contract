#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
if [[ -x "$HOME/Library/Caches/contractG-Go/go1.27.5/bin/go" ]]; then export PATH="$HOME/Library/Caches/contractG-Go/go1.27.5/bin:$PATH"; fi
mkdir -p dist
exe="dist/contractG-windows-amd64.exe"
# Keep the browser's local service independent of a console window.
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$exe" .
echo "$exe"
