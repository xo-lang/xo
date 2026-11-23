# 0753: std/ui semantic events and typed platform hooks

Status: Proposed (task #757, xo-4c; direction agreed by the owner
2026-11-22 in the xw-1 session, ~/xo-lead/notes/xw-1/stdui-events-adr-2026-11-22.md,
with mobile in view, xw ask #317). Accepted only when the owner says so.

## Context

std/ui's client runtime sends three events: click, submit and change
(std/ui.xo, the `["click","submit","change"]` listener). `ui.on(event,
msg)` renders `data-xo-EVENT` holding the Msg as JSON, and `ui.field(name)`
puts a placeholder in a Str field that the runtime fills from the form
when the event fires. A view never carries code: `render` refuses
`script`, `style`, `iframe`, `object` and `embed`, and any `on...`
attribute (decision 0659 point 6 leaves a typed `use js` escape hatch for
later).

So an App cannot take a drop, a key press or a copy to the clipboard. xw's
board is the first program that needs them: it ships its own
static/xw-board.js for drag and drop (xw task #756) and will drop it when
std/ui has these events. The owner asked for Phoenix LiveView's model
(events on elements, a server that checks each one) with phones in view:
decision 0752 wraps std/ui programs in a native web view shell whose one
bridge carries typed hooks, and names this ADR as where they are defined.

The owner's list has eleven items (the note above). This decision fixes
the shape all of them share and builds the first two (drag and drop, keys)
with the hooks the shell needs; the rest are staged below.

## Decision

1. **Semantic events, typed Msgs.** Each event is declared on an element
   with the Msg it sends, as `on` does, and placeholders in Str fields
   name what the runtime fills in. The server decodes and checks the Msg
   like any other (update, `allow`, the predict and rebase of 0659), so a
   new event adds no new trust: a forged placeholder value is a forged
   field. Events are named for what the user did, not for DOM events, so a
   phone and a desktop send the same Msg.

2. **Drag and drop.**
   - `ui.draggable(key: Str) -> Attr` marks an element that can be picked
     up; `key` names it (a card's id).
   - `ui.on_drop[E: Json](zone: Str, msg: E) -> Attr` marks a drop zone
     named `zone`; its Msg's Str fields may hold `ui.dragged()` (the key
     of what was dropped), `ui.drop_zone()` (the zone's name) and
     `ui.drop_before()` (the key of the draggable it was dropped before,
     "" at the end).
   - A position is the key it lands before, not an index: under 0659's
     rebase an index shifts when another client's Msg lands first, a key
     does not. `update` finds the key in its own list.
   - The runtime drags with Pointer Events (mouse, touch and pen alike;
     the HTML drag and drop API does not work with touch in a web view),
     shows the element under the pointer and a gap where it would land,
     and sends the Msg on release over a zone. Keyboard drag for access:
     space or enter on a focused draggable picks it up, the arrow keys
     move it between places and zones, space or enter drops, escape
     cancels; each step is announced through an `aria-live` region.
   - The Msg is predicted at once like a click (the wasm client applies
     it), so the card stays where it was dropped while the sync runs.

3. **Named key actions.**
   - `ui.key_action[E: Json](name: Str, keys: List[Str], msg: E) -> Attr`
     on an element binds `keys` to `msg` while focus is in that element;
     `App.key_actions([...])` binds them for the whole page (window
     level). `name` is the action's label for people ("Archive").
   - A key is `KeyboardEvent.key` in lower case (`k`, `enter`, `escape`,
     `arrowup`) with modifiers before it: `mod+k`, `shift+enter`. `mod` is
     Command on macOS and iOS, Control elsewhere. A key without a
     modifier other than shift does not fire while typing in an input,
     textarea or editable element.
   - On a phone (no keyboard) the named actions of the pressed element
     are shown in a long press menu, and the native shell may add them to
     its own menus; the same Msg is sent.
   - A bad key name is a fault at render, as a bad tag name is.

4. **Typed platform hooks instead of code in views.** `ui.Hook` is a std
   enum, one variant per platform ability; `ui.on_hook(event: Str, hook:
   Hook)` runs the hook when the event fires, and `ui.on_hook_result[E:
   Json](event, hook, msg: E)` also sends msg, whose Str fields may hold
   `ui.hook_result()` (`ok`, `unsupported`, `denied`, or the hook's
   value). The first variants: `Copy(text)`, `Notify(title, body)`,
   `Haptic(kind)` (light, medium, heavy, success, warning, error) and
   `Share(text, url)`. The runtime calls the native bridge of decision
   0752 when it is there (`{hook, args}`, answered with a promise) and the
   browser API otherwise (Clipboard API, Notification, Vibration, Web
   Share), so an App's code is the same in a browser and in the shell. A
   hook runs on the client inside the user's gesture (the clipboard and
   share require one) with no round trip. New abilities (camera,
   biometrics) are new variants, never raw JavaScript. This amends the no
   code rule (the refusals in `render`, the opt-in runtime of decision
   0670) only in that the runtime, not the view, performs these effects;
   a view still carries no code.

5. **Input events with debounce.** `on("input", msg)` is sent, and
   `ui.debounce(ms)` or `ui.throttle(ms)` on the same element spaces them
   (std/ui's page layer already debounces GET forms with
   `data-xo-submit-on-input`, decision 0670).

6. **Staged, in this order.**
   - Stage 1 (this decision): points 1 to 5. xw's board moves to
     `draggable` and `on_drop` and drops static/xw-board.js.
   - Stage 2: client only commands (show, hide, toggle a class, focus,
     with no round trip, a closed std enum like `Hook`), window events
     and subscriptions (resize, visibility), focus and scroll kept across
     live updates (the keyed patch keeps the focused input now; this
     extends it to scroll containers).
   - Stage 3: uploads with progress and drop targets (files dropped on a
     zone), streams and virtual lists with infinite scroll, confirm
     dialogs and focus traps, per element loading and dirty states (the
     pending state 0659 point 4 requires), and a semantic component view
     (list, row, badge, button, sheet) whose first renderer is HTML, so a
     native renderer (decision 0752 path B) can follow.
   Each later stage is its own decision or an amendment of this one.

## Consequences

- An App gets drag and drop and keyboard actions without JavaScript, and
  the same Msgs work in the iOS shell; the shell's hand written shim (0752
  point 4) is replaced by the runtime's hook calls.
- The runtime grows (pointer drag, keyboard drag, key map, hooks): its
  size is measured against today's before stage 1 lands, and the e2e
  drivers (~/xo-lead/notes/stdui/e2e/) get a drag, a keyboard drag and a
  key action case.
- A drop position by key, not index, means `update` searches its list;
  for board sized lists that costs nothing measurable.
- std/ui's features audit gains a row per new event and hook, each with
  its test.
- New public API: `draggable`, `on_drop`, `dragged`, `drop_zone`,
  `drop_before`, `key_action`, `App.key_actions`, `Hook`, `on_hook`,
  `on_hook_result`, `hook_result`, `debounce`, `throttle`; spec/std.md
  and std/changes/ui.md list them as they land.

## Alternatives

- **Raw DOM events with JavaScript in views** (a `phx-hook` with a
  script, `onclick`): refused; a view carries no code, and an agent
  written App should not need a second language checked.
- **DOM events exposed directly** (`on("dragover", ...)`,
  `on("keydown", ...)` with the event's fields): the Msg would carry
  pixel positions and key codes, differ between touch and mouse, and
  leave the hard parts (hit testing, keyboard drag, phones) to every App.
- **Index positions for drops**: simpler to read, wrong under concurrent
  edits (point 2).
- **The HTML drag and drop API**: no touch support in iOS and Android web
  views without a polyfill, and no keyboard path.
- **A `use js` hook escape hatch now** (0659 point 6): kept for later;
  the typed hooks cover what the shell needs, and each new ability is a
  reviewed variant.

## Open questions (for the owner)

1. Key syntax: `mod+k` strings (above, a fault at render when bad) or a
   typed `Key` value (`Key.mod("k")`) that the checker verifies.
2. On phones: a long press menu for every element with named actions by
   default, or only where the App asks for one.
