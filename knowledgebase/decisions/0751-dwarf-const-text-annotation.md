# 0751: A string literal local's text as a DWARF annotation

Status: Accepted (owner, 2026-11-22, xw decision #316, option A; tasks #754 and #548). Built 2026-11-22.

## Context

A local bound to a string literal (`let k = "const text"`) is a Str whose
object word is the literal's address in the data section. On the default
(separately compiled) darwin build, neither backend gives that word a
location:

- arm64 describes a data address only when `dw_data_addrs` is on
  (compiler/xo/main.xo), and it is off on darwin separately compiled
  builds and std objects, since dsymutil relocates a loclist address as a
  function offset (gotchas/dsymutil-loclist-address-function-offset.md).
- LLVM never writes a dbg.value of a global's address (compiler/llvm
  debug.xo dbg_part): dropped on Linux, misrelocated by dsymutil on macOS.

So `xo debug` printed `<optimized out>` (arm64) or `Str{obj: <optimized
out>, len: 10}` (LLVM), and the fault report (`XO_TRACEBACK=locals`)
printed `k = <unavailable>`, where a whole-program build showed the text.

## Decision

A variable every binding of which, in its function, is one Str or Bytes
literal (arm64: the dwvars `!varies` rule at a Const bind; LLVM: every
dbg bind of the variable a Const with the same bytes) gets a child DIE:

- DW_TAG_LLVM_annotation (0x6000), with DW_AT_name `"xo_const_text"` and
  DW_AT_const_value holding the literal's bytes, both DW_FORM_string.
- arm64 writes it itself (compiler/arm64 debug.xo, abbrevs 20 to 22).
  LLVM emits it from the DILocalVariable's `annotations:` list
  (`!{!"xo_const_text", !"text"}`, the btf_decl_tag form), which LLVM
  puts on the abstract variable when the function has inlined or
  out-of-line copies; readers take it through DW_AT_abstract_origin.
- A literal with a NUL byte (DW_FORM_string ends at one) or longer than
  4096 bytes (CONST_TEXT_MAX) gets none and keeps the old behavior.

Xo's readers use it when the variable's location gives no value:
compiler/debug (`xo debug` print and locals, DAP) shows the quoted text;
std/native/llrt dwline.xo (the fault report) shows it where it printed
`<unavailable>`, and keeps a location-less variable DIE with children
only when an annotation follows.

## Consequences

- Both backends show a literal local's text on every target, with no data
  address in the DWARF, so dsymutil and lldb are untouched (lldb ignores
  the unknown tag; `dwarfdump` prints it).
- The DWARF grows by the literals' text (at most 4 KiB each). The arm64
  function cache key moved to v14.
- A variable later rebound to a non-literal value keeps no annotation and
  shows what its location gives, as before.

## Alternatives

- Materialize the object pointer in a stack slot under `-g`: a store per
  bind, so the debug build's code differs from the release build's.
- A vendor attribute (DW_AT_lo_user range) on arm64 only: LLVM's metadata
  cannot carry it, so the LLVM backend would stay broken.
- Describe the data address and fix dsymutil's relocation: dsymutil is
  outside Xo, and LLVM drops the dbg.value on Linux anyway.
