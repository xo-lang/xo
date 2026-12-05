// Runs std/ui's browser runtime (RUNTIME_JS, path in argv[2]) as several
// tabs of one browser: one shared localStorage, a sessionStorage each, and
// a fake sync server that keeps one seq per client and drops a Msg whose
// seq it has seen, as std/ui's Server.receive does. Prints a JSON report.
import { readFileSync } from "node:fs";
import vm from "node:vm";

const src = readFileSync(process.argv[2], "utf8");
const scenario = process.argv[3];

function storage() {
  const m = new Map();
  return {
    get length() { return m.size; },
    key(i) { return [...m.keys()][i] ?? null; },
    getItem(k) { return m.has(k) ? m.get(k) : null; },
    setItem(k, v) { m.set(k, String(v)); },
    removeItem(k) { m.delete(k); },
  };
}
const local = storage();
const server = { acked: new Map(), applied: [], down: false, status: 200, reloads: 0, build: "", syncs: 0, live: null, sockets: [], seen: null, seens: [], search: "", queries: [], sync: "/_xo/sync", urls: [], user: false, uacked: new Map(), uapplied: [], ups: [], wasm: false, wasmFail: false, forgot: new Set(), forgottenReplies: 0 };
function receive(up, url) {
  // Host.forget (task #919): an id the server forgot, carrying on past
  // seq 1, is answered forgotten and nothing is applied
  if (server.forgot.has(up.client) && up.msgs.length && up.msgs[0].seq > 1) {
    server.forgottenReplies++;
    return { down: { acked: 0, reset: null, entries: [], forgotten: true }, ver: server.applied.length, html: "<p>" + server.applied.length + "</p>", model: null, build: server.build };
  }
  let a = server.acked.get(up.client) ?? 0;
  // decision 0787: a title "bad" is refused with a reason
  const refusals = [];
  for (const e of up.msgs) {
    if (e.seq <= a) continue;
    a = e.seq;
    if (e.msg.Add && e.msg.Add.title === "bad") { refusals.push({ seq: e.seq, reason: "no bad titles" }); continue; }
    server.applied.push(e.msg);
  }
  server.acked.set(up.client, a);
  // the principal's own state (App.with_user): its own seqs per client
  let user;
  if (up.user) {
    server.ups.push(up.user.ver);
    let ua = server.uacked.get(up.client) ?? 0;
    for (const e of up.user.msgs) {
      if (e.seq <= ua) continue;
      ua = e.seq;
      server.uapplied.push(e.msg);
    }
    server.uacked.set(up.client, ua);
    user = { ver: server.uapplied.length, acked: ua, state: JSON.stringify({ n: server.uapplied.length }) };
  }
  server.seens.push(up.seen ?? "(none)");
  server.queries.push(up.query ?? "(none)");
  // ?model=1 adds the model; with ?view=0 the view is left out (task #451)
  const model = url.includes("model=1") ? { n: server.applied.length } : null;
  const html = model && url.includes("view=0") ? "" : "<p>" + server.applied.length + (user ? " u" + user.ver : "") + "</p>";
  return { down: { acked: a, reset: null, entries: [], refused: refusals.length, refusals }, ver: server.applied.length, html, model, user, build: server.build, seen: server.seen === null ? undefined : "d" + server.applied.length };
}

// A fake wasm client (data-xo-wasm): its _start reads the runtime's input
// on fd 0 and writes {html, awaiting} on fd 1, through the runtime's WASI
// imports; the view is "<w>N</w>", N the confirmed n plus the pending Msgs.
const FakeWasm = {
  compile: async () => ({ fake: true }),
  Instance: class {
    constructor(_mod, imp) {
      const memory = { buffer: new ArrayBuffer(1 << 16) };
      const w = imp.wasi_snapshot_preview1;
      this.exports = {
        memory,
        _start() {
          const dv = new DataView(memory.buffer);
          const u8 = new Uint8Array(memory.buffer);
          const parts = [];
          for (;;) {
            dv.setUint32(0, 64, true); dv.setUint32(4, 60000, true);
            w.fd_read(0, 0, 1, 8);
            const n = dv.getUint32(8, true);
            if (n === 0) break;
            parts.push(u8.slice(64, 64 + n));
          }
          if (server.wasmFail) throw new Error("trap");
          const input = JSON.parse(new TextDecoder().decode(Buffer.concat(parts)));
          const out = new TextEncoder().encode(JSON.stringify({ html: "<w>" + ((input.model.n ?? 0) + input.pending.length) + "</w>", awaiting: 0 }));
          u8.set(out, 64);
          dv.setUint32(0, 64, true); dv.setUint32(4, out.length, true);
          w.fd_write(1, 0, 1, 8);
        },
      };
    }
  },
};

