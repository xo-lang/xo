# heavyd's wait reason named a down lane, not the full live one

Status: Observed (2026-11-24, task #853)

Symptom: `heavy.sh --status` showed a gate waiting with "pass3: host
offload-arm64c.env unreachable", and the lead's bottleneck review read
the leases as queued on hosts that were down (hosts 3 and 4 off).

Cause: heavyd already skips an unreachable host (#693, reach.go): the
lease waited for pass2, which was full. scheduleLanes walks the lanes in
order and each lane wrote the lease's why, so the last lane checked (the
down pass3) replaced pass2's "slot(s) busy".

Fix (#853): a lease that takes a live lane keeps that lane's reason,
named with its lane, and lists the down lanes after it as "skipped";
only a lease whose every lane is down shows the down reason alone
(heavyd TestWhyNamesLiveLaneOverDown). To see where a lease really
waits, read its lane list in `heavy.sh --status` (a lease shows under
each lane it takes) and the DOWN lines.
