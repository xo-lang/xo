// The Xo iOS shell (decision 0752, stage 1): a WKWebView around a std/ui
// App served by ui.host, with one message bridge for platform hooks.
// The page calls window.xoNative.call(hook, args) and gets a promise.
import CryptoKit
import SwiftUI
import UIKit
import WebKit

// The offline cache (decision 0752 stage 2): the App's page and the files
// it loads (the runtime, the wasm client), each kept by URL under
// Application Support. The page side fills it while the server answers;
// a start without the server shows the page from it.
struct Cache {
  static let dir: URL = {
    let d = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0].appendingPathComponent("xo-cache")
    try? FileManager.default.createDirectory(at: d, withIntermediateDirectories: true)
    return d
  }()
  static func file(_ url: String) -> URL {
    let h = SHA256.hash(data: Data(url.utf8)).map { String(format: "%02x", $0) }.joined()
    return dir.appendingPathComponent(h)
  }
  static func put(_ url: String, type: String, data: Data) {
    try? data.write(to: file(url), options: .atomic)
    try? Data(type.utf8).write(to: file(url).appendingPathExtension("type"), options: .atomic)
  }
  static func get(_ url: String) -> (type: String, data: Data)? {
    guard let d = try? Data(contentsOf: file(url)) else { return nil }
    let t = (try? String(contentsOf: file(url).appendingPathExtension("type"), encoding: .utf8)) ?? "application/octet-stream"
    return (t, d)
  }
  // The cached page with each cached script inlined, so it runs with no
  // network; nil when the page was never cached. An inlined script moves
  // to the end of the body (std/ui's runtime is `defer`, which an inline
  // script cannot be), and a `text/plain` script keeps its src in place,
  // where the runtime reads its own build stamp.
  static func offlinePage(_ url: URL) -> String? {
    guard let page = get(url.absoluteString), var html = String(data: page.data, encoding: .utf8) else { return nil }
    let re = try! NSRegularExpression(pattern: "<script([^>]*?)\\ssrc=\"([^\"]+)\"([^>]*)></script>")
    var tail = ""
    for m in re.matches(in: html, range: NSRange(html.startIndex..., in: html)).reversed() {
      let src = String(html[Range(m.range(at: 2), in: html)!]).replacingOccurrences(of: "&amp;", with: "&")
      guard let abs = URL(string: src, relativeTo: url)?.absoluteString, let js = get(abs),
            let code = String(data: js.data, encoding: .utf8) else { continue }
      let attrs = String(html[Range(m.range(at: 1), in: html)!]) + String(html[Range(m.range(at: 3), in: html)!])
      let srcAttr = String(html[Range(m.range(at: 2), in: html)!])
      let inline = "<script\(attrs.replacingOccurrences(of: " defer", with: ""))>" + code.replacingOccurrences(of: "</script", with: "<\\/script") + "</script>"
      html.replaceSubrange(Range(m.range, in: html)!, with: "<script type=\"text/plain\" src=\"\(srcAttr)\"></script>")
      tail = inline + tail
    }
    if let end = html.range(of: "</body>", options: .backwards) {
      html.insert(contentsOf: tail, at: end.lowerBound)
    } else {
      html += tail
    }
    return html
  }
}

// The URL the shell opens: the XO_APP_URL environment variable (simctl
// launch passes SIMCTL_CHILD_XO_APP_URL), else XoAppURL in Info.plist.
func appURL() -> URL {
  let env = ProcessInfo.processInfo.environment["XO_APP_URL"]
  let plist = Bundle.main.object(forInfoDictionaryKey: "XoAppURL") as? String
  return URL(string: env ?? plist ?? "http://localhost:8080/")!
}