class WS { constructor(u) { this.url = u; server.sockets.push(this); } close() {} }
function tab() {
  const handlers = {};
  const attrs = {};
  const root = {
    innerHTML: "",
    getAttribute: (k) => (k === "data-xo-sync" ? server.sync : k === "data-xo-build" ? server.build || null : k === "data-xo-live" ? server.live : k === "data-xo-seen" ? server.seen : k === "data-xo-wasm" ? (server.wasm ? "/_xo/app.wasm" : null) : null),
    hasAttribute: (k) => root.getAttribute(k) !== null,
    addEventListener: (n, f) => { handlers[n] = f; },
    contains: () => true,
  };
  const stEl = { textContent: JSON.stringify(server.user ? { ver: 0, model: {}, user: JSON.stringify({ n: server.uapplied.length }), uver: server.uapplied.length } : { ver: 0, model: {} }) };
  const listeners = {};
  const docHandlers = {};
  const timers = [];
  const ctx = {
    document: {
      getElementById: (id) => (id === "xo-ui" ? root : id === "xo-state" ? stEl : null),
      documentElement: { setAttribute: (k, v) => { attrs[k] = v; }, removeAttribute: (k) => { delete attrs[k]; }, hasAttribute: (k) => k in attrs },
      addEventListener: (n, f) => { docHandlers[n] = f; },
      hidden: false,
      activeElement: null,
    },
    window: { addEventListener: (n, f) => { listeners[n] = f; }, WebSocket: WS, WebAssembly: server.wasm ? FakeWasm : undefined },
    WebAssembly: FakeWasm,
    TextEncoder, TextDecoder, DataView, Uint8Array, Proxy, BigInt, performance,
    location: { pathname: server.path ?? "/", search: server.search, protocol: "http:", host: "test", reload: () => { server.reloads++; } },
    localStorage: local,
    sessionStorage: storage(),
    fetch: async (url, init) => {
      if (url.startsWith("/_xo/app.wasm")) return { ok: true, status: 200, arrayBuffer: async () => new ArrayBuffer(8) };
      server.syncs++;
      server.urls.push(url);
      if (server.down) throw new Error("offline");
      if (server.status !== 200) return { ok: false, status: server.status, json: async () => ({}) };
      const body = receive(JSON.parse(init.body), url);
      return { ok: true, status: 200, json: async () => body };
    },
    setInterval: () => 0,
    WebSocket: WS,
    setTimeout: (f) => { timers.push(f); return timers.length; },
    JSON, Math, Date, Error, Promise, Array, Object, String,
    FormData: class { get() { return null; } },
  };
  // with_path_view's data-xo-base (decision 0787)
  const ga = root.getAttribute;
  root.getAttribute = (k) => (k === "data-xo-base" ? server.base ?? null : ga(k));
  vm.runInNewContext(src, ctx);
  return {
    click(msg) {
      const t = { getAttribute: (k) => (k === "data-xo-click" ? JSON.stringify(msg) : null), closest(sel) { return sel === "[data-xo-click]" ? t : null; }, name: "", form: null };
      handlers.click({ target: t, preventDefault() {} });
    },
    uclick(act) {
      const t = { getAttribute: (k) => (k === "data-xo-uclick" ? JSON.stringify(act) : null), closest(sel) { return sel === "[data-xo-uclick]" ? t : null; }, name: "", form: null };
      handlers.click({ target: t, preventDefault() {} });
    },
    // a form's submit; form.resets counts its resets (decision 0787)
    submit(msg, form) {
      const t = { getAttribute: (k) => (k === "data-xo-submit" ? JSON.stringify(msg) : null), closest(sel) { return sel === "[data-xo-submit]" ? t : null; }, name: "", form: null, reset() { form.resets++; } };
      handlers.submit({ target: t, preventDefault() {} });
    },
    pagehide() { listeners.pagehide?.(); },
    pointer(kind) { docHandlers["pointer" + kind]?.({}); },
    flush() { while (timers.length) timers.shift()(); },
    view: () => root.innerHTML,
    attrs,
    session: ctx.sessionStorage,
  };
}
const settle = () => new Promise((r) => setTimeout(r, 20));

