# A tarball made on macOS carries `._*.xo` files that xo parses on Linux

Status: Observed 2026-12-06 (task #1612)

## Symptom

A tree packed on the Mac with `tar czf` and unpacked on a Linux offload host
failed `xo check` in every module with `._client.xo:1:1: error XO0150:
invalid character '\x00'` (then `\x05`, `\x16`): 626 of 626 modules.

## Cause

macOS bsdtar stores each file's extended attributes and resource fork as an
AppleDouble entry named `._NAME` beside it. On macOS these entries fold back
into the file; GNU tar on Linux writes them out as plain files, so
`._client.xo` sits next to `client.xo` and xo, which reads every `.xo` file
in a package directory, parses its binary header.

## Fix

Pack with `COPYFILE_DISABLE=1 tar czf OUT --no-mac-metadata --exclude '._*' ...`
and check with `tar tzf OUT | grep -c '/\._'` (0). A `git archive` or
`git bundle` carries no such entries. On the host, `find DIR -name '._*'
-delete` repairs an unpacked tree.
