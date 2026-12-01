# 0766: Checked GPU kernels (Metal sources in .metal files, checked at build)

Status: Accepted (the owner, 2026-11-23, xw ask #362; task #819: the
owner's agent survey item 3). Stage 1 (kernels in .metal files, checked
by kernels_test.xo) is built; stage 2 (the build-time metal check through
DEVELOPER_DIR, decision #353) follows.

Moved 2026-11-30: the AI code this decision names lives in the private repository xo-lang/llm (task #1055, xw decision #516); its paths are written xo-lang/llm:PATH. The decision stays in xo.

## Context

xo-lang/llm:engine/metal holds its Metal kernels as MSL inside Xo string
lists: about 3,760 source lines across gemma.xo (1,978), moe.xo (1,428),
llama.xo (271) and main.xo (85), 169 of them with `${...}` interpolation,
built by 47 `*_src` functions that take a name, element types, tile
sizes and mode flags. `metalgen kcheck` compiles the 830 kernels in 6
sources at run time through the Metal framework. Three things cost
agents time on every kernel change (task #811's probes, s286 to s295):

- A kernel is declared in three places: a field of the `Kernels` (or
  `MoeKernels`) struct, a `name: mk_kernel(src, "name")?,` line, and its
  source in the concatenation (moe.xo's `moe_src`). A missed one is a
  run-time error at model load, after a build.
- An MSL error shows only at run time, as `program_source:LINE:COL` in
  the concatenated string, which matches no file. Finding the kernel
  takes a search.
- MSL inside Xo strings gets no editor or compiler help: quotes,
  `${` and backslashes need escaping, and no MSL tool reads the file.

The CPU paths (the `exact` reference, lm.xo) are not part of this.

Facts (2026-11-23, this Mac): Xcode 27.2 is installed but
`xcrun -sdk macosx metal` fails with "missing Metal Toolchain"
(`xcodebuild -showComponent MetalToolchain`: uninstalled); the active
developer directory is the Command Line Tools, which have no `metal`.
The shim (xometal.m) compiles with `newLibraryWithSource` at language
version 4.0, so the runtime compiler works without the toolchain.

## Decision

1. **Kernels live in .metal files.** `xo-lang/llm:engine/metal/kernels/`
   holds plain MSL (`common.metal` with the shared helpers such as `bf`
   and `nib4`, then one file per area: `llama.metal`, `gemma.metal`,
   `moe.metal`, `attn.metal`). Each is embedded at build time with
   decision 0304's `const K_GEMMA: Str = embed("kernels/gemma.metal")`.
   No MSL text stays in .xo files.
2. **Variants without string building.** What the `*_src` functions
   vary today becomes MSL:
   - element types and names: a `template` kernel with explicit
     instantiations, `template [[host_name("qmr64ha")]] kernel void
     qmr<float>(...);`;
   - mode flags (fast or exact, the 2 byte or float cache, probe
     settings): preprocessor macros passed when the library is built
     (`MTLCompileOptions.preprocessorMacros`, through a new shim entry
     `xg_lib(src, macros)`);
   - sizes that are fixed per kernel (`mpos`, `sg`, tile sizes):
     template parameters; sizes known only at load (hidden width):
     buffer parameters, as most kernels already take.
3. **One registry.** A kernel is declared once, by its `kernel` (or
   `host_name`) in a .metal file. Xo looks pipelines up by name from the
   built library (`Lib.kernel(name) -> Int ! Str`, every name resolved
   once at model load into the existing struct fields, so the hot path
   is unchanged). `kernels_test.xo` fails when a name the .xo files ask
   for is in no .metal file, or a .metal kernel is asked for by none.
4. **Checked during the build.** `xo build` (and `xo check`) runs
   `xcrun -sdk macosx metal -std=metal4.0 -fsyntax-only` on every
   embedded `.metal` file, once per variant line the file declares
   (`// xo:metal -DXO_FAST=1`), and reports each error as a diagnostic
   at the .metal file's line and column, under a new code (claimed with
   code-claim.sh when built). It runs on a darwin host only, is keyed on
   the embed's digest and the variant (an unchanged file is not checked
   again), and when the Metal Toolchain is missing it is a note naming
   `xcodebuild -downloadComponent MetalToolchain`, not an error.
   Until the toolchain is installed (an owner decision: a system
   install), `kernels_test.xo` also builds each file through the
   runtime compiler and maps `program_source:LINE` back to the file,
   so errors still name the .metal line.
5. **Order.** Stage 1: the shim entry and the registry lookup, then the
   files moved area by area (moe first, the area task #811 edits), each
   with `metalgen kcheck` and the 26B and small model regressions (sv10,
   sv26, s282 ids) equal before and after. Stage 2: the build-time check
   in compiler/ (needs the toolchain on the Mac). Stage 3: delete
   `kcheck` once the test and the build check cover it.

## Stage 1 as built (2026-11-23, branches xo-ai-k and xo-ai-k2)

- Four files: `kernels/llama.metal`, `moe.metal`, `gemma.metal`,
  `demo.metal` (main.xo's matmul and linear kernels). No `common.metal`:
  each area kept the helpers it had, and one file is one library, so a
  shared file would be a second embed concatenated per library. No MSL
  text is left in the .xo files.
- Mode flags are `#define` lines that `metal_src(text, file, defines)`
  (llama.xo) puts before the file's text, followed by `#line 1
  "FILE.metal"`, so a runtime compile error names the .metal line
  (checked: a broken line 45 reported `llama.metal:45:66`). No new shim
  entry was needed; `xg_lib(src, macros)` is not built. The macros:
  XO_FAST (llama, gemma: `#if XO_FAST` hunks), XO_PM and XO_PS (gemma's
  qmmp probe tile, defaults 32 and 4).
- Kernels that differed only in Xo-computed constants were folded into
  `template <int T0, ...>` kernels with `host_name` instantiations
  (moe: 48 kernels into 18 templates; gemma: 40 into 14). Names are
  unchanged.
- The registry is `kernel_names(src)` (llama.xo: each `kernel void
  NAME(`, and the host name of each instantiation) checked against the
  `mk_kernel(src, "NAME")` calls by kernels_test.xo, both ways, for
  llama, moe and gemma; every kernel of every file is compiled in every
  mode its loader uses (9 tests). Pipelines are still made by
  `mk_kernel(src, name)` at load; `Lib.kernel(name)` is not built.
- Evidence: kcheck 818 kernels PASS; SmolLM2 output unchanged; the 26B
  regression (sv26: ids, bit identity in 5 modes, the server's digests,
  sampling) PASS; E2B and E4B gbatch at 16 and 64 and exact and fast
  runs give the same ids as before; the demo's matmul errors against the
  CPU are equal to before.
- Trap: a folded template kernel needs `op.template
  get_..._cooperative_tensor<...>()`
  (gotchas/metal-template-kernel-dependent-names.md).

## Consequences

- A new kernel is one edit in one file; a misspelled or missing one
  fails `xo test` (and, in stage 2, `xo build`) at a file and line.
- The kernels can be read and edited as MSL; the .metal files are the
  source a reader of the article or a port to another backend starts
  from.
- Stage 2 adds an external tool to `xo build` on darwin, the first one
  run for an embedded file. It is skipped (a note) where the tool is
  absent, so builds elsewhere and on the Command Line Tools only are
  unchanged.
- Run-time compile time is unchanged (the same MSL goes to the same
  compiler); a later step may load a prebuilt `.metallib` instead.
- Kernels that today differ only by an Xo-computed constant become
  template instantiations; the kernel count and names stay as they are,
  so profiles (XO_METAL_PROF) read the same.

## Alternatives

- **Keep strings, add a lint.** Cheapest, but keeps the three place
  declaration and the run-time line numbers.
- **Generate the Xo registry from the .metal files** (a generated
  `Kernels` struct with one field per kernel). Static field access
  instead of name lookups at load, but adds a generate step and a file
  agents must not edit; the name test gives the same safety.
- **Function constants instead of macros** for mode flags. They select
  at pipeline creation without a second library build, but every
  variant must still compile in one library, and today's flags change
  types (the cache element), which function constants cannot.
- **Check in `xo test` only (no compiler change).** Works without the
  toolchain and without touching compiler/, but the owner asked for
  the check during the build; kept as the fallback in step 4.
- **Precompile to .metallib at build time.** Faster load, but needs the
  toolchain on every machine that builds, and the shim would need a
  second load path; left for later.

## Stage 2 (2026-11-23, task #819; owner decision #353)

The build-time check is `xo-lang/llm:engine/metal/kcheck.sh PROGRAM`. The built program's `ksrc DIR` writes the sources kcheck compiles (llama and gemma, exact and fast; 26B with the float cache and the 2 byte cache; since 2026-11-27, task #1030, Inkling's ink.metal: 7 sources) as .metal files. The script compiles each one with the Metal Toolchain's `metal -std=metal4.0`. It finds metal through xcrun, and falls back to Xcode's developer directory when the Command Line Tools are active (gotchas/metal-toolchain-needs-xcode-developer-dir.md). Errors carry the .metal file's line. s322 (2026-11-23): all 6 compile, and a planted unknown type in llama.metal fails as `llama.metal:344:32` with exit 1.
