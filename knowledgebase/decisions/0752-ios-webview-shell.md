# 0752: mobile apps for std/ui programs: a web view shell first

Status: Proposed (path A chosen by the owner 2026-11-22, xw ask #317; task #758, xo-ios). The proof of concept decides the details; Accepted only when the owner says so.

## Context

A std/ui program (decision 0659) is `Model`, `Msg`, a pure `update` and a
`view` that returns `Html`. `ui.host` serves it: the server renders the
first page, a JavaScript runtime (about 19 KB, decision 0670) takes over,
the App's own `update` and `view` run in the page as wasm (stage 3), and
Msgs queue in `localStorage` and replay over HTTP and a WebSocket. The
model ports to a phone; the HTML views and DOM events do not port to
UIKit, SwiftUI or Compose.

Ask #317 gave four paths: A, a web view shell; B, a shared Xo core with
native shells that draw (Crux style), which needs an ios target and the
semantic component view of the std/ui events ADR (task #757, item 11);
C, server-driven native (a native app renders a component tree the
server sends, no Xo on the phone, every action needs the network); D,
not now. The owner chose A and asked two things first: does a web view
shell still reach native features (yes, through a message bridge), and
does it make Android easier (yes, the std/ui program is shared
unchanged; each platform adds a thin shell and one bridge).

## Decision

1. **A thin native shell around the platform web view.** On iOS a
   WKWebView in a small Swift app; on Android (later) a WebView in a
   small Kotlin app. The std/ui program, its runtime and its wasm client
   run unchanged inside it. No Xo code is compiled for the phone and no
   new compiler target is needed.
2. **Stage 1 (the proof of concept): the shell loads the App from its
   server.** The shell is given the App's URL; `ui.host` answers as it
   does for a browser. The page's `localStorage` queue keeps Msgs taken
   while the connection is down, so actions on an open page survive a
   drop. A cold start with no network shows nothing yet.
3. **Stage 2: a cold start without the server.** The shell keeps the
   App's page (as the server renders it, at load and after each change)
   and the files it runs on (the runtime, the wasm client) in the app's
   own storage. When the server does not answer at start, it shows the
   kept page at the App's own URL (`loadSimulatedRequest`) with its
   scripts inlined; the page's fetch of the wasm client is answered from
   the cache through the bridge. The origin stays the App's, so the
   `localStorage` queue, the sync URL and the live WebSocket URL (which
   std/ui's runtime builds from `location.host`) are the real ones: the
   wasm client predicts, Msgs queue, and the runtime sends them when the
   server is back. This is 0659's "offline is a long delay" without a
   service worker (WKWebView allows service workers only on app-bound
   domains). A custom URL scheme (WKURLSchemeHandler), the first
   proposal, was dropped: it changes the page's origin, so every sync
   would be cross-origin and the runtime's WebSocket URL wrong. Still to
   do: the same files packaged at build time, so the first start ever
   works offline.
4. **One bridge, typed hooks.** The page reaches native code through one
   message handler (`window.webkit.messageHandlers.xo` on iOS, a
   `@JavascriptInterface` object on Android) carrying `{hook, args}` and
   answering with a promise. The hooks are the typed platform hooks of
   the std/ui events ADR (item 2: clipboard, notify, haptic, then share,
   camera and biometrics): std/ui's runtime calls the bridge when it is
   present and the browser API otherwise, so the App's code is the same
   in a browser and in the shell. Until that ADR lands the proof of
   concept uses a hand written shim.
5. **Native around the page where it pays.** Push notifications (the
   device token reaches the server as a Msg or a hook result), deep
   links (a universal link becomes a page navigation, which 0670's page
   layer already handles), the status bar and safe areas, pull to
   refresh. Widgets, Live Activities and watch apps need native views
   and are outside this decision.
6. **Path B stays open.** The bridge and hooks carry over; a screen can
   move to native rendering once the component view exists. This
   decision does not add an ios target.

## Consequences

- An iOS app for a std/ui program is days of work, not a new backend and
  renderer; Android reuses everything but the shell.
- The content feels like a web page: scrolling, transitions and text
  input are HTML. The std/ui CSS has to carry the phone feel (safe
  areas, tap targets, no hover, no text zoom on focus).
- App Store review guideline 4.2 (minimum functionality) refuses apps
  that are only a wrapped website; native hooks (push, haptics, share)
  and offline use are what answer it. Unverified until a real
  submission.
- The proof of concept needs only Xcode's toolchain and the Simulator: a
  Swift file compiled with `swiftc` for the simulator SDK, a hand made
  `.app` bundle, `simctl install` and `launch`. A device build needs the
  owner's signing identity and is the owner's step.

## Proof of concept (examples/ios-shell, 2026-11-22)

- Stage 1 on the iPhone 17 Simulator (iOS 27.2) and an iPhone 15 Pro
  against examples/ui-todo: the page draws, an added todo is predicted
  by the wasm client and confirmed by the server, the haptic and
  clipboard hooks answer (`run.sh ... check`). A haptic is felt on the
  phone only from a generator that is kept and prepared; one made per
  tap was not felt (owner, on the device).
- Stage 2 on the Simulator (`offline-check.sh`): a todo added online; the
  server stopped; a cold start from the cache shows that todo, a new todo
  is predicted and queued; a second cold start still shows it; the server
  continues and takes it 6.5 s after it was shown pending (the page's
  own retry; the server continued 8 s after the launch).
- Found in std/ui's runtime (for task #757 and 0659 stage 4): a page
  killed without a pagehide leaves its Msg queue unclaimed for 10
  minutes, since the client id lives in sessionStorage; the shell marks
  queues free at a cold start. The confirmed model is not persisted, so
  an offline start shows the model of the last kept page; persisting the
  confirmed model and version beside the queue would remove the shell's
  page snapshots.

## Open questions (for the owner, as the proof of concept answers them)

- Where the shell lives and who makes it: a template in the repository
  (examples/), or generated by a tool (`xo` writes the Swift app and
  the bundle from the program's `xo.mod`).
- Whether the files packaged at build time come from `ui.host` (an
  export of the page and its files) or from the build tool fetching
  them from a running server.
- Push: which service sends (APNs directly from an Xo server through a
  std module, or a provider).
- Sign in inside a web view (cookies and passkeys work in WKWebView;
  third party sign in may need ASWebAuthenticationSession).

## Alternatives

- **B: shared core, native shells.** The most native result; needs an
  ios (and android) target or a wasm runtime on the phone, plus a
  SwiftUI and a Compose renderer for a component view that does not
  exist yet. Kept as the later step.
- **C: server-driven native.** No Xo on the phone, but every interaction
  needs the network, which gives up 0659's local-first model; LiveView
  Native is still experimental.
- **D: not now.** Only keeps std/ui's next design mobile-ready; the
  owner wants a proof of concept.
- **Capacitor or a similar wrapper.** Brings npm, a plugin ecosystem and
  its release cycle; the shell is a few hundred lines and 0659 rules out
  npm for std/ui.
- **A progressive web app only.** No store presence, weaker push and no
  native hooks on iOS; it remains available for free since the page is
  the same.
