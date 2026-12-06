kind: interop
module: pty
result: pass
commit: 981657936
source: c5b35ced1a489c0b3bd23f0fd7313369e61aacf81879ceb8a2c331e522a941d5
date: 2026-12-06
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" pty
measure: github.com/creack/pty v1.1.24 and golang.org/x/term v0.48.0 as std/pty's peer in both roles: 3 seeds of std/pty master to a creack child (terminal, size 33x101, set_size 40x120, 1500 typed lines of 150442 bytes read back) and creack master to a std/pty child (make_raw, 3 runs of 4,096 bytes with every byte value, passed unchanged), 3s

Interop evidence (decision 0769): std/evidence/pty/interop/run.sh, the last 40 lines of its output.

```
darwin/arm64: /var/folders/4w/373n51710yz951mzh8rpfs980000gn/T/pty-interop.99Lwyi/xo
std/pty master, creack child, seed 1: ok 500 50390
creack master, std/pty child, seed 1: ok 4096
std/pty master, creack child, seed 2: ok 500 49343
creack master, std/pty child, seed 2: ok 4096
std/pty master, creack child, seed 3: ok 500 50709
creack master, std/pty child, seed 3: ok 4096
measure: github.com/creack/pty v1.1.24 and golang.org/x/term v0.48.0 as std/pty's peer in both roles: 3 seeds of std/pty master to a creack child (terminal, size 33x101, set_size 40x120, 1500 typed lines of 150442 bytes read back) and creack master to a std/pty child (make_raw, 3 runs of 4,096 bytes with every byte value, passed unchanged)
```
