kind: fuzz
module: metrics
result: pass
commit: 977efb5d5
source: 306866ca4e9b7b8856278adc7b1e9d45475ac7a354c4d2f0add40054290940fd
date: 2026-11-17
host: darwin/arm64
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "darwin/arm64" metrics
measure: TestMetricsFuzz 1000000 cases per backend, 2 backends (arm64,llvm), 2h53m24s in 6 shards, 0 mismatches
seeds: 2 to 201
ran: TestMetricsFuzz=1000000
elapsed: 10403
shards: 6

Open (task #1949, lead 2026-12-11): not rerun to a fresh pass here. My batch 6 run of this
harness hit seed 202, case 225, on llvm only (arm64 passed the same seed and case): a
property failure in metrics_test.xo:907, the generated registry against client_golang's
OpenMetrics and protobuf exposition. A backend divergence is a real bug, not a stale row,
and it belongs to xo-lang-1 as xw #1959; the row above stays as it was until that is fixed
and the harness rerun, so this row's commit is older than the batch's other metrics rows by
design.

Long fuzz evidence (decision 0616): every harness that names std/metrics, against Go's package, with fresh seeds of 5000 cases each.

- TestMetricsFuzz seed 2: 5000 cases on arm64,llvm, 1m5s
- TestMetricsFuzz seed 3: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 4: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 5: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 6: 5000 cases on arm64,llvm, 48s
- TestMetricsFuzz seed 7: 5000 cases on arm64,llvm, 42s
- TestMetricsFuzz seed 8: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 9: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 10: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 11: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 12: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 13: 5000 cases on arm64,llvm, 56s
- TestMetricsFuzz seed 14: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 15: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 16: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 17: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 18: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 19: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 20: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 21: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 22: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 23: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 24: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 25: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 26: 5000 cases on arm64,llvm, 43s
- TestMetricsFuzz seed 27: 5000 cases on arm64,llvm, 47s
- TestMetricsFuzz seed 28: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 29: 5000 cases on arm64,llvm, 40s
- TestMetricsFuzz seed 30: 5000 cases on arm64,llvm, 41s
- TestMetricsFuzz seed 31: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 32: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 33: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 34: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 35: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 36: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 37: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 38: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 39: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 40: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 41: 5000 cases on arm64,llvm, 48s
- TestMetricsFuzz seed 42: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 43: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 44: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 45: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 46: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 47: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 48: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 49: 5000 cases on arm64,llvm, 59s
- TestMetricsFuzz seed 50: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 51: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 52: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 53: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 54: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 55: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 56: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 57: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 58: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 59: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 60: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 61: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 62: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 63: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 64: 5000 cases on arm64,llvm, 59s
- TestMetricsFuzz seed 65: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 66: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 67: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 68: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 69: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 70: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 71: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 72: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 73: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 74: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 75: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 76: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 77: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 78: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 79: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 80: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 81: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 82: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 83: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 84: 5000 cases on arm64,llvm, 48s
- TestMetricsFuzz seed 85: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 86: 5000 cases on arm64,llvm, 47s
- TestMetricsFuzz seed 87: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 88: 5000 cases on arm64,llvm, 1m6s
- TestMetricsFuzz seed 89: 5000 cases on arm64,llvm, 1m2s
- TestMetricsFuzz seed 90: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 91: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 92: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 93: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 94: 5000 cases on arm64,llvm, 1m1s
- TestMetricsFuzz seed 95: 5000 cases on arm64,llvm, 56s
- TestMetricsFuzz seed 96: 5000 cases on arm64,llvm, 59s
- TestMetricsFuzz seed 97: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 98: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 99: 5000 cases on arm64,llvm, 1m2s
- TestMetricsFuzz seed 100: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 101: 5000 cases on arm64,llvm, 59s
- TestMetricsFuzz seed 102: 5000 cases on arm64,llvm, 1m7s
- TestMetricsFuzz seed 103: 5000 cases on arm64,llvm, 56s
- TestMetricsFuzz seed 104: 5000 cases on arm64,llvm, 1m0s
- TestMetricsFuzz seed 105: 5000 cases on arm64,llvm, 1m2s
- TestMetricsFuzz seed 106: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 107: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 108: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 109: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 110: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 111: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 112: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 113: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 114: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 115: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 116: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 117: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 118: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 119: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 120: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 121: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 122: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 123: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 124: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 125: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 126: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 127: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 128: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 129: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 130: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 131: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 132: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 133: 5000 cases on arm64,llvm, 56s
- TestMetricsFuzz seed 134: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 135: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 136: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 137: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 138: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 139: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 140: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 141: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 142: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 143: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 144: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 145: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 146: 5000 cases on arm64,llvm, 1m0s
- TestMetricsFuzz seed 147: 5000 cases on arm64,llvm, 1m4s
- TestMetricsFuzz seed 148: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 149: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 150: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 151: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 152: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 153: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 154: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 155: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 156: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 157: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 158: 5000 cases on arm64,llvm, 59s
- TestMetricsFuzz seed 159: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 160: 5000 cases on arm64,llvm, 59s
- TestMetricsFuzz seed 161: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 162: 5000 cases on arm64,llvm, 56s
- TestMetricsFuzz seed 163: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 164: 5000 cases on arm64,llvm, 1m2s
- TestMetricsFuzz seed 165: 5000 cases on arm64,llvm, 57s
- TestMetricsFuzz seed 166: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 167: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 168: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 169: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 170: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 171: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 172: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 173: 5000 cases on arm64,llvm, 43s
- TestMetricsFuzz seed 174: 5000 cases on arm64,llvm, 43s
- TestMetricsFuzz seed 175: 5000 cases on arm64,llvm, 53s
- TestMetricsFuzz seed 176: 5000 cases on arm64,llvm, 42s
- TestMetricsFuzz seed 177: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 178: 5000 cases on arm64,llvm, 52s
- TestMetricsFuzz seed 179: 5000 cases on arm64,llvm, 49s
- TestMetricsFuzz seed 180: 5000 cases on arm64,llvm, 48s
- TestMetricsFuzz seed 181: 5000 cases on arm64,llvm, 48s
- TestMetricsFuzz seed 182: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 183: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 184: 5000 cases on arm64,llvm, 40s
- TestMetricsFuzz seed 185: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 186: 5000 cases on arm64,llvm, 45s
- TestMetricsFuzz seed 187: 5000 cases on arm64,llvm, 47s
- TestMetricsFuzz seed 188: 5000 cases on arm64,llvm, 50s
- TestMetricsFuzz seed 189: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 190: 5000 cases on arm64,llvm, 55s
- TestMetricsFuzz seed 191: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 192: 5000 cases on arm64,llvm, 59s
- TestMetricsFuzz seed 193: 5000 cases on arm64,llvm, 42s
- TestMetricsFuzz seed 194: 5000 cases on arm64,llvm, 44s
- TestMetricsFuzz seed 195: 5000 cases on arm64,llvm, 51s
- TestMetricsFuzz seed 196: 5000 cases on arm64,llvm, 54s
- TestMetricsFuzz seed 197: 5000 cases on arm64,llvm, 56s
- TestMetricsFuzz seed 198: 5000 cases on arm64,llvm, 1m4s
- TestMetricsFuzz seed 199: 5000 cases on arm64,llvm, 58s
- TestMetricsFuzz seed 200: 5000 cases on arm64,llvm, 46s
- TestMetricsFuzz seed 201: 5000 cases on arm64,llvm, 50s
