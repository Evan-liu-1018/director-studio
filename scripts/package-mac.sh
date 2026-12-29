#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
wails build -platform darwin/universal -clean
app=$(find build/bin -maxdepth 1 -name '*.app' -print -quit)
test -n "$app"
staging=$(mktemp -d build/bin/stage.XXXXXX)
ditto "$app" "$staging/Director Studio.app"
ln -s /Applications "$staging/Applications"
hdiutil create -volname 'Director Studio' -srcfolder "$staging" -format UDZO "build/bin/Director-Studio-$(date +%Y%m%d%H%M%S).dmg"
