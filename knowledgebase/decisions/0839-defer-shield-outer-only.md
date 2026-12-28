# 0839: defer cancellation shield blocks only outer cancellation

Status: Accepted (2026-12-27; owner, amends [0022](0022-shielded-defer.md))

## Context

Decision 0022 made `defer` blocks shielded from cancellation so cleanup
such as removing a temp file or closing a connection still runs after a
timeout or parent cancellation. The original implementation used a single
depth counter (`C_SHIELD` / `$shield`): whenever `shield > 0`, every
cancellation check returned `false` and every park was non-cancelable.

That blocked not only outer cancellation, but also cancellation created
**inside** the deferred code itself:

- `task.with_timeout(clock, 50ms, fn() { clock.sleep(400ms) })` inside a
  `defer` ran the full 400 ms before returning `Timeout`.
- A `scope s` opened inside a `defer` whose spawned child faulted while
  the body blocked in `ch.send` deadlocked with `XO-F001` instead of
  canceling the body and propagating the child fault.

## Decision

A `defer` shield blocks only cancellation originating **outside** that
`defer`. Scopes and timeouts opened inside deferred code cancel normally
(including child-fault and child-error propagation, `s.cancel()`, and
`task.with_timeout`), while remaining isolated from cancellation of any
enclosing scope outside the `defer`. Nested defers work identically: a
defer inside an inner scope is shielded from that inner scope's
cancellation, and when the inner scope exits, the outer defer remains
shielded from the outer scope.

The 5-second real-time limit on shielded deferred code (`XO-F005`) is
unchanged.

## Implementation

Both the native runtime (`std/native/llrt/layout.xo`, `ctx.xo`,
`budget.xo`, `pool.xo`, `tasks.xo`) and the WebAssembly runtime
(`compiler/wasm/rt3.xo`, `rt10.xo`) record the active shield boundary
node (`C_SHIELD_NODE` / `$shield_node`, with a rare-path linked save
stack `C_SHIELD_SAVED` / `$shield_saved` only when a nested defer begins
inside a scope opened inside an outer defer):

- Fast path (`shield == 0`): unchanged (checks `C_NODE` directly, zero
  extra work on no-defer code).
- When `scope_open` runs directly under a shield (`shield > 0` and
  current node equals the shield boundary), the new scope's body node is
  not linked as a child of the outer node (while `S_PARENT_NODE` still
  restores the outer node on `scope_close`). Outer cancellation therefore
  cannot propagate into the inner scope or any tasks it spawns.
- Cancellation checks and `park_wait` treat the context as shielded only
  when `shield > 0` and the current node is the shield boundary node.
- `scope_close` checks the shield-aware cancellation predicate before
  suppressing a child error on `mode == 2`.

See `spec/core.md` section 3.5 and `spec/changes.md` (0.67).
