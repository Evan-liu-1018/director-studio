#!/bin/bash
set -e
cd "$(dirname "$0")/.."
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin:$HOME/go/bin"
if ! command -v npm >/dev/null && [ -s "$HOME/.nvm/nvm.sh" ]; then
  . "$HOME/.nvm/nvm.sh"
fi
for tool in go wails npm; do
  command -v "$tool" >/dev/null || { echo "Missing $tool. See README.md." >&2; exit 1; }
done

out="$PWD/build/bin"
mkdir -p "$out"
stamp=$(date +%Y%m%d-%H%M%S)
work=$(mktemp -d "${TMPDIR:-/tmp}/director-build.XXXXXX")
trap 'rm -rf -- "$work"' EXIT
# Isolate generated bindings, platform assets and Vite output from the working tree.
mkdir -p "$work/frontend/dist"
cp *.go go.mod go.sum wails.json "$work/"
cp -R frontend/src frontend/index.html frontend/*.json "$work/frontend/"
touch "$work/frontend/dist/placeholder"
mkdir "$work/build"
cp -R build/appicon.png build/darwin build/windows "$work/build/"
cd "$work"
export npm_config_prefer_offline=true npm_config_audit=false
case "$1" in
  mac)
    wails build -platform darwin/universal -m
    mkdir staging
    app="staging/Director Studio.app"
    ditto build/bin/director-studio.app "$app"
    codesign --force --sign - "$app"
    codesign --verify --deep --strict "$app"
    ln -s /Applications staging/Applications
    name="Director-Studio-macOS-universal-$stamp.dmg"
    hdiutil create -volname 'Director Studio' -srcfolder staging -format UDZO "$name"
    hdiutil verify "$name" >/dev/null
    ;;
  windows)
    name="Director-Studio-Windows-x64-$stamp.exe"
    wails build -platform windows/amd64 -m -o "$name"
    mv "build/bin/$name" "$name"
    file "$name" | grep 'PE32+.*x86-64'
    ;;
  *) exit 2 ;;
esac
mv "$name" "$out/$name"
printf '\nBuilt %s\n' "$out/$name"
if [ -t 1 ]; then open -R "$out/$name"; fi