// The page side of the bridge, injected before any page script runs. The
// click listener is the proof of concept's stand-in for std/ui's typed
// hooks (events ADR item 2): a tap on an element that sends a Msg gives
// a light haptic.
let shim = """
window.xoNative = {
  platform: 'ios',
  call: function (hook, args) {
    return window.webkit.messageHandlers.xo.postMessage({hook: hook, args: args || {}});
  }
};
document.documentElement.setAttribute('data-xo-native', 'ios');
(function () {
  var call = window.xoNative.call, fetch0 = window.fetch.bind(window), kept = {};
  // The shell has one page, so after a cold start every Msg queue in
  // localStorage is this page's to take: mark them free, which std/ui's
  // runtime otherwise does only on pagehide or after 10 minutes.
  try {
    if (!sessionStorage.getItem('xo-shell-live')) {
      for (var i = 0; i < localStorage.length; i++) {
        var k = localStorage.key(i), e = null;
        try { e = JSON.parse(localStorage.getItem(k)); } catch (x) {}
        if (e && e.client && Array.isArray(e.queue) && !e.free) { e.free = true; localStorage.setItem(k, JSON.stringify(e)); }
      }
      sessionStorage.setItem('xo-shell-live', '1');
    }
  } catch (x) {}
  function b64(buf) {
    var u = new Uint8Array(buf), s = '';
    for (var i = 0; i < u.length; i += 32768) { s += String.fromCharCode.apply(null, u.subarray(i, i + 32768)); }
    return btoa(s);
  }
  function bytes(s) {
    var b = atob(s), u = new Uint8Array(b.length);
    for (var i = 0; i < b.length; i++) { u[i] = b.charCodeAt(i); }
    return u;
  }
  function keep(url, r) {
    return r.arrayBuffer().then(function (buf) {
      return call('cache.put', {url: url, type: r.headers.get('Content-Type') || '', b64: b64(buf)});
    });
  }
  // Same-origin GETs of the files a page runs on (.wasm, .js, .css) are
  // kept as they load and answered from the cache when the network fails.
  window.fetch = function (input, init) {
    var u = new URL(typeof input === 'string' ? input : input.url, location.href);
    var get = !(init && init.method && init.method !== 'GET') && (typeof input === 'string' || input.method === 'GET');
    if (!get || u.origin !== location.origin || !/\\.(wasm|js|css)$/.test(u.pathname)) { return fetch0(input, init); }
    return fetch0(input, init).then(function (r) {
      if (r.ok && !kept[u.href]) { kept[u.href] = true; keep(u.href, r.clone()).catch(function () { kept[u.href] = false; }); }
      return r;
    }, function (err) {
      return call('cache.get', {url: u.href}).then(function (c) {
        return new Response(bytes(c.b64), {status: 200, headers: {'Content-Type': c.type}});
      }, function () { throw err; });
    });
  };
  // The page itself is kept as the server renders it now (the model in
  // it is the server's), at load and shortly after each change, with its
  // scripts; a failed fetch (offline) keeps the last one.
  var timer = 0;
  function snapshot() {
    fetch0(location.href, {credentials: 'same-origin', headers: {'Accept': 'text/html'}}).then(function (r) {
      if (!r.ok || (r.headers.get('Content-Type') || '').indexOf('text/html') !== 0) { return; }
      return keep(location.href, r).then(function () { window.xoNative.snapshots = (window.xoNative.snapshots || 0) + 1; });
    }).catch(function () {});
    document.querySelectorAll('script[src]').forEach(function (sc) { window.fetch(sc.src).catch(function () {}); });
  }
  function soon() { clearTimeout(timer); timer = setTimeout(snapshot, 1000); }
  document.addEventListener('DOMContentLoaded', function () {
    snapshot();
    new MutationObserver(soon).observe(document.body, {childList: true, subtree: true, characterData: true, attributes: true});
  });
  document.addEventListener('visibilitychange', function () { if (document.hidden) { snapshot(); } });
})();
document.addEventListener('click', function (e) {
  var t = e.target && e.target.closest && e.target.closest('[data-xo-click]');
  if (t) { window.xoNative.call('haptic', {style: 'medium'}); }
}, true);
document.addEventListener('submit', function (e) {
  if (e.target && e.target.hasAttribute && e.target.hasAttribute('data-xo-submit')) { window.xoNative.call('haptic', {style: 'medium'}); }
}, true);
"""

