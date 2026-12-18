# 0835: xo bench --ab runs wasm modules

Status: Accepted (owner, xw decision #964, 2026-12-18; task #2443). Amends
0340's command surface.

## Context

`xo bench --ab` ran native programs and scripts. Measuring a wasm speedup
meant hand-written wrapper scripts that built two modules, ran each under
Node or wasmtime and parsed its JSON times ([task #2439's A/B]).
Decision 0340 gave one tool and one verdict rule; wasm modules had no
path through it.

## Decision

`xo bench --ab` takes the toolchain's `--targets` flag: when it names
`wasip1/wasm` or `wasip2/wasm`, A and B are wasm modules and the target
is a wasm one. `--runtime=wasmtime` (default) or `--runtime=node` picks
the engine. `--runtime` without a wasm target is `XO1534`; a non-wasm or
unsupported target, or `--runtime=node` with a `wasip2/wasm` component,
is also `XO1534`. An unknown runtime is a usage error (exit 2).

- `--runtime=node` runs `node --no-warnings compiler/wasm/run.mjs MODULE
  ARGS...` (the goldens' runner; `$XO_WASM_RUNNER`, else beside the xo
  checkout).
- `--runtime=wasmtime` runs `wasmtime run -C cache=n -S inherit-env=y
  --argv0 MODULE --dir .::. --dir /::/ MODULE ARGS...` (`-W
  max-wasm-stack=1073741824,async-stack-size=1077936128` for a
  `wasip2/wasm` component), matching run.mjs's environment and
  preopens.
- The modules are the existing program arguments: benchmark them with
  the module's own timing JSON line on stdout (read by `reported`) and
  the process metrics (wall_ms, cpu_ms, max_rss_kb) as for native
  programs; `--args-a`/`--args-b`, `--env-a`/`--env-b` and `--` pass to
  the module. Staging into tmpfs, rounds, bootstrap intervals and the
  verdict are unchanged.

## Consequences

- A wasm speed claim is one `xo bench --ab --targets=wasip1/wasm
  --runtime=node old.wasm new.wasm` call.
- spec/toolchain.md lists the flags and XO1534; xo bench --help and the
  CHANGELOG document them.

## Alternatives

- A `--wasm=RUNTIME` flag: rejected by the owner (decision #964); every
  other xo command names its target with `--targets`.
- Building the modules inside bench: rejected; xo bench measures
  programs built first (decision 0340), so each side's build settings
  stay with `xo build`.
