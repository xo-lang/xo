kind: interop
module: udp
result: pass
commit: fce3884ec
source: ccdb9182240f934cc7265f3c23e80764a0ec80c12ecd1dfd062d7082bea67203
date: 2026-12-06
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" udp
measure: Go go1.26.11's net as std/udp's peer in both roles on loopback (127.0.0.1:0 [::1]:0): 4 runs of 2,000 datagrams of 0 to 9216 bytes (10062728 bytes), each echoed back unchanged, 2s

Interop evidence (decision 0769): std/evidence/udp/interop/run.sh, the last 40 lines of its output.

```
darwin/arm64: /var/folders/4w/373n51710yz951mzh8rpfs980000gn/T/udp-interop.wN8lUo/xo
go client -> xo server at 127.0.0.1:65209: ok 2000 2523840
xo client -> go server at 127.0.0.1:50364: ok 2000 2507524
go client -> xo server at [::1]:54992: ok 2000 2523840
xo client -> go server at [::1]:53293: ok 2000 2507524
measure: Go go1.26.11's net as std/udp's peer in both roles on loopback (127.0.0.1:0 [::1]:0): 4 runs of 2,000 datagrams of 0 to 9216 bytes (10062728 bytes), each echoed back unchanged
```
