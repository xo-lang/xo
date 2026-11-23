kind: fuzz
module: cookiejar
result: pass
commit: 49cd64962
source: b6e957dad79a64b8c4ec986c8bd515b9e38abd7aba92a049a3d07a0a9088b9fc
date: 2026-11-23
host: linux/amd64 host
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends amd64,llvm -host "linux/amd64 host" cookiejar
measure: TestCookiejarFuzz 585000 cases per backend, 2 backends (amd64,llvm), 8h1m42s in 22 shards, 0 mismatches
seeds: 206 to 322
ran: TestCookiejarFuzz=585000
elapsed: 28902
shards: 22

Long fuzz evidence (decision 0616): every harness that names std/cookiejar, against Go's package, with fresh seeds of 5000 cases each.

- TestCookiejarFuzz seed 206: 5000 cases on amd64,llvm, 5m34s
- TestCookiejarFuzz seed 207: 5000 cases on amd64,llvm, 4m17s
- TestCookiejarFuzz seed 208: 5000 cases on amd64,llvm, 4m15s
- TestCookiejarFuzz seed 209: 5000 cases on amd64,llvm, 4m20s
- TestCookiejarFuzz seed 210: 5000 cases on amd64,llvm, 4m19s
- TestCookiejarFuzz seed 211: 5000 cases on amd64,llvm, 4m44s
- TestCookiejarFuzz seed 212: 5000 cases on amd64,llvm, 4m12s
- TestCookiejarFuzz seed 213: 5000 cases on amd64,llvm, 4m16s
- TestCookiejarFuzz seed 214: 5000 cases on amd64,llvm, 4m12s
- TestCookiejarFuzz seed 215: 5000 cases on amd64,llvm, 4m11s
- TestCookiejarFuzz seed 216: 5000 cases on amd64,llvm, 5m0s
- TestCookiejarFuzz seed 217: 5000 cases on amd64,llvm, 4m17s
- TestCookiejarFuzz seed 218: 5000 cases on amd64,llvm, 4m18s
- TestCookiejarFuzz seed 219: 5000 cases on amd64,llvm, 4m22s
- TestCookiejarFuzz seed 220: 5000 cases on amd64,llvm, 4m16s
- TestCookiejarFuzz seed 221: 5000 cases on amd64,llvm, 5m8s
- TestCookiejarFuzz seed 222: 5000 cases on amd64,llvm, 4m21s
- TestCookiejarFuzz seed 223: 5000 cases on amd64,llvm, 4m21s
- TestCookiejarFuzz seed 224: 5000 cases on amd64,llvm, 4m21s
- TestCookiejarFuzz seed 225: 5000 cases on amd64,llvm, 4m15s
- TestCookiejarFuzz seed 226: 5000 cases on amd64,llvm, 4m52s
- TestCookiejarFuzz seed 227: 5000 cases on amd64,llvm, 4m23s
- TestCookiejarFuzz seed 228: 5000 cases on amd64,llvm, 4m25s
- TestCookiejarFuzz seed 229: 5000 cases on amd64,llvm, 4m24s
- TestCookiejarFuzz seed 230: 5000 cases on amd64,llvm, 4m21s
- TestCookiejarFuzz seed 231: 5000 cases on amd64,llvm, 5m3s
- TestCookiejarFuzz seed 232: 5000 cases on amd64,llvm, 4m9s
- TestCookiejarFuzz seed 233: 5000 cases on amd64,llvm, 4m19s
- TestCookiejarFuzz seed 234: 5000 cases on amd64,llvm, 4m16s
- TestCookiejarFuzz seed 235: 5000 cases on amd64,llvm, 4m12s
- TestCookiejarFuzz seed 236: 5000 cases on amd64,llvm, 4m58s
- TestCookiejarFuzz seed 237: 5000 cases on amd64,llvm, 4m25s
- TestCookiejarFuzz seed 238: 5000 cases on amd64,llvm, 4m26s
- TestCookiejarFuzz seed 239: 5000 cases on amd64,llvm, 4m22s
- TestCookiejarFuzz seed 240: 5000 cases on amd64,llvm, 4m16s
- TestCookiejarFuzz seed 241: 5000 cases on amd64,llvm, 4m55s
- TestCookiejarFuzz seed 242: 5000 cases on amd64,llvm, 4m30s
- TestCookiejarFuzz seed 243: 5000 cases on amd64,llvm, 4m15s
- TestCookiejarFuzz seed 244: 5000 cases on amd64,llvm, 4m9s
- TestCookiejarFuzz seed 245: 5000 cases on amd64,llvm, 4m13s
- TestCookiejarFuzz seed 246: 5000 cases on amd64,llvm, 4m57s
- TestCookiejarFuzz seed 247: 5000 cases on amd64,llvm, 4m24s
- TestCookiejarFuzz seed 248: 5000 cases on amd64,llvm, 4m25s
- TestCookiejarFuzz seed 249: 5000 cases on amd64,llvm, 4m20s
- TestCookiejarFuzz seed 250: 5000 cases on amd64,llvm, 4m15s
- TestCookiejarFuzz seed 251: 5000 cases on amd64,llvm, 5m1s
- TestCookiejarFuzz seed 252: 5000 cases on amd64,llvm, 4m32s
- TestCookiejarFuzz seed 253: 5000 cases on amd64,llvm, 4m20s
- TestCookiejarFuzz seed 254: 5000 cases on amd64,llvm, 4m27s
- TestCookiejarFuzz seed 255: 5000 cases on amd64,llvm, 4m5s
- TestCookiejarFuzz seed 256: 5000 cases on amd64,llvm, 4m47s
- TestCookiejarFuzz seed 257: 5000 cases on amd64,llvm, 4m15s
- TestCookiejarFuzz seed 258: 5000 cases on amd64,llvm, 4m14s
- TestCookiejarFuzz seed 259: 5000 cases on amd64,llvm, 3m41s
- TestCookiejarFuzz seed 260: 5000 cases on amd64,llvm, 3m36s
- TestCookiejarFuzz seed 261: 5000 cases on amd64,llvm, 4m21s
- TestCookiejarFuzz seed 262: 5000 cases on amd64,llvm, 3m30s
- TestCookiejarFuzz seed 263: 5000 cases on amd64,llvm, 3m39s
- TestCookiejarFuzz seed 264: 5000 cases on amd64,llvm, 3m32s
- TestCookiejarFuzz seed 265: 5000 cases on amd64,llvm, 3m49s
- TestCookiejarFuzz seed 266: 5000 cases on amd64,llvm, 3m39s
- TestCookiejarFuzz seed 267: 5000 cases on amd64,llvm, 4m4s
- TestCookiejarFuzz seed 268: 5000 cases on amd64,llvm, 3m32s
- TestCookiejarFuzz seed 269: 5000 cases on amd64,llvm, 3m58s
- TestCookiejarFuzz seed 270: 5000 cases on amd64,llvm, 3m36s
- TestCookiejarFuzz seed 271: 5000 cases on amd64,llvm, 3m49s
- TestCookiejarFuzz seed 272: 5000 cases on amd64,llvm, 3m32s
- TestCookiejarFuzz seed 273: 5000 cases on amd64,llvm, 4m31s
- TestCookiejarFuzz seed 274: 5000 cases on amd64,llvm, 3m31s
- TestCookiejarFuzz seed 275: 5000 cases on amd64,llvm, 3m29s
- TestCookiejarFuzz seed 276: 5000 cases on amd64,llvm, 4m0s
- TestCookiejarFuzz seed 277: 5000 cases on amd64,llvm, 3m32s
- TestCookiejarFuzz seed 278: 5000 cases on amd64,llvm, 3m30s
- TestCookiejarFuzz seed 279: 5000 cases on amd64,llvm, 4m22s
- TestCookiejarFuzz seed 280: 5000 cases on amd64,llvm, 3m33s
- TestCookiejarFuzz seed 281: 5000 cases on amd64,llvm, 3m34s
- TestCookiejarFuzz seed 282: 5000 cases on amd64,llvm, 3m40s
- TestCookiejarFuzz seed 283: 5000 cases on amd64,llvm, 3m31s
- TestCookiejarFuzz seed 284: 5000 cases on amd64,llvm, 3m27s
- TestCookiejarFuzz seed 285: 5000 cases on amd64,llvm, 4m24s
- TestCookiejarFuzz seed 286: 5000 cases on amd64,llvm, 3m49s
- TestCookiejarFuzz seed 287: 5000 cases on amd64,llvm, 3m53s
- TestCookiejarFuzz seed 288: 5000 cases on amd64,llvm, 3m38s
- TestCookiejarFuzz seed 289: 5000 cases on amd64,llvm, 3m30s
- TestCookiejarFuzz seed 290: 5000 cases on amd64,llvm, 3m42s
- TestCookiejarFuzz seed 291: 5000 cases on amd64,llvm, 4m28s
- TestCookiejarFuzz seed 292: 5000 cases on amd64,llvm, 3m46s
- TestCookiejarFuzz seed 293: 5000 cases on amd64,llvm, 3m29s
- TestCookiejarFuzz seed 294: 5000 cases on amd64,llvm, 3m34s
- TestCookiejarFuzz seed 295: 5000 cases on amd64,llvm, 3m46s
- TestCookiejarFuzz seed 296: 5000 cases on amd64,llvm, 3m29s
- TestCookiejarFuzz seed 297: 5000 cases on amd64,llvm, 4m22s
- TestCookiejarFuzz seed 298: 5000 cases on amd64,llvm, 3m33s
- TestCookiejarFuzz seed 299: 5000 cases on amd64,llvm, 3m47s
- TestCookiejarFuzz seed 300: 5000 cases on amd64,llvm, 3m35s
- TestCookiejarFuzz seed 301: 5000 cases on amd64,llvm, 3m36s
- TestCookiejarFuzz seed 302: 5000 cases on amd64,llvm, 3m33s
- TestCookiejarFuzz seed 303: 5000 cases on amd64,llvm, 4m5s
- TestCookiejarFuzz seed 304: 5000 cases on amd64,llvm, 3m31s
- TestCookiejarFuzz seed 305: 5000 cases on amd64,llvm, 4m0s
- TestCookiejarFuzz seed 306: 5000 cases on amd64,llvm, 3m29s
- TestCookiejarFuzz seed 307: 5000 cases on amd64,llvm, 3m35s
- TestCookiejarFuzz seed 308: 5000 cases on amd64,llvm, 3m53s
- TestCookiejarFuzz seed 309: 5000 cases on amd64,llvm, 4m20s
- TestCookiejarFuzz seed 310: 5000 cases on amd64,llvm, 3m59s
- TestCookiejarFuzz seed 311: 5000 cases on amd64,llvm, 3m38s
- TestCookiejarFuzz seed 312: 5000 cases on amd64,llvm, 3m33s
- TestCookiejarFuzz seed 313: 5000 cases on amd64,llvm, 3m45s
- TestCookiejarFuzz seed 314: 5000 cases on amd64,llvm, 3m40s
- TestCookiejarFuzz seed 315: 5000 cases on amd64,llvm, 4m23s
- TestCookiejarFuzz seed 316: 5000 cases on amd64,llvm, 3m30s
- TestCookiejarFuzz seed 317: 5000 cases on amd64,llvm, 3m54s
- TestCookiejarFuzz seed 318: 5000 cases on amd64,llvm, 5m4s
- TestCookiejarFuzz seed 319: 5000 cases on amd64,llvm, 4m36s
- TestCookiejarFuzz seed 320: 5000 cases on amd64,llvm, 5m12s
- TestCookiejarFuzz seed 321: 5000 cases on amd64,llvm, 4m32s
- TestCookiejarFuzz seed 322: 5000 cases on amd64,llvm, 4m24s