const sent = [];
const click = async (t, title) => { sent.push(title); t.click({ Add: { title } }); await settle(); };
if (scenario === "two-tabs") {
  // A sends, then a second tab opens and sends, then A sends again.
  const a = tab(); await settle();
  await click(a, "a1");
  const b = tab(); await settle();
  await click(b, "b1");
  await click(a, "a2");
  await click(b, "b2");
} else if (scenario === "reopen") {
  // A tab closes with Msgs queued while offline; a new tab sends them.
  const a = tab(); await settle();
  server.down = true;
  await click(a, "a1");
  a.pagehide();
  server.down = false;
  const b = tab(); await settle();
  await click(b, "b1");
} else if (scenario === "killed" || scenario === "killed-alive") {
  // A tab queues a Msg offline and is killed without pagehide (an iOS app
  // kill, a crash: its entry still looks live); a new tab opens at once
  // and must send it (task #760: it waited 10 minutes). In killed-alive A
  // was only suspended: it comes back and sends again, and the server
  // applies each Msg once.
  const a = tab(); await settle();
  server.down = true;
  await click(a, "a1");
  server.down = false;
  const b = tab(); await settle();
  await click(b, "b1");
  if (scenario === "killed-alive") await click(a, "a2");
}
let extra = {};
if (scenario === "forgotten") {
  // the server forgets a tab's id while it is offline with two Msgs
  // queued; its next sync is answered forgotten, and the tab sends both
  // again under a new id, numbered from 1, each applied once
  const a = tab(); await settle();
  await click(a, "a1");
  const old = a.session.getItem(a.session.key(0));
  server.down = true;
  await click(a, "a2");
  await click(a, "a3");
  server.forgot.add(old);
  server.acked.delete(old);
  server.down = false;
  await click(a, "a4");
  const now = a.session.getItem(a.session.key(0));
  extra = { before: String(server.forgottenReplies), during: now !== old && now ? "renewed" : "same", stored: [...Array(local.length)].map((_, i) => local.key(i)).filter((k) => k.includes("|")).length, after: [...Array(local.length)].map((_, i) => local.key(i)).some((k) => k.endsWith("|" + old)) ? "old key kept" : "" };
}
if (scenario === "cold-start" || scenario === "cold-start-build") {
  // A page confirms two Msgs online; the app is started again with no
  // network from a kept copy of the first page (version 0, the initial
  // model), as decision 0752's shell does: it must show the last
  // confirmed view, not the initial one (task #761). From another build
  // the kept state is not used (its model may not decode).
  server.build = "v1";
  const a = tab(); await settle();
  await click(a, "a1");
  await click(a, "a2");
  server.down = true;
  if (scenario === "cold-start-build") server.build = "v2";
  const b = tab(); await settle();
  extra = { before: a.view(), after: b.view() };
}
if (scenario === "unauthorized" || scenario === "forbidden") {
  const a = tab(); await settle();
  server.status = scenario === "unauthorized" ? 401 : 403;
  await click(a, "a1");
  const keys = [];
  for (let i = 0; i < local.length; i++) keys.push(local.key(i));
  extra = { attrs: Object.keys(a.attrs).sort(), reloads: server.reloads, stored: keys.length, session: a.session.length };
}
if (scenario === "stale") {
  // the server is redeployed with a new build: a page that is offline
  // keeps its queue, and reloads only once the queue has been sent
  server.build = "v1";
  const a = tab(); await settle();
  const r0 = server.reloads;
  server.build = "v2";
  server.down = true;
  await click(a, "a1");
  const r1 = server.reloads;
  server.down = false;
  await click(a, "a2");
  extra = { attrs: Object.keys(a.attrs).sort(), reloads: server.reloads, before: String(r0) + "," + String(r1) };
}
if (scenario === "reconnect") {
  // the live socket comes back (after a server restart, say): the page
  // syncs at once instead of at its next 30 s check
  server.live = "/_xo/live";
  const a = tab(); await settle();
  const ws = server.sockets[0];
  ws.onopen(); await settle();
  const first = server.syncs;
  ws.onclose(); a.flush();
  server.sockets[1].onopen(); await settle();
  extra = { before: String(first), reloads: server.syncs };
}
if (scenario === "busy-notice") {
  // the live socket tells of the version this tab's own sync, still in
  // flight, brings back: the reply has it, so no second sync (task #500:
  // each action made two); a newer version still syncs again
  server.live = "/_xo/live";
  const a = tab(); await settle();
  const ws = server.sockets[0];
  ws.onopen(); await settle();
  const counts = [];
  for (const [title, data] of [["n1", () => String(server.applied.length)], ["n2", () => JSON.stringify({ ver: server.applied.length, q: "", html: "<p>x</p>" })], ["n3", () => String(server.applied.length + 1)]]) {
    const s0 = server.syncs;
    a.click({ Add: { title } });
    ws.onmessage({ data: data() }); await settle();
    counts.push(server.syncs - s0);
  }
  extra = { during: counts.join(",") };
}
if (scenario === "seen") {
  // a Host with redact names the digest of the page (data-xo-seen, then
  // Sync.seen): every sync sends back the one it has
  server.seen = "d0";
  const a = tab(); await settle();
  await click(a, "a1");
  await click(a, "a2");
  extra = { before: server.seens.join(",") };
}
if (scenario === "query") {
  // tab state in the URL (App.with_url_view): each sync names the page's
  // query, so the server renders the view the tab is on
  server.search = "?tag=drink&sort=price";
  const a = tab(); await settle();
  await click(a, "a1");
  extra = { before: server.queries.join(",") };
}
if (scenario === "scoped") {
  // a page in a scope (decision 0686) names itself in its sync URL; the
  // runtime's own parameters join that query
  server.sync = "/_xo/sync?page=%2Froom%2F1";
  const a = tab(); await settle();
  await click(a, "a1");
  extra = { before: server.urls[server.urls.length - 1] };
}
if (scenario === "pointer") {
  // a sync reply lands while the pointer is down on the view: the view is
  // kept until the pointer is up and the click has run
  const a = tab(); await settle(); a.flush();
  const before = a.view();
  a.pointer("down");
  await click(a, "a1");
  const during = a.view();
  a.pointer("up");
  const afterUp = a.view();
  a.flush();
  extra = { before, during, afterUp, after: a.view() };
}
if (scenario === "hold") {
  // a page script sets data-xo-hold (xw's board during a drag, task
  // #890): a sync reply waits, with no pointer down and past a second,
  // until the attribute is gone and the pointer is up
  const a = tab(); await settle(); a.flush();
  const before = a.view();
  a.attrs["data-xo-hold"] = "";
  await click(a, "a1");
  a.flush();
  const during = a.view();
  delete a.attrs["data-xo-hold"];
  a.pointer("up");
  const afterUp = a.view();
  a.flush();
  extra = { before, during, afterUp, after: a.view() };
}
if (scenario === "user") {
  // acts on the principal's own state (on_user): sent apart from shared
  // Msgs with their own seqs, once each; a "u<n>" from the live socket
  // syncs a page whose state is older; a second tab starts from the state
  server.user = true;
  server.live = "/_xo/live";
  const a = tab(); await settle();
  a.uclick({ Type: { s: "hi" } }); await settle();
  a.uclick("Post"); await settle();
  await click(a, "a1");
  const ws = server.sockets[0];
  const s0 = server.syncs;
  ws.onmessage({ data: "u2" }); await settle();
  const s1 = server.syncs;
  ws.onmessage({ data: "u3" }); await settle();
  const b = tab(); await settle();
  extra = { before: server.uapplied.join("|"), during: String(s1 - s0) + "," + String(server.syncs - s1), after: a.view(), afterUp: server.ups.join(",") };
}
if (scenario === "wasm" || scenario === "wasm-fail") {
  // a wasm client asks for the model only once its module has loaded
  // (view=0) and renders the reply itself; when its render fails it asks
  // again with the server's view (task #451)
  server.wasm = true;
  server.wasmFail = scenario === "wasm-fail";
  const a = tab(); await settle();
  await click(a, "a1");
  extra = { before: server.urls.join(","), after: a.view() };
}
if (scenario === "path") {
  // a page under data-xo-base sends its path as xo-path before its query
  server.base = "/app"; server.path = "/app/item/1"; server.search = "?show=x";
  const a = tab(); await settle();
  await click(a, "a1");
  extra = { before: server.queries.join(",") };
}
if (scenario === "refused-form") {
  // a refused submit keeps the form's input and shows why; an accepted
  // one resets it and clears the reason (decision 0787)
  const a = tab(); await settle();
  const form = { resets: 0 };
  sent.push("bad"); a.submit({ Add: { title: "bad" } }, form); await settle();
  const before = form.resets + "|" + (a.attrs["data-xo-refused-reason"] ?? "");
  sent.push("ok"); a.submit({ Add: { title: "ok" } }, form); await settle();
  extra = { before, after: form.resets + "|" + (a.attrs["data-xo-refused-reason"] ?? "") };
}
console.log(JSON.stringify({ sent, applied: server.applied.map((m) => m.Add.title), clients: server.acked.size, ...extra }));
