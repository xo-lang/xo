# A link that edits the globals poisons the half it keeps

Status: Observed (2026-12-06, task #1613 follow-up)

Symptom: after std's test variant was built, `xo test` of a linux `use c`
program failed (host 2, after the cache was primed) with `xo: link: prog-linux.98.o: exit is
not defined`. The first run passed, and so did `xo build`.

Cause: #1613's unshadow_libc removes std's weak `exit`, `free`, `memcpy`
and others from the ELF linker's globals, so that a glibc link imports
glibc's. capture_half then copied the globals as they stood when the half
was written. The half (`<backend cache>/stdhalf`) is std's, and every
later link reads it, so those names were now missing for every link.

Fix: unshadow_libc keeps what it removed in `ELinker.unshadowed`, and
capture_half adds those definitions back. Test:
cmd/xo TestUseCStdVariantMatrix builds and tests, with and without C,
three times: with no variant, with the variants built, and again from
the kept half.

Avoid it: any per-link change to the globals, sections or imports of
std's objects must be undone, or left out, in what capture_half stores.
Test a link change with a second run that starts from the kept half, not
only with the first link.
