# A fault in a scope child cancels its siblings, so a blocked call reports "canceled"

**Observed** 2026-12-10 (task #2003).

## Symptom

A property test that spawns a dialer in a `scope` and then blocks in the parent:

```xo
scope s {
  s.group().spawn(fn() -> () {
    let c = net.dial(l.addr()).or_fault("dial")
    ...
  })
  let c = l.accept().or_fault("accept")   // fault: accept: canceled
}
```

The reported failure is `accept: canceled` at the parent's `accept`, which reads as a net or
scheduler bug in `accept`. The real cause was somewhere else entirely: the **child** faulted
(`dial` failed), that cancelled the scope's context, and the parent's blocked `accept` then
returned `NetErr.Canceled`.

## Cause

A fault in one task of a `scope` cancels the group's context. Every blocking call in a
sibling or the parent that is waiting on that context returns its cancellation error. The
parent's own fault text is what reaches the test output only if the parent gets there first;
otherwise the child's fault surfaces.

Reproduce in a test file inside the module (a `probe` test, removed after the run):

```xo
test "probe: a fault in a scope child cancels the parent's accept" uses (net, clock) {
  let l = testing.peer_listen(os.net, os.clock) ?? _e => fault("listen")
  var saw = ""
  scope s {
    s.group().spawn(fn() -> () { fault("child dies") })
    match l.accept() {
      Ok(_c) => saw = "accepted"
      Err(e) => saw = e.display()
    }
  }
  same(saw == "canceled", "parent's accept saw: ${saw}")
}
```

The run fails with `fault: child dies at testing_test.xo:6643:7`: the child's fault text, from
the parent's test, not `accept: canceled`.

## Fix

Do not read a `canceled` at a blocking call as that call's bug. Find the task in the same
`scope` that faulted first: its error is the one that matters, and it is usually the one the
parent was waiting on. In #2003 the parent's `accept: canceled` was the symptom of the
`dial` in the spawned task failing on an exhausted ephemeral port.

## Why it is easy to misread

- The error names the blocked call (`accept`, `read`), not the task that died.
- The message is `canceled`, which suggests a context/timeout problem rather than a fault.
- With the default per-case `--timeout` (60 s) in a long property run, a genuine timeout
  cancellation produces the same text, so the two causes look identical.
