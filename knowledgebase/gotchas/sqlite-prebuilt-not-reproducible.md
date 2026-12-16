# std/sqlite's prebuilt darwin and windows objects were not reproducible

Status: Observed (2026-12-16), fixed (task #2320)

Symptom: two runs of `scripts/sqlite-prebuilt.sh` on the same tree gave
different darwin-arm64, darwin-amd64, windows-amd64 and windows-arm64
objects (same size, different sha256); the linux objects matched. Found
while checking that the parallel script gives the serial script's bytes:
main's serial script did not give its own bytes twice.

Cause: two things.
- The compile reads `unit.c` from the script's work directory, a fresh
  `mktemp -d` (on macOS under /var/folders/.../T, which TMPDIR does not
  move without `-t`). `-ffile-prefix-map` mapped only the checkout, so
  the object named `/var/folders/.../T/tmp.XXXXXXXX/unit.c`: in DWARF on
  darwin, in the COFF object on windows. Every release shipped that path.
  Linux objects compile in Docker, where the work directory is always
  /work, so they matched.
- A windows object's COFF header held its build time (byte 4): clang for
  an msvc target writes one unless `-mno-incremental-linker-compatible`.

Fix: `-ffile-prefix-map=$work=.` on every non-Docker recipe and
`-mno-incremental-linker-compatible` on the windows ones; the object now
names `./unit.c`. `internal/repotest` `TestSqlitePrebuiltReproducible`
builds the host's object (and the windows ones where XO_CLANG and
XO_WINSYSROOT are set) twice and compares them.
