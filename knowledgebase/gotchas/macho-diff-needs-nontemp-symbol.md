# A Mach-O label difference across sections needs a non-temporary symbol

Status: Observed (2026-12-07, decision 0796 part 2, task #1662)

## Symptom

A fault position record (`.long Lxo_loc0 - Lrec` in __text, the file
name's offset) assembled with Xo's own assembler, but `--as=cc` (and any
darwin build that cc assembles, such as one with a `use c` source)
failed in clang:
`error: unsupported relocation of local symbol 'Lxo_..._loc0'. Must have
non-local symbol earlier in section.`

## Cause

Mach-O writes a difference of two addresses in different sections as an
ARM64_RELOC_SUBTRACTOR and UNSIGNED pair, and each side must name a
symbol or the atom that holds it. An `L` label is assembler-temporary
and is not in the symbol table, so clang looks for a non-temporary
symbol earlier in the same section to be the atom. The file names were
in `__TEXT,__cstring`, a literal section with no symbols at all.
(Xo's assembler names a literal's own label instead, so it never hit
this, and ELF writes R_AARCH64_PREL32 against the section.)

## Fix

On darwin the position texts go in `__TEXT,__const` behind a local
`lxo_NSlocs` anchor (compiler/arm64 gen.xo). Test both assemblers when a
change writes a new relocation: `xo build --as=cc` and `--ld=cc` beside
the default (TestFaultPosRecord covers the default; the as and ld
variants were run by hand on darwin and linux/arm64).
