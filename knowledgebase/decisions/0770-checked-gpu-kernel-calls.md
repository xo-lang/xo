# 0770: Checked kernel calls (a foreign kernel's signature checked at each call)

Status: Accepted (owner, 2026-11-26, xw ask #421, decision #427: accepted as built), stage 1 built (Xo Lang 1, 2026-11-26, task #976; see "Stage 1 as built"). The owner chose
the direction on 2026-11-26 (xw ask #413, decision #416: the compiler
checks each call, in two stages, as a general checked foreign kernel
signature with Metal's MSL as its first parser). How a call names its
kernel (Decision 2 and 3 below) is this file's proposal and is not yet
confirmed by the owner or by xo-ai, the first user. Extends decision
0766. Built so far: the MSL signature reader, as an example module
(xo-lang/llm:engine/metal/ksig.xo, 7 tests), which stage 1 moves into the
compiler.

Moved 2026-11-30: the AI code this decision names lives in the private repository xo-lang/llm (task #1055, xw decision #516); its paths are written xo-lang/llm:PATH. The decision stays in xo.

## Context

Decision 0766 put the Metal kernels in .metal files and checks that
each name the host asks for exists. A call is still unchecked:
`run(k, bufs, rows, ps)` (xo-lang/llm:engine/metal llama.xo, through
`mg.xg_add`) binds `bufs` to the kernel's `[[buffer(0)]]`,
`[[buffer(1)]]`, ... by position and `ps` to `[[buffer(30)]]`. A kernel
that gains a buffer or a parameter word and a call that was not updated
build and load, and the kernel reads past what was bound. xo-ai's
mistakes of this kind so far (2026-11-26): a kernel that gained a halt
buffer at slot 3, and new parameter words p[13] and p[14].

Facts (2026-11-26, origin/main):

- 477 kernels in seven .metal files; about 330 call sites in llama.xo,
  gemma.xo, moe.xo and main.xo, more in glm5.xo, qwen.xo and qwen35.xo.
- A kernel's signature is its MSL parameter list: `device [const] T
  *name [[buffer(N)]]` and `constant uint *p [[buffer(30)]]`. The words
  of `p` a kernel reads are the constant indexes in its body; 44 of the
  477 index `p` by a variable or hand it to a helper, so their count
  cannot be read (the census in notes p976-977-xo-ai-answers.md).
- Kernels are made once at load, `k_qlin: mk_kernel(src, "g5qlin")?` in
  a struct literal, and kept as `Int` handles in struct fields, or in a
  `List` indexed by constants. Calls are mostly `run(m.k_qlin, [w.w,
  w.s, w.b, x, out, m.miss], rows, [u(k), u(w.bits)])`: a field, a list
  literal, a list literal.
- The harder shapes (xo-ai): wrapper methods that take the buffers as a
  parameter and pick one of two kernels with the same signature by a
  run-time flag; buffer lists built by concatenation (`m.pool22 +
  [m.tab, ...]`).
- Xo's attributes are documentation tags the checker reads (`@move_only`,
  `@internal`; spec/core.md 3.x), so a marker needs no new syntax.

## Decision

1. **A kernel signature is a compiler notion, not a Metal one.**
   compiler/check gets `KernelSig`: a name, its buffer slots in order
   (index, written or read, element type) and its parameter word count
   (or unknown). A *signature reader* turns an embedded source file
   into signatures; the first reads MSL (`.metal`), and another backend
   adds a reader, not a second checker. The reader is chosen by the
   embedded file's extension.
2. **Three documentation tags say where kernels are made and called.**
   - `@kernel_new` on a function whose last `Str` parameter is the
     kernel's name: `mk_kernel(src, name)`.
   - `@kernel_source CONST[, CONST...]` on a struct: the embedded
     files its kernel fields come from (`K_GLM5`). The checker does not
     follow the source expression (`kernel_src(fast)` builds it at run
     time); the struct names its files.
   - `@kernel_call` on a function, naming which parameters are the
     kernel, the buffers and the parameter words: `run`, `run_plain`,
     and a wrapper such as `fn (m: G5) qlin(...)`.
3. **What the checker follows.** In a struct literal of a
   `@kernel_source` struct, a field initialized by a `@kernel_new` call
   with a literal name is a *kernel field* holding that kernel; a field
   initialized by a list literal of such calls is a *kernel list*, each
   element known by its constant index. At a call of a `@kernel_call`
   function:
   - the kernel argument must be a kernel field (`m.k_qlin`), a kernel
     list element at a constant index (`m.ks[DK_RANK]`), or, inside a
     `@kernel_call` wrapper, the wrapper's own kernel parameter (checked
     at the wrapper's call sites instead). An `if` between two kernel
     fields checks the call against both. Anything else is the error
     "the kernel of this call is not known": a call the checker cannot
     see is not let through silently;
   - the buffer argument's length is counted when it is a list literal,
     or a `+` of list literals. A piece of unknown length (a field such
     as `m.pool22`) makes the count a lower bound: the call is an error
     only when the known pieces already exceed the kernel's slots.
     Stage 2's typed buffers give such a field its length;
   - the parameter argument's length is counted the same way against
     the kernel's parameter word count, when that is known.
4. **Stage 1 checks** the number of buffers and the number of parameter
   words, each a new error at the call naming the kernel, its file and
   line, and both counts. A kernel whose word count is unknown declares
   it in its source (`// xo:params N` on the line before it) or is not
   checked on that point. "Const versus written" (decision #416's
   stage 1 list) needs the Xo side to say which of its buffers may be
   written; with `Int` handles there is nothing to compare, so it moves
   to stage 2 with the typed buffers (said to the lead, 2026-11-26).
5. **Stage 2** (after stage 1 lands): typed buffer handles
   (`Buf[Float32]`, read only or writable) for the `Int` handles, and
   the checker compares element types and written slots. Two buffers of
   the same type swapped are still not caught (only names would).
6. **Diagnostics.** New codes, claimed with code-claim.sh when stage 1
   is built: a buffer count mismatch, a parameter word count mismatch,
   a kernel name no listed source declares, and a call whose kernel is
   not known. Each has an error pattern test. The reader reports an
   unreadable signature at the .metal file's line.
7. **Cost.** Nothing at run time: the handles, `mk_kernel` and `run`
   stay as they are. The reader runs once per embedded file a
   `@kernel_source` names, on the text `embed` already holds.

## Shapes from the first user (xo-ai, 2026-11-26) and what covers them

xo-ai read the proposal against its tree (branch xo-ai-ds41; notes
p976-977-xo-ai-answers.md). The tags fit; these shapes refine Decision
2 and 3:

- **A kernel in a local** (`let kf = mk_kernel(src, "g5f2bf")?`, or the
  `Ok(k)` of a `match` on it, then `run_plain(kf, ...)`): a local bound
  once to a `@kernel_new` call with a literal name is a kernel, as a
  field is. The source files are those of the enclosing function's
  `@kernel_source` tag, or of its receiver's struct.
- **Several sources joined** (`gemma_src(...) + metal_src(K_QWEN, ...) +
  ...`): `@kernel_source` takes a list, and a name is looked up in all
  of them; the same name declared in two with different signatures is
  an error at the tag. A signature must not depend on a define: the
  reader sees the file's text, so a parameter list inside `#if` is
  reported as unreadable.
- **Wrappers** (`mm(k, a, w, c, n, rows, width, at)`, `G5.collapse`):
  no tag. When a function passes its own parameter as the kernel of a
  kernel call, the checker records what that call asks of it (the
  buffer count and word count of the lists the wrapper builds) as the
  parameter's *requirement*, and each call of the wrapper is checked
  with the kernel it passes. The same for a wrapper that passes its
  own list parameter through as the buffers. Only the primitives
  (`run`, `run_plain`) carry `@kernel_call`.
- **A kernel list built in a loop over names**: not followed. It is
  written as a list literal of `@kernel_new` calls (xo-ai agreed).
- **A kernel named at run time** (a timing loop over names from the
  environment): the enclosing function is documented
  `@kernel_unchecked`, which turns "the kernel of this call is not
  known" off inside it and nothing else.
- A lower bound for a list with a piece of unknown length is accepted
  for stage 1 (xo-ai: `m.pool22` is always 22 long).

## Stage 1 as built (2026-11-26, task #976)

compiler/check kernelsig.xo (the reader) and kernelcheck.xo (the check),
hooked where an embedded `Str` is read (embed.xo), where a struct
literal is checked (expr.xo) and after a call's arguments have their
types (call.xo). Codes XO1522 to XO1525. What differs from the Decision
above, each from running the check over xo-lang/llm:engine/metal (about 580
call lines, nine .metal files, on a scratch copy with the tags added):

- **Buffers are counted against the highest slot plus one**, not the
  number of buffers a kernel declares: moe.metal's `xvapply` declares
  slots 0, 1, 2, 3 and 5, and its call rightly passes six.
- **Only too few parameter words is an error.** Twenty calls pass a
  word the kernel does not read (a kernel with no parameter buffer
  given one word; four read and five passed). That is harmless, and the
  mistake the task is for is the other way (a kernel reading past what
  was bound).
- **A macro that defines kernels is read** (`#define QW_MMT(NAME, ...)`
  then `QW_MMT(qwmmt1, ...)`: 19 kernels of qwen.metal).
- **Followed in stage 1:** a kernel field, a kernel list's element at a
  constant index, an `if` between two of them. **Let through without a
  check:** a local or a parameter as the kernel, a local list, a list
  indexed by a local (wrappers, kernels held in locals, the tests'
  local lists). The parameter requirement inference for wrappers and
  the following of locals are not built; a call through them is not
  checked yet.
- **The same name in two sources** is looked up in the order the tag
  lists them (the first wins); the error at the tag is not built. With
  one tag for every file the lookup found gemma.metal's `amax` for
  llama.xo's, which reads four words where llama's reads two: a
  struct's tag lists its own file first.
- **Not built:** `// xo:params N`; a parameter list inside `#if` is not
  detected.

Result on the example with each struct tagged with the files its source
is joined from: no finding. A planted mistake (one buffer and the
parameter word removed from `G5.bflin`'s call) gives XO1523 and XO1524
at the call, naming `kernels/glm5.metal` and its slots. The tags are
not in this change: xo-ai owns xo-lang/llm:engine/metal and adds them (the
patch is notes p976-tags.patch).

## Stage 1, second change (2026-11-26, task #976)

- **Locals.** A local bound once by `let` to a kernel field, a kernel
  list element, an `if` between two, or a `@kernel_new` call with a
  literal name is followed (the checker keeps every local's value
  expression). A kernel made by name outside a struct literal is looked
  up in the one source of the module that declares the name; a name two
  sources declare is not followed there. A `var` is not followed.
- **Wrappers.** When a `@kernel_call` call's kernel is the calling
  function's own parameter, the checker records what that inner call
  passes (the counts of its literal lists, or which of the wrapper's
  parameters it hands on). Every call that passes a known kernel to a
  function is remembered, and once all bodies are read each is checked
  against the wrapper's record, with XO1523 and XO1524 at the wrapper's
  call. One level: a wrapper of a wrapper is not followed. The first
  inner call in a wrapper is the one recorded.
- **`// xo:params N`** above a kernel declares its parameter word
  count, for a kernel that indexes its parameter buffer by a computed
  value (xo-ai's g5xmlpq reads a class table at `p[16 + cl * 4]`).
- Run over xo-lang/llm:engine/metal (scratch tags as before): no finding.
  Seen there and still outside the check: 93 calls go to the C entry
  `mg.xg_add` directly instead of through `run` (gemma.xo 29, llama.xo
  4, moe.xo 40, qwen.xo 13, qwen35.xo 7), and a `use c` function cannot
  carry `@kernel_call`. They are checked once they go through a tagged
  function.

## Stage 2 as built: element types (2026-11-26, task #976)

The Decision's stage 2 was typed buffer handles (`Buf[Float32]` for the
`Int` handles). xo-ai's buffer lists mix element types (`[w.w, w.s,
w.b, x, out, m.miss]` is uint, ushort, ushort, float, float, uint), so
they could not stay one `List` of a typed handle, and typed arguments
would rewrite several hundred call sites and every wrapper. Asked,
xo-ai chose tags (2026-11-26, notes p976-977-xo-ai-answers.md): the
handles stay `Int`, and a struct field says what its buffer holds.

- `/// @kernel_buf: TYPE` on a struct field (a handle, or a list of
  handles), TYPE in the kernel source's names, or `any`. `any` is for
  the buffers xo-ai binds as different types by turns: the expert
  pools, weights that hold bfloat16 words in one mode and raw blocks in
  another, alias handles, and a buffer some kernels read and others
  write.
- At a `@kernel_call` call the checker takes the buffer list's elements
  whose positions are known, follows each to its field (or a `let`
  local bound to one, or an element of a list field) and compares the
  tag with the slot's element type: XO1526 when both are scalar types
  and differ. Untagged fields are not compared, so a program is tagged
  a field at a time.
- The mistake this is for (xo-ai): a tensor stored as Q8_0 blocks went
  to kernels reading bfloat16 words and gave NaN.
- Not built: written against const slots (xo-ai has had no such bug; a
  tag word for it is the form when wanted); the types of a list a
  wrapper hands on (counted at the wrapper's call, not typed); a slot
  whose type is a template parameter or comes from a macro in the
  parameter list.
- Test: test/errorcheck/kernel_call (a matching call, an untagged
  field, `any`, a value that is no field, a local, a list field's
  element, and two mismatches).

## Parameter macros (2026-11-26, task #976)

Twenty-one of the example's kernels take their first 22 buffers from a
macro in the parameter list (`QW_POOL(0)`, whose text is `device const
uint *c0 [[buffer(n0)]], device const uint *c1 [[buffer(n0 + 1)]], ...`;
qwen.metal 14, glm5.metal 4, ds41.metal 2, qwen35.metal 1). The reader
saw only the slots written out after it, which was right for the count
while a kernel's highest slot was written out, and left the macro's
slots untyped. It now expands a one parameter function-like macro whose
text declares buffer parameters where a parameter list uses it, and
reads a slot index that is a sum of numbers (kernelsig.xo
msl_param_macros, msl_expand, msl_index). Test: kernelsig_test.xo, a
macro used first and used last in a list.

## One name, two signatures (2026-11-26, task #976)

The Decision said the same name in two of a struct's sources with
different signatures is an error at the tag; stage 1 looked the name up
in the order listed and used the first. That is now XO1527, at the
place the kernel is made by name (the two files, and that the first
listed would be the one checked against). It is the `amax` case of the
first run over the example: llama.metal's reads two parameter words and
gemma.metal's four. The same signature in both files is not an error.
Test: test/errorcheck/kernel_call_twice.

## Read-only buffers (2026-11-26, task #976)

xo-ai's second follow-up: weights and tables are never written, and a
kernel writing one would be a real bug that no count or element type
shows. A field's tag takes `const` before its type, `/// @kernel_buf:
const half` (`const` alone is `const any`): at a `@kernel_call` call,
such an element at a slot the source declares without `const` (`device
T *`, KernelBuf.written) is XO1528, at the element. The element type is
compared as before. Not told apart: a non-const slot the kernel only
reads; its source should say `const`.

The direct calls of the bound C function (xo-ai's 93 `mg.xg_add`
calls) needed nothing new: a tagged Xo function over the C call is
checked as any `@kernel_call` function, and each call site passes its
list literals to it. A tag on the `use c` line was not built (a parser
and AST cache format change for the same check).

## A kernel list at a computed index (2026-11-26, task #976)

xo-ai's 93 direct calls, moved to a tagged function (4bd523272e), left
two XO1525: `g.ks.wq[wide - 1]` and `m.ks.mmt[m.tile - 1]`, a kernel
list's element at a computed index. An `if` between kernels is checked
against both arms; a list is checked the same way when it can be: the
struct literal sets the field to a list literal whose every element is
made by name, and all those kernels have one signature (slots, element
types, written or not, parameter words). Then any element stands for the
call's kernel and the call is checked once, against the first. A list of
kernels with different signatures is left as it was (the index decides,
and the checker does not know it): XO1525, or let through when the index
is a parameter or a local.

## Tags through a function (2026-11-26, task #986)

Stage 2 compared a tag only where the tagged field stood in the buffer
list of the `@kernel_call` call itself. Most of xo-ai's calls sit one
function away: `fn rms(m, x, w, out) { kadd(m.k_rms, [x, w, out, m.miss],
...) }`, where the list's elements are the function's parameters, and
the fields are named at the calls of `rms`. Now:

- a function whose `@kernel_call` call of a known kernel puts its own
  parameters in the buffer list (or hands a list parameter on as the
  list) has those parameters bound at the kernel's slots
  (Checker.kernel_slots), and each call of the function has its tagged
  arguments, or the tagged elements of the list literal it passes,
  compared at those slots;
- a wrapper (its kernel is its parameter) does the same for the kernels
  each call passes it: the elements of a list it hands on, and its own
  parameters in the list it builds.

XO1526 and XO1528 are reported at the argument, where the function is
called, with a note naming the function. One function deep: a parameter
passed on to a second function is not followed. The calls are compared
once every body has been read (kernel_finish), as wrappers' counts are.

## Parameter words by kind (2026-11-26, task #988)

A kernel's parameters are 32 bit words in one `constant uint *p`, and a
call's list is a `List[UInt32]`: the count was checked, not what each
word is. The mistake left: an integer where the kernel reads a float's
bits (`u(eps)` for `as_type<float>(p[1])`), or the reverse, which runs
and computes with a denormal or a huge count.

- The reader records how the body reads each word (KernelSig.kinds,
  kernelsig.xo msl_kinds): `f` when every read of `p[i]` is
  `as_type<float>(p[i])`, `u` when none is, `?` for both or neither;
  nothing when the buffer is indexed by other than a constant. The kinds
  are part of a signature's shape (XO1527, and a kernel list at a
  computed index).
- The host's word makers say their kind: `/// @kernel_word: uint` on
  xo-ai's `u`, `/// @kernel_word: float` on its `fbits`. No name is
  built in.
- At a `@kernel_call` call each element of the parameter list at a
  known position that is a call of a tagged function is compared with
  the word's kind: XO1529 at the element. Untagged expressions, a word
  of kind `?`, and a tagged call of the literal 0 (the same word either
  way; xo-ai pads with `u(0)`) are not compared.

Not built: words through a wrapper's handed on list, and words kept in
a local list before the call.

## A call is judged by the program, not by the order of its bodies (2026-11-26, task #1017)

A kernel field's name comes from the struct literal that makes the kernel, and it was recorded when that
literal's body was checked; a `@kernel_call` call was judged when its own body was checked. So a call checked
before the literal's body was XO1525 for a kernel the program names plainly. That happened three ways:

- a call written above the literal in its file, in any check;
- a dependency module checked as the build reaches its bodies (decision 0517), when the calling body is
  reached first;
- a module the check cache skipped (`XO_CHK_CACHE=auto`), one body of which was built from source after all
  and checked alone. That build is dropped and the module checked in full, but the lone check's XO1525
  stopped it first: an engine build (xo-lang/llm:engine/metal) failed in one second with 37 of them on a tree that
  built before and after, when its front end cache entries were gone and its module entry was not.

Now a call whose kernel is a struct field (or a kernel list's element at a constant index) with no name yet
is not judged at once: it waits (`Checker.kernel_retry`) and `kernel_finish` judges it when every checked
body's literals have been read, with the same checks as a call judged at once (XO1523, XO1524, the element
types). What is still unknown then is XO1525, in a module all of whose bodies were checked. In a module
checked as the build goes (a dependency's, a skipped module's) a kernel that is still unknown is not
reported, there or in a body checked after `kernel_finish`: the literal may be in a body that was not
checked, and that module's own full check (`xo check` on it, its tests, a build where it is the root) says.
The cost is stated: in such a module a kernel call can go unchecked in a build. (Closed by task #1019, the next
section.)

Tests: test/errorcheck/kernel_call_order (calls above the literal: the same XO1523 and XO1524 as below it, and
XO1525 for a field no literal names); internal/arm64 TestModuleCheckAutoKernel (a dependency module in both
orders of reach, then its front end entries removed under the module check cache: the calls-first order
failed at the first build before this change).

## Unknown kernels are reported in every module (2026-11-26, task #1019)

Task #1017 left one case unreported: a kernel call in a module checked as the build goes (a dependency, a
module the check cache skipped) whose kernel had no name at `kernel_finish`. Two changes close it.

- A skipped module supplies its kernel names from its check cache entry (`ModEntry.kernels`, cache version
  v8): each name its struct literals gave, with the struct named by module path and name. They are put into
  the checker when the module is skipped, so a body of it checked alone, or another module's call on its
  struct, is judged in full (XO1523, XO1524, the element types), as in a full check.
- A call that still waits after `kernel_finish`, or is checked after it, is kept and judged when the build
  has checked every body it reaches (`Checker.kernel_late_finish`, called by the driver before the build's
  cache entries are stored: a build that fails it stores nothing, since the body with the call was checked
  clean at its turn and its front end entry would be replayed unchecked by the next build). A kernel no reached struct literal names is XO1525 there, in any module. A
  literal in a body the build never reaches does not count: no value of that struct with that kernel exists
  in the program.

`xo check` of a program does not build, so a dependency's bodies it does not check are not judged by it;
the dependency's own check and every build are.

Tests: internal/arm64 TestModuleCheckAutoKernelUnknown (a dependency's call on a field no literal names:
XO1525 once, with the cache off, cold and again); TestModuleCheckAutoKernel gains the module check cache off
with a warm front end cache. Both run in the gate's chkcache step now (neither kernel test ran in any step).

## Stages

1. compiler/check: `KernelSig`, the MSL reader (from ksig.xo, with its
   tests), the three tags, the following of fields and constant list
   indexes, the two count checks and their codes; xo-lang/llm:engine/metal
   tagged, every call site passing or fixed. spec/core.md gets the tags
   and the codes.
2. Typed buffers and the element type and written-slot checks.

## Consequences

- A kernel that gains a buffer or a parameter word fails `xo check` at
  every call that was not updated, before a model is loaded.
- The example's call sites must be in a form the checker follows. Most
  are; wrappers get a tag, and a few calls may need rewriting (xo-ai
  agreed to that, provided a call costs nothing more).
- The tags are a small contract between a library and the checker,
  like `@move_only`. A GPU module in std later (not part of this) would
  carry them on its own `kernel` and `run`.
- compiler/check reads a second kind of embedded file (after
  `embed.Dir`), and its result depends on the file's text, which
  `embed` already makes a build input.

## Alternatives

- **The kernel named by a constant string at every call**
  (`run(K_MOE, "router8", [...], rows, [...])`; decision #416's
  wording). Simplest to check, but each call would look the pipeline up
  by name or the example would keep a second table; xo-ai asked to keep
  the handles resolved once at load. The tags reach the same check with
  the calls as they are. If the owner prefers the literal form, the
  checker is the same and only Decision 3's first bullet changes.
- **Generated Xo wrappers, one function per kernel** (a generate step;
  0766 turned one down for the registry).
- **A test-time check** (kernels_test.xo reading the .xo text): no
  compile error, and it would parse Xo by string matching.
- **Metal only, in the example** (what Lang 1 and xo-ai first
  proposed): the owner chose the general form (decision #416).
- **Following the source expression to its embed** instead of
  `@kernel_source`: the source is built at run time from defines
  (`metal_src`), so the struct naming its files is simpler and exact.