final class Bridge: NSObject, WKScriptMessageHandlerWithReply, WKNavigationDelegate {
  weak var web: WKWebView?
  var calls: [String: Int] = [:]
  // One generator per style, kept and prepared: a generator made for a
  // single tap fires before the Taptic Engine is ready and is not felt.
  let haptics: [String: UIImpactFeedbackGenerator] = [
    "light": UIImpactFeedbackGenerator(style: .light),
    "medium": UIImpactFeedbackGenerator(style: .medium),
    "heavy": UIImpactFeedbackGenerator(style: .heavy),
  ]

  override init() {
    super.init()
    for g in haptics.values { g.prepare() }
  }

  func userContentController(_ c: WKUserContentController, didReceive message: WKScriptMessage,
                             replyHandler: @escaping (Any?, String?) -> Void) {
    guard let body = message.body as? [String: Any], let hook = body["hook"] as? String else {
      replyHandler(nil, "xo bridge: a call needs {hook, args}")
      return
    }
    let args = body["args"] as? [String: Any] ?? [:]
    calls[hook, default: 0] += 1
    NSLog("xo bridge: %@ (%d)", hook, calls[hook]!)
    switch hook {
    case "haptic":
      let g = haptics[args["style"] as? String ?? "medium"] ?? haptics["medium"]!
      g.impactOccurred()
      g.prepare()
      replyHandler(true, nil)
    case "clipboard.write":
      UIPasteboard.general.string = args["text"] as? String ?? ""
      replyHandler(true, nil)
    case "clipboard.read":
      replyHandler(UIPasteboard.general.string ?? "", nil)
    case "share":
      let items: [Any] = [args["text"] as? String ?? ""]
      let sheet = UIActivityViewController(activityItems: items, applicationActivities: nil)
      web?.window?.rootViewController?.present(sheet, animated: true)
      replyHandler(true, nil)
    case "cache.put":
      guard let url = args["url"] as? String, let d = Data(base64Encoded: args["b64"] as? String ?? "") else {
        replyHandler(nil, "xo bridge: cache.put needs {url, type, b64}")
        return
      }
      Cache.put(url, type: args["type"] as? String ?? "", data: d)
      replyHandler(true, nil)
    case "cache.get":
      guard let c = Cache.get(args["url"] as? String ?? "") else {
        replyHandler(nil, "xo bridge: not cached")
        return
      }
      replyHandler(["type": c.type, "b64": c.data.base64EncodedString()], nil)
    case "calls":
      replyHandler(calls, nil)
    default:
      replyHandler(nil, "xo bridge: no hook \(hook)")
    }
  }

  // Links that leave the App's origin open in Safari, not in the shell.
  func webView(_ w: WKWebView, decidePolicyFor action: WKNavigationAction,
               decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
    if let u = action.request.url, action.navigationType == .linkActivated, u.host != appURL().host {
      UIApplication.shared.open(u)
      decisionHandler(.cancel)
      return
    }
    decisionHandler(.allow)
  }

