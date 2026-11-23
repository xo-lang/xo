#!/bin/bash
# Builds the Xo iOS shell for the Simulator without an Xcode project
# (decision 0752): build.sh OUT_DIR makes OUT_DIR/XoShell.app.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
out=${1:?usage: build.sh OUT_DIR}
export DEVELOPER_DIR=${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}
sdk=$(xcrun --sdk iphonesimulator --show-sdk-path)
app="$out/XoShell.app"
mkdir -p "$app"
xcrun swiftc -sdk "$sdk" -target "$(uname -m)-apple-ios17.0-simulator" -O -parse-as-library "$here/Shell.swift" -o "$app/XoShell"
cp "$here/Info.plist" "$app/Info.plist"
codesign --force --sign - "$app" >/dev/null 2>&1
echo "built $app"
