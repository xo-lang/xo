# mv onto a link to a directory moves into it

Observed 2026-12-18, fixed (task #2490).

## Symptom

lspxo.sh's run at 23:41 printed `lsp/current -> 859012290` and wrote
859012290 to its state, but `~/xo-lead/lsp/current` still named
bfe0340bb, and `bfe0340bb/current.new` held a link to 859012290. Every
new xo-lsp server ran the older build, and the next hourly runs saw an
unmoved main and built nothing.

## Cause

The switch was `ln -sfn REV current.new && mv -f current.new current`.
When the target of `mv` is a symbolic link to a directory, mv follows it
and moves the source into that directory, on macOS and GNU alike. The
rename of one link over another needs mv to treat the target as a file.

## Fix

`mv -fh` (BSD and macOS) or `mv -fT` (GNU) renames over the link itself;
lspxo.sh picks by `uname -s`, then checks `readlink current` names the
new install. Its unmoved check also requires `current` to name the
state's install, so a stale link is rebuilt. `lspxo_test.sh` fails 7 of
its checks against the old script.