  // XO_SHELL_SELFTEST: after the first load, drive the page the way a user
  // would and log one line that run.sh or offline-check.sh reads.
  //   1: add a todo, toggle it, call each hook (the server answers);
  //   offline-add: started from the cache, add a todo that only queues;
  //   offline-resume: started from the cache again, the queued todo is
  //   still shown; wait for the server to come back and take it.
  var tested = false
  func webView(_ w: WKWebView, didFinish n: WKNavigation!) {
    let mode = ProcessInfo.processInfo.environment["XO_SHELL_SELFTEST"] ?? ""
    if tested || mode == "" { return }
    tested = true
    let pre = """
      const wait = (ms) => new Promise((r) => setTimeout(r, ms));
      const titles = () => [...document.querySelectorAll('li span')].map((s) => s.textContent);
      const pending = () => document.documentElement.hasAttribute('data-xo-pending');
      const add = (t) => { const f = document.querySelector('form'); f.querySelector('input').value = t; f.requestSubmit(); };
      const offline = \(offlineStart);
      """
    let online = """
      const title = 'from the shell ' + Date.now();
      add(title);
      await wait(50);
      const predicted = titles().includes(title);
      const li = [...document.querySelectorAll('li')].find((l) => l.querySelector('span').textContent === title);
      if (li) { li.querySelector('button.check').click(); }
      await wait(2500);
      const row = [...document.querySelectorAll('li')].find((l) => l.querySelector('span').textContent === title);
      await window.xoNative.call('clipboard.write', {text: title});
      const clip = await window.xoNative.call('clipboard.read');
      let unknown = '';
      try { await window.xoNative.call('nope'); } catch (e) { unknown = String(e.message || e); }
      const calls = await window.xoNative.call('calls');
      return JSON.stringify({predicted: predicted, done: !!row && row.className === 'done', clip: clip === title,
        unknown: unknown, calls: calls, wasm: typeof WebAssembly === 'object', native: document.documentElement.dataset.xoNative,
        todos: titles().length, pending: pending(), snapshots: window.xoNative.snapshots || 0, title: title});
      """
    let offlineAdd = """
      await wait(1500);
      const before = titles();
      const title = 'offline ' + Date.now();
      add(title);
      await wait(1500);
      return JSON.stringify({mode: 'offline-add', offline: offline, before: before, predicted: titles().includes(title),
        pending: pending(), title: title});
      """
    let offlineResume = """
      await wait(1500);
      const kept = titles().filter((t) => t.indexOf('offline ') === 0);
      const was = pending();
      let waited = 0;
      while (pending() && waited < 40000) { await wait(250); waited += 250; }
      return JSON.stringify({mode: 'offline-resume', offline: offline, kept: kept, pendingAtStart: was,
        pending: pending(), waited: waited, titles: titles()});
      """
    let js = pre + (mode == "offline-add" ? offlineAdd : mode == "offline-resume" ? offlineResume : online)
    w.callAsyncJavaScript(js, arguments: [:], in: nil, in: .page) { r in
      switch r {
      case .success(let v): NSLog("xo selftest: %@", String(describing: v))
      case .failure(let e): NSLog("xo selftest failed: %@", String(describing: e))
      }
    }
  }

  // The server did not answer: show the cached page at the App's own URL
  // (so its origin, localStorage and sync URL are the real ones), once.
  var offlineStart = false
  func webView(_ w: WKWebView, didFailProvisionalNavigation n: WKNavigation!, withError e: Error) {
    if !offlineStart, let html = Cache.offlinePage(appURL()) {
      offlineStart = true
      NSLog("xo shell: offline start from the cache (%d bytes): %@", html.utf8.count, e.localizedDescription)
      w.loadSimulatedRequest(URLRequest(url: appURL()), responseHTML: html)
      return
    }
    let html = "<meta name=viewport content='width=device-width'><body style='font:17px -apple-system;padding:2em'>"
      + "<h3>Cannot reach the app</h3><p>\(e.localizedDescription)</p><p><a href='\(appURL().absoluteString)'>Try again</a></p>"
    w.loadHTMLString(html, baseURL: appURL())
  }
}

struct WebView: UIViewRepresentable {
  let bridge = Bridge()

  func makeUIView(context: Context) -> WKWebView {
    let conf = WKWebViewConfiguration()
    conf.userContentController.addScriptMessageHandler(bridge, contentWorld: .page, name: "xo")
    conf.userContentController.addUserScript(WKUserScript(source: shim, injectionTime: .atDocumentStart, forMainFrameOnly: true))
    let w = WKWebView(frame: .zero, configuration: conf)
    w.navigationDelegate = bridge
    w.allowsBackForwardNavigationGestures = true
    w.isInspectable = true
    bridge.web = w
    let refresh = UIRefreshControl()
    refresh.addAction(UIAction { _ in w.reload(); refresh.endRefreshing() }, for: .valueChanged)
    w.scrollView.refreshControl = refresh
    w.load(URLRequest(url: appURL(), cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 4))
    return w
  }

  func updateUIView(_ w: WKWebView, context: Context) {}
}

@main
struct XoShell: App {
  var body: some Scene {
    WindowGroup { WebView().ignoresSafeArea(.container, edges: .bottom) }
  }
}
