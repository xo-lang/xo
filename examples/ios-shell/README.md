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
- `offline-check.sh APP_DIR DEVICE SERVER_BIN [PORT]`: the offline cold
  start check (below).

Try it with the todo example (the Simulator shares the Mac's network):

    cd examples/ui-todo && xo run ./server -- 127.0.0.1:8080
    examples/ios-shell/build.sh /tmp/xoshell
    examples/ios-shell/run.sh /tmp/xoshell/XoShell.app "iPhone 17" http://127.0.0.1:8080/ check

The page calls native code with `window.xoNative.call(hook, args)`, which
answers a promise. Hooks so far: `haptic` ({style: light, medium or
heavy}), `clipboard.write` ({text}), `clipboard.read`, `share` ({text}),
`cache.put` and `cache.get` (the offline cache), `calls` (a count per
hook, for the self test). An unknown hook rejects. Until std/ui has typed
platform hooks (the events ADR), the shell gives a medium haptic for
every tap or form that sends a Msg.

## Offline cold start (stage 2)

While the server answers, the page side of the shell keeps the App's page
(as the server renders it, at load and a second after each change) and
the files it runs on (the runtime, the wasm client) in the app's
Application Support directory. When the server does not answer at start
(4 s), the shell shows the kept page at the App's own URL with its
scripts inlined, so the origin, `localStorage` and the sync URL are the
real ones: the wasm client predicts, Msgs queue, and std/ui's runtime
sends them when the server is back. After a cold start the shell marks
the Msg queues in `localStorage` free, so the new page takes over the
queue the killed one left (std/ui does that only on pagehide or after 10
minutes).

    cd examples/ui-todo && xo build -o /tmp/todo-server ./server
    examples/ios-shell/offline-check.sh /tmp/xoshell/XoShell.app "iPhone 17" /tmp/todo-server

checks it: a todo added online, the server stopped (SIGSTOP), a cold
start from the cache showing that todo, a todo added offline, a second
cold start still showing it, and the server (SIGCONT) taking it.

Limits: the first start ever needs the server (nothing is bundled at
build time yet); the kept page's model is as old as the last snapshot, so
a change made elsewhere shows only after the server is back.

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

Not here yet: the page bundled at build time, push notifications, deep
links, Android.
