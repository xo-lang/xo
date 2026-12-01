# lld-link /debug:symtab drops the objects' DWARF

Status: Observed (2026-11-30, task #1056)

Symptom: `xo debug` on an LLVM build for windows/amd64 stops at once with
"no .debug_info (build it with its debug information ...)", while the
native amd64 build of the same program debugs. cmd/xo
TestDebugConstStr/llvm failed on the Windows box.

Cause: the LLVM backend's Windows link (compiler/xo/link.xo
sys_link_args) passed `-Wl,/debug:symtab`. lld-link then keeps a COFF
symbol table but leaves out every `.debug_` section the objects carry,
although LLVM wrote DWARF 5 into them. Xo's own PE linker (pelink) keeps
them unless `-s`, so only the LLVM path lost them. It went unseen because
cmd/xo's tests did not build on Windows from 2026-11-24 (the win-debug job
ran no test) and the llvm subtest was new (bec3ee1fde, 2026-11-22).

Fix: link with `-Wl,/debug:dwarf` (symbol table and DWARF, no PDB) unless
the flags hold `-s`, and add `-Wl,/opt:ref`, since any /debug turns
lld-link's default reference GC off. compiler/xo/link_test.xo checks the
arguments.

A second cause kept the failure after the fix: a native link's binary
cache key (compiler/xo/cache.xo native_bin_key) held the flags but not
what sys_link_args adds, so the Windows box served the program cached
before the change, still without DWARF. A fresh program built with the
fix had every `.debug_` section and debugged. The key now covers those
arguments (native_link_words); a change to a link default no longer needs
a cache wipe. link_test.xo checks that too.
