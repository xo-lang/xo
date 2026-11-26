# g5picks_merge.py OUT IN...: sums pick profiles (pairs of uint32: place, count) into one.
import sys, struct
tot = {}
for p in sys.argv[2:]:
    b = open(p, 'rb').read()
    for i in range(0, len(b) - 7, 8):
        pl, c = struct.unpack_from('<II', b, i)
        tot[pl] = tot.get(pl, 0) + c
open(sys.argv[1], 'wb').write(b''.join(struct.pack('<II', k, v) for k, v in sorted(tot.items())))
print(len(tot), 'experts,', sum(tot.values()), 'picks')
