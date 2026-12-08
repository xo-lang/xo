# 0800: Caller location at compile time

Status: Proposed (owner 2026-12-07, xw decisions #780 and #781; task #1699).
Being drafted by xo-lang-1.

## Context

ADR 0799 (std/log's slog surface) needs a log record's source
(function, file, line). The owner chose a general intrinsic, usable
beyond std/log, computed at compile time (like Rust's `#[track_caller]`)
rather than a runtime stack walk.

## Decision

To be written: a marked function receives its call site's
{function, file, line} as a hidden constant, `caller()` reads it, and a
marked function calling another passes its own call site on.
