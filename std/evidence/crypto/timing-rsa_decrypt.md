kind: timing
module: crypto
result: pass
commit: 79925de57
source: 6cc3a0854eb33e08a869f086a4e95257bb52e436452d4745d0de417595affa14
date: 2026-12-12
host: linux/arm64 host 1
command: go run ./scripts/stdproven timing -n 1000000 -backends arm64,llvm -pairs oaep_first:oaep_lhash,oaep_lhash:oaep_sep,v15_head:v15_nozero,v15_nozero:v15_short,oaep_sep:oaep_sep,v15_nozero:v15_nozero -host "linux/arm64 host 1" crypto rsa_decrypt
measure: 12 pairs on arm64,llvm, 1000000 measurements each, max |t| 2.147 (pass below 4.5), 21m7s

Timing evidence (decision 0616 checklist item 3): the dudect program std/evidence/crypto/timing/rsa_decrypt, Welch's t over the times of two input classes, uncropped and cropped at several percentiles.

- arm64: oaep_first vs oaep_lhash: 1000000 measurements, max |t| 1.717607718981561, pass
- arm64: oaep_lhash vs oaep_sep: 1000000 measurements, max |t| 1.7592577844851676, pass
- arm64: v15_head vs v15_nozero: 1000000 measurements, max |t| 2.0322594738741033, pass
- arm64: v15_nozero vs v15_short: 1000000 measurements, max |t| 1.1984511727297038, pass
- arm64: oaep_sep vs oaep_sep: 1000000 measurements, max |t| 2.1473696137101115, pass
- arm64: v15_nozero vs v15_nozero: 1000000 measurements, max |t| 0.8508540227646397, pass
- llvm: oaep_first vs oaep_lhash: 1000000 measurements, max |t| 2.08795485038605, pass
- llvm: oaep_lhash vs oaep_sep: 1000000 measurements, max |t| 1.1899179221085285, pass
- llvm: v15_head vs v15_nozero: 1000000 measurements, max |t| 1.147319095851512, pass
- llvm: v15_nozero vs v15_short: 1000000 measurements, max |t| 1.502833786532906, pass
- llvm: oaep_sep vs oaep_sep: 1000000 measurements, max |t| 0.8312099084733008, pass
- llvm: v15_nozero vs v15_nozero: 1000000 measurements, max |t| 1.3300725777260798, pass
