# std/brotli changes

## 2026-12-14: fix: a Decompressor writing hundreds of MB a call reuses the last write's output room, so its peak memory is one write's output again (task #2159)

- Kind: fix
- Commit: this push
- Found by: the v0.61.0 release evaluation (release-eval 31, "brotli 1.5 GiB, Decompressor 64K writes"): 655 MB on linux/arm64 against its 600 MB cap; v0.60.2 peaked at 388 MB
- Go reference: andybalholm/brotli v1.2.2's Reader fills the caller's buffer, so it holds no output of its own; the Decompressor returns each write's output whole
- Behavior: each 64 KiB write of that stream returns 347 MiB. Its output builder started empty and grew beside the last write's freed output, which the heap's large block cache keeps resident while a recent request fits it (decision 0492). Task #1939's dropped undo copy (fdbb14bac4) had pushed that size out of the cache's recent requests, so the freed block used to be given back. A write's output builder now starts with the room the last write's output took (when that was 1 MiB or more), so it takes the freed block instead of growing a second one. Outputs and errors are unchanged
- Test: release-eval 31's bomb check, 371 MB on linux/arm64 (host 2, three runs; 655 MB before); the module's tests pass
- Shipped in: not yet released

## 2026-12-10: fix: the Decompressor's error on a damaged stream is decode's at any chunking (task #1902)

- Kind: fix
- Commit: this push
- Found by: the seed-204 stream written one byte at a time: the Decompressor said BLOCK_LENGTH_1 from the 33rd byte while decode and Go's Reader holding the whole stream say BLOCK_LENGTH_2
- Go reference: andybalholm/brotli v1.2.2, whose Reader answers differently by read size (its safe path asks for input before a symbol, and the ring flush then fails the remaining<0 check); the difference is deliberate (owner decision 2026-12-10, decision 0841; knowledgebase/gotchas/std-brotli-damaged-stream-error.md)
- Behavior: need_bytes raised BLOCK_LENGTH_1 as soon as a command had run past its meta-block and a byte was missing. It now raises it only with more false, so a Decompressor holds the question until finish and then answers as decode does for the same bytes. Outputs and every other error are unchanged. internal/goref/brotli decodes the reference one-shot again, and the stepped property compares against that
- Test: "a Decompressor fed one byte at a time gives decode's BLOCK_LENGTH_2 (task #1902)" and the damaged-stream and split properties; 31 passed
- Shipped in: not yet released

## 2026-12-10: fix: a Decompressor that runs out of input keeps its place in the command loop, so the write sizes do not change its answer (task #1902)

- Kind: fix
- Commit: these commits
- Found by: the seed-204 fuzz corpus case, a 34-byte damaged stream that Go's Reader answers BLOCK_LENGTH_2 for and std answered BLOCK_LENGTH_1 when written in pieces
- Go reference: andybalholm/brotli v1.2.2 (decode.go's stateCommandBegin/Inner/PostDecodeLiterals, bitReaderSaveState and the safe-mode retries; decodeContextMap's saved code and skip_preamble)
- Behavior: a write that ran out of input inside the command loop rolled back to the meta-block checkpoint and decoded it again, so the answer depended on how the caller chunked the stream. The command loop, the meta-block header and the context map fill now keep their place, an out-of-input retry rolls the bit reader back only to its last safe point, and a phase that stops mid-stream asks the pump to push the ring's output out the way Go does when it wants more input. The Decompressor's error on a damaged stream stays decode's for the whole input, whatever the chunking (owner decision 2026-12-10, decision 0841); Go's Reader itself answers differently by read size
- Test: std/brotli_test.xo's damaged-stream and split properties; 30 passed
- Shipped in: not yet released

## 2026-12-10: perf: the decompressor no longer copies the ring for an undo it cannot need (task #1939)

