# The OS file cache as a second tier for experts (task #985, 2026-11-26)

GLM-5.3-Flash (Maya-XS GGUF), pool 34000 MB (6,494 expert slots of 12,096), generation of 150 tokens, engine of
e10073da0d (binary gen7mg), the Mac Studio (96 GB). Every row through bench/qwen-lowbit/guard.sh in the
lead's reserved window of 14:00 (rows 14:09 to 14:12). Settings of every row: `XO_QWEN_XMB=34000
XO_G5_GDENSE=1 XO_G5_PICKS=<profile> XO_G5_STDREAD=0`, cached rows add `XO_G5_CACHED=1`.

What the switch does: the engine reads an expert that is not in the pool from the model file, past the OS file
cache (so the cache cannot push the GPU's weights out of memory). With `XO_G5_CACHED=1` the reads after the load
go through the file cache: an expert put out of the pool and wanted again is a copy from memory while the cache
still holds its pages, and the OS drops those pages by itself when memory is wanted.

| prompt | plain tok/s | cached tok/s | experts read a token | marks |
|---|---|---|---|---|
| essay | 15.5 | 19.1 (cache cold at its start) | 26.0 | both valid |
| p1 | 13.9 | 20.2, again 20.6 | 58.1 | plain void, first cached valid, second void |
| p2 | 14.6 | 22.3 | 34.2 | both valid |
| p3 | 13.4 | 20.0 | 49.2 | cached void |
| p4 | 15.4 | 22.5 | 28.4 | both valid |
| p5 | 14.0 | 21.5 | 38.9 | cached void |

The tokens of a prompt are the same in both columns (OUT md5: essay f1939f59, p1 a07c3d09, p2 ddbeda22,
p3 9820723d, p4 7f60b4b0, p5 bda2b527). "void" is the guard's mark: other processes used more than 200% of a
CPU during the row (a system indexer ran at about 100% through the window); a void row's number is shown, not
claimed. On the two prompts where both rows are valid (p2, p4) cached is 46% to 53% faster than plain.

The plain rows of p1 to p5 are the same window's rows with the standard library's reads (the binary's default),
which the switch did not reach at the time (task #1009, fixed in a11e197ac5): they ran as plain rows. The essay's
plain row used the same read path as its cached row (15.5; the standard library's path gave 14.9 on it).

Memory over the cached rows: file-backed pages rose from 6.4 GB to 37.6 GB during the first cached run and
levelled at 44 GB; free memory levelled at 44 GB (lowest during a run 39 GB; the guard's stop line is 17 GB); no
swap growth; the process's peak resident size stayed 39.0 GiB of a 40.1 GiB footprint, i.e. the GPU's weights
stayed in memory. No guard line was crossed in the seven cached runs.

Limits of this result: one pool size, 150-token generations, one afternoon; a cache that is warm from the runs
before (only the essay's cached row started cold). Not yet shown: a long session, the behaviour when another
job takes memory, pool 52000 (where little memory is left for a cache), and DeepSeek. An earlier set of cached
rows the same day (12:37, 40 tokens a row by a script fault) is superseded by this file.
