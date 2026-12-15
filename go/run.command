#!/bin/zsh
set -e
cd "$(dirname "$0")"
if [[ ! -x dist/contractG.app/Contents/MacOS/contractG ]]; then ./build-macos.sh; fi
open dist/contractG.app
