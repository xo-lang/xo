# scripts/goldsel/names.py PCS NM (decision 0737 step 3, task #678): names
# each coverage guard of trace.sh's instrumented xo. PCS is cov.c's
# XO_COV_NAMES output (guard index, PC offset from the image base, hex); NM
# is `nm -n` of the binary. Prints "INDEX<TAB>SYMBOL" per guard, the symbol
# being the text symbol at or before the PC, as goldidx.py reads it.
# The image base is __mh_execute_header on darwin, __ehdr_start on ELF
# (0 for a PIE when neither is listed).
import bisect, sys

syms, addrs, base, macho = [], [], None, False
for l in open(sys.argv[2], errors="replace"):
    p = l.rstrip("\n").split(" ", 2)
    if len(p) < 3 or not p[0]:
        continue
    a, t, s = int(p[0], 16), p[1], p[2]
    if s == "__mh_execute_header":
        base, macho = a, True
    elif s == "__ehdr_start" and base is None:
        base = a
    if t in "tT":
        addrs.append(a)
        syms.append(s)
if base is None:
    base = 0
if macho:
    # Mach-O symbols carry a leading underscore
    syms = [s[1:] if s.startswith("_") else s for s in syms]
order = sorted(range(len(addrs)), key=lambda i: addrs[i])
addrs = [addrs[i] for i in order]
syms = [syms[i] for i in order]
miss = 0
out = sys.stdout
for l in open(sys.argv[1]):
    i, off = l.split()
    k = bisect.bisect_right(addrs, base + int(off, 16)) - 1
    if k < 0:
        miss += 1
        out.write(f"{i}\t?\n")
    else:
        out.write(f"{i}\t{syms[k]}\n")
if miss:
    print(f"names.py: {miss} guards before any text symbol", file=sys.stderr)
