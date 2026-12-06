# 0787: std/ui: a refused Msg's reason, a view of the URL path, and a boolean attribute helper

Status: Accepted (owner, 2026-12-05, xw ask #713 answered 1A 2A 3A, decision
#714; tasks #1500, #1501, #1502, from xo-lang-2's evaluation app #1498).
Amended 2026-12-05 (owner, xw ask #721 answered A in the lead's
session): `allow` itself returns the optional reason, as first decided;
`refuse` and `receive_why` are folded into it (see Amendment).
Extends [0664](0664-ui-authorization-redaction.md) (allow),
[0670](0670-ui-page-layer.md) (the page layer) and
[0672](0672-ui-viewer-state.md) (tab state).

## Amendment (2026-12-05, ask #721)

`allow` is `(fn(M, Str, E) -> Str?)?` on `host` and `host_with`, and
`Server.receive_as` and `Scope.receive_as` take `fn(M, Str, E) -> Str?`:
None applies a Msg, Some(reason) refuses it ("" for no reason). The
`refuse` option and `receive_why` are removed; the 13 callers of a Bool
`allow` (std/ui tests, the stdtest corpus, examples/ui-shop,
test/release-eval/37-ui) answer None or Some(reason). Item 1 below is
otherwise unchanged; where it says `refuse`, read `allow`.

## Context

An App written from the spec (readlist, task #1498; gaps in
notes/xo-lang-2/ui-gaps-2026-12-05.md) hit three gaps:

1. A Msg that `allow` refused carried no reason, and the runtime reset a
   submitting form at submit, before the server answered: an invalid
   entry was lost with no message. HTMX answers 422 with the form
   re-rendered; React keeps the form's state.
2. A view read the query only: no detail route (`/item/1`) inside one App.
3. A boolean attribute (checked, disabled) took a list concatenation per
   element: `[attr(...)] + (if done { [attr("checked", "")] } else { [] })`.

## Decision

1. **A reason, and a reset only on acceptance (1A).** A Host takes
   `refuse: (fn(M, Str, E) -> Str?)?`: None applies a Msg, Some(reason)
   refuses it. It is `allow` with a reason; with both, a Msg must pass
   `allow`, then `refuse` (`allow`'s refusals have reason ""). The owner's
   wording was "allow returns an optional reason"; `allow`'s Bool type is
   kept so its 13 callers in std, examples and tests keep compiling, and
   `refuse` is the reason-giving form. `Server.receive_why` and
   `Scope.receive_why` are `receive_as` with a reason (`receive_as` now
   calls `receive_why`). `Down.refusals: List[Refusal{seq, reason}]` names
   each refused seq of the sync (on a thin reply too) and `Entry.reason`
   keeps the reason in the log. The browser runtime keeps each submitting
   form with its Msg's seq and, when a reply acknowledges that seq, resets
   the form if the Msg was accepted and keeps its input if it was refused.
   The latest reason shows in each element marked `data-xo-reason`
   (`ui.refusal()`, a `<p role="alert" aria-live="polite">`) and as
   `data-xo-refused-reason` on the root element, until a later Msg of the
   page is accepted. An `on_user` submit (not asked of allow) resets at
   once, as before.
2. **Path views (2A).** `App.with_path_view(fn(M, Str, url.Values) -> Html)`
   gives the view the page's path under the Host's prefix ("/" at the
   prefix, "/item/1" at prefix/item/1) and its query. The Host serves the
   page at every path under its prefix (routes registered before `mount`
   match first), and the page's root names the prefix in `data-xo-base`.
   The path rides in the page's query as `ui.PATH_KEY` ("xo-path"), so
   the sync (`Up.query`), the live socket (`q`), the frame and digest
   keys and the wasm client's `ClientIn.query` carry it with no new field;
   it is taken out before the view, `subset` and a `with_user` view see
   the query. A link to another path is fetched and morphed by the page
   layer (0670); a link to the same path with another query is rendered
   locally with the path kept.
3. **`ui.flag(name, on)` (3A).** `Attr` gains `off: Bool = false`;
   `flag` renders `name=""` when on and nothing when off. The morph
   already set a checkbox's and radio's `checked` from the attribute; it
   now also sets an option's `selected` (unless its select holds focus).

## Consequences

- A form whose Msg waits offline keeps its input until the sync that
  acknowledges it; a user who submits again sends a second Msg (the
  prediction already shows the first). Spec 86 says so.
- A path the view does not know is answered 200 with the view's own page;
  a 404 status for it would need the view to report one (not done).
- `with_user` and `with_path_view` do not combine: a `with_user` App's
  view is its user view, which gets the query without the path.
- Existing Apps are unchanged except that a form resets on
  acknowledgement instead of at submit: `refuse` defaults to None, the
  App's paths flag and `Attr.off` to false.

## Alternatives

- Change `allow` to return `Str?`: one hook, but a breaking change to 13
  callers, and None meaning "allowed" reads backwards.
- Keep resetting at submit and put the refused input back from the Msg:
  needs a map from Msg fields to form fields the runtime does not have.
- A router of views by path pattern inside std/ui: more API than a path
  string the view matches itself; it can be added on top later.
- A path field in Up, ClientIn and the live URL: four protocol changes
  where one reserved query key carries it through the paths that exist.
