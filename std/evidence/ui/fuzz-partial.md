kind: fuzz
module: ui
result: partial
commit: 6bcf35c6d
source: 0c9463910ab7a4c1e5246ecd8240c2915232c0b0248957bc1975a9e9bdfb4a1b
date: 2026-12-12
host: linux/arm64 host 4
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 4" ui
measure: std/ui_test.xo 505000 cases per backend, 2 backends (arm64,llvm), 54m20s in 1 shards, 0 mismatches
seeds: 202 to 302
cases: std/ui_test.xo=505000
elapsed: 3259
shards: 1

Long fuzz evidence (decision 0616): every harness that names std/ui, against Go's package, with fresh seeds of 5000 cases each.

- std/ui_test.xo seed 202: 5000 cases on arm64,llvm, 49s
- std/ui_test.xo seed 203: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 204: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 205: 5000 cases on arm64,llvm, 35s
- std/ui_test.xo seed 206: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 207: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 208: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 209: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 210: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 211: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 212: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 213: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 214: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 215: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 216: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 217: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 218: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 219: 5000 cases on arm64,llvm, 34s
- std/ui_test.xo seed 220: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 221: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 222: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 223: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 224: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 225: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 226: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 227: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 228: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 229: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 230: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 231: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 232: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 233: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 234: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 235: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 236: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 237: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 238: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 239: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 240: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 241: 5000 cases on arm64,llvm, 34s
- std/ui_test.xo seed 242: 5000 cases on arm64,llvm, 34s
- std/ui_test.xo seed 243: 5000 cases on arm64,llvm, 34s
- std/ui_test.xo seed 244: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 245: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 246: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 247: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 248: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 249: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 250: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 251: 5000 cases on arm64,llvm, 37s
- std/ui_test.xo seed 252: 5000 cases on arm64,llvm, 40s
- std/ui_test.xo seed 253: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 254: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 255: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 256: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 257: 5000 cases on arm64,llvm, 34s
- std/ui_test.xo seed 258: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 259: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 260: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 261: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 262: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 263: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 264: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 265: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 266: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 267: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 268: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 269: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 270: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 271: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 272: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 273: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 274: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 275: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 276: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 277: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 278: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 279: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 280: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 281: 5000 cases on arm64,llvm, 34s
- std/ui_test.xo seed 282: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 283: 5000 cases on arm64,llvm, 35s
- std/ui_test.xo seed 284: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 285: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 286: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 287: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 288: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 289: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 290: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 291: 5000 cases on arm64,llvm, 30s
- std/ui_test.xo seed 292: 5000 cases on arm64,llvm, 30s
- std/ui_test.xo seed 293: 5000 cases on arm64,llvm, 31s
- std/ui_test.xo seed 294: 5000 cases on arm64,llvm, 34s
- std/ui_test.xo seed 295: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 296: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 297: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 298: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 299: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 300: 5000 cases on arm64,llvm, 32s
- std/ui_test.xo seed 301: 5000 cases on arm64,llvm, 33s
- std/ui_test.xo seed 302: 5000 cases on arm64,llvm, 32s
