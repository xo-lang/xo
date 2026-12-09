# A fixed time bound in a std test fails under --race

Status: Observed 2026-11-20 (task #456).

**Symptom.** `std/native/http_test.xo`'s "a chunked body of many small
chunks in one buffer" test (`expect(took < 150ms)`, 24 ms on the Mac
Studio) failed under `stdproven race http` on host 3. The code was not
slower: ThreadSanitizer slowed the per chunk loop about 7 times.

**Cause.** A wall clock bound fits one build. `--race` (and `--check`,
a loaded host) slows the work, and it slows some work much more than
other work. A Content-Length read of the same bytes as a baseline did
not help: under `--race` it went from 2.6 to 3.6 ms while the chunked
read went from 24 to 131 ms, because the per chunk loop is what TSan
instruments.

**Fix.** Bound the time against a baseline measured in the same run
that does the same work per unit and leaves out only the cost under
test. Here that is the same chunked body behind a 1 byte header (a small
buffer, no per chunk copy): `took < small * 3 + 20ms`. Mac Studio:
18.5 against 15.3 ms, `--race` 136 against 134 ms, the copying client
505 against 22 ms (fails). An allocation ceiling
(`task.with_budget(alloc:)`) did not catch the copying client: the
test passed with the fix reversed.

**Again, std/cookiejar (task #1144, 2026-12-02).** "cookies() orders a
host's cookies in n log n time" bounded 25 lookups at 4,000 cookies by
100 ms; racelong run 2 on host 3 (`--race --backend=llvm`) and the Mac
Studio under `--race` (283 ms) failed it. Its 40,000 over 4,000 ratio
(at most 15) also measured 18 to 20 on the Mac Studio at load 26. The
fix times equal work: 25 lookups at n against 250 at n / 10 (n log n:
1.3 to 1.4 times; an n^2 pass: about 10), at most 4 times, and measures
the pair in turn, five rounds, the least of each (measured one after the
other, the module's other tests beside them pushed one past the bound).
Mac Studio: 1.1 to 2.2 and 1.3 to 1.5 times; `--race` 1.5 and 1.1; a
planted n^2 pass fails it.

**Again, std/png (task #1226, 2026-12-03).** "a stream of empty deflate
blocks past the image is walked in linear time" bounded one decode by
100 ms; racelong run 8 on host 3 (`--race --backend=llvm`) failed it.
The bug it guards is a constant cost per deflate block (the fixed
Huffman codes rebuilt per block), not a worse growth rate, so a two-size
ratio would not catch it. The baseline is the same stream whose image
ends exactly, which inflates the same blocks but skips the walk under
test: `walk < base * 3 + 20ms`, five rounds in turn, the least of each.
Mac Studio: 10.7 against 6.8 ms, `--race` 184 against 110 ms; the
rebuild planted back 234 against 6.6 ms, `--race` 3.7 s against 109 ms.

**Again, two LLVM goldens (task #1822, 2026-12-08).** GitHub's loaded
4-core arm64 runner (public full run 48169871027) failed
`http_h2_empty_continuation` (50000 empty CONTINUATION frames within 1 s)
and `task_budget_thread_cpu` (a 250 ms cpu budget). Raising the numbers
(f131dbed71) only moved them. The goldens now measure in the run:
the HTTP/2 one sends the same 50000 frames behind 16 KB and behind
800 KB, in turn three times, and wants the least of the second under 8
times the least of the first (at least 50 ms); the budget one times its
job alone first and budgets 4 times that (at least 100 ms), against the
about 17 times wall charging would take. Mac Studio: both pass 6 of 6
and 5 of 5; with the CONTINUATION fix reverted 17 ms against 2.3 s
(fails 6 of 6); with the budget charged on the monotonic clock and no
carry across yields (pre ADR 0805) "exceeded cpu" 5 of 5.
