# The Xo iOS shell (proof of concept)

Decision 0752, stage 1: an iOS app that is a WKWebView around a std/ui
App served by `ui.host`, with one message bridge for platform hooks. The
std/ui program is unchanged; no Xo code is compiled for the phone.

- `Shell.swift`: the whole app (SwiftUI, WKWebView, the bridge).
- `Info.plist`: the bundle; `XoAppURL` is the App's URL (the
  `XO_APP_URL` environment variable overrides it).
- `build.sh OUT_DIR`: builds `OUT_DIR/XoShell.app` for the Simulator with
  `swiftc`, no Xcode project. Needs Xcode (it sets `DEVELOPER_DIR`
  itself, so `xcode-select` may stay on the command line tools).
- `run.sh APP_DIR DEVICE URL [check]`: installs and starts it; `check`
  runs the self test and exits 0 only if it passed.

Try it with the todo example (the Simulator shares the Mac's network):

    cd examples/ui-todo && xo run ./server -- 127.0.0.1:8080
    examples/ios-shell/build.sh /tmp/xoshell
    examples/ios-shell/run.sh /tmp/xoshell/XoShell.app "iPhone 17" http://127.0.0.1:8080/ check

The page calls native code with `window.xoNative.call(hook, args)`, which
answers a promise. Hooks so far: `haptic` ({style: light or heavy}),
`clipboard.write` ({text}), `clipboard.read`, `share` ({text}), `calls`
(a count per hook, for the self test). An unknown hook rejects. Until
std/ui has typed platform hooks (the events ADR), the shell gives a light
haptic for every tap on an element that sends a Msg.

A phone: `build.sh OUT_DIR device PROFILE IDENTITY URL` builds and signs
for a device. PROFILE is a development `.mobileprovision` that lists the
phone (a wildcard App ID works; Xcode keeps them under
`~/Library/Developer/Xcode/UserData/Provisioning Profiles`), IDENTITY a
name from `security find-identity -v -p codesigning`, URL the App's
address as the phone reaches it (the server listening on `0.0.0.0`, the
Mac's `.local` name in the URL). Then
`xcrun devicectl device install app --device UDID OUT_DIR/XoShell.app`.
Checked on an iPhone 15 Pro on 2026-11-22 (installed, launched, the
phone's connections seen on the server).

Not here yet: a cold start without a network (stage 2 bundles the app
shell), push notifications, deep links, Android.