- Kind: perf (decision 0806)
- Commit: fdbb14bac4 (this entry added after it, lead 2026-12-10: a user visible perf change under decision 0276)
- Change: save_undo copied up to the whole ring at every meta-block so a SUSPEND could roll it back; a command loop now resumes where it stopped and a rollback only happens while the header is read, which does not write the ring, so the copy is gone (XO_PROF=cpu on chunkall had 12.3% of samples in save_undo); restore() faults if mb_state != 0; same output
- Measured: ab-host on the linux host with each side's own toolchain, wall_ms 333.9 to 286.9, 0.859 (0.849 to 0.942), n=4 (145b5c8e17)
- Go reference: andybalholm/brotli v1.2.2 reader
- Test: std/brotli_test.xo (google/brotli's streams and the changed-stream cases)
- Shipped in: not yet released

## 2026-12-10: fix: a Decompressor resumes a command where the last write stopped (task #1902)

- Kind: fix
- Commit: this push
- Found by: task #1902, the seed-204 fuzz corpus case: a 34-byte stream answered BLOCK_LENGTH_2 by Go and BLOCK_LENGTH_1 by std, and the steps the test feeds the two sides
- Go reference: andybalholm/brotli v1.2.2 (decode.go's stateCommandBegin/Inner/PostDecodeLiterals and bitReaderSaveState/RestoreState, with its safe-mode retries)
- Behavior: a write that ran out of input inside the command loop rolled back to the meta-block checkpoint and decoded it again, so the answer depended on the write sizes in a way Go's does not. The command loop now keeps its place (the literals it has read, the distance branch the command chose) and an out-of-input retry rolls the bit reader back only to the last safe point. checkpoint/restore stays for the header phase. A suspend inside the distance-tree read no longer leaves distance_code to decide the ring-versus-tree branch on the retry; post_ring records the command's decision
- Test: "a Decompressor written at a 32 KiB boundary mid-command decodes the stream" (fails before: BLOCK_LENGTH_1) and the 16 MB stream read in 64 KiB writes; the whole std/brotli suite passes, 29 passed
- Timing: none
- Shipped in: not yet released

## 2026-12-08: fix: a Decompressor returns a short stream's output from write (task #1756)

- Kind: fix
- Commit: this push
- Found by: task #1756, porting andybalholm/brotli's TestEncoderFlush: after `flush`, Go's Reader returns the 1000 bytes written; std's Decompressor returned nothing until `finish`
- Go reference: andybalholm/brotli v1.2.2 (decode.go, BrotliDecoderDecompressStream pushes the ring buffer's output when it needs more input; its Reader decodes the short piece its source gives)
- Behavior: a Decompressor waited for a whole 32 KiB piece past the current one, and kept a finished meta-block's bytes in the ring buffer until it wrapped or the stream ended. It now waits only for bytes it does not have and writes out the ring after each finished meta-block, so a stream under 32 KiB, or a flushed one, decodes from `write`. With all the input in one write, output and errors are decode's as before
- Test: "a decompressor returns a short complete stream from write" and the TestEncoderFlush port fail before the fix and pass
- Timing: none
- Shipped in: not yet released

## 2026-12-08: test: andybalholm/brotli's encoder tests against std's encoder (task #1756)

- Kind: test
- Commit: this push
- Found by: task #1756 (ds-1's #1753 cited 29 tests as needing an encoder std did not have; std/brotli has had `encode` and `compressor` since decision 0666)
- Go reference: andybalholm/brotli v1.2.2's brotli_test.go
- Test: std/brotli_test.xo ports TestEncoderNoWrite, TestEncoderEmptyWrite, TestEncoderStreams, TestEncoderLargeInput (every quality), TestEncoderFlush and TestEncodeDecode's encode half and size bound; the corpus header (scripts/brotlirestgotests) now cites the rest with the true reason: the matchfinder package and NewWriterV2 std does not port, and Reset
- Timing: none
- Shipped in: not yet released

## 2026-12-08: test: the rest of brotli's tests are cited, its decode half runs (task #1753)

- Kind: test
- Commit: this push
- Found by: task #1753 (gotestparity: 2 of 32 named, 30 missing, 33 cases)
- Go reference: andybalholm/brotli v1.2.2's tests; the streams of TestEncodeDecode (quality 5) through internal/goref/brotli's enc kind, decoded by std/brotli
- Test: internal/stdtest/testdata/corpus/brotlirestgotests, 4 cases (the inputs of TestEncodeDecode: nil, "A", and the html sample repeated 10 and 1000 times) passing on arm64 and LLVM; gotestparity now reports 32 of 32 tests named. The other 29 tests need an encoder, which std/brotli does not have: NewWriter/WriterOptions (the TestEncode* and TestEncoder* tests), a writer to reset (TestErrorReset) or the v2 writer options (TestWriterV2). The corpus header names every one
- Timing: none
- Shipped in: not yet released

## 2026-12-05: flushed Compressor streams and stepped Decompressor reads in the Go reference property (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the corpus fuzz harness's TestBrotliFuzz retired)
- Go reference: andybalholm/brotli v1.2.2's Writer with Flush between writes (internal/goref/brotli's new encf kind) and its Reader (dec)
- Test: std/brotli_test.xo "a Compressor with flushes between writes ..." and "a Decompressor fed a step at a time ...": 3000 cases on each of seeds 1 to 4 pass; a Compressor with its flushes dropped fails on seed 1
- Timing: none
- Shipped in: not yet released

These were the two sections of the corpus generator the encode and decode properties did not draw. internal/stdtest's TestBrotliFuzz and its stdproven line are removed; the committed corpus stays.

## 2026-12-04: test: google/brotli's test streams, changed streams checked by the brotli CLI, and encodes at every quality and window

- Kind: test (no code change)
- Commit: this push
- Found by: task #1341 (brotli conformance)
- Go reference: andybalholm/brotli v1.2.2; google/brotli v1.2.0 tests/testdata and its CLI as the reference
- Change: std/testdata/brotli holds every google/brotli test stream (45, x and empty's alternate encodings included) and andybalholm's test files (Opticks, issue22) as streams; std/brotli_test.xo decodes each to its original's SHA-256, checks 4245 changed streams (every prefix and bit flip of the small streams, every first byte of x.compressed, trailing bytes, cuts of large streams) against Go's answer, the brotli CLI agreeing on all 4245 whether each is good (truncated, WINDOW_BITS, RESERVED, EXUBERANT_NIBBLE and 13 more error kinds), and encodes 2428 cases (quality 0 to 11, window 10 to 24 on the small files, window 22 or the default on the large) to Go's bytes, each decoded by the CLI
- Test: std/brotli_test.xo "as google/brotli: ..." (3 tests, 23 s on the Mac)
- Affected: none. 4 of 2428 encodes are over 2% larger than the CLI's at the same settings, all andybalholm's own output at qualities 0 to 2 on small inputs (quickfox_repeated 213, 92, 68 bytes against 203, 89, 65; cp1251-utf16le q0 w10 991 against 965); listed in ENC_OVER
- Shipped in: not yet released

## 2026-12-01: perf: qualities 5 to 9 pass the hash tables to store_range directly again

- Kind: perf (no output change)
- Commit: this push
- Found by: task #470 (from #271): a struct field passed as a `var` argument was copied while the struct still held it
- Go reference: none
- Change: the hasher passes `e.buckets` and `e.h_num` to its store loop directly; the hand workaround that took both lists out of the struct first is gone, since the compiler (compiler/ssa/rc.xo set_holes) no longer retains the second field
- Test: internal/arm64 TestVarFieldArgsNoCopy (the compiler guard); std/brotli_test.xo unchanged and passing
- Affected: none visible (enc6: 487.6M instructions, 488.5M with the workaround, same output)
- Shipped in: not yet released

## 2026-11-30: fix: the b114 test covers every prefix that hit the bug and fits wasm's time

- Kind: fix (test only; the decoder is unchanged)
- Commit: this push
- Found by: tier 1056 stdwasm at 52f72cdb66 (b114: the test did not finish within 1m0s of real time)
- Go reference: none
- Test: std/brotli_test.xo "a meta-block that starts within 8 bytes of a write's end decodes once the rest arrives (b114)" (without the decoder's fix it fails at prefixes 32494 to 32504; with it, 13 s on wasm and 2 s native)
- Shipped in: not yet released

The test tried prefixes 32500 to 32768, which took over the minute
`xo test` allows a test on wasm and missed the failing prefixes 32494 to
32499. It now tries 32480 to 32520.

## 2026-11-24: fix: the Decompressor decodes a meta-block that starts in the last bytes of a write

- Kind: fix
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, b114 (task #868): a stream written in pieces failed or decoded wrongly when a meta-block's header began within 8 bytes of a piece's end, while the whole stream at once decoded
- Go reference: andybalholm/brotli reader.go (a suspended decode resumes with the bits it had read)
- Change: a suspended decode's bit reader had loaded zeros for the bytes past the input; when the next write's bytes arrive under the reader's position, the reader is reloaded from its bit position (bits_at)
- Test: std/brotli_test.xo "a meta-block that starts within 8 bytes of a write's end decodes once the rest arrives (b114)"
- Affected: streaming decodes (Decompressor) of such streams
- Shipped in: not yet released

## 2026-11-20: perf: qualities 5 to 9 store a range of positions in one loop over the tables

- Kind: perf
- Commit: this push
- Found by: task #271, callgrind per function and line of bench/perf/brotli enc6 (linux/arm64 in Docker, at b1a5a3d4f): storing a position in the H5 and H6 hashers took 30.6% of the instructions, about 90 a position: a dispatch on the hasher's type, a call of hash_h5, four and eight checked byte reads for its word, two checked shifts by a variable, and two table writes that each loaded the table from the encoder, tested it for sharing and stored it back
- Go reference: andybalholm/brotli h5.go and h6.go (Store, StoreRange), encoding/binary's LittleEndian.Uint32 and Uint64
- Change: hasher_store_range runs store_range_h5 for the H5 and H6 hashers: the two tables leave the encoder for the call (one owner each, written in place) and the hasher's words are locals; ldl32 and ldl64 are one load each (internal.list_le32 and list_le64 on the packed list); store_h5's shifts are the unchecked ones
- Measured: `go run ./scripts/stdproven perf -rounds 9` on linux/arm64 host 2, four runs of a scratch clone of main with this change: enc6 0.903 to 0.925 of Go (main: 1.018 to 1.065), enc11 1.015 to 1.019 (main: 1.032 to 1.054). On the Mac (`/usr/bin/time -l`, two runs each): enc6 706,196,893 to 489,772,045 instructions retired and 117 to 119 M cycles to 97 to 100 M. Callgrind for the word reads alone (cgab l271m2): enc6 -1.34%
- Test: std/brotli_test.xo "ldl32 and ldl64 are the ring buffer's little endian words"; `xo test --std-module brotli` (10 pass); bench/perf/brotli enc1, enc6 and enc11 print the same sums
- Affected: none (no behavior change; a word read past the ring buffer's end faults as "list_le32: fewer than 4 bytes of the list at the index" where a byte index faulted)
- Shipped in: not yet released

## 2026-11-20: perf: quality 10 and 11 read the short distance codes with shifts by constants

- Kind: perf
- Commit: this push
- Found by: task #271, callgrind per line of bench/perf/brotli enc11 (linux/arm64 in Docker, at b30aec685): update_nodes's line for a short code's distance (`q.dc[dc0 + ((BITS >> (2 * j)) & 3)] + ((BITS >> (3 * j)) & 7) - 3`) took 609,473,878 of 4,961,391,691 instructions, 19 for each of the 16 codes of a position: two checked multiplies, two variable shifts, a reload and bounds check of the cache list, and two overflow checks
- Go reference: andybalholm/brotli backward_references_hq.go (updateNodes reads kDistanceCacheIndex[j] and kDistanceCacheOffset[j])
- Change: the two bit queues are locals shifted down one code a pass, the offset is folded before its one checked add, and the queue's distance caches are read through a local whose length is checked once before the loop (9 instructions for the line, the cache read with no check)
- Measured: callgrind (cgab, linux/arm64, a6ac68087 against 1735df29b): enc11 5,092,597,465 to 4,798,403,881 instructions (-5.78%), enc6 and enc1 unchanged
- Test: `xo test --std-module brotli` (9 pass); bench/perf/brotli enc11 prints the same sum (13312)
- Affected: none (no behavior change; update_nodes faults with "brotli: the distance cache queue is short" if its queue had fewer than 32 words, which Zq never has)
- Shipped in: not yet released

## 2026-11-20: perf: quality 10 and 11 load the hashed position's two bytes once per search

- Kind: perf
- Commit: this push
- Found by: task #271, callgrind per line of bench/perf/brotli enc11 (linux/arm64 in Docker): h10_find_all's two-byte check, 180M instructions over 11.5M probes, reloaded the bytes at the current position on every probe
- Go reference: findAllMatchesH10's `data[cur_ix_masked] == data[prev_ix] && data[cur_ix_masked+1] == data[prev_ix+1]`
- Change: h10_find_all loads the two bytes at the current position once before its loop (the ring buffer's 7 slack bytes keep the second in range); dict_match_length reads the ring buffer through a local; output unchanged (enc11 and enc6 bytes identical)
- Measured: callgrind (cgab, linux/arm64) enc11 5,179,128,981 to 5,099,341,779 instructions (-1.54%), enc6 unchanged; no speedup claimed: xo bench --ab on host 1, 12 rounds, 1108d9ea6 against 90825aa0b: 0.986 (0.974 to 1.0), within noise
- Test: `xo test --std-module brotli` (9 pass)

## 2026-11-20: perf: the match length loop clamps its limit to the buffer

- Kind: perf
- Commit: this push
- Found by: task #457 (Lang 2's callgrind per line of bench/perf/brotli enc11: rb_match kept 2 bounds and 2 overflow checks for every byte compared, 50 instructions for 4 matching bytes; Go's prove pass drops them in findMatchLengthWithLimit)
- Go reference: andybalholm/brotli find_match_length.go (findMatchLengthWithLimit)
- Measured: callgrind on linux/arm64 (b30aec685 against 9b8bb3c40): enc11 5,179,128,981 to 4,961,391,691 instructions (-4.20%), enc6 704,165,253 to 637,532,875 (-9.46%), enc1 unchanged. `xo bench --ab` on linux/arm64 host 1 (6 rounds): enc11 1.002 (95% 0.988 to 1.019, within noise); enc6 0.962 (0.959 to 0.992, a 28 ms run the tool reads as too short). No speedup is claimed.
- Test: test/codegen/matchbounds (the loop's shape keeps no bounds or overflow check on arm64 and x86-64); brotli module tests (9 passed)
- Affected: rb_match faults with "brotli: match start before the buffer" for a negative start (an index fault before) and stops at the buffer's end where a limit past it faulted; no caller passes either
- Shipped in: not yet released

## 2026-11-19: perf: quality 10 and 11 reuse one set of dictionary match slots

- Kind: perf
- Commit: this push
- Found by: task #271 (host 1 perf of bench/perf/brotli enc11: List[Int].filled took 1.1% of samples, h10_find_all's 38 match slots allocated once per position; Go keeps them in a stack array)
- Go reference: andybalholm/brotli h10.go (findAllMatchesH10's dict_matches)
- Measured: callgrind on linux/arm64 (55fa9430a against 1a40dc9d7): enc11 0.90% fewer instructions, enc6 unchanged; `xo bench --ab` on linux/arm64 host 1 (6 rounds): enc11 0.973 (95% 0.931 to 0.998, 226.9 to 220.8 ms, better); a first run was within noise (0.986, 0.926 to 1.044)
- Test: brotli module tests (9 passed); bench output unchanged (enc11 and enc6)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: quality 10 and 11 keep each zopfli node in two words

- Kind: perf
- Commit: this push
- Found by: task #271 (callgrind cache simulation of bench/perf/brotli enc11 on linux/arm64: the zopfli node walks, zn_distance_cache_into, evaluate_node and zn_reset, took 9.2M of 17.6M D1 misses; a node's six fields were six lists, Go keeps it in one 16 byte zopfliNode)
- Go reference: andybalholm/brotli backward_references_hq.go (zopfliNode)
- Measured: `xo bench --ab` on linux/arm64 host 1 (6 rounds, d7ae7dad2 against 7a3309ea1): enc11 0.985 (95% 0.975 to 1.0, 220.6 to 217.4 ms, better), max RSS 0.952 (48164 to 45864 KB); callgrind on linux/arm64: enc11 1.46% fewer instructions, enc6 unchanged (quality 6 has no zopfli nodes)
- Test: brotli module tests (9 passed); bench output unchanged (enc11 and enc6)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: quality 10 and 11 fill the dictionary match slots in one allocation

- Kind: perf
- Commit: this push
- Found by: task #271 (enc11 line profile of h10_find_all under callgrind on linux/arm64: every position built its 38 dictionary match slots with 38 pushes, growing the list four times)
- Go reference: andybalholm/brotli hash_to_binary_tree.go / backward_references_hq.go (dict_matches is a [maxStaticDictionaryMatchLen + 1]uint32 on the stack, filled with kInvalidMatch)
- Measured: callgrind on linux/arm64 (59eb34460 against 410c76c0f): bench/perf/brotli enc11 2.68% fewer instructions, enc6 unchanged (quality 6 does not use it); `xo bench --ab` on linux/arm64 host 1 (6 rounds): enc11 0.972 (95% 0.965 to 0.98, 221.9 to 215.6 ms, better)
- Test: brotli module tests (9 passed); bench output unchanged (enc11 13312, enc6 167596 both)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: quality 10 and 11 load the distance cache candidate's byte once per best length

- Kind: perf
- Commit: this push
- Found by: task #271 (enc11 line profile of update_nodes under callgrind on linux/arm64: the 16 distance cache candidates' loop read Z_DC_INDEX and Z_DC_OFFSET and the ring buffer byte at cur + best_len on every candidate, though that byte changes only when best_len does)
- Go reference: andybalholm/brotli backward_references_hq.go updateNodes (kDistanceCacheIndex, kDistanceCacheOffset; Xo now packs both tables into Int constants and keeps the byte in a local, the same candidates and choices)
- Measured: callgrind on linux/arm64 (2ffcb4f7a against b5cef1cab): bench/perf/brotli enc11 2.88% fewer instructions, enc6 unchanged (quality 6 does not use it); `xo bench --ab` on linux/arm64 host 1 (6 rounds): enc11 0.971 (95% 0.961 to 0.989, 225.9 to 219.4 ms, better)
- Test: brotli module tests (9 passed; new: the packed tables match Z_DC_INDEX and Z_DC_OFFSET); bench output unchanged (enc11 13312, enc6 167596 both)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: quality 10 and 11 price each copy code's run of lengths once

- Kind: perf
- Commit: this push
- Found by: task #271 (enc11 instruction profile of update_nodes on linux/arm64 host 1: its hottest loop computed copy_code, with checked arithmetic, for every candidate length, though the command's cost changes only when the copy code does)
- Go reference: andybalholm/brotli backward_references_hq.go updateNodes (computes getCopyLengthCode for every length; Xo now walks ENC_COPY_BASE's runs instead, the same costs and choices)
- Measured: callgrind on linux/arm64 (68932cfca against 9e67ae77c): bench/perf/brotli enc11 7.77% fewer instructions, enc6 unchanged (quality 6 does not use it); `xo bench --ab` on linux/arm64 host 1 (6 rounds): enc11 0.901 (95% 0.875 to 0.931, 253.8 to 228.8 ms, better)
- Test: brotli module tests (8 passed); bench output unchanged (enc11 13312, enc6 167596 both)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: quality 10 and 11 keep each node's distance cache in the queue

- Kind: perf
- Commit: this push
- Found by: task #271 (enc11 profile on linux/arm64 host 1 against the Go twin: alloc.resize, obj.grow and rl_grow_n about 3.5% of Xo's time, none in Go's; evaluate_node built a 4 element List for every position)
- Go reference: andybalholm/brotli backward_references_hq.go evaluateNode, computeDistanceCache and startPosQueuePush (a [4]int on the stack)
- Measured: callgrind on linux/arm64 (9c2150dc0 against deb934b16): bench/perf/brotli enc11 2.04% fewer instructions; `xo bench --ab` on linux/arm64 host 1 (6 rounds): enc11 0.966 (95% 0.948 to 0.985, 265.2 to 256.3 ms, better)
- Test: brotli module tests (8 passed); bench output unchanged (enc11 13312, enc6 167596 both)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: the encoder's match probes compute each offset once

- Kind: perf
- Commit: this push
- Found by: task #271 (enc11 line profile on the Mac: update_nodes' distance cache probe, brotli.xo line 5112, 12.5% flat; its disassembly computed `cur_m + best_len` as a checked add three times per probe, as the compiler does not reuse a checked add)
- Go reference: andybalholm/brotli backward_references_hq.go updateNodes and h5.go FindLongestMatch (same probes)
- Measured: callgrind on linux/arm64 (423898b0b against this change): bench/perf/brotli enc11 2.39% fewer instructions, enc6 1.27% fewer; `xo bench --ab` on linux/arm64 host 1 (4 rounds each): enc11 0.978 (95% 0.953 to 0.985, 289.0 to 282.7 ms, better), enc6 (5 repeats) 0.991 (within noise); max RSS unchanged
- Test: brotli module tests (encoder round trips; bench output unchanged: enc11 13312 both)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: the encoder's bit writer stores 8 bytes at once

- Kind: perf
- Commit: this push
- Found by: task #271 (enc1 profile on the Mac: write_bits 28% flat; its eight indexed byte stores each kept a bounds check, which an up front range check did not remove)
- Go reference: andybalholm/brotli write_bits.go (binary.LittleEndian.PutUint64, one store)
- Measured: `xo bench --ab` on linux/arm64 host 1 (22400a562 against this change, 6 rounds each): bench/perf/brotli enc1 0.767 (95% 0.759 to 0.781, 26.4 to 20.2 ms, "too short"), enc6 0.993 (noise), enc11 1.008 (within noise); max RSS enc1 0.948
- Test: brotli module tests (encoder round trips; the bench output unchanged in twincheck)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-19: perf: the encoder reads an 8-byte word with one load

- Kind: perf
- Commit: this push
- Found by: task #271 (perf profile of quality 1 on linux/arm64 host 2: write_bits 23% and match_len 19%, neither in Go's profile; ld64 was eight checked byte loads, as the arm64 backend does not combine loads)
- Go reference: andybalholm/brotli's binary.LittleEndian.Uint64 reads (one load)
- Measured: `xo bench --ab` on linux/arm64 host 1 (origin/main e6c1d8b8e against this change): bench/perf/brotli enc1 0.783 of the time (12 rounds, 95% 0.776 to 0.798, 38.8 to 30.4 ms), enc6 0.965 (6 rounds), enc11 1.003 (4 rounds, unchanged); max RSS unchanged; runs under 40 ms read "too short"
- Test: brotli module tests (ld64 against the byte loop at every offset)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-18: perf: the encoder's hash table is one zeroed allocation

- Kind: perf
- Commit: this push
- Found by: task #271 (bench/perf/brotli encode profile: growth copies of the table built by pushes were 16% of quality 1)
- Go reference: andybalholm/brotli encode.go getHashTable (one cleared table)
- Measured: Mac 2000 quality 1 encodes 1.27 to 0.90 s (page faults 232k to 128k); with the prelude's fresh mapping skip, 400 quality 6 encodes 1.04 to 0.82 s (quality 1 both: 1.28 to 0.95 s)
- Test: brotli module tests (output bytes unchanged in the bench)
- Affected: none (no behavior change)
- Shipped in: not yet released

## 2026-11-18: perf: decoding inlines the bit reader's fast path

- Kind: perf
- Commit: this push
- Found by: task #271 (bench/perf/brotli text decode about 1.2 of Go)
- Go reference: andybalholm/brotli bit_reader.go (the inlined fast paths of getBits and dropBits)
- Measured: host 1 `xo bench --ab` text decode wall 0.909 (0.884 to 0.909); Mac 5000 text decodes 1.72 to 1.51 s, mixed 0.795 to 0.688 s
- Test: brotli module tests; test/codegen/faultexit (no call to a small padded reader left in its caller)
- Affected: none (no behavior change)
- Shipped in: not yet released

peek_bits and drop_bits keep their refill and need_bytes paths in
fill_bits and drop_bits_more, out of line, and the arm64 inliner now
takes the rest at each call site (decision 0716).

## 2026-11-18: perf: quality 10 and 11 encode prices commands once per copy code (task #271)

- Kind: perf
- Commit: this push
- Found by: the Proven perf run on the linux/amd64 host (enc11 1.645 of Go)
- Go reference: andybalholm/brotli's zopfli (updateNodes, the cost model built per block)
- Test: std/brotli_test.xo's round trips at every quality (output unchanged; bench/perf/brotli's enc1, enc6, enc11 and text outputs match before and after)
- Shipped in: not yet released

update_nodes no longer rebuilds its constant Lists on each call, computes a command's cost once for each copy code instead of once per length, and rb_match compares 4 bytes a step. `xo bench --ab` of bench/perf/brotli enc11 on host 1: wall 0.937 (0.93 to 0.947), 3 of 3 rounds better. The rest of the gap to Go is arm64 register allocation in update_nodes (its loop values spill; notes on the regalloc work under decision #142).

## 2026-11-16: perf: the encoder's hash tables hold uint32s, as Go's do (task #156)

- Kind: perf (memory)
- Commit: this push
- Found by: xw-1's brotli stress run (host 2: rss 3183 to 3613 MB, the 10% rule failed)
- Go reference: andybalholm/brotli's h5, h6, h10 and hashToBinaryTree (`[]uint32`)
- Test: std/brotli_test.xo "a quality 9 encode holds its hash table as Go's uint32s, 32 MB, not 64" (fails before: mem_peak rose about 64 MB)
- Shipped in: not yet released

The bucket tables of qualities 2 to 9 and the binary tree of qualities 10 and 11 were `List[Int]`,
8 bytes a position where Go keeps 4: a quality 9 encode of a few KB filled a 64 MB table (`(1 << 15) << 8`
entries, touched all over by the hash), Go's 32 MB. They are `List[UInt32]` now, each position stored
as Go's `uint32(...)` stores it; the output is unchanged (the corpus and the stress program compare
bytes with andybalholm's). On amd64 llvm the 64 task stress program's resident set at its 5 minute
mark fell from 3150 MB to about 1350 MB (max 4.29 GB to 2.30 GB): memory use halved. No speed
claim (that needs a host 1 `xo bench --ab`, decision 0340). Why 3 GB at all: 64 tasks each in a quality 7 to 11 encode at once, 16 to 64 MB
of table each; the growth the stress run saw tracks how many are live at a sample, not a leak.



## 2026-11-16: feature: brotli.responses, br response compression (HTTPCompressor)

- Kind: feature
- Commit: this push
- Found by: task #89 (features Proven): stdaudit's andybalholm/brotli rows HTTPCompressor and HTTPCompressorWithLevel were gaps
- Go reference: andybalholm/brotli v1.2.2 http.go (HTTPCompressor: br when Accept-Encoding allows it, gzip otherwise); the rules are gzhttp's, as http.gzip_responses (decision 0305)
- Test: golden http_brotli_responses (go, arm64, LLVM): br, gzip and identity by Accept-Encoding with gzip_responses outside, min_size, compressed types, weak ETags, a stream through a Compressor
- Timing: none (encode and the Compressor keep their paths)

`brotli.responses(min_size, quality)` is `http.encoded_responses("br",
...)` (decision 0674). Wrap it inside gzip_responses:
`r.wrap(http.gzip_responses()).wrap(brotli.responses())`.

## 2026-11-16: feature: the streaming decoder, brotli.Decompressor (Go's Reader)

- Kind: feature
- Commit: this push
- Found by: task #89 (features Proven): stdaudit's andybalholm/brotli rows NewReader, Reader and Reader.Read were gaps
- Go reference: andybalholm/brotli v1.2.2 reader.go (Reader.Read: 32 KiB pieces, ErrUnexpectedEOF, errExcessiveInput); the decoding is std/brotli's straight line port of decode.go, resumed per meta-block, not Go's state machine
- Test: testdata/corpus/brotli: every stream in pieces of 1, 997 and 33,000 bytes and the 900 damaged streams in pieces of 5 and 4,093 bytes give decode's output or error, max_size as decode (go, arm64, llvm); std/brotli_test.xo: 16 MB of output in 64 KiB writes under 4 MB of heap (it caught the output of finished meta-blocks being dropped on a retry)
- Timing: none (decode keeps its path)

`brotli.decompressor(max_size)` returns a Decompressor with `write` and
`finish`, as std/compress's. Each meta-block is decoded from a
checkpoint; one whose input has not all arrived goes back to it (the
ring bytes it wrote restored) and is retried once the input has doubled.

## 2026-11-16: feature: the streaming encoder, brotli.Compressor (Go's Writer)

- Kind: feature
- Commit: this push
- Found by: task #89 (features Proven): stdaudit's andybalholm/brotli rows (pinned in scripts/stdaudit/outside.txt) NewWriter, Writer.Write, Flush and Close were gaps
- Go reference: andybalholm/brotli v1.2.2 writer.go (Writer, writeChunk) and encode.go (encoderCompressStream, encoderCompressStreamFast, injectBytePaddingBlock, checkFlushComplete)
- Test: testdata/corpus/brotli's new "the Compressor gives back each stream written with Flush" tests replay the Write sizes and Flush calls of andybalholm's 49 flushed streams (qualities 0 to 11) byte for byte, on go, arm64 and llvm; the encode tests (now on the Encoder) unchanged
- Timing: none (encode keeps its path: one write and finish)

`brotli.compressor(quality, window)` returns a Compressor with `write`,
`flush` and `finish`, as std/compress's Compressor. `encode` is now one
write and a finish on a Compressor.

## 2026-11-15: port: the encoder (encode, qualities 0 to 11)

- Kind: port
- Commit: this push
- Found by: task #67 (decision 0666's order: the encoder after the decoder)
- Go reference: github.com/andybalholm/brotli v1.2.2 encode.go, writer.go, compress_fragment.go, compress_fragment_two_pass.go, the hashers (h2 to h6, h10, the forgetful chain), static_dict.go, backward_references.go, backward_references_hq.go (Zopfli), block_splitter.go, cluster.go, histogram.go, metablock.go, brotli_bit_stream.go, entropy_encode.go, literal_cost.go, bit_cost.go, utf8_util.go
- Test: std/brotli_test.xo (encode matches andybalholm's Writer on the 57 round trip inputs at qualities 0 to 11; round trips at every quality); internal/stdtest/testdata/corpus/brotli (encode gives back each of the 111 streams andybalholm wrote with no Flush, a test per quality band; go, arm64, llvm); a probe of 11 inputs by 12 qualities by 3 windows (396 streams) byte identical, outside the repository
- Shipped in: not yet released
- Timing: bench/results/brotli-encode-vs-go-2026-11-15.md, host 1 Xo / Go wall 1.40 q1, 13.81 q6, 1.94 q11; max RSS 0.27, 0.45, 2.72. Open gap against the 1.05 bar, quality 6 the furthest (3.60 on the Mac twin survey, so mostly linux/arm64 specific); not profiled yet.

`encode(data, quality, window)` compresses as andybalholm's Writer does
for one Write and Close, at every quality: the fast paths of 0 and 1,
the hashers of 2 to 9 with the static dictionary search, and the Zopfli
search, block splitting and context modeling of 10 and 11. Out of range
qualities and windows are faults. The encoder's state goes to every
helper as a `var` parameter: by value, the go backend copied the hash
tree at each position (gotchas/selfhost-by-value-receiver-marks-lists.md).

## 2026-11-15: perf: ring writes through BytesBuilder.write_list

- Kind: perf
- Commit: this push
- Found by: task #67, a CPU profile of the text workload (write_ring_buffer 23%, a byte at a time into the BytesBuilder)
- Go reference: none (Go's Reader writes the ring with one slice copy)
- Test: std/brotli_test.xo (unchanged, byte identical output); the bulk primitive's instruction-count guard
- Shipped in: not yet released
- Timing: host 1 `xo bench --ab`, against the decoder before: wall text 0.637, html 0.391, mixed 0.656; RSS 1.0. Against Go (bench/results/brotli-decode-vs-go-2026-11-15.md): Xo / Go wall text 1.93, html 3.80, mixed 1.62, max RSS 0.12; open gap against the 1.05 bar. The Mac twin survey of the same build gave 1.17, 1.12 and 0.99, so the host 1 gap is mostly linux/arm64 specific and unexplained yet.

The decoder writes each filled ring buffer to its output with one
`write_list` call instead of a push per byte.

## 2026-11-15: port: the decoder (decode, BrotliErr)

- Kind: port
- Commit: this push
- Found by: task #67 (owner, through xo-4c, 2026-11-15): std/ui's client module is 54.9 KB under Brotli against 68.6 KB under gzip; decision 0666
- Go reference: github.com/andybalholm/brotli v1.2.2 decode.go, huffman.go, transform.go, state.go, bit_reader.go, reader.go (NewReader, Read)
- Test: std/brotli_test.xo (64 andybalholm round trips at qualities 0 to 11 and windows 10 to 24, 1,622 changed, cut and hand made streams with Go's output or error); internal/stdtest/testdata/corpus/brotli (scripts/stdcorpus brotli: 160 seeded streams, some flushed part way, and 900 damaged ones; go, arm64, llvm)
- Shipped in: not yet released
- Timing: bench/perf/brotli against andybalholm's Reader (twincheck agrees); host 1 row in the perf entry above

`decode` reads a Brotli stream, as `io.ReadAll(brotli.NewReader(r))`
does, bounded by `max_size`. Errors are Go's texts at Go's points: the
decoder keeps the ring buffer sizes and the 32 KiB reads of Go's Reader,
which decide whether a command that runs past its meta-block is
`BLOCK_LENGTH_1` or `BLOCK_LENGTH_2`.
