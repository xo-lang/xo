kind: fuzz
module: testing
result: partial
commit: 68bdb4b4f
source: 2ad312ed3ae3e72362abac6e3d0e86c7647859015b9e8b23d65ced616ba49f18
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 3" testing
measure: std/testing_test.xo 520000 cases per backend, 2 backends (arm64,llvm), 2h43m20s in 3 shards, 0 mismatches
seeds: 235 to 338
cases: std/testing_test.xo=520000
elapsed: 9799
shards: 3

Long fuzz evidence (decision 0616): every harness that names std/testing, against Go's package, with fresh seeds of 5000 cases each.

- std/testing_test.xo seed 235: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 236: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 237: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 238: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 239: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 240: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 241: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 242: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 243: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 244: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 245: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 246: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 247: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 248: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 249: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 250: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 251: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 252: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 253: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 254: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 255: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 256: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 257: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 258: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 259: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 260: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 261: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 262: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 263: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 264: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 265: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 266: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 267: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 268: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 269: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 270: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 271: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 272: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 273: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 274: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 275: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 276: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 277: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 278: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 279: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 280: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 281: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 282: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 283: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 284: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 285: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 286: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 287: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 288: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 289: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 290: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 291: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 292: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 293: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 294: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 295: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 296: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 297: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 298: 5000 cases on arm64,llvm, 1m46s
- std/testing_test.xo seed 299: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 300: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 301: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 302: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 303: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 304: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 305: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 306: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 307: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 308: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 309: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 310: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 311: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 312: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 313: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 314: 5000 cases on arm64,llvm, 1m51s
- std/testing_test.xo seed 315: 5000 cases on arm64,llvm, 1m56s
- std/testing_test.xo seed 316: 5000 cases on arm64,llvm, 1m53s
- std/testing_test.xo seed 317: 5000 cases on arm64,llvm, 1m54s
- std/testing_test.xo seed 318: 5000 cases on arm64,llvm, 1m54s
- std/testing_test.xo seed 319: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 320: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 321: 5000 cases on arm64,llvm, 1m50s
- std/testing_test.xo seed 322: 5000 cases on arm64,llvm, 1m54s
- std/testing_test.xo seed 323: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 324: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 325: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 326: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 327: 5000 cases on arm64,llvm, 1m48s
- std/testing_test.xo seed 328: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 329: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 330: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 331: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 332: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 333: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 334: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 335: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 336: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 337: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 338: 5000 cases on arm64,llvm, 1m21s
