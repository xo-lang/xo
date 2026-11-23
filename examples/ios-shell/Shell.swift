// The Xo iOS shell (decision 0752, stage 1): a WKWebView around a std/ui
// App served by ui.host, with one message bridge for platform hooks.
// The page calls window.xoNative.call(hook, args) and gets a promise.
import SwiftUI
import UIKit
import WebKit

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
document.addEventListener('click', function (e) {
  var t = e.target && e.target.closest && e.target.closest('[data-xo-click]');
  if (t) { window.xoNative.call('haptic', {style: 'light'}); }
}, true);
"""

final class Bridge: NSObject, WKScriptMessageHandlerWithReply, WKNavigationDelegate {
  weak var web: WKWebView?
  var calls: [String: Int] = [:]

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
      let style: UIImpactFeedbackGenerator.FeedbackStyle = (args["style"] as? String) == "heavy" ? .heavy : .light
      UIImpactFeedbackGenerator(style: style).impactOccurred()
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

  // XO_SHELL_SELFTEST=1: after the first load, drive the page the way a
  // user would (add a todo, toggle it), call each hook, and log one line
  // that the build's check reads.
  var tested = false
  func webView(_ w: WKWebView, didFinish n: WKNavigation!) {
    if tested || ProcessInfo.processInfo.environment["XO_SHELL_SELFTEST"] != "1" { return }
    tested = true
    let js = """
      const wait = (ms) => new Promise((r) => setTimeout(r, ms));
      const title = 'from the shell ' + Date.now();
      const form = document.querySelector('form');
      form.querySelector('input').value = title;
      form.requestSubmit();
      await wait(50);
      const predicted = [...document.querySelectorAll('li span')].some((s) => s.textContent === title);
      const li = [...document.querySelectorAll('li')].find((l) => l.querySelector('span').textContent === title);
      if (li) { li.querySelector('button.check').click(); }
      await wait(1500);
      const row = [...document.querySelectorAll('li')].find((l) => l.querySelector('span').textContent === title);
      await window.xoNative.call('clipboard.write', {text: title});
      const clip = await window.xoNative.call('clipboard.read');
      let unknown = '';
      try { await window.xoNative.call('nope'); } catch (e) { unknown = String(e.message || e); }
      const calls = await window.xoNative.call('calls');
      return JSON.stringify({predicted: predicted, done: !!row && row.className === 'done', clip: clip === title,
        unknown: unknown, calls: calls, wasm: typeof WebAssembly === 'object', native: document.documentElement.dataset.xoNative,
        todos: document.querySelectorAll('li').length, storage: Object.keys(localStorage).length});
      """
    w.callAsyncJavaScript(js, arguments: [:], in: nil, in: .page) { r in
      switch r {
      case .success(let v): NSLog("xo selftest: %@", String(describing: v))
      case .failure(let e): NSLog("xo selftest failed: %@", String(describing: e))
      }
    }
  }

  func webView(_ w: WKWebView, didFailProvisionalNavigation n: WKNavigation!, withError e: Error) {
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
    w.load(URLRequest(url: appURL()))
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
