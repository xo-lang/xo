# std's store defined `free` in a glibc link: `use c` blocks never freed

Observed and fixed 2026-12-06 (task #1613; introduced by task #1572,
cc723bc9ef).

Symptom: cmd/xo TestUseCAllocator failed in full parallel runs of the
package on linux/arm64 hosts, "3 42 none false": its program's 200
dropped 1 MB blocks were all still allocated (mallinfo2 grew
210,534,400 bytes). Alone it passed. It failed every time once the
cache held std's separate variant (after `xo dev stdcache`, or after a
slow test such as TestNoGCNotesServer gave the background variant build
time to finish), and never when the build compiled the whole program.

Cause: since task #1572 a linux `use c` program links through Xo's ELF
linker, against std's store and dynamically against glibc. The store is
built for a link with no C library, where std/native/llrt cabi_libc.xo's
functions are the C library under their C names and are defined weak.
The linker took std's weak `free` over glibc's, so the binding's C
freed glibc's calloc blocks into std's allocator (libcmem), which kept
them; malloc and calloc, which the store does not define, were glibc's.
Any C of a binding (std/native/sqlite included) paired glibc's malloc
with std's free. Darwin links `use c` with cc and was not affected; xo
itself has no `use c`.

Fix: in a dynamic link against glibc with a `use c` binding's C
(compiler/macho elflink.xo unshadow_libc, from collect_imports), std's
weak definitions of cabi_libc's C names (LIBC_SHADOWED: free, memcpy,
read, __errno_location, pthread_create, ...) are dropped and the names
imported from glibc; stdin, stdout and stderr, which std defines strong
and its exported no-libc start (nl_start) takes the address of, stay
std's for std's objects while the binding's C objects bind glibc's
(def_of, c_imports). Two first
tries did nothing: one keyed on the store link path (a `use c` link
takes Xo's linker with std's objects as inputs, from_store false), one
on glibc_versions, which lists only names whose version is not the base
one, so free was not in it. Dropping std's stdio data or environ
failed the link: nl_start takes their addresses, and glibc's would need
a copy relocation the linker does not make. environ stays std's. Tests: TestUseCAllocatorStdVariant (the variant built first; the
program frees its blocks and the binary defines no free, malloc, calloc
or realloc), TestLibcShadowedNames (the list equals cabi_libc.xo's
functions), the arm64 use_c_* and native_sqlite* goldens with the
variant built (use_c_stdio: "glibc detected an invalid stdio handle"
from std's zero stdout).

Avoid: a link that mixes a no-libc store with a C library must take
every C library name from one side; check `nm BINARY | grep ' free$'`
when a C library joins a store link.

Related: the misleading part was the flake's trigger. The failure looked
like load; it was a cache state (std's variant present or not), found by
running the test beside each neighbor (TestNoGCNotesServer) and then
diffing the two builds' --phase-times cache lines.
