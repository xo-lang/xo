# Two parks that are safe only by who calls them

Status: Anticipated (2026-11-22, task #710: the audit of the native runtime's park paths after #671;
neither has been seen to hang).

The runtime's fiber parks are safe by three rules: (1) the park word is reset before it is handed to
a waker (a channel's queue, a wait list, a descriptor's slot, a timer); (2) the hand-off and the
waker's read are under the lock that guards the condition; (3) every way the waker can go away
(close, cancel, the end of its task) signals what is parked on it. A continuation handed to a service
(hserve.xo hc_park) has no latch, so the service's "I have ended" mark is tested on the handing side
under the lock that sets it (gotchas/http-park-after-resumer-drain.md, both windows).

Two places keep a rule only through their callers:

- std/native/llrt poll.xo `pd_wait2_w` (two connects in flight, netconn.dial_race) stores the task's
  park in each descriptor's write slot without looking for another waiter there. `pd_wait_ctx` queues
  behind one, because "taking the slot left it waiting forever". The two descriptors are the dial's
  own fresh sockets, so no other task waits on them. A caller that shared a descriptor would lose a
  waiter: use `pd_wait_ctx`'s queue there.
- std/native/llrt twrun.xo `me_read` and `me_write` (the test world's pipes) arm their deadline timer
  (`poll.timer_park`) before `tasks.wl_wait_as` resets the park: a timer that fired between the two
  would have its signal erased, and the task would wait for its peer alone, past its deadline. They
  run on the test world's virtual clock, which moves only when every task is blocked, so no timer
  fires in between. A wait on the real clock written the same way would lose the wake: reset, hand
  out, then arm the timer (as hserve.xo's resumer and srv_wait, poll.xo sleep_until do).

How to avoid it: when writing a park, check the three rules against the code as written, not against
its present callers.
