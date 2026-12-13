# An llrt word read before its lock needs an acquire load

Status: Observed 2026-12-13 (task #2136)

Symptom: ThreadSanitizer reported a data race in `x.tlssrv.save` against
`x.tlssrv.handshake` (llvm TestGoldenTasks/http_client_https_proxy,
XO_THREADS=2), one run in six; the golden tls_server_duplex (one task
reading a TLS server connection while another writes it) shows it every run.

Cause: `tlssrv.handshake` checks the connection block's done word with a
plain `rt.mem_load` before taking the block's lock (a fast path), while
`save`, called under the lock by the other task's read or write, stores it
with a plain `rt.mem_store`. The lock orders only the accesses made under
it, so the fast path's read was unsynchronized. It had been so since
2026-10-17; a server connection used from two tasks at once
(528997fcb8) made it reachable.

Fix: a word any task reads without the lock is read with
`rt.slot_load(BLOCK, INDEX, ACQUIRE)` and written with
`rt.slot_store(BLOCK, INDEX, VALUE, RELEASE)` (word index, not byte
offset: word 1 is byte 8), everywhere it is written (2dd0753cde).
When adding a fast path before an llrt lock, grep every store of the word.
