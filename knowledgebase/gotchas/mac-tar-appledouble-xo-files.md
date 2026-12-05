# macOS tar ships ._NAME.xo files that xo then compiles

Status: Observed 2026-12-05 (task #1476)

**Symptom**: a directory of `.xo` files tarred on the Mac and built on a
linux host fails with `._main.xo:1:152: error XO0150: invalid character
'\x00'`, and GNU tar prints "Ignoring unknown extended header keyword
'LIBARCHIVE.xattr.com.apple.provenance'".

**Cause**: macOS (bsdtar) stores each file's extended attributes as an
AppleDouble entry named `._NAME` beside it. GNU tar on linux extracts it
as a plain file, and `xo build DIR` takes every `*.xo` file in the
directory, the binary `._main.xo` with it.

**Fix**: tar on the Mac with `COPYFILE_DISABLE=1 tar --no-xattrs -czf
OUT DIR`, and check `tar -tzf OUT` lists no `._` names. A git bundle
(the offload scripts' way to ship a tree) has no such entries.
