# A list copied under a lock and walked after the unlock read a record another thread had freed

Status: Observed (2026-11-27, task #1046, linux/arm64).

## Symptom

The golden `tls_coalesced_finish` under `XO_FREE_CHECK=1` died about one run in three with
`SIGBUS ... at address 0xdeadbeefdeadbeef` after its last request, in `poll.pd_unpark` called from
`hserve.drain` (the HTTP server's resumer ending because its scope was canceled). Without the free check
it passed (the free that made it possible landed on 2026-11-22).

## Cause

`drain` (and the idle timeout's `sweep_idle`) took the server's lock, copied the addresses of the parked
connections' records into a list, unlocked, and then for each address read the record's descriptor and
called `pd_unpark` to take the record back from the poller. Whether the record was still its to take was
decided by that `pd_unpark`, but the read before it had no owner: the poller could take the record first
and hand it to `cont_fire`, which frees it when the resumer is ending (task #710's fix made that free), and
`hc_park` frees a record it could not park. The comment in the loop even said "the poller may have fired
it meanwhile: then it is not ours", about the result of a call whose argument had already been read from
the record.

## Fix

The take-back runs under the same lock (`hserve.xo claim_parked`). Every free of a listed record does its
`parked_del` under that lock first, so under it a listed record is alive, and a record whose `pd_unpark`
succeeded can no longer be fired or taken by anyone else, so it stays valid after the unlock. The lock
order is safe because the poller releases a descriptor's lock before it calls `cont_fire`.

When a walk needs data from records owned by a list:

- A copy of the addresses is not a claim on the records. Either do the claiming step under the list's lock
  or hold a reference to each record.
- When adding a free to a path (as #710 did in `cont_fire`), search for every reader that holds such an
  address outside the lock: `grep` the list's link field and the free's callers.
- `XO_FREE_CHECK=1` shows these at once; a use after free of a small record otherwise reads the old bytes
  and passes.
