# 0766: Checked GPU kernels (Metal sources in .metal files, checked at build)

Status: Proposed (xo-ai, 2026-11-23, task #819: the owner's agent
survey item 3; design for review, nothing built)

## Context

examples/llm/metal holds its Metal kernels as MSL inside Xo string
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

## Decision (proposed)

1. **Kernels live in .metal files.** `examples/llm/metal/kernels/`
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
