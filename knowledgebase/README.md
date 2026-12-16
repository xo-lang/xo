# Knowledgebase

Durable project knowledge for Xo. Each folder has a `README.md` index with one
line per entry.

| Folder | What goes here |
|---|---|
| [infrastructure/](infrastructure/README.md) | How the project is built, laid out, and run: toolchain versions, repo layout, build and test commands, CI, external namespaces we own or plan to own. |
| [decisions/](decisions/README.md) | Architecture and language design decisions (ADRs): context, decision, consequences, alternatives rejected. |
| [gotchas/](gotchas/README.md) | Surprises and traps: things that broke, behaved unexpectedly, or are easy to get wrong, plus how to avoid them. |
| [guides/](guides/README.md) | Short guides for people coming from another language (Option and Result for Go programmers); the website copies them. |
| [drafts/](drafts/README.md) | Unpublished drafts of posts and documents (the owner and Xo Publish decide what is published). |

[std-performance-guide.md](std-performance-guide.md): how to write fast std code, from the std-against-Go timing audit (measure with a Go twin and quiet --ab, port Go's fast paths, allocation, views, word and byte loops, per-CPU kernels, raw memory, what did not pay), each rule with its measured case; read it before porting a Go package.

[maturity-gaps.md](maturity-gaps.md): what mature languages have that Xo does not yet (stability policy, registry and checksum database, security process, newcomer docs, editor support, platforms, drivers, observability, c-shared, public process), for the owner to revisit.

[positioning.md](positioning.md): why Xo, its measured advantages over and alongside Go, honest costs, and precedents for languages on Go and self-hosting.

[ai-and-ml.md](ai-and-ml.md): what it would take for Xo to replace Python for AI and ML (arrays, GPU, autodiff on effect-checked pure functions, interop, a REPL), and where Xo fits first: inference serving, backends whose effects show what touches the network or disk, and code AI writes (the owner's Q&A, 2026-11-05; exploration, nothing decided).

[frontend.md](frontend.md): whether Xo could do well in the js-framework-benchmark (WebAssembly cannot touch the DOM, so near but behind the top JS frameworks; bundle size unmeasured), front end options that fit Xo (server-rendered HTML, shared types, WebAssembly islands, a full reactive framework last), and what a reactive framework would offer (an effect-checked server and browser boundary, supply chain safety, fewer React bug classes) against its costs (the owner's Q&A, 2026-11-05; not now).

[wasm-and-jit.md](wasm-and-jit.md): WebAssembly runtimes (V8, wasmtime, wazero), AOT and JIT, and why Xo targets WASI with no runtime of its own and no general JIT (the owner's Q&A, 2026-10-30).

The language itself is specified in [../spec/core.md](../spec/core.md), the
current language only; [../spec/changes.md](../spec/changes.md) holds what each
draft changed and [../spec/toolchain.md](../spec/toolchain.md) the xo command,
diagnostics, debugging and targets (decision 0830). The
spec says *what* Xo is; decisions say *why*, and link to the spec section.
[spec-open-questions.md](spec-open-questions.md): the first drafts' open
questions (once spec Appendix B), each decided. [../spec/conventions.md](../spec/conventions.md) (approved by
the owner, 2026-11-05) collects the conventions for writing Xo,
each with its source.
