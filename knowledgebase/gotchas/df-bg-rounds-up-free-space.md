# GNU df -BG rounds free space up

Status: Observed (2026-11-24, task #845)

Symptom: heavyd placed xo-4c's gate x4-f32w on host 1, offload-gate.sh's
`offload.sh --has-free 12` passed, and gate.sh's hostcheck then failed the
gate with 9 GB free on /tmp, under its 10 GB minimum, after the lease wait.
The job's own OFFLOAD-FREE-MB said 11418 (11.2 GB).

Cause: `df -BG` prints sizes in whole gigabytes rounded up (GNU df rounds
every -B unit up), so 11418 MB shows as "12G" and `test 12 -ge 12` holds.
xobuild and the repo step then took about 2 GB.

Fix: compare in megabytes: `df -BM --output=avail /work` against
`GB * 1024` (scripts/lead/offload.sh --has-free since #845; test
internal/repotest TestOffloadHasFreeExact, with a stand-in df that rounds
as GNU df does). Any free space check against a threshold uses -BM or
`df -Pm`, never -BG.
