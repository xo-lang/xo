#!/bin/bash
# Builds the Xo iOS shell for the Simulator without an Xcode project
# (decision 0752): build.sh OUT_DIR makes OUT_DIR/XoShell.app.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
out=${1:?usage: build.sh OUT_DIR [device PROFILE IDENTITY URL]}
export DEVELOPER_DIR=${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}
app="$out/XoShell.app"
mkdir -p "$app"
if [ "${2:-}" != device ]; then
  sdk=$(xcrun --sdk iphonesimulator --show-sdk-path)
  xcrun swiftc -sdk "$sdk" -target "$(uname -m)-apple-ios17.0-simulator" -O -parse-as-library "$here/Shell.swift" -o "$app/XoShell"
  cp "$here/Info.plist" "$app/Info.plist"
  codesign --force --sign - "$app" >/dev/null 2>&1
  echo "built $app"
  exit 0
fi
# A device build: PROFILE is a development .mobileprovision that lists the
# phone (a wildcard App ID works), IDENTITY the signing identity's name or
# hash, URL the App's address as the phone reaches it (the Mac's .local
# name, not 127.0.0.1). The bundle ID and entitlements come from the profile.
profile=${3:?device build: the .mobileprovision file}
identity=${4:?device build: the codesign identity}
url=${5:?device build: the App URL the phone reaches}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
security cms -D -i "$profile" > "$tmp/profile.plist"
team=$(/usr/libexec/PlistBuddy -c 'Print :TeamIdentifier:0' "$tmp/profile.plist")
bundle=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIdentifier' "$here/Info.plist")
cat > "$tmp/ent.plist" <<ENT
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>application-identifier</key><string>$team.$bundle</string>
  <key>com.apple.developer.team-identifier</key><string>$team</string>
  <key>get-task-allow</key><true/>
</dict></plist>
ENT
sdk=$(xcrun --sdk iphoneos --show-sdk-path)
xcrun swiftc -sdk "$sdk" -target arm64-apple-ios17.0 -O -parse-as-library "$here/Shell.swift" -o "$app/XoShell"
cp "$here/Info.plist" "$app/Info.plist"
/usr/libexec/PlistBuddy -c "Set :XoAppURL $url" "$app/Info.plist"
/usr/libexec/PlistBuddy -c 'Add :CFBundleSupportedPlatforms array' -c 'Add :CFBundleSupportedPlatforms:0 string iPhoneOS' "$app/Info.plist"
cp "$profile" "$app/embedded.mobileprovision"
codesign --force --sign "$identity" --entitlements "$tmp/ent.plist" "$app"
echo "built $app for a device ($team.$bundle, $url)"
