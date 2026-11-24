# Changelog

Xo stays on 0.x until the owner declares 1.0 (decision 0089). The toolchain
minor matches the spec draft; the full list of language changes for each
release is the "Changes in 0.N" section of `spec/core.md`.
Entries from v0.11.0 to v0.35.0 sit under the first release tag whose
CHANGELOG.md held them (split on 2026-11-02 from one "Unreleased" list;
the text of every entry is unchanged).

## Unreleased

- Faster (x86-64 backend; decision 0758 stage 4, task #713): store loops (`out[i] = xs[i] * a + 0.5`, Int and Float expressions of lists loaded at i) get an SSE2 loop in front of the scalar one, as on arm64. veckern map_float, `xo bench --ab` on linux/amd64: wall 341.0 to 247.8 ms, B/A 0.727 (0.725 to 0.729). `XO_PASSES=-vec_loops` turns it off.
- Faster (arm64 and x86-64 backends; decision 0758 stage 6, task #713): a checked Int sum over a List[Int] (`for x in xs { s += x }`) runs a NEON or SSE2 loop in front of the scalar one. The vector sum is used only when the elements' magnitudes and count show that no prefix of the sum could overflow; otherwise the scalar loop runs the range and faults at the same element with the same message. veckern sum_int, `xo bench --ab` on linux/arm64: wall 421.3 to 208.5 ms, B/A 0.495 (0.484 to 0.5). On linux/amd64: wall 332.9 to 181.4 ms, B/A 0.545 (0.544 to 0.551). `XO_PASSES=-vec_loops` turns it off.
- Changed default, faster (arm64 and x86-64 backends; decision 0758 stages 3 and 4, task #713): the loop vectorizer `vec_loops` is on by default: List[Int] reductions with wrapping_add, &, |, ^ (and min, max on arm64), Bytes reductions, and arm64 store loops get a NEON or SSE2 loop in front of the scalar one, with the same results and faults (`XO_PASSES=-vec_loops` turns it off). Measured rows are in the opt-in entries below; the self build is unchanged (wall B/A 1.004, 0.993 to 1.018).
- Feature (`xo lsp`; task #898): a file of the checker's own std open in the editor (std/NAME.xo, its NAME_test.xo, or an implementation file under std/native) is checked as its std module, as `xo test --std-module` checks it, with the editor's text, and its diagnostics are published. Before, an open std file was never checked and got no diagnostics.
- Fixed (sql MySQL; task #871, the owner's v0.55.1 evaluation b96): with `parseTime=true` a DATE, DATETIME or TIMESTAMP column's `ColumnType.kind` is "At", the variant it decodes to, not "Text".
- Fixed (sql MySQL; task #871, the owner's v0.55.1 evaluation b95): a FLOAT column reads as its float32 widened, as go-sql-driver (0.1 reads as 0.10000000149011612, not 0.1), by text and binary rows alike.
- Fixed (cron; task #871, the owner's v0.55.1 evaluation b92): a `TZ=` or `CRON_TZ=` prefix with an empty name is UTC, as in robfig/cron, and an unknown zone's error text no longer quotes the name.
- Fixed (native backends; task #738 follow-up): a program with tasks that ended in a fault with `XO_TRACEBACK=0` printed its fault line without end and never exited (the crash bundle's writer handed the fault back to the exit path; in a release of 2026-11-23's crash bundles only, not in 0.55.1). `xo test` no longer writes a crash bundle for a faulting test or prints its line in the test's report.
- Changed default (native backends; task #738, named here as a default change): since stage 1 a native program on Linux or macOS that ends in a fault or an uncaught error from `main` writes a crash bundle and prints `crash bundle: PATH` on standard error. Bundles go to `$XO_CRASH_DIR`, else `<user cache>/xo/crash`, which keeps the newest 100; the new `XO_CRASH_DIR=off` writes none and prints no line (a program whose standard error is compared or parsed sets it, or reads past the line). A bundle is bounded: a recorded run's effect trace over 1 MiB is left out with a `trace_omitted` note (the recording's own file has it).
- Fixed (code size, every backend; task #738 and #844 follow-up): a program that is not built to record (`--seed`, `xo run --record`) or with `--ring` no longer carries the recorder. The effects' `fxrec.recording()`, `replaying()` and `keeping()` checks are decided at build time, where a call that was not inlined kept each effect's recording arm: the ui-todo WebAssembly client had grown from 276,231 to 334,968 bytes since record and replay, crash bundles and `--ring` landed and is 282,762 bytes (95,486 gzipped) again.
- Fixed (`xo proto gen`; task #871, the owner's v0.55.1 evaluation b77): the output is what `xo fmt` writes, so committed stubs pass `xo build --ci` (a server streaming client stub's `uses (fx, net.dial)` and a blank last line were not); `xo help proto` no longer says services and imports are not generated.
- Fixed (`derive Proto`; task #871, the owner's v0.55.1 evaluation b76): an enum field keeps its varint's low 32 bits, as protobuf-go (2^33 + 1 reads as 1, not `Other(v: 8589934593)`).
- Fixed (url; task #871, the owner's v0.55.1 evaluation b90): resolving `..//evil.example/x` against `/a/b` gives the path `/evil.example/x` as Go does, not `//evil.example/x`.
- Fixed (netip; task #871, the owner's v0.55.1 evaluation b91): `parse_mac` reads a MAC address of 12, 16 or 40 hex digits with no separator, as Go 1.26's ParseMAC does.
- Fixed (cbor; task #871, the owner's v0.55.1 evaluation b84): `decode_with` refuses a forbidden tag or indefinite length before a cut-short end, `to_big` and `to_time` skip self-described tags (55799), and `to_time` truncates float fractions and gives fxamacker's error texts (`positive integer`, `primitives`, the time.Parse reason, int64 overflow).
- Fixed (toml; task #871, the owner's v0.55.1 evaluation b83): a key defined twice is reported on its key's line, and an error at the end of a text ending in a line break on the last line, as go-toml does.
- Fixed (toml; task #871, the owner's v0.55.1 evaluation b82): a strict decode is linear in the keys its struct lacks; 8,000 unknown keys took 27 s and now take milliseconds.
- Fixed (derive Xml; task #871, the owner's v0.55.1 evaluation b86): decoding skips text before the root element, as Go's Unmarshal does, and a text with no element is `EOF`; `xml.parse` still refuses text outside the root.
- Fixed (mime; task #871, the owner's v0.55.1 evaluation b85): `mime.decode_header` joins a UTF-8 sequence split across adjacent encoded words (was two U+FFFD), and `parse_media_type` drops an RFC 2231 continued value whose bytes are not UTF-8 (was kept with the bad section left out).
- Fixed (mime; task #871, the owner's v0.55.1 evaluation b81): `mime.format_media_type` is linear in its parameter count (40,000 parameters took 0.67 s to 4.4 s, now milliseconds).
- Feature (std/ui; task #890): a page script that moves the view itself (a drag) sets `data-xo-hold` on the html element, and the runtime holds live views while it is set instead of for at most a second of a press; the last one shows at the next pointerup or view after the attribute is gone.
- Breaking (std/http server; task #870, owner's evaluation b113): a request body over the server's cap is `413 Content Too Large`, whether it has a Content-Length or is chunked, under the default cap (64 MB, `XO_HTTP_MAX_BODY`) as under `with_max_body`. A body over the default cap used to reach the handler cut to the cap with status 200, and a chunked body was not capped at all. A server that takes larger uploads sets `with_max_body(n)` or reads the body as a stream.
- Fixed, security (std/xml; task #870, b79): text or an attribute value with numeric character references (`&#65;`) is read in linear time (280 KB took 9 s of CPU on the evaluation machine; quadratic).
- Fixed (std/cookiejar; task #870, b88): `Jar.cookies` sorts in n log n time (32,000 cookies of differing paths took 3.6 s a lookup on the evaluation machine).
- Fixed (std/compress, native backends; task #870, b55): inflating holds its output once: `gunzip` of 1 GiB peaked at 2.1 GB (1.12 GB in 0.51.1), now 1.08 GB.
- Fixed (prelude; task #865, the owner's v0.55.1 evaluation): `Float.nan` and `Float.parse("nan")` are Go's math.NaN() bits (0x7FF8000000000001; parse gave the CPU's default NaN, negative on x86_64), and tanh, asin, acos and mod return the NaN bits Go's math does (tanh kept a signaling NaN).
- Fixed (`xo proto gen`, `derive Proto`; task #883, owner decision 2026-11-24): a .proto field or oneof named with an Xo keyword (`string type = 1;`, `in`, `match`, `fn`, `use` and the others) is generated as the name with a trailing underscore (`type_`) and `proto "1,name=type"`, where the keyword went out as the field name and the source did not compile (XO0160). `name=NAME` is a new `derive Proto` option: the field's name in the message, which the descriptor keeps. A message or enum whose name starts with a lowercase letter (`message lower_case`, `enum match`) is generated in UpperCamel (`LowerCase`, `Match`); it was written as it stood, which is no Xo type name (XO0101, XO0160).
- Feature (native backends, Linux and macOS; decision 0763, task #817): `XO_HEAPSTATS=maps` prints every mapping of the process with its size, resident size and owner at exit, and after a SIGQUIT dump (`xo heapstats maps: N mappings, X MiB mapped, Y MiB resident`, then a line an owner and a line a mapping): `heap`, `region`, `stack`, `file` and `rt` are the runtime's own, `binary`, `lib`, `c` (anonymous memory Xo did not map: the C allocator, a `use c` library) and `other` come from the system's list. `XO_HEAPSTATS=maps,json` prints one JSON object a line. It answers where a program's resident size is when the heap does not explain it.
- Fixed (grpc; task #871, the owner's v0.55.1 evaluation b75): a request whose grpc-encoding the server cannot decompress (`zstd`) is answered Unimplemented, `grpc: Decompressor is not installed for grpc-encoding "zstd"`, as grpc-go; it was Internal.
- Fixed (net; task #871, the owner's v0.55.1 evaluation b53): a dial or listen refused for a NUL in its address now names the whole address, the NUL written as `\x00`, with the reason (`dial tcp 127.0.0.1\x00.evil.com:80: no such host`); the text ended at the NUL before.
- Fixed (yaml; task #871, the owner's v0.55.1 evaluation b59): a Duration field reads `!!sr 5s`, `!!foo 1m` and `!!binary MXM=` as yaml.v3 does (any tag it does not resolve is text; a !!binary is decoded first).
- Fixed (regexp; task #871, the owner's v0.55.1 evaluation b66): `\p{Old_Italic}`, `\p{Linear_B}` and the other 43 Unicode scripts with an underscore compile again, in any spelling, as in Go 1.27 (Go 1.25 and 1.26 refuse them).
- Breaking (http; task #871, the owner's v0.55.1 evaluation): the Router takes the most specific route of a method, as Go's ServeMux (it took the first registered: `GET /` before `GET /{id}/` answered /42/), and its methods are case-sensitive, as Go's: `get /a` is no longer a GET route, and `http.new_request("get", ...)` keeps "get". A program that wrote a pattern or a request method in lower case writes it upper case. A request whose method is `get` gets 405 on a `GET` route, as from Go's ServeMux (golden http_router_paths). Also fixed: `/a//b` patterns, the `//` trailing slash redirect, conflict messages and a directory named index.html in file_server.
- Security (std/ui; task #866, bugs b110 and b111 of the owner's v0.55.1 evaluation): a `with_user` state's `server` fields no longer reach the browser (the page and every sync carried the full JSON), and a `server` field named in a client's sync Msg, user act or room input is left at its default, so a client can no longer set one; only `Host.apply` does.
- Security (std/websocket; task #866, bug b112): `upgrade` compares the `Origin`'s host and port with the request's Host, as gorilla's checkSameOrigin, so a page on another port of the same host gets 403 (std/ui's live socket and rooms included). A deployment whose pages and socket are on different ports lists the page's origin in `origins`.
- Breaking (language; decision 0649, task #869): `XO0306` is an error (a warning from 0.52 to 0.55.1, where the spec had it an error from 0.53): outside its package (std as a whole, else an xo.mod root) a `match` that names every variant of an open enum needs a `_ =>` or binding arm. Add the arm (`xo fix` inserts `_ => ???` as a hole to fill); without it a variant added in a minor release stops the match compiling with XO0301, as 0.55.0's `jwt.JwtErr.Decrypt` (added with JWE, missing from that release's breaking changes) did.
- Breaking (`xo proto gen`; task #869, owner's evaluation b72): a proto3 singular message field is generated as `T?` (it has presence: unset is `None` and is not written; as a plain struct it was always written, so a round trip added empty submessages protobuf-go does not write). After regenerating, code that reads such a field handles the Option (`m.inner ?? Inner{...}`); a literal `M{inner: Inner{...}}` still builds.
- Fixed (`xo proto gen`, `derive Proto`; task #869, b68): a map field keeps the encoding of its key and value. `map<sint64, fixed32>` was written with plain varints (bytes no other protobuf implementation reads as the same values); it is now `proto "N,fixed,keyzigzag": Map[Int, UInt32]` (`zigzag` and `fixed` name the value, the new `keyzigzag` and `keyfixed` the key), and a map keyed by Int32, UInt32 or UInt64 derives Proto (XO0425 before, so generated code for such a key did not compile). Regenerate sources made from a .proto with sint, fixed or sfixed map keys or values.
- Fixed (std/protowkt; task #869, b73): a `derive Proto` struct holds `protowkt.Struct`, `Value` and `ListValue` fields (what `xo proto gen` writes for the google.protobuf types; XO0601 in the derived code before), and their decoders stop at the recursion limit (`ProtoErr.Recursion`).
- Breaking, security (Windows, `Proc.run`, `Cmd`, `spawn`; task #872, owner decision 2026-11-24): an argument passed to a `.bat` or `.cmd` file can no longer run a command or expand a variable in cmd.exe (an argument with `"` and `&` ran a second command; `%VAR%` expanded; Go's os/exec is the same, Rust fixed it as CVE-2024-24576 and Xo follows Rust's quoting). A batch file now runs as `cmd.exe /e:ON /v:OFF /d /c` with arguments quoted for cmd.exe, and an argument with a line end or a NUL is `ProcErr.Io` ("batch file arguments are invalid") where it ran before: pass such data through a file or standard input. A batch file that relied on `%VAR%` in an argument being expanded reads the variable itself. An Xo program on Windows now splits its own command line by the Microsoft C runtime's rules (it was CommandLineToArgvW): the one difference is two quotes inside a quoted argument, which now give one quote and the quoted part goes on, as C programs and Rust read it (Go and CommandLineToArgvW end the quoted part there).
- Fixed (std/yaml, std/mail, std/uuid, std/grpc, std/big, std/sql; task #867): six faults from the owner's v0.55.1 evaluation now answer as Go: a byte order mark inside a scalar at the end of a YAML text stays in its text; `mail.parse_date` of a non-ASCII character after the zone sign is Go's "header could not be parsed"; `Uuid.unix_time` of a version 6 time near Int.min wraps as google/uuid's; `grpc.decode_timeout` clamps past Int.max as grpc-go; `BigFloat.sqrt` of a long mantissa at a small precision gives Go's answer; `Row.time` of a DATETIME integer past Time's range is `Mismatch`.
- Fixed (Windows, std file calls; task #864, the owner's Windows report's bug 25): paths longer than MAX_PATH work. `create_dir_all` failed at 249 characters with `input/output error` and every file call at 260, where Go handles 454 on the same machine; a path of 248 bytes or more is now passed in the extended form (`\\?\C:\...`), as Go's fixLongPath does.
- Fixed (std; task #868, the owner's v0.55.1 evaluation b67 b69 b71 b74 b93 b114): grpc trailers-only responses carry the handler's trailers in their one HEADERS frame; an HTTP/2 reset at a passed deadline is the timeout (grpc DeadlineExceeded, was Internal); protojson refuses a wire nested past 10,000 messages and, with prototext, a map key or Any type_url that is not UTF-8; MySQL interpolate_params sends Blob bytes unchanged and Reals as Go writes them; brotli's Decompressor decodes a meta-block that starts in a write's last bytes.
- Fixed (`xo def`, `xo doc`, `xo refs`; task #834): a bare name the program does not declare but std modules do (`encode`: std/base32, std/base64 and others) is answered with every std declaration, each with its module and file, instead of "no declaration named encode; did you mean ..." with exit 1. `MODULE.NAME` (`base64.encode`) still names one.
- Breaking (language; decision 0768, task #856): an interface with a generic method (one with type parameters of its own, `fn shuffle[T](self, xs: List[T]) -> List[T]`) is a generic bound only, never a value: converting a value to it, or calling such a method through a value of it, is the check error XO0442 on every target (it was XO1201 on the native backends; the removed Go backend ran it). What users do: take the value through a bound (`fn run[S: Shuffler](s: S)`), or put the type parameter on the interface (`interface Shuffler[T]`) and implement it with non-generic methods. The prelude's `Rand.shuffle` is unchanged. `xo explain XO0442`.
- Fixed (native backends; task #856, decision #375): a generic interface method (`fn shuffle[T](self, xs: List[T]) -> List[T]`) called through a generic bound (`fn run[S: Shuffler](s: S)`) builds and runs on arm64, x86-64 and LLVM; it failed with XO1201 "the type `T`", since the call instantiated the method with the receiver's type arguments only.
- Fixed (WebAssembly; task #821): a lone task that polls `task.is_canceled()` in a loop now sees its `task.with_timeout` deadline pass; before, wasm ran its timers only when a task yielded to another, so such a loop spun for ever. `task.is_canceled()` also only reports now, as on the native backends: on wasm it started unwinding the task, so the next cancellation point (a file read, an http body read) never got to return `Err(Canceled)`.
- Fixed (native builds with C sources; task #855): a cached C object is keyed by the C compiler that built it (its resolved path and `--version` output), so switching `XO_CC` or `XO_CLANG`, or upgrading the compiler in place, compiles the C sources again instead of linking the other compiler's objects.
- Fixed (std/png; task #816): an RGBA64 image with a channel larger than its alpha (not a valid premultiplied color) no longer makes `encode` fault, and `Image.at` no longer carries into the next channel; both keep Go's low bits (uint16 when encoding, uint8 in `At`'s NRGBA), as image/png does.
- Fixed (std/timego; task #816): `parse` names a zone offset's hour, minute or second out of range even when the sign before it is bad (`x2500` with layout `-0700`), as Go's `time.Parse` does; it said "expected time zone offset".
- Changed (native CPU profile; task #787): the line a profiled program prints at exit says the CPU its samples stand for, `xo profile: N samples in FILE (over M ms of CPU; ...)`, the process's CPU from the profile's start to its stop (XO_PROF_HZ samples a second of it).
- Fixed (`xo test`, property tests with a `testing.Gen` parameter; task #848): shrinking a case whose generator loop ends only on a nonzero draw no longer runs away (a replay draws 0 past its choices, and each such draw was recorded: 53 GB in a minute). A shrinking candidate that draws more than the best so far stops as not smaller, and a saved case replayed 65,536 draws past its choices fails with a message, on every backend.
- Faster (arm64 backend; decision 0758 stage 1, task #713): loop versioning (`version_loops`) is on by default: an inner loop that indexes a second Bytes with the first's bounded index is copied under `b.len() >= a.len()`, and the copy's loads lose their bounds check. Host 1 `xo bench --ab` of veckern first_diff: 0.507 of the time; a linux/arm64 self build `--ab` 1.005 of the wall time (0.996 to 1.012, within noise). `XO_PASSES=-version_loops` turns it off.
- Breaking (native backends; task #844, core 11.3): `XO_RING=N` keeps effect rings only in a binary built with `xo build --ring` (arm64, amd64, llvm; linux and darwin; not with `--seed`): one ring for main and its tasks and one per accepted connection, carried in its crash bundle with `"mode":"ring"`. What users do: build the server with `xo build --ring`; a binary built without it prints `xo: XO_RING is set but this program was not built with xo build --ring; no effects are kept` and runs on. `xo run --ring` is a usage error (exit 2). `xo replay` replays a ring bundle that holds every effect of the run (`--dir=DIR` names the program, since a ring binary records no directory) and refuses, with status 3 and the reason, one whose ring dropped effects or that lacks another connection's; record with `xo run --record` to replay any run. A ring binary also keeps clock.now and rand.bytes (they were kept only by a recording).
- Feature (native backends; task #738 stage 2, core 11.2 and 11.3): a recorded native run (`xo run --record`, `XO_RECORD`) that crashes writes its effect trace into the crash bundle, and `xo replay FILE.xocrash` replays a native bundle to the same crash, ending with `xo replay: reproduced the crash: ...` as the Go backend's replay does; a bundle of a run that was not recorded is refused with status 3. XO_RING's ring buffers are still the Go backend's.
- Faster (compiler, x86-64; task #841): adjacent byte loads ORed into a 16, 32 or 64 bit value (std/region's `u16_le` to `f64_le`, std/binary's `get_*`) are one load on x86-64 too, as on arm64; linux/amd64 `xo bench --ab` of bench/perf/region scalar: cpu_ms 150.8 to 130.2, B/A 0.864.
- Fixed (`xo asm --fn`, `xo dev codegen`; task #841): amd64 functions are found (the `# func` marker), so test/codegen's amd64 patterns run instead of failing with "no amd64 code".
- Changed (native runtime; task #842): a deadlock fault (`XO-F001`) names where it happened and lists the blocked tasks as the Go backend did: `wait cycle:` (a cycle of awaits, scope ends and mutex holders, with `deadlock: a wait cycle of N tasks` or `a task waits for itself`) and `also blocked:`, or `blocked:` with every blocked task, what it waits in, where, and for which tasks.
- Breaking (toolchain; decision 0746 stage 4, task #821): the Go backend is removed. `--backend=go` on `xo build`, `run`, `test` and `check` is a usage error (exit 2) naming the removal, `xo replay` refuses a trace a Go backend build recorded, and std/rt (the Go backend's runtime) is gone. What users do: build with the native backend (the default) or `--backend=llvm`; `--race` uses `--backend=llvm` (ThreadSanitizer); record traces again with a native build. A generic interface method (`interface Shuffler { fn shuffle[T](self, xs: List[T]) -> List[T] }`) called through an interface value is now an error on every build (the Go backend ran it; decision #375, task #856); called through a generic bound (`fn run[S: Shuffler](s: S)`) it works once task #856 lands. What users do: call it through a bound, or put the type parameter on the interface (`interface Shuffler[T] { fn shuffle(self, xs: List[T]) -> List[T] }`) and implement it with non-generic methods.
- Breaking (std; decision 0746 stage 4, task #838): std/go (`go.Any`, `go.out`) and the checker's Go backend lists (std/go_compiled.txt, go_optional.txt, go_proto_free.txt) are removed with the Go backend; nothing on a native backend could use them. What users do: drop `use std/go` (its only callers were `use go` bindings, removed by #820).
- Changed (native backends and wasm; task #835): `Float32.to_bits` of a value that is not a NaN is the CPU's narrowing convert and a move (arm64 `fcvt` and `fmov`, x86-64 `cvtsd2ss` and `movd`, LLVM `fptrunc`, wasm `f32.demote_f64`) instead of prelude's software narrowing; a NaN still takes the software path, so a signaling NaN keeps its bits (decision 0767). Results are unchanged (golden f32_to_bits_edges checks edges, NaNs, 200,000 doubles and 100,000 products against an integer reference).
- Faster (compiler, arm64 and x86-64; task #788): `Float(x)` of a loaded Float32 element is the load's own widen, with no narrow and widen again; linux/amd64 `xo bench --ab` of bench/perf/float16 bf16_narrow16: cpu_ms 170.2 to 151.2, B/A 0.889.
- Faster (arm64 backend; decision 0758 stage 1, task #713): loop invariant hoisting keeps up to 8 values a loop on arm64 (was 4; x86-64 stays at 4), so an inner loop reading two Bytes makes the second one's data address once per outer step; host 1 `xo bench --ab` of bench/perf/veckern first_diff: 0.995 of the time before. Loop versioning (an inner loop copied under a length test so its index loses the bounds check) is in as the optional pass `version_loops`, off unless `XO_PASSES=+version_loops`: with it on, host 1 `xo bench --ab` of veckern first_diff is 0.507 of the time.
- Faster, opt-in (arm64 backend; decision 0758 stage 3, task #713): the optional pass `vec_loops` (`XO_PASSES=+vec_loops`) runs a List[Int] reduction loop (wrapping_add, &, |, ^, min, max) four elements at a time in NEON registers, the scalar loop running the tail; bench/perf/veckern on the Mac: sum_wrap 391 to 176 ms, max_int 778 to 365 ms. Off by default until its host 1 `xo bench --ab`.
- Faster, opt-in (x86-64 backend; decision 0758 stage 4, task #713): `XO_PASSES=+vec_loops` runs a List[Int] reduction loop (wrapping_add, &, |, ^) four elements a trip in SSE2 registers on x86-64 too, and a Bytes reduction (checked sum, &, |, ^, min, max) 32 bytes a trip, the scalar loop running the tail; List[Int] min and max and store loops stay scalar on x86-64. linux/amd64 `xo bench --ab` of bench/perf/veckern sum_wrap (vec_loops off against on): cpu_ms 335.0 to 158.8, B/A 0.474; sum_bytes cpu_ms 334.8 to 17.21, B/A 0.051.
- Faster, opt-in (arm64 backend; decision 0758 stage 3, task #713): `XO_PASSES=+vec_loops` also runs a Bytes reduction (&, |, ^, min, max of the bytes, and a sum of `Int(b[i])`, checked or wrapping) 32 bytes a trip; a 1 MiB Bytes summed and xored 2000 times on the Mac: 0.93 to 0.07 s.
- Faster, opt-in (arm64 backend; decision 0758 stage 3, task #713): `XO_PASSES=+vec_loops` also runs a store loop `out[i] = expr` four elements a trip, where expr is wrapping + and -, &, |, ^ of Int loads at i, or +, - and * of Float ones, with values made before the loop; bench/perf/veckern map_float on the Mac: 378 to 174 ms. Off by default.
- Faster (std/region; task #788): `u16_le` to `f64_le` read a value in place from its mapped piece instead of through a `bytes` view and `binary`; host 1 `xo bench --ab` of bench/perf/region scalar: 0.573 of the time before.
- Faster (std/float16; task #788): `bf16_bits` rounds a normal value with integer steps on its bits; host 1 `xo bench --ab` of bench/perf/float16 bf16_narrow: 0.912 of the time before.
- Changed (std/debug, std/backoff, std/cli tests; decision 0764 stage E, task #816): their fuzz harnesses are property tests in the module (`xo test --std-module=cli --fuzz`); internal/stdtest/debugfuzz_test.go, backofffuzz_test.go and clifuzz_test.go are removed, the backoff and cli corpora frozen.
- Fixed (xo test; decision 0764 item 3, task #816): a std module's property test saves a failing case under std/testdata/fuzz/NAME/, which plain `xo test --std-module` replays; it was saved under the working directory, where no later run read it.
- Changed (std/adler32, std/deque tests; decision 0764 stage D, task #816): their fuzz harnesses are property tests in the module (`xo test --std-module=adler32 --fuzz --ref`, `--std-module=deque --fuzz`); the Go harnesses internal/stdtest/adler32fuzz_test.go and dequefuzz_test.go are removed and their corpora frozen.
- Fixed (xo test; decision 0764 item 3, task #816): a property test's corpus directory `testdata/fuzz/NAME/` writes the name's capital letters lower case; they were dropped into a run of `_` (a test named "a List" saved under `a_ist`). A directory saved under the old name is not read: rename it.
- Added (xo test; decision 0764 item 8, task #816): `xo test --fuzz --ref` checks a property test's `g.expect(kind, input, answer)` calls with its Go reference program (`testing.reference("M")`, `internal/goref/M`), fails and shrinks a case Go answers otherwise, and saves Go's answers as `want` lines, which plain `xo test` compares without Go.
- Added (xo test; decision 0764 stage C, task #816): `xo test --fuzz[=PATTERN] [--fuzztime=D] [--cases=N]` fuzzes the property tests whose name matches PATTERN (all without one) for D (default 1m) or N cases each, on every backend; a target's first failure is shrunk and saved as `testdata/fuzz/NAME/<hash>`, which plain `xo test` replays. The test result cache now keys on those corpus files, so adding one reruns the tests.
- Added (xo test; decision 0764 stage B, task #816): plain `xo test` replays each file of a property test's `testdata/fuzz/NAME/` directory (`xo fuzz v1`, then the choices) as a case before the generated ones, on every backend, and names the file in a failure's report.
- Fixed (xo test, native backends; task #816): a property case's choice of 2^63 or more (`g.int_in` over every Int, a full range Int draw) was dropped when the harness read the case's choices, so the failure did not shrink; choices now parse and halve as uint64s, as on the Go backend.
- Added (std/testing; decision 0764 stage A, task #816): a property test parameter of type `testing.Gen` hands the body the case's generator (`int`, `int_in`, `bool`, `chance`, `bytes`, `str`, `pick`, `value[T]`), so an input built by hand replays and shrinks like a generated one; the report adds `(N choices drawn)`. New `testing.hostile_*` lists (ints, uints, lengths, digits, hex, utf8, cut_utf8, depths, nest) ported from internal/hostile.
- Breaking (toolchain; decision 0746 stage 2, task #820): `xo bind PATH` no longer binds Go packages and is a usage error (exit 2); the release archives no longer ship bin/xo-gobind or its source. What users do: drop `xo bind` calls for Go packages (`use go` was removed in the same release); `xo bind --c HEADER` still binds C headers for `use c`.
- Changed (toolchain; task #829, decision 0765 step 4a): `xo api-diff std/M` also reads the std/native/llrt files whose first line is `// owner: M` as M's implementation, so a change to a module's own llrt code (tls, udp, pty) is a body change; every non-test llrt file and shared std/native file now carries an owner header (`rt` for shared runtime). `stdcov -release` counts a module's own code unchanged when `xo api-diff` exits 0, so a doc edit or reformat no longer makes its evidence stale.
- Spec (decision 0767; task #788): packed `Float32` memory (`List[Float32]`, `View[Float32]`, `NumBuf`) is CPU converted, so a signaling NaN read from it comes back quiet; every other value keeps its exact bits. Read `UInt32` (`View[UInt32]`, `region.f32_le`) to keep a signaling NaN. No behavior change; spec/std.md no longer says a scalar `to_bits` quiets one.
- Fixed (runtime; task #805, bug fix): a program whose worker left the network poller while the deadlock check read its counts (the worker's poll readied a fiber parked on a descriptor, which then ran and ended its wait) no longer stops with XO-F001 "every task is blocked" while that fiber runs (std/grpc's fuzz on linux/amd64, 1 to 5 runs in 1536). The check reads an exit count before and after its counts and gives no verdict when it moved.
- Fixed (runtime; task #763, bug fix): on Linux a program idle after a burst of deep tasks gives back its ended fibers' stack pages (the age passes madvise cached fibers' stacks below their top 64 KiB); before, each cached fiber kept every page its run touched.
- Fixed (toolchain; task #814): a windows/amd64 build with `XO_WINSYSROOT` (the MSVC C library) compiles `use c` sources with the flags of every other target, so std/sqlite's amalgamation has its full text search, percentile and math functions (`sqrt` was "no such function"). The C sources are compiled to cached objects before the link.
- Feature (toolchain; task #818, decision 0765): `xo api-diff [--json] MODULE REV [REV2]` lists the top level declarations of a std module or module directory that changed since a git revision, compared by tokens so comments, docs, layout and moves between files are no change: `surface KIND NAME: WHAT` for an exported declaration whose signature, fields, variants or value changed (an added variant of a `pub open enum` is marked additive), `body KIND NAME` for any other change. Exit 0 no change, 1 body only, 2 a surface change, 3 an error.
- Breaking (language; decision 0746 stage 2, task #820): `use go "PATH"` is removed. A file with one fails to check with XO1108, which names the import; Xo no longer calls Go packages. What users do: replace a Go package with its std module (std/http, std/json, std/time and the rest), run a Go program as a separate process with `proc`, or bind a C library with `use c`. `xo bind` for Go packages, `--backend=go` and `std/go` stay until stage 4 for the programs that still build with them.
- Experiment (decision 0762 stage 1, Proposed; task #813): `XO_SEP_INLINE=1` builds the small std functions std's store marks (within the arm64 inliner's limits, no closure, not generic) from source in the program's build, so the program's inliner can inline them across the std boundary with no profile. Off by default; text cut_prefix runs at 0.754 of the default build on linux/arm64.
- Diagnostics (task #802): more notes and fixes for other languages' habits. XO0601 names `StrBuilder.write` for `append`, `push_str` and `WriteString`, `freeze` for `to_string` and `String`, `pop` for `pop_back`, `remove` for `remove_key`, `List.concat` for a List's `extend` or `add_all`, and `x.get(k) ?? d` for a `get_or(k, d)` (any `NAME_or` whose `NAME` exists). XO0404 on `"${xs.len}"` says the method was not called and offers `xs.len()`. XO0151 and XO0153 on a string with three or more backslash escapes, or cut short by `\"`, suggest a raw string `r"..."` or `r#"..."#`.
- Changed (toolchain; task #753, decision 0750 step 2): `xo asm --fn=NAME` (arm64, amd64) generates only the named functions and what they reach, after the whole program's inlining, so it prints the same code as before in about 60% of the time; `XO_ASM_FN_EMIT=off` restores generating everything. Fixed: a part's last function no longer takes the part's shared code (`_xo_utend_main`, drop and share thunks) into its printed section. `xo dev codegen` passes `--fn` for the functions its arm64 patterns name.
- Feature (native backends; task #738 stage 1, core 11.2): a native program on Linux or macOS that ends with an uncaught error from `main` or a fault writes a crash bundle, `<name>-<time>.xocrash` in `$XO_CRASH_DIR` or `<user cache>/xo/crash` (the newest 100 kept), and prints `crash bundle: PATH` on standard error, as the Go backend does. It holds the error and its frames or the fault with its code, location, detail and stack, the arguments, the target and the time; the task tree, build record and effect trace come in later stages.
- Fixed (std/safetensors; task #788): `load` reads every dtype of the reference reader (the 8 bit floats such as `F8_E4M3`, `C64`, `F4`, `F6_E2M3`, `F6_E3M2`, sized in bits) and a `null` `__metadata__`; FP8 checkpoints were refused. New `elem_bits(dtype)`.
- Feature (`xo vet`; task #803): warning XO0923 marks Int `+`, `-`, `*` or `<<` on a value decoded from input (a byte, a `get_u32`/`read_u64` style reader, a varint) in a function that never bounds it, where a hostile input would fault the program instead of returning an error (decision 0761). `// xo:allow XO0923 REASON` keeps a site whose bound the check cannot see.
- Fixed (std/archive; task #803): `unzip` of a zip64 archive whose end record gives a directory size and offset that pass Int together returns `zip: not a valid zip file`, as Go does, instead of faulting with an integer overflow.
- Fixed (build; task #801): a Linux build with no C library (no `use c`, decision 0206) on the LLVM backend whose `$XO_CLANG` wrapper adds an object calling the C library now fails before the compile with XO1521, naming the object and the symbol, instead of in the link after the whole compile; set `XO_NOLIBC=0` to link the C library.
- Fixed (std/safetensors; task #788): `load` refuses headers the reference reader refuses: tensor byte ranges that leave a gap, overlap or stop before the data's end, `data_offsets` of other than two numbers, and a `__metadata__` that is not an object of strings.
- Fixed (std/gguf; task #788): `load` refuses the files llama.cpp's ggml refuses (repeated or empty keys, a `general.alignment` that is not a uint32 power of two, repeated or 64 byte tensor names, more than 4 dimensions, rows of part blocks, tensor offsets out of their sequence, metadata arrays of arrays), so a model file reads the same way in both, and a tensor table of a type std/gguf does not know loads in linear time instead of quadratic.
- Fixed (std/gguf, std/safetensors; task #788): `load` of a model file whose header gives a length, alignment, shape or offset past Int's range returns a `Format` error instead of faulting with an integer overflow.
- Performance (native arm64 backend; task #719): a Str `==` calls a small equality thunk that keeps every register but x12 to x17 and x30, where it was a C call of xo_x_obj_str_eq that saved every live caller saved register (portable str_hash: 319,354,449 to 279,459,852 instructions on the Mac, LLVM 298,837,597); load combining also reads 4 bytes ending at an index minus a constant (`b[n - 4]` to `b[n - 1]`) as one load, and std/native/llrt str_hash loads a short key's tail that way. `XO_PASSES=-str_eq_thunk` turns the thunk off.
- Added (wasip1/wasm; decision 0759, task #724): `xo build --target=wasip1/wasm` builds a program with `use c` whose C functions take and return Int and Float. Its C is compiled with clang's wasm32 target (`$XO_CLANG`, else clang) and linked into the module; no wasi-libc is needed. Str, Bytes and pointer parameters, linked libraries, wasip2 and `--lib` still fail with a message naming the step that adds them.
- Added (wasip1/wasm; decision 0759 step 3, task #724): `use c` on wasip1/wasm passes Str and Bytes parameters and results and pointers, and its C gets malloc, calloc, realloc and free over the Xo heap, the string, number parsing and ctype functions, qsort, and printf's family (stdio.h) writing through Xo's own output. `long` and `size_t` are 32 bits there, as in wasm32 C.
- Added (wasip1/wasm; decision 0759 step 4, task #794): `use c` on wasip1/wasm links the rest of libc from wasi-libc (tag wasi-sdk-34, vendored in std/native/wasilibc): when a program's C calls a function the built-in subset lacks (strftime, strtod, bsearch, errno and so on), xo compiles wasi-libc once into the user cache and links only the members it needs. Its C now sees wasi-libc's headers; stdio.h and assert.h stay Xo's.
- Added (std/sqlite, wasip1/wasm; decision 0759 step 3, task #724): std/sqlite builds for wasip1/wasm and runs under wasmtime, its files through WASI (run with `--dir`). There is no WAL there: `journal_mode=wal` answers `delete`.
- Fixed (separate compilation; task #782): a build that had to rebuild std's trees from source (`phase std_trees_rebuild`) after std's record was made by a program using a module with derived code, such as `std/otlp`, no longer stops with "internal: the trees of NAME are not where std's record says (FILE.xo#derive)". The record's generated file is now filled in place instead of loaded a second time.
- Experiment (decision 0757, Proposed; task #712): `XO_SEP_PGO=1` with an `xo.layout` builds the hot std callees its edge lines name from source in the program's build, so they inline at the hot call sites (weak copies under std's symbols). Opt in only; the default build does not change. On host 1 the text cut_prefix benchmark runs at 0.517 of the default build's time.
- Fixed (record and replay; decision 0350, task #774): a recording of a WebSocket server whose read or write deadline passes between two calls replays. Whether the deadline had passed was the real clock's answer and not in the trace, so `xo replay` made a write the recording never made and stopped with "the recording picked task N, which is not ready" (about 1 recording in 25 of such a program).
- Fixed (native heap; decision 0756, task #763): a program that has gone idle gives back more of its memory on Linux. When a thread's memory ran out, the heap reused free blocks of a larger size by cutting them into smaller ones and dropped the leftover bytes, which kept the page holding them in use for good; it now cuts blocks that divide exactly first, and others only when none is free. On the #763 probe the memory still held after idle fell from 6995 to 5460 KiB on average, with no change to the self build's peak.
- Fix (wasm; task #770): a test that opens a file of its `MemFs` (`fs.open`, `create`, `open_append`, and the `File` methods after them) builds and runs under `xo test --backend=wasm`. The build stopped with "the wasm backend does not support the call `rt.mem_file_id`", so std/safetensors' tests were skipped on wasm; they run there now.
- Fixed (record and replay; decision 0350, task #769): `xo replay` prints what a command run with `Cmd.run` wrote to the program's standard output and standard error. Its lines were in the recording's output and missing from the replay's. A recording whose output is not a terminal now collects the child's output and passes it on when the child has ended (standard output, then standard error); on a terminal the child writes to it directly as before and its output is not recorded.
- Fixed (record and replay; decision 0350, task #769): a command with a working directory (`.dir`) or an added variable (`.set_env`) replays under `xo replay`. Its recorded arguments held the whole environment, so a replay in an environment that differed at all (as `xo replay` after `xo run` does) diverged there, and the trace held every variable's value. A trace keeps only the variables the program set, changed or added.
- Fixed (record and replay; decision 0350, task #768): timers in a native replay run on recorded time. The trace keeps where each timer fired (`clock.timer`), and `xo replay` fires it there, so a program whose waits are ended by deadlines, sleeps or `select` timeouts replays identically and without waiting; such a replay could diverge with "the recording picked task N, which is not ready".
- Language (decision 0755; task #638): `Float16` and `BFloat16`, 16 bit float storage types (IEEE 754 binary16, and the high half of a binary32). A value is held, packed in 2 bytes in a `List` or a `View`, compared, converted and printed; there is no arithmetic on them (`a + b` is a compile error naming the conversion). `Float16(x)` and `BFloat16(x)` round once to nearest, ties to even, with the same bits on every backend; `to_bits` and `from_bits` use a `UInt16`. `std/float16` has the same conversions over `UInt16` bits.
- Language and std (decision 0754; tasks #637, #639): typed views and buffers of numbers. `View[T]` is a read-only window of a `Packed` number type over bytes that are not copied (`bytes.view[T]()`, `region.view[T](offset, count)`, `view_of(xs)`), `NumBuf[T]` its move only mutable form (`zeroed`, `set`, `freeze`, `view.into_buf()`), with `View[Float32].dot` and `NumBuf[Float32].axpy` in a stated order (the same bits on every target; NEON and SSE where the backend has them). `packed_bytes(xs)`, `f32_bytes`, `f32_list`, `i32_bytes`, `i32_list` and `size_of[T]()` are the bulk forms. In `use c`, a `const T *` and a count bind as one `View[T]` parameter, passed without a copy.
- std (decision 0754): `read_mapped_at(fs, path, offset, n)` maps a range of a file of any size (`maps_files(fs)` says whether files are mapped), and the new `std/region` gives a read-only `Region` over a whole file of any size (`map`, `slice`, `bytes`, `view[T]`, unaligned readers). New `std/safetensors` and `std/gguf` open model files of any size at the cost of their headers and hand out tensors in place.
- examples/llm: language model inference in Xo on Apple GPUs through `use c` and Metal (SmolLM2, Gemma 4 E2B and E4B, Gemma 4 26B's mixture of experts from 4 bit safetensors), with an OpenAI and Anthropic style chat server; `examples/llm/mlx` and `chat` are the MLX and CPU forms.
- examples/llm: `metal serve` on Gemma 4 26B reads a new prompt 2,560 positions a turn by default (256 before, and still for the other models; the fifth argument sets it): a cold 9,821 token prompt reads in 1.2 s for 3.5, and a conversation generating meanwhile waits about 300 ms a turn for 94 (bench/results/gemma4-26b-read-arms-2026-11-23.md, s382).
- examples/llm: Gemma 4 26B's bf16 mode (the server's default) takes its bfloat batch kernels from 256 positions a batch (512 before; `XO_MOE_BFN` sets it): the server reads a 339 token prompt in 70 to 78 ms for 91 to 99 and a 489 token one in 81 ms for 113. Replies to prompts of 256 to 511 tokens, and after a longer prompt whose last batch is that long, may differ from before (other rounding); `XO_MOE_BFN=512` gives the old behavior (bench/results/gemma4-26b-read-arms-2026-11-23.md, s425).
- examples/llm: `metal serve` on Gemma 4 26B steps four or more conversations that generate together as one batch a turn (a step each before; `XO_MOE_MULTI` sets the count, 0 for never), their guessed tokens with them up to 16 rows a batch: 329 tokens a second in all for 221 with four conversations of 400 tokens, 447 with eight; 311 and 428 with replies of 900 tokens. A batch takes the kernels guessed tokens run on, so a reply made beside others may differ late from the same reply made alone (bench/results/gemma4-26b-read-arms-2026-11-23.md, s427 to s432).
- **Changed default**: `xo run --record` with no backend given records natively on linux and darwin (decision 0350 stage 5; task #725); it records with the Go backend elsewhere and for a program with `use go`. A native program writes no crash bundle yet and has no XO_RING: add `--backend=go` to `xo run --record` where you need them. `xo replay` reads both kinds of trace.
- Fix (`XO_PROF=cpu` on Windows; task #755): the sampler takes a thread's sample per tick of CPU time it used, as Linux's ITIMER_PROF does. It took one whenever the thread's cycles moved at all, so a worker or the I/O poller that woke for microseconds took a whole tick at its wait in ntdll; those samples, shown as `?`, were about half of a short profile's, and a program with a thread waking every millisecond read 1.8 to 2 samples per 10 ms of CPU.
- Fix (std/ui; task #760): Msgs queued by a page that was killed without `pagehide` (an iOS app kill, a tab crash) are sent as soon as another tab of the page opens, under the killed page's own client id; they waited 10 minutes for a tab to adopt the queue.
- std/ui (task #761): the runtime keeps the last state the server confirmed (version, model, the principal's state, the server's view) in localStorage per page and query; a page started from an older copy with no network (decision 0752's iOS shell, a cached page) shows it and syncs from that version. Only the same build uses it; a 401 or 403 drops it.
- Fix (`xo debug` and `XO_TRACEBACK=locals`; tasks #754, #548, decision 0751): a local bound to a string literal shows its text (`k = "const text"`) on the arm64 and LLVM backends of the default macOS build, where `xo debug` showed `<optimized out>` and the fault report `<unavailable>`. Literals with a NUL byte or over 4 KiB still show no text.
- Fixed: a deterministic run (`--seed`, `xo test --seed`, `--record`) that runs commands could hang, about once in a few thousand commands: work another thread made ready did not wake the scheduler's one thread (task #759). `os.proc.run` is now recorded by a native `--record` and not run again by `xo replay`.
- `xo asm` uses the std that `xo build` keeps between runs (decision 0750 step 1; task #748): a repeated `xo asm` of a small program takes 0.40 to 0.46 s of CPU where it took 0.70 (darwin/arm64), with the same output.
- Fix (`xo debug`; task #546): `print` and `locals` show a Str or Bytes as its quoted text (`name = "n=4"`, a view of one too), not its fields (`Str{obj: 0x..., len: 3}`); past 256 bytes the text ends `... (N bytes)`. A constant Str local showed `<optimized out>` (it had no location) until decision 0751.
- `XO_PROF=cpu` and `XO_PROF=heap` work on windows/arm64 (decision 0238; task #636): the sampler and the heap walk read arm64's CONTEXT and .pdata; before, the program said the profile is not supported
- `xo run --backend=native --record=FILE` records a run natively and `xo replay FILE` replays it natively (decision 0350 stage 4, in progress; task #725): clock, random, environment, standard input, file system calls by path, open files, TCP connections and the rest of `Net` (lookups, addresses, interfaces, datagrams), commands and spawned children, process ids and signals (sent and received through `notify`), file locks, and programs with tasks (their interleaving is replayed) so far (core 11.3 lists them), each effect with its source line. `Secret` values are redacted from the trace and `xo replay` takes them from the environment; the header carries a hash of each source file and `xo replay` names the files changed since. Calls into C that cross by value are recorded and answered by `xo replay` (one with a C handle runs again). std/http's server and client (HTTP/1.1 and HTTP/2, plain and over TLS), std/tls's connections (a replay runs the TLS engines on the recorded bytes with the recording's entropy, so the trace holds the session's randomness), std/dns's lookups and the signal that stops a program are recorded, so a server recorded until it is stopped replays offline. (See the changed default above.)
- Fix (`xo dev goldens`; task #731): a batch builder that is gone before the runner hands it a program says how it ended (`build: killed by signal 9: ... (write |1: broken pipe)`), not the pipe's error alone.
- Fix (`xo dev edges`; task #735): the std graph (`--std`) of a program takes 2.7 s where it took 83 s (darwin/arm64, 557,629 edges, the same output): each edge's line numbers come from a table of line starts instead of reading the file from its start.
- Faster (std/pty on Linux; task #739): a `Pty.read` with no deadline waits in the kernel (ppoll in 10 ms slices, the worker's slot handed off) instead of on the poller; close, cancel and a deadline set meanwhile still end it. `xo bench --ab` on linux/arm64 host 1, bench/perf/pty echo: wall 0.879 (1244 to 1093 ms, 95% interval 0.821 to 0.893), CPU 0.559.
- Faster (native runtime on Linux; task #705): a child process starts with `clone(CLONE_VM|CLONE_VFORK)` on a 64 KiB stack of its own instead of `fork`, so starting one no longer copies the parent's page tables and costs the same whatever the heap's size. `xo bench --ab` on linux/arm64 host 1, 600 children of `true` with a 256 MB heap (golden proc_spawn_heap_flat): wall 232.2 to 165.7 ms (0.714, 95% interval 0.682 to 0.735), CPU 0.69. FreeBSD still forks.
- The Go backend is being retired (decision 0746 stage 1; task #721): std is no longer built or tested for `--backend=go`. A std module added or changed from here may be missing or out of date there. What to do: build with the native backend, the default.
- Breaking (decision 0746 stage 1; task #721): `xo build --hybrid` is removed. It has been a plain Go backend build with a deprecation warning since 2026-10-22. What to do: drop the flag; the default native backend compiles every function to machine code.
- Fix (`xo dev goldens`; task #731): a build that fails with nothing printed says how its builder ended (`build: killed by signal 9: no message; ...`, `build: exit 1: no message`). The reason read `build: ` with nothing after it when the builder was killed, most often by the kernel for memory.
- Fix (std/http server; task #710): a request or a close that reaches an idle kept-alive connection at the moment the server's scope is canceled no longer makes `serve` wait 30 seconds before it returns. The connection was handed to a task that had already ended.
- Fix (std/pty, native backends; task #705): tasks opening and closing pseudo-terminals at once no longer close each other's descriptors (`Pty.close` closed the master twice; a task's next pty call failed with a bad descriptor, or its spawn waited forever). On macOS an open of /dev/ptmx the kernel fails with errno -6 under churn is tried again.
- Perf (native backends; task #509, ADR 0727): sized integer arithmetic is faster. A check that passes falls through to the code after it (the unreachable code after a fault's call sat between them); a signed 8 or 16 bit list element is one sign extending load; a multiply of a sized integer by 3, 5, 9 or a power of two is a shift form; a sized result whose operands' ranges keep it in its type has no range test, and a divisor that is an or with a constant is not tested for 0. Wall time on linux/arm64 (`xo bench --ab`, bench/perf/portable with 20 times the rounds): arith32 0.928 of before, arith8 0.982; divmod unchanged (0.994, within noise), and the compiler's own build unchanged. Instructions on the Mac against LLVM's: arith32 1.456 to 0.965, arith8 1.220 to 0.728, shift 1.189 to 1.006, conv 1.110 to 1.008, divmod 1.274 to 1.079, u64 1.185 to 1.069.
- Faster (native backends, Linux, macOS, FreeBSD; task #705, decision 0744): `Child.wait`, `Proc.run` and `Cmd.output` wait for the child's exit event (a pidfd on Linux 5.3 and later, kqueue `EVFILT_PROC` on macOS and FreeBSD) instead of polling with a 1 ms to 50 ms backoff. A short child is reaped as it exits: a 70 ms child took 132 ms from spawn to wait on darwin/arm64, now 76 ms. An older kernel or a seccomp filter that refuses pidfd_open keeps the backoff.
- LLVM backend, opt in (`XO_SEPCOMP_LLVM=1`; task #607): a build that cannot make std's objects says so (`xo: warning: std's LLVM objects were not built (...); the whole program is built`). It built the whole program in their place and said it only under `--phase-times`.
- Fix (native backends, `use c`; task #697): a C call made right after another is no longer interrupted by the scheduler's preemption signal. A C `nanosleep` in a loop beside busy tasks returned early with EINTR now and then (1 of 80 sleeps of 100 ms in one test run; with 1 ms sleeps, most runs). The scheduler signals only a thread that made no C call since its last check.
- Feature (std/pty; task #691, decision 0740): pseudo-terminals. `pty.start(proc, cmd)` runs a child with a terminal as its controlling terminal and standard streams (`Attach.ControllingOnly` keeps its streams as pipes), and the Pty reads, writes, resizes (`size`, `set_size`, `inherit_size`) and switches raw mode; `make_raw` and `restore` for the program's own terminal. Linux, macOS and FreeBSD on the native and Go backends; Windows and wasm return an `Io` error.
- Feature (std/pty; task #704, decision 0740 stage 2): std/pty works on Windows on the native backend over a ConPTY; the slave path is empty, `size` returns what was last set and `set_raw` changes nothing. The Go backend works on Windows too.
- Fix (std/jwt; task #696): a token whose payload is not JSON is a Malformed error before the key and signature checks, as golang-jwt's; it was a Signature error when the signature segment was not base64url.
- `xo debug` on Windows arm64 (decision 0253, task #634): launching, attaching, breakpoints, stepping, locals, backtraces and tasks work natively, as on Windows amd64. Before, the debugger there read the amd64 register layout and could not walk the stack.
- LLVM backend, opt in (`XO_SEPCOMP_LLVM=1`, decision 0738, task #607): on Linux two runtime paths every program runs are the whole program's code again. The read of a thread's table was 11 instructions for 5 (std's objects were compiled as position independent code), and the budget check at each loop head went through one more call (the compiler's own inline choice was lost between two of std's modules). Measured on a shared linux/arm64 host against the whole program: bench/perf ctx defer 1.32 to about 1.05, ctx budget 1.16 to 1.00, text cut 1.34 to 1.28, fault isolate 1.26 to 1.19.
- Fix (LLVM backend, `XO_SEPCOMP_LLVM=1`; task #607): programs that failed to link with `undefined hidden symbol: xo.dropp...llvm...` link. Their code inlined std functions that call helpers std's cached objects did not export (two of eight programs tried, among them one that formats times with named layouts).
- Fix (std/http server; task #671): a program whose scope ended right after a request to its own HTTP/2 server sometimes ran 30 s longer (about 1 run in 450 on a quiet linux/arm64 host). The server's connection parked as idle just as the server was canceled, and nothing closed it until the server's shutdown wait ran out.
- Fix (`xo bench --ab` on Linux; task #645): a side that is an xo keeps the `XO_STD` bench was started with. On Linux bench runs both sides from a tmpfs copy and set that side's `XO_STD` to the std beside the original binary, replacing yours, so an xo given another std (an edited copy) measured the installed one.
- Fix (LLVM backend, `XO_SEPCOMP_LLVM=1`; task #607): a fault under std's frames prints them as a whole program's build does. On macOS they had no file and line, and on Linux std's inlined calls were missing. The Linux half is the runtime's DWARF reader, which now reads split DWARF skeleton units (any program linked with objects compiled `-gsplit-dwarf`).
- Feature (std prelude; task #660, decision 0739): `Cmd.new_group()` starts a child in its own process group and `Child.kill_group(signal)` signals that whole group, so a `sh -c` job's own children stop with it. Not supported on Windows (an error).
- Fix (heap profile; task #658): `XO_PROF=heap XO_PROF_HEAP_RATE=1 xo build` of a large program no longer dies with SIGSEGV after writing its profile (about one run in four since 0.52.0). A sampled block freed on another thread was put on the front end's heap region with the profile's mark still in its header.
- Fix (native, LLVM backend on macOS on Intel; task #649): `xo dump` shows the program line a task waits at on darwin/amd64 (a task blocked in `Mutex.with` showed none). The stack walk checked arm64's frame pointer register instead of rbp, so it stopped at the first frame with a compact unwind entry; with that fixed, a parked fiber's walk read one word past the fiber's stack (SIGBUS), because the fiber's outermost frame did not mark its return address undefined on macOS as it does on Linux and FreeBSD.
- Fix (LLVM backend, macOS on Intel; task #650): a fault in a default (debug) build printed its report and exited 70 everywhere but on darwin/amd64, where the program died with SIGSEGV at the end of its stack. The runtime's stack walk read one word past a task's stack.
- Fix (run cache, LLVM backend on macOS; task #649): an unchanged `xo build`, `xo run` or `xo test` is a run cache hit again. Every such build missed, because the staged dSYM that dsymutil writes and the build reads to embed was recorded as one of the build's inputs. On darwin/amd64, where LLVM is the only native backend, no build was ever a hit.
- Fix (`XO_PROF=cpu` on Windows; task #646): the CPU profile takes its samples at the requested rate. It listed threads with a Toolhelp snapshot of the whole system, about 100 ms per tick on a busy 32 core host, so a 10 ms profile took 2 to 6 samples where it should take about 35; it now lists only the process's threads (NtGetNextThread).
- LLVM backend, opt in (`XO_SEPCOMP_LLVM=1`, decision 0738, task #607): on Linux the program's own code now inlines std's small functions, taken from bitcode kept beside std's cached objects. A call into std was always a call before: atomic add ran 1.47 times the whole program's time and now runs the same.
- `XO_TRACE` (decision 0240; task #635): the execution trace now records on windows/amd64, windows/arm64, freebsd/amd64 and freebsd/arm64. Before, those targets printed `XO_TRACE is not supported on this target yet` and wrote nothing.

- Fix (LLVM backend, `XO_SEPCOMP_LLVM=1`; task #607): std's cached objects are the same from one build to the next. They depended on the build directory's random name, and about one build in three gave fault reports whose traceback named every frame `?`.
- Linux release archives (linux/arm64, linux/amd64) now ship std/sqlite's prebuilt object, so a std/sqlite program's first build no longer compiles sqlite3.c with the host's C compiler (task #622).
- Fix (std/sqlite, windows; task #621): SQLite's math functions (`sqrt`, `pow`, `ln`, `acos` and the rest) link and run on windows/amd64 and windows/arm64, which link no C runtime; Xo's runtime now defines the C math functions they call. The release's prebuilt sqlite objects are recut for every target.
- Fix (`xo test --since`; task #605): a bare `--since` followed by a directory leaves it a directory; on Windows `xo test --since C:\x` kept the `\` and ran every test instead of the ones the change reaches.
- Fix (windows/arm64, LLVM backend; task #605): a program built with `--backend=llvm` on windows/arm64 links again; the runtime named the asynchronous preemption stub `xo_async_stub`, which only the arm64 backend defined (lld-link: undefined symbol: xo_async_stub).
- LLVM backend, opt in (decision 0738, task #607): with `XO_SEPCOMP_LLVM=1`, `xo build --backend=llvm` and `xo run --backend=llvm` compile only the program's own code and link std from objects built once into the cache. A program using HTTP or TLS spends under a second in clang where it spent 25 to 37 s; the first build makes the objects (about 100 s). The binaries are 0.2 to 3 MB larger on Linux (std's line tables; the rest of its debug information stays in the cache) and nothing is inlined from std into the program yet: on Linux the programs ran 1.06 times as long over 71 workloads (up to 1.5 on one), so it is for build time, off by default, and `xo bench` refuses to run with the variable set; `--release` is unchanged.
- Fix (wasm32; task #616): reading a file named with a trailing separator (`"a.txt/"`) fails with `FsErr.NotDir`, as on native targets; the WASI hosts opened it as the file.
- Fix (macOS, `xo build --race`; task #608): building the same program again into another directory puts the ThreadSanitizer runtime beside that binary too. A cached build copied only the executable, which then ran only while the toolchain stayed where it was.
- std/sqlite (xw decision 251): SQLite is compiled with FTS5 full text search (`USING fts5`, `bm25()`), the percentile aggregates (`median`, `percentile_cont`, ...) and the math functions (`floor`, `pow`, ...) on every target.
- Fix (windows/amd64; task #597): a program built against std's store (the default after the first build) writes the Win64 thunks of platform calls made only through std functions the store leaves out, as weak definitions; every program using `os.secrets` Dpapi failed to link with an undefined `xo_w64_CryptProtectData`.
- `xo debug` (bug fix, task #603): variables of a loop the compiler split for register allocation show their values again; on linux/amd64 a loop counter showed `<optimized out>` and a running sum its value from before the loop.
- Fix (std/sqlite): an INTEGER in a column declared `BOOLEAN` reads as a Boolean (above 0 is true), as mattn/go-sqlite3 does, so `Row.bool` reads it; it failed with "expected a boolean, found an integer".
- Fix (std fs; task #597): a sub Fs (`os.fs.sub(dir)`) keeps a trailing separator, so reading `"a.txt/"` is not found, as for `os.fs`; it read the file a.txt. The Go backend (`--backend=go`) has the same fix (task #629).
- Fix (windows/amd64; task #597): a program whose runtime helper (an aggregate drop or equality helper) has a frame over 4 KiB no longer segfaults: helper frames probe the stack page by page, as function frames did.
- Fix (xo debug, amd64; task #597): frames, breakpoints and `tasks` name a function the devirtualization pass copied by its source name (`main.worker`), not `main.worker#once`, as on arm64.
- Fix (Go backend; task #580): a float literal multiplied, added or subtracted with an integer literal converted to Float (`1e308 * Float(12)`) no longer fails `xo build --backend=go` with "constant 1.2e+309 of type float64 overflows float64 ... a code generator bug"; the result is `+Inf`, as on the arm64 and LLVM backends.
- Faster LLVM builds of very large functions (tasks #586, #590): `xo build --backend=llvm` of a program with a long function (hundreds of checked statements in a row) no longer spends minutes in clang; a 1,500 statement function went from 108 s to 4 s on an M-series Mac. Optimized LLVM builds now compile with LLVM's InstCombine code sinking off. Debug information is unchanged; run time over 71 benchmark workloads changed by 0.2% (the largest single cost 6%, `bench/results/llvm-code-sinking-2026-11-21.md`).
- Fix (build cache; task #584): a warm build no longer builds a function from source every time when one of its closures calls a generic instance made after that function's body (seen as "the module check cache skipped 1 module(s) a body of which was built from source" on grpc programs since the #573/#574 fix).
- Fix (build cache; tasks #573, #574): two more cases of "the front end cache entry ... did not replay" followed by a second build are gone: a closure of std/http's Server.serve reading `Chan[()]` (a websocket program built after another one), and a closure of std/tls's server reading a generic `list_map` instance (a TLS program built after another one). The output was right in both; only the warning and the second build go away.
## v0.55.0 (2026-11-20)
The release in which every std module is Proven (96 of 96 on features, tests
and performance, decision 0726), from 0.51.1: 0.52, 0.53 and 0.54 were
internal toolchain versions. The release notes (the GitHub release) group these
entries; the breaking changes come first, each with its migration.

- Fix (build, JSON; task #566): a std type's own JSON form (time.Date, uuid.Uuid, sql.Numeric, big.BigInt, big.BigFloat, big.BigRat) is kept when a separately compiled build reads std's declarations from its cached record. Such a build, any build after the first on a machine, decoded and encoded these types field by field: a Date in a request body was "expected object", and its range checks were skipped for the object form. No release had it: the types got their forms on 2026-11-16, after 0.51.1.
- Fix (build cache; task #557): a build no longer prints "the front end cache entry ... (closure grpc.serve_call.fnN ...: its entry missed: read xo.droplist[...]) did not replay" and builds twice, when a program using std/grpc is built after another one whose earlier code had made the same list drop function. The output was right; only the warning and the second build go away.
- Fix (`--race`; task #558): `xo build|run|test --race` of a program that compiles `use c` sources builds with the LLVM backend (clang compiles the C with ThreadSanitizer). With a release's race runtime installed it stopped at "--ld=macho links no C sources ... link with cc" on Linux and "--race on the arm64 backend links with Xo's linker" on macOS. Such a build needs clang; programs using only std/sqlite's prebuilt object still build natively.
- Fix (std/mime, wasm; task #559): `decode_header` on a header of many encoded words is linear under `--backend=wasm`; it re-sliced the rest of the header per word, and a wasm Str slice copies, so 200,000 words took over a minute.
- Fix (release, Windows; task #244, the owner's 0.51.1 evaluation, bug 24): the windows archives ship std/sqlite's prebuilt object, so a windows/amd64 program using std/sqlite builds with no C compiler, as the 0.44.0 notes said. Releases through 0.51.1 shipped none (`xo: clang: executable file not found`): scripts/release.sh now stops when it cannot build the object and scripts/release-verify.sh fails a windows archive without it. Each prebuilt SQLite object in a release has a build record beside it (`lib/xo/sqlite/PLATFORM/sqlite.o.build`, `sqlite.obj.build` on Windows): the SQLite version, the compiler, and for Windows the SDK and MSVC versions.
- Fix (Windows; task #244, the owner's 0.51.1 evaluation, bug 23): `xo build --lib=shared` with no `--targets` on a Windows host builds the host's DLL, with its header, import library and PDB. It failed with `prog-windows.0.s: not an x86-64 or ARM64 COFF object`; only `--targets=windows/amd64` built one.
- std/yaml (task #239, xw decision #224): `to_json` escapes `<`, `>`, `&`, U+2028 and U+2029 in strings (`\u003c` and so on), as json.Marshal and std/json's default writer; JSON consumers see the same text, byte comparisons against the old output change.
- Fix (`xo fix`; task #537): `xo fix ./...` at a workspace's root checks one member module at a time, as `xo check ./...` does (decision 0513); it held one checker for every member, and on a workspace of 673 modules peaked at 17 to 20 GB (1.3 GB now, 58 s). `xo fix --vet=CODES ./...` still checks the workspace in one checker.
- Fix (debug info, native backends; task #243, the owner's 0.51.1 evaluation): a `var` whose later values the compiler optimized away (a loop it folded) no longer shows its first value in `xo debug` and fault reports: `var t = 0` showed `t = 0` after the loop, where t was 10. It shows as optimized out; a variable that is never assigned again still shows its literal.
- Go backend (task #540): a `BytesBuilder.put(at, data)` out of range faults with the same text as the native backends, `BytesBuilder.put: 3..5 outside the builder's 4 bytes` (was `the range is outside the builder`).
- std/htmlparse (task #240, b49): `parse_fragment` in an svg or math context no longer hangs on `</html><template><d></template><r>`. It now returns Go's errors where x/net/html recovers a panic: an index error for an empty template stack, and a nil dereference for text after `</html>`.
- std/htmltok (task #240, b51): a tag with many attributes drops duplicates in linear time (40,000 attributes took 13 s), as x/net/html's attrNames map does.
- std/yaml (task #239): `derive Yaml` takes `Int8` to `UInt64` fields, with yaml.v3's overflow errors; such a struct did not compile.
- std/yaml (task #239, xw decision #222): decode errors spell the target type as Xo does (`into Int`, `into Str`, `into Duration`; were Go's `int`, `string`, `time.Duration`). Breaking for code that matches those messages: match the Xo names.
- std/yaml (task #239, b39, b40): `decode_all` reports a document's type error before a later syntax error and keeps anchors for the rest of the stream, as yaml.v3's Decoder; a Duration field reads `!custom 1s` as its text.
- std/yaml (task #239, xw decision #221): `to_json` writes an integer past Int that fits uint64 (`9223372036854775808`, `0xFFFFFFFFFFFFFFFF`) as its exact digits, as yaml.v3 with json.Marshal (was a rounded float); `!!float 9223372036854775808` is yaml.v3's resolve error.
- std/yaml (task #239): input starting with a UTF-8 BOM decoded only its first line (later lines and their syntax errors were dropped); it now reads as yaml.v3 does.
- std/yaml (task #239, b39, b40): `!!float 017` and `!!float 0x1F` decode as yaml.v3's 15 and 31 (were 17 and a string); `to_json`'s error for an infinity or NaN names it as Go's json.Marshal does (`+Inf`, `NaN`).
- std/yaml (task #239, b38): a merge key whose alias reaches its own anchor (`inner: &a {<<: *a}`) ends the decode with yaml.v3's `anchor 'a' value contains itself`. It no longer overflows the stack.
- Perf (native runtime; tasks #508, #511): a fault's unwind scans a frame's call site table without a call per number (unwind.xo landing_uleb decodes the uleb128 entries itself; each entry was four calls through read_val and uleb). bench/perf/fault on linux/arm64, instructions: defer 942M to 844M in the default build and 1,594M to 1,184M in a whole program build, owned 576M to 549M, isolate 313M to 311M.
- Startup (Go backend; task #516): a program that uses std/crypto but not std/x509 no longer links Go's crypto/x509: std/rt carries its own port of crypto/x509's key encodings (PKCS #1, PKCS #8, SEC 1, PKIX), with the same results and error texts (a std/crypto program 16,976 bytes smaller on darwin/arm64).
- Perf (std/ui; task #500): a live socket notice that comes while the page's own sync is in flight is noted rather than synced for; the page syncs again after the reply only when the notice named a newer version, so an action makes one sync request instead of two.
- Fix (xo def, doc, refs; task #506): a name not found where a `use go` package has no current binding again says the check stopped and names the package (`use go without a current binding of net/url ...`); since task #477 it answered only "no declaration named".
- Fix (windows/arm64, native backend; task #505): a function's Float constants are emitted after its `.seh_endproc`, not inside the unwind range, where their alignment left clang's assembler unable to compute the function's length ("Failed to evaluate function length in SEH unwind info", a `--as=cc` build; since 553a8b9bd).
- Fix (std/http, wasm; task #492): `Client.with_idle_pings` now pings idle HTTP/2 connections on wasip2 too (the pinger was not started there, and its PING exchange faulted on `rt.fn_addr`), so a dead pooled connection leaves the pool before the next request picks it.
- Startup (Go backend; task #472): a program that does not use std/http no longer links Go's net/http, one that does not use std/tls no longer links crypto/tls, and one that does not use std/crypto (or a module using it, such as std/sql) no longer links crypto/x509, so their package init no longer runs at its start (task #429 measured about 0.08, 0.06 and 0.04 ms of startup on linux/arm64 for the three imports).
- Perf (x86-64 backend; decision 0724, task #481): loop_split runs on x86-64 too: a loop without calls (or the call free paths of a loop with a rare call) in a function that calls gets its own names for the values it reads and carries, so they stay in registers inside it instead of in stack slots; a value that still has no register inside the loop is left unsplit. bench/perf/brotli enc11 on linux/amd64: 1.054 of Go before, 1.033 after (30 interleaved rounds). `XO_PASSES=-loop_split` turns it off.
- Perf (Go backend, `use go`; task #491): a Bytes passed to a Go function that only reads it (rt.GoBytesView) is made a []byte from its three words, without unsafe.Slice's three tests at every call (6 instructions a call: bench/perf/gobridge's bytes loop).
- Fix (arm64 and x86-64 backends; task #490): cond_inc leaves `if c { k += 1 }` a branch when c tests a value a path gives as a constant (a derived order's -1, 0 or 1 tested `< 0`, `if a < b { n += 1 }` on structs): as a 0 or 1 to add, every path set the constant, joined, compared, and set a byte (test/codegen/strs count_desc3 on amd64, failing since b14bfe6b0). test/codegen/randblock's amd64 patterns name the instructions of the Go port of the ChaCha8 refill (1a40dc9d7: pshufd, no punpckhqdq).
- Fix (`--race`; task #437): the runtime's own releases of a handle (a task's, a stopping channel's, an HTTP/2 stream's) tell ThreadSanitizer their order, as generated code's do, so a handle the runtime frees on one thread after another thread read its count is no longer reported as a data race (a false report: internal/llvm TestRaceOrphanScope in 9 of 34 gate runs).
- Fix (std/http, wasm; task #492): programs serving HTTP build for wasip1 and wasip2 again; since 745cbde2b (unreleased) the HTTP/2 pump reached the native fiber switch there ("does not support the call `rt.stack_switch`").
- Fix (native; task #474): Client.with_idle_pings closes an HTTP/2 connection whose idle PING failed, as Go does, instead of pooling it due at once, where the pinger took it again and again in a busy loop and left other idle connections unpinged.
- Fix (xo def, doc, symbols; task #477): a directory below --dir with a `use go` whose binding is missing (std/evidence/go/stress under std) leaves that package's names unresolved instead of stopping the lookup; `xo def Router --dir=std` said "the check stopped before resolving names".
- Fix (std/http; task #238): the Router picks a route of the request's method first, then a `GET` route for `HEAD`, then one of any method, as Go's ServeMux; a route of any method with more literal segments, or registered first, won before (`/a` answered a `GET /a` request). A request target `*` is 400 (it was a 307 to `/*`).
- Breaking (std/http; task #238): `Router.handle`, `handle_stream` and `mount` fault on a route that conflicts with one registered before, as Go's ServeMux panics: a duplicate pattern, or two that each match some requests with neither more specific (`GET /` with `/any/{v}`). A program registering such a pair faults at startup: drop the duplicate, or give the routes methods or paths the message says are disjoint.
- Fix (std/http; task #238): `Router.handle` and `handle_stream` fault on a pattern Go's ServeMux refuses (an empty pattern, `{p...}` not last, a duplicate wildcard name, a bad method, a host pattern, `GET /a//b`), with Go's reason. They registered it before, so `""` matched every path. A program registering such a pattern now faults at startup: fix the pattern as the message says.
- Fix (std/http, security; task #238): the Router matches the escaped request path and unescapes each segment once, as Go's ServeMux. It matched the decoded path and unescaped it again, so `/admin%2Fx` reached a `GET /admin/{p...}` route and `/%2561dmin/x` reached `/admin/x`. A route parameter holding `%2F` is now `/` inside one segment, and a request whose raw path has `%2F` where a route has `/` is 404.
- Fix (std/http, security; task #238): over HTTP/2 the server's Request now has the :path's raw path, so the Router matches `/a%2Fb` as one segment there too (it matched `GET /a/b`); the server picks a handle_stream route on the same escaped path the Router dispatches on (a `POST /up/a%2Fb` to a plain `POST /up/{f}` beside a streaming `POST /up/a/b` reached its handler with an empty body).
- Fix (native; task #474): an HTTP/2 request made while Client.with_idle_pings' PING is out on its connection waits for that connection and reuses it, as Go does, instead of dialing a second one.
- Perf (Go backend; task #467): `.bytes()` on a plain string literal of 32 bytes or more (or on a `let` bound to one) reads one package level copy on a 32-byte boundary (rt.AlignedBytes), made once at init, so Go's vector byte searches run no partial head block; bench/perf/gobridge bytes 50000000 on linux/arm64 host 1: wall 135.1 to 113.4 ms (`xo bench --ab`, B/A 0.839).
- Perf (Go backend; task #429): a program that does not reach std/template, std/xml, std/archive or std/gif is built without their std/rt Go (build tag `xo_no_M`, std/go_optional.txt), so Go's html/template, encoding/xml, archive and image/gif packages are not linked and their init does not run at startup.
- Fixed (compiler; tasks #476, #471): a build with the caches on could place two Map helper functions in the other order than a build without them (same code, a different file), so `xo build` was not reproducible across cache states: always for some programs edited and built again, and about one cold build in 150 of programs using std/sql. A front end cache entry now records the helpers a Map operation needs in the order a fresh build makes them. The front end cache is rebuilt once (version v20).
- Fixed (compiler; task #469): wrong output from generic functions instantiated with two types of one runtime form (Str and Bytes, or Int, Duration and Time). Their instances shared one symbol, so `json.encode_str("aé")` returned `"YcOp"` (std's Bytes instance, base64) in programs linked against std's store since 19e3f5961, and a function value such as `let f: fn(Int) -> Str = show` could call the Duration instance. Instances are now named by the type arguments as written.
- Fix (Go backend; task #429): `Str.clone()` and `Bytes.clone()` copy into a buffer of their own, as on native targets; they returned their argument, so a clone of a slice kept the whole source alive.
- Fix (xo symbols): a NAME pattern that matches no declaration exits 1 with "no declaration matches NAME", as xo def, refs and doc do (decision 0261); it exited 0 with nothing printed. Found by the new CLI class guard, cmd/xo TestCLIMatrix (task #361), which runs 15 subcommands from a subdirectory, from outside the module, with absolute paths, a stale PWD, an unreadable file and a C:\ path, and checks the exit code and that no file changed.
- Perf (Go backend; task #429): a `match` whose arms are all Str or Int literals (or-patterns of them) and an optional `_`, with no guard, is a Go `switch` on the subject, which Go compiles to a length and binary search dispatch, in place of a chain of `==` tests; a value an earlier arm lists is dropped, as the chain never reached it. Output is unchanged.
- Fix (std/http): a duplex HTTP/2 request body over TLS written by another task no longer races the client's TLS state (two threads saved it and released one buffer twice; task #464).
- Fix (std/http): a duplex HTTP/2 request body written by another task no longer races the client's read deadline (a data race ThreadSanitizer found in the wake added for task #293; task #456).
- Fix (arm64 backend, windows/arm64; task #465): a build for windows/arm64 no longer fails with "arm64 backend: internal: no free register for a spilled operand" (std/amqp's st_begin did since call_saves, fc8c0a611). A value saved around calls no longer takes a caller-saved register over an instruction that needs such registers for itself (the reference count decrement there writes x15 and x17) once two would not be left.
- Fix (std/udp, net): a port with a sign reads as Go's net reads it: `"127.0.0.1:+0"` and `":-0"` are port 0 and `"+53"` is port 53 (they were errors), and `"-53"` is an invalid port (task #460).
- Changed (compiler, arm64 and x86-64; task #457): an index `xs[a + i + k]` keeps neither its bounds check nor its adds' overflow checks when a and i are never negative, a branch bounds i + k by n, and n is clamped to the room past a (`n.min(xs.len() - a)`); a loop counter bounded that way loses the overflow check of `m + 4` and `m += 1` too, and branch facts now hold past `a && b` and `a || b`. std/brotli's match length loop goes from 12 instructions a byte compared to 3; bench/perf/brotli enc11 4.20% and enc6 9.46% fewer instructions (callgrind, linux/arm64), with times within noise (`xo bench --ab`, host 1: enc11 1.002, 0.988 to 1.019).
- Tooling: `xo dev bisect-pass --self=TOP DIR` bisects the optional passes of xo's own build, for a miscompile inside an xo the native backend built (each step builds TOP's compiler/xo with a pass prefix and that xo builds and runs DIR); `--ref=want` compares with DIR's want.txt, and `--out` saves each attempt so a stopped run resumes. `scripts/bisect-pass-self.sh` runs it on a host through `amd64-run.sh REV NAME script`.
- Tooling: `xo dev bisect-pass DIR` names the first pass a run needs when every optional pass on matches the reference and every pass off does not (code relying on a pass, #461), where it said "no divergence" before.
- Perf (std/ui): a wasm client syncs with `?model=1&view=0` once its module has loaded and renders the reply's model itself, so the server no longer renders the view for it (an add's reply at 200 todos in examples/ui-todo: 32,673 B to 4,350 B); a render that fails asks for the server's view again. Older pages keep working: the server renders unless asked not to.
- Changed (compiler, arm64 and x86-64): a conditional count, `if c { k += 1 }`, adds the condition as a 0 or 1 (`cset` and a checked `adds`; setcc and add on x86-64) instead of branching around the add, as Go does with CSINC; the overflow fault is unchanged and happens only when the condition holds, and the add is unchecked where the loop's bounds prove k + 1 fits. A count under two compares, `if a && b { k += 1 }`, makes both as 0 or 1 and adds their `and` (task #446). `XO_PASSES=-cond_inc` keeps the branches.
- Performance (std/random, x86-64): the ChaCha8 generator behind `os.rand` and std/random runs Go's four-block vertical kernel: bare words take 0.663 of the time on linux/amd64 (bench/perf/random draw, `xo bench --ab`); the words are unchanged.
- Changed (compiler, arm64 and x86-64): a loop whose only calls are on the way to a fault (an inlined bounds check's message, as in `BytesBuilder.at`) gets its invariants moved out of the loop like one without calls, and two inlined copies of the same invariant share one register: a loop reading a builder through `.at` makes its length and data address once. Code only on the way to a fault is laid out and register allocated as cold code (pass `fault_cold`, off with `XO_PASSES=-fault_cold`), and loop_split's size and exit limits count only hot code, so such a loop keeps its values in registers (task #450).
- Fixed (std/task): when the task running a `Once`'s function is cancelled, the first task waiting on it runs the function next (it was whichever waiter the schedule ran first).
- Fixed (compiler): an element read after `rt.list_swap` or `rt.list_swap2` in a function with cleanups is read again, not merged by cse with the same read before the swap (since 420460f6e a cross-list Str swap left `ys[1]` holding its old element; test/codegen/swapcse).
- Added (std/cbor): `cbor.diagnose(data)`, fxamacker's Diagnose: the diagnostic notation read from the bytes, so indefinite lengths keep their marks (`[_ 1, 2]`, `(_ h'01', h'02')`, `''_`).
- Fixed (std/htmltok, std/htmlparse): `&nLt;` and `&nGt;` unescape to their two code points (`\u226A\u20D2`, `\u226B\u20D2`), as golang.org/x/net/html v0.62.0 does; they stayed as written.
- Fixed (std/yaml): `parse` of an alias inside its own anchor (`a: &a\n  b: *a`) no longer overflows the stack (the alias's `alias` is None, as a Node cannot contain itself); `to_json` of a sequence or mapping key ends with yaml.v3's `invalid map key: ...`; `encode_node` names the unexpected event (`but got document end`, not `but got 4`). Found by Go's yaml.v3 tables (task #403).
- Added (std/toml): TOML 1.1 documents, as go-toml v2.4.3 reads them: times without seconds (`07:32` is `07:32:00`), the `\e` and `\xHH` string escapes, and inline tables over several lines with comments and a trailing comma; these were errors before. Bare keys stay ASCII.
- Fixed (std/cookiejar): a host that is not ASCII is keyed by its punycode as Go does: a cookie set by `http://www.bücher.test` is sent to it and to `www.xn--bcher-kva.test` (it was ignored).
- Fixed (std/timego): `MST` in a layout writes the zone's abbreviation (`PST`), as Go does, not its name (`America/Los_Angeles`); `parse` reads `PDT` in February with the zone's PDT offset and `GMT-8` with the wall clock as the instant, as Go's ParseInLocation does.
- Fixed (std/template): `call` of a piped non-function names the value as Go does: `{{1 | call}}` fails with "non-function <int Value> of type int", not "non-function 1".
- Perf (std/random; task #87): `random.normal` computes the draw's sign and magnitude without a branch (a random bit, mispredicted half the time); values unchanged. bench/perf/random normal 0.782 (0.774 to 0.798) of the time (`xo bench --ab`, host 1), linux/amd64 1.76x to 1.38x of Go.
- Perf (compiler, arm64 and x86-64; task #87): a Float divided by a constant power of two whose reciprocal is normal (`x / 9007199254740992.0`, `x / -4.0`) is multiplied by the reciprocal (fmul, mulsd), the same bits for every x, as Go and LLVM do; other divisors keep fdiv (golden fdiv_pow2, codegen test fdivpow2).
- Perf (compiler, arm64 and x86-64; task #87): `Int(f)` of a Float converts with fcvtzs (cvttsd2si) after its two range tests, with no round-toward-zero instruction first (the conversion truncates itself; NaN and out of range values fault as before, golden float_int_edges): bench/perf/random zipf 0.86% fewer instructions (callgrind, linux/arm64).
- Fix (std/json, native): `-0` into a `UInt8`, `UInt16` or `UInt32` is refused, as Go and the Go backend; it decoded as 0.
- Breaking: std/json: a Map key (or `json.Value` object key) in a `DecodeErr` path is written `["KEY"]`, quoted, not `.KEY` raw, so a peer's key cannot forge a log line (decision 0725); match on the new form. `decode_go` names a field under a Map as Go does (`T.m`).
- Perf (std/big, native backends; task #241): `big.parse` in base 2, 4, 8, 16 or 32 is linear in the digits (it was quadratic: 800,000 hex digits took 2.6 s; 16,000,000 now parse in well under a second).
- Fix (std/time; task #241): `Civil.format` prints a year from -1 to -999 with four digits (`-0001`, as Go), and `{zone}` of an offset from -59 to -1 seconds is `+0000` (it was `-0000`).
- Fix (std/big, native backends; task #241): `big.parse_float` of a number whose exponent is out of range followed by other text (`"1e812830353317p5"`) reports "exponent overflow", as Go.
- Perf (compiler, arm64; task #438, decision 0724): loop_split also splits a loop that calls on some paths, on the blocks its header reaches without a call, so a rare call no longer keeps the common path's values in stack slots; bench/perf/brotli enc11 4.46% fewer instructions (callgrind, linux/arm64).
- Perf (compiler, arm64; task #426, decision 0724): an inner loop with no call in a function of at most 2000 instructions, where the first register allocation left a value it uses in a stack slot, gets new names for the values it carries, copied on its edges, and the function is allocated again, so the loop keeps them in registers; bench/perf/brotli enc11 0.19% fewer instructions (callgrind, linux/arm64), wall time within noise (`xo bench --ab`, host 1); `XO_PASSES=-loop_split` turns it off.
- Perf (compiler, arm64; task #428): the length of a List field of a struct or tuple parameter that the function indexes (`q.dc[i]`) is loaded once at entry, as a List parameter's is, instead of at every index in a loop; bench/perf/brotli enc11 0.025% and enc6 0.019% fewer instructions (callgrind, linux/arm64). Codegen test test/codegen/fieldlens.
- Perf (std/image; task #271): `Image.draw` of an RGBA image over an RGBA one computes the two pixels of each store written out: bench/perf/image over 15% fewer instructions on the Mac, 0.960 of Go on the linux/amd64 host (was 1.069).
- Perf (compiler, native backends; task #271): `BytesBuilder.put_be` and `put_le` of 4 bytes (a constant width) are their range check and one 32 bit store in line, as for 8 bytes; the fault is unchanged.
- Fix (std prelude; task #237): off Windows a `\` in a sub `Fs` path is a character of the name, not a separator: `back\slash.txt` can be read, and `a.txt\` no longer reads `a.txt`
- Fix (std/http; task #237): `file_server` answers `403 Forbidden` for a directory it may not read, as Go's FileServer (it was 500 "Error reading directory")
- Security (std prelude, native backends; task #237): an `Fs` path or symlink target holding a NUL byte is refused with `FsErr.Io(path, "invalid argument")`, as on the Go backend; the OS cut the path at the NUL, so `..\0` escaped a sub `Fs` and `a.txt\0.png` read `a.txt`
- Perf (compiler, arm64; task #430): a `List[Float32]` element load keeps its single-precision register for the Float32 operations and stores that read it, instead of widening to double at the load and narrowing back at each operation and store (`ldr s; fcvt d, s; fcvt s, d`); a Float32 result stored to a list is stored from its single register too. The bits are unchanged (decision 0361). bench/perf/brotli enc11 0.70% fewer instructions (callgrind, linux/arm64), enc6 unchanged. Codegen test test/codegen/f32elems, golden f32_elem_ops.
- Perf (compiler, arm64, x86-64 and LLVM; task #427): a `let` bound to a list constant (`let dci = Z_DC_INDEX`) is the constant itself: its reads at an index known only at run time load from the elements kept as data, as `Z_DC_INDEX[j]` does, with no first use check, and a loop bound below the list's length drops the bounds check; its other uses read the constant where they are. bench/perf/brotli enc11 2.1% fewer instructions (callgrind, linux/arm64), enc6 unchanged.
- Perf (compiler, native backends; task #271): `BytesBuilder.put_be` and `put_le` of 8 bytes (a constant width) are their range check and one store in line, not two calls into the runtime; the fault is unchanged. bench/perf/image gray 0.261 (0.245 to 0.276) and NRGBA Src 0.482 (0.476 to 0.486) of the time (`xo bench --ab`, host 1); this undoes the gray regression from the in place draws (1.842 of the time before them).
- Perf (native runtime, llrt; task #419): a task from a spawn site whose runs average under 20 us is timed on every 8th run instead of every run, since the clock read is a vDSO call of about 140 ns on linux/amd64; bench/perf/task map 0.941 (0.935 to 0.944) of the wall time (`xo bench --ab`, linux/amd64). The new `XO_RTSTATS` counter `site_timed` counts the timed runs.
- Perf (std/task; task #419): `task.map_concurrent` runs min(limit, n) tasks that take the items in turn instead of a task per item; results, errors and the limit are as before. bench/perf/task map 0.305 (0.303 to 0.311) of the wall time on linux/amd64 and 0.337 (0.253 to 0.462) on linux/arm64 (`xo bench --ab`).
- Perf (compiler, arm64; task #87): a negative Float literal is the negated constant itself, loaded once, instead of a load and an `fneg` (-0.0 keeps its sign), and `Float.exp` converts its exponent to Float once; bench/perf/random zipf 2.0% fewer instructions (callgrind, linux/arm64), wall time unchanged (`xo bench --ab` 0.999).
- Perf (std/task; task #419): a done `Once.get` is one atomic load and no lock on native and wasm targets (the value is published by address after the first get); bench/perf/task once on linux/amd64 30.3 to 2.35 ms, Go's sync.OnceValues 2.58; a Once's Debug text is now `Once{st: <mutex>, done: <redacted>}`
- Perf (compiler, arm64, x86-64 and LLVM; task #87): reading a list constant of Int or Float literals at an index known only at run time (`TABLE[i]`) loads the element from data kept beside the code, after the same bounds check and fault as before, with no first use check; bench/perf/random exp 0.936 (0.919 to 0.946) and normal 0.912 (0.903 to 0.929) of the time (`xo bench --ab`, host 1), 31.9% and 29.0% fewer instructions (callgrind, linux/arm64). wasm reads them as before.
- Perf (Go backend runtime, std/rt; task #419): a program no longer stops its SIGQUIT, SIGINT and SIGTERM subscriptions as `main` returns (the process exits right after, and each `signal.Stop` waits on the Go runtime's signal thread); bench/perf/gobridge `none 0` (start up and exit only) 3.24 to 2.84 ms (linux/amd64, xo bench --ab, wall 0.876)
- Perf (Go backend runtime, std/rt; task #419): checked Int `+` tests the sum against its first operand by the sign of the second, which frees two registers the sign test held; bench/perf/gobridge none 15.0 to 13.0 ms, str 32.6 to 31.9 ms, bytes 28.3 to 27.6 ms (10,000,000 `use go` calls, linux/amd64)
- Feature (std prelude): `BytesBuilder.put(at, data)` overwrites `at..at + data.len()` with `data` in place (Go's `copy(b[at:], data)`); a range outside `len()` faults (decision 0722, amended)
- Perf (std/image): `draw` with `Op.Src` onto an RGBA image writes its pixels in place instead of a new buffer per call (bench/perf/image copy: 0.216 of the time, `xo bench --ab` on linux/arm64)
- Perf (std prelude): `List.sort` on a `List[Str]`, `sort_in_place` on a `List[Int]`, `List.concat` of 64 or more Ints, and a `map` to the element's own type leave the caller's lists and the result owned alone; they were marked shared, so every later write to them took the out of line copy-on-write check
- Perf (std prelude): `List.filled(n, x)` with 64 or more elements of UInt8, Int or UInt32 returns a list its caller owns alone; it was marked shared, so every later write took the out of line copy-on-write check (bench/perf/brotli enc1: 0.835 of the time, `xo bench --ab` on linux/arm64)
- Perf (std/task; task #419): a done `Once.get` copies out only its value, not the whole state; 20,000,000 gets on the Mac 0.19 to 0.14 s
- Perf (native runtime; task #419): a shielded defer's 5 s limit (XO-F005) is timed on Linux's coarse monotonic clock off arm64, where two full clock reads per defer were three quarters of std/task's Semaphore.with on linux/amd64: bench/perf/task sem 96.8 to 31.3 ms (Go 56.1), map 146 to 139.
- Fix (wasm): deferred code that runs longer than 5 seconds now faults with XO-F005 on wasm targets too, as on the native and Go backends (the wasm runtime never checked the limit).
- Perf (compiler, arm64; task #418): a small function that updates a `var` List parameter's elements in place (`d[i] = d[j]`) is inlined like one without landing pads, at calls that hold counted values too; std/brotli's gs_swap and add_match are inlined in more loops (bench/perf/brotli enc1 0.85% fewer instructions, callgrind, linux/arm64)
- Fix (runtime, native targets; task #416, decision 0723): a program whose `main` is still running 1 s after the stop cancel (the grace period's end or a second SIGINT or SIGTERM) exits with status 130, its output flushed; a CPU loop that got one SIGTERM ran on forever before. Under `testing.run_main` nothing changes. Cleanup after the cancel that needs longer than 1 s now has to finish within it (a shielded `defer` too, whose own limit is 5 s).
- Perf (runtime, native; task #87): `Rand.int(Int.min, Int.max)`, the whole word std/random's normal and exp draw, inlines to the worker buffer's read; every other range is a call as before (bench/perf/random exp 20.2% and normal 18.6% fewer instructions, callgrind, linux/arm64; wall 0.941 and 0.968 of before, xo bench --ab)
- Feature (std prelude; decision 0722): `Bytes.into_builder()` turns a Bytes no other value holds into a BytesBuilder without a copy (a shared Bytes, a slice or a mapped file is copied; the Go backend always copies), and BytesBuilder gains `at(i)`, `get_le(at, n)` and `get_be(at, n)` to read back what it holds
- Fix (runtime, Linux; task #355): under the default XO_THP=dense the idle pass's page blocks given back now also turn their chunk's huge pages off, and a used up chunk is no longer advised MADV_HUGEPAGE again (which undid that advice on memory the sweep had given back); khugepaged no longer makes the memory resident again, so an idle program's resident set stays down (TestRuntimeHeapIdleTHP on linux/amd64: 9.4 MB over its start after 150 s idle before, 0.2 MB after)
- Fix (runtime, Linux; task #355): under the default XO_THP=dense a thread's heap no longer gives up its reserved second half for a pooled run, and no longer advises huge pages over memory other chunks gave back; (grpcreflect's 60 minute stress grew 7 to 10% with 16 to 22 chunks before; the 4% and 16 chunks once given here were a run with dense's halves off, not this fix, which grew 6% on one host and 14% on another)
- Perf (std/brotli; task #271): the encoder reads an 8-byte little endian word with one load (internal.le_word) where the arm64 backend made eight checked byte loads; quality 1 encodes take about a fifth less time (bench/perf/brotli enc1: `xo bench --ab` on linux/arm64 host 1, 0.783 of the time; enc6 0.965)
- Perf (compiler, arm64; task #417): an Or of the bytes of one Bytes value at consecutive indices, each shifted to its place in a little endian word (`Int(b[i]) | Int(b[i + 1]) << 8 | ...`, 2, 4 or 8 bytes), is one ldrh or ldr with two bounds compares; a fault names the same byte and position as before. std/binary get_u16_le to get_u64_le and std/brotli's ld32 use it: bench/perf/brotli enc1 runs 2.55% fewer instructions (788.6M to 768.5M, callgrind, linux/arm64) (callgrind, linux/arm64)
- Perf (compiler, arm64; task #454): the little endian byte Or of task #417 also loads from a List[UInt8] (`Int(l[i]) | Int(l[i + 1]) << 8 | ...`, the indices `i + k` as well as `i`), one ldrh or ldr with two bounds compares; a fault names the same byte, position and overflow as before. bench/perf/brotli runs 4.87% fewer instructions at enc6 and 2.90% at enc1 (callgrind, linux/arm64)
- Perf (compiler; task #410): reading a list constant of compile time scalars at a constant index (`TABLE[3]`) compiles to the element itself, with no first use check or bounds check; Float.lgamma is about a quarter faster on native amd64 (bench/perf/gomath lgamma: `xo bench --ab` on the linux/amd64 host, 0.741 of the time)
- Perf (std prelude; task #407): Float.mod and Float.remainder use an exact integer loop with the same results, about twice as fast on native amd64 (bench/perf/gomath remainder: `xo bench --ab` on the linux/amd64 host, 0.478 of the time)
- Perf (std/crypto; task #87): making an AES-GCM key skips zeroing its tables and their index checks, 17% fewer instructions per key on top of task #271 (bench/perf/aead gcm_key: callgrind, and `xo bench --ab` on linux/arm64 host 1 at 0.903 of the time)
- Perf (std/crypto; task #271): making an AES-GCM key allocates its GHASH table once, about a quarter faster per key (bench/perf/aead gcm_key: `xo bench --ab` on linux/arm64 host 1, 0.695 of the time).
- Perf (compiler, arm64 native backend; task #87): a Float constant is one `ldr d, label` load from the function's constants, as Go and LLVM do, instead of `movz`, up to three `movk` and `fmov` through a general register. Callgrind instructions on linux/arm64: bench/perf/gomath erf -36.9%, gamma -16.7%, bench/perf/random zipf -30.2%, normal -1.4%; `xo bench --ab` on host 1: zipf 0.953 (0.936 to 0.961), gamma 0.978 (0.966 to 0.996), both under 65 ms a run.
- Fix (std/image; task #271): `Image.draw` with `Op.Over` of an RGBA source whose color sample exceeds its alpha stores each sample's low 8 bits, as Go does; the excess carried into the neighbouring sample.
- Perf (std/image; task #271): RGBA Over and NRGBA Src draws into RGBA compute their pixels in the row loop, about 7% and 11% faster on the linux/amd64 host.
- Perf (std/crypto; task #271): AES-GCM on x86-64 builds its counter blocks with scalar instructions, as Go does, about 7% faster on one block messages on the linux/amd64 host.
- Perf (compiler, linux/amd64 and darwin/amd64; task #407): a Float constant is one `movsd` load from the function's constants, as Go and LLVM do, instead of `movabsq` into a general register and `movq` into the xmm register. `xo bench --ab` on the linux/amd64 host: bench/perf/gomath gamma 0.963 of the time (better), erfinv 0.512.
- Perf (std/crypto; task #271): SHA-3 and SHAKE on x86-64 absorb whole blocks inside the Keccak kernel, about 1.4 times faster on long inputs on the linux/amd64 host.
- Perf (std/crypto; task #271): ChaCha20 without Poly1305 on x86-64 with AVX2 runs eight blocks at a time, about 3.2 times faster on the linux/amd64 host.
- Perf (compiler, linux/amd64 and darwin/amd64; task #407): Floats live across a call stay in xmm registers, saved before the call and loaded after it, instead of a stack slot for their whole range (x86-64 has no callee saved xmm register), and an int to Float conversion no longer waits for its register's last writer. `xo bench --ab` on the linux/amd64 host: bench/perf/gomath remainder 0.979 of the time (better), erf 0.965; acosh runs in about 28 ms (was 85 to 102, best of 7).
- Perf (std/crypto; task #271): ChaCha20-Poly1305 seal and open of messages up to 192 bytes on x86-64 allocate only the result and run the 64 byte case as two ChaCha20 blocks, about 19% faster on the linux/amd64 host.
- Security (net; task #400): a NUL byte in a host or port given to `dial`, `listen` or `lookup_host` fails the call; on darwin and Windows the system resolver stopped at the NUL, so `"localhost\x00.invalid:80"` reached localhost (GO-2026-4971 class).
- Security (std/http; task #398): the HTTP/2 client checks the server's SETTINGS values as Go 1.26.11 does (GO-2026-4918: a bad length, ENABLE_PUSH over 1, MAX_FRAME_SIZE out of range or a window past 2^31-1 fails the connection), and a plain server closes a connection that sends nothing once its read header timeout passes (GO-2026-6089 class; before, a server with only `with_read_header_timeout` held it open).
- Feature (std/sql; task #375): `Row.civil`, `civil_opt`, `civil_bound` and `civil_bound_opt` read a timestamp, timestamptz or MySQL DATETIME of any year as a UTC `time.Civil` (decision 0614); a timestamp past Time's range (1677 to 2262, `294276-12-31`, BC years) was only readable as its text.
- Feature (std/sql, std/testing; task #397): the in memory database (`sql.memory`, `testing.fake_db`) takes `count`, `sum`, `avg`, `min` and `max` of an expression, as SQLite's; `SELECT sum(n) FROM t` was a syntax error.
- Fix (std/sql; task #397): on the in memory database `LIMIT` and `OFFSET` apply to an aggregate's one row, as SQLite's; `SELECT count(*) FROM t LIMIT 1` counted at most one row.
- Fix (std/tls, std/http; task #384): a TLS 1.3 server and client take a record before the first hello is read up to 18432 bytes, as Go's maxCiphertext (they refused one over 16640 with record_overflow).
- Security (std/tls; task #384): a TLS 1.2 CBC record is checked with Arm's DIT bit set where the CPU has it (decision 0619); on Apple cores its timing depended on the plaintext without it.
- Perf (std/crypto; task #271): AES-CBC decryption on x86-64 runs eight blocks at a time with AES-NI, about 5 times faster on the linux/amd64 host.
- Security (std/tls; task #384): a TLS 1.2 CBC record's MAC is computed and read in constant time whatever its padding (Lucky13); a CBC record's check timed the padding length before, as Go's does. Affected: 0.51.1 and earlier.
- Security (std/tls; task #384, GO-2026-4337): a server that requires a client certificate no longer resumes a session ticket sealed by a configuration without client authentication (the client skipped the certificate). Affected: 0.51.1 and earlier.
- Fix (std/tls, std/http; task #384): a TLS 1.3 server takes a client Certificate message of up to 262144 bytes, as Go; it refused one over 65536.
- Fix (std/testing; task #389): on the native backends a closed MemFs file no longer keeps its record (and an opened file its bytes) for the rest of the test; a test opening many large files used memory without bound.
- Fix (std/testing; task #389): on the native backends FakeEnv.hostname answers "test" (or the fake's HOSTNAME) and FakeProc.pid and ppid answer 1 and 0, as std/testing.xo says; they gave the real machine's and process's values.
- Security (std/tls, std/http; task #384, GO-2026-4340): a TLS 1.3 server refuses a ClientHello record that carries another handshake message after the ClientHello (unexpected_message, as Go), which it read as if under the client's handshake keys. Affected: 0.51.1 and earlier.
- Security (std/tls, std/http; task #384, GO-2025-4008): a server's "unsupported application protocols" error quotes the client's ALPN names as Go's %q (control and invalid bytes escaped); the names were put into the error text unescaped, so a client could write newlines into server logs. Affected: 0.51.1 and earlier.
- `xo test`: a native test that runs past `--timeout` fails with its task tree under the timeout's line (each task and where it waits, as `xo dump` shows): the harness sends SIGQUIT before the kill, and a test binary now answers it (task #363).
- Perf (std/crypto; task #271): AES-GCM on x86-64 reduces GHASH with two carry-less products as Go's: 16 KiB records seal and open in 0.84 of the time before.
- Perf (arm64 and x86-64 backends; task #381): a value that would be spilled across calls may now stay in a caller-saved register, stored before each call and loaded after it, when those calls weigh less than its uses (the `call_saves` pass). bench/perf/brotli enc11 runs in 0.93 of its earlier time on the Mac.
- Perf: Poly1305 (std/crypto, ChaCha20-Poly1305) adds its carries with one adc on x86-64: 0.74 of the time before, below Go's.
- Fix (std/jsonrpc; task #352): a number id past Int's range (1e19) faulted; it is read as the go-sdk reads it, through a Float and bounded to Int.min..Int.max. A message whose objects and arrays nest past 1000 levels is now a parse error, as the SDK's.
- Fix (std/regexp; task #352): a pattern past Go's program size or rune limits is the error "expression too large", at Go's thresholds; deeply nested or repeated patterns compiled here.
- Fix (xo build; task #359): a build served from the run cache (decision 0360) writes the debug information the stored build wrote: `--dsym`'s PROG.dSYM and `--debug-info=split`'s PROG.debug. A second `--dsym` build into another directory had the binary and no dSYM.
- Feature (prelude; task #383): the rest of Go's math on Float: `signbit`, `modf`, `round_to_even`, `next_after`, `remainder`, `acosh`, `asinh`, `atanh`, `erf`, `erfc`, `erfinv`, `erfcinv`, `gamma`, `lgamma`, and the type constants `Float.ln2`, `Float.ln10`, `Float.log2e`, `Float.log10e`, `Float.sqrt2`, Go's bits on every backend.
- Fix (std/cookiejar; task #352): a cookie's Max-Age past Int's nanoseconds wraps as Go's `time.Duration(MaxAge) * time.Second` (MaxInt - 1 seconds is -2s, so the cookie is deleted), and an expiry past 2262 stops at Time's end; it faulted with an integer overflow on the native backends.
- Perf (std/crypto; task #271): ChaCha20-Poly1305 on x86-64 seals and opens a 65 to 192 byte message in one vector call (key block included), 8 to 25% faster.
- Fix (std/template; task #352): a number literal in UInt64's range past Int (`18446744073709551615`, `0xFFFFFFFFFFFFFFFF`, octal, binary) parses as Go's and fails where an int is wanted (`overflows int`); it was a parse error on the native backends.
- Fix (compiler, front end cache; task #353): a one-way flag (need_conc, uses_net) that a function's declaration sets while a body is lowered is recorded with that body, so its cache entry is the same whichever program made the function first; and `XO_BACKEND_CACHE=verify` names reads of a body its entry does not record (`fe verify: unrecorded read`) and compares generic instances by key, not by their `#n` names.
- Fix (compiler, arm64 and amd64 inlining; task #380): a program whose loop pushes to a list that a function inlined after the loop retains (bench/perf/json: `enc_small(us)`) is built with inlining; the inlined module's check failed, so it was built without inlining (a warning, or an error with XO_INLINE_STRICT=1).
- Fix (std/sql; task #90): a MySQL VECTOR column's type name is "VECTOR", as go-sql-driver's DatabaseTypeName; it was empty.
- Fix (xo bench --ab; task #382): on Linux A and B are staged only on a tmpfs that allows exec: `XO_BENCH_STAGE=DIR` if set, else /dev/shm, /run/user/UID or another exec tmpfs from /proc/mounts. Where none is mounted (a Docker container's /dev/shm is noexec by default) `--ab` exits 2 naming `XO_BENCH_STAGE`; it failed every round with "permission denied". Set `XO_BENCH_STAGE` to an exec tmpfs directory or pass `--in-place`.
- Fix (xo bench --ab; task #378): on Linux A and B run from copies written the same way into one new /dev/shm directory, so a pair whose files were written differently (a tar extract against a cp copy ran 9.3% slower on ext4) no longer reads as a change; `--in-place` runs them where they are. The default is 4 rounds, so a run without `--rounds` no longer prints the odd count note.
- Fix (std/sql, Postgres; task #152): FunctionCallResponse, CopyInResponse, CopyOutResponse, CopyBothResponse, CopyDone and NegotiateProtocolVersion bodies are checked as pgx's pgproto3 checks them, and ParseComplete, BindComplete, CloseComplete, EmptyQueryResponse, NoData, PortalSuspended, ReadyForQuery and BackendKeyData refuse a body of the wrong length; such a message is a malformed message error where Xo kept it (TestPgFuzz seed 28).
- Fix (std/sql MySQL; task #90): an ENUM or SET column in the binary character set reads as `Text`, as go-sql-driver; it was a `Blob`.
- Feature (std/ui; task #200, decision 0719): a Model's `server` fields never reach a client: pages, syncs, pushed views and Msg attributes are encoded with `json.encode(public: true)`, and `App.with_server(serve)` runs a server-only step after update for each Msg the server applies (never in predict), the one place a server field is written.
- Fix (std/backoff; task #352): a delay whose randomized interval passes Int's largest nanoseconds is Int's largest, as cenkalti/backoff on arm64; it faulted.
- Fix (xo bench --ab; task #372): the order alternates over the measured rounds (the warmup counted made B run first in 2 of the default 3), and an odd `--rounds` runs one more round, so the default runs 4 and each side runs first equally often; a run before this change that read a few percent faster on B with 3 rounds may have been the second-run-slower effect. A wall_ms verdict needs both medians at 100 ms or more ("too short" under it): loop a shorter workload. `--early` stops only after an even count.
- Fix (std/http; task #352): an `XO_HTTP_MAX_BODY` of 20 or more digits is Int's largest (no limit), as C's atoll saturates; it faulted with an integer overflow on the native backends.
- Fix (std/sql MySQL; task #352): a packet whose 8 byte length encoded length is near Int's largest is a malformed packet error; the reader faulted with an integer overflow on the native backends.
- Fix (std/jwt; task #352): `exp`, `nbf` and `iat` up to 9.2e18 seconds are times, as golang-jwt's; past 1e11 seconds (the year 5138) they were a Claim error.
- Fix (std/cron; task #352): a step near Int's largest (`1-59/9223372036854775807`) sets the range's first bit, as robfig's, where it faulted with an integer overflow.
- Fix (runtime; task #344): a task scope freed unclosed (an in-memory HTTP stream dropped unread in a test) left its ended tasks' records live, one per stream; `--check=leak` reported them.
- Feature (native runtime): the free check's write after free report names the block's address and size and the word written (its offset and value), and `XO_FREE_CHECK=stack` records each free's stack and prints the freed block's (task #343).
- Perf (prelude): `List.filled(n, 0)` of UInt8, Int and UInt32 leaves a large block that came from a new OS mapping as it is (its pages are zero), so pages never written are never faulted in; std/brotli's encoder allocates its hash table once: bench/perf/brotli quality 6 encode 0.79 and quality 1 0.74 of their time on the Mac.
- Fix (std/http; task #352): a response with `Content-Length: 9223372036854775807` (Int's largest) is that length on the native backends, as Go's; the parser faulted with an integer overflow (found by the HTTP response fuzz with the hostile dictionary).
- Perf (compiler, linux/amd64): the unwinding check after a cancellation point is inline (the thread's context, then its unwinding word), as on arm64 since 2026-11-15, not a call of xo_x_ctx_unwinding: bench/perf/metrics on the linux/amd64 host, histogram 1.10 of Go to 1.07, counter 1.08 to 0.99.
- Feature (std/json; task #369, decision 0719): `encode`, `encode_str`, `encode_indent` and `encode_indent_str` take `public: Bool = false`; with `true` every struct's `server` fields are left out, at any depth.
- Feature (language; task #369, decision 0719): a struct field marked `server` (`server token: Str = ""`) holds a value only the server has. Reading, writing, setting or binding it performs the new `server` effect (a `pub` function declares `uses server`), it needs a default (XO0441), and derived Debug prints `<server>` in its place. `server` stays usable as a field or variable name.
- Perf (x86-64; task #356): a spilled value reloaded into the scratch register is reused past a compare, a conditional jump's fall through and a block label no jump names (List[netip.Addr].sort's derived Ord: 16 of 70 reloads gone).
- Perf (std/mime): `parse_media_type` returns a quoted value with no backslash as a view of its input and skips the RFC 2231 pass when no parameter has a `*`: bench/perf/mime parse 0.88 of its time on the Mac.
- Perf (compiler; task #302): `.len()` and `.is_empty()` of a top-level constant whose initializer is a List literal of compile time values are constants, so `xs[i % XS.len()]` divides by a constant (a multiply) and reads no length; a constant whose initializer calls code is still read (its fault is raised on every read, core 3.1).
- Fix (std/debug): `mem_peak` is never below a `mem_mapped` read before it while other tasks map and free memory; a racing store could lose a larger peak (the debug stress program read 89.9 MB under 90.3 MB).
- Fix (native runtime): an HTTP server whose task scope was never closed (a stream dropped unread, its handler still running) freed that scope while it still hung in the task tree, and a later task start or end wrote into the freed memory (a fault under `--check=free`, a data race report under `--race`, a rare crash otherwise).
- Perf (std/image): Over draws and NRGBA sources compute each pixel with wrapping arithmetic and multiply-shift divides, as Go's uint32 math: bench/perf/image over 0.93 and src 0.92 of their user time on the Mac.
- Perf (std/toml): `decode` hands the JSON codec its tape straight from the parsed tables, with no JSON text to write and scan again: bench/perf/toml decode 0.88 of its time on the Mac.
- Fix (xo test; task #354): `--check=free` and `--check=leak` (and `--profile`, `--trace`) apply when a test that ended its process runs again alone, and `--check` applies to property tests' cases and shrinking; the rerun had none, so a test the check stopped passed.
- Perf (std/log): a JSON record without groups writes its fields straight from the record's pair list, with no Map of expanded values: bench/perf/log json on linux/amd64 1.11 of Go before, 0.99 after.
- Perf (native compiler): a derived order (`derive Ord`) tests a field's less than only when that field differs, a branch where it was a set, a widen and a compare on every equal field: bench/perf/netip compare on linux/amd64 1.00 to 1.04 of Go before, 1.00 to 1.01 after.
- Feature (std/http, std/grpc; decision 0718): `Request.gone()` is a channel closed when a server's HTTP/2 request's client is gone (its stream reset, the connection ended, or the stream finished), as Go's `r.Context().Done()`; `grpc.Call.done()` gives it to gRPC handlers. Not yet closed for HTTP/1.1.
- Fix (std/grpchealth): a Watch whose client canceled is removed at once; it stayed registered until the service's next status change.
- Fix (std/grpchealth; #152 fuzz): `list` refuses a HealthListResponse whose service name is not UTF-8, as protobuf-go; it read the name as "".
- Perf (native compiler, x86-64): a List that does not escape its function lives in the stack frame on x86-64 too, as on arm64 (stack_lists, decision 0554): bench/perf/metrics counter on linux/amd64 1.19 to 1.24 of Go before, 1.04 to 1.05 after; histogram 1.17 to 1.09 to 1.12.
- Perf (std/crypto): ChaCha20-Poly1305 on x86-64 with AVX2 seals and opens 512 bytes a step (eight blocks in two sets of four), as Go's x/crypto: bench/perf/chacha seal and open on linux/amd64 1.60 of Go before, 1.02 to 1.035 after.
- Fix (std/sql, Postgres; task #90): a ParameterDescription takes as many parameter types as its length holds, as pgx v5 does, whatever its count field says; one whose count was past its body was a malformed message (TestPgFuzz seed 38).
- Fix (std/sql, Postgres; task #90): the field counts of RowDescription, DataRow and ParameterDescription and a field's column number are unsigned 16 bit, as pgx's pgproto3 reads them; a count of 32768 or more was negative, a RowDescription of no columns (TestPgFuzz seed 37).
- Fix (std/sql, Postgres; task #90): a NoticeResponse or ErrorResponse whose fields lack their closing zero byte is a malformed message error, as pgx's pgconn reports it; Xo had kept it (TestPgFuzz seed 15).
- Fix (format specs; task #242 b33): a sized integer (`Int8`, `UInt8`, `Int32`, `UInt64` and the rest) with only a width is right aligned, as `Int` and Go's fmt are (`${a:4}` of an `Int8` 5 is `   5`; it was `5   `), on every backend; an explicit `<` or `^` still aligns it.
- Fix (diagnostics; task #242 b34): text after an interpolation's colon that is not a format spec gets XO0180 alone; the lexer's errors from reading the spec as code (XO0155 for `${n:5d junk}`, a number suffix) no longer follow it.
- Fix (native runtime): a task a timer wakes (a sleep, a `with_timeout` deadline) runs promptly while CPU bound tasks outnumber the workers: the scheduler served each worker's preempted tasks before the queue that holds timer wakes, so with 2 workers and 32 busy tasks a 20 ms sleep woke 550 to 840 ms late (0 to 36 ms now; golden busy_timers). A `--race` stress run's 500 ms `map_concurrent_until` deadline fired after 4.5 s.
- Fix (`--backend=go`; task #242 b48): BigFloat `add` and `sub` of operands with exponents far apart (up to about 2^32) round as math/big at every mode, instead of taking minutes or faulting with a nil pointer inside math/big.
- Fix (`--backend=go`; task #242 b43): a `time.Civil` past Go's years (about 292e9) formats its own year and weekday, and `unix`, `days_until` and `add_days` fault when the answer does not fit `Int` (as native) instead of wrapping.
- Fix (`--backend=go`; task #242 b41): a struct with `derive Json(match: fold)` and a `-` field before others decodes; each field after the skipped one read the wrong member, or faulted (index out of range) on every decode.
- Fix (`--backend=go`; task #242 b32): a format spec that lowers to two or three calls (`${n:+5}`, `${n:+X}`, `${f:+6.2f}`, `${n:*^+7}`) builds; it failed with "function value `pad_left` without a function type" although `xo check` passed.
- Spec (core 1.6; task #242): a format spec starts at the first colon whose rest parses as a whole spec (it said the last), as xo has always done: `${s::>5}` pads with `:` as its fill.
- Fix (arm64 and x86-64 compile memory; task #329): a constant holding many list literals no longer takes the compiler past 18 GB: each run of pushes grew its list in a loop, so 220,000 pushes made as many loops for the loop passes; a run now grows with one runtime call (std/backoff fuzz seed 19: 13.1 GB and over 5 minutes on the Mac before, 3.4 GB and 22 s after)
- Fix (native runtime): tasks waiting on a channel, mutex or `await` inside `task.with_timeout` no longer fault XO-F001 (deadlock) while the deadline is pending; the deadline ends those waits, so they do not count as blocked (spec core 11.4). Four tasks in `with_timeout(1ms)` on a channel faulted on every run (golden deadline_chan_wait); it was the grpc fuzz's intermittent false deadlock.
- Perf (native Rand on x86-64; task #87): the per-thread ChaCha8 refill runs in SSSE3 vector registers on x86-64, as it does in NEON on arm64 (it was scalar): std/random zipf 101.2 to 79.8 ms and perm 30.8 to 24.5 ms for the bench/perf/random workloads on linux/amd64 (best of 7, a loaded host). Values are unchanged (Go's chacha8rand known answers).
- Perf (linux/arm64, macOS): the native heap keeps a freed mapping over 16 MiB of a size the program asked for recently, up to its peak use, on every target as on x86-64 (decision 0713): `Str.repeat` to 160 MB, made and dropped ten times, faulted every page in afresh (205,239 page reclaims on the Mac, Go 21,210; task #302).
- Perf (native compiler, x86-64): comparing two `Str` values (`<`, `cmp`, a derived order) is in line, as on arm64: no call when the shorter one is empty or both are the same bytes, else memcmp; it was a call of the runtime export, which called memcmp even for two empty strings (bench/perf/netip compare on linux/amd64 1.29 to 1.36 of Go before, 0.90 to 1.07 after).
- Perf (std/big): modular exponentiation and the other Montgomery rows on x86-64 with ADX use MULX, ADCX and ADOX, as Go's bigmod: bench/perf/big exp on linux/amd64 0.98 of Go (was 1.13).
- Fix (std/term): `Terminal.read_line` drops a byte that is not UTF-8 and reads on, as golang.org/x/term does; it read until the input ended and answered Eof.
- Perf: the arm64 inliner sizes a function with landing pads without the blocks only a fault runs, and inlines a small one at up to 8 call sites (decision 0716); std/brotli decodes text 9% faster on linux/arm64 (host 1 `--ab` 0.909), 12 to 14% on the Mac; xo itself is 2.8% larger.
- Fix (std/protoparse): `parse` rejects a `required` field in an `extend` block, as protocompile does ("extension NAME: extension fields cannot be 'required'").
- Fix (std/debug): the `/sched` page reports each runtime counter from its own slot; since 2026-11-17 (unreleased) it read past the counters' record from the 7th counter on (wrong values, a fault under `--check=guard`, a use after free under `--race`).
- Fix (native runtime): two tasks accepting on one listener at once (or waiting to read one descriptor) both work: the second waiter took the descriptor's one wait slot, so a connection woke only it and the first accept waited forever. Later waiters now queue behind the first and every waiter of a side wakes to look again (golden net_accept_two: 20 of 40 echoes lost before).
- Fix (std/sqlite): a deferred transaction's first write beside busy writers no longer fails with SQLITE_BUSY at its busy timeout; it waits its turn at the write gate (task #324).
- Perf: `brotli.encode` at quality 10 and 11 no longer rebuilds constant Lists in its zopfli node update, prices a command once per copy code and compares a match 4 bytes a step (enc11 0.937 of before on linux/arm64; task #271).
- Change (`--race`, std/sqlite): the vendored SQLite amalgamation is compiled without ThreadSanitizer, as Go's race detector leaves cgo's C, so a `--race` program using std/sqlite no longer reports SQLite's own benign WAL index races; Xo code and Xo's own C stay instrumented (decision 0715).
- Memory (native runtime, Linux): an idle program gives back the small blocks other threads freed and the unused rest of each thread's bump run: every age pass hands each thread's free lists and spare magazines to the central lists, gives back a bump tail two passes found unused (no huge page advice for it under XO_THP=dense) and unmaps cached large mappings two passes found unused (decision 0714). TestRuntimeHeapIdleLists: 67 to 83 MB kept after idle before, 7 MB after
- Perf: the native heap keeps a freed mapping over 64 MiB of a size the program asked for recently, up to its peak use: `Str.repeat` to 160 MB, made and dropped ten times, ran 3.2 times Go's wall on linux/amd64 and now 1.01 (task #271).
- Perf: on x86_64 a remainder that cannot fault (its divisor proven or checked not 0) reads idiv's rdx in place of a multiply and a subtract of the quotient, and is a div when neither operand can be negative, as in Go (`i % xs.len()`; task #302).
- Perf: `Float.exp` (and `exp2`) builds a normal result by adding k to the exponent bits instead of calling ldexp, as Go's exp assembly does; the same bits for every input (`random.zipf` draws run 16% fewer instructions).
- Perf: a loop reading byte `j - 1` of a Bytes or Str as `j` falls loads it at index `j` of a base made once outside the loop, so `j - 1` takes no register of its own (`Str.trim_chars` and `trim_end_chars` end loops, one instruction less per byte).
- Perf: `use go` passes a Bytes to a Go function that only reads it (bytes.Index*, bytes.Equal, utf8.Valid and the like) as a view instead of a copy, and calls a leaf Go function that cannot panic, block or call back (strings.Index*, strconv.Itoa, those bytes functions) without the scheduler bracket and the deferred panic check (bench/perf/gobridge; binding format 38, so existing bindings are regenerated once; task #271).
- Perf: a second read of a Bytes element that an identical read dominates reuses its value, a constant byte index is the load's displacement, and a loop reuses an invariant an earlier loop's preheader already computed (the base address of a text two loops scan); `Str.trim_chars` reads its cutset byte once (task #302).
- Perf: SHA-3 and Keccak digests on x86-64 permute in one register kernel, 1.81 to 1.02 of Go's crypto/sha3 on bench/perf/sha3 big, 1.59 to 1.05 small (linux/amd64; task #271).
- Fix: on arm64, a program built against the separately compiled std (the default with a std store) is preempted in its loops again; every function now has an unsafe range table, where only functions with unsafe ranges had one, so a long loop held its thread (task #306).
- Perf: `path.is_match` reads an ASCII byte of a byte class or `?` without a rune decode (bench/perf/path match 1.07 of Go on linux/amd64; task #302).
- Perf: `--check=guard` (XO_HEAP_GUARD) keeps up to 16 released guarded mappings of 1 MiB or less per thread and gives one to the next record of its exact size, instead of an munmap and an mmap for each large record; many tasks allocating under `--check=all` no longer queue on the process's mmap lock (std/migrate's stress tripped XO-F005 that way; task #309). The overrun check is unchanged.
- Perf: a loop index stepping down from below the length (`var i = b.len() - 1; while i >= 0 { b[i]; i -= 1 }`) needs no bounds check on arm64 and x86-64, as in Go (std/path's last_slash, base, dir and split; task #302).
- Perf: `List.sort` of Strs sorts Int keys made from the strings' bytes with pdqsort, about twice as fast on 2M strings, as fast as Go's slices.Sort on bench/perf/sort (task #302).
- Feature (std/grpc): `Client.with_idle_keepalive(tasks, clock)` sends the client's keepalive pings with no call open too (grpc-go's PermitWithoutStream true), through std/http's `Client.with_idle_pings`.
- Perf: `Str.trim_chars` with an empty text or cutset, or one ASCII byte, runs without a stack frame on x86_64 and arm64 (task #302).
- Perf: `Int.parse` of fewer than 19 digits takes strconv.Atoi's unchecked loop (540M to 370M instructions for 3M parses), and `Str.trim_chars` with an ASCII cutset trims both ends in one pass and one view (task #302).
- `xo build --phase-times` says when the whole program is built instead of linking std's store ("std variant: off (XO_SEPCOMP=0 ...)" or "not used (--release)"), and `xo dev size` measures whole-program builds (XO_SEPCOMP=0), what a release ships, so its sizes no longer depend on whether the cache held std's store (task #298).
- Feature (std/grpc): `Client.with_health_watch` checks each server's health as grpc-go's client health checking: with a service config's `healthCheckConfig` and the round_robin balancer, a `grpc.health.v1.Health/Watch` stream per address, and calls go only to addresses whose status is SERVING (decision 0711).
- Feature (std/grpc): `Client.with_stats_handler` and `Server.with_stats_handler` give a function every stats event of each call (Begin, headers, each message with its sizes, trailers, End), grpc-go's StatsHandler (decision 0710 stage 1).
- Feature (std/http): `Client.with_idle_pings(tasks, clock)` pings the client's idle HTTP/2 connections after `H2Config.send_ping_timeout` of silence, as Go's http2 Transport does with ReadIdleTimeout, and drops one whose PING gets no ack within `ping_timeout`, so the next request dials a new connection instead of waiting on a dead one. Without it a PING goes only while a request is open (native backends; the Go backend always pinged idle connections).
- Feature (std/grpc): `Client.with_message_interceptor(on_send, on_recv)` runs on each message a streaming call sends and receives, to change it or end the call (the rest of grpc-go's stream client interceptors, decision 0709).
- Fix (std/udp): `udp.listen(net, "")` listens on port 0 of every interface, as Go's net.ListenPacket does (it failed with "missing port in address").
- Feature (std/grpc): `ClientCall.peer()` returns the server address a call went to (grpc-go's `grpc.Peer` call option): with `with_addrs`, `with_dns` or `with_resolver` the address the balancer picked, else the base URL's host:port or `unix:PATH`.
- Fix (std/udp, TCP listen and dial, native backends): an address splits as Go's net.SplitHostPort: an unbracketed IPv6 host ("::1:53") and a stray bracket are errors (they opened a socket before), and an empty port ("127.0.0.1:") is port 0 (it failed before). Programs that passed "::1:PORT" write "[::1]:PORT".
- Performance (native backends): an integer comparison a dominating branch already decided is folded, and a reference counted field read twice is read once, so a loop guarded by `i < n` drops an inlined helper's `i >= n` test (std/toml decode 6.4% fewer instructions on the Mac).
- Memory (native runtime): a thread's heap gives back the spare magazine of a size class it has not used for an age period to the central list, where other threads reuse it and the sweep returns its pages (decision 0704): a long running server's footprint follows the classes it uses now (std/otlp's 30 minute stress grew 20% before, 10% after).
- Performance (arm64 and x86-64 backends): a function that calls only instruction-like builtins (byte, list and text reads, Int and Float min, max and abs) is inlined at a call inside a loop up to 160 instructions when it has at most 4 call sites, so std/image's Over compositing no longer calls draw_px per pixel (bench/perf/image over 4.1% fewer instructions on the Mac).

- Feature (std/http, std/grpc): `H2Config.max_connection_age` and `max_connection_age_grace` (and grpc's `ServerKeepalive` fields of the same names, grpc-go's MaxConnectionAge and MaxConnectionAgeGrace) end an HTTP/2 server connection that old with GOAWAY "max_age"; a gRPC call cut when a server closes its connection after GOAWAY is now `Unavailable` (it was `Internal`).
- Perf (std/http, std/grpc): on the native backends a piece of a streamed HTTP/2 request body written by another task while the client waits for the response (one task sends on a gRPC stream while another receives) goes out at once; it waited up to 10 ms.
- Feature (std/grpc): a client can spread its calls over several addresses, as grpc-go's built-in balancers: `with_addrs`, `with_dns`, `with_resolver`, and `with_balancer(Balancer.PickFirst | Balancer.RoundRobin)`, also read from a service config's `loadBalancingConfig` (decision 0707).
- Feature (std/http): `Client.with_dial_addr(addr)` dials one address (`host:port` or `unix:PATH`) for every request, as a Go Transport.DialContext that ignores the address; the URL keeps Host and the TLS name.
- Feature (std/grpc): `unix:///path` and `unix:path` targets call a server on a Unix domain socket, as grpc-go's.
- Fix (std/grpcreflect): a reflection request or response with a field numbered above 536870911 fails to decode, as protobuf-go's (it was skipped as an unknown field).
- Fix (std/protodesc, std/protojson, std/prototext, std/protowkt, std/grpchealth): a message with a field numbered above 536870911 (protowire.MaxValidNumber) fails to decode (BadTag), as protobuf-go's proto.Unmarshal; it was read.
- Fix (std/protodesc): `build` returns an error for a name the file declares twice (two extensions of one name, an enum value and a message), as protoc and protobuf-go's protodesc.NewFile ("descriptor \"p.x\" already declared"); it returned the descriptor.
- Fix (std/grpcreflect): a response whose packed extension numbers end in a varint cut short (or longer than 10 bytes) is an error, as protobuf-go reads it; it read as no numbers.
- Perf (std/http, std/grpc): on the native backends a client that writes the next piece of a streamed HTTP/2 request body and then reads (a gRPC `send` then `recv`) no longer waits for the pump's 10 ms read tick: a round on one stream took 11 ms and now takes about 0.1 ms.
- Fix (native backends): a task preempted by SIGURG while its thread freed values (a closure's or a box's drop) no longer holds back every other task's frees on that thread until it runs again; long running servers with many tasks kept their memory (std/bufio's stress grew from 17 to 40 MB on arm64, now 12 MB) (task #213).
- Fix (xo check): a program reaching a std struct whose field default is a call (std/websocket's connection, through a std/ui host) no longer gets a false XO1201 "this call" at the std file when the build caches are on (task #279).
- Feature (std/http, std/grpc): HTTP/2 PING rate enforcement, `H2Config.min_ping_interval` and `ping_without_stream` (native servers), and grpc-go's keepalive enforcement policy as `ServerKeepalive.min_time` (300 s) and `permit_without_stream`: `keepalive_server` now closes a connection whose client pings too often with GOAWAY ENHANCE_YOUR_CALM "too_many_pings", as grpc-go's server does; set `min_time: 0s` to turn it off.
- Feature (std/grpc): `Send.set_compressor(name)` chooses the response encoding (grpc-go's SetSendCompressor) from `Call.accept_encodings`, the client's grpc-accept-encoding (ClientSupportedCompressors).
- Fix (std/grpc): a server handler that ends before sending a message or a header answers trailers-only (the status in the head), as grpc-go's, so clients that retry (grpc-go's and std/grpc's) can retry it.
- Feature (std/grpc, decision 0705): service config and retries: `service_config_json`, `Client.with_service_config(cfg, clock, rand)`, `with_disable_retry`, `with_max_call_attempts`, `with_max_retry_buffer` and `method_config`, with grpc-go's retry rules for unary calls.
- Feature (xo proto gen, std/protoparse): a `service` block generates typed gRPC stubs, a client with a method per rpc and a `handle_` function per rpc (decision 0706).
- Fix (std/grpcreflect): requests and responses are read as protobuf-go reads them: a repeated message field merges into the first instead of replacing it, and strings protobuf-go refuses (not UTF-8) are refused.
- Fix (std/grpcreflect): files given as descriptors that import each other in a cycle no longer make a file request loop for good; each file is walked once.
- Feature (std/grpc): `grpc.client` takes grpc-go target names (`dns:///host:port`, `passthrough:///host:port`, a bare `host:port`) besides http and https URLs, with `Client.target()` and `canonical_target()`.
- Feature (std/grpc): keepalive: `Client.with_keepalive(ClientKeepalive{...})` and `keepalive_server(http_server, ServerKeepalive{...})` (grpc-go's keepalive parameters over std/http's HTTP/2 pings).
- Fix (std/grpc): a connection lost under a call (a keepalive ping not acked, the server gone) is `Unavailable`, as grpc-go; it was `Internal`.
- Fix (arm64): two `task.isolate` calls in one function that check the same divisor (or any value) no longer drop the second check after the first one's fault is caught: the second `x % y` by zero faulted inside the runtime with a `/` message instead of at its own line (task #270).
- Breaking (std/protoparse): a .proto file with no `syntax` statement is proto2, as protoc reads it (it was proto3); add `syntax = "proto3";` to such a file. `parse` also rejects what protoc's grammar does (option names and values, map keys, signed field numbers, lowercase group names, numbers run into letters, a syntax other than proto2/proto3), with protocompile's error texts.
- Fix (std/otlp, Go backend): `ExportErr` displays its text for RequestTooLarge, ResponseTooLarge, Partial and Grpc (it was empty).
- Feature (std/grpcreflect): gRPC server reflection, `grpcreflect.register(server, files)` serving grpc.reflection.v1 and v1alpha from std/protodesc files (grpcurl and grpc-go's reflection client work against it), and a client: `list_services`, `file_by_filename`, `file_containing_symbol`, `ask`.
- Fix (std/tls): a TLS 1.3 server answers a handshake message Go cannot decode (a hello_request, end_of_early_data or server_hello_done with a body, a bad key_update or certificate_status) with decode_error, as Go does (it sent unexpected_message).
- Fix (std/tls): a TLS 1.3 server answers a ClientHello whose early_data extension is not empty with decode_error, as Go does (it went on to protocol_version).
- Feature (std/http): a response `Date` set to the empty string sends no `Date` (net/http's `Header["Date"] = nil`); std/grpc's server head uses it, so its header metadata has no `date`, as grpc-go's.
- Fix (std/metrics): values print as client_golang's text format, Go's shortest 'g' (8e+08, 1e+06), -0 as 0; whole numbers printed in full and finite values past 1e300 as +Inf (task #261).
- Feature (std/sql, MySQL): `compress=true`, the compressed protocol, as go-sql-driver.
- Feature (std/sql, MySQL): the `timeTruncate` DSN parameter truncates time arguments as go-sql-driver does.
- Feature (std/protojson, std/prototext): proto2 extensions, written and read as `[full.name]` as protobuf-go does (task #228).
- Feature (xo test): `--since=REV` runs only the tests a change since the git revision REV reaches (`--watch`'s selection, once), and `--std-module` runs of modules whose tests use only the fakes are cached like any other passed run (decision 0701).
- Feature (std/grpc): `Client.with_default_metadata`, `with_default_timeout` and `with_on_finish` (grpc-go's WithDefaultCallOptions and OnFinish), and `Call.peer`, the client's IP.
- Feature (std/grpc, decision 0703): interceptors: `Server.intercept` and `intercept_unary` around the server's methods, `Client.with_unary_interceptor` and `with_stream_interceptor` around calls, chained in registration order; `Call` has the method's `client_stream` and `server_stream`.
- Feature (std/grpc): `Server.services()` lists the registered services and methods (grpc-go's GetServiceInfo), `Server.unknown(f)` serves calls to methods no service registered (UnknownServiceHandler), and `stream` takes `client_stream` and `server_stream` for the method's kind.
- Fix (std/http, native HTTP/2 server): a second WINDOW_UPDATE that overflows a stream already reset for flow control is ignored (the stream gets RST_STREAM FLOW_CONTROL_ERROR, as net/http); it ended the connection (h2spec 6.9.1 #3).
- Change (std/websocket): `dial(..., compress: true)` accepts a server's permessage-deflate answer without `client_no_context_takeover` (RFC 7692 allows it; gorilla refuses it), so the Autobahn client cases 12 and 13.1 pass; an answer without `server_no_context_takeover` is still refused.
- Fix (std/protoparse): a `;` alone inside an `extend` block is an error, as in protoc.
- Fix (std/protoparse): `parse` rejects files protoc rejects that it accepted: an enum's `allow_alias` with no aliases (or aliases without it), overlapping `reserved` or `extensions` ranges, and an option name with no value (`[import json_name = "j"]`), with protocompile's error texts.
- Feature (prelude): `Str.to_title`, `Bytes.to_title`, `Bytes.runes`, `Bytes.lines`, `Bytes.join` and `Bytes.hex_dump` (Go's strings.ToTitle, bytes.ToTitle, Runes, Join and hex.Dump).
- Fix (std/amqptest): the broker grants a client's sender link credit again as it spends it; a sender stopped at its 100,000th message (`BrokerState.link_credit`, default 100,000, sets the grant) (task #152).
- Perf (native Rand; task #87, decision 0700): `Rand.bytes` (and so std/crypto `random_bytes`, `token`, std/uuid `v4`) draws from the per-thread ChaCha8 keystream seeded from the OS instead of one system call per call; seeded streams are unchanged.
- Feature (std/websocket): permessage-deflate (RFC 7692) as gorilla's EnableCompression: `upgrade(..., compress: true)` and `dial(..., compress: true)` agree on no context takeover, then messages are deflated per message; `WsConn.set_write_compression` and `set_compression_level` are gorilla's EnableWriteCompression and SetCompressionLevel. `max_message` caps the inflated size.
- Fix (std/embed): `Dir.sub(".")` is the whole Dir, as Go's `fs.Sub(fsys, ".")` (it was empty), and `Dir.fs().glob(".")` returns `["."]`, as the real Fs (it returned nothing) (task #233).
- Fix (std/testing): of the FakeNet patterns a request matches, the one Go's ServeMux would pick wins (`/{$}` over `/`, `GET /` over `/{rest...}`, `/{a}/` over `/{rest...}`); it was the first registered among those with the most literal segments (task #233).
- Feature (prelude): `Int.reverse_bits` and `Int.div_wide_unsigned` (Go's bits.Reverse64 and bits.Div64).
- Feature (prelude): `Str.expand`, `expand_env(env, s)` and `temp_dir(env)` (Go's os.Expand, ExpandEnv and TempDir, read through the Env capability).
- Feature (prelude): `hard_link(fs, target, link)` and `same_file(fs, a, b)` (Go's os.Link and os.SameFile).
- Feature (prelude): List `max_by`, `min_by`, `is_sorted_by`, `binary_search_by`, `position`, `chunks`, `dedup`, `dedup_by`, `repeat`, `splice`, `equal_by`, `compare_by` and `Map.equal_by` (Go's slices.*Func, Chunk, Compact, Repeat, Replace and maps.EqualFunc).
- Fix (std/sql, Postgres): a column name (or any backend message string) that is not valid UTF-8 keeps its valid bytes, with U+FFFD for each invalid one; it was read as an empty string.
- Fix (std/protojson): an integer map key is read as Go's strconv.ParseInt and ParseUint read it: a sign and leading zeros are allowed, an exponent, fraction or space is an error (it was read as a quoted number).
- Feature (std/toml): `decode(text, strict: true)` rejects keys and tables the type has no field for (go-toml's DisallowUnknownFields) with `DecodeErr.Strict`, each `StrictErr` giving the line, column, key and go-toml's context text. `DecodeErr` is open, so existing matches are unchanged.
- Fix (compiler): a lazily checked body (a std module, or a dependency under XO_DEP_LAZY=1) with a `var` parameter whose body did not parse or check faulted in ssa (`index 0 out of range` at build.xo param_bindings) instead of printing the errors; the build now stops at them.
- Fix (std/amqp): a message whose application-properties map has a null key is refused ("application-properties key is null"), as go-amqp; it decoded with the key "" (task #152).
- Feature (std/websocket): `join(c, term)` reads a connection's messages as one stream of bytes, each followed by term (gorilla's JoinMessages); `Joined.read(max)` gives the next bytes.
- Feature (std/grpc): `Client.with_authority` and `with_call_authority` (grpc-go's WithAuthority and CallAuthority; over https a call authority is checked against the server's certificate, failing Unavailable as grpc-go), `AuthInfo.validate_authority`, and `Call.authority` on the server.
- Feature (std/http): `Response.tls_state()` and `ClientStream.tls_state()`, the client's view of the TLS handshake (the server's certificates and verified chains), as Go's Response.TLS.
- Feature: std/grpc per-RPC credentials (`Client.with_per_rpc_creds`, `with_call_creds`), security levels and `check_security_level`, and the connection's `Call.auth_info` (TLS state and client certificates), as grpc-go's credentials package; tested with mutual TLS against grpc-go.
- Feature (std/http, std/grpc): `BodyWriter.set_header` sets a response header from a streamed response's function until the head goes out (the first write or flush, as net/http), `Response.with_late_head` is full duplex with the head sent late, and std/grpc's `Send.set_header` and `send_header` are grpc-go's SetHeader and SendHeader (decision 0699).
- Fix (std/grpc): a gzip compressed message larger than the receive limit once inflated is `ResourceExhausted` "grpc: received message after decompression larger than max N", as grpc-go (it was `Internal` "failed to decompress").
- Feature (std/grpc): response metadata on the client (`ClientCall.header()`, `ClientCall.trailer()`, grpc-go's `grpc.Header` and `grpc.Trailer`), send and receive limits (`Client.with_max_recv`, `Client.with_max_send`, `Server.with_max_send`) with grpc-go's texts; a unary call's response now honors the client's 4 MiB receive limit, and a server no longer sends `grpc-accept-encoding` or `grpc-encoding: identity` in its responses (as grpc-go).
- Feature (std/grpchealth, new; decision 0546): the gRPC health checking service, grpc-go's `health` package: `grpchealth.new()`, `set_serving_status`, `shutdown`, `resume`, `register(server)` serving Check, List and Watch, and the client calls `check`, `list` and `watch`; checked against grpc-go's health server and client both ways.
- Feature (prelude; task #224, decision 0698): `Mutex.try_with(f)` runs `f` under the lock when the mutex is free and returns its result as `Some`, else `None` at once without waiting (Go's `sync.Mutex.TryLock`), on every backend.
- Fix (std/sql, Postgres): a text value that is not valid UTF-8 keeps its valid bytes, with U+FFFD for each invalid one; it was read as an empty Text.
- Fix (std/sql, Postgres): a backend message of an unknown type, or rows ended by ReadyForQuery with no CommandComplete, is a Conn error and breaks the connection; the message was skipped and the rows returned.
- Feature (std/prototext): `unmarshal` and `unmarshal_bytes` read Protocol Buffers' text format into wire bytes as protobuf-go's `prototext.Unmarshal` (with `UnmarshalOpts` allow_partial, discard_unknown, recursion_limit), errors with Go's texts and positions; checked against Go on 703 corpus rows and 5,000 seeded messages. Extension fields are not read yet.
- Fix (use c, --race): `xo test --race` no longer reports a data race in `xo_c_enter` when tasks call C (std/sqlite's race run failed on it); the adapter's C call marks are not instrumented under ThreadSanitizer.
- Perf (compiler; task #211, decision 0697): a closure with captures that a function makes and calls once (a `Mutex.with` or `Map.update` body) becomes a direct call of a copy of its function with the captures as parameters: no environment is allocated, the call is not indirect, and the captured values move into it instead of being retained and released. `XO_PASSES=-devirt_once` turns it off.
- Perf (std/httpproxy): `proxy_for` reads the request URL's host and port directly instead of building an address and splitting it again; bench/perf/httpproxy_rules route on the Mac 0.43 s to 0.29 s (Go 0.31 s).
- Fix (std/http, native): a server's memory grew with every streamed response (`http.stream`, std/sse, and each idle keep-alive connection's park): the runtime's table of stream functions never used a sent response's slot again (26 MB to 138 MB mapped in 60 s of streamed responses; 6 to 7 MB now; task #199).
- Fix (std/httpproxy): a NO_PROXY CIDR block whose mask has leading zeros (`10.0.0.0/08`) now matches, as in Go.
- Fix (std/http): an HTTP/2 server response that ended with trailers while the client was still sending its request body (a full duplex stream, a gRPC call past its deadline) sent RST_STREAM NO_ERROR before the trailers when its head and data had gone out earlier, so the client saw a stream error and no trailers (no grpc-status); the reset now follows the end of the stream (RFC 9113 8.1). Since v0.12.0.
- Fix (native runtime): a server that was freed before it closed (an in-memory stream dropped unread) freed its task scope while its last task could still be ending, a use after free that `xo test --race` reported as a data race; the last task now frees such a scope.
- Perf (prelude, std/term): `Str.contains` and `find` of a one byte needle go straight to the byte search, and `term.strip` of text without an escape returns before setting up its escape loop (task #103).
- Perf (std/task): `Once.get` of a done Once takes the Mutex's read lock, not the write lock (10,000,000 gets: 6.71G to 2.97G instructions on the Mac; task #103).
- Feature (derive Proto, std/protoparse, xo proto gen): the field option `group` (`item proto "2,group": Item`) writes a message field as a proto2 group, an editions `DELIMITED` message: START_GROUP and END_GROUP tags, no length, byte identical to protobuf-go; it applies to a message field alone, in an Option or in a List (`XO0422` on a oneof or a map). `xo proto gen` now generates proto2 groups and DELIMITED message fields (field or file level) instead of refusing them; a group in a oneof is still an error. `protobuf.read_group` is protowire's ConsumeGroup.
- Fix (std/jsonrpc): a call cancelled while its request was half written left a torn frame on the transport, after which the peer's reader stopped and every call on the connection waited forever (an XO-F001 deadlock under stress); while `serve` runs, a writer task now writes every message whole (task #196).
- Fix (std/sqlite): a statement's prepare waits out `_busy_timeout` on SQLITE_BUSY as its step does; a new connection's first statement failed at once with "database is locked" while another held a write lock (task #195).
- Perf (compiler; task #191): a Str parameter that a function only returns on some paths is borrowed, so calls that pass a view skip a reference count increment and drop (bench/perf/path on host 1: 0.92 of before).
- Fix (compiler, perf; task #218): a Str parameter passed to a call that returns a Str is owned again, as before #191: a function that returns its argument or hands it to itself no longer makes the caller's append copy the whole Str (bench/perf/rcpart strthru 0.35 s to about 1 ms).
- Change (toolchain): `xo dev edges DIR` prints the program's own edges with the std edges of its import closure only (the std modules it imports, their imports and the prelude), not the whole std graph: 12.7 s instead of 75.7 s on a small program. `--std` still prints the whole std graph; a tool that wants every std edge with a program's runs `--own` and `--std`.
- fix (native runtime, Linux, XO_THP=dense, the default; decision 0676): blocks of 32 KiB to 256 KiB a program freed and then idled on stay given back: the scavenger also advises their chunk MADV_NOHUGEPAGE, so khugepaged no longer refills them as huge pages (64 MB burst on linux/arm64: 38.5 MB resident after 2 minutes idle before, 2.7 MB after). Test: internal/llvm TestRuntimeHeapIdleTHP.
- Fix (runtime): a fault with a source location (a Str slice that splits a UTF-8 character, `fault(msg)`, a contract failure) caught by `task.isolate` no longer leaks about 60 bytes of heap: the location copy made for the raise was never freed (100,000 caught faults grew max RSS 6.2 MB; task #199).
- Perf (std/big): `BigInt.text()` in base 10 is about 6% faster (a 2048 bit number: 0.935 of before on linux/arm64), its digit loop on wrapping operations as Go's convertWords.
- Fix (std/ui): `sql_store` starts when another instance creates its tables at the same moment (Postgres 42710, 42P07); `pg_bus` sends its NOTIFYs from a task, up to 100 a query, so a write waits no round trip for them.
- Feature (std/ui, decision 0695): real-time rooms. `ui.rooms(ui.game(init, step, view), store, tasks, clock, hz: 20)` steps each room's state on a fixed tick in one task, snapshots it to the store every `snapshot_ms` instead of writing each input, and sends each player binary frames of its view (a delta from the last); `mount` serves the websocket and `/_xo/room.js`. examples/ui-arena is a canvas game on it.
- Feature (std/ui, decision 0672): `App.with_user(init, update, view)` gives each signed in principal a state of its own (a draft, a cart), the same on every device and never shown to others, and `on_user(event, act)` sends acts to it; an act may emit shared Msgs, checked by `allow` as the principal's.
- Feature (std/x509): `pkcs12_to_pem(data, password)` gives every bag of a PKCS #12 file as PEM blocks with their friendlyName, localKeyId and Microsoft CSP Name headers, as golang.org/x/crypto/pkcs12's ToPEM (keys as PKCS #1 or SEC 1).
- Feature (std/amqp): SASL EXTERNAL (`Sasl.External`) and XOAUTH2 (`Sasl.Xoauth2`, an OAuth 2 bearer token), as go-amqp's SASLTypeExternal and SASLTypeXOAUTH2 (task #184).
- Feature (std/otlp): `encode_logs` and `Exporter.send_logs` export std/log records over OTLP/HTTP and OTLP/gRPC, mapped as OpenTelemetry Go's otelslog bridge maps log/slog records (task #184).
- Feature (std/otlp): `grpc_exporter` for OTLP/gRPC trace and metrics export, retrying the codes otlptracegrpc retries (ResourceExhausted only with a RetryInfo); a final status is the new `ExportErr.Grpc` (task #184).
- Fix (std/grpc): a status's `details` reach the client in `grpc-status-details-bin`; the server never sent them and the client read them as empty.
- Feature (std/otlp): `encode_traces_json` and `Exporter.with_encoding(Encoding.Json)` for OTLP/HTTP JSON, `with_compression(Compression.Gzip)`, `with_max_request_size` and `with_max_response_size`, and a partial success response read as `ExportErr.Partial`, as OpenTelemetry Go's otlptracehttp (task #184). `ExportErr` gains three variants; it is an open enum, so a match with a `_` arm is unchanged.
- Feature (std/dns, std/netip; task #184): `dns.lookup_cname`, `dns.lookup_ns` and `Resolver.lookup_host` (Go's LookupCNAME, LookupNS and Resolver.LookupHost), and `netip.parse_mac` with `HardwareAddr` (Go's ParseMAC and HardwareAddr.String).
- Perf (std/protojson; task #87): marshaling finds each field's occurrences by binary search over the wire sorted once, not a scan per field (bench/perf/protojson on host 1: 0.981 of before).
- Feature (std/migrate; task #190): the functions that run migrations log goose's verbose records (executing statement, migration completed, successfully migrated database) at `Debug` and so now perform `log`; `log.configure(out, level: log.Level.Debug)` shows them, as goose's SetVerbose. A `pub` function calling them adds `log` to its `uses`.
- Feature (std/migrate; task #190): `Dialect.Tidb`, `Dialect.Redshift`, `Dialect.Dsql` (Aurora DSQL) and `Dialect.Turso`, as goose's dialects of those names.
- Feature (std/migrate; task #190): `layout: Layout.Goose` (with `table: "goose_db_version"`) uses goose's version table, so a database goose migrated is continued.
- Feature (std/migrate; task #190): `-- +goose ENVSUB ON` and `OFF` are accepted: `parse(env:)` and `collect(env:)` substitute `$VAR` and `${VAR...}` forms as goose does (pass `Env.vars()` for the process environment); they were refused.
- Feature (std/migrate; task #190): code migrations: `CodeStep`, `CodeMigration`, `up_code` and `up_code_by_one` run an Xo function as a migration step (goose's Go migrations and WithGoMigrations).
- Feature (std/migrate; task #190): `collect(exclude_names:, exclude_versions:)`, `isolate_ddl` and `up_unversioned` (goose's WithExcludeNames, WithExcludeVersions, WithIsolateDDL and WithDisableVersioning).
- Feature (std/migrate; task #190): `migrate.create(dir, name, clock)` writes a new goose style `.sql` migration (timestamp or `sequential: true` version, optional template) and `migrate.fix(dir)` renames timestamped migrations to sequential versions, as `goose create` and `goose fix`.
- Breaking (std/migrate; task #190): `up`, `status` and `has_pending` given no migration (an empty directory, or `embed("dir")` without `.sub("dir")`) fail with `MigrateErr.NoMigrations` (goose's ErrNoMigrations) instead of applying nothing; code that ran `up` on a possibly empty set checks for it. Feature: `up_results` answers a `MigrationResult` per migration applied (duration, empty), displayed as goose's log line.
- Breaking (std/migrate; task #190): `MigrateErr.Missing` is `Missing(versions, newest, to)` and reads as goose's error ("migrate: detected 1 missing (out-of-order) migration lower than database version (3): version 2"); a pattern or constructor of it names the two new fields. Feature: `up(to:)` (goose's UpTo), `up_by_one`, `apply_version`, `db_version`, `has_pending` and `up_versions`, ported with goose's tests.
- std/ui: `Host.poll()` and `Host.poll_every(tasks, clock, every:)`, the polling bus of decision 0686: Hosts on one store with no notice service (an S3 bucket, a directory) hear each other's appends within the interval, at one store read per held scope.
- Feature (prelude): `Atomic[Int].and(mask)` and `or(mask)` store the value's bits and (or) the mask and return the old value, as Go 1.23's sync/atomic And and Or (task #183).
- Breaking (xo --phase-times): a phase line ends `heap_mb=N peak_mb=N` instead of `(heap N MB, peak N MB)`, so `$NF` and `$(NF-1)` no longer read a memory figure as the phase's time (task #179). A script that parsed the old suffix reads the two `key=value` fields; the time is still field 3.
- Perf (std/crypto): keyed BLAKE2b digests skip two block copies (bench/perf/blake2b keyed 12% faster on linux/arm64).
- Breaking (std/protoparse, std/protodesc; owner decision #46, task #109): an option value and a field's `default_value` are `Bytes`, a string literal's bytes as its escapes give them (`"\377"` is byte 0xFF, as protoc keeps it; it read as U+FFFD), so a bytes default and a string or bytes option value with escapes that are not UTF-8 reach the descriptor as protoc writes them. `options` fields are `List[(Str, Bytes)]`, `aggregate_pairs` and `aggregate_items` take and give `Bytes`, and `Token` has `raw`. Code reading an option or default as text calls `.to_str_lossy()` on it (or compares with a `b"..."` literal).
- Fix (derive Proto): in a module without an xo.mod, a message's default full name (`protobuf.message_name`, `descriptor`) is the directory's name and the type name, the same from any working directory; it was the directory as the build named it, so `cd DIR && xo build .` gave `..Plain` (task #192).
- Fix (std/ui): a subscriber that joins `pg_bus` after its LISTEN is up hears -1 (read the store) at once; before, only subscribers there when it listened did, so code waiting for it waited forever
- Fix (language, decision 0690): a struct or enum field written `rand: Rand` (no effect argument) is a `Rand[rand]` again, as before decision 0652; on main since c4873ddcc it gave the struct an effect parameter no caller could name, and calls through it from a closure with a fixed `uses` list failed with XO0701 (`performs Client.Rand.fx`). A struct whose Rand field should carry its value's effect names it: `struct C[fx: Effects] { r: Rand[fx] }`.
- Feature (std/ui): `host(..., commands: ui.commands(tasks, of, run))` runs the side effects a Msg asks for once, after the Host commits it, on the instance that committed it, and applies a command's answer as a server Msg (decision 0692). `Host` gains two effect parameters (`Host[M, E, fx, bx, lx, cx]`); programs that let the type be inferred compile unchanged (the examples and bench/perf/ui do); a type written out in full adds `lx` and `cx`.
- Feature (std/ui): `host_with(..., lease: ui.Lease{...})` lets instances on one store route a hot scope's syncs to the instance that holds its lease, instead of racing for every append; off unless given (decision 0686). On localstack with 32 clients per instance, the slowest of 4 instances finished 640 Msgs in 0.56 s instead of 0.68 s.
- Fix (arm64 backend, darwin): a fault or error unwound through a function whose frame needs DWARF unwind info (many saved registers) could jump to a wrong landing pad and die with SIGBUS (seen on std/sqlite's failed open); Apple's linker misread the function's call site table pointer, which now names a linker private symbol.
- Fix (std/protodesc): `decode` then `encode` writes back a `proto3_optional: false` that was on the wire (`FieldDesc.proto3_optional_set`), as protobuf-go does.
- Fix (xo run): a SIGHUP or SIGTERM sent to `xo run` alone is sent on to the program, which no longer keeps running after `xo run` ends (SIGHUP left it running with PPID 1; SIGINT is sent on as SIGTERM when standard input is not a terminal, as before).
- Feature (std/protodesc): `build_with_source_info` takes `extra_comments` and `extra_option_locations`, protocompile's SourceInfoExtraComments and SourceInfoExtraOptionLocations modes (comments on every location; locations inside option message literals).
- Perf (std/brotli; task #156): the encoder's hash tables hold uint32s as andybalholm/brotli's do (they were 8 byte Ints): memory use halved: a quality 9 encode takes 32 MB, not 64, and the 64 task stress program's resident set falls from about 3.1 GB to 1.4 GB on amd64; output unchanged.
- Fix (LLVM backend, linux): a program whose loops LLVM computes with 128-bit division (`__udivti3`) failed to link ("clang failed"); the runtime now provides `__udivti3` and `__umodti3` for links with no C library.
- Fix (std/protoparse, std/protodesc): protoc's string escapes (octal, hex, `\u`), `.5` numbers, type names split by spaces or comments, lists, `< >` messages and `[ext]` keys in option values, and groups in `extend` blocks parse; `build` writes repeated message options as separate elements, map entries in option values, number and bytes defaults and empty `json_name`s as protoc does.
- Fix (std/http, Go backend): a traced `send` or `open` delivers its WroteHeaders and WroteRequest before it returns, also under CPU load (they could arrive with a later call, most often over HTTP/2).
- Perf (std/ui): a page shown a version already rendered reads the scope's state and frame under shared locks: 1,000 push viewers of one room, 200 changes, took 4.1 s of server sys time instead of 6.6 s on linux/arm64 (task #162).
- Perf (std/ui): live pages get the new view over their websocket instead of a sync request each; it is rendered once per version and view for all of its pages (decision 0689). 1,000 viewers of one room took 11.9 s of server CPU for 200 changes, 39.4 s before.
- Perf (std/ui): syncs to one scope that arrive while an append is in flight share the next append (group commit): one Postgres scope with 52 concurrent clients took 2,080 Msgs in 0.23 s instead of 9.2 s, and four instances no longer fail syncs after 100 lost races (decision 0686).
- Feature (std/protodesc, std/protoparse): `protodesc.build_with_source_info` writes protoc's SourceCodeInfo (`--include_source_info`: locations and comments) byte for byte; `protoparse.lex` gives tokens with protoc's columns and attributed comments; `parse` keeps oneof options. Fix: `build` writes custom options set on a oneof or an extension range.
- Feature (std/http, native backends; decision 0687 stage 1): HTTP/2 extended CONNECT (RFC 8441) with `http.H2Config{extended_connect: true}`, off by default as in Go; `Request.protocol()` gives the request's `:protocol` (such as "websocket"). The Go backend needs `GODEBUG=http2xconnect=1` until stage 4.
- Feature (std/protodesc, std/protoparse): `protodesc.build` writes custom options (`(ext)`, `(ext).a.b` and aggregate values of extensions of descriptor.proto's options messages) byte for byte as protoc does; `protoparse` keeps a nested aggregate's keys as dotted pairs (`limits.min`) instead of dropping the nested message.
- Perf (std/ui): a scope's writer appends without reading the store first, and reads it only after a lost race: on real S3, 4 instances x 100 appends to one scope took 24 s instead of 64 s (decision 0686).
- Feature (std/protoparse, std/protodesc, xo proto gen): `.proto` files in editions 2023 and 2024: parsed (`edition`, `features.NAME` options, identifier reserved names), built into protoc's descriptors byte for byte, and generated with `features.field_presence` and `features.repeated_field_encoding`. Fix: `gen` refuses a proto2 group (and an editions DELIMITED field), which it wrote as a length prefixed message protoc's readers reject for a group.
- Fix (std/cbor, every backend): `decode(reject_dup_keys: true)` accepts a map whose keys are NaN under tags (`22(NaN)` twice), as fxamacker does; a bare NaN key was already never a duplicate.
- Feature (std/ui): `ui.object_store` keeps scoped logs in an S3 style bucket through four calls (`ui.Objects`: create only if new, put, get, list); an append is S3's conditional PUT (`If-None-Match: *`), with no lock (decision 0686).
- Feature (std/ui): `scope_of` gives each page a scope of its own (a room from the path, a user from the principal), each with its own log, versions and live pages; an instance holds at most `max_scopes` (decision 0686). `ui.Bus.subscribe` now takes one `fn(scope, version)` for every scope.
- Feature (std/prototext, new; decision 0683): the Protocol Buffers text format writer, protobuf-go's `prototext.Marshal` and `Format` over a protojson registry (`prototext.marshal(r, "pkg.Msg", wire)`); multiline, EmitASCII, AllowPartial and EmitUnknown options.
- Fix (std/amqptest; task #148): a SQL rule filter cut short is the error "unexpected end of the expression" (it read "unexpected the end"). Goldens encoding_custom, big_marshal_text, asn1_prefix_bits and amqptest_rules call the 19 std declarations no program reached (base64 and base32 Encoding, big's marshal functions, asn1.unmarshal_prefix and BitString.at and right_align, amqptest's rule methods), checked against Go's encoding/base64, encoding/base32, math/big and encoding/asn1; allow.txt drops the stale debug.mem_mapped line.
- Feature (wasm): `xo build --lib=shared --targets=wasip1/wasm` builds a WASI reactor whose exports are the package's `as c` functions (decision 0688): Str and Bytes in through `xo_alloc`, out through `xo_result_len`, errors through `xo_failed` and `xo_last_error`, faults trap.
- Feature (std/sqlite): the DSN takes mattn/go-sqlite3's other keys (`_txlock`, `_auto_vacuum`, `_cache_size`, `_case_sensitive_like`, `_defer_foreign_keys`, `_ignore_check_constraints`, `_locking_mode`, `_query_only`, `_recursive_triggers`, `_secure_delete`, `_writable_schema`, and `_loc`, which changes nothing); a Server error names every extended result code (`SQLITE_CONSTRAINT_TRIGGER`, was `SQLITE_1811`).
- Fix (std/sql): `Row.time` reads SQLite's date and time text (`2026-11-16 12:34:56`, with a fraction or offset) and a DATE, DATETIME or TIMESTAMP column's Unix integer, as mattn/go-sqlite3 does; only `YYYY-MM-DD` read before.
- Fixed (std/template): `add` can redefine a template of the set (a `{{block}}` overridden by a later source), as Go's Parse does; it failed with "multiple definition of template" on the native backends.
- Fixed (std/xml, std/xmlcodec): a derive Xml struct whose `,chardata` field follows a field under a parent path (`p>b`) closes that parent before the text, as Go's Marshal does; it wrote the text inside the parent.
- Fixed (std/template): on the Go backend, `slice` of a string cut inside a character gives U+FFFD for each cut byte, as the native backends do.
- Fixed (std/timego): `parse` of a day of year out of range followed by more text reports the extra text, as Go does (`"2023 4345"` against `"2006 002"`).
- Fixed (std/timego): `parse` of a two digit year with a sign gives Go's result (`-3` is 1997, `+3` is 2003).
- Feature (std/protoparse, xo proto gen): proto2 repeated numbers, Bools and enums are generated unpacked (`proto "N,unpacked"`, protoc's bytes; proto3 with `[packed = false]`); a field typed by an enum of another file of the set, and the well-known types of google/protobuf (as std/protowkt's, with `use std/protowkt`), are generated instead of refused.
- Fixed (std/timego): `parse` of a fixed width fraction with a sign gives Go's result: `.-5677...` is "fractional second out of range" and `.+5677...` parses.
- Breaking: `Clock` takes its effect as a parameter (decision 0652): `os.clock` is a `Clock[clock]`, and `time.virtual(start)` is a `Clock[()]` that keeps code given it pure. Std fields that keep the OS clock (backoff, rate, sse, grpc, otlp, trace, metrics, time.Ticker, amqp) are `Clock[clock]`: a helper taking `clk: Clock` and storing it into one now gets XO0701; write `clk: Clock[clock]`.
- Feature (std/ui): `ui.pg_bus(db, tasks, clock)` carries notices between instances by Postgres LISTEN/NOTIFY, so Hosts on many hosts sharing `sql_store` update each other's live pages (decision 0686).
- Fix (xo test): a std module's test that uses `os.tasks` runs under `xo test --std-module` as under `xo test DIR`; it faulted with "os.tasks is not available here", because the test build gave the os.tasks scope only when a non-std module spelt os.tasks.
- std/protobuf: `descriptor[T]()` and `message_name[T]()`, a message's descriptor (names, numbers, kinds, cardinality, oneofs) generated by derive Proto; `derive Proto(name: "pkg.Msg")` sets the full name (decision 0683).
- derive Proto takes an Int enum of another file of the package and a struct or enum of an imported package (`protowkt.Timestamp`), so code generated from .proto files that import one another builds (decision 0683).
- std/hpke `new_sender` and `seal`, std/crypto `ecdh_generate_key` and `MlkemEncapsulationKey.encapsulate` no longer declare `uses rand`: they perform what their Rand performs, so a `Rand[()]` keeps them pure (decision 0652). The TLS client's ECH now uses std/hpke.
- std/random: `seeded(seed)` (Go's ChaCha8 stream) and `fixed(data)`, Rand values with no effects (`Rand[()]`, decision 0652) for simulations and tests.
- `Rand` takes its effect as a parameter (decision 0652): `os.rand` is a `Rand[rand]`, and a program's own Rand whose methods perform nothing is a `Rand[()]` that keeps its callers pure. Code that writes `Rand` without the argument compiles as before; a struct field that holds `os.rand` and is written `Rand` now gives the struct an implicit effect parameter (write `Rand[rand]` to keep the old type).
- std/protobuf: `unmarshal_with[T](data, UnmarshalOptions{...})` (proto.UnmarshalOptions): a recursion limit and DiscardUnknown (decision 0683). Fix (Go backend): a `ProtoErr` prints protowire's text, not its variant name.
- Feature (std/ui): `ui.sql_store(db)` keeps scope logs in Postgres (or any std/sql database), so instances on many hosts share one App (decision 0686).
- Feature (std/ui): `ui.dir_store(fs, dir)` keeps scope logs in a directory, so several processes on one host share one App (decision 0686).
- Fixed (std/archive): an untar or tar_reader error names an entry whose name is not UTF-8 with its bytes quoted as Go does (`\xbc`), as unzip and the Go backend already did.
- Fixed (std/timego): `parse` of a text with both an offset and a zone name the location does not know (`-09:30 ZZZ`) uses the offset, as Go does; it gave the time in UTC.
- Test (std/asn1, bcrypt, cookiejar, hpke, jwt, mail; task #99): stress programs under std/evidence/MODULE/stress (seeded round trips and refusals across 16 to 64 tasks, a shared cookie jar, the resident set sampled), passing on amd64 and llvm.
- Feature (std/sql, every backend; decision 0682): `sql.named_args(v)` gives a `derive SqlRow` struct's fields as named arguments for `sql.named`, each under the column name `Row.decode` reads (pgx's StructArgs): `db.exec(sql.named("INSERT INTO users (id, name) VALUES (@id, @name)", sql.named_args(u))?)`.
- Fix (native backends): `Float32.from_bits` and `to_bits` keep a signaling NaN's bits (0x7f800043 read back as 0x7fc00043 on arm64, amd64, LLVM and wasm; the Go backend was right).
- Feature (std/ui): Hosts made by `ui.host_with` with one `Store` and one `Bus` act as one App behind a load balancer: each Msg is logged once whichever instance takes it, live pages on every instance hear every change, and a new instance starts from the store's snapshot (decision 0686 stage 1; `memory_store()`, `local_bus()`, `Scope`, `Host.try_apply`). `Host.apply` and `Host.model` now declare `uses sync`: a caller declaring its effects adds it.
- Test (std/otp; task #117): TestOtpFuzz, a differential of hotp, totp, verify, parse_uri, uri, hotp_uri and Key.image against github.com/pquerna/otp v1.5.0 on seeded and mutated cases (about 18,500 a seed, equal on amd64 and llvm, no difference found), and an otp stress program; std/otp's doc names the departures it models (an integer step, no trimming of a code, the default for a period or digits past Int, a non-UTF-8 byte kept as `%XX`).
- Fix (std/amqp, every backend; task #115): decoding reads lists, maps and arrays as go-amqp does (their count of elements, the size only checked against the bytes left; an array's elements from the bytes left; an odd map count reads one more value), and a boolean byte other than 0 is true; each was a Decode error. Found by TestAmqpFuzz, a differential of decode_message against go-amqp v1.7.0 (about 18,500 seeded and mutated messages a seed, equal on amd64 and llvm); an amqp stress program (16 clients on an amqptest broker over loopback).
- Security (std/xml): `xml.decode` of derive Xml types fails with "exceeded max depth" for an element 10000 deep, as Go's encoding/xml; a deeply nested document from a peer overflowed the stack.
- Security (std/protobuf): `protobuf.unmarshal` of derive Proto types stops at 10000 nested messages with `ProtoErr.Recursion`, as Go's protowire limit; a deeply nested message from a peer overflowed the stack.
- Feature (std/ui): `App.with_url_view(fn(model, query) -> Html)` keeps tab state (filters, sort, a selected row) in the page's URL: reload, back and forward and a shared link show it, the server renders it on a first load, and other viewers see nothing of it (decision 0672 prototype, examples/ui-shop).
- Fix (std/protowkt, every backend): `Timestamp.as_time` is the instant, not None, when the seconds alone are past Int's nanoseconds but the nanos bring it back (timestamppb's AsTime); `Value.to_json` gives `"NaN"`, `"Infinity"` and `"-Infinity"` as strings, as structpb's AsInterface does, instead of a number JSON cannot hold.
- Feature (std/protowkt): `new_field_mask`, `FieldMask.append_paths` and `FieldMask.is_valid_for` check a field mask against a derive Proto type's descriptor (`protowkt.new_field_mask(protobuf.descriptor[T](), paths)`), fieldmaskpb's New, Append and IsValid without a .proto file (decision 0683).
- Feature (std/term, every backend; decision 0684, task #89): a line editor, golang.org/x/term's Terminal: `term.new_terminal(term.stdio_port(io), "> ")` then `read_line()` gives a prompt with editing keys, history, bracketed paste, `read_password`, and `write` above the prompt while a read waits; over a connection with `conn_port`.
- Fix (std/grpc, every backend; task #115): the client reads a response as grpc-go does. A response whose content-type is not gRPC's (`text/html`, `Application/GRPC`, none) ends the call with the code of its HTTP status and grpc-go's text ("unexpected HTTP status code received from server: 200 (OK); transport: received unexpected content-type ..."), whatever its grpc-status says (it read the grpc-status, or failed later); a gRPC response's HTTP status is not looked at (a 429 with grpc-status 0 was Unavailable); no grpc-status is Unknown with the grpc-message (it was Internal); a grpc-status that does not parse is Unknown with strconv.ParseInt's text, and in the head it comes first; a frame's length is checked before its payload, and the payload before its flag. Found by TestGrpcFuzz, a differential of the client against grpc-go v1.79.2 over a canned HTTP/2 server; a grpc stress program.
- Fixed: decoding a std struct with derive Json (for example `json.decode_str[trace.Span]`) no longer reports "missing field" for a field with a default when std is compiled separately and declared from its cached record.
- Feature (std/ui, Early, decision 0694): `ui.host(app, subset: fn(M, url.Values) -> M)` sends each page only the part of the model its query asks for (query subscriptions): no log entries, a change to another part wakes no live page.
- Perf (std/ui): with `redact`, a change no viewer's page shows wakes no live page and costs a syncing page about 150 bytes (`same`): the page and each sync carry a digest of what the principal is shown (`data-xo-seen`, `Sync.seen`, `Up.seen`). Measured with examples/ui-shop at 200 users: one user's cart add woke 199 pages for 1.2 KB each before, none after.
- Fix (std/protobuf, every backend): `protobuf.valid_number` is protowire's Number.IsValid, 1 to 2^29-1: the reserved numbers 19000 to 19999 were refused and are now valid (they are valid on the wire; only a .proto may not declare them).
- Change (Go backend, `use go`; decision 0680): the adapters for Go packages a program binds are written to their own package, `gobind/xo_gobind_*.go` in the generated Go tree, instead of the runtime directory `rt/`; the program names a binding's types as `gobind.Go_<path>_<Name>`. Programs without `use go` share one compiled runtime, so fewer cold runtime compiles after a toolchain change. Nothing changes in Xo source; a tool reading the generated Go tree looks for adapters under `gobind/`.
- Fixes (std/jsonrpc): decode refuses an error code that is not an integer (it truncated 1.5) and reads a null error message as ""; its doc lists the departures from the Go SDK. TestJsonrpcFuzz (task #115) checks decode and encode against github.com/modelcontextprotocol/go-sdk v1.8.0.
- Feature (std/websocket, every backend; task #89): `WsConn.writer` writes a message in pieces as 4096 byte frames (gorilla's NextWriter), `prepare` and `write_prepared` (PreparedMessage), `on_close` replaces the automatic close reply (SetCloseHandler), `local_addr` and `remote_addr`, and `websocket.is_upgrade(req)` (IsWebSocketUpgrade).
- Fix (std/yaml): a mapping key with an explicit tag yaml.v3 cannot resolve (`!!bool yes: 1`) is now its error, in decode and to_json, as in yaml.v3. Found by the #98 yaml fuzz.
- Fix (std/xml): parse and parse_root report a second root element or text outside the root before a syntax error later in the document, as encoding/xml does. Found by the #98 xmlcodec fuzz.
- Breaking (std/time; task #113, the lead 2026-11-16): a `time.Date` encodes in JSON as its text, `"2024-02-29"` (Go's "2006-01-02", pgx's pgtype.Date), not as `{"year":2024,"month":2,"day":29}`, and decoding checks the date (a 400 from `req.json` for `"2023-02-29"` or a year past 9999). Stored JSON with the object form still decodes until the next minor release; rewrite it as text before then. Code that matched on the object in JSON it reads back from an Xo program changes to the string.
- Feature (std/sql, every backend; decision 0681): `sql.Numeric` implements `Json` as a bare JSON number keeping its scale (`-0.0030`), as pgx writes it; NaN and the infinities encode as null (pgx writes strings), so a `Numeric?` field reads them back as None.

- Feature (std/uuid, every backend; task #113): `Uuid` implements `Json`, as its canonical text in a JSON string (google/uuid's MarshalText, pgx's pgtype.UUID); decoding accepts every form `uuid.parse` does, and `Uuid?` reads null as None.

- Fix (std/http, tests): an `http.server` on FakeNet serves the raw connections dialed to it, so `websocket.dial` reaches a `websocket.upgrade` route in a test instead of deadlocking, on every backend (task #120).
- Feature (std/toml, every backend; task #89): `toml.encode_with(v, toml.EncodeOptions{...})` lays a document out as go-toml's Encoder with `tables_inline`, `arrays_multiline`, `indent_tables` and `indent` (SetTablesInline, SetArraysMultiline, SetIndentTables, SetIndentSymbol).
- Feature (std/mime, every backend; task #89): `mime.qp_encode(data, binary)` and `mime.qp_decode(data)`, Go's mime/quotedprintable Writer and Reader over whole data, with Go's errors.
- Feature (std/mime, every backend; task #89): `mime.decode_word_with(word, reader)` and `decode_header_with(header, reader)`, Go's WordDecoder with a CharsetReader for charsets other than UTF-8, ISO-8859-1 and US-ASCII.
- Fixes (std/sse): a Source reconnects with the last event ID as of the last blank line (WHATWG dispatch step 1), not the id line of an event the break cut off, which was lost; `Parser.dispatched_id` and `Reader.dispatched_id`. Found by the new sse stress (task #115); TestSseFuzz checks the parser against the standard's algorithm.
- Feature (std/sql, every backend; decision 0679, task #113): `Row.elements` and `elements_opt` read an array column's elements as one column Rows, so uuid[], numeric[], date[], time[], interval[], inet[], range and composite arrays read with the element's reader.

- Fixes (std/dns): an answer with a "." byte inside a label of a name is malformed ("cannot unmarshal DNS message"), as Go's dnsmessage refuses it; it was read as a name of more labels. Found by TestDnsFuzz on host 3 (task #115).
- Fixes (std/dns): the TCP retry of a truncated answer waits in the task on the netpoller, as the UDP exchange does, instead of blocking the worker thread; a program answering its own lookups with one worker thread (or all of them busy) timed out and failed with "server misbehaving". Found by the dns stress on linux/arm64 (task #115); TestDnsTcpOneThread.
- Fixes (std/tls): a server picks ChaCha20-Poly1305 or AES-GCM by Go's rule (the client's first suite Go knows, TLS 1.2 or 1.3, decides; RSA-key-exchange GCM is not AES-GCM preferred), and a TLS 1.3 server refuses a malformed status_request, SCT, extended master secret or point formats extension with decode_error, as Go's. Found by TestTlsFuzz (task #90).
- Fixes (std/dns): lookup_srv fails with "SRV header name is invalid" when the first SRV answer's owner name is not a domain name, as Go's LookupSRV (it returned the records). Found by TestDnsFuzz seeds 5 to 7 (task #115).
- Fixes (std/dns): a reply with an error RCODE (REFUSED and the like) cut inside its records is that RCODE's error ("server misbehaving"), as Go's checkHeader, which skips the records without minding errors and parses only the first answer's header; it was "cannot unmarshal DNS message". Found by stdproven fuzz:dns (TestDnsFuzz seed 4, task #115).
- Fix (std/yaml): five error cases now match yaml.v3: a merging mapping's bad key tag is the error before its merge value, a mapping with a repeated key reports that before a type error, local tags and `!!seq`/`!!map` scalars in type errors, floats up to 2^63 into an Int (saturating, as yaml.v3 on arm64), and to_json fails on an error under a null key. Found by the #98 yaml fuzz.
- Breaking (std/sql; decision 0679, task #113): `DriverConn` has a new method `copy_to(q, out)` and `TraceOp` a new case `CopyTo`. A driver written in Xo adds `fn copy_to(self, q: Str, out: fn(Bytes) -> () ! sql.SqlErr uses sync) -> Int ! sql.SqlErr uses net.dial` (return `Err(sql.SqlErr.Driver(msg: "no COPY TO"))` if it has none); an exhaustive `match` on `TraceOp` adds `CopyTo`.
- Feature (std/sql, every backend; decision 0679, task #113): `Db.copy_to`, `Conn.copy_to`, `Tx.copy_to` run `COPY ... TO STDOUT` on Postgres and give the data to a callback, a port of pgconn's CopyTo.

- Feature (std/sql, every backend; decision 0679, task #113): Postgres large objects in a transaction: `Tx.lo_create`, `lo_open` (`sql.LoMode`), `lo_write`, `lo_read`, `lo_seek`, `lo_tell`, `lo_truncate`, `lo_close`, `lo_unlink`, a port of pgx's LargeObjects.

- Feature (std/sql, every backend; decision 0681, task #113): Postgres numeric as `sql.Numeric` (`Finite(coef: big.BigInt, exp)`, `NaN`, `Infinity`, `NegInfinity`), keeping the scale: `Row.numeric`, `numeric_opt`, `sql.parse_numeric`, `sql.numeric`, `Numeric.display`, `to_rat`, `to_float`, `to_int`, and numeric ranges (`Row.range_num`, `multirange_num`, `sql.range_num`, `multirange_num`).

- Feature (std/sql, every backend; decision 0679, task #113): composite and record columns: `Row.fields` and `fields_opt` (each field's text, `None` for NULL), `sql.parse_composite` for a nested field, and the parameter `sql.composite(fields)`.

- Perf (std/crypto, std/otp, native backends): HMAC-SHA384 and HMAC-SHA512 hash in two one shot sums: bench/perf/otp sha512 0.879 of before (host 1 --ab).
- Perf (std/crypto, std/otp, native backends): HMAC-SHA256 builds its pads from the key in place and `otp.hotp` takes its modulus without a loop: bench/perf/otp sha256 0.897 of before (host 1 --ab).
- Feature (std/sql, every backend; decision 0679, task #113): Postgres ranges and multiranges: `sql.Range[T]` (`Empty`, `Span(lower, upper)`) with `sql.Edge[T]` (`Inclusive`, `Exclusive`, `Unbounded`), `Row.range_int`, `range_date`, `range_time`, `Row.multirange_int`, `multirange_date`, `multirange_time` (each with `_opt`), and the matching parameters `sql.range_int` and so on.

- Fixes (std/textproto): a line followed by spaces or tabs at the end of the input is EOF to read_continued_line and ends read_header there, as Go's (they returned the line with its field); read_code_line's and read_response's errors quote the reply line's bytes as Go's %q (\xHH), not its lossy text. Found by TestTextprotoFuzz (task #115).
- Tests (std/textproto): TestTextprotoFuzz (task #115), std/textproto against Go's net/textproto: random and well formed text (header blocks with folded values, bad keys and control bytes, replies of one and several lines, dot-encoded blocks, \n, \r\n and unended lines) read by random series of every Reader method, and canonical_key, trim, dot_encode and Header's add, set, del, get and values: 300,000 cases equal on arm64 and llvm. Registered for stdproven fuzz under textproto, with a stress program (std/evidence/textproto/stress: header, reply, dot-encoding and Header model round trips by 32 tasks).
- Feature (derive Proto): the field option `unpacked` (`xs proto "1,unpacked": List[Int]`) writes a repeated number, Bool or enum one key per element, protoc's proto2 form, byte identical to protobuf-go's; the reader takes both forms as before. It is XO0422 on a field that is not such a List.
- Feature (std/sql, every backend; decision 0679, task #113): `sql.named(q, args, strict)` rewrites `@name` placeholders to `$n` and returns the query with its arguments, for any query method (pgx's `NamedArgs` and `StrictNamedArgs`).

- Tools (scripts/stdproven): race evidence for a module with no module tests and no corpus (websocket and dns, whose servers the test world cannot host until #120) comes from its stress program under --race on real loopback, and race.md says so; with no stress program, or -stress-minutes 0, it refuses as before.
- perf (native runtime, Linux; decision 0676 stage 2): an idle program gives back the memory of a burst of small blocks: the age pass sweeps whole free 4 KiB units to the system, advised MADV_NOHUGEPAGE so khugepaged does not fault them back in, drops the large block cache, and runs on the main thread too. An 80 MB burst then idle: VmRSS 47.6 MB after 3 minutes before, 3.7 MB now (1.9 with XO_THP=off). bench/perf rows within noise or better except jsonmap small 1.028 (code placement: callgrind counts the same instructions).
- Feature (std/sql, every backend; decision 0679, task #113): `Row.date_bound` and `Row.time_bound` with `sql.Bound[T]` (`Finite(v)`, `Infinity`, `NegInfinity`) for infinite dates and timestamps, `Row.mac` (macaddr, macaddr8), `Row.hstore` (`Map[Str, Str?]`), and the parameters `sql.date_bound`, `time_bound`, `mac`, `hstore`; `xid`, `cid` and `xid8` columns now read as `Integer` (they were `Text`: code reading them with `Row.str` reads them with `Row.int`).
- Perf (std/crypto, std/otp, native backends): HMAC-SHA1 runs in one pass and HMAC-SHA256 no longer regrows its state: bench/perf/otp sha1 0.75 and sha256 0.927 of before (host 1 --ab).
- Feature (std/xml): `xml.stream(src, strict)` and `raw_stream(src)`, Go's NewDecoder over an io.Reader: tokens of a document read from a source function (a file, a socket, a body) as it gives bytes, the same tokens as `reader` however the source cuts the document, and the source's error after the tokens before it.
- Fix (std/backoff): a `Backoff` whose multiplier is below 1 shrinks the interval again after it reaches `max_interval`, as cenkalti/backoff's ExponentialBackOff (10s, multiplier 0.5, max 4s gives 10s, 4s, 2s, 1s, 500ms; it stayed at 4s). Found by the new TestBackoffFuzz (task #116); registered for stdproven fuzz under backoff.
- Perf (std/crypto, native backends): `AesBlock.encrypt_block` and `decrypt_block` run in place in their result (one allocation less a block; decrypt_block decrypted four blocks for one): bench/perf/aesmodes block 0.934 of before (host 1 --ab).
- Feature (std/sql, every backend; decision 0679, task #113): typed readers of Postgres types, parsed as pgx's pgtype parses them: `Row.uuid` (`uuid.Uuid`), `Row.date` (`time.Date`, BC years), `Row.time_of_day` (`time.ClockTime`), `Row.interval` (`sql.Interval` with months, days and microseconds, and `duration()`), `Row.prefix` (`netip.Prefix` for inet and cidr), each with an `_opt` form, and the parameters `sql.uuid`, `sql.date`, `sql.time_of_day`, `sql.interval`, `sql.prefix`. Checked against pgx on Postgres 14 and 17 (scripts/pg-diff.sh's new TYPED cases).

- Feature (std/protowkt): `new_mask`, `FieldMask.append` and `FieldMask.is_valid`, fieldmaskpb's New, Append and IsValid, checking a field mask's paths against a std/protodesc message.
- Feature (std/multipart): a streaming `Writer` (`writer(boundary)`, `create_part`, `create_form_field`, `create_form_file`, `write_field`, `close`) and `file_content_disposition`, Go's multipart.Writer, for multipart bodies such as multipart/mixed responses sent part by part.
- Feature (std/protodesc): `build(f, name, deps)`, the FileDescriptorProto protoc writes for a file std/protoparse parsed (byte for byte on 47 files). std/protoparse keeps options, ranges, `extend` blocks and public and weak imports; a proto2 `map` field no longer needs a label (it was an error).
- Feature (std/json, std/big): `json.Number`, a JSON number kept as its text (Go's json.Number), usable as a field and as a `derive Json(via: json.Number)` proxy; std/big's BigInt encodes and decodes as Go's bare JSON number (decision 0673).
- Feature (std/log, every backend; decision 0678): groups, as log/slog's: `log.group(fields)` as a field value and `Logger.with_group(name)`; text records write dotted keys (`req.method=GET`), JSON records nested objects, a handler sees `Value.Group` in `Record.values` and dotted keys in `Record.fields`. Breaking for a `match` on `log.Value` with no `_` arm: add a `Group(fields)` arm (recurse, or read `Record.fields`).

- Perf (std/crypto, native backends): a BLAKE2b digest compresses its short last block where it lies instead of copying it into a padded block: bench/perf/blake2b small 0.882 and keyed 0.934 of before (host 1 --ab, 9 rounds), large messages unchanged.
- Perf (xo build, Go backend): builds started together on a cold Go cache compile the generated runtime package once per runtime variant, the others waiting on a lock and reusing it (26 concurrent builds had each compiled it, past 120 s and 32 GB); `XO_GO_RT_LOCK=off` turns the lock off.
- Tests (std/trace): TestTraceFuzz (task #115), std/trace against a Go model of its documented behaviour (it has no Go counterpart): seeded scripts over a scripted clock and random source (draws all zero, zero at the ends, short; clocks going back; negative durations; caps from -1 to 7; ends twice, changes after an end) check Ring.record and spans (cap, newest first, n, the minimum), Recorder ids (one draw for a new trace, a redraw for a zero id), attributes (last value wins in place), OpenTelemetry Go's status rules, end once, and each span's JSON (optional fields present exactly when set, decoding back equal): 90,000 scripts (3.5M steps) as documented on arm64 and llvm, no bugs (three mutations caught). Registered for stdproven fuzz under trace, with a stress program (std/evidence/trace/stress: 32 tasks sharing one Ring, 1.9M spans recorded and 56M read back in a minute on the Mac).
- Tests (std/netip): TestNetipFuzz (task #90), a differential against Go's net/netip and net's SplitHostPort and JoinHostPort on seeded texts (IPv4 with leading zeros, values past 255, wrong field counts and signs; IPv6 with every placement of "::", short and long groups, IPv4 tails and zones; prefixes with bits out of range and badly written; addr:port with brackets right and wrong; host:port with brackets and colons anywhere; raw bytes; pairs to compare), a third of them changed, biased to the ranges the predicates test: every accessor, predicate, Prefix, WithZone, Next, Prev, Masked, Contains, Overlaps and error text equal Go's over 300,000 cases on arm64 and llvm (a changed private range is caught). Registered for stdproven fuzz under netip, with a stress program (std/evidence/netip/stress: round-trip identities over 32 tasks).
- Fixes (std/amqptest): a lock that runs out counts as a delivery and past the maximum dead letters the message (it was delivered again); a broker task delivers to a waiting receiver when a lock runs out or a scheduled message comes due; settling a delivery whose message came back under a new lock is message-lock-lost (it was accepted); closing a link or losing a connection after a lock ran out keeps the delivery counted; azservicebus's dead letter (`com.microsoft:dead-letter` with the reason in the error's info) sets the reason and description, which a dead lettered message carries in its DeadLetterReason and DeadLetterErrorDescription application properties, where azservicebus reads them. Found by TestAmqptestFuzz (task #115).
- Fixes (std/amqp): a receiver's credit tops up to its target less the deliveries it holds (it granted the whole target on each receive, so its prefetch grew without bound and Service Bus's locks ran out in it). Found by std/evidence/amqptest/stress.
- Tests (std/amqptest): TestAmqptestFuzz (task #115), the broker driven by go-amqp v1.7.0 (vendored in scripts/amqptestdiff/go) against a model of Service Bus's queue semantics: sends, peek-lock and receive-and-delete receivers, accept, release, modify, reject and azservicebus's dead letter, stale settles, receivers closed holding locks, the clock jumping past the locks, and the broker's view (ready, locked, deferred, dead letters with their reasons): 9,000 scripts (242,000 steps) as the model on arm64 and llvm. Registered for stdproven fuzz under amqptest, with a stress program (std/evidence/amqptest/stress: 16 producers and 16 peek-lock consumers, 270,000 messages in 2 minutes, each accepted once or dead lettered).
- Feature (std/metrics): `instrument_round_tripper_trace(it, clock)` and `InstrumentTrace` (promhttp's InstrumentRoundTripperTrace, decision 0677): an observer per client trace event, given the seconds from the send's start.
- Feature (std/http): `Request.with_trace(on)` and `TraceEvent` (Go's net/http/httptrace, decision 0677): a client exchange's events (GetConn, GotConn, DNS, connect, TLS handshake, WroteHeaders, WroteRequest, GotFirstResponseByte, Got100Continue, PutIdleConn), each with the time the transport saw it, given to `on` in order when `send` returns or `open` returns the head, and the rest when an opened body ends or closes; on every backend.
- Fix (std/dns): an answer with REFUSED, NOTIMP or another RCODE than NOERROR, NXDOMAIN and SERVFAIL is `server misbehaving`, and a lame referral `lame referral`, as Go's; both were `cannot unmarshal DNS message`. A TXT record whose string runs past its RDLENGTH fails `lookup_txt`, as Go's; the other records came back. Found by the new TestDnsFuzz (task #90), a differential against Go's net.Resolver on seeded answers from a fake server: MX, TXT, SRV and PTR records with names that are domain names or not, compressed and written out, TXT strings empty, long and not UTF-8, RCODEs, lame referrals and truncated answers retried over TCP, and a quarter of the cases changed past the question (RDLENGTH, cuts, changed bytes, compression pointers, ANCOUNT). Registered for stdproven fuzz under dns.
- Feature (std/http): `http.dump_request`, `dump_request_out` and `dump_response`, Go's httputil.DumpRequest, DumpRequestOut and DumpResponse byte for byte (for debugging).
- Fix (compiler, arm64): a call returning its result and a `var` parameter's new value through memory, whose result was returned whole (the out of line `List.remove_at` of an element over about 30 words, at its last element), returned zero words for the result and faulted in a later drop; it is now loaded before use.
- Feature (std/tls): `tls.Dialer{config, timeout}` and `Dialer.dial(net, addr)`, Go's tls.Dialer: `dial_config` with a stored configuration and the dial and handshake limit.
- Fix (std/multipart): `parse_form` goes on after a part it skips (no name) whose quoted-printable data does not decode where Go's ReadForm does: from what the decoder's 4,096 byte reader had read of the part, as Go's partReader scans only what its own 4,096 byte buffer holds. It went on from the end of the part's data, so a form Go refuses (`multipart: unexpected line in Next()`) was read. The reader now keeps Go's buffer window for a body in memory (the scan's search for a partial boundary looks only at the window's tail, as Go's can only match there: parse's bench time is unchanged). Found by the new TestMultipartFuzz (task #90), a differential against Go's mime/multipart Reader (NextPart read whole, and ReadForm) on seeded bodies: preambles, delimiters with padding and either line ending, headers of every kind (folded, no colon, not UTF-8, RFC 2231 file names, quoted-printable), data with near-boundaries and bad escapes, parts past the buffer, cut and changed bodies, more than 1,000 parts. Registered for stdproven fuzz under multipart.
- Perf (`use c`, native backends): a C call marks the worker as in C inline in its adapter, with relaxed stores, instead of two calls into the runtime (decision 0675's marks): std/sqlite point lookups 0.982 and scans 0.970 of before (host 1 --ab, bench/perf/sqlite, 9 rounds), about what removing the marks entirely gives (0.985, 0.967). Windows keeps the runtime calls.
- Feature (std/http): `http.timeout_handler(clock, d, msg)`, Go's TimeoutHandler as middleware (503 with Go's Timeout page or msg when the chain has not answered within d).
- Fix (std/smtp): a server reply is read as Go's net/textproto reads it. A line that is not UTF-8 is read as sent (it was read as "", a short response, so a greeting or EHLO with such a byte failed or fell back to HELO); a reply's error quotes the bytes as sent, also from AUTH (`535 "no \xff"`, as Go's; AUTH's had U+FFFD); a last line the server ends without CRLF before closing is a line (it was `EOF`). Found by the new TestSmtpFuzz (task #90), a differential against Go's net/smtp SendMail with a fake server: senders, recipients and messages (dots, bare CR and LF, bytes that are not UTF-8, CR or LF in an address), PLAIN and CRAM-MD5 with well formed and broken challenges, every reply's code passing or failing, multi-line replies, and a quarter of the sessions with one reply changed (LF alone, short lines, codes that are not codes, continuations with another code, controls, long lines) or the connection cut; the server's transcript of each session must be the same too. Registered for stdproven fuzz under smtp.
- Perf (prelude and std/term, native backends): `env.get` looks the process environment up in an index built on first use, as Go's map, not a scan of every entry, and on macOS `stdout_is_tty` and its siblings ask TIOCGETA through ioctl as golang.org/x/term does (the C library's isatty took 1.7 times as long); a `term.Painter` wraps text with one allocation. `term.color_enabled` went from 2.74 to about 1.07 times its Go twin's time, painting from 1.82 to 1.00.
- Fix (compiler, native backends, build cache): a build that shared the back-end cache with other programs could fail at random (about 1 in 1,300 goldens): `runtime call \`zero_val.T\`` or an index fault in `raises` (add_landings). A function replayed from the front end cache could reach the landings with its large result's shared zero value (`zero_val.T`) not made: the landings made it past the end of the list the pass reads, and the cleanup cache restored another program's unwind exit, which called it, where it was absent (its key left that out). The landings now write that zero inline, and the cleanup cache's key says whether each result's `zero_val.T` is there.
- Fix (std/websocket): a frame whose 64-bit length has its top bit set is `websocket: read limit exceeded`, as gorilla/websocket's; it faulted (an Int overflow decoding the length). Found by the new TestWsFuzz (task #90), a differential of the client against gorilla/websocket v1.5.3 on seeded frames from a fake server: fragmented text and binary messages around the 125, 64 KiB and 1 MiB edges, pings and pongs between fragments, close frames with valid and invalid codes and reasons, and a third of the cases changed as a hostile server could (reserved bits, opcodes, masks, fragmentation order, control frame rules, length forms, cut and changed bytes). Registered for stdproven fuzz under websocket.
- Perf (native backends, arm64): a `defer`'s 5 second check reads the CPU's timer count (cntvct_el0, one instruction) instead of the monotonic clock twice: std/task's `Semaphore.with` 0.575 of before (host 1, --ab, bench/perf/task sem).
- Feature (std/protojson): `Opts.multiline` and `Opts.indent` write one member per line, as protobuf-go's Multiline and Indent.
- Fix (std/protoparse, xo proto gen): the generated code compiles (it carried an unused `use std/protobuf`, XO0110), its types and fields are `pub`, and a message of another file given in the same `xo proto gen` run resolves (`protoparse.gen_set`, `import public` followed).
- Feature (std/protojson): `Opts.emit_unpopulated`, `Opts.allow_partial` and `Opts.recursion_limit`, as protobuf-go's EmitUnpopulated, AllowPartial and RecursionLimit.
- Feature (std/protobuf): `protobuf.size(v)` (proto.Size, without marshalling) and `protobuf.merge_from(dst, src)` (proto.Merge).
- Feature (std/protowkt): protobuf-go's well known type helpers: `timestamp_of`, `Timestamp.as_time` and `check_valid`, `duration_from_nanos`, `Duration.as_nanos` and `check_valid`, `pack_any` and `Any.unpack`, `message_is`, `message_name`, field mask `normalize`, `union_masks`, `intersect_masks`, and `Value`, `Struct`, `ListValue` to and from `json.Value`.
- Fix (std/sqlite, native backends): a busy database waits its `_busy_timeout` again with many clients: SQLite's busy handler slept inside the C call, holding a worker, and the runtime's preemption signal cut each sleep short, so with every worker waiting there the task holding the lock could not finish and `SQLITE_BUSY` came back within a second (64 clients over 8 pools on 2 workers). A busy step is now retried in Xo, parked on the runtime's timers between tries.
- Perf (std/sql MySQL and Postgres, native backends): a read asks for what the next packet lacks (4 KiB to 1 MiB), not 64 KiB, so a short reply no longer takes a large block (the sql stress program's large-block cache went from 15 mappings to none).
- Behavior (std/random): `normal` and `exp` draw one `r.int(Int.min, Int.max)` a try and split it as Go's NormFloat64 and ExpFloat64 split their Uint64, where they drew two ints; a seeded `Rand` (a test's) now gives other values for the same seed, still Go's draw for draw on Go's stream. About 0.6 of the instructions per value (bench/perf/random).
- Fix (native backends, `use c`): a C call is no longer interrupted by the scheduler's preemption signal (a C nanosleep beside busy tasks returned early with EINTR, so SQLite's busy timeout ran out in milliseconds), and a task blocked in a C call no longer holds one of the XO_THREADS slots: after a monitor tick another worker runs the waiting tasks (decision 0675).
- Feature (std/http, std/brotli; decision 0674): `http.encoded_responses(token, min_size, whole, stream)` applies gzip_responses' rules for any Content-Encoding, with `http.BodyCoder` for streams; `brotli.responses(min_size, quality)` serves `br` with it (wrap it inside gzip_responses: `r.wrap(http.gzip_responses()).wrap(brotli.responses())`).
- Feature (std/brotli): `brotli.Decompressor` (`brotli.decompressor(max_size)`, `write`, `finish`), a streaming decoder whose output and errors are `decode`'s for the whole input, holding a meta-block and the window rather than the stream.
- Feature (std/brotli): `brotli.Compressor` (`brotli.compressor(quality, window)`, `write`, `flush`, `finish`), a streaming encoder byte identical to andybalholm/brotli's Writer for the same Write, Flush and Close calls.
- Fix (std/sql, Postgres): a DataRow with another number of values than its RowDescription has columns, or a DataRow before any RowDescription, is an error and breaks the connection, as a server can only send it by fault (a named statement's exec, an Execute without Describe, still takes its bare DataRows); the first faulted (XO-F010, a poisoned mutex in the cursor's close) and the second came back as a row. Found by the new TestPgFuzz (task #99), a differential of the driver against pgx's pgconn on seeded result sets from a fake server: about 22 column types at their edges, NULLs, notices, errors, and a third of the cases changed as a hostile server could (cut, changed bytes, wrong lengths and counts). Registered for stdproven fuzz under sql. scripts/pgdiff takes PG_FRESH=1 (a connection per statement) and its reference keeps a no-row result's columns.
- Fix (macOS, XO_PROF=cpu): the CPU profiler's sampler no longer crashes the program (SIGSEGV in mac_sample, about 1 run in 10 at 5000 Hz): its walk of a thread's stack stops at the end of the stack's mapping.
- Fix (std/cron): a field's number gives Go's strconv.Atoi error (a syntax error after a long digit run that fits a uint64; 9223372036854775800 to ...807 accepted).
- Fix (std/log): native JSON records escape `<`, `>` and `&` and write Float fields as encoding/json does, as the Go backend's.
- Fix (std/template): `{{continue}}` in an inner range's `{{else}}` acts on the enclosing range (a `{{break}}` there ends only that range, as in Go), and `printf` pads each part of a complex number, as in Go.
- Fix (std/regexp): a pattern with a backslash before a non-ASCII rune (`[\é]`, `\日`) fails with Go's `invalid escape sequence` instead of faulting.
- Fix (std/rate): a reservation whose time to act falls past 2262 (a limit near 1e-9) gives Go's delay and its cancel restores Go's tokens: the limiter keeps Go's wider instants.
- Fix (std/cron): an `@every` spec whose duration does not parse fails with robfig/cron's text (Go's `time: unknown unit "x" in duration "1x"`, `time: missing unit ...`, `time: invalid duration ...`), and a duration with spaces around it (`@every  5m`) is an error, as in robfig/cron.
- Fix (std/html, std/htmltok): `&bsol;` unescapes to one backslash (it gave two), and `&nLt;` and `&nGt;` stay as written, as in Go's html package, which leaves them out (they gave U+226A or U+226B and U+20D2).
- Feature (std/htmltok, std/htmlparse): x/net/html's Tokenizer.Text, TagName, TagAttr, the String methods and UnescapeString; Node's InsertBefore, AppendChild, RemoveChild, Ancestors, ChildNodes and Descendants as `Tree` methods on node indexes. Fix (std/htmltok): `token()` takes a tag's data as Go's Token does, so a second call gives an empty token.
- Feature (std/http): `Request.basic_auth()`, `Request.with_basic_auth(user, password)` and `without_header(name)` on Request and Response (Go's BasicAuth, SetBasicAuth and Header.Del).
- Feature (`xo vet`): note XO0922 marks std/json `encode` output written beside a `<script` literal without `json.html_escape`, where a value holding `</script>` would close the element.
- Feature (std/cbor, compiler; decision 0665): `derive Cbor(tag: N, tag_rule: optional | required | ignored)` writes a struct or enum as CBOR tag N and checks the tag on decode, as fxamacker's TagSet does.
- Breaking (std/netip): `ParseErr` keeps Go's parts (`what`, `input`, `msg`, `at`, as Go's ParseError) and builds its text only in `display()`, so a failed parse no longer formats a message. `msg` is now the reason alone (`IPv4 address too short`); code that read `e.msg` for the whole text (`ParseAddr("1.2.3"): IPv4 address too short`) calls `e.display()` instead.
- Feature (prelude, every backend; decision 0671): `List[T].filled(n, x)` makes n copies of x, as Go's `make([]T, n)` and a fill: a List[UInt8] or List[Int] of 64 elements or more is filled in one memory write on the native targets (128 MiB of bytes in 101M instructions, 1.44G with pushes). std/brotli's encoder uses it for its ring buffer and hash tables.
- Feature (std/big): `BigRat` and `BigFloat` encode and decode as JSON strings, as Go's encoding/json writes `*big.Rat` and `*big.Float` (`"-3/4"`, `"1e+100"`). Fix (compiler): a std type's `derive Json(via:)` now applies in programs that import it (it was ignored natively and broke the Go build).
- std/ui (Early): a navigation or form that waits marks the page `data-xo-busy` and `aria-busy`, disables a POST form's buttons, and shows a thin progress bar after 150 ms (`--xo-progress` sets its color).
- Fix (native backends, memory): a short `Conn.read(max)` result no longer keeps a buffer of `max` bytes: a 300 byte reply to `read(65536)` held 64 KiB. A read that fills less than half of `max` is copied to its own size.
- Perf (native backends; decision 0669): `Rand.int`, `float` and `bool` draw from a per-thread ChaCha8 keystream (Go's math/rand/v2 runtime generator, with fast key erasure) seeded from the operating system, instead of one system call per draw: std/random's normal 380.5 to 18.88 ms for 10^6 draws on linux/arm64 (0.050). A forked child never repeats its parent's values; `Rand.bytes` still reads the operating system's generator on every call.
- std/ui (Early): server pages can join std/ui navigation (`ui.plain`, or `data-xo-page` with `ui.runtime_url`): GET forms submit in place (`data-xo-submit-on-input` for search as you type), POST forms follow a 303 and show a 422 in place, and `data-xo-frame` updates one region (decision 0670).
- std/ui (Early): the runtime and wasm client are served at content stamped URLs and cached for good; an open page reloads onto a new build once nothing waits to be sent (`data-xo-stale` meanwhile); a page syncs as soon as its live socket reconnects instead of up to 30 s later.
- std/ui (Early): a same-origin link to another std/ui page no longer reloads the browser page: the runtime fetches it, patches it in and keeps history and scroll (decision 0668); add `data-xo-reload` to a link that must load normally.
- Feature (std/brotli, every backend; decision 0666): `brotli.encode(data, quality, window)` writes a Brotli stream at qualities 0 to 11, byte for byte andybalholm/brotli's Writer output (one Write and Close). On linux/arm64 it takes 1.4 (quality 1), 13.8 (6) and 1.9 (11) times Go's wall time for now (bench/results/brotli-encode-vs-go-2026-11-15.md).
- Perf (std/ui, Early): the runtime patches each new view into the page instead of replacing it, so focus, typed text, scroll positions, open `<details>` and selections survive updates (give list items a `data-key`), and a sync with nothing new is about 100 bytes (`Sync.same`) instead of the whole view.
- Fix (checker): a native `xo build` or `xo run` reports the flow errors (XO0520 lost update, XO0804, moves) in a dependency's function bodies it reaches, as `--backend=go` and `xo check` of the dependency did; such a dependency built before (decision 0517 bodies skipped the flow passes). A dependency with one now fails the build: fix the reported body.
- Fix (std/ui, Early): a click could be lost when a sync replaced the view between pointerdown and pointerup; the runtime now waits until the click has run.
- Feature (std/ui, Early): `Host.apply(msg)` applies the server's own Msgs (data from a database, a timer) and wakes live pages; `host(keep:)` bounds the sync log (default 10000 entries; a host's log used to grow without bound), and `host(signin_url:)` sends a signed-out page request to the app's sign-in page.
- Fix (native backends, miscompile): two `var` arguments that are disjoint places of one variable (`set_both(s.a, s.b)`, nested fields, two literal list indexes, a `var` receiver on one field with an argument from another, a call through a function value) kept only the last argument's new value on arm64 and LLVM; every write back now lands, as on the go backend.
- Perf (std/big, native backends): BigFloat.sqrt up to 392 bits runs its Newton steps in fixed width buffers made once per call, and a result that rounds up adds one in its own words: sqrt at 256 bits 0.635 of before on linux/arm64 (xo bench --ab, 3 rounds).
- Fix (xo vet): XO0703 no longer reports `uses fx` as never performed when fx is an effect parameter of the method's receiver type and the body performs it through a field of an interface type over fx (removing it, as the warning suggested, failed `xo check` with XO0701).
- Feature (prelude, every backend; decision 0667): `BytesBuilder.write_list(l, from, to)` and `Bytes.from_list(l)` copy a `List[UInt8]` in bulk, 25 times fewer instructions than a `write_byte` loop on 64 KiB runs (arm64).
- Feature (std/brotli, every backend; decision 0666): `brotli.decode(data, max_size)` reads a Brotli stream (RFC 7932), ported from github.com/andybalholm/brotli with its errors (`brotli: PADDING_1`, `unexpected EOF`, ...). The encoder follows.
- Feature (std/ui, Early, decision 0664): `ui.host(app, auth:, allow:, redact:)` puts an App behind sign-in: `auth` names each request's principal (401 without one; a client id stays with its first principal, 403 otherwise), `allow(model, principal, msg)` refuses Msgs before update (an overturned prediction for the sender; `data-xo-refused`), and `redact(model, principal)` shapes what each principal sees.
- Perf (std/crypto, native backends): `crypto.digest` of SHA3-224 to 512 and legacy Keccak keeps the hash state in the thread's scratch memory and allocates only the digest: short messages (bench/perf/sha3 small) 0.855 of before on linux/arm64 (xo bench --ab, 3 rounds).
- Feature (std/crypto, every backend): `crypto.ed25519_private_key(seed)`, Go's 64 byte private key (`ed25519.NewKeyFromSeed`: the seed, then its public key). `ed25519_sign` with it does one base point multiplication per signature where the 32 byte seed takes two: make it once for a key that signs many messages.
- Feature (decision 0663): `const CLIENT: Bytes = embed.build("example.com/app/client", "wasip1/wasm")` builds a package of the module for wasm with the program and embeds the output, so one `xo build` gives a server whose std/ui client is always built from the same source (examples/ui-todo). New error XO1519.
- Perf (std/ui, Early): a predicting client's module is served gzipped with an ETag (304 on a repeat visit), preloaded from the page head and compiled while it streams: prediction is ready in about half the time on a slow network (721 ms instead of 1,566 ms on slow 4G for examples/ui-todo).
- Fix (std/otp): `uri` escapes as pquerna/otp does (`issuer=Snake%20Oil`, not `Snake+Oil`; a `/` in the label stays). Authenticator apps read both forms.
- Feature (std/otp): `hotp_uri`, the `otpauth://hotp/` key URI.
- Fix (std/tls, std/http, decision 0662): the tls config hooks (`verify_peer_certificate`, `verify_connection`, `get_client_certificate`, `get_certificate`, `get_config_for_client`, `key_log`), `Client.with_verify_conn` and `ReverseProxy.with_rewrite` take `uses sync` functions, so a hook that records what it saw in a captured Mutex or Chan type checks again; std/native's exemption from the capture rule is gone (seed 0.52.0). Breaking only for code that stores one of these hooks in a variable typed without `uses sync`: add it.
- Feature (std/cbor): `encode_sorted` with RFC 7049's length first key order, a stream `Encoder` that writes indefinite length items, and `diagnostic_with` (byte strings in base32, base32hex or base64url).
- Feature (std/cbor): big integers: `from_big`, `Value.to_big`, `DecodeOptions.reject_bignum`.
- Fix (std/cbor): `unmarshal` reports a built in tag over the wrong content with fxamacker's text (`tag number 0 must be followed by text string, got ...`), not `cbor: cbor: invalid content of tag 0`.
- Feature (std/cbor, derive Cbor): `cbor.Raw` fields keep an item as its bytes (fxamacker's RawMessage).
- Fix (std/cbor): `decode`'s reserved additional information error names the type as Go does (`for type positive integer`, not `for major type 0`).
- Feature (std/cbor): times as RFC 3339 text or epoch numbers, tagged or not: `from_time_as`, `Value.to_time`.

- Perf (arm64 backend, linux and freebsd): read modify write atomics (Atomic.add, swap, compare_and_swap, Mutex and the task runtime's counters) are inline in a program linked with no C library: a test of the CPU's LSE bit, then the one ARMv8.1 instruction, else a load and store exclusive loop, as Go's arm64 atomics; they were calls of libgcc's outline helpers. The unwinding check after a call that may be canceled is inline on linux and darwin (the context's word, not a call of ctx_unwinding). A labelled std/metrics Counter.inc on linux/arm64 host 1: 0.935 of its wall time (`xo bench --ab`, 0.923 to 0.938).
- Fix (std/gif, native backends): the `gif: can't recognize format "..."` error quotes the version bytes as Go does (`\a`, `\b`, `\f`, `\v`, printable UTF-8 kept); it wrote `\x07` and escaped UTF-8. Found by the new gif fuzz harness (std/changes/gif.md).
- Feature (std/metrics, every backend): `curry_with` and `must_curry_with` (client_golang's CurryWith) and `delete_partial_match` on every instrument, and the bucket helpers `linear_buckets`, `exponential_buckets` and `exponential_buckets_range`.
- Feature (std/metrics, every backend): label constraints (`constraints: {"path": normalize}` on `counter`, `gauge`, `histogram` and `summary`, client_golang's ConstrainedLabels) normalize a label's values before the series is found.
- Fix (std/sql MySQL, native backends): bytes after a text row's last value are a malformed row again (`Conn`), as go-sql-driver master since 96884ae; the parity change earlier today followed v1.10.1, which ignores them.
- Feature (std/metrics, every backend): `Registry.wrap(prefix, labels)` (client_golang's WrapRegistererWith and WrapRegistererWithPrefix) and untyped series (`untyped_func`, `Kind.Untyped`). Breaking for a `match` on `metrics.Kind` with no `_` arm: add a `Kind.Untyped` arm.
- Feature (std/metrics, every backend): histogram and summary collectors (`Kind.Histogram`, `Kind.Summary`; Sample's `count`, `sum`, `buckets`, `quantiles`), sample timestamps and created times (OTLP start times); OTLP summaries now carry their quantiles for collectors.
- Feature (std/metrics, every backend): `metrics.gather(registries)` merges several registries into one scrape (client_golang's Gatherers), returning the text and a `MultiError` of the families and series it left out.
- Feature (std/metrics, every backend): the handlers gzip the exposition when the scraper accepts it (`offer: [Compression.Identity]` turns it off); `middleware(..., sizes: true)` observes request and response sizes; `client_send(clock)` instruments an http.Client's sends; `runtime_collector()` and `build_info(...)` register heap and build info gauges.
- Feature (std/metrics, every backend): OpenMetrics exposition (`open_metrics()`, `handler(open_metrics: true)`) with exemplars (`exemplar`, `add_with_exemplar`, `observe_with_exemplar`, `Sample.exemplars`, the middleware's `exemplar_of`); `process_collector(clock)` with `update(proc)`.
- Feature (std/metrics): `pid_collector` and `pid_from_file` export another process's CPU, memory and start time from /proc (Linux).
- Feature (std/metrics, every backend): the protobuf exposition (`protobuf()`, served to scrapers that ask for it first) with native histograms from collectors (`native_histogram`, `Sample.native`).
- Feature (std/ui, Early): the browser predicts: build the App's client program (`fn main(os: Os) ! { ui.client_main(os.stdio, app())? }`) with `--targets=wasip1/wasm` and pass it to `ui.host(app, client: bytes)`; each click shows at once (about 1 to 6 ms), offline too, and confirmed Msgs show as waiting (`data-xo-awaiting`). examples/ui-todo is now a module with todo/, server/ and client/.
- Fix (std/ui, Early): two tabs of one browser shared a client id, so once a second tab opened, Msgs the tabs sent with the same seq were dropped; each tab is now its own client.
- Breaking (std/sql, every backend; decision 0662): the callbacks of `each`, `copy_from`, and `open`/`open_driver`'s `on_notice` and `on_trace` are `uses sync` function types, so closures that capture an Atomic or a Mutex pass again (the sql corpus failed XO0701 on main since 0662).
- Fix (std/sql MySQL, native backends): the pool checks an idle connection before it reuses it, as go-sql-driver's connCheck: one the server closed while idle (wait_timeout) is dropped and another taken, where the statement failed with `Conn` ("connection reset by peer").
- Fix (prelude, every backend): `File.read_at(offset, max)` returns max bytes, fewer only when the file ends first, as Go's ReadAt; it returned at most 1 MiB.
- **Breaking** (language, decision 0662): a pure function value is deterministic. A closure that uses a captured `Chan`, `Mutex` or `Atomic` (or a value holding one) performs the new effect `sync`, which a pure function type refuses (XO0701, with a note on the capture). What to do: give the callback type `uses sync` when it is called from other tasks on purpose (`fn() -> Float uses sync`), add `sync` to a closure's own `uses` clause (`xo fix` does it), or pass the shared value as an argument instead of capturing it. Declared functions are unchanged: they use shared state without declaring `sync`. std callback types that now say `uses sync`: `FakeNet.handle` and `handle_tls` handlers, `metrics` `gauge_func`, `counter_func` and `collector` (and the types `handler`, `handler_at` and `middleware` return), and the types `trace.Ring.middleware` and `handler` return.
- Fix (std/sql MySQL, native backends): text-protocol values convert as go-sql-driver's: an integer, FLOAT or DOUBLE column whose text does not parse is the query's error (Go's strconv text, `SqlErr.Driver`) where it was a Text value, a FLOAT is read as a float32, a DATE, DATETIME or TIMESTAMP with parseTime follows parseDateTime (malformed text is an error, 2024-02-30 is 2024-03-01), and bytes after a row's last value are ignored. Found by the new TestMysqlFuzz (go-sql-driver v1.10.1 over a fake server).
- Feature (std/sql, every backend): `Row.values()`, the row's values in column order (Go's Rows.Scan into []any): the one way to the second of two columns that share a name.
- Feature (std/ui, Early): confirmed Msgs: `ui.app(init, update, view).confirming(fn(m) { ... })` marks Msgs a client must not predict (a payment, a booking); `Replica.awaiting()` lists them until the server answers. Breaking: an `ui.App{...}` literal now needs `confirm`; build Apps with `ui.app(init, update, view)`.
- Feature (language, std/asn1, every backend): `derive Asn1` (decision 0661): `asn1.marshal(v)`, `asn1.unmarshal[T](der)` and `asn1.unmarshal_prefix[T](der)` (with Go's MarshalWithParams/UnmarshalWithParams tag text as `params`) encode and decode a struct as Go's encoding/asn1 does, with Go's tag text as the field's `asn1 "optional,explicit,tag:0"` string (an unknown option is a compile error). Field types include `time.Civil` for times of any year (RFC 5280's `99991231235959Z`), `asn1.Enumerated` and a first `asn1.RawContent` field.
- Feature (std/asn1, every backend): struct fields as Go's Unmarshal and Marshal read and write them: `asn1.field("optional,explicit,tag:0", kind)` reads Go's tag options, `FieldReader.next` reads one field of a SEQUENCE (explicit and implicit tags, optional fields, SET OF, RawValue, RawContent through `last`), `Value.with_field` writes one, and `BitString` is the field type for a BIT STRING (decision 0661).
- Fix (std/asn1): `Value.Printable(s).der()` writes a `*`, as Go's Marshal does with `printable`; it refused it.
- Feature (std/ui, Early): live updates: `mount` adds a websocket (`prefix/_xo/live`) that tells browsers when the server's model changes, so other tabs update in milliseconds instead of on the next 2 s poll.
- Fix (std/crypto): RSA PSS (`sign_pss`, `verify_pss`, the `_pss_digest` pair) takes BLAKE2b and RSA-OAEP takes BLAKE2b and legacy Keccak (Keccak only as its own MGF1 hash), as Go; PKCS #1 v1.5 still refuses both. Timing row bench/perf/blake2b against x/crypto.
- Feature (std/ui, Early): `ui.host(app, title, css).mount(router)` serves an App: the server-rendered page, a browser runtime and a JSON sync endpoint; `ui.field(name)` puts a form value in a Msg. Until decision 0659's stage 3 the browser is a thin client: it queues Msgs in localStorage while offline, sends them on reconnect, and shows the server's view. New example: examples/ui-todo.
- Feature (std/jwt, every backend): JWE compact tokens, `jwt.encrypt`, `jwt.decrypt` and `jwt.peek_jwe_header` (RFC 7516 and 7518 after go-jose v4: RSA-OAEP, AES and AES-GCM key wrap, PBES2, ECDH-ES, dir; AES-CBC-HMAC and AES-GCM), and the error `JwtErr.Decrypt` (decision 0660).
- Perf (std/crypto, native backends): AES-GCM keeps a small message's counter and GHASH state in the thread's scratch memory instead of three small Lists: aead gcm_small 0.798 of before on linux/arm64 (xo bench --ab, 3 rounds).
- Feature (std/ui, new module, Early, every backend): the core of a local-first UI (decision 0659 stage 1): `ui.App` (init, a pure `update`, a `view`), `Html` views rendered with escaping and no raw HTML, `ui.on` events, `ui.page` for the server-rendered first page, and the reconciliation protocol as pure values (`ui.server`, `ui.replica`): clients predict at once, the server applies each Msg once in arrival order, clients replay its log. Transport and the browser runtime come later.
- Feature (std/otp, every backend): `Key.image(width, height)`, the key's URI as a QR code (pquerna/otp's Key.Image, a port of boombuler/barcode's QR encoder), a `png.Image`.
- Feature (std/big, every backend): `big.jacobi(x, y)`, the Jacobi symbol (Go's big.Jacobi).
- Feature (std/mime, every backend): RFC 2047 encoded words, `mime.encode_word`, `mime.decode_word` and `mime.decode_header` (Go's WordEncoder and WordDecoder).
- Fix (xo test --std-module, native backends): after an edit of a std module, the test binary ran the old code of the module's interface method thunks, generic instances and `xo.*` helpers (std's prebuilt test variant's copies, kept over the program's new ones), so a test could pass against code that no longer existed. The program's definitions now replace the variant's.
- Fix (build cache): a closure's front end cache entry that called a Map helper another body made first (std/metrics' cells_of and series_of closures, `xo.maph.logget[Map[Str, Int]]`) replays in a program where nothing made the helper yet: the entry records the helper as made whole. Before, the build warned "did not replay" and was made again without the cache (never wrong code).
- Feature (std/regexp, every backend): `Regex.captures_all`, `captures_index`, `captures_all_index`, `find_all_index` and `replace_all_with` (Go's FindAllStringSubmatch, FindStringSubmatchIndex, FindAllStringSubmatchIndex, FindAllStringIndex, ReplaceAllStringFunc).
- Feature (prelude and std/time, every backend): `Duration.hours()`, `minutes()` and `micros()` (Go's Hours, Minutes, Microseconds), and the layouts `time.RFC1123Z` and `time.DATE_TIME` with their `_LAYOUT` forms.
- Feature (std/sql, every backend; decision 0648 item 16): `db.stats()` returns `sql.PoolStats` (Go's DB.Stats, pgxpool's Stat), and `sql.open(..., on_trace: Some(h))` and `open_driver` call `h` with a `sql.TraceRecord` as each pool, query, exec, prepare, batch and copy operation ends (pgx's tracers), with its start and length for std/trace spans.
- Fix (std/sql, native backends): a task cancelled while it gave a connection back to the pool lost a permit, so after `max_open` such cancellations every call waited forever; the permit goes back without a cancellation point now.
- Fix (xo vet): `xo vet --cost --std-module=M` notes the costs in M's own files with every function of M lowered (it vetted the current directory as a program and ignored the module); a module without tests works too.
- Feature (std/sql, every backend; decision 0648 item 15): `db.batch(queries)` sends `sql.BatchQuery` values at once on one connection (pgx's SendBatch; Postgres in one round trip per 32 KiB) and returns a `ResultSet` per query with its rows and `rows_affected()`, atomic outside a transaction; `db.pipeline(batches)` sends several atomic batches at once with a result per batch (pgconn's Pipeline); `Conn.batch`, `Conn.pipeline` and `Tx.batch` too.
- Breaking (std/sql, drivers written in Xo): `DriverConn` gains `pipeline`. Add `fn pipeline(self, batches: List[List[sql.BatchQuery]], in_tx: Bool) -> List[Result[List[sql.DriverResult], sql.SqlErr]] ! sql.SqlErr { Err(sql.SqlErr.Driver(msg: "no batches")) }` to your connection type, or run each batch's queries in `begin` and `commit` (spec/std.md 10.7).
- Feature (std/cbor, every backend): `cbor.decode_with(data, opts)` and `decode_prefix_with` take a `DecodeOptions` (fxamacker's DecOptions): array element and map pair limits, and refusing indefinite lengths, tags, NaN, infinity or chosen simple values, with fxamacker's error texts. `decode`'s defaults are unchanged.
- Feature (std/otp, every backend): `otp.parse_uri(s)` reads an otpauth:// URI into a `Key` (pquerna/otp's NewKeyFromURL: kind, issuer, account, secret, period, digits, algorithm, encoder) with `Key.secret_bytes()`; `hotp`, `totp` and `verify` take `encoder: otp.Encoder.Steam` for Steam Guard codes.
- Feature (std/archive, every backend): `TarWriter.add_fs(src)` and `ZipWriter.add_fs(src)` add every directory and file of an `Fs` (Go's Writer.AddFS) in walk order with their modes and times, with Go's bytes; a symbolic link is an error.
- Feature (xo vet --cost): notes for the costly Go idioms of std ports. XO0919: a struct element copied out of a List, in a loop or in a function called from one, only to read its fields while two or more of its heap fields are counted up and down (the checker's open_enum_in, std cli's flag lookup). XO0920: a builder push of one byte or rune per element of a parameter's text in a function that appends no run (Str.map_runes before 83047cb47). XO0921: a List of constants made in a loop or in a function called from one (make it a top level `const`). XO0910 also notes a large value wrapped in an Option in a function called from a loop. `xo explain` shows each new note with its fix.
- Perf (xo build): a build of an unchanged program into a new output directory reuses the run cache entry of a build to another directory with the same file name (`-o a/prog` then `-o b/prog`): 17 ms instead of 230 to 312 ms warm on the Mac; golden tests, which build into a new temporary directory each time, hit too. A hit prints its own output path, not the stored build's (XO_BACKEND_CACHE=verify reported XO1512 for such hits), and XO_BUILD_DIR is no longer part of the key.
- Feature (std/archive, every backend): `archive.tar_reader(f)` reads a tar archive from a File entry by entry (`next()` gives a `TarFile` header, `read(max)` its data; Go's tar.Reader) with untar's entries and errors, without holding the archive in memory.
- Feature (std/uuid): name based UUIDs (`uuid.v3`, `uuid.v5`, `uuid.hash` and the four `NAMESPACE_*`), time and node UUIDs (`uuid.v1`, `uuid.v6`), `uuid.max()`, and the readers `variant`, `urn`, `time`, `unix_time`, `clock_sequence` and `node_id` (google/uuid's NewMD5, NewSHA1, NewHash, NewUUID, NewV6, Max, Variant, URN, Time, ClockSequence, NodeID).
- Feature (std/archive, every backend): `archive.tar_writer(f)` writes a tar archive to a File entry by entry (`add`, `create(path, size)`, `write`, `flush`, `close`; Go's tar.Writer), with Go's bytes and errors.
- Feature (std/migrate, new module, every backend): schema migrations in goose's `.sql` format (`-- +goose Up`, StatementBegin/End, NO TRANSACTION): `migrate.up(db, files, clock)` applies pending migrations in version order, each in its own transaction, under a Postgres advisory lock (MySQL GET_LOCK) on one connection, recording them in a version table; `status`, `collect`, `parse`. Forward only.
- Feature (std/amqptest): subscription rules: `Broker.add_rule(topic, sub, name, filter, action)`, `remove_rule` and `rules`, with Service Bus's SQL filters (three valued logic, LIKE, IN, EXISTS, system properties), correlation filters and SQL rule actions (SET, REMOVE, a copy per matching rule with an action), and the `add-rule`, `remove-rule` and `enumerate-rules` management operations. A subscription still takes every message until a rule is changed.
- Feature (std/archive, every backend): raw zip entries: `ZipWriter.copy(r, f)` (Go's Writer.Copy, no inflate and deflate), `ZipWriter.add_raw(f, raw)` (CreateRaw), `ZipReader.raw(f)` (File.OpenRaw) and `ZipReader.data_offset(f)` (DataOffset), with Go's bytes.
- Feature (std/charset, every backend): `utf8_decode_last_rune`, `utf8_full_rune` (and their `_str` forms) and `utf8_rune_start` (Go's utf8.DecodeLastRune, FullRune and RuneStart).
- Feature (std/archive, every backend): zip archive comments (`zip(entries, comment:)`, `ZipWriter.set_comment`, `ZipReader.comment()`), stored entries (`ZipMethod.Store` on `zip`, `add` and `create`), and archives after a prefix (`zip(entries, offset:)`, `ZipWriter.set_offset`; Go's SetComment, Store and SetOffset), with Go's bytes.
- Feature (std/path, every backend): `path.eval_symlinks(fs, p)` (Go's filepath.EvalSymlinks): every symbolic link in a path resolved through an Fs.
- Feature (std/crypto, every backend): `crypto.with_data_independent_timing(f)` (Go's crypto/subtle.WithDataIndependentTiming, decision 0656): f runs with Arm's DIT set, nesting; new checker error XO0704 refuses a section that can park or yield.
- Perf (std/big, native backends): `BigRat.cmp` of one word fractions compares two 128 bit products with no allocation (bench/perf/bigrat cmp 0.071 of before on linux/arm64), and `BigRat.float_text` builds 10^prec by word multiplies and prints a word without digit buffers (text 0.595).
- Feature (std/base64, every backend): `base64.custom(alphabet, padding:)` (Go's NewEncoding and WithPadding), `base64.of(enc)`, and `Encoding.strict()` (Go's Strict decoding: nonzero tail bits are an error).
- Feature (std/cron, every backend): `cron.parser(options)` (robfig's NewParser) with `SECOND`, `SECOND_OPTIONAL`, `MINUTE`, `HOUR`, `DOM`, `MONTH`, `DOW`, `DOW_OPTIONAL` and `DESCRIPTOR`: six field specs with seconds, optional fields, descriptors on or off.
- Feature (std/charset, every backend): `utf16_append_rune`, `utf16_encode_rune`, `utf16_decode_rune`, `utf16_is_surrogate`, `utf16_rune_len` (Go's unicode/utf16 one-rune functions) and `REPLACEMENT_CHAR`.
- Perf (std/metrics, native backends): a labelled `Counter.inc`, `Gauge.add` or `Histogram.observe` reads its series in place instead of copying it out of the map (bench/perf/metrics counter 0.673 and histogram 0.780 of before on linux/arm64).
- Perf (std/crypto, arm64): AES-128-GCM's eight block kernel hashes one batch during the next batch's AES rounds (bench/perf/aesgcm seal1 0.967 and open1 0.987 of before on linux/arm64).
- Perf (std/textproto, native backends): `textproto.canonical_key` reads a key once, as Go's does, and tests field bytes against masks (bench/perf/textproto canonical 0.715 of before on linux/arm64, about 0.90 of Go).
- Perf (std/cli, native backends): `cli.parse` and the `Parsed` readers take about half the time (bench/perf/cli parse 0.536 of before on linux/arm64, about 0.92 of Go's flag): flags are read in place instead of copied per argument and per reader.
- Feature (std/compress, every backend): preset dictionaries (`dict:` on `deflate`, `inflate`, `zlib`, `unzlib`, `compressor` and `decompressor`; Go's flate.NewWriterDict and NewReaderDict, zlib.NewWriterLevelDict and NewReaderDict, `zlib: invalid dictionary`), and gzip header fields: `gzip_with(data, GzipHeader{name:, comment:, extra:, mtime:, os:})` and `gzip_header(data)` (Go's gzip.Header), with Go's bytes.
- Feature (std/backoff, every backend): `backoff.ticker(b, clock, rand)` with `next()` and `stop()` (cenkalti's Ticker), ticks at the backoff's delays.
- Feature (std/protobuf, every backend): `valid_number(num)` and `MIN_VALID_NUMBER`, `MAX_VALID_NUMBER`, `FIRST_RESERVED_NUMBER`, `LAST_RESERVED_NUMBER` (protowire's field number range).
- Feature (std/jwt, every backend): `Options.all_audiences` (golang-jwt's WithAllAudiences: every listed audience must be in `aud`) and `Options.require_nbf` (WithNotBeforeRequired).
- Feature (std/sql, every backend; decision 0648 item 14): `db.conn()` holds one pool connection across calls until `close()` (Go's DB.Conn, pgxpool's Acquire), with `listen`, `unlisten` and `wait_notification` for Postgres LISTEN/NOTIFY; `open(..., on_notice:)` and `open_driver(..., on_notice:)` receive server notices; `tx.begin()` is a savepoint (pgx's Tx.Begin); `begin(deferrable: true)` adds DEFERRABLE.
- Breaking (std/sql, drivers written in Xo): `DriverConn` gains `wait_notification` and `notices`. Add `fn wait_notification(self) -> sql.Notification ! sql.SqlErr { Err(sql.SqlErr.Driver(msg: "LISTEN/NOTIFY is Postgres only")) }` and `fn notices(self) -> List[sql.Notice] { [] }` to your connection type.
- Feature (std/csv, every backend): `Reader.field_pos(i)` and `Reader.input_offset()` (Go's FieldPos and InputOffset): where each field of the last record starts, and the byte offset reached in the file.
- Feature (std/crc32, every backend): `crc32.table(poly)` (Go's MakeTable) for any reversed polynomial, with `KOOPMAN`, `IEEE` and `CASTAGNOLI`, and `checksum_table` and `update_table` (Go's Checksum and Update over a table).
- Feature (std/path, every backend): `path.rel(base, target)` and `path.is_local(p)` (Go's filepath.Rel and IsLocal).
- Feature (std/random, every backend): `random.zipf(s, v, imax)` and `Zipf.draw(r)` (Go's NewZipf and Zipf.Uint64), equal to Go's values draw for draw.
- Feature (std/rate, every backend): `rate.sometimes(clock, first:, every:, interval:)` and `Sometimes.do(f)` (x/time's rate.Sometimes): run an action on the first N calls, every Nth call, or once an interval on the clock.
- Perf (std/crypto, native backends): ECDSA P-256 verification (ES256 JWTs, TLS and X.509 signatures) takes about half the time: Jacobian coordinates, one shared run of doublings and no inversions for the public values (bench/perf/jwt es256_verify 0.527 of before on linux/arm64); Wycheproof's 484 P-256 vectors now run in the ecdsaraw corpus.
- Feature (std/crypto, every backend): BLAKE2b, BLAKE2Xb, legacy Keccak and XChaCha20-Poly1305 (golang.org/x/crypto v0.58.0's blake2b, sha3.NewLegacyKeccak256/512 and chacha20poly1305.NewX): `Hash.Blake2b_256`, `Blake2b_384`, `Blake2b_512`, `Keccak256` and `Keccak512` for digest, hmac, Hasher (Go's MarshalBinary states), hkdf and pbkdf2; `blake2b_hasher(size, key)` (blake2b.New, keyed, 1 to 64 bytes); `blake2b_xof(size, key)` and `Blake2bXof` (NewXOF: write, read, reset; a copy is Clone) with `BLAKE2B_OUTPUT_LENGTH_UNKNOWN`; and `Aead.XChaCha20Poly1305` (24 byte nonces). RSA refuses the new hashes with Go's `crypto/rsa: unsupported hash function`. New corpus xcrypto against x/crypto; llrt/blake2b_test.xo has x/crypto's blake2b_test.go vectors (std/changes/crypto.md).
- **Breaking** (std/crypto): `Hash` gains `Blake2b_256`, `Blake2b_384`, `Blake2b_512`, `Keccak256` and `Keccak512`, and `Aead` gains `XChaCha20Poly1305`, appended, so an exhaustive `match` on either with no `_ =>` arm is now XO0301. Migration: add the variants to an arm, or end the match with a wildcard arm (`_ => ...`), the preferred form for libraries.
- Perf (std/publicsuffix): `public_suffix` and `effective_tld_plus_one` no longer parse a host name as an IP address first; on the Mac they take about half the time (0.78 of x/net's, from 1.49).
- Feature (std/base32, every backend): `base32.custom(alphabet, padding:)` gives an `Encoding` over any 32 byte alphabet with any padding byte or none (Go's NewEncoding and WithPadding), with Go's output and error offsets; z-base-32 and `@` padding are tested against Go.
- Perf (compiler, decision 0465 step 3): a function that returns a tuple of views of one Str parameter (and scalar fields), as std/mime consume_token returns `(v[0..i], v[i..])`, no longer counts the views it returns; the caller owns a field only where it stores it or keeps it past the parameter. On linux/arm64, std/mime parsing takes 0.94 of the time, std/path parts 0.92.
- Feature (xo vet --cost): XO0915 follows an address through a call of a function that only computes it from its parameter (`rt.obj_addr(h)`, an offset, or a word read there, as std's tlsio.handle_conn), so `close_notify(handle_conn(x))`, which releases the handle `x` before close_notify uses the connection read from it, is reported (gotchas/obj-addr-handle-released-early.md). No new warning on std today.
- Perf (compiler, every backend but wasm): `BytesBuilder.write_be` pushes its word directly, as `write_le` does, where it called a helper that was never inlined; std/image draws into an RGBA image in 0.88 to 0.90 of the time on linux/arm64 (gray 0.876, over 0.882, src 0.904; `xo bench --ab`, host 1).
- Feature (compiler): an unknown field or method suggests a name it abbreviates (`d.secs()` on a `Duration`: did you mean `seconds`?), as well as the nearest names by edit distance (XO0601's note; no `xo fix` edit for an abbreviation, since it is a guess).
- Feature (compiler): `// xo:allow XO0804 <reason>` on the warned line or the line above allows one split critical section warning, as other warnings' allow comments do (spec core 5.4). scripts/gate.sh runs std's checks (TestStdChecks) for a change to a std .xo file, so an XO0804 in std fails the gate, not first the push queue.
- Perf (compiler, native backends, decision 0654): a `var` parameter of a struct, tuple or enum over 8 words is passed by reference, as one of 256 bytes or more already was, where it went in and came back whole at every call. A parser's small methods on its state stop copying it: on linux/arm64, std/xml stream reads in 0.42 of the time, xml decoding into structs 0.54, std/html tokens 0.57, std/template rendering 0.55. Exported functions keep the plain convention.
- Feature (xo fix): `--vet=CODES` applies the named vet codes' machine fixes instead of the check's, round after round (decision 0653's adoption sweeps); XO0906's `??` fix is left off a match with a comment in it, which the rewrite would drop.
- Feature (xo vet): XO0918, a note on a tuple `let` whose names are only stored, in order, into other places (`let (q, r) = e` then `a = q` and `b = r`), with a fix to `(a, b) = e` (decision 0653; `xo fix --vet=XO0918`).
- Feature (xo build): `--list-inputs` prints the source files a build of the program reads and builds nothing (the program's, its modules' and std's, with a native build's std/native twins, runtime modules and the prelude's imports), one a line or with `--json` as `{"files": [...]}`.
- Feature (language, decision 0649): `pub open enum E`. Outside the declaring package (std as a whole, else an xo.mod root) a `match` on an open enum needs a `_` (or binding) arm for the variants its owner may add, so that adding one is not a breaking change: warning `XO0306` in 0.52 (with a fix that inserts `_ => ???`), an error from the release after. `open` on an enum that is not `pub` is `XO0307`. `xo vet --open-enums` (`XO0308`, off by default) reports a `_` arm on an open enum that hides variants the match does not name, as Swift's `@unknown default`. Open in this release: std's `AmqpErr`, `Asn1Err`, `BcryptErr`, `BufErr`, `CborErr`, `CliErr`, grpc's `FrameErr`, `JpegErr`, `JwtErr`, otlp's `ExportErr`, `PngErr`, `ProtoErr`, `RateErr`, `SseErr` and toml's `DecodeErr`; the prelude's error enums, `ClientErr`, `HttpErr` and the other std error enums follow once a seed that parses `open` is cut. `TargetOs` and `TargetArch` stay closed, so a missing OS in `match target.os` is still an error. Migration: add a `_ =>` arm to each `match` on these enums that lists every variant (XO0306 names each one); a match that already has one is unchanged.
- Fix (std/metrics, every backend): `text()` writes nothing for an instrument with no series (a labelled one with no child yet or none left, a collector with no samples), as client_golang's Gather, and an instrument without labels writes its zero values before its first update (`boot_total 0`), as Go's NewCounter. Found by bench/perf/metrics against client_golang.
- Fix (compiler, native backends): a function that updates twenty or more fields of a struct from an inlined constructor and then updates one on only some paths (std's tlsio.client_with with ECH) is inlined again; the inlined module failed verification, so the build warned `built without inlining` and ran slower (XO_INLINE_STRICT=1 failed it). The output was always correct. 0.20.0 has the bug.
- Feature (compiler/macho, decision 0645 stage 1): a riscv64 assembler and ELF linker in Xo, with no command yet. RV64IMAFD with Zicsr and Zifencei encodes to llvm-mc's bytes (595 forms). The objects are clang's byte for byte, and linked programs (static, and glibc 2.27) run under qemu-riscv64.
- Feature (std/sql Postgres, native and llvm): a cancelled wait for the server sends a CancelRequest with the connection's key on a second connection (shielded, 1 s dial and 2 s exchange limits), as pgx, so the server stops the statement; the call still returns `Canceled` and drops the connection (decision 0278 item 7).
- Feature (std/sql MySQL, native and llvm): a cancelled wait for the server runs `KILL QUERY` with the connection's id on a second connection (shielded, 1 s dial and 2 s exchange limits), so the server stops the statement too; the call still returns `Canceled` and drops the connection. The DSN's `timeout` (dial), `readTimeout` and `writeTimeout` (each packet) are applied, as go-sql-driver's deadlines; before they were accepted and ignored (decision 0648 item 10).
- Feature (std/sql, every backend): prepared statements and several result sets (decision 0648 stage D). `Db.prepare(q)` and `Tx.prepare(q)` give a `Stmt` (`query`, `query_one`, `exec`, `rows`, `query_as`, `query_one_as`, `text`, `close`; Go's `*sql.Stmt`): prepared on each pool connection it first runs on, a Postgres named statement or MySQL's COM_STMT_PREPARE, the text each time on the in memory database, std/sqlite and Go drivers. `Db.query_all(q, args)` and `Tx.query_all` give a `List[ResultSet]`, one per statement of a script that returns columns (Go's `Rows.NextResultSet`). Breaking for drivers written in Xo: `DriverConn` gains `prepare(q) -> DriverStmt?` (return `None` for no server statements), and `DriverRows` gains `more` for a script's later sets. Postgres's `query` of a `;` script now gives the first result set, not the last.
- Fix (darwin, LLVM backend): an `--opt=O0` debug build without LTO has source lines again, so lldb stops at `main.xo:LINE`. clang had compiled the IR to a temporary object and deleted it, and that object was the only file the debug map named. 0.51.1 has the same bug (gotchas/llvm-o0-darwin-no-dwarf.md).
- Fix (darwin/arm64 linker): a separately compiled build whose program defines a function std's store also defines (std's test variant, `xo test --std-module=M`) no longer fails with "no FDE for the DWARF mode function". The store copy's fault-stubs unwind region kept its compact entry. The error now names the nearest symbol and the entry's target (gotchas/store-replaced-weak-copy-later-unwind-regions.md).
- Feature (std/sql, native and llvm): `sql.open(net, "mysql", dsn, roots: ...)`, a MySQL driver written in Xo (decision 0648, stage A): go-sql-driver's DSN (`user:pw@tcp(host:3306)/db?parseTime=true`), `caching_sha2_password`, `mysql_native_password`, `sha256_password` and `mysql_clear_password` authentication, TLS through std/tls with `tls=true` (verified) by default where go-sql-driver's is `false`, arguments prepared on the server with binary rows (or escaped into the text with `interpolateParams=true`), multi statements and results, `column_types` and MySQL's error numbers as `SqlErr` (spec/std.md 10.10 and 10.11). Checked against go-sql-driver v1.10.1 on MySQL 8.4 and 8.0 by scripts/mysql-diff.sh (343 statements in eleven passes, interpolated, prepared, in a zone and over RSA, and 10 tls outcomes, equal). `sql.open` gains `loc: time.Zone = time.utc()`, MySQL's zone for DATE, DATETIME and TIMESTAMP (a value, so a constant name embeds one zone; the DSN's `loc` must name it; other drivers refuse a zone other than UTC). Full authentication over plain TCP uses RSA (`server_pub_key:` on `sql.open`, or the server's key with `allowPublicKeyRetrieval=true`; go-sql-driver always fetches it); the Go backend reports an unknown driver.
- Feature (std/crypto, every backend): `Block` and `KeyStream` interfaces (Go's cipher.Block and cipher.Stream), `AesBlock.block_size()`, `cbc_encrypter` and `cbc_decrypter` (a `CbcMode`, Go's BlockMode, chained across calls) and `block_ctr` (a `BlockCtr`) over any Block. New corpus ciphermodes: TestCTR's noop blocks, a toy 8 byte cipher, AES generic and direct (std/changes/crypto.md).
- Feature (std/crypto, every backend): `ct_byte_eq`, `ct_eq`, `ct_select`, `ct_copy` and `ct_less_or_eq` (Go's crypto/subtle ConstantTimeByteEq, Eq, Select, Copy and LessOrEq, over 64 bits). New corpus subtle: constant_time_test.go's tests and lessOrEqTests; test/codegen/consttime checks them (std/changes/crypto.md).
- Feature (std/big and std/crypto, every backend): `big.random_below` and `big.random_prime` (Go's crypto/rand.Int and Prime over the Rand, the same number on every backend from a seeded Rand) and `crypto.random_text` (Go's rand.Text). New corpus randbig: TestInt, TestIntReads, TestIntMask, TestPrimeSmall, TestPrimeBitsLt2, TestText (std/changes/big.md, std/changes/crypto.md).
- Feature (std/crypto, every backend): `sign_pss_digest` and `verify_pss_digest` (Go's SignPSS and VerifyPSS over a caller's digest with PSSOptions.SaltLength), `sign_pkcs1v15_digest` and `verify_pkcs1v15_digest` (Go's SignPKCS1v15 and VerifyPKCS1v15, with `None` for an unpadded signature), and `mgf_hash` on `encrypt_oaep` and `decrypt_oaep` (Go's OAEPOptions.MGFHash). New corpus rsaopts: TestPSSSigning and TestInvalidPSSSaltLength over every salt form, TestUnpaddedSignature, EncryptOAEPWithOptions (std/changes/crypto.md).
- Feature (std/crypto, every backend): `RsaParts` and `PublicKey.rsa_parts()` and `PrivateKey.rsa_parts()` (Go's N, E, Size, D, Primes and Precomputed), `rsa_public_key(n, e)` and `rsa_private_key(n, e, d, primes)` (Go's Validate and Precompute, with Go's errors). New corpus rsaparts: TestKeyGeneration's numbers, TestNotPrecomputed, TestModifiedPrivateKey over every number changed (std/changes/crypto.md).
- Feature (std/crypto, every backend): `ecdsa_public_key(alg, point)` (Go's ParseUncompressedPublicKey), `PublicKey.bytes()` and `PrivateKey.bytes()` (Go's ECDSA Bytes, Ed25519's key and seed), `PublicKey.ecdh()` and `PrivateKey.ecdh()` (Go's ECDH), and `ecdsa_sign_digest` and `ecdsa_verify_digest` (Go's SignASN1 and VerifyASN1 over a caller's digest), with Go's errors. New corpus ecdsaraw: NIST's SigVer vectors from Go's TestVectors, TestParseAndBytesRoundTrip, TestInvalidPublicKeys, TestZeroHashSignature and digests of every length on every curve (std/changes/crypto.md).
- Feature (std/crypto, every backend): `Hasher.block_size()`, `size()`, `reset()`, `marshal_binary()` and `unmarshal_binary(state)`, and `Shake.marshal_binary()` and `unmarshal_binary(state)`, in Go's MarshalBinary format and with Go's errors, so a hash started on one side resumes on the other. New corpus hashstate: TestGoldenMarshal, TestMarshalMismatch and TestBlockSize over every Hash at the block boundaries, sha3's TestMarshalUnmarshal over SHAKE and cSHAKE (std/changes/crypto.md).
- Feature (std/crypto, every backend): `ed25519_sign_with(seed, msg, prehashed, context)` and `ed25519_verify_with`, Ed25519ph and Ed25519ctx (RFC 8032 5.1) as Go's ed25519.Options and VerifyWithOptions, with Go's errors. New corpus ed25519opts: ed25519_test.go's TestSignVerifyHashed and TestSignVerifyContext (RFC 8032 7.3 and 7.2), TestMalleability, and seeded keys over every variant (std/changes/crypto.md).
- Feature (std/crypto, every backend): `aes_gcm_key_with_nonce_size` and `aes_gcm_key_with_tag_size`, Go's NewGCMWithNonceSize and NewGCMWithTagSize, and `AeadKey.nonce_size()` and `overhead()`; seal, open and the random nonce forms take the sizes. New corpus gcmsizes: gcm_test.go's aesGCMTests, seeded keys over nonce sizes 1 to 64 and tags 12 to 15, TestGCMCounterWrap and TestGCMInvalidTagSize (std/changes/crypto.md).
- Feature (std/crypto, every backend): `pbkdf2(h, password, salt, iterations, key_len)`, Go's pbkdf2.Key over any Hash, with Go's errors. New corpus pbkdf2: pbkdf2_test.go's RFC 6070 and SHA-256 vectors, every hash at the iteration and block boundaries, TestZeroKeyLength and TestMaxKeyLength (std/changes/crypto.md).
- `xo vuln [--json] [--db=URL|off] [DIR|DIR/...]` (decision 0647, stage A) reports the known vulnerabilities that affect a program: entries of the vulnerability database (vuln.xolang.org, OSV 1.6, or `$XO_VULNDB`, `file:///DIR` for a local copy) for this toolchain's version and the std modules the program imports (XO1321), and for the module versions it requires (XO1322), with the version that fixes each. Exit 3 when something is found, 1 when the database cannot be read (XO1323). Matching the affected functions a program reaches is stage B.
- Feature (std/hpke, new module, every backend): Hybrid Public Key Encryption, Go's crypto/hpke: RFC 9180's base mode with DHKEM (P-256, P-384, P-521, X25519), ML-KEM-768 and -1024 and the three hybrid KEMs, HKDF and SHAKE KDFs, AES-GCM, ChaCha20-Poly1305 and export only; `seal`, `open`, `new_sender`, `new_recipient`, `export`, key parsing and `derive_key_pair`, with Go's errors (decision 0646). New corpus hpke: Go's RFC 9180 and hpke-pq vectors, messages Go sealed, Go's errors and TestRoundTrip (std/changes/hpke.md).
- Feature (std/crypto, every backend): `Shake`, Go's sha3.SHAKE: `shake128`, `shake256`, `cshake128` and `cshake256` (NIST SP 800-185 cSHAKE with a function name and customization), `write`, `read` in any number of pieces, `reset`, `block_size`, and `sum_shake128` and `sum_shake256`; and the hashes `Sha3_224`, `Sha3_384`, `Sha512_224` and `Sha512_256` for `digest`, `hmac`, `Hasher` and RSA signatures. New corpus shake (Go's outputs, and sha3_test.go's TestSqueezing, TestReset, TestCSHAKEAccumulated and TestCSHAKELargeS); corpus crypto gains the four hashes over Go's golden tables (std/changes/crypto.md).
- Fix (std/mail, every backend): a comment right after an encoded word in a display name ends the phrase, as Go 1.26's net/mail does, so `parse_address` and `parse_address_list` give Go's `no angle-addr` or `missing '@' or angle-addr` there, not `misformatted parenthetical comment` (std/changes/mail.md). Affected: every release with std/mail.
- Feature (std/tls, every backend): Go's MinVersion, MaxVersion, CipherSuites and CurvePreferences on `client`, `dial` and `ServerConfig`; `cipher_suites()`, `insecure_cipher_suites()` and Go's version, suite and curve constants; `state().export_keying_material` and `tls_unique`; `ClientConfig` with `client_config` and `dial_config`; the hooks `verify_peer_certificate`, `verify_connection`, `get_client_certificate` (client) and `verify_peer_certificate`, `verify_connection`, `get_certificate`, `get_config_for_client` (ServerConfig), with `ClientHelloInfo` and `CertificateRequestInfo` and their `supports_certificate` (decision 0644 B2; std/changes/tls.md).
- **Breaking** (std/tls, native backends): a client with `Verify.Full` and an empty host now fails with Go's `tls: either ServerName or InsecureSkipVerify must be specified in the tls.Config` (it verified no name). Migration: pass the server's name as `host`, or `Verify.ChainOnly` / `Verify.None` to skip the name check.
- **Breaking** (std/tls, native backends): a TLS 1.2 server requiring a client certificate that gets none sends handshake_failure, not bad_certificate, as Go; a server whose client closes mid-handshake reports `EOF`; an IP address host is not sent as SNI. Migration: code matching the old alert or error text matches Go's.
- Feature (std/tls, every backend): QUIC's TLS (`quic_client`, `quic_server`, `QuicConn` as Go's QUICConn, `QuicEvent`, 0-RTT tickets with `send_session_ticket(early_data: true)`) (decision 0644 T14; std/changes/tls.md).
- Feature (std/tls, every backend): `key_log` (Go's KeyLogWriter) on ClientConfig and ServerConfig; server session tickets (`session_tickets_disabled`, `session_ticket_keys` with `ticket_key`, a TlsListener's automatic rotating keys) and client resumption (`session_cache` with `lru_session_cache`, `session_tickets_disabled`, `state().did_resume`); typed errors (`TlsErr.kind` as Go's RecordHeaderError and CertificateVerificationError, `err()` on TlsConn and TlsServerConn, `client_conn` and `TlsConn.handshake()` as Go's tls.Client); OCSP stapling and SCTs (`TlsCert.with_ocsp_staple`, `with_signed_certificate_timestamps`, ConnState's `ocsp_response` and `signed_certificate_timestamps`) (decision 0644 B3; std/changes/tls.md).
- **Breaking** (std/http, every backend): a failed TLS handshake is `ClientErr.Tls(err: tls.TlsErr)`, typed as Go's errors.As finds the tls error (`err.kind`: CertificateVerification with the x509 kind, RecordHeader, EchRejection, Other), where it was `Protocol(msg)`; `err.msg` is the old text and the display is unchanged (decision 0644 T12, the owner's choice; std/changes/http.md). Migration: an exhaustive `match` on `ClientErr` adds a `Tls(e)` arm (`http.ClientErr.Tls(e) => e.msg` keeps the Protocol text); code that must build on 0.51 and 0.52 alike ends the match with a wildcard arm (`_ => ...`) instead, which is the preferred form for libraries. SDKs: update before upgrading (xo-lang/aws transport and xo-lang/gcp storage, branch clienterr-tls-wildcard).
- Feature (std/tls, every backend but wasm): Encrypted Client Hello (RFC 9849) as Go's: `ClientConfig.encrypted_client_hello_config_list` and `encrypted_client_hello_rejection_verify`, `ServerConfig.encrypted_client_hello_keys` and `get_encrypted_client_hello_keys` (`EchKey`), `state().ech_accepted`, and `TlsErrKind.EchRejection(retry_config_list)`; `TlsErrKind.Alert(code)` (Go's AlertError, for QUIC) (decision 0644 B4; std/changes/tls.md).
- **Breaking** (std/tls, native backends): a TLS 1.3 client whose verification fails sends bad_certificate (it sent unknown_ca or certificate_expired), and a `tls.server` without certificates answers the hello with unrecognized_name (its client saw `EOF`), as Go's. Migration: a peer matching `remote error: tls: unknown certificate authority` from an Xo client, or `EOF` from a certificate-less Xo server, matches Go's texts instead.
- `xo mod sumdb serve` answers `GET /` with a plain page naming the service (by the address asked: an index.* name or the log's), its endpoints and curl examples, as index.golang.org/ and sum.golang.org/ do; it answered 404.
- Fix (xo test, LLVM backend): test builds with different `XO_LLVM_TEST_SPLIT` counts, or built by different xo versions, could share one cached test binary. The test split's modules are made outside the directory the binary cache key hashes, so the key now also names the module count, the per-file mode and xo's identity. Affected: LLVM test builds since the test split (2026-10-21).
- Fix (compiler): `XO0510` (use of moved value) no longer reports a move only value bound by a pattern inside a loop and moved out, as in `var c = match mk() { Ok(x) => x, Err(e) => fault(e) }` in a `for` body: a `match` arm, `if let`, `let` with any pattern, and `for` or `while let` pattern binds a new value each iteration. Only a plain `let x =` was cleared before. New errorcheck golden moves_rebind.
- Fix (`xo help build`): the text names windows/arm64 in `--targets=all` (native by default since decision 0569), freebsd/amd64 and freebsd/arm64, linux/riscv64 with `--backend=llvm`, and `--lib=shared|static`; it said windows/arm64 needed `--backend=go`.
- xo build (windows/arm64, std/sqlite): with a matching prebuilt object (lib/xo/sqlite/windows-arm64, scripts/sqlite-prebuilt.sh) a std/sqlite program builds for windows/arm64 with no clang and no Windows SDK, from any host, as windows/amd64 does; it needed both.
- Feature (std/tls, every backend): the server side, Go's `tls.Server`, `Listen` and `NewListener`: `tls.server` on an accepted connection with a `ServerConfig` (certificates, ALPN, client auth), a handshake on first use within the connection's deadlines, and `TlsListener`; `tls.dial` (with a timeout over dial and handshake), `load_cert`, `state()` (Go's ConnectionState, with `cipher_suite_name`, `version_name`, `curve_name`), `close_write`, `net_conn`, `verify_hostname` and the connection's addresses (decision 0644; std/changes/tls.md).
- Feature (prelude, every backend): `Conn` and `ServerConn` gain `local_addr`, `remote_addr` and `close_write`, Go's LocalAddr, RemoteAddr and TCPConn.CloseWrite (decision 0644; std/changes/prelude.md).
- Fix (compiler, LLVM backend, arm64): a closure or other fn-value call passing a large struct by value (x509's 59-field certificate) could give the callee a wrong later argument, or crash it, in a test build (`xo test --backend=llvm`). clang compiled the split's modules with different instruction selectors: GlobalISel at -O0, and SelectionDAG for a module with a constant time function, which decision 0619 compiles at -O2. The two lower such an argument differently. Every arm64 -O0 compile of xo's IR now uses SelectionDAG (`-fno-global-isel`). Affected: test builds since decision 0619's split, and any -O0 LLVM build where clang fell back from GlobalISel for one function.
- Feature (std/x509, every backend): CertPool gains Go's `add_cert_with_constraint` (the constraint is called in verify with the chain so far; its error is the unknown authority's hint, as in Go), `append_certs_from_pem` and `equal`. Corpus x509create: PEM texts, pool pairs and constrained chains against Go (std/changes/x509.md).
- Feature (std/x509, every backend): Go's key encodings: `parse_pkcs1_private_key`, `parse_ec_private_key`, `parse_pkcs8_private_key`, `parse_pkcs1_public_key` and `parse_pkix_public_key` (one form each, with Go's errors, which name the right parser for a key of another form), and `marshal_pkcs1_private_key`, `marshal_ec_private_key` and `marshal_pkcs1_public_key`. Corpus x509keys: Go's pkcs8_test.go and sec1_test.go keys, their other encodings and 400 mutations against Go (std/changes/x509.md).
- Feature (std/x509, every backend): `CertificateRequest.attributes`, the request's PKCS #10 attributes (OID and each value's DER), which Go's deprecated Attributes shows in part: a challengePassword or unstructuredName is kept too. Fix (native backends): a request whose attributes hold an element that is not an Attribute parses, as Go's does; it was `x509: malformed certificate request`. Corpus x509create: 18 attribute sets against Go (std/changes/x509.md).
- Fix (std/crypto, native backends): `parse_private_key` refuses an EC private key whose public key BIT STRING has nonzero padding bits, or padding in a one-byte BIT STRING, as Go's encoding/asn1 does; it accepted them (std/changes/crypto.md).
- Feature (std/x509, every backend): `parse_certificates`, Go's ParseCertificates (DERs concatenated with nothing between them). Corpus x509: 126 concatenations of its certificates, with cut, bad and padded parts, against Go (std/changes/x509.md).
- Feature (std/x509, every backend): `VerifyOptions.certificate_policies`, Go's CertificatePolicies (RFC 9618's user-initial-policy-set), used in verify's policy check; empty is any policy, as before. New corpus x509policy: every leaf, intermediate and root of Go's testdata/policy_*.pem with nine policy sets against Go's Verify (std/changes/x509.md).
- Feature (std/http, every backend): `http.Url.to_url()` gives the URL as std/url's `Url` (Go's Request.URL form): the IPv6 host bracketed, the port in the host, the user and password as its `Userinfo`, the query as `raw_query` with sorted keys.
- Speed (std/url, every backend): `url.parse` and the escapes find the first byte to change in native code and copy the rest in one pass, and `Str.rfind` of one byte scans eight bytes a step: on linux/arm64, urltype parse 0.86 and url escape 0.84 of before (--ab, n=3). Output is unchanged.
- Speed (compiler, native backends): the presized interpolation appends each piece by an inline length add and one runtime call (`str.put`) where each was a `str.concat`. urltype string on linux/arm64 under callgrind 274.5M to 255.2M instructions (0.930); --ab 0.988 (within noise); xo's own build 0.986 wall (0.984 to 0.994), memory within noise; xo's __text +352 bytes.
- Feature (std/x509, every backend): `CertErr` gains `kind`, Go's error type (CertificateInvalidError with its reason and detail, HostnameError, UnknownAuthorityError, InsecureAlgorithmError, ConstraintViolationError, UnhandledCriticalExtension; Other by default), so a caller can match it as Go's errors.As does; every error text is unchanged (decision 0643). Corpora x509 (verify, hostname and new CheckSignatureFrom rows) and x509create (a chain for each kind) compare the type with Go's (std/changes/x509.md).
- Feature (std/x509, every backend): the `Oid` type, Go's x509.OID (arcs of any size): `parse_oid`, `oid_from_ints`, `oid_from_asn1_oid`, `oid_from_binary`, `display`, `equal_asn1_oid`, `to_asn1_oid`, with Go's results and errors. New corpus x509oid: oid_test.go's tables and random edge inputs against Go (std/changes/x509.md).
- Feature (std/x509, every backend): `Template` gains Go's CreateCertificate fields for the extensions piece 2 shows: `ocsp_servers`, `issuing_certificate_urls`, `crl_distribution_points`, the name constraints (`permitted_*`, `excluded_*`, `permitted_dns_domains_critical`), `policies` (OID arcs of any size), `basic_constraints_valid` and `signature_algorithm` (Go's name, with PSS); the extensions are made in Go's buildCertExtensions order. Corpus x509create: TestCreateSelfSignedCertificate's template for each matching key and algorithm case, against Go's bytes (TBS bytes where the signature is random), and Go's errors (std/changes/x509.md).
- Feature (std/x509, every backend): `Certificate` shows the fields Go's parser fills: the raw TBS, key info and signature, the public key algorithm, OCSP and issuer URLs, CRL distribution points, name constraints, certificate policies and mappings, policy constraints and unhandled critical extensions (new fields with defaults, and `PolicyMapping`).
- Feature (std/x509, every backend): `create_revocation_list` makes a certificate revocation list as Go's CreateRevocationList does, with a `RevocationListTemplate` (CRL number, update times, revoked certificates with reason codes, extra extensions, a signature algorithm by Go's name). Go's CRLs for the same inputs match byte for byte where the signature is deterministic.
- Speed (compiler, native backends): an interpolation of three or more Str pieces (literal text or Str values, no format spec) allocates its result once at the pieces' total length and appends each in place, where it regrew from its first piece; appending an empty Str returns the string as it is; `s == ""` and `s != ""` are a length test with no call. url.Url.display on the Mac, Xo / Go: 1.32 to 1.04. Output is unchanged.
- Fix (std/png, native backends): `png.decode` of a stream that inflates past the image and then fails answers "too much pixel data", as Go does, where it answered the stream's error ("invalid checksum" when the chunk's checksum was also bad): the rows were inflated again in 64 byte steps that dropped the failing step's output (decision 0616 fuzz, seed 20). Affected: 0.51.1 and earlier.
- Fix (compiler, native xo): with the front end's speculative workers (decision 0637 stage 3), the heap region's release (decision 0633) was skipped in most builds, because a task preempted in region mode resumed on another thread and left the mode on: xo's own build on linux/arm64 peaked at 5.2 to 5.6 GB instead of 3.9 GB. Region mode now holds off preemption. Affected: builds since the two landed on 2026-11-14 (unreleased).
- Fix (std/http, every backend): `send`, `get` and `open` of a URL that does not parse report url.Parse's error, as net/http does (`invalid URL: parse "http://h/%zz": invalid URL escape "%zz"`), not `absolute URL required`. Affected: every release.
- Security (std/http, native backends): an HTTP/2 connection gives the window for bodies it buffers before the handler runs back only while those bodies plus the window the client holds stay within four times `XO_HTTP_MAX_BODY`, so a client that keeps to the windows is slowed instead of refused, and the buffers no longer pass the budget by the client's window; REFUSED_STREAM remains for a client with no window left. Affected: 0.51.1 and earlier.
- Fix (std/http, every backend): a client request to an IPv6 literal with a zone (`http://[fe80::1%25eth0]/`) dials it; the URL the client rebuilt dropped the zone's `%25` escape and failed as `invalid URL escape "%et"`. Affected: every release with RFC 6874 zones in client URLs.
- Security (std/http, native backends): an HTTP/2 connection gives its flow control window back for a handle_stream body as the handler reads it (and for unread bytes when the stream closes), as Go does, so it holds at most 1 MiB of bodies no handler has read; before, 250 streams could park about 250 MiB. Affected: 0.51.1 and earlier.
- Fix (runtime, native backends): a program stopped by its memory budget (`XO_MAX_MEM`) could die on a stack overflow instead of exiting with status 70, its report repeated with growing sizes: the report's last line allocated, and an allocation that mapped re-entered the stop. The stop now allocates nothing and runs once. Affected: every release with XO_MAX_MEM (decision 0349).
- Feature (std/url, every backend): `url.parse`, `url.parse_request_uri` and `url.join_path` give a `Url` with Go's url.URL methods (`display`, `redacted`, `resolve_reference`, `parse_ref`, `query`, `request_uri`, `hostname`, `port`, `join_path`, `escaped_path`) and Go's error texts (decision 0642, spec std 20.1).
- Fix (compiler, darwin/arm64 native): a program with more than about 8 MB of constant data in one section (a large generated table) failed to assemble with "addend ... does not fit ARM64_RELOC_ADDEND"; a reference that far into a section now names its label, written as an N_ALT_ENTRY local symbol, as Apple's toolchain does. Affected: every release with the native darwin/arm64 backend.
- Build memory (compiler, native xo): the front end allocates in a heap region of its own, whose whole free 4 KiB units go back to a pool the later passes carve from once the front end is released (decision 0633). Max RSS on linux/arm64, cold: the gcp aiplatform test build 2.274 to 2.078 GB, xo's own build 4.012 to 3.855 GB; wall and the alloc and HTTP benchmarks within noise. `XO_HEAP_REGION=0` turns it off.
- Build speed (compiler): the front end lowers function bodies on up to 6 workers ahead of their turn, following the call graph, and the build replays their entries in queue order (decision 0637 stage 3); output is byte-identical (any `XO_FE_SPEC`, `XO_EMIT_JOBS`). fe.build of xo's own build on linux/arm64 4966 to 2312 ms (medians of 3, cold); a program with little source per checker table entry (the gcp aiplatform and compute clients) builds serially as before. `XO_FE_SPEC=N` sets the workers (0 or 1 off).
- Build speed (compiler): the front end cache keys functions generic only over effects (decision 0637), so a warm build replays them instead of lowering them: fe.build of the gcp aiplatform client on linux/arm64 warm 991 to 893 ms serial, 1270 to 1080 ms at the default; a cold build pays about 2% CPU to record them. Output is unchanged.
- Security (std/norm, every backend): `normalize` and `is_normalized` follow x/text's stream-safe text (a U+034F after 30 non-starters in a row), so a long run of combining marks normalizes in linear time (it was quadratic: about 22 s for 1 MB of marks) and such text normalizes as Go's does. Affected: 0.38.0 to 0.51.1.
- Security (std/jpeg, every backend): `jpeg.decode` allocates a large image's planes and a progressive image's coefficients only as far as its scans fill them, as Go's lazily zeroed pages do, so a small file whose header asks for a large image and whose scans fail early no longer costs the whole image first (a 20 KB file asking for 10000x10000: 1.1 s and 1.5 GB before, under 1 ms and 4 MB now). Affected: 0.38.0 to 0.51.1.
- Security (std/png, every backend): `png.decode` with `max_pixels` at or above about 2^60 (no limit) refuses a header too large for an Int to hold the image as Go's "dimension overflow", where summing its rows overflowed and faulted (a 2147483647x2147483647 16 bit RGBA header), and `png.decode_config` refuses the headers Go refuses. The default limit already refused them. Affected: 0.38.0 to 0.51.1.
- Security (std/csv, every backend): a `csv.reader`'s fields are valid UTF-8 (decision 0259): a file's bytes that are not UTF-8 became Str fields unchecked, so the 7 byte file `"x""\x82"` read and written back with `csv.format` faulted; each byte of an invalid sequence is now U+FFFD, error columns stay Go's. A line longer than the read buffer was searched and copied again after every 64 KiB read, quadratic (a 128 MB line 1,489 ms, now 27 ms). Affected: 0.38.0 to 0.51.1.
- Security (std/amqp, every backend): `amqp.decode` and the frame and message decoders built on it refuse a list, map or array declaring more elements than its body has bytes, or more than 65,536, as go-amqp v1.7.0 does; an array was exempt from the first check, so a value of a few bytes could ask for billions of elements of a type that takes no bytes and grow without bound (10 bytes asking for 10 million: 244 MB before, refused at once now). Affected: 0.41.0 to 0.51.1.
- Build speed (compiler): reference count liveness runs on bit sets over each function's leaves numbered once in sorted order (decision 0639), where it kept a map per block and sorted every block's set again; output is byte-identical. xo's own build (linux/arm64): CPU 0.939, wall 0.963, max RSS 0.958.
- Runtime (native): in a container with a CPU limit (a Linux cgroup's `cpu.max`, as `docker --cpus=2` or a Kubernetes CPU limit sets) the worker pool takes max(2, ceil(quota / period)) threads, as Go 1.25's GOMAXPROCS, where it took one per visible CPU (decision 0638). An HTTP server on a 28 CPU host under a 2 CPU quota served 1.4x (32 connections) to 2.1x (128) the requests per second, with p99 5.2 to 3.5 ms and 58 to 3.9 ms (Go 1.26: 3.1 and 5.0 ms). The count now includes the thread that runs `main`, which helps run tasks while main waits (decision 0640, as Go's Ps): `XO_THREADS=N` means at most N threads running tasks where it ran N workers plus that thread, which under a quota of N CPUs was throttled every period. `XO_THREADS=1` still has one worker beside main's thread. The scheduler's monitor thread sleeps as Go's sysmon (1 ms doubling to 10 ms while it has nothing to act on), so under a 2 CPU quota an HTTP server is throttled 0 to 1 times in 12 s where it was 1 to 6, with the same throughput and latency. `XO_THREADS` is documented (spec core 7.4) and still wins; `XO_RTSTATS=1` prints the count.
- Error path speed (native backends, decision 0632): a `?` frame formats a parameter of 256 bytes or more when it is captured, only as far as the 64 bytes the trace shows, instead of copying the value: 20,000 errors through three frames with a 40 KB request struct take 19.7 ms, were 59.0 ms (linux/arm64). The printed trace is unchanged.
- Security (std/uuid, native backends): `uuid.parse` of some texts holding multi-byte characters faulted while building its error, so a program parsing a peer's UUID text could be stopped; it now answers google/uuid's error. Affected: 0.51.1 and earlier.
- Feature (std/http client): `Client.with_max_idle_per_host(n)` sets how many idle HTTP/1.1 connections are kept per host (Go's `Transport.MaxIdleConnsPerHost`; default 2 as Go, negative none), so a service making many concurrent calls to one backend reuses connections instead of redialing.
- Tools (xo run, test, build): `--check=free,guard,leak` (or `all`) turns on the native runtime's memory checks (decision 0638, spec core 5.5): a use after free faults or ends the program with status 70, an overrun of a runtime record faults, and `leak` reports the blocks live at exit and fails the run (status 1) when there are any. `xo build --check` keeps free and leak on in the binary unless its environment sets XO_FREE_CHECK or XO_LEAKCHECK (`0` turns one off). The Go backend refuses the flag; wasm and LLVM take leak only.
- Build speed (compiler): the inliner runs in waves on the task pool (decision 0636) where it walked every function on one thread; output is byte-identical (any `XO_EMIT_JOBS`). inline.apply (linux/arm64, cold caches) takes 2.0 to 2.2 s for the gcp aiplatform/apiv1 test build (was 3.8 to 4.7 s) and 3.2 to 3.9 s for xo's own build (was 7.6 to 9.6 s); xo's own build is 9.8% faster in wall time, 2.3% more CPU.
- Security (std/url, every backend): `url.Values` keeps each key's values in an insertion-ordered Map, as Go's map, where `get`, `all`, `has`, `add`, `set` and `remove` scanned a key list and `add` and `parse_query` copied a key's values to add one, so a handler reading every key of a query a peer fills with up to 10,000 parameters, or one key's 10,000 values, did quadratic work (Mac: reading every key 65 ms to 0.15 ms, Go 0.17 ms; one key's values 189 ms to 0.54 ms).
- Code size (arm64 and amd64 native, decision 0624): an enum's words past its active variant's payload are also no longer written where the value is passed to a call or a block, stored into a struct field or a by-reference argument, or written back to a `var` parameter; a struct of `None` fields passed between blocks moved every word. The gcp BigQuery sample is 2.02% smaller, gcp calendar 0.79%, aws presign 0.48%, xo itself 1.35% (__text). Output unchanged; `XO_PASSES=-deadw` restores the zeroing.
- Code size (native arm64 and amd64, but Windows): a run of 16 or more releases (`ldr x0, [sp, #N]; bl drop`, on amd64 `movq N(%rsp), %rdi; callq drop`) that a function repeats verbatim is written once, as a local subroutine past the function's body, and each copy calls it (decision 0634). xo's own code is 4.9% smaller on both (darwin/arm64 __text 37.28 to 35.46 MB, linux/amd64 .text 89.11 to 84.78 MB); programs without large scopes of owned values change little. Fault traces, CPU profiles, `xo debug` and `xo dev symbolize` show the function once, at the line of the copy that ran. `XO_PASSES=-ladders` turns it off.
- Code size (amd64 native): a copy of 32 or more words between memory (a large value or a call's large arguments) is one `rep movsq` instead of 16 byte `movdqu` pairs: the gcp aiplatform/apiv1 test build has 33% fewer instructions (31.4 M to 21.1 M). The arm64 backend made the same copies compact in 53d136544 and 0631.
- Build memory (compiler): a generic function's parsed body is given back after each instance is built (the next instance parses it again), where every generic body was kept to the end of the front end: the gcp aiplatform/apiv1 test build (Mac, cold, default caches) peaks at 2.48 GB footprint, was 2.53 GB; xo's own build is unchanged.
- arm64 code generation (size): a closure capturing a value of 16 words or more held in memory copies it into its environment with memcpy instead of word by word; with the far frame change above, the gcp aiplatform/apiv1 test build has 47% fewer instructions than before both (23.06 M to 12.28 M).
- arm64 code generation (size, build memory): a run of frame accesses past the 32 KB `ldr` reach shares one `add x28, sp, #k, lsl #12` while x28 still holds that page, and a word copy of a large value makes its far base once per page instead of once per word. The gcp aiplatform/apiv1 test build has 43% fewer instructions (23.06 M to 13.22 M; 27% of its text was those adds), and building it (linux/arm64, default caches, cold) takes max RSS 3.36 to 2.46 GB (-27%) and CPU 0.89. Programs without large frames compile to the same code (the HTTP CRUD server and the alloc bench: identical assembly).
- Fix (compiler, front end cache): an HTTP server program built after another (websocket_deadline then websocket) warned that the entry of a closure of http.Server.serve did not replay ("read type Chan[()]"); the build fell back and its output was right. An entry now carries the types its closures read from outside it, and its owner misses quietly where one is absent. 0.51.0 has the warning.
- Fix (compiler, front end cache): a std/log program built after another std/log program (log_error then log_with) warned that a front end cache entry for log.record did not replay ("its body did not decode: no fn(log.Level) -> Bool"); the build fell back and its output was right. The entry now records the interface slot function types it reads, so it is used only where they exist. 0.51.0 has the warning.
- xo build --race (darwin, linux): ThreadSanitizer's trace parts are 128 KB, as in Go's race runtime (were 256 KB): a program that finishes millions of tasks holds about 1 GB less at 6 million tasks, and its race memory per finished task is 1.05 of Go's (was 1.41); races are reported as before (decision 0616 section 2a). The release rebuilds the darwin and linux race runtimes.
- Perf (std/csv, native backends): a `csv.reader` checks each line's UTF-8 once, takes a separator's length without building its text each record, sizes a record's field list from the last record, and builds a quoted field with a doubled quote or a line break in one buffer: bench/perf/csv on linux/arm64 host 1, `--ab` against each parent, reader 0.913, then 0.873 and 0.923, parse 0.869 and 0.905.
- Perf (compiler, native backends): a string interpolation with a number and a piece after it (`"2026-10-${d}T12:00Z"`) starts from a Str of the size it needs, so its pieces append in place instead of copying the first text and growing again: bench/perf/timego parse faster (`--ab` on linux/arm64 host 1 in the commit).
- xo build (memory, decision 0629 step 2): with the back-end cache on (the default), each part's new cache entries go to its spill file a megabyte at a time instead of all at the part's end. Max RSS on linux/arm64 with the default caches, cold: the gcp aiplatform/apiv1 test build 3.35 to 2.71 GB (-19%), the self build 4.03 to 3.99 GB (within noise: its peak is not in emit); wall and CPU within noise. The output is byte for byte the same.
- xo build (native arm64 and amd64, decision 0624): an enum's words past its active variant's payload are no longer written where the value is returned, stored into a list element, or held in a returned or stored struct or tuple literal; they were zeroed. Code is smaller: the gcp BigQuery sample 1.10%, gcp calendar 0.32%, aws presign 0.39%, xo itself 0.14% (__text). `XO_PASSES=-deadw` restores the zeroing; `XO_PASSES=+deadw_poison` writes 0xDEADBEEFDEADBEEF there instead, to catch code that reads a word of an inactive variant. Output unchanged.
- xo build (memory, decision 0629): past 256 MB of a program's assembly text (darwin, linux, freebsd; arm64 and amd64), each part's text waits between code generation and assembly in an unlinked file instead of the heap, and the passes after code generation and the assembler read the parts back one at a time. The output is byte for byte the same. `XO_TEXT_SPILL=off|on|MB` sets it. Max RSS on linux/arm64 with the default caches, cold: the gcp aiplatform/apiv1 test build 3.74 to 3.36 GB (-10%), the self build 3.87 to 3.64 GB (-6%); wall and CPU within noise. Peak disk about 0.6 GB, freed as the build ends however it ends.
- Perf (std/x509, native backends): `verify` parses only the roots of `roots` whose subject issues the leaf or an intermediate, as Go's lazy pool: 150 roots in a list, verify150 0.399 of before (551.5 to 220.1 ms, `--ab` on linux/arm64 host 1). A root that does not parse fails verify only when it is a candidate.
- xo build (performance and memory, decision 0628): a struct dropped after part of it was used (a client's service tree after one method call) is released subtree by subtree, one release of each complete subtree instead of a field read chain and a release per counted leaf. The gcp aiplatform/apiv1 test build (919 tests holding a 1,836 leaf service tree) went from 15.6K SSA values a test to a few hundred: `xo bench --ab` on linux/arm64 host 1 (n=9), CPU 0.540, wall 0.611, max RSS 0.659 (4.63 to 3.05 GB); the self build's max RSS 0.981, CPU and wall within noise; xo's __text 0.34% smaller.
- Feature (std/x509, all backends, decision 0626): `x509.CertPool` (`cert_pool(certs)`, `add`, `certificates`, `len`) holds certificates parsed once, and `VerifyOptions.root_pool` and `intermediate_pool` take one, as Go's CertPool; `roots` now defaults to empty. Verifying against 150 roots with a pool takes 0.525 of the time with a list (bench/perf/x509 pool150 against verify150, linux/arm64 host 2, 615.7 to 323.4 ms). Existing calls compile and behave as before.
- Perf (std/time, std/timego, native backends): `time.format` with a layout text, `Layout.format`, and timego's RFC 3339 parse and format are faster, as Go's nextStdChunk and appendInt: `--ab` on linux/arm64 host 1, format 0.805 then 0.880 (70.0 to 49.3 ms over both), format_layout 0.938, timego parse 0.819 and format 0.912. Output unchanged.
- Fix (std/url, native backends): an IP literal holding an escape of a byte from 0x80 (`[fe80::1%A5eth0]`) fails with Go's ParseAddr error instead of parsing the escape as a zone.
- Fix (std/url, native backends): such an escape before a `%25` zone (`[%e80::1%25eth0]`) fails with Go's ParseAddr error too, the zone quoted and "(at ...)" taken from the address, instead of netip reading the escape as the zone.
- Fix (std/url, native backends): a host's port starts at the last colon for every scheme but http and https, as Go 1.26.11's parseHost (go.dev/issue/78077); before, only postgres URLs did.
- Security (std/x509, macOS): `system_roots` applies the user and admin trust settings: a root denied for SSL is left out and a root trusted there is added, as Go 1.16's loadSystemRoots (GO-2022-0171; affects 0.51 and earlier). TLS on macOS already applied them through the Security framework.
- xo build (performance, decision 0448): the compiler's loops over an SSA value's arguments read the argument pool by index instead of an iterator call per element: CPU 0.983 of before on xo's self build, 0.990 on the gcp aiplatform test build (linux/arm64). Output unchanged.

## v0.51.1 (2026-11-14)

A security release: a small hostile compressed input could make an Xo program decoding it use far more memory or CPU than its size (an HTTP client reading a gzip response, `xo mod` fetching a module zip), and a `Date` or `Civil` with an extreme year, as a JSON request body can hold, or a long numeric character reference given to `html.unescape_string` faulted, so one request could stop a server.

- Security (std/compress, native backends): a `Decompressor` write held about 16 bytes of memory per byte it decoded, and a write returns everything the input it has completes, so a hostile gzip HTTP response of about 62 KB took an Xo HTTP client 1 GB, and up to about 16 GiB under the default `max_size` of 1 GiB; output is now copied once (a write inflating 1.3 MB to 206 MB peaked at 3.34 GB, now 420 MB). One DEFLATE block fed in small writes cost quadratic time (it was decoded again from its start on every write: a 4 MB block in 16 KB writes took 2706 ms, now 56 ms; a hostile 64 MB block about 11 minutes of CPU). Input after a zlib or raw stream's end is dropped instead of kept, and a `Decompressor`'s first error is returned by every later `write` and `finish` without decoding, as Go's readers keep theirs. Affected: 0.51.0 and earlier.
- Security (std/archive, `xo mod`): `unzip` inflated a deflated file to its end before checking its declared size, and `unzip` and `gunzip` had no output limit, so a small hostile zip (a module zip from a proxy, too) could take gigabytes of memory: a 204 KB zip took 276 MB for 200 MB of output, now 3.6 MB. Each file now stops past its declared size (Go's `zip: not a valid zip file`); both take `max_size` (default 1 GiB; unzip checks the declared sizes first); `xo mod` caps a module zip at 500 MB and its xo.mod and LICENSE at 16 MB, as Go. Affected: 0.51.0 and earlier.
- Security (std/http client, native backends): a streaming client read of a gzip response gave the whole received chunk to the decoder at once, so about 1 MB of hostile gzip could ask for up to 1 GiB of output in one step (6.4 GB of memory in 0.51.0 for a 1000 MB bomb, now 23 MB); the body now goes to the decoder 4 KiB at a time, so one step's output stays near 4 MB. `read_all` still gathers up to its `max_size` (default 1 GiB): pass a smaller one for untrusted servers. Affected: 0.51.0 and earlier.
- Security (std/time): a `Date`, `ClockTime` or `Civil` may hold any fields (a struct literal, or a JSON body decoded through `derive Json`), and with a year or another field far outside the calendar, `Date.weekday`, `add_days`, `add_months`, `days_until` and `display`, and `Civil.unix`, `to_time` and `format` faulted on the native backends (an intermediate overflow), so a server calling one of them on a decoded value could be stopped by a request; the Go backend gave wrong answers instead. Now weekday, display, to_time and format answer for every field, and the others fault only when their answer itself does not fit `Int`. Golden time_hostile_date: a server decoding a `Date` at `Int`'s ends answers 200 on every backend, where 0.51.0's native backends answered 500.
- Security (std/html): `html.unescape_string` no longer faults on a long numeric character reference on the native backends (a peer's text could stop the program or answer 500 in a handler, 0.35.0 to 0.51.0); it reads the digits as Go's rune does and follows Go's rule for references of three bytes or fewer (`&#x;` is U+FFFD, and `&#9` before another byte stays text).

## v0.51.0 (2026-11-13)

A security release (std/http, std/x509, std/tls, std/json, std/template and more;
Go 1.26.11 for the Go backend). The release notes (the GitHub release) group
these entries; the two breaking changes (fields named `-` on the wire, decision
0622; protocol error text quoted, GO-2026-5039) come first, each with its migration.

- Fix (xo build, every backend): a build after another program's build filled the front end cache no longer fails with XO1201 at std/native/log.xo (`a call of the interface method Handler.enabled with a missing or var argument`): a replayed function's interface value type gets its method tables made again (compiler/ssa iface_type; regression test internal/arm64 TestFrontCacheReplayMadeInterface). The failure was an error, never wrong code. Affected: 0.51.0 before this respin only.
- Security (std/http, native backends): a server closes the connection after a request with both Transfer-Encoding and Content-Length, framing it by chunked as RFC 9112 6.3 requires (request smuggling class). Affected: 0.50.1 and earlier.
- Security (std/http, native backends): a client refuses a Host with CR or LF (`http: invalid Host header`) and writes a User-Agent's CR and LF as spaces, as Go (GO-2023-1878). Affected: 0.50.1 and earlier.
- Security (std/http, all backends): a CONNECT ends HTTP on its connection, as Go 1.26.11 (GO-2026-6613, GO-2026-6605): the server closes after any answer and sends a 2xx one without framing fields, the client never pools the connection (send or open), and ReverseProxy answers CONNECT 405. Affected: 0.50.1 and earlier.
- Security (std/http, all backends): ReverseProxy forwards a query that does not parse rebuilt from what parsed, as Go's cleanQueryParams, so the upstream sees only what the rewrite hook saw (GO-2022-1038, GO-2026-4976). Affected: 0.50.1 and earlier.
- Security (std/http, all backends): Request.query_all and url.parse_query count the parameters before splitting and stop at 10000, as Go's ParseQuery (GO-2026-4341). Affected: 0.50.1 and earlier.
- Security (std/http, native backends): an HTTP/2 server decodes a header field cut across CONTINUATION frames once (GO-2023-1571), and an empty CONTINUATION frame that does not end the block is not decoded at all. Affected: 0.50.1 and earlier.
- Security (std/http, native backends): an HTTP/2 server's SETTINGS and connection WINDOW_UPDATE frames no longer walk every open stream (GO-2026-6611). Affected: 0.50.1 and earlier.
- Security (std/http, native backends): a streamed request's declared trailer names are capped at 64 and deduplicated (GO-2026-6603). Affected: 0.50.1 and earlier.
- Security (std/http, all backends): an HTTP/2 client drops a response's connection specific fields and a Content-Length that is not one value of at most 2^63 - 1 (GO-2026-6610). Affected: 0.50.1 and earlier.
- Security (std/http, native backends): serve_content ignores a Range header of more than 200 ranges, as Go 1.26.11 (GO-2026-6609). Affected: 0.50.1 and earlier.
- Security (std/http, native backends): an HTTP/1.1 server never sends a 100 Continue after the response head, and the head waits out one being sent (GO-2021-0224). Affected: 0.50.1 and earlier.
- Security (std/http, native backends): an HTTP/1.1 server reads a slowly sent request head in linear time; it rescanned and reparsed the whole head on every read. Affected: 0.50.1 and earlier.
- Security (std/http, native backends): one HTTP/2 connection buffers unfinished request bodies of at most four times XO_HTTP_MAX_BODY together; the stream that would pass it is refused with REFUSED_STREAM, which a client may retry. Affected: 0.50.1 and earlier.
- Security (std/multipart, all backends): a part's header is read in linear time, a streamed reader's header line stops at the header limit as it is read (GO-2024-2599), and parse_form's header limit never goes below zero (GO-2026-6608). Affected: 0.50.1 and earlier.
- Security (std/textproto, all backends): read_header is linear in the number of fields (40000 fields: 5.8 s to 3 ms); std/mail, std/multipart and std/smtp read headers with it. Affected: 0.50.1 and earlier.
- Security (prelude, Windows, all backends): a sub Fs denies Windows device names (NUL, COM1, CONIN$, ...) and colons under its root, so `http.file_server` cannot open a device (GO-2022-1143). Affected: 0.50.1 and earlier.
- Fix (std/url, std/netip): a bad escape in a URL's user stops at the colon before the password, and netip's error quotes non-UTF-8 input, as Go's texts (found by the std/http fuzz harnesses).
- Fix (std/http, native backends): an HTTP/2 server closes a connection it failed at its linger deadline even while the peer keeps sending.
- xo build (native arm64 and amd64, decision 0624): `XO_PASSES=+deadw` leaves a returned enum's words past its active variant's payload unwritten (and a variant literal's, stored into a list element) instead of zeroing them (off by default; the gcp BigQuery sample is 1.1% smaller with it). `XO_PASSES=+deadw,+deadw_poison` writes 0xDEADBEEFDEADBEEF there instead, to catch code that reads a word of an inactive variant. Output unchanged.

- Security (std/textproto, std/multipart, std/smtp, std/http client; every backend; GO-2026-5039): protocol errors quote the line they report, as Go 1.26.2 and later do, so a peer's control bytes or newlines cannot forge log lines: `malformed MIME header line: ": v"` (a control byte as `\x01`), `short response: "12 x"`, and a reply's error `550 "5.1.1 no such user"` (textproto's coded error and `SmtpErr.display()`). **Breaking** for a program that matched the old text; match the quoted form. The Go backend gives the same text with Go 1.26.2 or later.
- xo build (memory, decision 0448): the compiler keeps each function's SSA argument lists in one pool instead of a List per value: max RSS 0.80 to 0.83 of before on the largest SDK build measured (gcp aiplatform/apiv1's test build) and 0.873 to 0.885 on xo's self build, whose wall and CPU also fall (0.958 and 0.953 on linux/arm64). aiplatform's build takes 12 to 14% more CPU (4 to 5% wall), from memory placement in the native backend's register allocator; a follow-up works on winning it back. Output unchanged.
- xo build (native arm64 and amd64, decision 0624): `XO_PASSES=+deadw` leaves a returned enum's words past its active variant's payload unwritten (and a variant literal's stored into a list element, or held in a struct or tuple literal that is returned or stored) instead of zeroing them (off by default; the gcp BigQuery sample is 1.1% smaller with it). `XO_PASSES=+deadw,+deadw_poison` writes 0xDEADBEEFDEADBEEF there instead, to catch code that reads a word of an inactive variant. Output unchanged.
- Perf (darwin): an edit build with the run cache on (the default) no longer copies std's 40 MB store into memory for its undefined-symbol check: llvm-fib's edit peak 87.5 MB to 44.0 MB (0.05 to 0.04 s) on the Mac, the same as with the run cache off. The run cache's recording file system made the check read the store whole instead of mapping it.
- Fix (std/json, native and LLVM backends): `json.from_value` refuses a Value nested deeper than 10000 levels with the scanner's `exceeded max depth` error, as `decode` refuses such a text and as the Go backend already did.
- Performance (windows/arm64, std/crypto, std/crc32): Windows on arm64 now uses the CPU's AES, PMULL, SHA-1, SHA-256, SHA-3, SHA-512 and CRC32 instructions, read with IsProcessorFeaturePresent as golang.org/x/sys/cpu does; it found none and ran every cipher and hash in software. On a Windows 11 arm64 VM: AES-GCM 2270 to 158 ms, SHA-1 2750 to 635 ms, SHA-512 795 to 497 ms. Arm's DIT stays off on Windows (no feature flag names it), as in Go; the constant time code's dudect passes there without it (decision 0619).
- Security (std/native/llrt/rsa): the RSA private key operation's check of its result against the public operation compares in constant time (`ct.bytes_equal`, as Go's constant time Equal); a `==` on Bytes could stop at the first differing byte.
- Security (xo build, LLVM at -O0): std's constant time modules (ct, rsa, bigmod, x25519, nistec, ed25519, mlkem) compile at -O2 even in a -O0 build (`xo test`'s default), so their masks stay in registers: at -O0, `rsa.pkcs1_unpad` kept them on the stack and its time followed the padding's zero byte on AMD Zen 5 and Apple silicon (decision 0619 step 4, the fallback where no DIT is).
- Security (std/json, native backends): the error path of a number out of Float's range deep in a document is joined once; it was built a level at a time, copying the path below at every level (quadratic for deep long keys: a 10 MB text copied about 50 GB). Found by the decision 0616 json review's second reader.
- Security (std/json, every backend): a TokenReader resumes the scan of an unfinished string, number or literal where the last write stopped; it rescanned the token from its start on every write, quadratic in a long token sent in pieces (a 400 KB string in 64 byte writes: 584 ms, now under 1 ms). Tokens and errors are unchanged.
- Fix (std/json): `skip` and `value` on a `json.token_reader` return why they cannot read; they only ever saw the rest of one token and reported `invalid JSON: unexpected EOF`, which read as a truncated input. Readers from `json.tokens` are unchanged.
- Fix (std/time and every duration reader, native backends): a duration text of 20 or more digits past the range, such as `92233720368547758097ns`, is an error as in Go, where it wrapped to a small value (17 ns). Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): IP name constraints whose address carries host bits are masked before matching, as Go 1.27.4; an excluded range written with host bits could fail to exclude an address in it. Affected: 0.50.1 and earlier.
- Security (std/archive untar, native backends): the holes of an archive's sparse files add at most 1 GiB, past which untar fails with "archive/tar: sparse files expand past 1 GiB"; a few KB could declare terabytes, all built in memory. Affected: 0.50.1 and earlier.
- Security (std/archive untar, native backends): an old GNU sparse map longer than 1 MiB is "archive/tar: sparse map too long", as Go 1.26.11, where every extended block was read. Affected: 0.50.1 and earlier.
- Security (std/tls, native backends): a peer may send at most 16 records or post-handshake messages in a row that do not advance the connection (empty application data, warning alerts, KeyUpdates, tickets), as Go 1.26.11; KeyUpdate spam cost a key derivation each. Affected: 0.50.1 and earlier.
- Security (std/template html mode, native backends): Go 1.26.11's html/template fixes (CVE-2026-56858 and go.dev/issue/81821, 81823): a value after `{`, `}`, `${`, `yield`, a keyword property or a `#private` name in a script is escaped for the right regexp or division context; `<script type="">` is JavaScript; `url =` in a meta refresh is filtered; branches at different template literal brace depths do not join. Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): an IPv4-mapped IPv6 address (::ffff:a.b.c.d) in a SAN or an IP name constraint is a parse error, as Go 1.27.4; such a SAN matched an IPv4 host while escaping IPv4 excluded ranges. Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): the certificate policy graph uses maps, as Go; a chain with 3000 policies and mappings took 29 ms, now 1 ms. Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): duplicate extensions and policies are found with a map; a certificate with 30000 extensions took 453 ms to parse, now 4 ms. Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): PKCS #12 MAC verification compares in constant time, as Go's hmac.Equal. Affected: 0.50.1 and earlier.
- Security (std/x509, std/tls; native backends): verification deduplicates the intermediates and roots in linear time (8000 intermediates: 80 ms to 9 ms); a peer's chain made it quadratic. Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): chains holding one of the eight compromised intermediates Go 1.27.4 distrusts (by SubjectPublicKeyInfo SHA-256) are refused, as Go (GO-2026-6809). Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): name constraints are checked in n log n time, as Go (GO-2025-4007, CVE-2025-58187); 4000 constraints over 4000 names took 62 ms, now 1 ms. Affected: 0.50.1 and earlier.
- Security (std/x509, std/tls; native backends): a host name check splits the host once, and a certificate with 100 or more names gives `x509: certificate is valid for N names, but none matched HOST` instead of listing them, as Go (GO-2025-4155, GO-2026-5037). Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): chain building counts every candidate toward the 100 signature check limit and stops at it, and policy validation prunes once per certificate, as Go 1.27.4 (GO-2026-4947, GO-2026-4946); a crafted intermediate pool can now end with `signature check attempts limit reached` where it was an unknown authority. Affected: 0.50.1 and earlier.
- Security (std/asn1; WebAssembly and Go backends): `parse` reads nested values by offset instead of slicing each level, which copied the input per level there (800 KB of nesting ran wasm out of memory). Affected: 0.50.1 and earlier.
- Security (std/asn1): `parse` stops at Go's 10000 nesting levels with `asn1: structure error: nesting depth exceeded` (GO-2026-5972); deeper input could exhaust the stack. Affected: 0.50.1 and earlier.
- Security (std/x509, std/tls, std/http; native backends): PEM text is read in linear time with Go's pem.Decode rules (GO-2025-4009, CVE-2025-61723); a long run of BEGIN lines took quadratic time, and near-PEM text Go refuses (missing base64 padding, a wrong END line) was accepted. Affected: 0.50.1 and earlier.
- Security (std/x509, native backends): DNS name constraints compare a wildcard SAN case-insensitively, as Go 1.27.4 (GO-2026-4866, CVE-2026-33810); affected: 0.50.1 and earlier. The Go backend gets the fix from a Go 1.27 toolchain.
- Fix (std/x509, native backends): `Certificate.ext_key_usage` lists the extended key usages in the extension's order, as spec/std.md 41 and the Go backend give them; native listed the usages Go names first and the others (`Other`) after. Found by the new x509 fuzz harness (internal/stdtest/x509fuzz_test.go).
- Fix (std/json): `JsonWriter.raw` with `escape_html` escapes U+2028 and U+2029 too, as Go's compact with escaping; it escaped only `<`, `>` and `&`.
- Fix (xo build, wasm components): building a wasip2 component that reaches files, processes or sockets reports XO1515 again; it crashed with an internal fault while naming the call chain.
- Performance (code size, native and LLVM, decision 0623): derived Json decoders share their error exits' releases (a ladder of release tails), where every field's error released every earlier field: a 60 field struct's decoder is 65.3 to 22.7 KB, the gcp BigQuery sample 11.6% and xo itself 1.3% smaller; bench/perf/json decodes invalid input 4.8% faster and small documents 0.8% slower (linux/arm64, 3 rounds).
- Performance (code size): derived Debug prints an enum of three or more unit variants from one table of its names, and a struct field's separator and name as one literal; the gcp BigQuery sample is 1.5% smaller. Output unchanged.

- windows/arm64 builds with the native arm64 backend by default (decision 0569, owner 2026-11-09): no `--backend=arm64` needed, and `--targets=all` with no `--backend` builds all seven targets.
- Fixed (Windows hosts): `use c` found no clang on a Windows host even with clang.exe on PATH, so a binding failed with "`use c` needs clang to read C headers" unless XO_CLANG named it: the header binder's PATH lookup now tries %PATHEXT%'s extensions, as `xo build`'s does.
- xo build (windows/arm64, decision 0569): a `use c` build on a Windows host needs no XO_WINSYSROOT: with none set it uses the installed MSVC (the newest Visual Studio installation vswhere names) and Windows SDK (the registry's KitsRoot10, else Program Files (x86)\Windows Kits\10), and when one is missing the error names it (Visual Studio, its C++ tools for the architecture, or the SDK's import libraries). XO_WINSYSROOT still wins when set.
- Fixed (windows/arm64, decision 0569): a `use c` program calling the C library's strtol, atoi, `<ctype.h>` or the printf family did not link (undefined toupper): the link now adds the SDK's ucrt.lib after kernel32.lib, and calloc and realloc come from Xo's heap with malloc and free. Windows is LLP64: C's `long` is 32 bits there, and the UCRT's printf rounds an exact half away from zero.
- windows/arm64 `--race` says why it fails: there is no race runtime for windows/arm64 (ThreadSanitizer has no windows/aarch64 platform), not "experimental".
- xo build (native backends, decision 0612): borrowed struct projections are on again. 0.50.1 turned them off after a native build of the Azure SDK's pagers crashed; the crash was the arm64 result clobber fixed in 0.50.1 (a large struct result read in place, overwritten by a cleanup call), which a build with them off hit too.
- Performance (code size, native arm64): a function's framed returns share one epilogue (restore, frame pop, ret) instead of each repeating it; xo itself is 1.8% smaller, the gcp BigQuery sample 2.2%, Calendar 2.9%, aws presign 3.4%. Speed unchanged (self build --ab within noise on linux/arm64). Not on windows/arm64, whose unwind codes describe each epilogue. `XO_PASSES=-shareret` turns it off.
- xo build (windows/arm64, decision 0388): separate compilation is on by default on a windows/arm64 host, as on darwin, linux and windows/amd64: a build links the program against std's prebuilt ARM64 COFF store, so a cold build of a program whose std variants are cached takes about half the time (hello 1.6 to 0.8 s, an HTTP service 3.1 to 1.2 s on a Windows 11 ARM VM). `XO_SEPCOMP_DEFAULT=0` turns it off.
- **Breaking** (decision 0622): a field whose wire string is exactly `-` (`as "-"`, `json "-"`, `sql "-"`) is now left out of `derive Json`, Toml and `SqlRow`, as Go's `json:"-"` is and as Cbor, Yaml and Xml already did; it was the JSON key or column `-`. Migration: write `as "-,"` for the key `-`. `proto "-"` leaves a field out of `derive Proto`. A decoder fills a skipped field with its default, else its type's zero; one with neither (a struct or enum type) is the new error XO0440. Fix: derive Yaml now reads a `-,` field (the key `-`) it already wrote.
- Fix (native and LLVM backends): a std struct whose field defaults to `Time.UNIX_EPOCH` (std/log's `Record.time`) can be built without that field; it failed with XO1201 ("the name `Time` here") while the Go backend printed the epoch.
- `xo test --run='a|b'` selects the tests whose name contains either text, as Go's `-run` alternation reads (a `|` was taken literally and matched nothing), on every backend.
- Security (std/crypto, std/tls, arm64): the RSA private key operation and decryption's padding checks, X25519, P-256/P-384/P-521 key generation, ECDH and ECDSA signing, Ed25519 keys and signing, and ML-KEM run with Arm's DIT bit set (decision 0619), as Go 1.24's crypto does. A test binary built at LLVM's -O0 checked PKCS #1 v1.5 padding in a time that followed the data on Apple silicon (dudect |t| 81, no branch in the code); with DIT every class pair passes (max |t| 3.8 at -O0, 1.9 native, 3.1 at -O2). CPUs without FEAT_DIT, x86-64 and wasm are unchanged.
- std/log (decision 0617 C): log handlers. `log.configure_handler(h)` sends every record to a `Handler` (an interface with `enabled` and `handle`), built from `text_handler` or `json_handler` over a `Sink` (standard error or output, a `File`, a `Conn`, or a function), combined with `multi` and `level_range` (per level destinations). A handler sees each field as a typed `log.Value` and the record's time; `log.dropped()` counts lines a sink failed to write. The call that installs a handler performs its effects (a file handler: `fs.write`), and code that logs keeps `uses log` (spec core 6.3, "the installer pays"). `xo audit` lists each install site with its effects.

- Security (std/x509, std/tls, native and LLVM backends): an RSA key below 1024 bits no longer verifies a certificate or TLS handshake signature; the floor was 128 bytes, so a 1017 to 1023 bit key verified where Go refuses it.
- Language (decision 0617 A): format specs in interpolation, `"${x:SPEC}"` with `[[fill]align][+][0][width][.prec][type]`: `${n:>6}`, `${n:06}`, `${n:x}`, `${f:.2f}`, `${f:e}`, `${s:*^10}`. Numbers print as Go's fmt prints the same verbs, on every backend. A spec the value's type does not take, or text after the colon that is not a spec, is the new error XO0180 (it was XO0160 before, when `:?` was the only spec).
- std/http (decision 0617 B): `Client.with_jar(store, clock)` keeps cookies between requests, as Go's `Client.Jar`: each request and redirect hop carries the store's cookies, and every response's `Set-Cookie` is stored, a redirect's included. `cookiejar.Jar` is a `CookieStore`; a program may write its own. `cookiejar.new_with()` consults the public suffix list (std/publicsuffix), as Go's jar with x/net's `publicsuffix.List`. The call performs the clock's and the store's effects; `send` stays `uses net.dial` (spec core 6.3, the installer pays).
- std/publicsuffix (decision 0617 B): `public_suffix(domain)` and `effective_tld_plus_one(domain)` from the Mozilla public suffix list, as golang.org/x/net/publicsuffix answers (x/net v0.60.0's list, `publicsuffix.VERSION`).
- std/http (decision 0617 B): `Client.with_proxy(url)` and `Client.with_proxy_for(f)` send requests through an HTTP proxy, plain http in absolute form and https through a CONNECT tunnel (TLS to the server inside, its certificate verified), with `Proxy-Authorization: Basic` from the proxy URL's userinfo; `with_proxy_for(httpproxy.proxy_from_env(os.env))` follows HTTP_PROXY, HTTPS_PROXY and NO_PROXY. An attenuated Net must admit the proxy as well as the target.
- Fix (Go backend): an HTTP client no longer goes through the proxy named by HTTP_PROXY or HTTPS_PROXY on its own (Go's DefaultTransport does), which the native backends never did and Net.only did not check; set one with `with_proxy_for(httpproxy.proxy_from_env(os.env))`.
- std/httpproxy (decision 0617 B): which proxy a request goes through, from HTTP_PROXY, HTTPS_PROXY and NO_PROXY, as Go's http.ProxyFromEnvironment: `httpproxy.proxy_from_env(os.env)` or `httpproxy.Config{...}.proxy_func()`. NO_PROXY takes names, `.name`, `*.name`, IP addresses, CIDR blocks and ports; localhost and loopback addresses never use a proxy. The environment is read only when the program passes its Env. The Client's `with_proxy_for` that takes it follows.
- Fix (Go backend): an interface value converted from another interface, or one holding a value with `var self` methods, equals any interface value holding an equal concrete value, as on the native backends; before, it equaled only values converted the same way (decision 0613).
- Interfaces (decision 0613 step 5): a `var self` method can be called through an interface value (`var l: Loader = Box{}; l.load(3)`), updating the value in its place; a copy of the interface value is unaffected (`let b = l` before the call keeps the old value). On every backend; on the native ones the value is written in place while no other copy holds it (a million `load` calls through one value take 2 ms), and copied once when one does. An interface value converted to another interface is written in place the same way.
- Performance (native, LLVM, wasm; decision 0613 step 5 option B): an interface value holds its methods as code addresses and the concrete value in one heap object, where it held a closure per method. Building interface values is about 18% faster (bench/perf/iface build, linux/arm64), holding a million values of an 8 method interface takes a third less memory (209.9 to 139.7 MB), and calls through an interface cost the same. `XO_ITAB=0` builds the old form, for bisecting.

- Security (std/json, Go backend): `json.parse_value` and decoding into `json.Value` are linear in nested duplicate keys; each level of `{"a":0,"a":{...}}` doubled the work, so 600 bytes could hang a program.
- Security (std/json, native and LLVM backends): object keys are hashed with the seeded Str hash Map uses, so a peer can no longer send keys that all collide (16,384 such keys took 857 ms to parse, now as long as any others).
- Security (std/json, native and LLVM backends): `parse_value` is linear in nested duplicate keys (2000 levels over a 200,000 element array took 1.5 s, now 4 ms).
- Security (std/json, every backend): the stream Decoder (`json.decoder()`) is linear in a value sent in small pieces; it rescanned the whole unfinished value on every write (480 KB in 64 byte writes took 1.6 s, now 3 ms).
- Security (std/json, native, LLVM and wasm backends): a decode error deep in a document no longer costs the square of its path: the path was rebuilt at every level as the error returned (2,500 levels of 1 KB keys: 432 ms, now 15 ms, against 1 ms to decode the document). Error paths are unchanged.
- Security (std/json, Go backend): decoding a deep document no longer costs the square of its path: every member's path was built as text on the way down, decoded or not (2,500 levels of 1 KB keys: 637 ms, now 20 ms). The path is turned into text only for an error, unchanged.
- Fix (native crash reports, Linux and macOS): when two threads fault at the same moment, the report keeps its frames and traceback. The handlers were installed with SA_RESETHAND, so the second fault ended the process while the first was still being reported.
- perf (build memory, decision 0448): an SSA value is 7 words, was 9: a Jump's or Branch's edges live in its payload, and every payload is one word (names and constant bytes index the function's tables, a variant field packs its tag and field). aiplatform/apiv1's cold test build on linux/arm64 peaks at about 4.50 GB, was 4.79 (max RSS 0.946 for the first step, 0.972 for the second), with wall 0.967 and CPU 0.952 for the second step; xo's self build 0.971 for the first.
## v0.50.1 (2026-11-12)

The first public 0.50 release (0.50.0 was an internal seed). The release notes
(the GitHub release) group these entries.

- Security (std/tls, native backends): a TLS peer certificate with an RSA key over 8192 bits is refused, with Go's text (`tls: server sent certificate containing RSA key larger than 8192 bits`), before any signature is verified (CVE-2023-29409, GO-2023-1987: huge keys made the peer spend CPU time). The Go backend already refused them.

- Security (std/json, native and LLVM backends): `json.decode_go` no longer faults when a type error sits under a non-ASCII object key (`{"é": "x"}` decoded into `Map[Str, Int]`); it returns Go's error, `json: cannot unmarshal string into Go value of type int`. One such request could stop a server that decodes peer JSON with `decode_go`. Found by the decision 0616 review of std/json.

- xo build (native arm64): a call returning a large struct (a result wider than the return registers) could have its result overwritten by a value's cleanup call before the caller read it, a segmentation fault (since 0.49.0; 0.48.2 and earlier are not affected). Found through a native build of the Azure SDK's pagers (75dc4bd3b, golden sret_lazy_release_whole).

- xo build (native backends, decision 0612): the partial borrow of a large struct parameter (the 0612 entry below) is off in this release (`PART_BORROW_ON = false`): with it, a native build of the Azure SDK's armnetwork poller-of-pager tests faulted (SIGSEGV) on arm64. It returns once that is fixed.

- Fix (native backends and LLVM): a task canceled while it waited for another task to build a constant (a sibling failed while the constant's first read was in progress) now unwinds; it went on with an empty list and read past it, and the program crashed with SIGSEGV about 1 run in 30 under load (present since at least 0.48.2). Golden const_wait_canceled.

- Interfaces (decision 0613 step 5, Go backend): a `var self` method can be called through an interface value (`var l: Loader = Box{}; l.load(3)`), updating the value in its place; a copy of the interface value is unaffected (`let b = l` before the call keeps the old value). The native backends still report XO1201 for it until stage 4.

- std/crypto (decision 0618): RSA encryption. `crypto.encrypt_oaep` and `crypto.decrypt_oaep` (RSA-OAEP, Go's `EncryptOAEP` and `DecryptOAEP`) are the recommended scheme; `encrypt_pkcs1v15` and `decrypt_pkcs1v15` are legacy, for interoperating with systems that require them. Decryption checks padding in constant time and reports every failure as the one `crypto/rsa: decryption error`.

- **Breaking** (std/asn1, decision 0614): a UTCTime or GeneralizedTime outside 1678 to 2261 parses as the new `Value.WideTime(c: time.Civil, generalized: Bool)` (its wall clock and offset), where it was `asn1: time out of range`; `der` writes it back in UTC. Migration: add a `Value.WideTime(c, g)` arm to exhaustive matches on `asn1.Value`.
- **Breaking** (interfaces, decision 0613): a type's `var` method no longer implements an interface method that takes a plain `self` (new error XO0439). The checker used to accept it, but a call through the interface would have lost the update, and every native build reported XO1201. Migration: if callers through the interface may change the value, declare the interface method `fn name(var self, ...)` and give generic callers a `var` receiver (`fn fill[T: Loader](var t: T)`); if the method only reads, make it a plain method `fn (x: T) name(...)`.
- Playground REPL (xolang.dev/play/): the compiler's memory peaks at 37 MB over the 30-entry session, was 48: the SSA builder takes the entry's checker over (`ssa.build_program_handed`) instead of copying its object list, an entry needing the other concurrency setting is checked again and built with it, and loading std's record makes the decoded object list the checker's instead of copying it (decision 0583).
- Checker: a type alias reached again through a struct or enum (`type Schema = List[Field]` with `struct Field { schema: Schema }`, named first from a struct sorting before `Field`) is no longer a false XO0407 "type alias refers to itself"; an alias naming itself with no struct between still is.
- Interfaces (decision 0613 step 4): an interface method may take `var self`, and a generic bound's call of one (`fn fill[T: Loader](var t: T) { t.load(5) }`) updates its receiver on every backend (native, LLVM, Go). Through an interface value it is still XO1201 (step 5).
- playground and the REPL page (memory, decision 0583): std's declaration record is renumbered in place when it loads, instead of into copies of its object and type lists, so the REPL's compiler peaks at 48 MB over the 30-entry session on /play/ (49 before; 33 MB after the first entry, 35 before).
- Closures (native backends): a closure with no written result whose body ends in an `if` or a `match` (`fn(d: Int) { if d > 0 { d } else { 0 } }`) builds; it was XO1201 "converting `Result[Int, _]` to `Int`" on check and build (the Go backend ran it).
- Diagnostics: an XO1201 found while lowering a closure body names the place (the returned expression, else the closure literal or the function); it carried file "" line 0. `xo dev errorcheck` now fails any diagnostic without a position.
- std/yaml and std/mail (decision 0614): a `time.Civil` yaml field reads and writes any year (`0001-01-01T00:00:00Z`, `9999-12-31`; the year in four digits, as yaml.v3), and `mail.parse_date_civil` reads RFC 5322 dates of any year.
- Fixed (`--backend=llvm`, linux/amd64 and freebsd/amd64): a fault (an overflow, a failed contract, an unhandled error) in a program crashed with SIGSEGV at its fiber stack's top instead of reporting the fault and exiting 70: the fault's unwind read past the fiber's outermost frame, whose return address is now undefined in the unwind tables, as on linux/arm64. And `xo dump` (and SIGQUIT) of an LLVM build named the runtime's frame (`poll.xo:1187`) as a blocked task's site instead of the program's line.
- xo build (native backends, decision 0612): a struct or tuple parameter of at least 8 heap fields of which a function keeps some fields but not all (a by-value method returning one field of its receiver) stays borrowed, so its callers no longer count up and drop every other heap field per call; aiplatform's test build CPU 0.856, wall 0.937 (linux/arm64, --ab, n=9).
- std/time (decision 0614): `time.parse_civil` and `Layout.parse_civil` read times of any year a layout reads (0001 to 9999: Go's zero Time, `9999-12-31`, BigQuery TIMESTAMP) into a `Civil`; `Civil.format`, `Layout.format_civil`, `Civil.unix` and `Civil.to_time` write and compare them. `Time` keeps its 1677 to 2262 range.

## v0.49.1 (2026-11-12)

The first public 0.49 release (0.49.0 was an internal seed). The release notes
(the GitHub release) group these entries.

- Fixed (checker, `derive Json(via: P, to: f, from: g)`): a type whose fields do not implement Json can derive it through its proxy, where every field was required to (XO0404) though the proxy alone is encoded; only P and the `to`/`from` signatures (XO0433) are checked. Found by a BigQuery Null type (`NullInt { raw, valid }` as `Int?`). Golden json_via, core 2.3.
- scripts/gate.sh: `repo` is a step name (the internal/repotest run every gate starts with; named, it runs even with XO_GATE_REPO=0). Naming it failed the gate with "unknown step repo" after every step passed.
- xo build and xo test (build time, arm64 and amd64 native backends): constant hoisting counts definitions in a list indexed by register, and the register allocator finds an outgoing argument word's index directly and fills its map of the other stack words only when a value needs one: the aiplatform test build's CPU 0.976 of before (linux/arm64; wall within noise). Output unchanged.
- xo repl: `:help` (also `:h` and `:?`) prints the commands and the editing keys, `:t EXPR` is `:type EXPR`, and an unknown command points at `:help`, as in the browser REPL; on a terminal, alt-Enter starts a new line in an entry that is already complete (the browser REPL's Shift+Enter, which a terminal does not send apart from Enter). cmd/xo TestReplHelp, TestReplLineEditing.
- playground and wasm (code size): a box's payload, a closure's captures, a struct's fields built from locals, a value retained or released through a block, and a wide result returned into the caller's block also move through the per-shape helpers: the playground's compiler is 16.9 MB, 2.24 MB brotli (19.9 MB, 2.50 MB before; 0.35.0's 2.40 MB brotli), and wasm programs shrink too (crypto_prims 1,634,547 to 1,604,426 bytes). Compiling crypto_prims with it under Node takes 1.016 of the wall time and 0.925 of the peak memory (linux/arm64, `xo bench --ab`); output unchanged.
- Fixed (`xo lsp`, editors): the language server checks by the native backends' rules, as `xo check` and `xo build` do (decision 0248), so a `use c` program that `xo check` accepts no longer shows XO1201 ("`use c` is impossible on the Go backend") on every `use c` line in VS Code and other LSP editors; it checked by the Go backend's rules, and shared `xo check`'s module check cache entries while doing so. cmd/xo TestLSPUseCNative.
- xo build and xo test (build time, arm64 and amd64 native backends): the sret slot planner's liveness walk reads each value's root call from a list indexed by value, not two hash map lookups per argument: the aiplatform test build's CPU 0.990 of before, wall 0.989 (linux/arm64). Output unchanged.
- Fixed (`xo mod sumdb serve --copy-to`): a bucket that held a record's PUT without an answer froze every lookup until xo's 120 s client timeout (0 bytes, past Cloudflare's 100 s and the client's 60 s; sum.xolang.org, 2026-11-11), since the copy ran under the log's state lock that each lookup reads. A record is now copied, appended and added under its own lock, and the state lock is taken only to add it, so a lookup answers 503 with Retry-After within `--lookup-wait` while the copy goes on. cmd/xo TestChecksumLogCopyStall (a fake bucket that stalls) fails before and passes after.
- **Breaking** (prelude, decision 0611): `ProcErr` gains `Timeout` (`i/o timeout`), returned by the new `Child.set_read_deadline(clock, t)` (Go's `SetReadDeadline` on a child's output and error pipes: `read`, `read_err` and `read_line` fail past the deadline, a timed out `read_line` keeps its partial line, `None` removes it). Migration: add a `ProcErr.Timeout` arm to an exhaustive `match` on `ProcErr` (or a `_` arm). spec/std.md 3.8, golden proc_read_deadline; core 7.5 now notes that a blocking `use c` call is not a cancellation point and shows polling `task.stop_requested()` per chunk.
- `use c` (docs, diagnostics): `use c` needs no `--no-gc`: native is the default backend (decision 0248), and `xo check`, `build`, `run`, and `test` of a `use c` program work with no flag. Only `--backend=go` reports XO1201, whose note now says to drop `--backend=go` instead of to add `--no-gc`. spec/core.md 4.5, 10.1, and the XO1201 row said `--no-gc` was required; they now match. `--no-gc` is still accepted and changes nothing on the native default.
- xo build and xo test (build time, arm64 and amd64 native backends): the register allocator's overlap test answers at once when a value's live ranges lie wholly before or after a register's or slot's, and resumes each search where the last ended: the aiplatform/v1 test build's CPU 0.990 of before (linux/arm64; wall within noise). Output unchanged.
- xo build and xo test (build time, arm64 and amd64 native backends): loop invariant hoisting and the debug variable planner count each register's definitions in a list indexed by register, not a hash map: the aiplatform/v1 test build's CPU 0.982 of before, wall 0.987 (linux/arm64). Output unchanged.
- Fixed (`use c`): a C function whose parameters are named like the locals of xo's C adapter (`n`, `r`, `c`, `v`), or like the function itself, failed to compile ("redefinition of 'n'" for a Bytes result) after `xo check` passed; the adapters' own names are prefixed now, and a failed adapter compile names the header declaration it came from.
- **Breaking** (std/protowkt, decision 0549): `Timestamp.nanos`, `Duration.nanos` and `Int32Value.value` are `Int32` and `UInt32Value.value` is `UInt32` (were `Int`), the types protobuf-go gives them, now that the well known types derive Proto (`protobuf.marshal` and `protobuf.unmarshal` take Timestamp, Duration, Empty, FieldMask, Any and the nine wrappers); a varint wider than 32 bits keeps its low 32 bits, as in Go. Migration: `Int32(n)` or `UInt32(n)` where an `Int` is stored, `Int(t.nanos)` where one is read. Also fixed: `Empty` keeps unknown fields and writes them back, as protobuf-go does. spec/std.md 73, std/changes/protowkt.md.
- playground and wasm (code size): a value of 16 or more leaves moves between memory and locals through a helper per leaf shape, in chunks of up to 64 leaves, where every leaf was a load or store of its own: the playground's compiler is 19.9 MB, 2.50 MB brotli (21.9 MB, 2.67 MB before), and wasm programs shrink too (internal/llvm golden crypto_prims 1,712,098 to 1,634,547 bytes). Its compile time under Node is unchanged (crypto_prims, 3 runs each); output unchanged.
- Fixed (native backends): a program package named like a std module the program does not import (a package `sse` beside std/sse) shared that module's symbol names, and a separately compiled build could fail to link with a duplicate symbol; such a package's functions are named by its path.
- xo build and xo test (build time, arm64 and amd64 native backends): the pass that moves loads and stores of adjacent words together keys its accesses by a number, not a formatted string: the aiplatform/v1 test build's CPU 0.955 of before, wall 0.964 (linux/arm64). Output unchanged.
- Tests: TestStdAPICovered is resolution-based (decision request from the Xo Lead, owner approved): every public std declaration needs a call that resolves to it in a corpus, golden or example program, read from `xo dev edges --impls --own` of each program and `--std` once per bindings value (scripts/gate.sh step `stdcov`, `XO_STDCOV_SWEEP=1`). The name scan's 95 allowed names are 30 now, each with a reason; the new corpus cases found two std differences from Go (std/png `Image.at` of NRGBA64, std/textproto `trim`).
- std/png (fix): `Image.at` of an NRGBA64 image is Go's NRGBAModel conversion, one lower in a channel where Go's premultiplied round trip loses it (std/changes/png.md).
- std/textproto (fix): `trim` strips carriage return and line feed too, as Go's TrimString (std/changes/textproto.md).
- xo dev edges: `--own` writes a program's own call sites with no std bodies (and a `# bindings` line first), `--std` std's graph alone; the std graph holds the bodies of merged modules (std/M.xo with no native twin), which it left out. The agent and edges checker reads XO_CBIND_DIR and XO_GOBIND_DIR as `xo check` does.
- xo repl and the playground's REPL (fix): an entry that changes a `var` binding through a method call (`var xs = [3, 1, 2]`, then `xs.push(5)`) is kept, where `xs` still printed `[3, 1, 2]`: `xo query type` found `let` names but not a `var NAME = ...` statement's, so a `var` binding had no type, was never pinned, and its entry ran again before each later one, where an expression entry is not kept. `xo query type` now answers for a `var`'s name (its declared type). cmd/xo TestReplVarMethodCall.
- playground (fix, REPL): `:type EXPR` answers with the expression's type, and a value or binding prints with its type, where every `:type` said "sess/main.xo is not part of the checked modules" and no type was shown: the REPL's query session named the session's files from the session directory, not the working directory the check names them from (since 0583 step 3, 6e4b0cbfe). internal/selfhost TestPlayReplType.
- xo build and xo test (build time, arm64 and amd64 native backends): copy propagation and the constant jump threading pass count each register's definitions in a list indexed by register, not a hash map, and loop invariant hoisting builds its definition tables only for a function with a loop it can hoist from: the aiplatform/v1 test build's CPU 0.985 of before, wall 0.992 (linux/arm64). Output unchanged.
- `xo test --backend=wasm` (decision 0610): runs a module's or a std module's tests as a WASI test module under the runner XO_TEST_EXEC names (`node compiler/wasm/run.mjs`), one test per process, with the same test world as natively: FakeEnv (`os.env` no longer reads the runner's environment), the virtual clock (`now`, `sleep`, `advance`, tickers), and the harness's report lines. What WASI preview 1 cannot run is skipped with its reason in the summary line (`28 skipped (28 wasm: WASI preview 1 has no sockets)`), never counted as a pass.
- Fixed (arm64 and amd64 native backends): a function that passes a value into an inlined callee that faults on it (a constructor's argument check from another module) could fail to build with "internal: ... reads virtual register N before it is written": the block the unwinder enters from that check reused a constant its normal predecessor had made. Golden landing_memo.
- `xo lsp` (and `xo dap`'s framing) read and write through std/jsonrpc: the Content-Length framing is `jsonrpc.HeaderReader` (header names without case, other headers ignored, a 64 MiB body limit), the envelope `jsonrpc.decode` and `encode`; a message that is JSON but not a request gets Invalid Request instead of being guessed at, and answers from the client are ignored.
- `xo mcp` answers through std/jsonrpc: a batch is answered as JSON-RPC 2.0 says (it was rejected), a request without `"jsonrpc": "2.0"` or a method gets Invalid Request, and parse and request errors carry the specification's messages ("Parse error", "Invalid Request"); tools and results are unchanged.
- std/jsonrpc: JSON-RPC 2.0 messages (`encode`, `decode` as the Go MCP SDK), a server's `answer` to one text with batches as the specification says, and the newline and Content-Length framings (decision 0603 stage 1, spec/std.md 80, std/changes/jsonrpc.md).
- std/sse: server-sent events, the WHATWG text/event-stream format: an I/O free parser (`feed`), a reader over any read function, `encode`, `comment`, `send` and `headers` (decision 0603 stage 1, spec/std.md 79, std/changes/sse.md).
- xo build and xo test (build time, arm64 native backend): the f64 SLP pass skips functions and block chains with fewer than two Float loads, where it built its use maps first; output unchanged. aiplatform/v1 (xo-lang/gcp) builds its tests in 0.944 of the CPU (linux/arm64, `xo bench --ab`).
- xo build and xo test (fix, cache): a link's binary cache key and std's half key hold the environment the linker reads (XO_BRANCH_REACH, XO_DATA_SHIFT, XO_STD_HALF), so a link without XO_BRANCH_REACH no longer gets a link made with it from the bin cache. TestGoldenRunIslands' islanded link was served to TestDebugInfoSameCode's build with debug information, the "functions differ" failure of tiers 908 to 912 (calls through branch island veneers); internal/arm64 TestBinCacheLinkEnv.
- xo build and xo test (build time, arm64 and amd64 native backends): the register allocator merges and sorts its interval lists in one pass; output unchanged. aiplatform/v1 (xo-lang/gcp) builds its tests in about 0.97 of the CPU (linux/arm64, `xo bench --ab`).
- playground and wasm (code size): the playground's compiler (compiler/wasm built for wasm) is 26.2 MB, 3.15 MB brotli, where main's was 58.0 MB, 4.45 MB (0.35.0's: 22.5 MB, 2.40 MB), and wasm programs with `var` methods on large structs shrink too (internal/llvm goldens: crypto_prims 15.9%, wide_var_suspend 9.1%, big_struct 4.3%). Since 0.36.0 a fault exit's large struct result was a call of a shared zero value, which the wasm backend could not keep in a `var` parameter's in-place memory, so every large `var` method copied its receiver in at entry and out at each return; wasm builds now build the zero in place. Native builds are unchanged (gotchas/wasm-fault-zero-call-home-fallback.md).
- playground and wasm (code size): a loop that updates a large `var` value's fields (`b.m.funcs[i].add(..)` in a loop over b) no longer copies the fields it reads into a snapshot at each update; the next iteration reads the value afresh, and the wasm home now keeps it in place. The playground's compiler is 22.6 MB, 2.75 MB brotli (26.2 MB, 3.15 MB before; 0.35.0's 2.40 MB brotli); ssa.Builder.fe_replay 414 to 150 KB, net_err_func 342 KB to below the top 20. Programs built by it are unchanged in output (byref_home_loop 216,827 to 216,199 bytes).
- playground and wasm (code size): a large struct value a function builds by a call or a struct literal and then passes to `var` methods or returns (`var b = new_builder(..); b.build(); b`) lives in one block, where each `var` call copied it into a block and back: a function returning it builds it in its caller's result block. The playground's compiler is 21.8 MB, 2.67 MB brotli (22.6 MB, 2.76 MB before); crypto_prims 9.7% and big_struct 3.8% smaller; output unchanged.
- xo build, run and test (fix, native backends): a closure's front end cache entry replays in a program where the types it uses were not made yet (a std closure such as tls's, recorded in one program and reused in another), where the build printed "the front end cache entry ... did not replay" and was made a second time without the cache; the warning, when it still appears, names the check that missed
- xo build and xo test (build time, arm64 and amd64 native backends): the code generator counts each register's reads in a list indexed by register, not a map; output unchanged. aiplatform/v1 (xo-lang/gcp) builds its tests in 0.967 of the wall time and 0.954 of the CPU (linux/arm64, `xo bench --ab`).
- xo test (fix, native backends): a FakeNet pattern and a request's path split as the Router splits them, as on the Go backend (std/changes/testing.md): a `{rest...}` takes `""` on `/` and after a trailing slash, a pattern ending in `/` is a subtree, `{$}` the exact slash path, and `/users/{id}` no longer answers `/users/7/`. Since aaef8a248 (v0.46.0) `os.net.handle("GET https://h.test/{rest...}", ...)` answered `https://h.test/` with "no fake handler" natively (Xo Azure: aztables' service get_properties on the account root). cmd/xo TestFakeNetRestRoot runs it on every backend.
- xo build, run and test (fix, native backends): a separately compiled program (the default since v0.34.0, std from its store) numbers its constants past std's, where both numbered from 0 and shared one table: a program with a few List, Map, Set or Bytes constants, or ones computed by a call, that also ran std code reading std's own constants (mime.detect_content_type) faulted with SIGTRAP or SIGSEGV or read a wrong value. A program can have up to 2048 such constants when separately compiled. `XO_SEPCOMP=0` was the workaround.
- arm64 native code: `==` and `!=` of an enum whose variants carry nothing is one compare, not a call of the enum's equality helper. xo builds aiplatform/v1's (xo-lang/gcp) tests in 0.980 of the wall time and itself in 0.976 (linux/arm64, `xo bench --ab`).
- xo test --std-module (fix, native backends): a module that another module's declaration file imports (std/http.xo's `use std/multipart`) is tested with that importer built from source too: `xo test --std-module=multipart` failed with XO0601 "module `multipart` has no type `Form`" at std/http.xo once std's test variants were cached, and so would a new std module imported from a declaration file (textproto).
- xo test (memory and build time): the first edit build of a std module's tests (`xo test --std-module=M` after its unedited run) no longer parses std's runtime files ahead of its check: the parse prefetch read the list the unedited build wrote, about 190 files in full that an edit build, which takes std's declarations from their record, never reads. linux/arm64, 0.48.0's numbers for that first edit: json 218 MB peak (later edits 115 to 119 MB, go test 152 to 158 MB), base64 199 MB (later 97 to 100, go test 106); on the Mac with the fix, json's first edit 201 to 130 MB and 226 to 196 ms, its check 83 to 54 ms. `--phase-times` prints `cache prefetch N files`.
- xo build and xo test (build time, arm64 and amd64 native backends): each function's label prefix is built once, not for every block and cause label; output unchanged. aiplatform/v1 (xo-lang/gcp) builds its tests in 0.945 of the wall time and 0.887 of the CPU, and xo builds itself in 0.961 and 0.921 (linux/arm64, `xo bench --ab`).
- wasm (stack): a result of more than 64 leaves comes back through a block the caller passes (it was up to 1,000 as values), and a wide value read from memory is loaded a leaf at a time into its locals, where both held the whole value on the operand stack and V8 sized every caller's frame by it: the playground's compiler overflowed a browser worker's stack on every build once `Checker` grew to about 1,143 leaves; a build now runs in a 200 KB stack (0.35.0's compiler needed 350 KB).

- xo mod sumdb serve (decision 0568): a lookup of a new version fetches, records and adds it in a background task that outlives the request (one per version), and answers 503 with `Retry-After: 5` once `--lookup-wait` (default 50s, under xo's 60 s client timeout and Cloudflare's 100 s cut) passes, so a large repository is no longer fetched again on each try; a lookup only waiting on a fetch is not counted in `--rate`, and a failed fetch's answer is given for 60 s before a lookup tries git again. Record times are taken when the record is added, so `/index` stays in order. scripts/modservices/warm.sh asks again on a 503 for up to 10 minutes. cmd/xo TestChecksumLogLookupWait.
- scripts/modservices/warm.sh (decision 0568): looks up every tagged version of the repositories given at the checksum log (`--log`, default https://sum.xolang.org), so the log records them, the index lists them and the proxy bucket is filled with no client asking; a 429 waits for the next minute, a 5xx or 524 is tried again up to 3 times, and a version that still fails makes it exit 1. cmd/xo TestChecksumLogWarm.
- xo mod sumdb serve (decision 0568): `GET /healthz` also reports `LastRecord` (when the log last added a record, Unix seconds, 0 for never since the start) and `LastError` (`{"At","Op","Error"}` of the last failed `--copy-to` record copy (`record`), `--fill-to` upload (`fill`) or `@v/list` write (`list`), or null), so a bucket that refuses or hangs shows without the journal. cmd/xo TestChecksumLogFillRetry.
- xo build and xo test (memory, arm64 and amd64 native backends): each inlined function's value table is copied to its size once its inlining is done, so the build's peak at the inliner is lower: aiplatform/v1 (xo-lang/gcp) builds its tests in 0.812 of the peak memory (6.93 to 5.63 GB) on linux/arm64, the self build in 0.978; output unchanged.
- wasm (memory): a copy of a shared list of 1 MiB or more has an eighth more room, so the push that made the copy does not copy it again, and the playground's compiler drops std's declaration record file once it is decoded: the playground's 30-entry REPL session peaks at 49 MB with the record (53 before; decision 0583 (f)).
- xo doc std: each module's summary is the whole first sentence of what its header says it is for, without the `std/NAME (...)` opening, the declaration file's notes ("Declaration file", "Pure.", "Notes for this file:") and decision or spec references, and no longer cut at 100 characters ("..."); a leading Go path reads as "(port of golang.org/x/...)". std/http, sql, testing, json, crypto, log and task headers now open with that sentence (pkg.xolang.org and xolang.dev list these summaries).
- wasm (memory): an allocation of 256 KiB or more comes from free big blocks that split and join (the size classes left 14 MB of them unused in the playground's compiler), and memory grows to what the heap needs plus 1 MiB instead of by a quarter; the playground's 30-entry REPL session peaks at 53 MB with std's record (55 before) and 105 MB without it (108) (decision 0583 (e)).
- wasm (memory): values in memory pack their leaves (4 bytes an i32 leaf: Bool, a List or Box address, each half of a Str; 8 an Int or Float) where every leaf took 8 bytes, and a list of 1 MiB or more holds what its block holds; the playground's 30-entry REPL session peaks at 55 MB with std's record (87 before) and 108 MB without it (136) (decision 0583 (e)).
- wasm (memory): `fs_read` sizes its buffer from the file's size (a 1.2 MB file took a 3 MB block), a list of 1 MiB or more grows by a quarter instead of doubling, and a large allocation reuses a free block up to two size classes larger before memory grows; the playground's 30-entry REPL session without std's record peaks at 136 MB (169 before), with the record at 87 MB as before (decision 0583 (d)).
- xo build and xo test (arm64 and amd64 native backends): a function whose result does not fit the registers writes it through an address its caller passes (decision 0564 step 3, relanded), and results past 4,096 words stay in their frame slot. The compiler's own text is 0.59% smaller; aiplatform/v1 (xo-lang/gcp) builds its tests in 0.745 of the wall and 0.644 of the CPU on linux/arm64, and the self build takes 0.4 to 0.7% longer.

## v0.48.2 (2026-11-11)

A fix release of 0.48.1 with one fix: on windows/amd64, a separately
compiled program that uses concurrency was linked against std's
single-threaded store. It carries nothing else.

- xo build, run and test (fix, windows/amd64): std's prebuilt store is
  built twice, with and without concurrency support, and the Mach-O and
  ELF links take the concurrent one for a program that uses concurrency;
  the PE link read only the single-threaded one's setting, so once both
  stores were cached, a concurrent program got it: on 0.46.0 an HTTP and
  an HTTPS server faulted and two std/sql programs failed to link. The PE
  link now picks the store as the others do. On an earlier version,
  `XO_SEPCOMP=0` (or `XO_SEPCOMP_DEFAULT=0`) on windows/amd64 avoids it.

## v0.48.1 (2026-11-11)

A fix release of 0.48.0 with one fix: a separately compiled program read
the wrong constants. It carries nothing else.

- xo build, run and test (fix, native backends): a separately compiled
  program (the default for a native build or run since v0.34.0, std from
  its prebuilt store) numbered its constants of collection types (List,
  Map, Set, Bytes, and constants computed by a call) from 0, as std's
  store numbers its own, and both shared one table, so a program constant
  and a std constant with the same number shared a slot. A program with a
  few such constants that also ran std code reading std's own (for example
  `mime.detect_content_type`) faulted with SIGTRAP or SIGSEGV, or read a
  wrong value with no fault. 0.48.0 faulted with five constants; 0.44.0
  and 0.46.0 needed more. The program's side now numbers from 2048, and
  building std's store fails if std ever has 2048 such constants. On an
  earlier version, `XO_SEPCOMP=0` (or `--release`, or the LLVM backend)
  avoids it (gotchas/sepcomp-const-ids-shared-with-std.md).

## v0.48.0 (2026-11-11)

- std/multipart: `multipart.reader(src, boundary)` reads a body's parts as it arrives (Go's multipart.Reader: `next_part`, `read`, `PartHead.header_values`); effect generic, so the source may read a connection. `http.BodyReader.multipart` is built on it (decision 0597).
- playground and wasm (memory): a large block takes a three-quarter size class when it fits (at most a third unused, not half), and a growing list uses all of its new block; the playground compiler can load std from its declaration record (`XO_PLAY_RECORD`, written by `XO_PLAY_RECORD_OUT`), parsing a std body only where it is lowered. The 30-entry REPL session in headless Chrome peaks at 87 MB of compiler memory (212 before), 169 MB without the record (decision 0583).
- xo build and xo test (build time, arm64 and amd64 native backends): two code generation passes that were quadratic in a block of many word loads (cluster_mem's search for the neighbouring word, reuse_loads' key lists) are linear; output unchanged. aiplatform/v1 (xo-lang/gcp) builds its tests in 0.746 of the time (66.9 to 49.9 s) with 0.949 of the CPU on linux/arm64; the self build is unchanged.
- playground and wasm (memory): an empty list (`[]`) no longer takes room for 4 elements before its first push, as on native. The playground compiler's first REPL entry (an adler32 program) peaked at 169 MB of wasm memory, from 212 MB; after its check, 136 MB (decision 0583).
- xo build and xo test (fix): a program using std/base64 with std's cached declaration record (any build that also uses a module in the record, such as crc32) failed with XO1201 `base64.encode`: the record did not keep that base64 is merged with its implementation (decision 0588; the record is now v11). `xo test --std-module=base64` after an edit to std/base64.xo reuses std's test variant, building base64 and its importers from source, as it did for the old std/native/base64.xo
- `os.secrets.dpapi()`: Windows' Data Protection API (`Dpapi.protect/unprotect` with optional entropy, `DpapiErr`), a reversible fake in tests on every OS, and `Env.local_app_data()` from SHGetKnownFolderPath (decision 0584 stage E); a call through an interface that omits an argument now uses the interface method's default on the native backends (was XO1201)
- `os.secrets.keychain()`: the macOS login keychain's generic passwords (`Keychain.get_generic/set_generic/delete_generic`, `KeychainErr`), and an in-memory keychain in tests on every OS (decision 0584 stage D)
- `xo test --std-module` edits use about half the memory: std's test variant now holds facts for
  every std function (its build rooted none, so each test build lowered std bodies and built its
  front end twice), and a test build loads std's declarations from their record and joins std's
  trees lazily, as `xo build` does. A json edit on the Mac: 0.15 s and 109 MB peak, from about
  0.2 s and 200 MB (decision 0596).
- Tests get an in-memory keyring: `os.secrets.keyring()` in a test is `Some` on every OS and empty per test (decision 0584 stage C)
- xo build (perf): a small program's warm build reuses its generated code: a separately compiled program of fewer than 256 functions (one part) skipped the function and part cache and generated all its code on every build. coll's warm rebuild on linux/arm64: 110 to 53 ms (--ab wall 0.479, cpu 0.475, max RSS 0.98); the binary is byte identical (bench/results/perf-gaps-2026-11-10.md)
- playground and wasm (perf, memory): the playground compiler parses runtime bodies only when it checks them and skips test files, as `xo build` does, and a wasm program's memory grows by a quarter instead of doubling. The playground REPL's 30-entry session holds 265 MB of wasm memory, was 608 MB, with its first entry about 1 s (headless Chrome and Node; decision 0583, bench/results/browser-repl-2026-11-09.md)
- `os.secrets`: the user's secret stores, first the Linux kernel keyring (`Secrets.keyring()`, `Keyring.add/search/read/unlink/user_persistent`, `KeyErr`); an `Os` literal without `secrets` has none (decision 0584 stage B)
- `Rune.max`, `Rune.max_ascii`, `r.simple_fold()`, `n.bit_len()`, `n.add_carry(m, c)`, `n.sub_borrow(m, b)`, `t.unix_micros()`, `t.unix_nanos()`, `t.nanosecond()`, `Time.from_unix_micros`, `Time.from_unix_nanos` (decision 0595)
- `List.clone()`, `List.concat(lists)`, `binary_search(x)`, `max()` and `min()` (decision 0592): Go's slices.Clone, Concat, BinarySearch, Max and Min
- `copy_stream(dst, src)`, `File.copy_to(dst)` and `File.copy_from(src)` with `CopyErr[R, W]` (decision 0593): Go's io.Copy between connections and files
- A windows `xo build --lib=shared -o NAME.dll` also writes the import library NAME.lib (decision 0574), which MSVC's link.exe and lld-link link a C program with
- `Replacer.new(pairs)` and `r.replace(s)` (decision 0594): Go's strings.Replacer, one pass over several old/new pairs
- `xo build --lib=shared` builds a windows DLL (decision 0574) for windows/amd64 and windows/arm64 with Xo's PE linker: the runtime's and the `as c` exports by name, the runtime started on the first call (DllMain starts nothing), each thread's runtime state released when the thread exits, and Win64's by-reference XoBytes and XoStr; the header for `-o geo.dll` is geo.h; `--lib` now exports the `as c` functions even with no `-o`
- `Map.extend(other)` and `Map.clone()` (decision 0592): Go's maps.Copy and maps.Clone
- Float type constants (decision 0592): `Float.inf`, `Float.nan`, `Float.pi`, `Float.e`, `Float.max`, `Float.min` and `Float.smallest_nonzero`, as `Int.max` (Go's math.Inf, NaN, Pi, E, MaxFloat64, SmallestNonzeroFloat64)

- Fixed (windows/arm64, experimental, decision 0569): a program built against std's separately compiled store crashed before main: Xo's ARM64 COFF assembler resolved a branch between two atoms of an atoms mode object in place, and the store's split laid the atoms out anew, so the branch landed in other code or data; such a branch is now a relocation, as on the ELF and Mach-O writers.
- Fixed: `xo doc std` summaries of the std modules merged with their implementation (decision 0588) and of headers that open `std/NAME:` or name a decision in their parentheses (std/amqptest, std/timego, std/base32, std/uuid read their description again, not an origin or license line); `UuidErr.msg` is `pub` again (decision 0440)
- **Breaking** (std/amqptest, decision 0591): `Broker.event_hub`, `put`, `ready`, `locked` and `scheduled` declare `uses clock`, since they read the broker's clock; a caller (a closure passed as a pure `fn`, say) needs the `clock` effect
- FreeBSD (decision 0573): std/sqlite builds and runs for freebsd/arm64 and freebsd/amd64 (a database file in WAL or rollback journal mode); Xo's runtime and the C the build adds give sqlite the C library calls it makes (mutexes, fstat, fsync, lseek, ...). SQLite's `localtime` is UTC there.
- Fixed (Windows): drive paths in `xo doc --dir=C:\x\app` (it read the directory alone), `xo query --dir=C:\x` (callers missed the workspace packages importing the package), and xo serve (a lookup with a drive path was never forwarded, and `C:\x` and `C:/x` were two cache entries)
- xo lsp: go to definition and peek on a std name open its implementation in std's native sources (`Str.split_where` is `str_split_where` in std/native/prelude.xo, `http.Request` the struct in std/native/http.xo), not the declaration file's bodyless signature; a name with no implementation (an intrinsic) keeps its declaration. New: textDocument/typeDefinition (the type of a type name, a const, a local or a fn's result), to the implementation the same way
- Fixed: `xo dev new-golden --dir=DIR` with an absolute DIR wrote under the checkout (`<checkout>/Users/...`); an absolute directory is now used as given.
- FreeBSD (decision 0573): a `use c` binding's C may call printf's family (printf, fprintf to stdout or stderr, snprintf, sprintf, vsnprintf, puts, putchar, fputs) and `<ctype.h>` (isalpha, toupper, ...): the compiler adds a small freestanding C file for them beside the binding, as an Xo program on FreeBSD links no C library.
- FreeBSD (decision 0573): a `use c` binding's C may also call calloc, realloc, the str functions (strchr, strcmp, strspn, ...), memchr, strtol and atoi, which Xo's runtime now defines; a static link names every missing function at once, and a C call of a function that only the runtime references weakly is no longer linked as a no-op (it fails the link instead).

## v0.46.0 (2026-11-10)

- Added (decision 0574): C libraries. `xo build --lib=shared` or `--lib=static` builds the root package as a C library, with `NAME.h` beside it; a `pub fn f(...) -> T as c "name"` is the C function `name`. Parameters are Int (`int64_t`), Float (`double`), Bytes (`XoBytes`) and Str (`XoStr`, UTF-8 with its length), copied for the call, or any other value but Bool and functions as an `XoHandle` (released with `xo_release`); results are Int, Float, a handle or none. A function that can fail takes `int32_t *err` last and leaves the error's text for `xo_last_error()`. The library starts its runtime when loaded, from any C thread. darwin and linux, arm64 and amd64, native backends, linked with cc; not yet: Windows DLLs, the LLVM backend, Optional and List results other than as handles, Bytes borrowed without a copy. (28492a1d7, 4b46c9460, e42b27996)
- std (perf): the runtime's byte search (a Bytes substring search, `ByteBuffer.read_until`, std/csv, URL unescaping) skips 32 bytes a step in one loop: bench/perf/simdscan index_byte 0.935 of its wall time on linux/arm64
- Fixed (Windows): `xo fix`, `xo check --fix` (so `xo mcp`'s check tool with fix) and `xo mod` no longer loop forever in a directory outside any module: the search for xo.mod above it stops at the drive's root (`C:/`), not only at `/`
- FreeBSD (decision 0573): `use c` builds for freebsd/arm64 and freebsd/amd64 when the binding's C calls no C library: clang compiles it freestanding against FreeBSD's headers (`XO_FREEBSDSYSROOT`, fetched by scripts/freebsd-sysroot.sh) and Xo's ELF linker links it. The C may call the part of the C library Xo's runtime defines (malloc, free, memcpy, strlen and the like); calloc, printf's family and the rest do not link for FreeBSD yet.
- linux/riscv64 (decision 0571): `xo build --targets=linux/riscv64 --backend=llvm` builds 64-bit RISC-V Linux programs (RV64GC, lp64d), cross linked against a riscv64 glibc sysroot (`XO_LINUXSYSROOT`); the LLVM backend only (no native backend; naming the target without `--backend=llvm` is an error), not part of `--targets=all`, and no prebuilt xo for it. Tested under qemu-user: all 523 LLVM goldens that need no network pass, and std's 60 test modules through `xo test` with XO_TEST_EXEC; fault traces with frames and `XO_PROF` work as on linux/arm64.
- linux/riscv64: asynchronous preemption (decision 0571 stage 2): a loop with no call yields to the other tasks on its worker, as on arm64 and amd64 (SIGURG's handler reads riscv64's sigcontext); checked under qemu-user, every preemption through the signal.
- **Breaking** (modules, decision 0590): a module in a subdirectory of its repository with no LICENSE carries the repository root's LICENSE at the tag, as Go's module zips do, so its zip hash changes; an xo.lock line written by an older xo is XO1304 with a note naming the change (delete the line and run `xo mod tidy`)
- xo build (windows/arm64, experimental, decision 0569): std is compiled separately there, as on windows/amd64: `xo dev stdobj` wrote no store (its build linked a stub program and failed on `xo_entry`), the store's objects were read as x86-64, and a program linked through the store lost its weak C symbols' default (`__tsan_destroy_fiber` undefined); a windows/arm64 program now links whole through std's store (no split link for ARM64 yet). TestSepcompLinksWindows builds both arches (winarm VM, 2026-11-10).
- `xo test`: the summary line counts only the written tests; the generated contract checks are a note on the same line, shown with or without `-v` (`FAIL: 0 passed, 1 failed, 0 skipped (contract fuzz: 1 function ok)`, where it read `1 passed, 1 failed`), and a failing test's `--- FAIL` line names its seed only when the seed decides its run (a property or contract test, or a seed other than the default 1). Both the native runner and `--backend=go`.
- FreeBSD (decision 0573): asynchronous preemption on freebsd/arm64 and freebsd/amd64 (SIGURG through thr_kill, pc and sp from the mcontext), so a loop with no call yields to the other tasks on its worker as on Linux.
- xo build (windows/arm64, experimental, decision 0569): std's separately compiled objects link there (Xo's PE linker and the COFF std store read ARM64 atoms mode objects, where `xo dev stdobj` said they are not supported), and the PE linker keeps a function reached only through `/alternatename` (a `--race` build stopped with "__tsan_destroy_fiber was stripped") (winarm VM, 2026-11-09).
- FreeBSD (decision 0573 stages 2 and 3): every LLVM golden that builds passes on freebsd/arm64 and freebsd/amd64 (642 of 642, in FreeBSD 14.5 VMs): fault reports with frames, XO_PROF and std/debug profiles, Proc.pid/usage, Fs.disk_usage, Net.interfaces; system calls that used Linux numbers there take FreeBSD's own or fail with ENOSYS.
- xo doc (fix): `xo doc DIR/...` (`./...` too) documents every module at and below DIR, as its help says and as xo check reads the walk; 0.45.0 looked the pattern up as a declaration name (`no declaration named ./...`)
- Fixed (LLVM, linux/arm64): programs using AES decryption (CBC decrypt, TLS records) failed to link with `ld.lld: error: <inline asm> instruction requires: aes` since 83cc72e9f; the aesimc inline asm now names the crypto extension as the aese asm does (7bc14a109).
- std (net, fix): a host name lookup that asks for IPv4 and IPv6 at once no longer returns IPv4 addresses read from the IPv6 answer's bytes: when a resolver answered both queries back to back, the A reply's addresses were views of the shared receive buffer that the AAAA reply then overwrote, so programs dialed addresses such as 38.6.71.0 (decision 0330's views; commit 90bec2cd1; std/changes/prelude.md 2026-11-10; gotchas/slice-view-of-reused-buffer.md).
- std/prelude.xo: every fn has a doc comment of its own (254 had none), one line in Go's style naming the Go equivalent where there is one, so xo lsp's hover and `xo doc` show them for Str, List, Map, Set, Option, Result, Duration, Time, the builders and the numbers; internal/repotest's TestPreludeFnsDocumented fails on a prelude fn without one. File.read_line's comment, which sat above read_at's, is back on read_line
- xo debug runs and attaches to programs on Intel Macs (darwin/amd64, decision 0253): the registers are x86_THREAD_STATE64's, a single step is RFLAGS.TF, an int3 breakpoint's rip is moved back on the trap, a trap's write unprotects 4 KB pages, and backtraces read x86_64's compact unwind modes (rbp frames, frameless functions, and a stop in a prologue), and attach finds an Intel program's load address in 4 KB steps. It said "xo debug runs programs on macOS arm64, Linux and Windows".
- std (prelude): `Ordering` (`Less`, `Equal`, `Greater`) with `reverse` and `then`, `a.cmp(b)` on every Ord type, the stable comparator sorts `sort_with` and `sort_in_place_with`, and `sort_by_desc` and `sort_in_place_by_desc` (decision 0586) A comparator passed to `sort` (`xs.sort(fn(a, b) { a > b })`) is one XO0403 naming `sort_with`, with a fix that writes `b.cmp(a)`.
- xo init: writes .gitignore only in a git repository (a .git directory or file at or above the module directory), as cargo new does; outside one it writes xo.mod alone
- xo check: `"n = " + n` (Str and another type) notes the interpolation form, `"n = ${n}"`, in either order
- xo check: `xs.sort(fn(a, b) { a > b })` is one error (XO0403) that names `sort_by`, where it was three
- xo check: an operator on a value whose type is unknown reports nothing more when an error inside it already explains it, else XO0405; messages no longer print the unknown type as `_`
- xo check: Go's `if v, ok := m[k]; ok {` is one XO0177 naming `if let Some(v) = m.get(k) {` (read that way), where it was four errors; `strconv.Atoi`, `strconv.ParseFloat`, `strconv.Itoa`, `json.Marshal` and `json.Unmarshal` (and JavaScript's and Python's equivalents) name `Int.parse`, `Float.parse`, interpolation, `json.encode_str` and `json.decode_str`
- xo check --fix: rewriting `.or(x)` (and `.unwrap_or`, `.get_or_else`, `.value_or`, `.or_else`) to `??` parenthesizes it when an operator or method is next to it: `m.get(w).or(0) + 1` became `m.get(w) ?? 0 + 1`, which is `m.get(w) ?? (0 + 1)`, so a word count gave 1 for every word; now `(m.get(w) ?? 0) + 1`. The `append` to `xs + [...]` fix does the same
- xo vet: XO0542 warns of `x ?? lit <op> z`, where the operator applies only to the literal default (`x ?? (lit <op> z)`), with a fix to `(x ?? lit) <op> z`
- xo lsp: hover on a std type, fn, const or method ends with a link to its page of the std reference, as gopls links pkg.go.dev ("[charset.CharsetErr.display](https://xolang.dev/docs/stdlib/charset/#CharsetErr.display) on xolang.dev"); the prelude and the program's own code get none, and initializationOptions `hoverDocLinks: false` turns it off
- xo lsp: a std source opened in the editor (a file of the std the server reads, or of any other std tree, such as a release's lib/xo/std: a directory with prelude.xo and VERSION and no xo.mod above the file before it) is never checked as user code, so it gets no diagnostics and no formatting; before, opening a declaration file reported every bodyless fn ("expected `{` to start the body") and put problems on most of std's files. Hover and go to definition inside the server's own std still resolve
- **Breaking** (std/http): `Router` matches as Go 1.22's ServeMux. A pattern without a trailing slash is an exact path (`GET /healthz` no longer answers `/healthz/` or `/healthz///`), a pattern ending in `/` is a subtree route, `{$}` the exact slash path, `{name}` needs a non-empty segment, paths with `//`, `.` or `..` are answered with a 307 to the cleaned path, `/dir` with only `/dir/` registered is a 307 to `/dir/`, a `GET` route serves `HEAD` (was a 405), and a 405's `Allow` is sorted with `HEAD`. Migration: register the exact path and, for a tree, a `/dir/` or `{p...}` route. spec/std.md 4.1, std/changes/http.md.
- language: `Int.max`, `Int.min`, and every sized integer type's bounds (`Int8.min`, `UInt64.max`, ...) are type constants, usable in a `const` or a pattern (decision 0587); `Int.max(a, b)` is XO0407 naming `a.max(b)`
- xo vet: XO0541 warns of a slice of a `raw.bytes_buf` buffer that a loop reads into again and that is kept past the iteration (pushed, stored outside the loop, returned) without `.clone()`: a Bytes slice is a view (decision 0330), so the next read changes it (the netlink and resolver bugs, gotchas/slice-view-of-reused-buffer.md)
- An `Os { ... }` literal may leave out `fs`, `net`, `env`, `proc` and `stdio` (decision 0585): each omitted field denies everything (`fs` reads and writes, `net`/`env`/`proc` as `only([])`, `stdio` drops output and reads nothing), so adding a field to `Os` no longer breaks literals; `clock`, `rand` and `tasks` are still required (XO0403)
- FreeBSD (decision 0573 stage 2): native programs run on FreeBSD amd64: threads, the kqueue poller, signals, file system, sockets, HTTP and TLS, faults recovered by isolate and defer; 119 of 120 goldens pass on a FreeBSD 14 VM.
- Native, LLVM and wasm backends: a Float to sized integer conversion that faults names the type the program wrote and the value it had, as the Go backend does ("-2.9 is out of range for UInt8", "cannot convert NaN to Int32"); they said "for Int" and printed the truncated value.
- An interface value's effect argument widens where the interface's effect parameter is covariant (named only in its methods' `uses`): a `Cred[fs.read]` may be pushed into a `List[Cred[(fs.read, proc)]]`, passed or returned as a `Cred[(fs.read, proc)]` (decision 0582, core 6.2). It never narrows, and `List[I[e]]` stays invariant.
- `xo repl` no longer needs XO_REPL=1 (decision 0572 step 7, accepted by the owner 2026-11-09); spec 10.1 lists it. It stays marked experimental while the decision's later stages are open.
- Native runtime: an interpolation that starts with a literal (`"item-${i}"`) copies the literal inline instead of calling memcpy: bench/perf/interpcat 0.937 on linux/arm64 (found in the HTTP /alloc profile, where it was 3.6% of the server's CPU).
- windows/arm64 (decision 0569): `use c` programs link with Xo's PE linker against XO_WINSYSROOT: COMDAT sections keep their first copy, `__chkstk` is provided, kernel32.lib is linked, and std/sqlite compiles with its Windows defines; the four `use c` goldens, native_sqlite among them, pass on Windows 11 ARM.
- Native and LLVM backends: `UInt64(f)` of a Float (or Float32) from 2^63 up to 2^64 converts, as the Go backend and core 3 say; it faulted ("out of range for Int"). New golden float_int_edges pins NaN, +Inf, -Inf and every range edge of Int, Int32, UInt8, UInt32 and UInt64 on every backend.
- xo check: a walk of a workspace of 8 or more modules (`xo check ./...`) no longer reports "expected `Str`, found `Str`" in members that import a std module the shared base does not, once std's record is cached (each such member had installed std's whole record again, a second prelude); builds were not affected.
- xo check: XO0701 for a value whose type's effects differ from the expected type's names the value's effects first and the expected type's second ("this value's type has effects `fs.read`, but the expected type `Cred[(fs.read, proc)]` has `fs.read, proc`"); it read "the expected type ... fixes these effects as `fs.read`, but performs `proc`", the value's set as the expected one. Same code, wording only.
- xo build (windows/amd64 and windows/arm64): WinDbg and cdb load the PDB xo writes (its info stream names /LinkInfo, as MSVC's and lld's do); before, current dbghelp reported "file system or network error reading pdb" and showed no symbols.
- xo build (windows/arm64, experimental, decision 0569): weak C references (`rt.sym_present`, the sanitizer hooks' weak calls) work as on windows/amd64, through `/alternatename` to xo_absent; `rt.sym_present` was always false there.
- xo repl (experimental, decision 0572 stage 2): `--json` reads one JSON request per line (`{"in": ENTRY}` or `{"cmd": "type", "arg": EXPR}`) and writes one reply per line with ok, value, type, out, err, ms and spec 10 diagnostics at the entry's own line and column; a type error's column in the text form is now the entry's own too.
- xo repl (experimental, decision 0572 stage 2): `--effects=LIST` limits what entries may use (`uses (LIST)`, stdio always included), so an entry that touches the file system or network under `--effects=stdio` is rejected by the checker.
- xo repl (experimental, decision 0572 stage 2): a binding that is not plain data (a handle, a closure) says once that its entry runs again before each later entry.
- xo repl (experimental, decision 0572 stage 2): `:defs` lists the session's use lines, definitions and bindings with their types; `:save FILE` and `:load FILE` write and replay a session's entries; a `use` entry no longer fails before an entry uses the module.
- xo repl (experimental, decision 0572 stage 2): defining a fn, method, struct or enum again replaces the earlier definition; bindings of a redefined type run their entries again with the new type, and those (and definitions using the type) that no longer check are dropped with a note.
- xo repl (experimental, decision 0572 stage 2): on a terminal, entries are edited in place (cursor and word moves, ctrl-w, ctrl-k, ctrl-u, ctrl-y), an open bracket continues an entry on a new line that stays editable, and up and down recall earlier entries (prefix search), kept in `<config dir>/xo/repl_history` (XO_REPL_HISTORY=off keeps none); ctrl-c drops the entry, ctrl-d quits.
- xo build (windows/arm64, experimental, decision 0569): a function over 1 MB gets its unwind data in segments, as LLVM writes it, where the build stopped with "unwind data for one over 0xffffc is not written yet"; xo itself now builds for windows/arm64 and runs there (`xo run --backend=arm64` builds and runs a program on Windows on ARM).
- std (decision 0581): `Stdio.raw_input(on)` sets standard input's terminal to raw input (keys as typed, no echo, ctrl-c as a byte) and back; the terminal is restored when the program exits, faults or crashes. Linux, macOS and Windows (Windows not yet verified on a console); false on FreeBSD, WASI, pipes and a test's FakeStdio.
- xo build (windows/arm64, experimental, decision 0569): a program built with debug information gets PROG.pdb beside PROG.exe, as on windows/amd64, with its functions, lines, inlined calls, locals and types, and the image's debug directory names it (`-s` or `--debug-info=off` leave both out).
- xo build --asm (windows/amd64): the assembly's DWARF sections are written in COFF's form (`.section .debug_info,"dr"`, `.secrel32` for offsets between them), as on windows/arm64, so llvm-mc and clang assemble it too (they rejected the ELF form `"",@progbits`). Xo's COFF objects match llvm-mc 23's on all 644 goldens (a .debug section discardable, an empty .data aligned to 4 with a data pointer); images run the same, only the PDB GUID changes.
- std/image (decision 0578 step 1, spec/std.md 75): Go's image/color conversions (`Color.gray`, `gray16`, `nrgba`, `from_nrgba`, `rgb_to_ycbcr`, `ycbcr_to_rgb`, `rgb_to_cmyk`, `cmyk_to_rgb`) with `Rect`, `Model` and `Image`, checked against Go's corpus on every backend
- xo build (windows/arm64, experimental, decision 0569): `--backend=arm64 --targets=windows/arm64` assembles with Xo's own COFF writer, whose objects are byte identical to clang's, so the build needs no clang unless it has a `use c` source; `--as=cc` assembles with clang as before.
- **Breaking** (language, decisions 0571 and 0573): `TargetArch` gains `Riscv64` and `TargetOs` gains `FreeBSD`, so an exhaustive `match target.arch` or `match target.os` with no `_ =>` arm is now XO0301 (a non exhaustive match) on every target, since every arm is checked for every target (spec 12.2). Migration: add the new variant to an arm (`Linux | FreeBSD => ...` is usually right for FreeBSD, `Arm64 | Riscv64 => ...` for most riscv64 code), or add `_ =>`. No `xo fix` rewrite: the right arm depends on the code, and XO0301 names the missing variant. gotchas/std-enum-variant-breaks-exhaustive-matches.md.
- xo get, mod tidy, build and every other fetch (behavior): each git xo runs sets `http.lowSpeedLimit=1000` and `http.lowSpeedTime=60`, so an http(s) remote that sends less than 1 KB/s for a minute fails that git command (`Operation too slow`) instead of holding the fetch forever; `xo get` from a stalled remote gives up in about 3 minutes (three git commands). To allow a slower link, set git's own environment variables, which take precedence over these settings: `GIT_HTTP_LOW_SPEED_TIME=<seconds>` for a longer window, or `GIT_HTTP_LOW_SPEED_LIMIT=0` to turn the check off. Each git command also has a deadline, `XO_GIT_TIMEOUT` (a duration, default 30m), after which xo stops that git and the fetch fails with `stopped after N s (XO_GIT_TIMEOUT)`; set it higher for a very large repository on a slow link. cmd/xo TestGitDeadline. The checksum log's lookups and list refresh run the same git (decision 0568). cmd/xo TestGitStalledRemote.
- xo mod sumdb serve (decision 0568): `--refresh=DURATION` rewrites the `--fill-to` bucket's `@v/list` of every module the log holds from its repository's tags on that interval, writing only a list that changed, and `GET /refresh/<module path>` does it for one module at once (counted in `--rate`), so a new tag reaches proxy clients' `@latest` without anyone looking it up; a module whose repository cannot be read waits 2^n ticks (at most 64) between tries. An upload to the bucket that fails or that a restart cuts off is kept in `<data dir>/fill-pending` and retried at the next start and on each tick, where it was only logged. `GET /healthz` reports the records, the pending uploads and the refresh loop's ticks and failures as JSON. cmd/xo TestChecksumLogRefresh, TestChecksumLogFillRetry, TestChecksumLogRefreshBackoff.
- xo build, xo test (fix, darwin/arm64): a separately compiled program whose code ends more than about 112 MiB past std's start (Azure 1's GCP compute/v0.alpha and aiplatform/v1 tests) failed to link with `prog-darwin.0.o: branch out of range`: the Mach-O linker's branch islands covered std's __text but not the program's own code section; they now cover every code section, as the ELF linker's do since f895f73a4 (XO_SEPCOMP=0 was the workaround).
- xo build (perf): a List slice (`xs[lo..hi]`) allocates its length at once instead of growing from empty (bench/perf/listslice: 64 Ints of 256 in 0.198 of the time, 0 to 7 Ints 0.634, 100k Ints 0.73, linux/arm64), and arm64's copy propagation no longer copies the lists of instructions it leaves unchanged: the GCP aiplatform/v1 test build allocates 488 GB instead of 796 (an xo built by itself).
- xo mod sumdb (decision 0568 phase 1): `serve --copy-to=<bucket URL>` copies each new record to an S3-compatible bucket before adding it, and `xo mod sumdb restore --from=<bucket URL> <data dir>` rebuilds the log from the copies; `serve --fill-to=<bucket URL>` writes each version the log adds to a proxy bucket in the background, as `xo mod proxy fill` does; `serve --rate=N` (default 60) limits the lookups that add a version per client and minute; the log keeps each record's time and serves `GET /index?since=<RFC 3339 time>` as JSON lines; `/latest` and lookups are `no-store`, proofs immutable. cmd/xo TestChecksumLogOps.
- xo mod proxy fill (new, decision 0568 phase 1): `xo mod proxy fill --to=https://<endpoint>/<bucket> <module path>[@version]...` fetches each version from git, checks it against XO_SUMDB's log, and writes its `.zip`, `.lock` and `.mod` (immutable Cache-Control) and the module's `@v/list` (60 s) into an S3-compatible bucket such as Cloudflare R2, with AWS Signature Version 4 from XO_FILL_ACCESS_KEY_ID and XO_FILL_SECRET_ACCESS_KEY; the bucket served as static files is a module proxy. cmd/xo TestProxyFill.
- xo check (perf): a check loads std's declaration record (stored by the first check, invalidated by any std edit) and parses std's trees only where a body is needed, where it parsed and checked all of std on every run: a warm check of fib 352 to 56 ms, bench/perf/http 365 to 52 ms on the Mac (decision 0388, "xo check uses std's record"); output unchanged; XO_STD_EXPORT=0 restores the earlier path.
- xo mod sumdb (new, decision 0124's addendum): `xo mod sumdb keygen <name> <key file>` makes a checksum log key and prints the XO_SUMDB verifier key; `xo mod sumdb serve --key=<key file> [--addr=127.0.0.1:7071] [--fetch] <data dir>` runs a checksum log with its records kept in the data directory (appended and synced before a tree head holding them is signed), adding versions from git with --fetch. The Go log server went with the Go compiler; cmd/xo TestChecksumLog runs the client end to end again, with `xo mod proxy serve --fetch`: fetch, verify and lock, a tampered tree refused (XO1313, and XO1304 with XO_NOSUMDB), XO_NOPROXY, a restarted log, a moved tag, and a log that lost its records.
- xo build (fix): a stop during a build no longer leaves a `.xo-stop.NAME.tmp-*` tomb beside the output: the build's own failure after the stop took its stage waits for the stop's exit 130 instead of exiting 1 while the tomb was still being removed, and the next build of the output removes a tomb an earlier process left. A stop during a --dsym build, or during dsymutil in a cc or LLVM link, no longer lets the bundle's directories make a removed stage again: those steps skip once the stop watcher has begun, and the watcher waits up to 2 s for one already running (ld.xo StageStop). gotchas/stop-watcher-races-link-writes.md.
- xo build (darwin, decision 0563): a separately compiled build with --release or an explicit --trimpath writes no debug map (decision 0401), whose entries named object files in the builder's back-end cache under $HOME, and embeds the program's and std's DWARF as a whole build does, so a binary built to share carries no path of the build; a default build keeps the map (decision 0354's addendum of 2026-11-08). Such a binary of a small program is about a third larger (std's DWARF embedded; decision 0563's Results); link time unchanged within noise. cmd/xo TestBuildCarriesNoBuildPaths checks all three.
- xo build (fix): a SIGINT or SIGTERM during a build no longer leaves the output's hidden stage (DIR/.NAME.tmp-...) when the link is still writing into it: the stop watcher renames the stage first, removes it with retries, and warns naming any path it could not remove (one remove_all raced the write, cmd/xo TestBuildStagedOutputs under load). gotchas/stop-watcher-races-link-writes.md.
- compiler (perf): the LLVM backend writes a struct, tuple or enum of 4 KiB or more to memory field by field, or by memcpy from the memory that holds it, and copies a part of 256 bytes or more whose fields are all constants from a private constant global, where a first class store of the whole value became a store per scalar in clang: clang -O1 (darwin/arm64) on a 4,096 word struct program with `==` 7.9 to 4.0 s, the new wide_store golden 18.3 to 6.8 s; the IR changed in 8 of 639 goldens. The wasm backend compares a struct, tuple or enum of more than 500 leaves with `==` in place, field by field, where its equality helper took two parameters a leaf and so more than the 1,000 an engine accepts (a 4 KiB struct's `==` failed to build). bench/results/wide-store-llvm-2026-11-08.md.
- xo build (build time): arm64 and amd64 copy propagation resolves each merged register's final source once into a dense list instead of a map lookup and chain walk per register read, and register allocation finds a stack word by a map instead of a scan: the test build of the generated GCP aiplatform/v1 client went from 1:17 to 1:08 (emit 55 to 46 s), compute/v0.alpha 0:33 to 0:32.5 (linux/arm64); output unchanged.
- native (perf, decision 0532 step 2): Str.rune_count counts UTF-8 continuation bytes 32 at a time with the new rt.bytes_count_below32 (arm64 cmgt and addv, x86_64 pcmpgtb and popcnt, LLVM a <32 x i8> compare, wasm a byte loop): bench/perf/simdscan rune_count 0.502 of before on linux/arm64.

- compiler (perf): the arm64 backend drops the bounds check of a decreasing index, `b[n - 1]` under a dominating `n > 0` (or `n > lo` with lo never negative) with n at most the length, as Go's prove pass does, for Bytes and List: std's reverse scans (llrt's trim_end_byte and trim_chars) no longer compare and branch per byte. retired instructions (darwin/arm64, against an xo built at the parent) bench/perf/trimchars one 0.941, trim_end 0.965, trim 0.970, path parts, join and clean unchanged; --ab on linux/arm64 wall time, 11 rounds against the parent, trimchars one 0.984 (0.970 to 1.000, better), trim_end 0.988 and path parts 1.004 within noise; test/codegen/revbounds holds the shapes and the ones that keep their check.
- xo check (diagnostics): XO0701 on a declaration names the corrected `uses` clause in a note (`declare them: `uses (stdio, fx)``) and carries a machine-applicable fix writing it: appended to the clause, a new clause after the result or error type or before the body, or an empty `uses ()` replaced, with the declared callers that would miss the same labels in the same fix, so one `xo fix` checks clean; it was a fix only when `log` alone was missing. What compiles is unchanged. Errorcheck effect_uses_fix; cmd/xo TestFixDeclaresMissingEffects; habit effects-caller-chain.
- xo build (build time): a parallel move of more than 16 words (a call's results, a function's parameters at entry, its return, as when wide structs pass by value) is ordered in O(n log n) instead of O(n^3), on arm64 and amd64, with the same output: the test build of the generated GCP aiplatform/v1 client went from 12 to 15 minutes to 1:46, compute/v0.alpha from 3:20 to 0:48 (linux/arm64).
- compiler (perf): `==` on a wide struct, tuple or enum (256 bytes or more) passes the two values' addresses to its equality helper on arm64, amd64 and LLVM, and a run of 16 or more plain words compares in one byte compare: one `==` of a 4,096 word struct built 801,600 bytes of native __text (423,752 without the `==`) and took clang 188.8 s; now 424,576 bytes and 15.1 s (12.1 s without)
- xo build (debug, decision 0554): `XO_DEBUG_VERIFY=1` reruns the arm64 frame list check over the module code generation takes, after the passes that follow inlining (arm64.frame_list_audit), and fails the build when a frame list has a use that keeps it; off by default, output unchanged. Its first run (2026-11-08: every arm64 golden and TestRun, xo's self build, 36 azure test packages) found none.
- xo check, build, test and run (fix): a package below its module root, named as `.` from its own directory, keeps its own import path, so its import of the module's root package is no longer XO0604 ("the module imports itself"); azure's azservicebus/admin, azeventhubs/checkpoints and azblob/integration hit it.

## v0.44.0 (2026-11-08)

- arm64 (fix): a program with more than 128 MB of code no longer crashes in reference counting: a retain or release thunk call with the object in x16 now calls the x17 entry, since a linker's branch island veneer sets x16 (a generated GCP client's tests stopped with SIGSEGV; the register thunks shipped in 0.39.0). Commit 386a19f3a; gotchas/veneer-clobbers-x16-thunk.md.
- `use c`: a C function returning by value a struct of exactly a const byte pointer and an integer length (`struct buf { const void *p; int64_t n; }`) binds as a `Bytes` result: the bytes are copied with their NUL bytes, and a NULL pointer is empty Bytes. Before, only `const char *` (copied up to its NUL) could return a buffer, and such a struct was skipped as a pointer field. This is the binding the planned std SQLite driver needs for BLOB and TEXT columns. Golden use_c_bytes; spec 4.5.
- std/debug: `/debug/sched` reports `heap_chunks` (the 4 MiB chunks the size classes were carved from) and `heap_cache_bytes` (freed large blocks kept mapped) on the native backends; the stability harness's load writes each run's smaps summary (resident KiB, fiber stack mappings and their resident KiB) at the end of the load and 6 s after, with the stats at both.
- std/sql (perf): the memory driver evaluates a statement's rows in one environment holding the table instead of wrapping the table again per row (a retain and a release of it each); results unchanged.
- std/sql: the memory driver takes `CREATE INDEX [IF NOT EXISTS] [name] ON table (column)` and `DROP INDEX [IF EXISTS] name` (PostgreSQL's syntax, one column): a `WHERE column = value` on an indexed INT or TEXT column visits only the matching rows, in the scan's order, with the scan's rows and errors; the Go backend accepts the same statements with the same errors. A value more than a quarter of the rows hold is scanned instead.
- std/json (perf): `json.decode` and `parse_value` reserve the parser's tape once, at one node per 4 bytes of text, instead of growing it from 48 words by copies (micro13 json10kx20: linux/arm64 wall 0.827, max RSS 0.785; linux/amd64 wall 0.909).
- xo build (LLVM backend, build time): on arm64, a module holding a function of more than 8,000 basic blocks compiles with LLVM's AArch64 machine combiner off (`-mllvm -aarch64-enable-mcr=false`, the LTO link too), whose time grows faster than linearly in such a function: internal/llvm's pass_const_edges split build went from over 10 minutes in clang to 61 s; programs without such a function get the same clang arguments as before. gotchas/llvm-machine-combiner-giant-function.md.
- prelude (feature, decision 0561): `BytesBuilder.write_le(v, n)` and `write_be(v, n)` append the n (0 to 8) low bytes of a word in one step, on every backend; std/netip's IPv4 text uses it (bench/perf/netip display4 within noise, no speedup claimed).
- xo build (feature, decision 0560): `--versioninfo=FILE.json` (goversioninfo's JSON: fixed and string version information, translations, IconPath, ManifestPath), `--icon=FILE.ico` (repeatable) and `--manifest=FILE` give a windows program its full version information, icons and manifest, on the native PE linker and the lld-link paths alike, so a project moving from goversioninfo keeps its versioninfo.json; XO1517 for an unusable file.
- compiler (fix): a function that inlines a callee whose List parameter it keeps no longer faults the arm64 build with `stack_lists: ... escape after the later passes (decision 0554)`: each body is inlined with its List parameters guarded (`rt.rl_unstack`) even when its own inlining has not run yet, so a frame list it receives is copied before it is kept (azure storage/azblob and storage/azdatalake, from 0554's frame lists)
- std/path (perf): `dir`, `base`, `ext` and `split` return byte views with no UTF-8 boundary check, and `clean` no longer revalidates its result: bench/perf/path parts 0.918, clean 0.934, join 0.942 of main on linux/arm64 (--ab, n=6); results unchanged.
- std/crypto (perf): an AES key's schedule does SubWord in a vector register (cpu.aes_sub_word, decision 0231 addendum): bench/perf/aesgcm key 0.717 of main on linux/arm64 (--ab, n=7), seal 0.944; round keys unchanged.
- std/cbor (perf, decision 0559): `cbor.marshal` of a type that derives Cbor writes its encoding directly, with no `cbor.Value` tree: bench/perf/cbor umarshal 0.46 of before on linux/arm64 (2.8 ms, Go's 4.3 ms), output byte identical; new helpers for the generated code (`put_head`, `put_int`, `put_float`, `put_text`, `put_bytes`, `put_value`, `det_keys`).
- compiler (fix): the native backends build a recursive value (a Box) of more than 32760 bytes of words and compare structs, tuples and enums of that size (`box of ... (too many words)`, `equality of ... (too many words)`); LLVM already did
- std/cli (feature): `cli.command(..., stop_at_positional: true)` ends the flags at the first positional argument, as Go's flag package does, so a ported Go tool reads `tool file -64` as Go did (decision 0556); off by default.
- compiler (fix): the native backends (arm64 and amd64) build a closure that captures more than 32760 bytes of words, such as a fault frame's parameters over a generated GCP client's service (aiplatform/v1 `ProjectsService.get_cache_config` failed "captures too many words"); LLVM already did
- compiler (perf): a small List[Str] or List[List] literal passed to a function stays in the caller's frame, and the callee copies it to the heap only on a path that keeps it (decision 0554, native backends): bench/perf/metrics counter 0.760 and histogram 0.756 of their wall time on linux/arm64 (`c.inc([label])` no longer allocates); xo's self build within noise
- std/netip (perf): a plain IPv4 address parses in one pass: bench/perf/netip parse4 0.816 of main on linux/arm64 (--ab, n=6), parse6 and mixed within noise; results unchanged.
- compiler (perf): a one-element List literal (`[x]`) is made at its size in one call, as longer literals were, instead of from the shared empty list grown by its first push: bench/perf/metrics counter 0.961 and histogram 0.978 of their wall time on linux/arm64 (each `inc([name])` builds one)
- std/sql (perf): the memory driver's ORDER BY keeps rows already in order without sorting them and sorts the others bottom up with two buffers: bench/perf/sqlrow scan 0.574 of main on linux/arm64 (--ab), and 0.895 with an order every query must sort; results unchanged.
- std/metrics (perf): a labelled `inc`, `set`, `add` or `observe` takes only the series' cells from the map on a hit, one shared count where the whole series was three: bench/perf/metrics counter 0.900, histogram 0.866 of their wall time on linux/arm64
- compiler (fix): a type with a method named `debug` or `display` that takes parameters (a generated API client's `debug(project, zone, ..., options)`) no longer fails to build: formatting the value (`${x:?}`, `${x}`, a List or field of it, a generic Debug call) called that method with only its receiver, which stopped native builds with XO1510, LLVM builds with a clang type error and Go builds with a compile error; only `fn (self) debug() -> Str` (or `display`) gives a type's text (core 2.4), so the others now get the automatic or derived text. Golden debug_method_params.
- std/cbor (perf): a deterministic `encode` or `marshal` orders a map of text or unsigned keys (every derived struct's) by comparing the keys, not their encodings in hex: bench/perf/cbor umarshal 0.442 and canon 0.353 of main on linux/arm64 (--ab, n=6); output unchanged.
- xo build (diagnostics): XO1510's message and `xo explain XO1510` say the error can be a compiler bug when it repeats with `XO_BACKEND_CACHE=off`, not only a stale cached piece (the debug method dispatch bug of 2026-11-07 read as one).
- std/json (perf): `JsonWriter` writes a string with a word scan for the first byte to escape and one escaping pass (HTML escapes included), where it scanned a byte at a time and ran three `replace` calls: bench/perf/jsontoken write 0.75 of main on linux/arm64 (--ab); output unchanged.
- std/json (decision 0550): `derive Json(match: fold)` decodes object keys as Go's encoding/json does: an exact key first, else the first declared field whose key folds equal (Go's foldName, so `"major"` and `"MAJOR"` set `Major`), the last selecting member winning, and the decode error in Go's order (the first in document order, a via type's before any type error); per type, on a struct or an enum's variant fields, on every backend; encoding is unchanged and types without the option decode as before. Go config ports (goversioninfo's versioninfo.json) keep `derive Json`.
- std/sqlite (feature): windows/amd64 builds, linked by xo's PE linker over a no-CRT shim, and prebuilt SQLite objects in releases so a program using std/sqlite builds with no C compiler (decision 0534 stage 2); `use c` calls on windows/amd64 now use the Win64 convention through thunks; std `use c` bindings get the same symbols on every install
- Go backend (build memory, decision 0551): a program keeps the XoEq, XoHash and XoGenAny methods of the runtime's generic types (List, Set, Map, Option, Result, Secret and the tuples) only for the instantiations it can reach (`//xo:proto` markers in std/rt, pruned when xo copies the runtime), so Go no longer compiles each of them for every type: the Azure SDK's armnetwork compiles at a 7.15 GB peak instead of 9.14 GB (amd64, GOGC=25); a missed root faults loudly (XoProto), and `XO_GO_PROTO=why` names the root that reached each one.
- std/cli (decision 0547, Accepted by the owner 2026-11-07): `cli.command(..., single_dash_long: true)` reads `-name`, `-name=value` and `-name value` as the `--` forms for a declared long flag, so a port of a Go tool keeps its users' command lines (`goversioninfo -icon=x.ico -64`); a long name that also reads as a cluster of declared short flags is a declaration fault. Off by default. Goldens cli_single_dash and cli_single_dash_fault.
- std/metrics (perf): a labelled `inc`, `add`, `set` or `observe` no longer retains and releases every heap field of its instrument (atomic counts: the instrument is shared): the lookup's miss path captured the bucket bounds List, which made the instrument an owned parameter of every lookup; it captures their count: bench/perf/metrics counter 0.781 and histogram 0.667 of main on linux/arm64 (--ab). gotchas/captured-field-owns-struct-param.md.
- native (perf): a closure that captures counted values (a Str, a List) and is only called and released where it is made keeps its environment in the caller's frame, releasing the captures at its release, where it allocated and freed a counted environment each time: `Mutex.with_read`'s closure over a Str key in std/metrics' lookup, bench/perf/metrics counter 0.818 and histogram 0.970 of main on linux/arm64 (--ab).
- xo build (fix): a darwin/amd64 cross build from Linux of a program with a `use c` source (its own, or std/sqlite's) stops with "xo does not cross link with one: build it on darwin/amd64" instead of the Linux clang's "unsupported option '-arch'"; a darwin/amd64 build with no C still links with Xo's Mach-O linker from any host.
- std/crypto (perf): SHA-384 and SHA-512 hash a run of whole blocks in one loop on arm64 with the state in vector registers (cpu.sha512_blocks; native and LLVM), and Ed25519 hashes with the SHA512 instructions where it ran the rounds in Xo: bench/perf/simdscan sha512 0.965 (0.958 to 0.976, n=6), ed25519 sign 0.985 of main on linux/arm64 (verify within noise); a write of one block (an HMAC pad) takes one call again, not the blocks loop (simdscan hmac256 1.002, within noise).
- std/crypto (perf): SHA-1 hashes a run of whole blocks in one loop with the state in vector registers (cpu.sha1_blocks; arm64 SHA1 and x86-64 SHA-NI, native and LLVM): bench/perf/simdscan sha1 0.884 of main and perf/sha1 0.977 on linux/arm64, simdscan sha1 0.86 on linux/amd64.
- xo build (fix): the built-in arm64 assembler encodes `ldr` and `str` of a q register with a pre or post index (`ldr q29, [x17], #16`), which stopped a native build with "unsupported instruction" while clang assembled it; gotchas/builtin-assembler-lacks-mnemonics.md lists the SIMD load and store forms it still lacks.
- Go backend (perf): std/rt's JsonDec[T], the decoder from a parse tree, keeps only its commonest cases generic and decodes every other kind in one non-generic function, so Go no longer compiles its whole type switch once per decoded type: azure armnetwork's package compiles in 8.1 GB and 61 s instead of 9.1 GB and 68 s (GOGC=25), with the same decode speed (std/changes/json.md).
- std/crypto (perf): SHA-256 and SHA-224 hash a run of whole blocks in one loop on arm64 with the state in vector registers (cpu.sha256_blocks; native and LLVM): bench/perf/simdscan sha256 0.884 of main on linux/arm64, 0.79 on linux/amd64.
- std/html (perf): escape_string counts the specials of 32 bytes at a time (five lane compares) to size its result: bench/perf/html escape 0.871 of main on linux/arm64.
- xo build (fix): a windows/amd64 cross build of a program with a `use c` source (its own, or a std module's such as std/sqlite's) from a host with no XO_WINSYSROOT stops with a message naming the sysroot and decision 0534 stage 2 (the prebuilt SQLite, not shipped yet), instead of clang's "'stdlib.h' file not found"; `xo dev goldens --build-only` counts it unsupported (gotchas/std-use-c-cross-sample-miss.md).
- native (perf): `Str.quote` and the Debug text of a Str skip runs of printable ASCII 32 bytes a step (rt.bytes_any_stop32 and bytes_any_eq32): simdscan quote 0.542 of main on linux/arm64.
- native (perf): UTF-8 validation of text mixing ASCII and other runes finds each sequence with one 8 byte word test and checks the common 2 and 3 byte sequences inline: utf8_mixed 0.922 of main on linux/arm64, utf8_ascii within noise.
- Go backend (fix): a fault raised inside a call whose result the generated Go wraps in a list marking closure (std `cli.parse`) is reported at the call's line, not the line of a later statement or one past the end of the file: each line gofmt splits a generated statement into keeps the statement's //line position (gotchas/gofmt-splits-line-directive-statements.md). Goldens fault_line_after_call and fault_line_match_scrutinee.
- Go backend (fix): a struct with no fields and `derive Json` builds again; its generated decoder declared an unused `obj`, which go build rejects. Every derive on an empty struct is covered by the new golden derive_empty_struct (native, LLVM and Go parity).
- std/cli (feature): `bool_flag(..., default: Bool = false)`, the value when the flag is not given, shown in the help as `[default: true]` (Go flag.Bool's default; found porting goversioninfo).
- Prelude (perf, decision 0452 addendum): a List of word-sized elements (8 bytes or less) starts with room for 2 elements, not 4, on the native, LLVM and wasm backends: xo's self build peaks 4.4% lower (max RSS 0.956), wall time unchanged.
- native (fix): a stack overflow on Linux and macOS (a SIGSEGV, or on macOS a SIGBUS, on the guard page of the running fiber's stack) is reported as "fatal error: stack overflow" before the signal's line, as on Windows; it read as a bus error on macOS (gotchas/stack-overflow-reported-as-sigbus.md).
- native, LLVM, wasm: a runtime intrinsic `rt.mem_ne64(a, b)`, nonzero when the 64 bytes at two addresses differ, with one move from the vector unit where two `rt.mem_ne32` took two (arm64 four NEON cmeq and'ed; x86_64 SSE2 pcmpeqb and pmovmskb a lane; LLVM a <64 x i8> compare; wasm two mem_ne32), for the linux memcmp's 64 byte step (the survey's equal, 1.37 of Go); std uses it only once a seed knows it (gotchas/seed-older-than-intrinsics.md).
- native, LLVM, wasm: a runtime intrinsic `rt.mem_any_eq32(p, i, c)`, `rt.bytes_any_eq32` for memory that is not a Bytes (arm64 two NEON compares, an orr and one move; x86_64 SSE2 pcmpeqb and pmovmskb; LLVM a <32 x i8> compare; wasm a byte loop), for the HTTP/1.1 head scan of a connection's input buffer; std uses it only once a seed knows it (gotchas/seed-older-than-intrinsics.md).
- Go backend (decision 0542): std/go_proto_free.txt lists the std generic functions whose Go compares and hashes no value of a type parameter (json.decode, decode_str, from_value, encode, encode_str, encode_indent, encode_indent_str, to_value; toml.decode, toml.encode), and their type arguments are no longer roots of XoEq and XoHash: a type only decoded or encoded as JSON keeps neither. internal/gen TestGoProtoFreeListed checks each line names an rt generic function; TestGoProtoNotKept checks go_proto_roots' Sent (encoded only) keeps none. XO_GO_PROTO=why also prints each root with the types it reaches.
- Go backend (fix, decision 0542): a generic function's form that runs (past the 64 copy cap, or --no-mono) no longer keeps XoEq and XoHash on every type: the type arguments of the calls that reach it are its roots. armnetwork's package keeps them on 1,437 of 3,290 types (507,372 lines, the set c2f2c5617 kept) where 9257e25d8 kept all (548,505). `XO_GO_PROTO=why` prints each reason a protocol is kept on every type. internal/gen TestGoProtoNotKept; golden go_proto_roots (Sent).
- Go backend (decision 0542): fewer protocol methods. A call of a program's own generic function no longer keeps XoEq and XoHash for its constrained type arguments (its specialized copies root what they compare: azure's `marshal_json[T: Json]` kept them on every model), and a type parameter in a key, compare or search is resolved where it is written (a copy's concrete type, a generic form only when it runs, a generic type's instances); also fixes a `Set[T]` or `Map[T, V]` in a generic body under --no-mono or past the copy cap, which faulted "XoHash not generated". Golden go_proto_roots (tally, deep, has, uniq, bag).
- std (perf, native Linux): memcmp tests 64 bytes a step, then the last 32 at once for an equal pair: Str and Bytes `<` (bench/perf/simdscan compare) 0.915 of before on linux/arm64, `==` within noise. std/changes/prelude.md.
- Go backend (fix, decision 0542): `xs.contains(x)` and `xs.index_of(x)` on a list of a user type fault no more with "xo internal: XoEq not generated": the element type of a prelude element search is a root of XoEq, and a comparison on a type parameter in a generic body Go compiles once keeps XoEq on every type. Golden go_proto_roots (Wanted, Spot, Plain).
- std (perf, native): `Str.count` and `Bytes.count` of one byte count 32 bytes a step with rt.bytes_count_eq32 (count_eq32 stage 2), and `find` of two or more bytes switches to a first and last byte filter once its first byte proves common (more than 4 false starts plus one per 64 bytes): bench/perf/simdscan count_nl 0.741, count_dense 0.869, count_rare 0.71, find_common 0.347, find_rare 0.997 of main on linux/arm64. std/changes/prelude.md.
- Go backend: `return` of an if or match whose arms mix `T` values and `Err(e)` builds again: each arm is returned on its own, as a tail if or match already was (core: arms in return position), where the whole match was assigned to one Result and its `T` arms were not wrapped in `Ok` (go build failed). This covers the coalesce arm form `let v = o ?? return r ?? e => Err(...)`. Golden coalesce_return_arm.
- native http (fix, Linux): a server answers pipelined requests (or a request followed by more bytes) whose sender closed its side right after writing them: the read after a draining one waited for a poller edge that a FIN arriving with the data never gives, so each such connection stalled until its sender gave up (internal/llvm TestHTTP1ParseDiff ran for hours on linux/arm64 from 2026-11-06). The poller keeps a hangup mark per descriptor. Known issue in 0.43.0 (a seed; introduced by 1c9bc8e5f). TestHTTP1HalfClose. std/changes/http.md.
- FakeNet http (fix): a `FakeNet.handle` handler's `http.stream` body reaches `Client.send` and `Client.open` (natively it came back empty), and `Client.open` runs every request's handler in its own task, so a streamed body reaches `read` flush by flush on both backends (it did only for a source body). spec std 8.1. cmd/xo TestFakeNetStreamBody. std/changes/http.md.
- FakeNet deadlines (fix): on the Go backend a read or write on a test's FakeNet connection that waits past its deadline ends with `Timeout` on the test's virtual clock (decision 0430); it reported a deadlock (XO-F001, "no timer is pending"). A deadline set while it waits wakes it too. Natively a waiting FakeNet write is now woken by its write deadline. std 3.2 says a connection dropped open is closed at the drop natively. cmd/xo TestFakeNetDeadlineWakes. std/changes/prelude.md.
- `xo check` on a directory inside std (`xo check std/...`) exits 2 with a usage message: std's modules are checked as a program's dependencies, so `xo test --std-module=M` or a program that uses the module checks them; checked on their own they gave 16,022 misleading errors (their use lines, such as native/llrt/raw, resolve only from a program). scripts/xocheck already refused them. cmd/xo TestCheckStdRefused.
- XO0701: when a pure caller performs an effect only through a called pub method whose receiver or parameter type leaves the effect argument out (`fn (b: Box) name()` called from a `Box[fx]` method), and that method's body performs none, a note says so (a pub signature counts an omitted argument as performed, core 6.2) and `xo fix` names the argument on the callee (`Box[fx]`), which is performed only when `uses` lists it. Test test/errorcheck/implicit_callee_effect.
- Interfaces (decision 0540): a method whose parameter type leaves its effect arguments out (`fn (t: Tag) send(req: Str, next: Next)`) satisfies an interface method whose parameter writes them (`next: Next[fx]`); the implicit effect variable takes the interface's argument, as a call instantiates it. It was XO0701 ("performs `Next.fx`"), whose `Next[()]` fix was wrong for a pipeline. A body performing more than the interface allows is still XO0701. Golden iface_param_effects, test/errorcheck/iface_param_effects.
- xo prof (heap): each heap sample carries Go's `bytes` label, its object's size, so `go tool pprof -tags` shows the spread of sizes and `-tagfocus=192B` (the unit is required: `bytes=192` matches nothing) keeps one size, as on Go's heap profiles; the label was missing, so a size filter matched nothing (found sizing decision 0448's pinned 64, 160 and 192 byte runs). internal/llvm TestProfHeap checks `pprof -tags`.
- std/json (perf, native): a JSON string's end search and the encoder's string body copy scan 32 bytes a step with rt.bytes_any_stop32, after one clean 8 byte word: bench/perf/json enc_long 0.86 to 0.94 and long_strings 0.87 to 1.00 of before (new workloads), short strings unchanged; std/changes/json.md.
- Go backend (fix): two types' methods with one name, each with a default argument (`A.delete` and `B.delete`), build; both declared the default helper `M_delete_D_0`, and go build failed ("redeclared", "a code generator bug"). The helper of a method that is a Go method now names its receiver type. Golden method_default_same_name.
- wasm (fix): a program that calls rt.bytes_any_stop32 assembles; the WAT assembler lacked `i32.extend8_s` and `i32.extend16_s` (only the i64 forms were in its table). internal/repotest TestWasmAsmOpcodes checks every mnemonic compiler/wasm writes against the table (gotchas/wasm-assembler-opcode-table.md).
- Native backends (arm64, amd64, LLVM): a method of a struct with an effect parameter (`Bearer[fx]`) called through an interface value (`Policy[fx]`) compiles; it was XO1201 ("support is planned"), since SSA counted the receiver's effect argument as a type argument of the method (azure decision 0009, TokenCredential[fx]). Golden iface_effect_generic.
- List targets of a destructuring assignment (decision 0538, owner 2026-11-06, option A): a list shaped target follows `let`'s list patterns, so `[a, b] = xs`, `[a, ..] = xs` and `[] = xs` are XO0303 (they were XO0502), alone or nested; `[..] = v` evaluates v and stores nothing; a list literal's trailing `..` is XO0160. The parser reads a trailing `..` in a list literal (ListLit.rest, AST codec v8). Golden destructure_list, test/errorcheck/list_target, checker test.
- std/amqptest (fix): a frame a client sends after `disconnect_all` or `detach_links` returns is no longer answered on the connection or link they ended (the amqptest_broker golden printed "begin ok" under load); std/changes/amqptest.md.
- std/amqptest: an event hub's READ reply carries `georeplication_factor` (1, or what `Broker.event_hub_geo_factor` sets), which azeventhubs v2 requires; `Broker.attaches()` lists each link a client attached with its address, role and desired capabilities; std/changes/amqptest.md.
- std/amqp: `SenderOptions.desired_capabilities` and `ReceiverOptions.desired_capabilities` are sent as the Attach frame's desired-capabilities, the link's own, apart from the Source's and Target's capabilities (Event Hubs v2 geo-replication asks for `com.microsoft:georeplication`, as azeventhubs v2.0.2 does); std/changes/amqp.md.
- xo build (memory, decision 0448): the native backends' assembly parts are exact-size copies after drop_weak_in and hollowing, not frozen builders with their doubling slack, and hollowing rewrites the parts one at a time in place, freeing each old text as its new one is made: xo's self build on linux/amd64 peaked at 6.2 to 6.4 GB mapped against 6.8 to 6.9 (hollow no longer adds to the peak); gotchas/frozen-builder-keeps-capacity.md
- Struct targets of a destructuring assignment (decision 0538): `P{x, y} = p`, `P{x: st.lo, y: xs[i], ..} = p`, `P{x: _, y} = p` and `(P{x, y}, n) = (p, 3)` store a struct's fields into existing places, by the rules of `let`'s struct pattern (every field named unless `..`, XO0302), the value first, then each field left to right. In a struct literal the shorthand `x` and `..` are XO0160 as before, now with a fix. List targets (`[a, b] = xs`) are with the owner. Every backend; golden destructure_struct, compiler/check test, spec core 5.2; spec 3.5's `var [first, ..] = xs` example, which never compiled (XO0303), is gone.
- native, LLVM: `==` on a value holding an `http.Response` or `http.Request` (a struct field, an enum payload, a Result's error, an Option, a List) compares their std fields, as `==` on a Request itself did; it was XO1201. One unsupported construct no longer adds an XO1201 "an interface value's type number given after skipped code" at every later interface value (a check left from comparing with the deleted Go builder). `xo check`'s support check also lowers the checked modules' test blocks, so an XO1201 only a test reaches is reported by the check as by `xo test` (azure field report, 2026-11-06; gotchas/eq-std-impl-hidden-fields.md).
- native, LLVM, wasm: the runtime intrinsic `rt.bytes_count_eq32(b, i, c)`, the number of the 32 bytes from i equal to c, with no branch: arm64 two cmeq, a lane add, addv, neg and a mask of the low byte, x86_64 SSE2 pcmpeqb and pmovmskb with popcnt, LLVM a <32 x i8> compare and ctpop, wasm two bytes_eq16 counted; `addv` on 16 lanes in the arm64 encoder; std (count_byte, Str.count of one byte) uses it only once a seed knows it (bench/results/simd-survey-2026-11-06.md step 3c).
- Go backend (fix): a std module's constant read from user code or from another file of a native module no longer fails the Go build with `undefined: rt.Bcrypt_MAX_COST` (`bcrypt.MAX_COST`, `protobuf.MAX_GROUP_DEPTH`): scripts/stdgen declares each compile-time constant in std/rt (gen `std_types`); golden `std_const_ref`; found by full tier 55's protobuf corpus.
- xo build (decision 0529 step 1): std's parses come from the back-end cache by default (each std file's parse stored under ast/, keyed by its bytes, path, parse mode and the codec version; XO_IFC_CACHE=0 turns it off). Output unchanged.
- native, LLVM, wasm: the runtime intrinsic `rt.bytes_any_stop32(b, i, c1, c2, lo)`, nonzero when one of 32 bytes equals c1 or c2 or is below lo as a signed byte (lo 32 stops at control bytes and at 0x80 and above in one compare), for JSON's string scan; arm64 two cmeq and a cmgt per 16 byte lane, x86_64 SSE2 pcmpeqb and pcmpgtb, LLVM three <32 x i8> compares, wasm a byte loop; the vector `cmgt` in the arm64 encoder; std uses it only once a seed knows it (bench/results/simd-survey-2026-11-06.md step 3b).
- xo debug: `task N` on a task whose every frame is std's (one a std library spawned) selects the first frame outside the runtime, so `locals` shows that code's variables, not the scheduler's `fiber_park`; `tasks` names that place too.
- std/amqp (fix): an unsettled `Sender.send` with the reader task running (`keepalive`) no longer waits forever when the peer's disposition is applied before send's turn ends; the delivery now counts as sent in the same lock section as its last frame (the amqptest_broker golden hung under load, gotchas/reader-task-applies-reply-between-locks.md).
- checker: XO0401 names `Option.or_err`: an optional value where a Result is expected gets the note `.or_err(e)`, and `x ?? Err(e)` (which gives a value, never returns) gets the note and fix `x.or_err(e)?` (aws-19's feedback, 2026-11-06). compiler/check test.
- std/json (perf): a `derive Json` encoder reserves a List of 8 or more elements' text after its first element (its size times the rest, an eighth more), instead of doubling the text through every size class: stability/notes GET /notes spent 73% of its allocated bytes there (bench/perf/json enc_small wall 0.951, enc_strings 0.893 on linux/arm64)
- native: a `Mutex.with` body (or a function it calls) that hands a closure literal to Option.map or and_then, Result.map or map_err, List.map_sized or sort_in_place_by, or a Str or Bytes `*_where` or `map_runes` method is no longer a cancellation point unless the literal's own body is, so it writes its value in place instead of copying it first (as List.map, filter, fold and the other walks already did); test/codegen/withbody, gotchas/with-body-cancelable-through-closure-call.md.
- Destructuring assignment (decision 0536): `(a, b) = (b, a)`, `(q, r) = divmod(x, y)` and `(p.x, xs[i], _) = t` store a tuple's elements into existing places, the value first, then each place left to right; `(n, s) = (0, "")` types `0` as `n`'s type; XO0539 for a place named twice; a compound assignment takes one target (XO0502). Every backend; golden destructure_assign, compiler/check test, spec core 5.2.
- Go backend (tests): std/rt's generated signature checks (std_sigs_*.go) cover std functions and methods generic only in effects (`Db[fx]`'s methods, `sql.open_driver`, `http.stream`, `websocket.upgrade`, `walk_dir`, ...): an effect parameter has no Go type, so only a real type parameter skips one
- native (fix): the inliner no longer copies a function into itself when it recurses through a closure literal it hands to a prelude walk (`xs.map(fn(x) { f(x) })`); after the with-body change above, xo's own build ran past 22 GB in inline.apply.
- fix (native runtime, Linux with 64 KiB pages): a freed 32 KiB heap block's scavenge (its magazine going to the central list) advised it at its own address and size, which madvise rounds up to a whole 64 KiB page, discarding the pages of the block beside it, live or not; every heap advice now uses the system's page size and leaves a block the pages do not cover exactly (gotchas/madvise-rounds-over-neighbor.md, anticipated).
- native runtime (memory): a program with worker threads gives the system the pages of its free heap blocks of 16 KiB and over once they stay free 30 to 60 s, on Linux too (decision 0533): about every 30 s an idle worker marks the free blocks it finds (its own record's, and one worker per period the central lists'), and gives back the ones still free and marked at the next pass; before, Linux got such pages back only from debug.mem_trim. A 1 h closed loop soak with load spikes on linux/amd64 ended at 0.70 of the RSS (77.3 against 110.4 MB); the self build is within noise for time.
- `use c` in a std module: the binding's handle types can be named in the module's struct fields and signatures (they were XO0601 "module has no type", since the binding was declared after std's signatures), and the header and `link` paths resolve under the std directory, not the program's (a program outside the repository root failed with XO1104 no such file). cmd/xo TestStdModuleUseC; gotchas/std-use-c-binding-types.md.
- xo fix: an XO0701 on an effect argument left out of a parameter's type (a bare `sql.Db` captured by a closure whose type fixes its effects, a middleware returned as `fn(...) uses net.dial`) now has a fix that writes the argument as no effects, `sql.Db[()]`; the callers passing the value along get the same error and fix in turn (decision 0534's migration; habits case elided-effect-fixed-closure).
- std/sql (API): drivers carry their effects (decision 0534): Driver, DriverConn, DriverRows, DriverCursor, Db, Tx and Rows take an effect parameter `fx`, and open_driver returns `Db[fx]`, so std/sqlite's driver (a `Driver[fs]`) makes its Db perform fs rather than claiming net.dial. `sql.Db` without the argument stays valid as an implicit effect variable; code that keeps a Db in a closure with fixed effects names it, `sql.Db[()]` for Postgres and the in memory driver (std/changes/sql.md).
- native (perf): a one byte `find`, the ASCII run of UTF-8 validation and the linux memcmp test 32 bytes a step with one vector compare (rt.bytes_any_eq32, bytes_any_high32, mem_ne32): index_byte 0.68, utf8_ascii 0.84, equal 0.83 of the step before on linux/arm64.
- native, LLVM, wasm: three runtime intrinsics for 32 byte scans, `rt.bytes_any_eq32`, `rt.bytes_any_high32` and `rt.mem_ne32` (arm64 two NEON compares, an orr or and, and one move to a general register; x86_64 SSE2 pcmpeqb and pmovmskb; LLVM a <32 x i8> compare; wasm two 16 byte lanes or four words), and the NEON three register `orr .16b` in the arm64 encoder; std code uses them only once a seed knows them (gotchas/seed-older-than-intrinsics.md, bench/results/simd-survey-2026-11-06.md).
- std (perf): `equal_fold` (Str and Bytes), the HTTP header name compare and `to_lower`/`to_upper`'s fast path step 8 bytes at a time while the text is ASCII (equal_fold on 4 KiB 0.185 of the old wall on linux/arm64, 0.165 of Go's), and html `escape_string` scans 8 bytes a step (0.943).
- native (perf): Str and Bytes `==` (over 16 bytes) and `<` on linux compare 32 bytes a step in the runtime's own memcmp (0.73 of the old wall on linux/arm64), and a one byte `find` and the ASCII run of UTF-8 validation test 32 bytes a step (0.74 and 0.60); bench/results/simd-survey-2026-11-06.md, std/changes/prelude.md.
- native (perf): a Mutex.with body that maps, filters or folds a collection with a closure literal no longer counts as cancelable because of the walk: prune_unwind takes the literal's own cancel bit for a prelude walk (List map, filter, filter_map, find, any, all, fold, sort_by, group_by; Map and Set map, filter, any, all), as it already did for a literal called in place, so such a body hands back a zero on a fault instead of keeping the value it was given, and its first write no longer copies that value. A walk given a function value still counts as a cancellation point.
- xo build (perf, linux): a warm build no longer copies its part objects into the build's directory: Xo's ELF linker reads the cached parts from memory, and std's sums memo and the borrow inference's record are stored only when they change. A warm build of an unchanged hello wrote 3.7 MB to the cache every time (linux/arm64, 2026-11-06); darwin still writes the objects, which its debug map names. internal/arm64 TestWarmBuildWritesLittle.
- fix (darwin debugging): in a separately compiled build (the default once std's variants are cached, decision 0388), lldb no longer shows another address's bytes for a string literal held in a variable: the address went into the location only where xo writes the DWARF itself, and the debug map of decision 0401 relocates it as the function's, as dsymutil does after a cc link. Such a variable now shows no bytes there, as with cc, and dsymutil's dSYM verifies. std's cached variants rebuild once (STD_CACHE_VERSION 2). internal/arm64 TestDebugTypes and TestDebugVars macho-sep.
- native runtime (perf): a large block that grows (a List or Str past 1 MiB) reuses the mapping its last growth made: the large block cache's fit test took four times the request unrounded, while growth maps four times rounded up to 64 KiB, so a growth past 1 MiB missed every round, mapped a new block and cached the old one; on linux/amd64, where decision 0492 keeps a wanted size's pages, the cache filled with 16 resident 4 MiB mappings. micro13 json10kx20 on linux/amd64: max RSS 45,352 to 12,092 KB (Go 13.9 MB), wall 0.94; linux/arm64 within noise (wall 0.897, max RSS 1.042). gotchas/large-cache-fit-refuses-own-growth.md.

## v0.41.0 (2026-11-06)

- perf (build memory): the SSA builder lets go of each lazily parsed function body's tree once it built the body (Checker.unparse_body), and the checker no longer keeps the trees of bodies it checks after the flow pass: a cold build of s3 and dynamodb peaks at 932 MB instead of 1,108 (--ab 0.842, wall 0.989, linux/arm64); output identical (scripts/identity, 75 programs); xo's self build within noise. `XO_FE_STATS=1` prints `fe unparsed N`.
- xo check: a `${...}` of a one line string that opens a block and closes on a later line (a closure spanning lines) is one XO0156 at the `${`, saying the interpolation spans lines and to bind the value with `let` first; the lexer then goes on after the closing `}`, where it gave five errors ending at the closing brace (aws-19's report).
- xo check: an enum variant field written as a bare type (`Create(Str)`, the positional form of Rust and Swift) says the field needs a name, `(value: Str)`, with a fix that adds `value: `, and that a one field variant is still constructed positionally (core 2.3); it read "field name `Str` must be snake_case" (aws-19's report).
- xo check: a type mismatch (XO0401) whose two types print the same, such as a module's own `struct Conn` against the prelude's `Conn`, names each program module's type with its module path (expected `example.com/amqp.Conn`, found `Conn`) and adds a note at the declaration, saying when it hides the prelude's type of that name; it read "expected `Conn`, found `Conn`".
- xo check (decision 0523, owner 2026-11-06): the native backends' support check (XO1201, what they cannot build yet) now runs by default on the named directories' modules, every function, a library's too, so `xo check DIR` reports what a native build would refuse; a walk (`DIR/...`) runs it only with `--support` (about 10 times the plain check on a large workspace), `--support=false` skips it. A `use go` program now fails plain `xo check` (XO1201), as its native build does; `--backend=go` checks it by the Go backend's rules.
- std/amqp (decision 0521): `Sender.send` takes `message_format` (Service Bus batches), `ReceiverOptions.credit: 0` with `Receiver.issue_credit` and `Receiver.drain` (manual credit), `ReceiverSettleMode.Second` makes `accept`, `reject`, `release` and `modify` wait for the peer's settlement and report a refusal, `modify` takes annotations, and `remote_attach()` returns the peer's Attach. A FakeNet read is woken by its read deadline, so a timed `receive` on an empty queue times out in the test world instead of faulting XO-F001.
- std/sql (perf, decision 0528): the memory driver indexes each UNIQUE INT and TEXT column (SERIAL ids too), so a WHERE of `col = value` (or an AND with one) on it reads one row and the UNIQUE check is one lookup, and INSERT, UPDATE and DELETE check everything first and then change the table in place instead of copying it; results, order and errors are the scan's. On the Mac, 100,000 INSERTs took 31.7 s of CPU before and 0.17 s after. On linux/arm64 (bench/perf/sqlmem, 20,000 statements on 10,000 rows): a lookup by UNIQUE column 0.002 of the time, INSERT plus DELETE 0.003; under the notes service's saturation load 1.58 times the requests per second (bench/results/sqlmem-0528-2026-11-06.md). A call through a closure below a Mutex.with body made it cancelable and copy its value on every write (gotchas/with-body-cancelable-through-closure-call.md) (Xo Lang 2, 2026-11-05).
- feature (std/cbor, decision 0527): `derive Cbor` and `cbor.marshal[T]`, `cbor.unmarshal[T]`, `cbor.unmarshal_prefix[T]` with fxamacker/cbor v2 rules (cbor "key,omitempty,keyasint,toarray" tags; Str, Int, Float, Bool, Bytes, Time, Duration, cbor.Value, Option, List, Map[Str, V], nested structs), 2,000 typed cases agree with the oracle. Breaking: `CborErr` has a new `Type(msg)` variant, so an exhaustive `match` on it needs an arm. Enums and `derive Cbor(case:)` follow later.
- xo lsp (perf, decision 0526): the editor's checks go through the module check cache that `xo check` uses: a dependency module with no open text and an entry is replayed instead of checked, a module with an open text is checked in full and never stored. compiler/ssa/build.xo open on the Mac: first diagnostics 537-758 to 355-399 ms, diagnostics after an edit 770-809 to 583-613 ms, RSS 1.64 to 1.51 GB. XO_CHK_CACHE=off turns it off (Xo Lang 4, 2026-11-05).
- profiling: a CPU profile (XO_PROF=cpu, `xo run --profile`, `xo test --profile`) holds 262,144 samples instead of 32,768, and one that still fills its ring says PROFILE INCOMPLETE, with the share of samples lost and the XO_PROF_HZ that would keep them all, in the runtime's exit note (also under XO_PROF_QUIET), on `xo prof`'s stderr and in the .txt summary; a 1000 Hz profile of a cold self build had kept 32,768 of 280,244 samples and overstated a pass's share, with only "247476 lost" at the end of the summary's first line (Xo Lang 1, 2026-11-05; gotchas/cpu-profile-ring-drops-samples.md).
- xo build (perf): a warm build with XO_CHK_CACHE=auto (the default) no longer checks the program a second time when a skipped dependency module's body built from source (one with a closure, a generic) reads an inferred function of its own module: the module's entry, written while decision 0517 checked its bodies lazily, listed that body alone, so the build met an unchecked read and fell back; the check now takes the bodies such a body reads first. A warm compiler/ edit through xobuild on linux/arm64 host 1: 9.6 to 9.9 s to 7.0 to 7.4 s build, one check pass (gotchas/module-check-cache-skips-whole-program-passes.md; Xo Lang 4, 2026-11-05).
- tests: internal/selfhost/testdata/wasm_unsupported.txt lists WASI limits, each line `NAME # TARGETS # AREA: REASON` (`wasip1` for the 66 network goldens preview 1 has no sockets for, `wasip1 wasip2` for the 21 that need processes, file modes, a working directory or C); TestSelfhostWasm and TestWasmCommandGoldens each expect to fail exactly the lines naming their target, report them as WASI limits, and fail on a malformed line, and TestSelfhostWasm now also fails when a golden listed for wasip1 passes (Xo Lang 1, 2026-11-05).
- xo lsp, xo refs: references no longer copy the checked tables per identifier: the session resolved each identifier on a copy of its resolution tables (the whole checker) and wrote it back, and references resolves every identifier of every open file; it now resolves in place, as do completion items and `xo dev edges`. A references request on compiler/ssa/build.xo takes 142 to 148 ms on the Mac, from 622 to 733 ms (Xo Lang 4, 2026-11-05).
- compiler speed: insert_rc finds a leaf it has seen before by a pair of path numbers instead of building and hashing the joined path string (Rc pcat, pfield, lpids), borrow inference skips a function with no borrowed parameter left, cancel resumes after a cancelled retain instead of rebuilding and rescanning the block, and liveness, touches, edge_need and borrow inference read an edge's argument leaves in place instead of a new list per edge; a cold build of xo on linux/arm64: wall 0.972x, CPU 0.956x, peak RSS 0.970x of before (ab-host self, 3 rounds; the first change alone 0.970x, 0.961x, 0.966x), output identical (scripts/identity, linux/arm64) (Xo Lang 1, 2026-11-05).
- native backends: `Mutex.with` takes a function value with a `var` parameter that is not a closure literal (a named function, a closure held in a local); it said XO1201. A catching wrapper calls the value, so an `Err` leaves the guarded value unchanged and a fault poisons the mutex, as with a literal. Golden mutex_with_fn_value (Xo Lang 1, 2026-11-05).
- xo serve (decision 0283 stage 1): a running server answers `xo def`, `refs`, `type`, `symbols` and `doc` inside a module as it answers check and query, from its cache until a file under the module root or std changes (compiler/ lookups 0.20 to 0.74 s cold, 0.00 s served, server 16 MB). Fixed: a cached check stamped only the checked directories, so `xo check compiler/xo` kept answering its old result after an edit to compiler/ssa; it now stamps each directory's module root and std.
- native backends: a function value with `var` parameters (`fn(var S, Int) -> Int`: a named function passed as a value, a closure with `var` parameters stored in a variable or parameter, one that fails with `?`) now builds and runs; it said XO1201 (not available on the native backends) where the Go backend ran it. The call copies each `var` argument in and back out, the same as a direct call; `Map.update` takes such a value as well as a closure literal (`Mutex.with` still needs a literal). Golden fn_value_var_param on arm64, LLVM and Go (Xo Lang 1, 2026-11-05, input from Xo Lang 3).
- feature (debug): `/debug/sched` of `debug.router` reports `timers_pending N`, the event loop's timers (sleeping tasks, read and write deadlines, select and scope timeouts), on the native backends, so a soak sees a timer leak while the program runs (decision 0520).
- toolchain (perf): a build that assembles with cc (a cc link: xobuild on Linux, a `use c` program) reuses its unchanged parts' objects again: their cache keys named the .s files in the build's random work directory, so no object was ever reused; a warm compiler edit through xobuild on linux/arm64 went from 15.9 to about 10 s (assembling 9.2 to 3.2 s; gotchas/cc-object-key-random-dir.md). A part whose object the back-end cache holds is not assembled or written out (its key is the part's back-end cache key), and the link reads that object's weak runtime references itself (the first landing dropped them on darwin, and ld rejected the reused objects).
- xobuild: an edit built with XO_PROF set no longer builds a second time, cold: the seed's distance from HEAD was read from `xo version --json` together with standard error, where XO_PROF's exit note broke the JSON (gotchas/xobuild-xo-prof-second-build.md).
- Go backend: a std method with a `var` receiver in a module the Go backend compiles from its native implementation (std/go_compiled.txt, decision 0312) now routes to the implementation's `connection_send(var c: Connection, ...)` style free function, passing the receiver's address; stdgen wrote an undefined `(*Amqp_Connection).M_send` into std_sigs, and a program build said there was no route (Xo Lang 3, 2026-11-05, std/amqp). The free function's first parameter must be `var`; otherwise the error now says so.
- feature (debug): `/debug/sched` of `debug.router` reports `fds_open N`, the program's open file descriptors (Linux /proc/self/fd, macOS /dev/fd), on the native backends, so a soak sees a descriptor leak while the program runs (decision 0520).
- feature (runtime): `XO_CRASH_FILE=PATH` appends a native program's hardware fault report and uncaught fault report (with its traceback) to PATH as well as standard error, on Linux and macOS (decision 0520), so a soak or chaos run keeps them; like Go's debug.SetCrashOutput.
- perf (heap): native programs hold 2 and 4 KiB buffers in 1.27 times their size instead of 2.01, and sizes between 1 and 8 KiB in 1.03 to 1.06 times instead of up to 1.41: four size classes a doubling from 1 KiB to 8 KiB (decision 0506 stage B). xo's own build's max RSS is 0.986 of before (xo bench --ab self, linux/arm64, 5 rounds, 4 of them loaded by other jobs).
- closures (decision 0522, accepted by the owner 2026-11-05): a value whose type differs from the expected one only in effect arguments (`Request[env]` passed as `Request[fx]`, a `List[Provider[env]]` given to a function taking `List[Provider[fx]]`) no longer fails the native backends with XO1201 "converting `Request[env]` to `Request[fx]`": effects have no run time form, so the lowered type is one. Diagnostics teach the threaded form: XO0701 on an omitted effect argument names `fn f[fx: Effects](x: T[fx]) uses (..., fx)`; XO0702 on an unknown effect variable says to declare it after the function's name (and no longer offers the machine fix `gx` to `go` for a two letter name); XO0202 in a closure names `.map_err(...)`; XO0401 on `map` over a failing closure says it returns a `Result`; XO0502 names returning the value, `for` and `fold`. Guide: knowledgebase/guides/effectful-closures.md.
- wasm (decision 0519 steps 1 and 2, accepted by the owner 2026-11-05): a function value or closure whose parameter or result is a value of more than 256 leaves (a large struct or enum) is now called by memory, as a direct call already was: the caller copies a wide argument to a shadow stack slot before the call and reserves the result's home, and the callee takes an i32 address, decided by the type alone so both sides of an indirect call agree. frame_large_value and rc_large_offsets now build and run on wasip1 and wasip2 (both off wasm_unsupported.txt); golden wide_value_indirect.
- `xo check --support` (decision 0523): lowers every function of the checked modules, a library's and ones main does not reach included, so their XO1201 shows at check time; in a workspace check only the named modules and those a walk (`DIR/...`) finds, `--support-all` every module. Fixed: `xo check --support` of a large workspace no longer holds every module in one checker (aws's 438 modules passed 18 GB), and the per member check no longer reports false XO1201 "the name `x` here" for a shared module's bodies. Making the support check `xo check`'s default is proposed to the owner (decision 0523).
- fix (check): a type with an effect parameter now implements an interface with one when the arguments agree: `ProcProvider[env]` used as `Provider[env]`, where both methods declare `uses (clock, fx)`, was XO0701 "performs `fx`", since neither side's effect argument was substituted before the method's effects were compared (decision 0522). An implementation whose effects exceed the interface's argument is still refused, and the message no longer reads "but `T.m`, but performs". Test: errorcheck effect_iface_param.
- diagnostics: an XO0701 on a function that must declare an effect also names, in one note, the callers with declared effects that will need it once it does (walking up through callers whose effects are inferred, at most 12), so one round of edits fixes the chain instead of one `xo check` per level (owner-approved survey follow-up, 2026-11-05).
- diagnostics (owner-approved survey follow-ups, 2026-11-05, 1546db5f1): a syntax error in a lazily parsed dependency body (XO_DEP_LAZY=1) is reported at its file and line and fails the build, the same on a cold build and on warm caches; it was a compiler fault. An XO1201 with no position no longer prints ahead of the check errors it follows from. `embed(...)` outside a const initializer says where embed is allowed and how to write it. `parse_int`, `parseInt` and `atoi` (and the float forms) point to `Int.parse` and `Float.parse`, with a fix. A missing method on a capability that its test fake has (`Net` and `handle`) points to `testing.FakeNet`. An unknown field or method with no close name lists what the type has, or the number types that have it.
- perf (toolchain): a one-line compiler edit rebuilds xo with `go run ./scripts/xobuild` in 10.7 to 13.7 s on the Mac instead of 49 to 65 s, when every edit rebuilt cold. xobuild builds with the newest clean build of an ancestor commit (a stable builder, whose caches stay warm) before the checkout's earlier bin/xo, builds HEAD once in a temporary worktree when no clean build is within 50 commits of it, and skips the precheck and seed smoke for that builder; the front end cache keys only the root module's bodies on the build stamps; a stamped build checks its root module in full instead of dropping its first pass. `XO_XOBUILD_TIMES=1` prints xobuild's step times and the build's phase times and cache counts. bench/results/edit-loop-2026-11-05.md, gotchas/xobuild-edit-rebuilds-cold.md.
- perf (build memory): a build gives the program's checked function bodies their source spans back before the SSA build (Checker.unparse_bodies) and parses each again as it is built, then lets it go, so the program's syntax trees are not all alive through fe.build; the module scans for os.tasks and with_budget run once before and skip files that do not spell those names. A cold build of s3 and dynamodb peaks at 822 MB instead of 932 (--ab 0.882, wall within noise; with the previous step, 1,108 to 822 MB); xo's self build, whose peak is later, pays wall 1.007. `XO_KEEP_TREES=1` keeps the trees (decision 0448 addendum). Output identical (scripts/identity, 75 programs).

- fix (http): a native HTTP server's responses written after a stop request carry `Connection: close`, as net/http's after Shutdown (it already closed the connection after them). The stop golden http_stop_keepalive is now the template for testing a server's stop: idle kept-alive connections, a slow client and a request in flight (agent-tools.md "Testing a server's stop").
- cli: `xo run DIR/main.xo` runs the program of DIR (every file of the module) instead of stopping with a usage error that told you to type `xo run DIR` (owner, 2026-11-05). spec/core.md "xo run".
- fix (http): a native HTTP server (arm64, amd64, LLVM backends) no longer hangs on SIGTERM or a stop request when a kept-alive connection answered a request in the 20 ms before the stop; it hung in 0.36.0 to 0.40.0. Test: golden http_stop_keepalive. std/changes/http.md, gotchas/park-after-stop-check-then-act.md.
- change (build): decision 0517 is the default: `xo build` and `xo run` check a dependency's function bodies only as they reach them, so a type error in a dependency function the program never calls no longer fails the build (`xo check`, `xo test` and `xo vet` of the dependency, and `xo get`, still report it). XO_DEP_LAZY=0 checks every body. s3 + dynamodb on linux/arm64: peak RSS 932 to 631 MB, cold 4.44 to 4.01 s.
- feature (build, opt in): XO_DEP_LAZY=1 checks a dependency's function bodies only as `xo build` or `xo run` reaches them (decision 0517, accepted; the default after this lands and is measured): a type error in a dependency function the program never calls no longer fails the build, `xo check`, `xo test` and `xo vet` of the dependency stay complete, and a dependency's non-pub Display and Debug methods are checked with its declarations so their inferred effects reach callers (XO0701). s3 + dynamodb on linux/arm64: peak RSS 932 to 631 MB, cold 4.44 to 4.01 s.
- feature (modules): `xo get` checks each newly required module version in full once (`xo check` of it, offline, recorded in the module cache per version and xo) and prints a warning with its first errors; the requirement is still added. Decision 0517, the owner's choice (b): a build will check a dependency's bodies only as it reaches them. XO_GET_CHECK=0 skips it.
- perf (build): a cold build is no longer slowed by the background build of std's variants it starts: the background child now waits until the build has ended (or a minute, for an `xo run` whose program keeps going). s3 + dynamodb on linux/arm64, cold: 4.50 to 4.56 s, was 5.22 to 5.36 s (5 runs each); std's stores and the warm caches are ready about 20 s after the build, and the first edit stays 0.36 s.
- perf (build): the first edit after a cold build is warm: the background build of std's variants then builds the program once more (niced, its output thrown away), filling std's record and the front end, module check, function and part caches. On s3 + dynamodb (linux/arm64) the first edit takes 0.34 s, was 1.17 s. XO_STD_BG_WARM=0 turns it off.
- perf (build): the second build after a cold one (the first that loads std's record) reuses the front end and module check caches of the build before it: their keys hashed std's modules in load order, which differs when std comes from its record. On s3 + dynamodb the second edit takes 0.33 s, was 0.58 s. Existing cache entries miss once.

## v0.40.0 (2026-11-05)

- perf (native, macOS): decision 0518: a worker that finds a tiny task while it is the only one awake still wakes one more, so scopes of tiny tasks (bench/perf/conc spawn) run at 0.39.0's speed again on darwin/arm64 (0.881 of main, CPU 0.56), keeping decision 0514's spawn100k gain on both Macs.
- fix (build): a program that calls another module's non-`pub` Display, Debug or Error method (decision 0496 (c)) no longer checks those modules again on every warm build: the module check cache fell back each time, since the methods' effects are inferred from their bodies and read across modules. Their module's cache entry now checks them eagerly. Found by TestModuleCheckAuto (iface_method_cross_module).
- std/yaml: `Time` and `time.Civil` fields (a timestamp as its instant, or with its offset); equal to yaml.v3 on 32 documents.
- fix (--race, LLVM backend): a program function's call of a runtime function is no longer marked alwaysinline under --race: LLVM inlined it over the sanitize attributes and its optimizer dropped the runtime loads' !nosanitize, so http_h2_config reported hconn.tls_ops_set's table as a race (darwin, up to 13 runs in 24). Test TestRaceRuntimeCallsNotForced; gotcha race-inlined-runtime-instrumented.md. Also native http: srvh2c.table frees a losing table at its prefix (std/changes/http.md).
- std/yaml: `yaml.Node` fields in `derive Yaml` structs (the node of the key, as yaml.v3).
- std/yaml: `yaml.Node` has `head_comment`, `line_comment` and `foot_comment` (parse and parse_all fill them, encode_node writes them, as yaml.v3; 466 documents compared).
- fix (compiler): a std struct that holds itself through an Option (or any value type) is boxed as a program's own struct is: std/yaml's `Node { alias: Node? }` built std's store with a stack overflow in the native backend's debug info or a fault in its variant code, and a program using it failed the same way. The SSA builder's check for a field that reaches its own struct skipped every std struct (gotchas/recursive-option-struct-debug.md).
- fix (miscompile, every backend): two program modules' types with one name (`a.Provider`, `b.Provider`) boxed into interfaces no longer share a type number and show thunk: native failed with XO1510 and LLVM ran wrong (another type's field, Debug text, or a crash, as aws's credentials.Cache beside an app's Cache; aws xo-issues 15, also in 0.39.0). Interface type numbers, xo.show, generic instance keys and frame argument helpers name such a type by its module path. Golden iface_same_name_types; gotcha iface-instance-keyed-by-short-type-name.md.
- std/yaml: `yaml.to_json` (the first document as JSON text, as yaml.v3 into an any and encoding/json).
- std/yaml: `yaml.encode_node` writes a Node tree as yaml.v3 does (295 documents compared).
- std/yaml: `yaml.parse` and `yaml.parse_all` give yaml.v3-equal Node trees (kind, tag, style, value, anchor, line, column, alias; 442 documents); the internal module std/yamlcodec is merged into std/yaml.
- --race: two tasks that fault one after the other on one worker are no longer reported as a data race on the fault unwinder's per-thread scratch (lazy_const_cycle_tasks, linux, 23 runs in 24): its memset and memcpy, which ThreadSanitizer intercepts, run with writes ignored (unwind.xo zero_regs, scratch_copy). std/changes/prelude.md, gotchas/tsan-fiber-switch-sync.md.
- perf (build): after a cold cache, separate compilation starts once one background build ends, not about 15 builds later: the background build of std's prebuilt variants makes both concurrency variants, where each launch made only the one that missed. An s3 and dynamodb program's one-line edits went from about 1 s and 650 MB to 0.3 s and 390 MB that much sooner (gotchas/sepcomp-one-variant-per-launch.md). On linux/arm64 (host 1, 2 runs each), the third edit after a cold cache took 0.30 s, 396 MB with the change and 0.79 to 1.09 s, 655 MB without; both variants were stored 16 s after the cold build, where before the second was still missing after 180 s; cold builds unchanged (5.25 to 5.45 s both).
- --race (LLVM backend, the darwin and linux default): runtime code that xo's inliner copied into a program function is no longer instrumented, as on the arm64 backend. Its loads, stores and atomics get `!nosanitize`, so the runtime's own accesses are not reported as the program's races (http_h2_config: hconn's TLS ops table; websocket_tls_deadline: pool.held). Test: internal/llvm TestRaceRuntimeInlinedUnchecked. Gotcha race-inlined-runtime-instrumented.md.
- native runtime: an HTTP/2 server with settings and a response with trailers no longer free their runtime blocks 8 bytes off (hserve.xo released rt.heap_large's address, not its prefix): a normal build silently corrupted a free list, and a `--race` build stopped on TSan's allocator CHECK in http_h2_config, http_trailers and http_server_limits (the 2026-11-05 race stress). `rt.heap_release` of an address that is no block's prefix now ends the program with status 70 and "not a block's prefix". std/changes/http.md, prelude.md.
- native (arm64, separate compilation): a program no longer fails to link with a duplicate `_xo_f_zero__val_...` symbol (aws issue 12: an S3 program, `_xo_f_zero__val_2enative_2ehttp_2eRequest`) when its first build after std's variants were cached emitted its own copy of a fault exit's shared zero value: zero_val.T is now weak in std's object and the program's, as zero.T already was. Workaround on 0.39.0: `XO_BACKEND_CACHE=off`, or build again. Test: internal/arm64 TestSepcompZeroValWeak.
- fix (native arm64): programs with large values build. The reference counting helpers of a box holding a value of 520 words or more no longer fail in the assembler (`sub sp, sp, #5280`, aws issue 14: wafv2), nor a value of about 2,050 words as "reference counting of ... (too many words)" (aws issue 13: mediaconvert's Output); == on a struct of 254 words or more, a function calling with a value of 3,600 words or more ("frame of F too large"), and a list of elements over 4,095 words build too. Each limit has a golden just past it (rc_large_offsets, rc_large_box_frame, eq_large_struct, frame_large_value) that failed on main. Present in 0.39.0 and earlier; LLVM was not affected.
- std/yaml: Duration (Go duration strings, written as Duration.String) and Bytes (a sequence of ints, as yaml.v3's []byte) fields; equal to yaml.v3 on 50 documents and 5 encodings.
- xo query callers (decision 0515): callers of a package more than 32 workspace packages import are found one importer at a time from a shared base, so the peak is one importer's closure, not all of them; callers are now listed in file and position order.
- xo query, xo def, xo doc, xo test (decision 0515): a query checks what its question needs, not the whole workspace: `type`, `effects`, `holes` and `def --dir` the asked module and its imports, `api`/`imports`/`deps DIR` that directory, `callers` the packages that import the target, and `def NAME`, `xo def NAME` and `xo doc NAME` at a root the packages that may declare NAME. In the aws SDK (474 modules, linux/arm64): `query type` on an s3 file stopped at the 30 GB memory budget and now takes 282 MB, 0.22 s; `xo def payload_hash` 6.47 GB, 9 s to 35 MB, 0.53 s; `query callers` of service/s3.new 6.5 GB to 738 MB. `xo test ./...` of a workspace of 8 members or more runs one child per member: aws's 874 tests pass in 3 min 15 s cold at a 3.95 GB peak, where one program stopped at 30 GB. Output changes: `xo def`, `xo doc` and `query def` list several declarations in file and position order, and a short name ambiguous only across the whole workspace (aws `callers s3.new --dir=service/s3`) now answers for the `--dir`'s module instead of failing.
- xo check (decision 0511): `xo check DIR` in a workspace checks DIR's module and the workspace modules it imports, not every module of the workspace; the workspace's own directory, or a walk of it, still checks them all. A walk below the workspace's directory (`codegen/...`) takes the modules under it. In the aws SDK (474 modules) a one-service check went from past 18 GB to about 1 GB (service/s3: 1,027 MB on linux/arm64).
- xo check (decision 0513): a whole-workspace check of 8 members or more checks each member from a copy of a shared base (the packages two or more members import), so its peak is the largest member's closure: `xo check ./...` of the aws SDK takes 49.5 s at 3.7 GB on linux/arm64, where one checker stopped at the 30 GB memory budget; diagnostics are the same.
- std/yaml: `decode[T](text, strict: true)` (yaml.v3's KnownFields), `decode_all[T]` and `encode_all[T]` (a stream of documents); equal to yaml.v3 on the corpus.
- std/yaml: `yaml ",inline"` fields (a struct deriving Yaml read and written in the enclosing mapping) and `as "-"` skipped fields, as yaml.v3's struct tags; the same values, errors and bytes as yaml.v3 on the corpus.
- std/yaml (decision 0512, spec/std.md 63): `derive Yaml` and `yaml.decode[T]` / `yaml.encode_value[T]`, a port of gopkg.in/yaml.v3 v3.0.1's decoder and emitter: the same values, error texts and `Marshal` bytes (442 corpus documents, 8,000 fuzz documents against yaml.v3), `omitempty` and `flow` fields, indent 4 or 2, merge keys, aliases with yaml.v3's expansion limit; linux/arm64 against yaml.v3 decode 0.62, encode 0.604 (bench/results/yaml-2026-11-05.md). Not yet: `inline`, Time, Duration, Bytes, a dynamic `Node`, comments.
- fix (std/jpeg tests): the decode corpora and their generators match the new `JpegErr.Encode` variant (tier 51 failed TestStdCorpora jpeg and jpegfuzz); std/changes/jpeg.md notes that adding a variant to the public `JpegErr` breaks a caller's exhaustive `match`.
- changed (editors): the VS Code extension moved to its own repository, xo-lang/vscode, with its history (decision 0516); it now also debugs Xo programs through `xo debug --dap` (debug type `xo`, launch and attach), finds xo on PATH before a checkout's, and checks its grammar against the newest Xo release's lexer. editors/vscode and its Go test are gone from this repository.
- perf (native, macOS): a burst of tiny tasks no longer wakes extra workers (decision 0514): micro13 spawn100k darwin/amd64 29 to 26 ms (at Go's 25 to 27), darwin/arm64 22 to 18; Linux and Windows unchanged.
- perf (std/jpeg): `jpeg.encode` skips the quantizer for coefficients that round to zero, writes each Huffman code with its value bits in one emit and indexes columns by a table per MCU; output unchanged; linux/arm64 against Go's Encode encode 1.29 to 0.83, encrgba 1.37 to 0.90 of Go's wall (bench/results/jpeg-encode-2026-11-05.md).
- perf (native and LLVM, decision 0509): a scope's `s.spawn_background` borrows its closure literal's captures as `s.spawn` does under decision 0507 (no retain when the closure is made, no release when its task ends; the scope keeps them alive past its close). 100,000 background tasks on a captured Atomic and List: wall 0.757 (0.656 to 0.84) on linux/arm64, CPU within noise. New golden conc_scope_bg_borrow covers background tasks that read their captures after the body ends, cancellation, early returns, and the owned cases.
- perf (native): List.map (to another element type), List.indexed, Bytes.indexed, List.group_by and List.sort_by allocate their result once at its size from 16 elements, instead of growing from an empty list; 1M Ints mapped to pairs linux/arm64 0.85, darwin/arm64 0.80 (bench/results/capacity-hints-2026-11-05.md).
- perf (native): std/deque's ring is allocated once at its size, in `deque.new(cap)` and when it grows; it was built by pushing onto an empty list, so each grew through about log2(size) copies. 200,000 push_back from new(0): linux/arm64 0.614, darwin/arm64 0.844; from new(200_000): 0.741, 0.765 (bench/results/capacity-hints-2026-11-05.md, which also lists every capacity hint and whether each backend honors it).
- perf (native): `Buf[T].with_capacity(n)` reserves room for n elements, as `List.with_capacity` does (decision 0170); it evaluated n and dropped it, so the buffer grew from empty by copying. micro13 sort1M work_ms linux/amd64 65 to 61 (0.938), darwin/amd64 75 to 73 (0.973), now at or ahead of Go 1.26.1 on both.
- fix (wasm): a program using `Atomic.add` (map_log_stress) builds for wasm again: the one step add on an Atomic that c49659a70 put in llrt's atomic.xo is now lowered on an Atomic handle too (a plain add at the object's value word, one thread running), instead of failing with "the wasm backend has `rt.slot_add` on a List[Int], an Atomic, or an address only".
- fix (native): a debug build's variable passed to a call in a caller saved register is no longer described after the call returns: its range ended after the call's result moves, so lldb's `finish` (and `xo debug`'s) showed the caller's variable as the call's result (main's `n` read 6 after `fact(n)` with n = 3); it now ends at the return address and shows unavailable there. Test TestDebugVarsAfterCall (arm64 and LLVM); gotchas/dwarf-range-past-call-result.md.
- fix (native): on linux/arm64 a CPU profile sample in an outline atomic helper (`__aarch64_cas8_acq_rel` and friends, frameless leaves with no unwind entry) now has its caller, from the link register; the profile showed the helper alone (84% of spawn100k's CPU with no caller). Test TestProfHelperCaller. std/changes/prelude.md.
- fix (native): a program run with `XO_PROF=cpu` could die with SIGSEGV in the profiler's signal handler (`cabi.on_prof`) when a sample's frame walk ran past the top of a fiber's stack into the next fiber's guard page (8 of 30 runs of a spawn heavy program at 1,000 Hz on linux/arm64; 0.39.0 too, 1 of 30); the walk now stops at the running fiber's stack end. Test TestProfSpawnStress; gotchas/prof-walk-past-fiber-stack.md, std/changes/prelude.md.
- perf (native): `Atomic[Int].add` is one fetch and add (ldadd) instead of a compare and swap loop when the operand is under 2^20 and the value within 2^62 of zero; a sum that does not fit still faults and stores nothing. micro13 spawn100k: linux/arm64 wall 0.911 and CPU 0.754 of main's, darwin/arm64 0.783 and 0.477; now 0.77 to 0.81 of Go's time on arm64 (bench/results/atomic-add-ldadd-2026-11-05.md). std/changes/prelude.md.
- perf (native): `List.sort_by` of a list nothing else holds sorts it in place, stable as before (decision 0508): 8 records 0.871 of main's wall time, 100k records within noise (1.037, 0.971 to 1.271) at 0.863 of its peak memory, on linux/arm64 (bench/perf/listmap). std/changes/prelude.md.
- feature (toolchain): `xo debug` on Windows amd64 (decision 0253 stage 6): run, attach (`-p`) and `--dap` with every command, through the system's debugging functions (CreateProcessW with DEBUG_ONLY_THIS_PROCESS by std's process launch, WaitForDebugEventEx, Read/WriteProcessMemory with FlushInstructionCache, Get/SetThreadContext, DebugActiveProcess); frames unwind by the image's .pdata (a PE has no .eh_frame); the debug information moves with ASLR's load address. On every OS, `step` into a function now stops past its prologue (where `break FUNCTION` stops), and DAP accepts Windows paths. Tests TestDebugBatch, TestDebugStep, TestDebugTasks, TestDebugDAP, TestDebugAttach, TestDebugDAPAttach, TestDebugTimeout pass on windows/amd64.
- feature (toolchain): `xo debug --timeout=DUR` bounds each wait for the program's next stop (run, continue, step, next, finish): with no stop within it the program is ended (an attached one detached and left running) and the command answers `no stop within N ms (--timeout)` (JSON stop `"timeout"`), so a batch session or an agent never waits forever. On Linux the end of a session waits at most 5 s for the killed program's threads. Test TestDebugTimeout.
- feature (toolchain): `xo debug -p PID PROG` and `attach` work on Linux (arm64 and x86_64, decision 0253 stage 6): the threads come from /proc/PID/task, each seized and stopped until no new one appears, the load address from the ELF header in memory, and quit detaches leaving the program running. Under Yama's ptrace_scope 1 (WSL, many distributions) only a descendant can be attached; the error says so. Tests TestDebugAttach and TestDebugDAPAttach run on linux/arm64.
- feature (toolchain): `xo debug` runs programs on Linux (decision 0253 stage 6): the same commands (break, run, continue, step, next, finish, backtrace, locals, print, threads, tasks, `--dap`) through ptrace, with a tracer thread making every ptrace call; arm64 and x86_64 (int3 traps, x86 register roles and call forms). Tests TestDebugBatch, TestDebugStep, TestDebugTasks, TestDebugDAP also run on linux/arm64 and linux/amd64.
- feature (toolchain): `xo debug` reads a program's tasks (decision 0253 stage 4): `tasks` lists the task tree from the runtime's own records in its memory, as `xo dump` does (what each task is blocked in and where), `task N [bt]` selects a blocked task's frames from its fiber's stack (a running task's from its thread) so `locals` and `print` read it; `xo debug -p PID PROG` attaches to a running (hung) process, finding its ASLR slide from its threads, and quit detaches leaving it running. `xo debug --dap` takes an `attach` request too (processId and program). Tests TestDebugTasks, TestDebugAttach.
- feature (toolchain): `xo debug [--batch] [--json] [-c CMD]... PROG [ARGS]` runs a native program under xo's own debugger on macOS arm64 (decision 0253 stages 2 and 3): break, run, continue, step, next, finish, locals, print, backtrace, frame, threads, quit on the live process, every thread stopped at a stop; step, next and finish by source line through inlined calls, recursion and tail calls; `xo debug --dap` serves the Debug Adapter Protocol for editors (decision 0504). Darwin builds with debug information that are not --release or -s now carry the get-task-allow entitlement in their ad hoc signature (the signature grows by 559 bytes), `xo build --entitlement=KEY` adds an entitlement, and xo itself carries com.apple.security.cs.debugger (the checkout's bin/xo, and a release's through scripts/sign-macos.sh). Spec 10.1, 11.5.
- perf (native): `List.reverse` of a list nothing else holds reverses it in place, swapping from both ends like Go's slices.Reverse (decision 0508): 0.457 of main's wall time and 0.609 of its peak memory on linux/arm64 (bench/perf/listmap reverse). std/changes/prelude.md.
- feature (native runtime, diagnostics): `XO_HEAPSTATS=waste` adds to the heap stats, per size class above 1 KiB, the allocations and the bytes asked against handed out (decision 0506's measurement: a cold self build of xo hands out 1.195 bytes per byte asked above 1 KiB). When off, the allocator's counted path tests one more word; the uncounted path is unchanged.
- perf (native): `List.map` of 256 or more elements to their own element type writes a list nothing else holds in place instead of building a new one (decision 0508); 1M Ints 0.663 of main's wall time and 0.609 of its peak memory on linux/arm64, 32 element lists within noise. compiler/cli's internal modules.Change type is now called ModChange so the 0.39 seed, which lacks the type_text fix, still builds xo. std/changes/prelude.md.
- fix (native and LLVM): two modules that each declare a struct of one name (`Change`) and each make an Option of a function over it, or a generic struct holding one, no longer share one type: the second module's build failed with XO1201 "converting b.Change to a.Change". The builder named a function type without the struct's module. Present since the native backends had type_text; the Go backend was not affected. Regression golden fn_type_same_name_structs; gotchas/fn-type-name-drops-module.md.
- fix (wasm): a `task.isolate` that caught the fault of a scope's foreground child, while the scope's body was blocked (a sleep, an await) and so unwinding from the cancel, no longer leaves the task unwinding: its next sleep or other suspension ended main, and the program exited 0 without its remaining output. The catch now clears the unwinding as the native runtime's does. gotchas/wasm-fault-catch-left-unwinding.md.
- test: conc_scope_bg_outlive checks core 7.1's "no task outlives its scope" for background tasks on every way a scope closes (completes, return, break, `?`, a failed child, faults in the body and a child, s.cancel(), an outer cancel's unwind), on every backend.
- perf (native): a list literal of more than about 1,000 heap elements no longer gets decision 0488's ShareIn check on each later push: the walk that proves the list was made in the function stopped after 1,000 steps, so std json's test constant GO_CASES (4,118 string pairs) carried 4,118 checks and 3,088 extra grow calls, and compiling the json tests took 1.13 times the instructions of 0.38.1 on the Mac. The answer is now remembered per value, with no step limit.
- perf (LLVM, decision 0500): a large `var` argument that is a field of a value held in a `var` parameter's memory, or a taken list element, is passed at its address there instead of copied to a stack slot and back, and a fault's cleanup releases such a field in place: tlsio.put 7,480 to 684 bytes, the fetch client 16,512 bytes smaller on darwin/arm64. Goldens field_homes, list_elem_homes.
- perf (native, decision 0498): a `var` argument that is a large list element (`tls12.send(c.cl12[0], data)`) is passed at its slot in the list instead of copied out to the frame and back: tlsio.put 2,384 to 944 bytes, the fetch client 16,511 bytes smaller on darwin/arm64. Golden list_elem_homes (a fault mid-update, a kept copy, a list in a field, a local list).

- perf (native and LLVM, decision 0507): a closure literal passed to its own scope's `s.spawn` borrows its captures of `let`s and non-`var` parameters declared before the scope: no retain when the closure is made and no release when its task ends, the scope keeping each alive past its join (a share after each close). bench/perf/micro13 spawn100k (100,000 tasks on one captured Atomic) wall 0.814 (0.744 to 0.975) on linux/arm64, CPU within noise. New golden conc_scope_borrow covers each case the rule leaves owned.
- changed (prelude, decision 0503, owner 2026-11-04): `Duration.seconds()` is Go's `Duration.Seconds` to the bit (whole seconds plus the rest over 1e9) on every backend, instead of one division, which rounded differently in the last bit for some durations past one second (about 2 in a million random durations under 1000 h). A program printing `seconds()` at full precision can see a different last digit. std/rate drops its private copy of Go's formula. Golden duration_seconds_go (Go's bits), std/changes/prelude.md.
- perf (native): `List.sort` of a list nothing else holds (a temporary such as `xs.freeze().sort()`, or a binding not read again) sorts that list's own array instead of a copy; micro13 sort1M_copy's peak memory 0.59 of main's on darwin/arm64, i7 laptop 78 to 75 ms (Go 75). std/changes/prelude.md, bench/results/sort1M-in-place-2026-11-04.md.
- perf (native): `List[Int].sort_in_place` runs the pdqsort of `sort` in the receiver's own array instead of the stable merge with a compare closure (0.681 of the old wall time for 1M Ints on linux/amd64). bench/perf/micro13's sort1M now sorts in place, the work of Go's slices.Sort, and its old `sort()` form stays as sort1M_copy for one release-vs-Go report. std/changes/prelude.md, bench/results/sort1M-in-place-2026-11-04.md.
- perf (std/log): a record's JSON keys are put in order by insertion, not `sort_by` with a closure; same output. std/changes/log.md.
- perf (native, Linux): an accepted or dialed TCP connection's socket is made nonblocking and close on exec by accept4 or socket (SOCK_NONBLOCK|SOCK_CLOEXEC), as Go's are, not by three fcntl calls after it; std/smtp send 0.949 of main's wall time on linux/arm64, tcpping and httpsession within noise. std/changes/prelude.md.
- fix (native and LLVM): a program type named like a runtime handle the compiler names bare (Select, Scope, Listener, Conn) no longer takes that handle's place: a program with its own `Select` type and a `select` (or std code that selects, such as http.PipeWriter.write) failed to build with "the runtime call rt.select_new returns a Select" (aws's DynamoDB `enum Select`). Present since `select` came to the native backends; it only ever failed the build. Regression test internal/arm64 TestProgramTypeNamedLikeRuntimeHandle; gotchas/program-type-named-like-runtime-handle.md.
- fix (std/http): `Client.open` of a request with a body source (`http.pipe`) is full duplex under the fake net, so a duplex test no longer deadlocks without `--real`. std/changes/http.md, spec/std.md 8.1.
- fix (std/http): a request to an IPv6 literal host (`http://[::1]:PORT/`) keeps the brackets in the URL text the client rebuilds, instead of failing with `invalid URL`. std/changes/http.md.
- feature (std/metrics, decision 0501): Counter, Gauge, Histogram and Summary `child(values)`, a held series with `inc`/`add`/`set`/`observe` and no lookup per call. std/changes/metrics.md, spec/std.md.
- perf (prelude, native): `Str.repeat` and `Bytes.repeat` fill as Go's `strings.Repeat` and `bytes.Repeat` do (one copy, then the filled prefix doubled in chunks of about 8 KiB) instead of one copy per repetition: 160 MB of a one byte pattern 354 to 4.0 ms (Go 3.0), a three byte one to 150 MB 113 to 4.1 ms (Go 2.5), on linux/arm64; `xo bench --ab` of bench/perf/repeat byte1 (10 rounds of both) 7205 to 87.9 ms (B/A 0.012, 0.012 to 0.014), byte100 within noise. Golden repeat_fill (pattern lengths around the chunk size, against the copies appended one by one), twin bench/perf/repeat. std/changes/prelude.md.
- fix (std/debug, native): `debug.mem_trim()` gives memory back on Linux and from every thread (decision 0505). On Linux it now advises the free size class blocks of 16 KiB and over and unmaps cached large blocks of 1 MiB and over (it did nothing there before); on every OS it reaches each worker thread's heap and the central lists, not only the calling thread's, and before a first spawn the heap the allocator really uses. 160 MB of freed 16 KiB blocks: 324 MB resident after the trim before, 4 MB now (Go 8). The call may wait up to about 20 ms for idle workers; a busy worker trims at its next switch. std/changes/debug.md, gotchas/trim-misses-other-heap-records.md.
- fix (xo run --watch): a comment-only edit no longer restarts the program. Each build recorded every source's sha256 and a build ID over them in the binary's build information (decision 0354), so any edit changed the binary the watch compares; the watch's builds now pass the hidden `--binfo-stable`, which records `-` for each source and leaves them out of the ID, so the binary depends only on what the sources compile to. A comment that moves lines still changes the line tables and restarts. Chosen over comparing a digest of the code sections: on darwin the code signature hashes every page, the build information's too, so a digest would have to parse Mach-O and ELF and skip both the blob and the signature. cmd/xo TestRunWatch has the comment edit; spec/core.md 13 (xo run), `xo help run`.
- perf (native runtime): a worker back from its wait in the network poller runs the fibers it readied without waking another worker when at most one other fiber waits on a descriptor (decision 0502): a request and reply between two fibers in one program no longer costs a futex wake and sleep per turn around; a server with other connections waiting keeps a worker in the poller as before. linux/arm64 `--ab`: bench/perf/tcpping handshake 0.93 of Go's twin (from 1.54), connect 0.78 of main, std/smtp send 0.53 of main (0.71 of Go); pingpong, httpsession, micro13 spawn100k and the bench/perf/jitter HTTP rows unchanged. std/changes/prelude.md.
- feature (std/archive, decision 0499, owner 2026-11-04): `zip` and `zip_writer` write zip64 as Go's archive/zip does, past 65,534 entries or where an entry, the directory or an offset reaches 4 GB (the zip64 end record and locator, the zip64 extra field, reader version 45, 64-bit data descriptor sizes), byte for byte the Go backend's output, instead of refusing the 65,536th entry and 4 GB (the 0.39.0 limit). Golden zip_entry_limit, std/changes/archive.md, spec/std.md 18.
- std/jpeg encode (decision 0510, spec/std.md 49): `jpeg.encode(img, quality = 75)`, Go's image/jpeg Encode byte for byte (baseline 4:2:0, standard Huffman tables, Go's integer forward DCT; Gray, YCbCr in any ratio, RGBA, CMYK), new `JpegErr.Encode` variant (**Breaking**: an exhaustive `match` on `JpegErr` needs an `Encode` arm); corpus testdata/corpus/jpegenc against Go, `TestJpegEncFuzz`, encode rows in bench/perf/jpeg.

## v0.39.0 (2026-11-04)

- perf (native): a list literal of more than about 1,000 heap elements no longer gets decision 0488's ShareIn check on each later push: the walk that proves the list was made in the function stopped after 1,000 steps, so std json's test constant GO_CASES (4,118 string pairs) carried 4,118 checks and 3,088 extra grow calls, and compiling the json tests took 1.13 times the instructions of 0.38.1 on the Mac. The answer is now remembered per value, with no step limit.
- fix (checker, every backend): a node past 1 MiB of a source file no longer takes another file's checker records. The checker keyed a node by its file, start and end in 20 bits each, so a node past 1 MiB had the key of a node of the same kind in the next file. Its type and the function a call resolves to could be the other node's: a loud XO1201 when the stolen record did not fit (aws's 1.27 MB generated S3 client after one more import), and the wrong function called with no error when it did. Present in every earlier release; needs a .xo file over 1 MiB. Nodes are now keyed by their offset in the run's sources laid end to end, with their length and kind, and a run past 512 MiB of source is an internal compiler error, never an alias. Regression test internal/arm64 TestNodeKeysPast1MiB; gotchas/node-key-aliased-past-1-mib.md.
- perf (native, arm64 and amd64): a Bool compare whose negation fold_not_tests took away branches on the compare. The fold's copy of the negation left `cset`, `mov` and a move to a block that only tests it (`setl`, `movzbl`, `test` and `jne` on amd64). pdq_partition's `i <= j && !(d[j] < p)` loop test is the case: thread_cset steps through that copy and runs once more after the second fold, and fold_not_tests and that second round now run on x86 too. bench/perf/micro13 sort1M on linux/amd64 is 0.945 of the base (0.939 to 0.965, 21 rounds); the median on the darwin/amd64 laptop went from 83 to 78 ms (Go 74). xo's __text is 1,880 bytes smaller. Codegen pattern test/codegen/arith last_not_below (arm64 and amd64).
- docs (spec 11.5): the debugger section says what is built (decision 0253: `xo dev debug` on a recorded thread, break, backtrace, frame, locals, print, threads, and the `--json` line protocol v1) and marks as [later] what is not: the `xo debug` command on a live process, conditional breakpoints, stopping on a contract failure, expression evaluation, stepping back over a replay, and `xo debug --dap` (not a stage of 0253 yet). Before, 11.5 described `xo debug --json` and `--dap` as existing.
- perf (std/metrics): a Series holds its cells in one list (three fields, not six): labelled counter increment 4.07 to 3.67 and histogram observe 3.26 to 2.68 of client_golang (Xo's time -12% and -16%). std/changes/metrics.md, bench/results/std-twin-metrics-2026-11-04.md.
- fix (xo check, security): the module check cache (decision 0351 addendum) no longer keeps a passing result after a `vouch` line is removed or changed: a dependency's entry is keyed on the consuming module's vouches for it (decision 0156), so a removed vouch reports XO1316 again; cache entries from older xo are not reused (check cache v7). `xo build` and `xo run` were not affected. Since 0.27.0. cmd/xo TestVouchCheckCache, TestVouchBuildCache, TestVouchEdges; gotchas/module-check-cache-key-misses-consumer-input.md.
- perf (std/metrics): a one label series key without a copy, a histogram observation counts one bucket (the scrape adds them up, text unchanged), and the series-making closure no longer captures the whole Family: counter 4.38 to 4.07 and histogram 3.51 to 3.26 of client_golang (scrape 0.48); twin bench/perf/metrics, golden metrics_buckets. std/changes/metrics.md, bench/results/std-twin-metrics-2026-11-04.md.
- fix (std/rate): `Reservation.cancel` of a reservation that waits forever (a limit of 0, or a tiny one) no longer stops the program with an integer overflow fault; the limiter's times saturate where Go's Time.Add and Time.Sub go past Xo's Time range. Also to Go's bit: the tokens (Go's Duration.Seconds in tokensFromDuration) and `delay()` of a forever wait counting down. A random differential against x/time/rate v0.16.0 now has 0 differences in 200 scenarios on both backends. Golden rate_cancel_saturate, std/changes/rate.md, spec/std.md 42.
- perf (std/sql, pgwire): the URL parser checks the character after an IPv6 host without a one character slice (cmd/xo TestVetCostStd, XO0913 at pgwire.xo:594). std/changes/sql.md.
- feature (modules): `xo mod graph [--dir=<dir>] [--json]` prints the requirement graph as Go's `go mod graph` does, one `<module>[@version] <module>@<version>` edge per line (the main module without a version, its requirements first, then each reached version's as minimal version selection reads them, requirement cycles included); `--json` adds the version selected for each module. Asked for by the AWS SDK agent.
- fix (modules): a module importing a package of a module nested in its own directory (a subdirectory with its own xo.mod, `service/sts` below `github.com/acme/awsx`) must require it, as core 4.2 says: `xo check ./...` reported nothing (the nested module resolved from the subdirectory), and `xo mod tidy` removed the requirement `xo get` had added, so a tagged version failed with XO1306 inside its consumers' module cache; the check is now XO1306 and tidy keeps (or adds) the requirement. `xo get` of a version the build does not select (another module requires a higher one) now says which module version keeps the higher one (text, and `selected`/`required_by` in --json). Spec: core 4.1's cycle rule (XO0604) is about packages; requirement cycles between modules are allowed and resolved by minimal version selection (core 4.2). Found by the AWS SDK agent.
- fix (build cache, native): a front end cache entry is keyed by the program's module naming too. A program module whose name another loaded module shares has its functions named by its path (aws's internal/protocoltest/restjson beside protocol/restjson), so an entry recorded where the name was not shared named its calls differently. `xo test ./internal/protocoltest/jsonrpc10` and then `xo test ./internal/protocoltest/restjson` failed "arm64 backend: runtime call restjson.sanitize_code" (reported by aws-19). names_key now digests the path-named modules beside the shared type names (532252574), and FE_CACHE_VERSION is v15. Test: internal/arm64 TestFrontCacheRootAndLibrary, which fails on the xo before. Gotcha fe-cache-entry-does-not-replay.md.
- bench: twins for std/smtp (send 1.375 of net/smtp on 12 threads, 2.32 on one: the I/O path's kernel time, not the thread handoff), std/sql row decode (stub driver 1.62, Postgres against pgx 1.24 on the Mac in Docker), std/multipart and std/udp; bench/results/std-twin-smtp-2026-11-04.md, std-sql-pg-2026-11-04.md.
- fix (std/http, native, security): an HTTP/2 server's header list limit follows `with_max_header_bytes` as Go's does (that limit plus 320, in SETTINGS_MAX_HEADER_LIST_SIZE, the header block budget and the HPACK string limit), where the native server advertised and enforced 1,048,896 bytes whatever it was set to: fields adding up past it get 431 and one field longer than it ends the connection (GOAWAY COMPRESSION_ERROR). Found by a raw frame H2Config differential against Go's net/http, which otherwise matched (settings, windows, the concurrent stream limit, frame size, keepalive PINGs, the client's settings). Golden http_h2_max_header_bytes, std/changes/http.md, spec/std.md.
- fix (Go backend): a parenthesized value converted to an optional (`out.byte = (Int.parse(hv) ?? return Err(..))` for a field `Int? = None`, `(s == "true")` into a `Bool?`, in an assignment, a field init or an argument) is wrapped in Some instead of failing `go build` ("cannot use x (int64) as rt.Option[int64]"): the parentheses' own type is now the type of what they hold. Golden optional_assign_go. Found by the AWS SDK agent.
- fix (std/archive, **Breaking** on the Go backend, whose `zip` and `zip_writer` wrote zip64 past 65,535 entries and now refuse): `archive.zip` refuses a 65,536th entry (and an archive past 4 GB) instead of writing the end record's entry count modulo 65,536 (65,537 entries said 1), the limits `zip_writer` has, since neither writes zip64 yet; the Go backend's `zip` and `zip_writer` refuse at the same counts, so every backend agrees. Found by a differential of 600 generated archives against Go's archive/zip (0 failures; native and Go backend bytes identical). Golden zip_entry_limit, std/changes/archive.md, spec/std.md 18.
- fix (std/http, Go backend): the "absolute URL required" message of a hostless URL keeps its text as written (not%20a%20url was printed), matching the native backends (full tier 46, TestGoldenGoParity/http_client). std/changes/http.md.
- fix (build cache): a front end cache entry recorded in a program where two loaded modules declare a type of the same name (aws's config.Options and sigv4.Options) is no longer read by a program that loads only one of them, where it named a type that did not exist and was dropped with a "did not replay" warning and a rebuild; entries are keyed by the program's shared type names (front cache v14), and the warning now says which part of the commit failed. internal/arm64 TestFrontCacheTypeNaming, gotchas/fe-cache-entry-does-not-replay.md
- perf (std/log, stdio): Stdio.eprintln writes the line and its newline in one write system call, not two (Go's slog writes one): a text log record takes 0.62 of the time on the Mac. std/changes/prelude.md, bench/results/std-twin-log-2026-11-04.md.
- fix (native runtime, --race): a CPU profile of a ThreadSanitizer build (XO_PROF=cpu, debug.profile, the /profile route) no longer stalls the program: on Linux the SIGPROF handler is installed through the C library's sigaction, which ThreadSanitizer intercepts and defers to a safe point, instead of the raw system call, whose handler could run inside the sanitizer's runtime on its locks (debug_routes --race: 4 hangs in 1600 runs before, 0 in 3200 after, linux/arm64). gotchas/tsan-cpu-profile-stall.md, std/changes/prelude.md.
- perf (std/multipart): parse finds a part's boundary with Bytes.find, not a byte loop of prefix calls: 1.399 to 0.222 of Go's mime/multipart on the new twin (write 0.243); udp twin added (echo 0.969). std/changes/multipart.md, bench/results/std-twin-multipart-udp-2026-11-04.md.
- fix (native, LLVM, wasm): a Map or Set literal where an optional collection is expected (`In{a: {"k": "v"}}` for a field `Map[Str, Str]? = None`, an enum field, an argument, a return, a typed `let`) builds instead of failing with XO1201 "this literal": the literal is built at its own type and converted to Some, as a List literal already was. Golden optional_coll_lit. Found by the AWS SDK agent (50 restJson1 protocol tests).
- perf (darwin): spawning tasks no longer writes a byte to the poller's self pipe for every spawn while a worker waits there: np_break (decision 0324) writes one until the poller drains it (poll.xo EV_BRK, Go's netpollWakeSig). micro13 spawn100k darwin/amd64 39 to 30 ms (Go 26; Intel Mac, best of 7 interleaved; the owner's v0.38.1 evaluation had it 1.33x Go), `write` was 45% of its profile; linux/amd64 14 to 14 (Go 13) and linux/arm64 within noise (--ab 0.992, n=9). Windows keeps a completion per break.
- feature (std/json, decision 0495, accepted by the owner 2026-11-04): `json.tokens(data)` / `json.token_reader()` give a JSON text token by token (`Token`: delimiters, `Key`, `Str`, `Number` as written, `Bool`, `Null`) with the state machine, errors, `more` and `offset` of Go's `Decoder.Token`, plus `skip` and `value`; `json.json_writer()` writes one a call at a time in encoding/json's string and float forms. Corpus jsontoken against Go (every backend), twin bench/perf/jsontoken. spec/std.md 5.3, std/changes/json.md.
- perf (darwin): the native heap's size class limit is 64 KiB on darwin (was 16 KiB since d3b9a5458, 2026-10-30; decision 0448 addendum, owner 2026-11-04): blocks of 16 to 64 KiB stay on class free lists instead of being mapped and unmapped. darwin/amd64 map1M 145 to 138 ms and sort1M 90 to 83 (Intel Mac, best of 7 interleaved; 0.35.0: map1M 139); the micro's max RSS 55.5 to 58.7 MB; the xo self build's peak footprint unchanged and its max RSS 6 to 15% higher (noisy; 256 KiB was 22%). Linux and Windows keep 256 KiB.
- fix (native runtime): XO_HEAP_MID_MAX outside 1024 to 262136 (262144, one word past the cap, or a size like `64K`) no longer keeps the default with no word: the program prints `xo heap: XO_HEAP_MID_MAX ignored: it takes a byte count from 1024 to 262136` at start and runs on (the darwin 0.35 to 0.36 bisect measured 262144 as the old limit and saw no change). cmd/xo TestHeapMidMaxRange.
- language (decision 0497 (b), owner 2026-11-04; **Breaking** for `use go` bindings of a Go name `scope`): `scope` is a contextual word: `scope NAME {` is the scope expression as before, and anywhere else `scope` is a name (a field, parameter, local or function, as SigV4's credential scope; the AWS agent's feedback log). `select` stays a keyword. Keywords 28 to 27 (spec 1.4), the VS Code grammar colors `scope` only before a name and a brace. Golden scope_contextual. `use go` bindings (gobind Version 36) no longer rename a Go name `scope` to `scope_`.
- fix (std/http, native): a server finishes a streamed request body under the body's lock, as net/http's body.Close waits for an in-flight Read, so a reverse proxy's full duplex body sender no longer reads the connection while the server moves it to the next request (a ThreadSanitizer data race in http_reverse_proxy_retry, 2026-11-04); a read after the finish gets "http: invalid Read on closed Body". std/changes/http.md.
- language (decision 0496 (c), owner 2026-11-04): a method that implements a prelude interface's method with its signature (`display` of Display or Error, `debug` of Debug) is callable by name from another module without `pub`, as it already was through the interface; other non `pub` methods are still XO0605. Spec 2.4; golden iface_method_cross_module; cmd/xo TestNotPubMethodFix.
- fix (native, LLVM, wasm): another module's function used as a value (`apply(m.double, 21)`, a struct field, a return, a list element) builds instead of failing with XO1201 "the name `m` here": the selector lowering now makes the function value, as it did for a std module's function and a bare name. Golden fn_value_qualified. Found by the AWS SDK agent.
- feature (xo doc): `xo doc std` (or `--json`) lists the std modules the running xo ships, each with the first sentence its header comment says about it (or the spec section it points to), so "does std have X" is one command (the AWS agent's feedback log, 2026-11-04). cmd/xo TestDocStdList.
- diagnostics: XO0605 for another module's function or method that is not `pub` carries a fix that adds `pub` to its declaration (the AWS agent's feedback log, 2026-11-04: a `display` method called from another module); decision 0496 (Proposed) asks whether a method implementing a visible interface should be callable without it. cmd/xo TestNotPubMethodFix.
- feature (language, decision 0493): a valued enum may end with a catch-all variant, `Unknown(value: Str)` (or `Int`), that keeps values no other variant names: `E.from(v)` returns `E` (the catch-all for an unlisted value), `E.known(v)` is the strict `E?` lookup, `value()` of the catch-all is its field, `all()` leaves it out, and `derive Json` decodes an unlisted value into it and writes it back unchanged. New codes XO0434 (an invalid catch-all), XO0435 (built from a named variant's constant) and the `xo vet` warning XO0917 (built from a run time value). Golden enum_catch_all. For forward compatible decoding of open enums (the AWS SDK's S3 StorageClass).
- feature (language, decision 0494): `for x in v` iterates a value whose type has a `next() -> T?` method (`while let Some(x) = v.next()`), and `for x? in v` one whose `next()` returns `T? ! E`, propagating each step's error as `?` does; v is read again each step when it is a place, so a `next(var self)` leaves its state there after the loop. New code XO0436 for a `?` that does not match `next()`. Golden for_next (native, LLVM, Go, wasm). For the AWS SDK's paginators; std's sql Rows, multipart PartReader and xml Reader iterate this way unchanged.
- perf (wasm, decision 0490): a `var` argument that is a field of a value held by address (a home), as `take(c.cl)` with c a large `var` struct, is passed by the field's address and updated in place, where it was copied to a temporary block and read back word by word: the HTTPS client component is 6,014 bytes smaller, and a loop of 2,000,000 such calls takes 0.55x the time. Golden field_homes.
- diagnostics: XO0603 for a predeclared error or result name redefined (`pub enum Err`, `Error`, `Result`, `Option`) notes the module's own name, as std names its error types (`JwtErr`): `AwsSigErr` in module aws_sig (the AWS agent's feedback log, 2026-11-04). cmd/xo TestPredeclaredErrSuggestsModuleName, errorcheck predeclared_err.
- diagnostics: `T ! E` as a struct field's type (or a `let` or `var` annotation's) is XO0160 with the note and fix a parameter already had: `T ! E` is only a function's result, write `Result[T, E]` (the AWS agent's feedback, 2026-11-04: `result: T ! E` in a struct was a bare parse error). cmd/xo habit goldens result-bang-field, result-bang-let.
- perf (darwin): the large block cache no longer gives back (MADV_FREE_REUSABLE) the pages of a freed mapping that one of the last 16 requested sizes could use (decision 0492's ring): each reuse faulted them back in. darwin/amd64 json10kx20 122 to 105 ms and map1M 152 to 145 (Intel Mac, best of 7 interleaved; 0.35.0: 102 and 139); darwin/arm64 map1M 55 to 50, json unchanged; micro and push max RSS unchanged; the xo self build's peak footprint 3550 to 3584 MB down to 3431 to 3445 (max RSS about 5% higher, the reused pages stay resident). The loss came from 14a71b5e6 (decision 0448 stage 1), bisected from the owner's v0.36.0 Intel Mac evaluation.
- fix (std/http, **Breaking**): the client sends a request path as written (Go's RawPath): `new_request("GET", "http://h/b/a%20b%2Bc")` no longer goes out as `a%20b+c`, nor `%2F` as `/` (aws-19); and in a test `http://host/` reaches the in memory listener of `host:80` (443 for https). Golden http_raw_path (want.txt from Go's net/http), http_default_port. std/changes/http.md, url.md.
- perf (amd64): the large block cache keeps past decision 0448's quarter bound a freed mapping one of the last 16 requested sizes could use (decision 0492): json10kx20 (the owner's Intel Mac benchmark) 84 to 47 ms on linux/amd64 and 154 to 124 on darwin/amd64, back from f3f9552ac; the micro's max RSS +6 to 9 MB; arm64 unchanged.
- fix (native, LLVM): a value converted to an interface as a `match` arm's value (`let p: P = match o { Some(v) => v  None => Wrap{..} }`, a block arm or a `select` arm too) builds instead of failing with XO1201 "converting `Wrap` to `xo.iface[P]`": the arm's expression now gives the conversion its checker type, as an if/else branch's already did. Golden iface_match_arm. Found by the AWS SDK agent.
- fix (toolchain): a failed std store build turns separate compilation off only for the std tree it failed for and for an hour (b26 of the owner's v0.38.1 evaluation): the store key follows std's relative paths, sizes and times, not its place, so a deleted copy of the release (a smoke test under $TMPDIR without zoneinfo.zip) put every build of the intact install into whole-program mode with a warning, with no retry. The `<key>.store.failed` marker now names its std; one of another tree, of an older xo or older than an hour is deleted and the build tries again, and the warning names the marker. internal/arm64 TestStdFailedMarkerPerTree.
- feature (use go, decision 0491, accepted by the owner 2026-11-04): a Go struct's embedded fields and the fields they promote are bound (zap's observer.LoggedEntry: `le.entry()`, a handle of the outer value's zapcore.Entry, and `le.message()`, `le.set_message(s)`; by Go's selector rules, an ambiguous name not bound; an embedded pointer is an option, an embedded interface its handle), binding format 35; and warning XO1107 in `xo check`: a List, Map or Set given to a Go function as `any` is a copy, so a change Go makes is not seen, except for the reviewed read-only functions in compiler/check/goreads.xo (json and xml encoders, fmt, log, slog, zap fields, sql arguments, templates) or with `// xo:allow XO1107 <reason>`. Spec 4.4, `xo explain XO1107`. cmd/xo TestUseGoEmbeddedFields, TestUseGoCopyWarning; internal/gobind TestGoReadsList.
- perf (Map, native): a Map's rebuild makes its new hash table at its size instead of pushing its slots into an empty list, which with decision 0452's 1.25x list growth resized a 2M slot table about 40 times per rebuild: micro13 map1M on linux/amd64 0.905 of main's wall and 0.902 of its max RSS, back to about 0.35.0's time (the owner's v0.36.0 evaluation, map1M 1.13x; bisected to 188398ede). std/changes/prelude.md.
- fix (check, use go): `xo check --no-gc` (and a native build) of a `use go` program reports one XO1201 per `use go` line that names the Go types the program uses (`its types jwt.MapClaims, jwt.Token`) and std/go's `go.Error` in a note, instead of one more error per type and one for go.Error: the owner's jwt program goes from 5 errors to 1 (the owner's v0.36.0 evaluation counted 19 for one program; bug 17's leftover). cmd/xo TestUseGoNoGCTypesInOneError.
- perf (wasm, size, tls): a TLS connection's output and received data are taken in place instead of through a call that copied the whole client: an HTTPS client component 9 KB smaller.
- change (wasm, tls): on wasm a certificate's expiry error shows the current time in UTC (RFC 3339's Z) instead of the local zone, so the zone rules are no longer compiled into a component: an HTTPS client 52 KB smaller; native unchanged.
- feature (crypto): `crypto.ecdsa_private_key(alg, d)`, an ECDSA key from its raw scalar with Go's ParseRawPrivateKey checks (std/changes/crypto.md).
- feature (crc64): `Poly.Nvme`, CRC-64/NVME (S3's default checksum), slicing-by-8 like ISO and ECMA (std/changes/crc64.md).
- fix (sql): the Postgres driver's copy_from stops calling rows once the server refuses the COPY and returns the server's error (std/changes/sql.md).
- fix (jwt, **Breaking**): an `aud` list holding a non string is refused when the audience is checked; JwtErr.Claim and spec 62 describe what they cover (std/changes/jwt.md).
- fix (idna, security): a punycode label decoding to a surrogate (`xn--ib9b`) no longer faults: U+FFFD as in Go; the error prints printable runes as %q does (std/changes/idna.md).
- fix (regexp): a `\x{D800}` pattern compiles and matches nothing instead of faulting (std/changes/regexp.md).
- fix (jwt): exp, nbf and iat past 2262 (for example 32503680000) are compared in seconds, no integer overflow (std/changes/jwt.md).
- fix (archive, **Breaking**): a NUL byte in an entry name is refused as `contains a NUL byte`, not `leaves the archive`; a zip or tar entry whose mode says directory returns no data (documented, std/changes/archive.md).
- perf (url): escape 0.70, parse_query 0.79 and Values.encode 0.89 of before on linux/arm64, with new Go twins bench/perf/url and bench/perf/checksum (crc32, crc64, fnv, adler32 all at or ahead of Go) (std/changes/url.md).
- fix (native websocket): a server that closes a connection with 1009 (a message over max_message) lingers until the client closes or 500 ms pass, reading and dropping the rest of the message, so the client gets the 1009 instead of a reset (1006): Node's client saw 1006 on 47 of 600 oversized messages before, 0 after (bench/results/websocket-1009-linger-2026-11-04.md). Owner's v0.36.0 evaluation.
- fix (native http client): full duplex (decision 0433) works over HTTP/2 on TLS: the client sends each piece of an http.pipe body as it is written instead of only when the body ends (the pump's short read deadline never reached the TLS connection, so it waited for the request's); also the PING keepalive's deadline over TLS. Owner's v0.36.0 evaluation b24. Golden http_duplex_h2tls.
- fix (arm64): the drop thunk (pass drop_thunk) only for a Str read from storage (a field, payload, list element or the entry's parameter): a call's result or a loop carried value released at its last use took the thunk's sixteen register save before the free, and bench/perf/strconv itoa was 0.11 to 0.13 s on the Mac with it (`"${n}"` temporaries); back to 0.11. Measured on the linux/arm64 offload host (`xo bench --ab`, ab-host.sh): strconv itoa 0.878 (0.868 to 0.89, better, n=3); netip compare 1.021 (within noise, n=3); xo self build 1.000 (0.997 to 1.004, within noise, n=11), max RSS 0.999.
- perf (wasm, size, crypto): SHA-256 and SHA-512 on wasm run 16 rounds unrolled in a loop (4 and 5 times) instead of the 64 and 80 unrolled rounds native uses: an HTTPS client component is 61 KB smaller and hashes faster under wasmtime (SHA-256 0.90, SHA-512 0.89 of before); native unchanged.
- perf (wasm, size, mime): the content sniffing table (net/http's DetectContentType signatures) is decoded once from one Bytes literal instead of built from 51 enum literals: a wasm hello component 3.6 KB smaller; results unchanged.

- perf (all backends): a struct or tuple parameter whose only heap leaves are enums is borrowed unless every path consumes it, as an enum is (decision 0489, refining 0149): std/template's `Val{v: V, boxed: Bool}` was owned in every function that passes `dot` down because one path returns it, so each node of a render retained and released it (`dup V` 23% of the profile, 7% now). bench/perf/template render 0.923 (0.916 to 0.923), xo's self build 0.999 (within noise), json 0.995 (within noise); `rcpart check` 20 rows, 0 slow.

- perf (native arm64 and amd64): an index whose range is below a constant C needs no bounds check where a guard on the list's length against a constant puts it at C or more (`if st.len() != 1042 { ... }`, `if t.len() < 256 { return }`), through element writes and loops (compiler/arm64 fieldlicm.xo min_fact and len_min; the per block register facts lost the guard in a loop that writes the list): `st[S1 + ((x >> 16) & 255)]` in bcrypt's S box loop. bcrypt (std/native/bcrypt.xo) checks its state's length once, masks the top byte and adds F's words with wrapping_add: hash 0.998 and compare 0.999 of Go's wall on linux/arm64 (were 1.19 and 1.20; bench/results/bcrypt-sbox-2026-11-04.md). test/codegen/maskedindex. xo's self build within noise (1.001).
- perf (native arm64, decision 0323 stage 3): a pair of Float values a loop carries as a two lane pack stays one vector register across the back edge (compiler/arm64 slp.xo slp_carry, pass `slp_carry`), built before the loop (one `ldr q` where the two words are adjacent) and split after it (one `str q` where it is stored adjacent), instead of a zip1 and two dups every iteration: bench/perf/llvm nbody 0.965 to 0.993 of the previous build over 16 code placements on linux/arm64, 0.98 to 1.01 of Go (was 1.02 to 1.03); bench/results/slp-carry-nbody-2026-11-04.md. test/codegen/slpcarry. The pass skips a loop with no two lane pack before its analysis, so xo's self build time is unchanged (1.001 of the base on linux/arm64).

- json: to_value and from_value convert with no JSON text in between: a converter generated per type for to_value, and a parse tape written straight from the Value for from_value. Same results as the text round trip (golden json_to_value, 52 cases including errors). Host 1 --ab: bench/perf/jsonvalue to 0.144, from 0.757; toml encode 0.411 (it goes through to_value). bench/results/json-value-direct-2026-11-04.md, std/changes/json.md.
- perf (wasm, size): a wasm module no longer carries Linux's vDSO clock lookup (sysio clock_now and real_ns test the wasm target first, a constant): hello component -4,759 bytes (324,153 to 319,394); std/changes/prelude.md
- perf (wasm, memory): the stack of the functions' memory frames (functions with more than 160 locals) grows in chunks from 64 KB instead of one 16 MB block, which was resident in every instance that reached such a function: a wasip3 proxy component's peak at 256 connections fell from 2.36 GB toward Rust's 146 MB (measured with a 1 MB stack: 322 MB); golden frame_chunks; gotchas/wasm-frame-stack-resident.md
- perf (arm64): a Str release in a hot block calls a register preserving thunk (pass drop_thunk, compiler/arm64 rc.xo drop_thunk) instead of the type's drop helper: the count above 1 is decremented in place and the call site keeps every register but x16, x17 and x30, so values live across a release no longer need callee saved registers or spills; landing pads keep the call so tail_merge_cold still shares them, and List releases keep it too (with them xo's self build was 1.019, 1.015 to 1.022, n=9: most Lists are freed at their last release, where the thunk saves sixteen registers). xo's __text 33.20 to 33.01 MB (-0.56%); on linux/arm64 bench/perf/netip compare 0.983 (0.975 to 0.991), json 0.989 (0.979 to 1.004, within noise), xo's self build 1.004 (0.999 to 1.006, within noise, n=7).
- feat (wasm, wasip3, decision 0447 stage 5 step 3): a wasip3/wasm http component serves several requests at once per instance: each request runs main in a task of its own (compiler/wasm rt10.xo), a task waiting on the host (body reads, writes, an outgoing send) lets the others run, and the callback ABI's waitable set wakes the waiting task; wasmtime serve's default of 16 requests per 0.3 instance now applies; gotchas/wasm-parking-rt-call-needs-resume-point.md
- fix (tools): `xo def`, `refs`, `type`, `doc` and `symbols` with XO_STD unset read the std of the tree --dir is in (a `std` directory holding prelude.xo, or a checkout's std/) instead of the one beside the binary: another checkout's bin/xo run in a worktree listed only a declaration, its calls resolved against the other std (`xo refs --dir=std/native/llrt linux.vdso_clock`, Xo Lang 4).
- perf (compiler): a derived order on a struct or tuple compares each field once and branches into one exit that returns -1 or 1 (an Int field two compares, a Str field str.cmp), where each field's own cmp and its `if c != 0 { return c }` made netip.Addr's compare 81 instructions in 45 blocks, too big to inline; it is now 34 in 12 and inlines into List.sort. On arm64 a Str order calls memcmp only when both are non-empty and at different addresses. bench/perf/netip compare 0.712 (0.708 to 0.745) on linux/arm64 against the change above, xo's self build 0.997 (0.994 to 0.999) (golden derive_ord_fields).
- perf (native): a struct or tuple whose one heap leaf is a Str or List (netip.Addr's zone) is retained and released through that leaf, with no helper that stores every word in a frame; `List.sort`'s moves (its runs and its merges between two buffers), the insertion runs of `sort_in_place`, `List.insert` and `List.remove_at` move elements by swaps, with no count or release per move. With the derived order change below, bench/perf/netip compare 0.509 (0.504 to 0.515) on linux/arm64; xo's self build 1.001 (0.996 to 1.006, within noise).
- perf (crypto, native): bigmod.mac_row adds a row as two carry chains across four words (Go's addMulVVW shape: 8 multiplies, 10 adds, 2 stp on arm64, from 16 adds and 4 stores): rs256_verify 0.933, RSA sign2048 0.957, sign4096 0.868 on linux/arm64
- perf (arm64): the drop and dup of an enum whose one heap leaf is a Str or a List (Option[Bytes], Option[Str], Result[Str, Int]) test the tag in a register and tail-call the leaf's helper, with no frame and no stores (`while let Some(rec) = b.read_until(..)` paid a frame and three stores a record): bench/perf/bytebuf small_buf 0.977 (0.949 to 0.987) on linux/arm64
- perf (compiler): a borrowed projection (a List.get payload, a field) of a `var` struct is no longer counted because another field of the struct is written while it is alive (decision 0487): `if let Some(s) = b.segs.get(b.head) { b.pos += 1; ... }` keeps s uncounted, and an Int field read passed to a join no longer ends a borrow; ByteBuffer.read_until loses a retain and a release a record: bytebuf small_buf 0.940 (0.934 to 0.976) on linux/arm64. The rc verifier follows the whole owner chain (golden borrow_setfield_join)
- perf (mime): format_media_type scans each token once and sorts the parameters by one walk: bench/perf/mime format 0.625 of before on linux/arm64 (std/changes/mime.md).
- perf (rate): Limiter.allow and allow_n build no Reservation: bench/perf/rate allow 0.50 of before on linux/arm64 (std/changes/rate.md).
- perf (flate, archive): the fixed Huffman decoder is a constant table, not built per call: bench/perf/archive zip_reader 0.857 of before (about 0.95 of Go's wall) on linux/arm64 (std/changes/archive.md).
- perf (netip): an IPv4 address's text is built from two packed words and IPv6 hex digits come from a table: bench/perf/netip display4 0.64 and parse6 0.90 of before on linux/arm64 (std/changes/netip.md).
- perf (prelude): `Str.trim_chars` and its start and end forms with a non-ASCII cutset test the text's ASCII bytes against a bitmap of the cutset's ASCII members: bench/perf/trimchars uni 0.53 of before on linux/arm64 (std/changes/prelude.md).
- perf (native, decision 0488, owner accepted 2026-11-04): a write to a List, Map or struct shared with one holder (count -1, what `Mutex.with` hands back) stays in place and shares the element it stores (Op.ShareIn before list.set/push on a list not made here; std/native/llrt rc.hold keeps the -1), so an unlock no longer walks the whole container: cookiejar 0.622 to 0.643 of its wall, httpsession store 0.919 and store100k 0.876 (max RSS 0.541) on host 1, a 100,000 element Mutex[List[Str]] written 20,000 times 2.55 s to 0.01 s on the Mac; a Map in a Mutex keeps its in-place lists form (maphyb.xo maph_shared takes -1 as held once). bench/perf/httpsession; bench/results/shared-container-in-place-2026-11-04.md.
- perf (crypto): `crypto.hmac` with SHA-256 uses the one shot HMAC with no Hasher: bench/perf/otp sha256 0.82 of before on linux/arm64 (std/changes/crypto.md).
- perf (html): escape_string writes its output through its address, runs by mem_copy and replacements by one store: bench/perf/html escape 0.85 of before on linux/arm64 (std/changes/html.md).
- perf (flate): deflate's Huffman code assignment, bit counts and hash read are cheaper, output bytes unchanged: bench/perf/archive zip 0.92 of before on linux/arm64 (std/changes/compress.md).
- perf (crypto): ECDSA verification's public scalar multiplication uses sliding windows over odd multiples: bench/perf/jwt es256_verify 0.96 of before on linux/arm64 (std/changes/crypto.md).

## v0.38.1 (2026-11-04)
- release: v0.38.0 is a seed-only tag (like v0.37.0): its compiler crashed with SIGSEGV, instead of poisoning the mutex, on a fault in a leaf Mutex.with closure in programs built for linux/amd64 and darwin/amd64 (the x86 entry below). v0.38.1 is v0.38.0 plus that fix.
- x86: a fault in a Mutex.with closure that compiles to a leaf poisons the mutex on linux/amd64 and darwin/amd64 instead of dying of SIGSEGV: the landing pad's entry now pops the fault stub's frame record (arm64's fix, 3652d1880, did not cover x86; gotchas/arm64-compact-unwind-leaf-fault-frames.md). Found by the 2-hourly check's amd64 goldens (mutex_poison_leaf, now in the amd64 sample). Windows was not affected.

## v0.38.0 (2026-11-04)
- arm64: a fault in a Mutex.with closure that compiles to a leaf (no calls, such as `fn(var c) { c.n += 1 }` overflowing) poisons the mutex as decision 0482 says instead of crashing with SIGTRAP: the landing pad's entry now undoes the fault stub's frame record, and the stubs get an unwind region of their own with their own call site table (gotchas/arm64-compact-unwind-leaf-fault-frames.md). Found by the full tier's TestNoLeafWithPads; golden mutex_poison_leaf. Not in any release (43b7eba82 came after v0.37.0).

- fix (--inline-str, decision 0370): BytesBuilder.put_le and put_be no longer copy the whole builder on every call (the builder was made an object as "" + cur, a new object each time; now cur + ""): jpeg_decode with --inline-str 0.12 s against 0.10 s plain on the Mac (was 5.8x on linux/arm64), internal/arm64 TestInlineStrPutInPlace; gotchas/inline-str-put-copies-builder.md
- perf (json): a tagged enum's tag is compared with each variant name in place, with no string made unless the variant is unknown: bench/perf/jsontag tagfirst 0.857 of before on linux/arm64 (bench/results/json-own-form-tagged-2026-11-03.md, std/changes/json.md).
- feature (wasm): `File.read_at` works in a wasm build (preview 1's fd_pread on wasip1/wasm, wasi:filesystem's descriptor.read at the offset in a wasip2/wasm command), so `archive.zip_open` reads a zip in place there too; golden zip_open_file.
- perf (crypto, native): PEM decoding compares a block's type line and END trailer with Bytes.ends_with and starts_with instead of slicing views (xo vet --cost XO0913, seen once bench/perf/jwt reached it); cmd/xo vetcost-std-allow.txt drops archive's pax line, which no bench/perf program reaches since 067a24a4c
- fix (native runtime): the heap record list's head (heapos.xo W_HEAPS) is read only through heaps_head, an acquire load, and written only through heaps_set, a release store; internal/repotest TestHeapListHeadAccessors fails on any other use (three ThreadSanitizer races on it since 2026-11-02)
- feature (wasm): a wasip3/wasm component streams request and response bodies (`stream<u8>`) with their trailers (futures), and `http.Client` works through `wasi:http/client@0.3.0`'s send, lowered async (decision 0447 stage 5 step 2): a streamed 100,000-byte request body serves 57,056 req/s (1.017x Rust's wasip3, 2.60x the same program at 0.2), one outgoing request per request 17,587 (0.989x Rust, 2.99x at 0.2) on linux/arm64.
- perf (json): decision 0478 stage 4 measured the own form and tagged enums (bench/results/json-own-form-tagged-2026-11-03.md): `via: Str` runs at 0.923 of the Str field workaround with 0.68 of its peak memory; against Go's MarshalJSON/UnmarshalJSON Xo is 0.21 of Go's wall, and 0.11 to 0.24 for tagged decodes; new benches bench/perf/jsonown, jsontag, jsonsize with Go twins; goldens json_via (Patch of a via type, a tagged enum with via content) and sql_json_tagged (a row read into a tagged enum and a via type).
- feature (json): a type's own JSON form, `derive Json(via: Str, to: money_text, from: parse_money)` on a struct, enum or newtype (decision 0478 stage 3): encoding encodes what `to` returns, decoding decodes the `via` type at the same path and calls `from`, whose error's Display text is the decode error's message (`at $.legs[1].amount: invalid amount "12.3.4"`). New codes XO0432 (no such function) and XO0433 (mistyped). On every backend; `xo fmt` keeps it. std/changes/json.md.
- fix: `xo fmt` no longer deletes an enum's `derive Json(case:, tag:, content:)` arguments or a variant's `as "name"` wire name (decision 0478), which changed the program's JSON; the incremental caches' definition hashes now include them, so editing only one rebuilds what depends on it. Test: cmd/xo TestFmtEnumWireNames.
- behavior (language, decision 0482): a fault inside `Mutex.with` poisons the mutex: later `with` and `with_read` fault with `XO-F010` until the new `m.reset(v)`; an `Err` or a cancellation still leaves the value unchanged. A `with` closure that cannot be canceled no longer keeps the value it was given, so its first write to a list or map no longer copies it (bench/results/mutex-poison-2026-11-03.md).
- feature (prelude, archive): `File.read_at(offset, max)` (decision 0479, Go's `os.File.ReadAt`: pread, the position untouched; linux, macOS, Windows, MemFs and the Go backend; a wasm build answers "function not implemented") and `archive.zip_open(f, size)`, which reads a zip archive from a File: the directory at once, each entry when read. `ZipReader.read` now `uses fs.read`. std/changes/prelude.md, archive.md.
- feature (archive): `zip_writer(f)` with `add`, `create`, `write` and `close` (decision 0479 step 3, Go's `zip.Writer`): a zip archive written to a File entry by entry, a streamed entry deflated as it is fed, memory the directory records. std/changes/archive.md.
- feature (archive): `zip_reader(data)`, `ZipReader.files()` and `ZipReader.read(f)` (decision 0479 step 3, Go's archive/zip `NewReader` and `File.Open`): the central directory is read and every entry checked as `unzip` checks it, and entries are inflated one at a time, so an archive of large entries is not all in memory at once. std/changes/archive.md.
- perf (netip), **Breaking** (decision 0485): `netip.Addr` is `{bits, hi, lo, zone}`, the 16 bytes as two words like Go's uint128, instead of `{bits, ip: Bytes, zone}`: an address no longer allocates, the parsers accumulate the words, and the predicates compare words. A program that read `a.ip` reads `a.bytes()` (4 bytes for IPv4, 16 for IPv6) instead; `==`, `<` and the display are unchanged. std/changes/netip.md.
- feature (sql), Breaking for driver authors: `Db.copy_from` and `Tx.copy_from` (decision 0479, pgx's `CopyFrom`) load rows with COPY FROM STDIN from a row callback, 64 KiB CopyData messages, at flat memory (1,000,000 rows in 3.4 s and 3.8 MB max RSS on the Mac); `sql.quote_ident`. `DriverConn` gains a required `copy_from` method: a driver without COPY returns `Driver("...")`, as the test drivers in the repo do. std/changes/sql.md.
- perf (time): parse keeps field arguments as integer codes and literals as layout ranges: bench/perf/time parse 0.815 of before on linux/arm64 (std/changes/time.md).
- std/jwt: JSON Web Tokens (JWS compact form) with HS256/384/512, RS*, PS*, ES* and EdDSA: sign, verify_with, verify with a key function (rotation by kid), peek_header and jwks; no `none`, an allowed-algorithm list the caller must give, key/algorithm fit checks, golang-jwt v5 claim semantics, a size limit; byte for byte golang-jwt tokens in the corpus (decision 0486, spec/std.md 62).
- feature (json): tagged enums (decision 0478 stage 2): `derive Json(tag: "type")` writes a variant as `{"type":"say","room":"r"}`, a wrapped struct's fields beside the tag, and `content: "data"` puts the payload under its own key; decoding finds the tag anywhere in the object. XO0431 for a variant whose payload is not an object. Golden json_tagged_enum on every backend.
- fix: std/http's client returns a connection to the pool after a request whose body came from a source (Request.with_body_reader) sent with Client.open, once the response was read to its end and the body sent, as net/http does; it closed the connection every time. 2000 keep-alive POSTs: 0.199 of the wall time on linux/arm64 (bench/results/http-client-pool-body-2026-11-03.md). Golden http_client_pool_body.
- feature (native runtime): XO_FREE_CHECK=1 (decision 0484), a debug mode: freed heap blocks are filled with 0xdeadbeefdeadbeef and held from reuse in a per thread ring, and a closed client connection's fields are poisoned, so a use after a free or a close faults where it happens on native instead of passing silently (it catches the proxy upgrade bug of ab852cf42, which only wasm trapped on); a write after a free is reported when the block leaves the ring or at the end. Off by default; costs nothing when off.
- feature (sql): `Rows`, a row cursor (decision 0479, Go's `*sql.Rows`): `Db.rows`, `Tx.rows`, `Rows.next`, `next_as[T]`, `columns`, `close` and `Db.each`/`Tx.each`; the Postgres driver reads rows off the socket as asked (1,000,000 rows: 3.9 MB max RSS against `query`'s 320 MB on the Mac), and `DriverRows` gains an optional `cursor: DriverCursor?` so existing drivers are unchanged. The in memory database and the Go backend read the result whole. std/changes/sql.md.
- feature (json): enum variant names on the wire (decision 0478 stage 1): `derive Json(case: snake)` on an enum converts its variant names (`JoinRoom` to `join_room`) and their fields' keys, and `Chat as "chat.message"(...)` names one variant. Golden json_variant_names on every backend.
- feature (wasm): `xo build --targets=wasip3/wasm` builds a program that calls `http.serve_component` as a WASI 0.3 `wasi:http` component (async `wasi:http/handler@0.3.0` with a callback; wasmtime serve 50, Spin 4; decision 0447 stage 5 step 1): hello serves 114,828 req/s, 1.21x the same program at 0.2 and 0.943x Rust's wasip3 hello on linux/arm64. Bodies are read and written whole; streaming, request trailers and the client (XO1515) come later.
- fix (http, native): http.reverse_proxy no longer writes to a freed connection after a proxied WebSocket upgrade ends (a regression of the bodiless-request fix: a trap on wasip2, silent on native); an upgrade keeps its body source.
- wasm: a wasip2/wasm program warns once on stderr when 1,024 closed TCP connections are waiting for peers that do not read; they are kept, since wasmtime's drop of a stream whose write is in flight waits for it (wasmtime PR #14461; gotchas/wasm-blocking-flush-deadlock.md). Golden net_close_stuck (100 connections closed with a write in flight to a client that never reads).
- perf: SHA-224, SHA-256, SHA-384 and SHA-512 finish a digest with one padding append and four words a call (otp sha256 0.931 of before on linux/arm64); with SHA-512's instructions, otp sha512 is 0.937 of Go's time (was 1.376).
- feature (prelude): `DirEntry`, `read_dir_entries`, `walk_entries`, `walk_dir_entries` and `DirEntry.info(fs)` (decision 0483, Go's `fs.DirEntry`): a directory listing or walk with each entry's name and type from the directory itself and no stat; `info` is the lstat on demand. Free functions beside `read_dir`, `walk` and `walk_dir`, which are unchanged (nothing to migrate); on Mac `walk_entries` runs the 1,620 entry walk in 1597 ms against `walk`'s 2304 (Go 1514). std/changes/prelude.md.
- perf (compiler): a builder's write of an interpolation (`b.write_str("${n}")`, `StrBuilder.write("${c}")`), `s + "${..}"` and `s += "${..}"` append the interpolation's pieces to the builder or s itself instead of building a Str first, when no piece runs user code (no `:?`, no type's own display); the expressions are evaluated first, so one that reads the builder sees it unchanged. bench/perf/interpwrite (Int, Rune and Float writes into a BytesBuilder) --ab on linux/arm64: B/A 0.469 (0.461 to 0.476).
- std/dns: a one-query lookup waits for its reply on the netpoller while other tasks run or wait, and on the thread otherwise: 0.175x wall against a server task of the same program (bench/perf/dns mx, now 0.928 of Go's twin, was 4.66), with lookups against another process unchanged (bench/results/dns-netpoll-2026-11-03.md).
- compiler (native arm64 and amd64): decision 0465 step 2: a function whose every return is a view of one of its borrowed Str parameters (trim_chars and the trims, cuts and slices built on it) returns that view without a reference count, and its callers count it only where they must own it; `XO_PASSES=-ret_views` turns it off. A single-return one is inlined with its view in the call's place; Str.trim and the trim_chars family now return views on every path. XO0915 checks such a result against its argument's release. xo bench --ab on linux/arm64: trimchars trim 0.741, trim_end 0.728, retview use 0.721, keep 0.746, jitter HTTP unchanged (0.998 to 1.007, placement); xo's self build within noise (seed-built 1.007, self-built 1.004).
- fix (wasm): closing a TCP connection in a wasip2/wasm command no longer blocks the program: the close used a blocking flush, which stopped every task, so a program whose peer was one of its own tasks could hang (websocket_tls_deadline, about 1 run in 20) and a slow remote peer stalled all of them. Queued bytes now go out in the background through the scheduler's poll, at most 2 s after main ends (golden net_close_flush).
- prelude: `ByteBuffer` (decision 0480), Go's bytes.Buffer for parsers: `write` at the back, `next`, `peek`, `read_until` (which resumes its search), `discard` and `find` at the front, returning views that stay valid after later writes; records cut from bytes arriving in pieces cost time linear in their size, where `rest + piece` copied the unread rest each time. Linux/arm64: 1.007 of Go's wall on 1M small records, 0.208 on a 64 MiB record, at 0.18 to 0.25 of Go's peak memory.
- feature (prelude): `NetConn`, Go's net.Conn: Stream's read, write and close plus `set_deadline`, `set_read_deadline` and `set_write_deadline`, satisfied by Conn, ServerConn and tls.TlsConn, so one code path sets deadlines on a plain or TLS connection (`let c: NetConn = if tls { t } else { conn }`); Stream is unchanged (decision 0481).
- perf (compiler): a closure given to `Map.update` no longer keeps the value it was given for a fault (only `Mutex.with`'s must, core 5.4); keeping it made every write in the closure copy a nested map and turn it into the map log form. std/cookiejar also skips the IP parse of host names and changes a domain's map in place: 1.476 of Go's wall on linux/arm64 (was 1.681).
- fix (wasm): a wasip2/wasm command that only resolves names (Net.lookup_host, no TCP or UDP) builds again: since the import trimming of d1236666c its component had no wasi:sockets/network or instance-network for the module's imports (TestWasmCommandImports' lookup case). Stdio.width and read_secret no longer fault in a wasm module (term_stdio runs on wasip1 and as a wasip2 command). Decision 0447's stage 4 results (sizes and TCP echo load against Rust and TinyGo) and a proposed stage 5 plan (WASI 0.3).
- perf (std/cron): `Schedule.next` skips a day that cannot match by arithmetic instead of a civil conversion through the zone: monthly_last 0.857 of robfig/cron's wall on linux/arm64 (was 3.82), fire times unchanged.
- wasm: in a wasip2/wasm command with tasks, a stdin read waits only for its own task: the reading task parks on the stdin stream's pollable and the others keep running, where before the whole instance blocked until input came (decision 0447 R2k, TestWasmCommandStdinParks).
- perf (crypto, otp): HMAC builds its padded keys a word at a time and SHA-1 finishes a digest with one append, so std/otp's SHA-1 codes are 1.071 of Go's wall on linux/arm64 (was 1.36) and 0.969 of its CPU.
- feature (std): `Duration.round` and `truncate` (Go's Duration.Round and Truncate), `Bytes.to_str_lossy` (each invalid UTF-8 byte U+FFFD, as std reads outside text) and `Bytes.to_valid_utf8(replacement)` (Go's ToValidUTF8), and `Db.begin(isolation:, read_only:)` with `sql.Isolation` (Go's TxOptions: a driver gets SET TRANSACTION after BEGIN; the in memory Db refuses writes in a read only transaction with 25006). Go's tests ported into the time, bytes and sql corpora (survey 2026-10-30 rank 13).
- fix (wasm): a wasip1 program reading a large piped standard input under node no longer stops with `input/output error`: node's WASI answers EAGAIN when the pipe is momentarily empty, and the runtime's stdin read now waits (1 ms doubling to 16 ms) and reads again (gotchas/wasm-stdin-eagain.md).
- std/idna: internationalised domain names (to_ascii, to_unicode; the Lookup, Registration, Display and Punycode profiles of x/net/idna with UTS 46 mapping, punycode and the joiner, hyphen and Bidi rules; Unicode 15.0.0 tables generated from x/net), checked against x/net on about 1,000 names and its punycode vectors (decision 0476, spec/std.md 61, std/changes/idna.md).
- wasm: `Proc.request_stop()` starts the two phase shutdown in a wasm program (decision 0447 R2j): `task.stop_requested()` is true, `task.stopping()`'s channel closes (one shared channel), and the grace period's end cancels main's root; a server in a wasip2 command drains and returns (websocket_stop leaves the unsupported list). It did nothing visible on wasm before.
- fix (wasm): a wasip2/wasm command or component imports only the WASI functions it calls: a UDP only program no longer imports wasi:sockets/tcp (nor a TCP program wasi:sockets/udp), and a program without sockets none, as decision 0447 R2h claimed but did not do; unused wasi:cli and wasi:random imports go too (TestWasmCommandImports, gotchas/wasm-component-imports-whole-block.md). The host grants the network from the imports, so this narrows what a command asks for.
- perf (memory, Linux): with XO_THP=dense (the default) the main thread's 1 GiB stack and TLS block are mapped MADV_NOHUGEPAGE like thread and fiber stacks (decision 0477): about 2 MB less max RSS in every program under THP=always (coll putget 8,696 to 6,612 KB on linux/arm64), push, self build and deep recursion within noise; XO_THP=kernel keeps the kernel's policy.
- fix (LLVM backend): builds with clang 16 to 18 work again (Ubuntu 24.04's clang 18 refused `-mllvm -pragma-unroll-full-max-iterations=32`, so every `--backend=llvm` build failed): the option, LLVM 19's, goes only to clang 19 or later and Apple clang 17 or later; an older clang gets no loop marked for a full unroll (decision 0338's Float loops), keeping its compile time bounded. scripts/gate.sh keeps the bootstrap's log of a failed fixed point (fp-log.txt; XO_GATE_FP_KEEP=1 keeps its whole output). TestSHA1HWDiff also runs on x86-64 (SHA-NI through LLVM and the native backend).
- perf (compiler, native arm64): `(x >> k) & (2^n - 1)` is one `ubfx` (was `asr` and `and`); a one word list element at a constant offset from an index (`table[c + i]`, Blowfish's S boxes) loads `[l + 24 + 8c, i, lsl #3]` with that base computed once per block (was an `add` of the index each load); `rt.slot_load` folds the List header and a constant index offset the same way. Instructions retired on the Mac: bcrypt hash and compare -11.9% and -11.8%, adler32 -12.7%, crc32 -1.1%, crc64 and fnv64a unchanged; xo's __text +4,128 bytes (+0.013%). xo bench --ab on linux/arm64: bench/perf/bcrypt hash B/A 0.836 (0.834 to 0.841), bench/perf/hash adler32 within noise (a 35 ms run). test/codegen/arith byte2 checks the ubfx.
- wasm: std/dns in a wasip2/wasm command (decision 0447 R2i): lookup_mx, lookup_txt, lookup_srv and lookup_addr (and a Resolver's server) over the command's own DNS client on wasi:sockets UDP, TCP after a truncated answer, resolv.conf and the hosts file read through its filesystem; dns_records and dns_no_tasks leave the unsupported list.
- wasm: std/udp in a wasip2/wasm command (decision 0447 R2h): listen, dial, read_from, write_to, write, local_addr, close and deadlines over wasi:sockets/udp; the component imports TCP and UDP interfaces only as the program uses them. udp_echo and udp_no_tasks leave the unsupported list.
- fix (http): http.reverse_proxy sends a request without a body on without one (httputil's outreq.Body = nil): a GET whose pooled connection the target had closed is now retried on a new connection instead of answering 502, and no empty chunked body is sent (std/changes/http.md; the http_reverse_proxy_ws flake).
- perf (crypto): SHA-512 and SHA-384 (`digest`, `hmac`, `Hasher`, Ed25519) run on arm64's SHA512 instructions where the CPU has them (every Apple CPU, Linux by AT_HWCAP; cpu.sha512_block, decision 0231's SHA-512 addendum, std/changes/crypto.md): 0.66 of the time on linux/arm64 (bench/perf/sha512, xo bench --ab).
- perf (crypto): SHA-1 (`digest(Sha1, ...)`, `hmac(Sha1, ...)`, `Hasher`, TLS 1.2's CBC MAC) runs on the CPU's SHA-1 instructions where it has them: arm64's SHA1 extension (every Apple CPU, Linux by AT_HWCAP) and x86-64's SHA-NI (cpu.sha1_block, decision 0231's SHA-1 addendum, std/changes/crypto.md): 0.214 of the time on linux/arm64 (bench/perf/sha1, xo bench --ab).
- compiler (native arm64 and amd64): decision 0465's Str views as projections (view_proj) are on by default: a view of a Str (a slice, trim, split part) takes no reference count where the Str it views outlives it, and is counted only where it must be owned; `XO_PASSES=-view_proj` turns it off. A program of views made and compared in place ran 0.92 of the time on the linux/arm64 host.
- std/norm: Unicode normalization (NFC, NFD, NFKC, NFKD, is_normalized; Unicode 15.0.0 tables generated from x/text), checked against x/text on every changed rune and 700 seeded strings; a program that imports it grows 292 KB (decision 0476, spec/std.md 60, std/changes/norm.md).
- std/cookiejar: a cookie jar with net/http/cookiejar's rules (set_cookies, cookies, clear; the clock a parameter), checked against the real package on seeded sequences (decision 0475, spec/std.md 59, std/changes/cookiejar.md).
- std/bufio: a buffered Reader over any Stream (Conn, ServerConn, TLS): read, read_until and read_line with a record limit, read_exact, peek, buffered; lines are views of the chunk read (decision 0471, spec/std.md 55, std/changes/bufio.md).
- std/charset: decode and encode UTF-16 (little and big endian, with a byte order mark), Latin-1 and Windows-1252, strict or lossy, WHATWG `lookup` of labels, and Go's utf16 code unit conversions; one source for every backend (decision 0470, spec/std.md 54, std/changes/charset.md).
- std/heap: Heap[T], a binary heap ordered by a comparison function with push, pop, peek, remove(i), fix(i, x) and a moved callback for position bookkeeping, Go's container/heap algorithm (decision 0472, spec/std.md 56, std/changes/heap.md).
- std/otp: hotp, totp (RFC 4226 and 6238; SHA-1, SHA-256, SHA-512; 6 to 8 digits), a constant time verify with a skew window, generate_secret and the otpauth:// uri (decision 0473, spec/std.md 57, std/changes/otp.md).
- wasm: a command's socket waits no longer pile up under wake loops (decision 0447 R2f, gotchas/wasm-wake-resubscribes-pollables.md): every repeatable socket call (read, write, accept, connect, readable) re-blocks on its existing subscription while the wait table is unchanged, instead of subscribing again on each wake, and setting a deadline ends only that connection's waits. Native HTTP/2 connection and stream records keep their sizes (704 and 416 bytes): the wasm park words are added on wasm only.
- wasm: http.Client keeps and reuses idle connections in a wasip2/wasm command, as natively (decision 0447 R2g): no dial or TLS handshake per request. std/changes/http.md.
- std/cron: parse a crontab spec (five fields, descriptors, @every, TZ=) and `next` fire time, a port of robfig/cron v3.0.1 with its daylight saving behaviour (decision 0474, spec/std.md 58, std/changes/cron.md).
- perf (memory, Linux): with XO_THP=dense (the default) the main thread's heap opens its first chunk by 2 MiB halves like every other thread's, instead of advising the whole 4 MiB chunk for huge pages at once (decision 0469, amending 0456): coll putget max RSS 10,704 to 8,696 KB on linux/arm64 (0.84 of v0.35.0), builds within noise.
- std/crc64 and std/adler32: Go's hash/crc64 (ISO and ECMA, slicing-by-8) and hash/adler32, `checksum` and `update` of each; Go's values on its golden strings and on pseudo random buffers (spec/std.md 51 and 52, std/changes/crc64.md and adler32.md).
- wasm: HTTP/2 in a wasip2/wasm command (decision 0447 R2f): http.Server serves h2c and HTTP/2 over TLS (ALPN h2, which R2e kept off), and http.Client speaks HTTP/2 there (ALPN h2, prior knowledge), one connection per request; a reader task per server connection and new runtime parks (rt3 wasi_park_wait/signal, rt9 wasi_sock_try_read/readable) stand in for the native wait on input or a signal. std/changes/http.md.
- std/csv: `csv.reader(file)` and `Reader.read()` read records from a File as they are asked for, in chunks, with `parse`'s options, records and errors (spec/std.md 16, std/changes/csv.md).
- std/bcrypt: Go's golang.org/x/crypto/bcrypt, `hash`, `compare` and `cost`, with Go's hash layout and error texts; one source for every backend (spec/std.md 53, std/changes/bcrypt.md).
- std/xml: `Reader` (`xml.reader`, `xml.raw_reader`, `next()`): tokens one at a time instead of a list, the same tokens and errors as `tokens` and `raw_tokens` (decision 0463; spec/std.md 34, std/changes/xml.md).
- wasm: TLS in a wasip2/wasm command (decision 0447 R2d, R2e): http.Server.with_tls and with_client_auth, https in http.Client (with_roots, with_cert) and tls.client run the native TLS code over wasi:sockets, HTTP/1.1 only (a TLS server in a command never lets ALPN choose h2, so a client that offers h2 gets HTTP/1.1); there are no system roots on wasm (pass roots). Goldens http_tls, http_tls_keys, http_tls_state, tls_client, tls_coalesced_finish, tls_deadline, tls_mtls, tls_peer_certs, websocket_tls, websocket_tls_deadline now pass as commands, and with http.Client in a command so do http_header_fields, http_server_limits and http_stream_body_h2 (on wasm its client negotiates HTTP/1.1 by ALPN, with the same output). A lookup a canceled task left no longer traps when its stream is dropped (resource has children).
- xo vet: XO0916, a warning when `time.format` or `time.parse` gets a layout that is a compile time string: each call parses the layout again (5.4 and 4.7 of Go's wall), a `const Layout` once (2.0 and 1.9); the note shows the const form, `// xo:allow XO0916 REASON` silences a cold call; std's own uses pass (decision 0464, kept Proposed and deferred to a later seed, no runtime change; spec/core.md code table, `xo explain XO0916`).
- wasm: a streamed request body in a wasip2/wasm command is sent while the response is read (full duplex, decision 0447 R2c): a wasm server record has a detached task scope that holds the sender, so http.Client.open with a body source, the reverse proxy and its WebSocket upgrade work as natively; a served request's remote_addr is the peer's address (was empty). Goldens http_pipe, http_reverse_proxy, http_reverse_proxy_ws now pass as commands.
- compiler: which calls make a program concurrent (the scheduler, poller and unwinding checks) now comes from declared effects for the network: every std function that declares `net`, `net.dial` or `net.listen` counts, the prelude's Net, Listener and Conn methods included, instead of a list of their names, so a new network module cannot be missed (as std/dns and std/udp were, b8a051ecf). Waits behind the coarser effects (sleep, standard input reads, child processes, Fs.lock) are one list in compiler/ssa/waits.xo, and internal/repotest TestWaitsClassified fails when a std function with no Xo body declares clock, stdio, proc or fs and the list does not say whether it waits.
- fix (compiler, std/dns, std/udp): a program whose only network is std/dns or std/udp (no task, channel or prelude Net call in its code) is built with the scheduler: before, the compiler did not count those modules' network as concurrency, so a std/udp only program did not build (a missing runtime export) and a std/dns only program died on the first SIGTERM without its defers, against core 7.5. A call of a std function that declares a network effect now counts. A std/dns lookup also unwinds within 100 ms of a cancellation (the second signal) instead of at its timeout, and flushes standard output before it waits.
- wasm: http.Client works in a wasip2/wasm command over wasi:sockets (decision 0447 R2b): the native client's own code dials, writes requests and reads responses, streamed bodies included, so it behaves as natively; a wasi:http component keeps the host's client. Whether a build is a component is now decided while building (native/llrt/wasiworld.component(), a second build only for a component), so neither world's calls reach the other's module. Not on wasm yet: https, HTTP/2, the connection pool (each request dials), and full duplex (a streamed request body is sent before the response is read; R2c). Goldens http_client, http_client_body_reader, http_client_policy, http_client_stream, http_fault, http_form, http_gzip, http_gzip_responses, http_server, http_server_request, multipart_basic, http_client_responses, http_stream, websocket, websocket_deadline now pass as commands.
- perf (native runtime): in a program with no concurrency in its code (main on its own thread, no workers), a wait on the netpoller wakes as soon as the poller sees its event instead of at the poller thread's next tick (0.5 ms and up): such a program's poller thread waits in epoll or kqueue itself.
- perf (compiler, opt-in): `XO_PASSES=+view_proj` (decision 0465 step 1, while the decision is Proposed): a Str view is a projection of the Str it views, so a view the reference counting can borrow takes no count (a program of slices compared in place 0.92 of the time on linux/arm64); XO0915 checks such a view against its source's release. Off by default.
- wasm: http.Server serves HTTP/1.1 in a wasip2/wasm command (wasmtime run -S inherit-network): the native server's own code runs on wasm, with wasm arms only under it (connection I/O over wasi:sockets, runtime records, the clock), so its responses are the native server's byte for byte; goldens http_wire, http_multipart_stream and http_stream_body pass on both; native_sql now runs in a command too (its driver reached the native allocator). Fixed on the way: a listener freed without Listener.close could trap at exit ("resource has children", gotchas/wasi-resource-children-drop-order.md; unreleased, from a2143e8bc). No HTTP/2, TLS, peer address or idle parking on wasm yet; the HTTP goldens that also use http.Client wait for the client in a command (decision 0447 R2a, R2b).
- std/cbor (decision 0468, spec/std.md 50): RFC 8949 CBOR, `cbor.decode` and `cbor.decode_prefix` (definite and indefinite lengths, depth limit, UTF-8 and repeated key checks), `cbor.encode` (preferred serialization, deterministic map order), `cbor.diagnostic`, and the JSON bridge `to_json` and `from_json`, over a `Value` tree that holds the whole data model. RFC 8949 Appendix A corpus and a 1,500 case fuzz differential against fxamacker/cbor (its own module under internal/stdtest/cborref), fresh seeds in `TestCborFuzz`; timing row in bench/perf/cbor (0.26 to 0.62 of that package's wall).
- std/jpeg (decision 0467, spec/std.md 49): Go's image/jpeg decoder over whole buffers, `jpeg.decode` and `jpeg.decode_config`: baseline and progressive, all chroma subsampling ratios, restart intervals, Adobe CMYK, YCCK and RGB, Go 1.26's integer IDCT, so planes and error texts match Go. Corpora from Go and a 350 case fuzz differential, with fresh seeds in `TestJpegFuzz`; timing row in bench/perf/jpeg.
- perf (memory, Linux): the link from std's store leaves out the local symbols of std's dead sections that no relocation names as it reads each object, as std's half already did: a first build's link peaks lower (coll 188 to 183 MB, the HTTP server 213 to 202 MB, one run each), edit builds unchanged, the output unchanged (decision 0448).
- perf (memory): the first build with a new xo, or after std changes, no longer reads the whole xo executable at once to hash its identity, and under separate compilation no longer keys std's bodies or parses all of std for their key: darwin coll's first build max RSS 170 to 111 MB (the same as the next build), its ssa phase 574 to 74 ms; outputs unchanged (decision 0448).
- std/png (decision 0466, spec/std.md 48): Go's image/png over whole buffers, `png.decode`, `png.decode_config` and `png.encode` with Go's image types, pix layouts and error texts, byte exact encode at every compression level. Corpora from Go (its test images, changed copies, Go encoded images) and a 1,000 case fuzz differential, with fresh seeds in `TestPngFuzz`; timing row in bench/perf/png.
- scripts/shipped-in.sh REV...: the first release tag containing each revision (or unreleased), the source of every "Shipped in" or "since vX" claim (agent-tools.md "Origin claims").
- wasm: standard input past about 4 KiB of buffered input is no longer corrupted on wasip1/wasm and wasip2/wasm (never released: standard input on wasm came after v0.36.0, b16428830): growing a runtime buffer (rt.heap_large_resize) read its old size and copied its bytes from 8 bytes before the block (gotchas/wasm-heap-large-resize-prefix.md). Runtime blocks a wasm program gives back are now reused (free lists by power-of-two size) instead of never freed: each standard input read leaked 64 KiB. Golden stdin_long_line.
- perf (memory): the native heap keeps freed large mappings for reuse only up to a quarter of the bytes the program has in use, so a small program no longer carries several megabytes of cached pages: coll putget max RSS 0.761 (darwin) and 0.847 (linux/arm64), push 0.644 and 0.762 (push wall 0.664 on linux/arm64); xo's own builds within noise (decision 0448).
- wasm: `task.stopping()` builds (it failed with "the wasm backend does not support the call `rt.task_stopping`"): a channel that never closes, since WASI has no signals to request a stop; `http.Server.serve` used it, which stopped every HTTP server from building for wasip2/wasm. Golden stop_chan_open.
- perf (memory and speed): a list or string that grows past the heap's size classes reserves room for four times its size, not twice, so the growth curve of decision 0452 copies it less often than the old doubling did: darwin coll push wall 0.863 and max RSS 0.741 of v0.36.0 (it was 1.152x of v0.35.0's wall), putget and update max RSS 0.952. On linux/arm64 ab-host (3 rounds): push wall 1.010 (within noise), max RSS 0.763; putget wall 1.011 (within noise), max RSS 0.880; the self build wall 1.006 (a 3-round "worse" under 1%, 2 of 3 rounds loaded), max RSS 1.001.
- FIX (native, Windows): a task preempted on a busy machine no longer resumes with a wrong integer value (about 1 in 100 runs of async_preempt_regs under load): the monitor sends the thread to xo_async_stub, which saves the thread's own registers and flags, parks the task, and restores them, as Go's preemptM does, instead of restoring the CONTEXT GetThreadContext read (decision 0318's 2026-11-03 addendum).
- wasip2/wasm commands have TCP (decision 0447, wasi:sockets 0.2): `Net.listen`, `Net.dial`, `Net.dial_timeout`, `Net.lookup_host`, `Net.only`, `Listener` and `Conn` with deadlines, with the native targets' NetErr values; run them with `wasmtime run -S inherit-network=y` (and `-S allow-ip-name-lookup=y` when the component imports name lookup). HTTP, TLS, UDP and DNS records over sockets in a command are not yet available (XO1515 now names only processes, and files or sockets in a `wasi:http` component). TestWasmCommandGoldens now tries every golden; wasm_cmd_unsupported.txt lists the 67 a command cannot run yet.
- perf (memory, Linux): std's half for an ELF link no longer keeps its dead sections (about 30,400 of coll's 51,600, one per std function the program does not use): in use at the link's peak falls from 16.2 to 12.7 MB, the output unchanged (decision 0448). linux/arm64 edit builds: max RSS coll 0.873, conc-spawn 0.850, the HTTP server 0.904; wall 0.972, 0.949, 0.955.
- perf (memory, Linux): an ELF link through std's half holds about half the memory at its peak (in use at link.resolve 29.3 to 16.9 MB for coll, output unchanged): std's half no longer keeps the local symbols of its dead sections that no relocation names (78,725 of coll's 105,356 symbols are dead sections' locals), so its file is smaller too, and the section strip no longer copies std's section lists to mark sections dead that already were (decision 0448). linux/arm64 edit builds: max RSS coll 0.896, conc-spawn 0.930, the HTTP server 0.927.
- perf (memory, Linux): an ELF link through std's half no longer allocates an empty relocation list per section (std's half has about 51,600 sections and 3,500 relocations for a small program): the decoded half falls from 18.2 to 11.3 MB at the link's peak (decision 0448). linux/arm64 edit builds: max RSS coll 0.942, conc-spawn 0.903, the HTTP server 0.974; wall 0.983, 0.975, 0.943.

- wasm: a wasip2/wasm command reads and writes files through `wasi:filesystem` 0.2 (decision 0447): compiler/wasm rt8.xo maps the preview 1 file calls the runtime makes (open, read, write, close, stat, readdir, mkdir, rmdir, unlink, rename, readlink, symlink, set times) onto the host's preopened directories `.` and `/` (`wasmtime run --dir .::. --dir /::/`), so files are no longer XO1515 in a command (they stay XO1515 in a `wasi:http` component). The wasm assembler now refuses a function name given twice (an import named like a runtime function had taken its calls; gotchas/wasm-runtime-duplicate-func-name.md). TestWasmCommandGoldens passes the preopens, the environment and argv[0] as the Node runner does: every one of the 445 wasm goldens it tries now runs as a command (17 more, the file ones).
- FIX (compiler): a value whose raw address (`raw.data`, `raw.bytes_addr`, `rt.obj_addr`) is taken stays alive to the address's last use in the function, so std code such as `f(raw.data(s), s.len())` no longer reads freed memory when `s` was released inside the call's own arguments (decision 0460, Accepted 2026-11-02; the class behind the five std use-after-frees the 2026-11-02 race stress found). `XO_PASSES=-addr_keep` turns it off.
- perf (memory): a small build runs its parallel stages on fewer tasks: a module's inliner, passes, landing pads, insert_rc and code generator take at most 2 + functions / 1024 tasks and the parse prefetch 2 + files / 64, since each task on another worker thread kept its own heap chunks (decision 0448). linux/arm64 edit builds, 12 cores: max RSS coll 0.934, conc-spawn 0.976, the HTTP server 0.954, wall unchanged; the self build keeps every task. XO_EMIT_JOBS still sets the count.
- feature (wasm): `--targets=wasip2/wasm` builds a program without `http.serve_component` as a `wasi:cli/command` 0.2 component (its `wasi:cli/run` export runs main; arguments, environment, stdin, stdout and stderr through `wasi:cli`; a status other than 0 is exit's err) instead of XO1516; 428 of the 445 wasm goldens run under `wasmtime run`, the 17 others need files (XO1515). Decision 0447 stage 3.
- fix (wasm): reading standard input works on wasip1/wasm (`fd_read`) and in a wasip2 command (`wasi:cli/stdin`); it faulted before.

## v0.36.0 (2026-11-02)

The summary below covers a8087860b (0.35.0's version commit; the v0.35.0
tag is that commit plus the run cache fix) to the release commit. Speed and
memory figures are `xo bench --ab` results or committed results files,
cited by file and line; every change is listed under "Every change in
0.36.0".

### Known issues

- **/alloc in a 4 KiB page VM.** bench/perf/jitter's /alloc on the first
  linux/arm64 host (a Linux VM on an M4 Pro, 4 KiB guest pages) runs at
  0.966 and 0.953 of v0.35.0's requests a second at 32 and 256
  connections, with about 4.5% more CPU a request, in two jobs
  (bench/results/alloc-regression-2026-11-02.md:74-114, finding 9). The
  same servers on the Mac (darwin, 16 KiB pages) are level with v0.35.0
  in requests a second (0.995 to 1.015), with 1 to 4% more CPU a request
  in a quiet-window job (same finding), and the stack phases behind the gap cost under 1% on
  bare-metal Graviton 4 (bench/results/stack-phase-2026-11-02.md:89-114),
  so this ships as a known cost of that VM (owner, 2026-11-02). The part
  that was Xo's, prologue stores that crossed a 4 KiB page at one fiber
  stack phase in 256 (0.83 of v0.35.0 before), is fixed (decision 0459,
  bench/results/stack-phase-2026-11-02.md:154-176).
- **Windows preemption under load.** With this release's fix for lost
  registers (below), 8 of 256 runs of async_preempt_regs beside CPU
  burners on windows/amd64 still print a wrong integer sum (0 of 128 with
  `XO_PREEMPT=0`); the cause is open
  (knowledgebase/gotchas/windows-preempt-context-overwrite.md:31).

### Coming in the next release

- Decision 0460 is accepted: the compiler will keep a value alive past the
  last use of a raw address taken from it, the class of use-after-free bugs
  fixed below. In 0.36.0 its lint, `XO0915`, finds them (Tools).

### Language

- Valued enums (decision 0269): `enum Code: Int { Ok = 200, Missing = 404 }`
  and `enum Level: Str { Low = "low" }`, with `value()`, `E.from(v)`,
  `E.all()` and Json by value; a `const` in a pattern matches by equality
  (XO0430 for a misspelled one); a C `enum` binds as a valued enum.
- An effect variable shared by several callback parameters is the union of
  their effects (decision 0432), and effects can no longer leak through a
  struct's effect parameter (a program that leaked one now fails XO0701).
- `List.filter_map`, `UInt64.from_bits` and `to_bits`; `${x:?}` uses a
  type's own `debug()`.

### Breaking

- std/uuid's `Uuid` fields are private (XO0605; decision 0440).
- `Net`, `Proc` and `Fs` gain `interfaces()`, `usage()` and
  `children_usage()`, and `disk_usage()` (decision 0426): a type
  implementing one adds them.
- `use go`: a Go library that records its caller now sees the Xo line, so a
  program that added `zap.add_caller_skip(1)` for 0.35.0 drops it. Bindings
  are rebound once (format 34).

### std

- HTTP: mutual TLS on TLS 1.3 and 1.2, server and client (decision 0433);
  HTTP/2 without TLS (h2c) and `H2Config` (decision 0434); trailers on
  HTTP/1.1 and HTTP/2; full duplex with `http.pipe()` (decision 0444);
  `http.Status` and its 62 constants; idle keep-alive connections, plain,
  TLS and HTTP/2, park without a fiber stack (decision 0449: 40,000 idle
  HTTP/1.1 connections in 293 mappings and 255 MB, knowledgebase/decisions/
  0449-idle-connection-memory.md:202-205; 40,000 idle TLS connections in
  752,584 kB, :261).
- wasm: `http.serve_component` builds a whole `wasi:http` 0.2 component
  that `wasmtime serve` runs as it is, with `handle_stream`, trailers and
  `http.Client` inside it (decision 0447).
- Deadlines on `Conn`, `ServerConn`, `TlsConn` and `WsConn` (decision
  0430), and `task.deadline`; WebSocket `on_ping`, `on_pong` and `pong`.
- New: std/deque, `backoff.retry_notify`, `read_mapped`,
  `Net.interfaces`, `Proc.usage`, `ProcOutput.usage`, `Child.wait_usage`,
  `Fs.disk_usage`, `debug.mem_trim`.

### Tools

- `xo test` replays a passed run (` (cached)`, decision 0439), links std's
  test variant (decision 0436), and parses only the std bodies it needs:
  an edit's `--std-module` run on linux/arm64 takes 0.58 (base64), 0.512
  (url) and 0.406 (json) of the wall time it took before
  (knowledgebase/decisions/0436-std-test-variant.md:78-83).
- No silent success (decision 0437): `xo test` names its skips, an unknown
  `--std-module` exits 2, `xo query` outside a module exits 2.
- `xo bench --ab` runs 3 rounds by default and takes `--early`; `xo dev size
  --by-cause` shows a program's code by cause.
- Windows: an edit's link reads std from a cached half and the PDB is
  written while the program runs.
- `xo vet --cost` reports `XO0915`, a raw address (`raw.data`,
  `raw.bytes_addr`, `rt.obj_addr`) used after its value was released in
  the same block (decision 0460); std's own code is checked with
  `--cost-std`, and cmd/xo's tests fail on a new one.

### Code size, speed and memory

- xo's own code (native arm64 `__text`, stage 2) from 71.4 MB (the
  cycle's first measurement, 2026-10-30) to 32.8 MB:
  struct zeros from one function per type, shared landing pad tails
  (bench/results/landing-pads-2026-10-31.md:26-28), static zero images, and
  retain thunks (bench/results/rc-thunk-2026-10-31.md:36-38: the self build's
  wall 0.843 and max RSS 0.843 of its base on linux/arm64).
- Small builds use less memory: a warm or edit build of coll on the Mac
  from 84 MB to 46 MB of RSS over five changes (the decision 0448 and 0453
  entries below, each with its own measurement).
- Linux: huge pages follow density by default (decision 0456; 2,000 held
  TLS connections under THP always: 63 to 64 MB RssAnon against 125 to 138
  MB with the old behavior and 87 to 95 MB for Go,
  bench/results/thp-dense-2026-11-02.md:80).
- Runtime locks on Linux spin longer before a futex sleep: +3.1% req/s at
  256 connections on linux/arm64 (bench/results/lock-spin-2026-11-01.md:20).
- A list of elements over 256 bytes starts with one slot: 300 TLS
  connections' save lists 2,200 to 560 kB (bench/results/
  list-floor-2026-11-01.md:7).

### Fixed bugs, with the release that shipped them

Each line names the first release with the bug (found by reading the
history: the commit that brought the faulty code, and the first tag holding
it). Bugs that came and went within this cycle are not listed.

- Security: a hostile archive crashed a native program in untar or unzip
  instead of returning an error (a zip whose local header fell before the
  data, a tar or PAX time past 2262, a zip NTFS time with its top bit
  set); each now gives Go's answer, and several other archives read as Go
  reads them (std/changes/archive.md): since v0.11.0 (the native port,
  dbd0ec952); a cut zip directory's error text since v0.24.0.
- The Go backend's json decode now fails on a duplicate key's replaced
  value of the wrong type and on a number out of Float's range, matching
  Go and the native backends; `json.compact` and `json.indent` accept such
  numbers as Go does (std/changes/json.md): since v0.7.0.

- Native dial on Linux could return a connection that was never made (the
  socket watched before connect, then SO_ERROR 0 taken as done): since
  v0.7.0 (the C runtime; ported unchanged to Xo in v0.12.0).
- Go backend: two builds of one program at the same time broke each other's
  build tree; `use go`: two binds at the same time failed XO1101: since
  v0.7.0.
- Go backend: an Xo fault in a Go callback that Go recovers logged a raw
  value: since v0.7.0.
- Type checking: a function could perform effects it did not declare
  through a struct's effect parameter: since v0.11.0.
- Native server: a 431 reply closed without a lingering read, so the client
  could see a reset instead of the reply: since v0.12.0 (413: v0.35.0).
- `XO_PROF=cpu` undercounted samples (on macOS about 0.14 of the CPU time):
  since v0.18.0. The heap profile counted a grown big block at its first
  size: since v0.18.0.
- Linux `-s` builds kept Xo's function names in the symbol table: since
  v0.19.0.
- Miscompile (arm64): a loop's `var` Bool set from a compare with a value
  read at the loop's top could end the loop after one turn: reachable since
  v0.19.0.
- Runtime: an idle main thread could lock the park of a finished inline
  task's freed context: since v0.24.0. LLVM split builds at -O2 could skip
  main's defers after a fault: since v0.24.0. Go backend: a server stop did
  not wait for upgraded WebSocket connections: since v0.24.0.
- `${x:?}` printed a user type's derived form instead of its own `debug()`:
  since v0.24.0 (std's `Uuid` since v0.34.0).
- HTTP/2: a `handle_stream` request whose trailers arrived in a later read
  than its last DATA frame hung: since v0.25.0.
- Miscompile (arm64, slp_f64): two Float stores to a list element paired
  past a read of the same element through another index: since v0.25.0.
  Two slp_f64 build failures ("reads virtual register N before it is
  written"): since v0.25.0.
- A `while true` loop whose exit carries values failed to build when a call
  in it faults only on some targets: since v0.25.0. The heap snapshot's own
  reading of debug information was sampled as the program's: since v0.25.0.
- `debug.mem_total` returned 0 on Windows: since v0.26.0.
- darwin LLVM builds in a directory with a comma in its path failed to
  link: since v0.29.0 (v0.18.0 with `--lto`).
- The cleanup cache keyed `-s` and `--no-preempt` builds as default ones
  (no wrong output found): since v0.33.0.
- `Net.lookup_host` of a name with no address did not say `no such host`,
  and `go.out[T]()` of a List or Map allocated `[]any`: since v0.35.0.
- Windows: a dial to `localhost` with a server listening on 127.0.0.1 only
  waited about 2 s for `::1` first (dials now race the two address
  families, decision 0462): since v0.7.0.
- Windows: asynchronous preemption could lose a preempted task's registers
  under load (hangs, C0000005, wrong values): since v0.25.0.
- Memory read after it was freed, found by the 2026-11-02 race stress and
  `XO0915`: a chunked request body and an HTTP/2 response's
  content-length, since v0.12.0; fault traces, crash reports and the
  runtime's error messages, in every release with them; inflating a back
  reference that grew the output and a WebSocket client frame's mask key,
  since v0.34.0; the resolver configuration and hosts file, since v0.35.0.
- A select's word send arm could release its channel, and a word receive
  arm its select, before the runtime call that used them returned (found
  by ThreadSanitizer on Linux; first release not traced).

### Every change in 0.36.0

- FIX (std/rt json, Go backend): a typed decode reads a duplicate key's replaced value as Go and the native backends do (a replaced value of the wrong type fails), `decode[json.Value]` of a number out of Float's range fails instead of giving Null, and `json.compact` and `json.indent` check syntax only, as Go's do. Gate: internal/gen json_fast. std/changes/json.md.
- FIX (std/archive, security): untar and unzip of a hostile archive no longer crash a native program (an index out of range on a zip local header before the data, an integer overflow on a tar or PAX time past 2262 or a zip NTFS time with its top bit set); each gives Go's answer, 64-bit fields are read with a wrapping shift, and tar's padding end, PAX global headers, old GNU sparse maps and special headers, and zip's directory count, cut local headers, non UTF-8 names and unknown Unix file types now read as Go reads them. Found by the archive fuzz harness (internal/stdtest/archivefuzz_test.go, 2,010 corpus cases on arm64, LLVM and the Go backend). std/changes/archive.md.
- FIX (native): `net.dial` of a name with IPv6 and IPv4 addresses races them as Go's dual stack dial does, the second family 300 ms after the first (decision 0462). On Windows, where localhost is ::1 first and a refused connect takes about 2 s, every dial to localhost with an IPv4-only listener cost 2 s (golden tls_coalesced_finish: 84 s, past its 60 s timeout under load); now 300 ms at most. Since v0.7.0.
- fix (native, LLVM): a select's word send arm keeps its channel, and a word receive arm keeps its select, alive until the runtime call that uses them returns; both were released as soon as their address was taken, so a send arm whose channel had no later use could free it while select still read it (TSan use-after-free in select_arm_order under --race on Linux). A select's receive arm now takes the word path whenever its element is a word (it was decided from a checker type id read as an SSA type, so it varied with unrelated types). Codegen pattern test test/codegen/selectrc; gotcha obj-addr-handle-released-early.md.
- perf (native, amd64): a two word copy into the stack whose first word sits at 8 mod 16 copies that word alone, so no 16 byte movdqu store into the stack straddles a 4 KiB page (the amd64 form of the arm64 save pair fix): 82,849 such stores in xo for linux/amd64 to 0, .text +0.08%. bench/results/stack-phase-2026-11-02.md "amd64".

- perf (native, arm64): callee saved registers are saved from a 16 byte aligned offset, so no register pair straddles a 4 KiB page. At one stack phase in 256 a pair did, and on a Linux VM on Apple silicon that cost /alloc 36% more CPU a request: 0.36's /alloc gap, which a 208 byte smaller frame upstream moved onto such a phase (decision 0459). `XO_STACK_SHIFT=N` moves every fiber's first frame N bytes lower to check a cost against the stack's address.
- perf (native http): a Response no longer carries the wasm-only stream field decision 0447 added (/alloc on linux/arm64: req/s +12% at 32 and 256 connections, CPU a request -11%).
- native http: a keep-alive connection whose 20 ms linger timed out parks at once on later idles until it is busy again (decision 0449), so slow keep-alive traffic holds less memory (30 ms think time at 2,000 connections: 70 MB to about 60 MB).
- Native: rt.static_word's and rt.sys_words' tables are 128 byte aligned, so which runtime words share a cache line pair no longer changes with unrelated code and data (decision 0459; no speed change measured). `XO_DATA_SHIFT=N` links a Linux program with N bytes of zeros before its .data, to measure the same code with its data moved: on /alloc a 64 byte shift moved CPU a request by 1%, so 0.36's /alloc gap is not .data false sharing.
- FIX (native http): an HTTP/2 request whose trailers arrived after its last DATA frame, in a later read, no longer hangs a `handle_stream` handler waiting for the body's end (the trailers frame now wakes it, as END_STREAM on DATA did). Present since the HTTP/2 server landed (v0.35.0 included).
- FIX (perf, native http): an idle plain HTTP/1.1 connection parks only after 20 ms without a request (decision 0449). The 2 ms gap rule misjudged busy connections under load on Linux, which parked on most requests: bench/perf/jitter /alloc ran at 0.78 (32 connections) and 0.65 (256) of v0.35.0's req/s, now 1.02 and 1.03.
- Native Linux: huge pages follow density by default (decision 0456, XO_THP=dense, v4): heap chunks are mapped MADV_NOHUGEPAGE, a thread's first chunk opens 2 MiB at a time with the second half advised MADV_HUGEPAGE once the first is used up, the main thread's first chunk takes huge pages at once, and a chunk a thread uses up and its next take them too. An idle server's threads no longer fault whole 2 MiB pages for a few KiB under THP always. XO_THP=kernel restores the old behavior, XO_THP=off still turns huge pages off. 2,000 held TLS connections under THP always (WSL): 63-64 MB RssAnon against 125-138 with XO_THP=kernel (Go 87-95). The landed change against its parent (8098fee7d), linux/arm64 always, 5 rounds: self wall 1.0 (0.993-1.006), CPU 1.003, max RSS 1.01; coll edit wall 1.014 (1.004-1.017), max RSS 0.904. Before landing, linux/amd64 madvise: coll edit 0.928, max RSS 1.145.
- Heap profile (decision 0458): a freed sample folds into an aggregate by stack and size and its slot is recycled, so a program that allocates past the sample table's size is counted whole (alloc_space and alloc_objects exact; 'samples lost' only when live blocks fill the table). The raw file's heap section is type 18 with a count per record; `xo prof` still reads type 17; an older `xo prof` skips type 18 and says "holds no samples" (exit 1). 400,000 short lived lists at rate 1 against 262,144 slots: 0 lost, 400,000 objects.
- Native arm64: slp_f64 no longer drops a Float it packed when another pack reads its two lanes in the other order: the second pack built its operand from the scalars the first had replaced, and the build failed ("reads virtual register 21 before it is written", progen.Alias seed 387). Those lanes are now extracted after their pack.
- Native arm64: slot_group no longer leaves a frame larger than 504 bytes or 4 KiB when only its unused slots took it there; the register allocator allocates such a function again without its runs. HTTP/1.1 /alloc had lost about 22% of its requests a second to http.respond's larger frame (regression B, 2026-11-02).
- A separately compiled build (the default since 2026-10-28) no longer reads and hashes std's variant facts file (2.09 MB) on each of its backend cache id lookups: the id names a facts file that is a cache entry by its key alone, but the stamp read it whenever the entry's time was within the 2 s settling window, which the backend cache's touch keeps setting (33 to 41 MB read per warm build). Mac coll warm --ab: wall 0.979, instructions 0.997, max RSS 0.99.
- Native Linux: heap chunks are whole again, as decision 0455 says; f5392f175 started Linux's first chunks small too (256 KiB, grown in place), which cost conc-spawn's edit 2 to 3% wall with no RSS gain there.
- Ownership: a loop that pushes to the empty literal's list (a struct's omitted list field, or `[]`) no longer copies it into a new list before the loop when it was not provably unique there (compiler/ssa rc.xo loop-entry reuse): a loop that never runs allocates nothing; each push keeps its own check.
- Native darwin: a heap record's first bump and page chunks start with 256 KiB accessible inside their 4 MiB mapping and extend as they fill (decision 0455), so a small build's mapped heap tracks its live heap: coll's warm build heap counter 78 to 86 MB down to 33 to 36 MB; Mac --ab wall 0.988 and 0.995, alloc mixed 0.987, strings 0.992, self 0.996. Mac RSS and footprint do not move. Linux keeps whole chunks (conc-spawn wall 1.020 to 1.027 there with no RSS gain).
- Native arm64: a write of a Str, List or other reference field of a list element (`xs[i].name = s`) also stores in place (take_in_place stage 2): load the old value, store the new one, release the old, instead of moving the element.
- std/http (wasip2/wasm): in a `wasi:http` component a `handle_stream` route reads the request body from the host as it arrives, `BodyReader.trailers()` has the request's declared trailers, and an `http.stream` response goes to the host as it is written, its `set_trailer` trailers after the body (decision 0447).
- Native arm64: writing one scalar field of a list element (`xs[i].f = x`, or a `var` method setter such as `xs[i].set_done(true)`) stores that field in place instead of moving every word of the element out and back (pass take_in_place): a 14-word element's setter is ldr, orr, str; xo's `__text` -75,800 bytes.
- Fixed a native arm64 build failure (`reads virtual register N before it is written`) in Float code that slp_f64 vectorizes: a pack whose lane an unvectorized instruction read before the pack. The code is from v0.25.0 (eff7996a8); it first failed after 4f3a667a4 (2026-11-02).
- Native arm64: a retain outside loops is one `bl` to a retain thunk for the object's register (one per register, x0 to x28), not a `mov x16` and a `bl` to one thunk: 4 bytes per call site. xo's `__text` 33,946,260 to 32,764,092 bytes (-3.5%; 295,571 call sites).
- Fixed a native arm64 link failure in separately compiled builds (the default once std's variants are cached): a fault exit's shared zero image could name a string literal of another part, a symbol local to that part's object (`xo: link: xo_..._str0_l is not defined`, byref_struct). `TestSepcompGoldens` builds goldens against std's variants.
- Go backend: `internal.crypto_op("rt.list_swap_at")` runs the native probe's swap, so the golden list_swap_guard prints `in range: 0` and faults on the second index as native does (it faulted with an unknown op). scripts/coll-diff.sh with REF=llvm compares a golden's Go run against its want_go.txt (a pinned gap: native_sql's Postgres driver, decision 0278 point 9), skips a Go run that timed out (map_log_model takes about 7 s on Go on the Mac and passed a 120 s limit on a linux host at load 25), and refuses to run without `timeout` (macOS), where every run read exit 127.
- `xo refs FILE:LINE:COL` finds a declaration's uses in every module under the root, as `xo refs NAME` does: a position checked only its file's directory, so compiler/check's `Obj.iface` by position listed 13 of its 33 references (none in compiler/ssa, gen or cli). The modules are filtered by the name spelled at the position.
- XO_THP=off (decision 0454): a native program on Linux advises MADV_NOHUGEPAGE on the heap's mappings, so a sparse heap is not backed by 2 MiB pages where THP is `always`: 2,000 held TLS connections 95 to 108 MB -> 40 to 56 MB, a CRUD server's peak RSS 71 to 99 MB -> 21 to 28 MB; the self build costs 7.5% CPU, so the default is unchanged. Also advised (2026-11-02): a thread's stack, the main thread's TLS block and 1 GiB stack, and the main heap's startup chunks (Lang 2's density report found 12 to 14 MB of huge pages left); at 2,000 TLS connections the large mappings no longer hold huge pages under XO_THP=off.
- Fixed a native arm64 miscompile: two Float stores to adjacent fields of a list element (`vs[j].z = ...; vs[j].w = ...`) were paired into one store after a read of the same element through another index (`vs[i].z` with `i == j`), so the read saw the old value; since v0.25.0 (slp_f64, decision 0323). Golden `slp_alias_store`.
- Fixed a native arm64 miscompile: a loop whose `var` Bool is set from a compare with a value read at the top of the loop (`let n = s.len(); s.add(x); c = s.len() != n`) could leave after one turn, because the compare ran after the moves into the loop header and saw the new value. `XO_PASSES=-thread_cset` works around it on older versions. Golden loop_compare_moved.
- Runtime locks on Linux spin longer before they sleep (decision 0324): an HTTP server under
  256 connections +3.1% req/s on linux/arm64 with p99 -1.5% and p99.9 +2.9% (10 rounds, ranges
  overlapping), `xo build` of xo 1.9% faster on linux/amd64; other cases within noise
  (bench/results/lock-spin-2026-11-01.md).
- std/http: `http.Client` works in a wasi:http component (`--targets=wasip2/wasm`, decision 0447):
  requests go through the host's `wasi:http/outgoing-handler`, with native's redirect, Net.only and
  gzip behavior. A request blocks its instance and holds the body whole for now; see std/http's log.
- Small builds touch less of xo's own code (decision 0453): xo now ships a layout file that puts the
  functions a small build runs together. A warm or edit build of coll 64 to 59 MB RSS on the Mac
  (117 from 128 MB on linux/arm64), conc-spawn 56 to 53 MB (101 from 109 MB).
- `debug.mem_trim` also unmaps the heap's cached large blocks of 2 MiB and over, and xo's phase ends use it (decision 0448): a warm or edit build of coll 51 to 46 MB RSS on the Mac (footprint 32 to 31), conc-spawn 44 to 40 MB (27), and about 8% less on linux/arm64 with the same wall.
- Small builds: std's records relocate without copying the lists that do not change, std's facts go once the SSA is built, and a Mach-O relocation is 16 bytes, was 48 (decision 0448). A warm or edit build of coll 59 to 51 MB RSS on the Mac (footprint 40 to 32), conc-spawn 52 to 44 MB (33 to 27).
- Small builds use less memory (decision 0448): a warm or edit build of coll 84 to 66 MB RSS on
  the Mac (footprint 52 to 41), 157 to 130 MB on linux/arm64 and 4% faster there; conc-spawn 75 to
  56 MB on the Mac. The checker kept up to five lists of every std object; it now touches two, and
  each object is about 20% smaller.
- Lists of big elements start at one slot: a new list whose elements are over 256 bytes has room for 1, not 4 (decision 0452 addendum; obj.xo, LLVM, arm64 and wasm agree). A TLS connection's one-element List[Conn] took the 8,184 byte class; in use on 300 TLS conns: tlssrv.save 2,200 to 560 kB, total 3.43 to 1.85 MB. The first growth goes to 4, so growing from 1 costs one extra copy (alloc bign 1.046, noise); self build RSS 0.979 better (bench/results/list-floor-2026-11-01.md).
- Small builds on Linux: a warm or edit build's peak memory falls about 10% (coll, linux/arm64:
  171 to 154 MB) and the build is about 1% faster: std's cached half no longer stores the raw
  relocation and symbol tables the link has already read (decision 0448).
- Self build on the Mac: the heap counter's peak falls 10% (about 3930 to 3540 MB,
  decision 0448): the rewrite of the weak symbols frees each part's text as it copies
  it. Linux's max RSS and wall are unchanged.
- std/http (decision 0449 stage 1c): an HTTP/2 connection whose idle park
  was refused re-reads before waiting; a request that arrived as the park
  was tried could go unanswered until a deadline (TestH2Diff, under load).
- PERF (native arm64): a retain in a large loop (over 256 SSA values in its
  innermost loop) calls the retain thunk too (pass rc_thunk_loops); smaller
  loops stay inline. xo's stage 2 __text 35,639,004 to 33,811,420 bytes
  (-5.1%); self build wall 0.964 and CPU 0.941 on linux/arm64 (3 rounds);
  bench/perf/http unchanged.
- A growing List uses all of its heap block, as Go's append does (decision 0452):
  `bench/perf/alloc grow` wall 0.922; xo's self build max RSS 0.986 (3 rounds).
- PERF (native arm64): spilled values of a struct copied word by word
  take neighbouring stack slots (pass slot_group), so the copy can use
  32 byte moves. xo's stage 2 __text 36,521,044 to 35,630,348 bytes
  (-2.4%), frames +2.8%; HTTP req/s up about 0.6% in 3 rounds of
  bench/perf/http on linux/arm64.
- PERF (native arm64): a `var` parameter's memory stays held at a merge
  where one edge passes it in place, the other edges storing their value
  into it (decisions 0148, 0151). A merge after a call that can fault no
  longer loads the whole receiver into registers on every path and
  stores it back word by word. xo's stage 2 __text 38,082,764 to
  36,494,348 bytes (-4.2%). New golden byref_fault_merge.
- Self build: an SSA value is 9 words, was 11 (decision 0448): its position is an
  index into its function's table, sharing a word with its line. Mac peak footprint
  about -3%; max RSS on linux/arm64 unchanged (1.002).
- `xo bench --ab` runs 3 rounds by default, was 10 (decision 0340). `--early` alone
  now has nothing to stop: it needs `--rounds` above 5.
- Self build: the heap counter's peak moves from hollow back to emit (about 4440
  to 4000 MB on the Mac, decision 0448): a part's hollowed text is dropped once
  its object and symbol facts exist, and those facts copy their names rather
  than pin the text. Max RSS on linux/arm64 is unchanged (0.995, noise).
- FIX (Windows, std/http): a server connection parked between requests
  (decision 0449) was never watched by the poller, so its next request
  timed out at the client. It is watched now.
- FIX (std/http): a parked HTTP/2 connection that fired as its server stopped
  leaked a 64 byte record (decision 0449).
- FIX (reproducible builds): with the build directory below the working directory, a binary no longer records that directory through its generated C files (`xo_buildinfo.c`, `xo_tzdata.c`), so two builds compare equal.
- FIX (runtime): an idle main thread no longer locks the park of a task that main's fiber ran inline after that task ended (`count_main`, since decision 0286). It could take a lock in a freed or reused context, so it could write into another object, crash or hang; normal builds have not been seen to. `conc_reader_yield` under load, linux/arm64: TSan reported it in 7 of 20 runs, 0 of 20 with the fix; with XO_HEAP_GUARD=1 366 of 500 runs crashed, 0 of 500 with the fix.
- std/http (wasm): `xo build --targets=wasip2/wasm` of a program calling
  `http.serve_component` writes the whole `wasi:http` 0.2 component, with no
  wasm-tools and no preview 1 adapter, and its runtime uses WASI 0.2 imports
  (decision 0447). `wasmtime serve` runs the output as it is, and 18 native HTTP
  goldens answer the same under it. New errors: XO1514 (a component on
  wasip1/wasm), XO1515 (files, processes or sockets), XO1516 (no router). In a
  component arguments and the environment are empty, reading stdin faults, and
  `http.stream` goes out whole.
- std/http (wasm): `http.serve_component(r)` builds a program as the core
  module of a `wasi:http` 0.2 component (decision 0447 step 1): its
  `handle` export runs main per request and answers through the router,
  with the request's method, path, query, fields and body and the
  response's status, fields and body. Wrapped with the preview 1 adapter,
  it serves under `wasmtime serve`.
- FIX (wasm): the scheduler's task list is empty again after main ends,
  so a module whose main runs more than once on one instance (a wasi:http
  component) no longer traps on the freed list.
- std/http (decision 0449 stage 1c): idle HTTP/2 connections with a ping
  interval or deadline park with the timer instead of holding a task.
- Compiler memory (decision 0448 stage 3): `ssa.Value` is two words smaller
  (11, was 13): `pad` and `inl` share a word, as do `ty` and `block`. Output
  unchanged. linux/arm64 self build (--ab, 3 rounds): wall 0.992, CPU 0.994,
  max RSS 0.984.
- Compiler diagnostics (decision 0448): each emit part sets the memory label
  `emit start K` as it starts, so `XO_PROF_HEAP_AT="emit start K"` profiles
  the heap at a chosen point in emit's peak.
- Native backend (arm64), retain thunk: a retain of a List, Box, Handle
  or Str outside loops was about 32 bytes inline (the count's fast
  path and its own cold block for a shared count) and is now `mov x16`
  and a `bl` to one out of line copy per module or split program
  (compiler/arm64 rc.xo inc_thunk, pass rc_thunk), which touches only
  x16, x17 and the link register, so no value spills around it; a loop's
  retains stay inline. Inline retains were 10.3 MB of xo's 51.2 MB of
  code (darwin/arm64, 2026-10-31). xo's stage 2 __text 45,189,708 to 38,054,960 bytes (-15.8%), on top
  of the shared landing pad tails.
  Speed (linux/arm64 --ab): self wall 0.843 (0.821 to 0.844) better, cpu 0.783, max RSS 0.843; bench/perf/fault owned wall 0.958 (0.922 to 1.002) within noise; bench/perf/fault defer wall 0.999 (0.992 to 1.007) within noise; bench/perf/alloc mixed wall 0.996 (0.996 to 0.997) better; bench/perf/alloc strings wall 1.013 (0.983 to 1.033) within noise; bench/perf/cookie setcookie wall 1.002 (0.975 to 1.019) within noise. bench/results/rc-thunk-2026-10-31.md;
  gotchas/arm64-plain-template-line-tab.md.
- FIX (LLVM backend): a fault in main could skip main's defers in a split
  build at -O2 (`XO_LLVM_SPLIT`): clang turned the last call of main's
  fault boundary frame (entry.main_on_fiber) into a tail call, so main ran
  above the boundary and the unwinder stopped one frame short of it. A
  function that reads its frame pointer now makes no tail calls on any
  backend. gotchas/boundary-frame-tail-call.md.
- `xo bench --ab --early` (decision 0340's addendum): --rounds becomes the
  most rounds, and from round 5 the run stops once wall, CPU and max RSS
  (or `--metrics`) are each decided better, worse or the same within 1%
  at two looks in a row, each look at alpha over the number of looks.
- Memory and speed (decision 0452): a native List of 256 elements or
  more grows by Go's slice step (a quarter plus 192 elements, toward
  1.25x) instead of doubling. xo building itself on linux/arm64 (`xo
  bench --ab`, ten rounds): wall 0.963 (0.959 to 0.968), CPU 0.986 and
  max RSS 0.935 (0.914 to 0.943), all better; the Mac's emit peak about
  -11%. bench/perf/alloc takes a repeat count (`alloc grow 300`).
- Memory (decision 0448 stage 3): the register allocator keeps a live
  range as one packed Int (start << 32 | end) instead of a two word
  struct; the ranges were the largest holder at emit's peak (949 MB of
  3.06 GB in use at 32 parts, after the Int32 live sets and decision
  0452). Output is byte-identical (scripts/identity, 237 compiles, 0
  differing). Self build on the Mac: emit peak 4934, 4915 MB to 4498,
  4479 MB. linux/arm64 --ab: wall 0.991 (0.990 to 0.992) and CPU 0.991 (0.985 to 0.992) better (a three round verdict on an effect under 3%), max RSS 0.887 (0.878 to 0.895) better (0579e8426 against the change).
- Native backend (arm64), shared landing pad tails: the landing pad of
  each call releases every heap value live at it, so the pads of a
  function's calls release mostly the same values. compiler/ssa orders
  each pad's releases from the value the fewest pads release to the one
  the most release (order_pad_releases, pass pad_release_order), so pads
  end alike, and the MIR pass tail_merge_cold (compiler/arm64
  tailmerge.xo, before register allocation) moves the instructions that
  cold blocks ending in the same block share at their ends into blocks of
  their own, a trie of the tails. xo's build_native had 556 pads holding
  90 percent of its code: 5,364,840 to 1,698,880 bytes (-68%); xo's stage
  2 __text 51,269,220 to 45,150,244 (-11.9%) on top of static zero images. The IR dump (XO_DUMP_FN)
  lists the merge's groups. New golden fault_pad_tails.
  bench/results/landing-pads-2026-10-31.md.
- Memory (decision 0448 stage 3): the register allocator no longer
  stores each block's live-out set; `Live.out(k)` builds it from the
  successors' live-in sets when asked (one successor returns its list
  as is). Output is byte-identical (scripts/identity, 236 compiles, 0
  differing). Self build on the Mac, on top of the Int32 sets: emit
  peak 5544, 5423 MB to 5041, 4980 MB. linux/arm64 --ab: wall 0.974 (0.965 to 0.986), CPU 0.973 (0.970 to 0.982) and max RSS 0.931 (0.931 to 0.937), all better (three rounds, 118dfe1ce against the change).
- Memory (decision 0448 stage 3): the native register allocator keeps
  each block's live register sets as `List[Int32]` (packed 4 bytes,
  decision 0369) instead of `List[Int]`; the largest function's sets
  were the self build's emit peak (1.01 GB of the heap in use there).
  Output is byte-identical (scripts/identity, 236 compiles, 0 differing).
  Self build on the Mac: emit peak 6040, 6018 MB to 5422, 5499 MB.
  linux/arm64 --ab: wall 0.982 (0.971 to 0.989), CPU 0.991 (0.988 to 0.995) and max RSS 0.918 (0.906 to 0.925), all better.
- Memory (decision 0448 stage 3): the native emitter drops each
  function's body as soon as its text is placed, not at its part's end;
  an idle worker returns its free memory (heap_grow TRIM);
  `XO_EMIT_MEM` bounds emit's concurrent parts by memory (off by
  default). Self build, linux/arm64 --ab (ten rounds): wall 0.996 (0.989 to 1.007), CPU 0.999 (0.997 to 1.002) and max RSS 1.005 (0.988 to 1.009), all within noise; the Mac's emit peak about -1.7% (the body drop).
- FIX (XO_PROF=heap): a heap snapshot's own reading of the executable's debug information is no longer sampled as the program's allocation (about 50 MB of a warm build's exit profile).
- Memory (decision 0448 stage 3): the native backends' `Inst` keeps its
  fault exit (recover label, fault condition, fault function and its
  arguments) in one optional `FaultExit`, set on about 0.45 percent of
  instructions, 29 words down to 23. Output is byte-identical. xo
  building itself on linux/arm64 (`xo bench --ab`): CPU 0.996 (0.994 to 0.998) better, wall 0.996 (0.993 to 1.008) and max RSS 1.005 (0.988 to 1.017) within noise.
- Memory (decision 0448 stage 3): the native backends' machine
  instruction (`Inst`) keeps its fifteen flags as bits of one word, 43
  words down to 29. Output is byte-identical. xo building itself on
  linux/arm64 (`xo bench --ab`): max RSS 0.972 (0.961 to 0.981) and CPU 0.992 (0.991 to 0.999) better, wall 0.997 (0.989 to 1.017) within noise.
- Faster builds (arm64, amd64 native): a field read only read by field reads of it loads only the words they read. A landing pad in a `var b: Builder` method loaded b.m (592 words) whole to release one field of it, about 740 pads a function, and 98 percent of what isel made in ssa.Builder's largest functions was loads mir_dce then dropped. Self build on the Mac: emit's peak 8.1/7.4 to 6.8/6.7 GB, max RSS 7.6/7.1 to 6.6 GB, emit 26 to 29.5 s to 21 to 22 s; on linux/arm64 max RSS -10%, CPU -7% (decision 0448 stage 3; gotchas/arm64-isel-dead-field-loads.md).
- `use c`: a C `enum` the header defines is bound as a valued enum
  (decision 0269 part 4): `enum enumc_mode { ENUMC_UP, ENUMC_DOWN }` gives
  `EnumcMode.Up` and `.Down` with `value()`, `from(v)` and `all()`; the
  shared prefix is dropped and an enumerator that repeats a value is a
  `const` alias. Parameters and results of the enum type stay `Int32`.
- Constant patterns (decision 0269): a `const` in a pattern, bare
  (`OK => ...`) or qualified (`codes.OK => ...`), matches by equality
  instead of binding. A name spelled like a constant that is neither a
  constant nor a variant is XO0430, so a misspelled constant cannot bind
  a name that matches everything.
- PERF (std/http): idle keep-alive connections park (decision 0449 stage 1): a plain or TLS HTTP/1.1 connection waiting for its next request holds no fiber stack and no mappings, so a server holds 40,000 idle connections in under 700 mappings (327 plain, 626 TLS; it stopped near 32,000 before); a busy connection (last gap under 2 ms) keeps its fiber and the CRUD server benchmark is unchanged (-0.6%, within noise). HTTP/2 does not park yet.
- PERF (std/http): a TLS read of at most 4,096 bytes is copied out of its 16 KiB buffer, so 40,000 idle TLS connections take 752,584 kB of server RssAnon instead of 2,029,152 kB (decision 0449).
- FEATURE (std/http): `http.Status` (`type Status struct(Int)`) and a constant for each of the 62 codes Go's net/http names (`http.OK` ... `http.NETWORK_AUTHENTICATION_REQUIRED`), usable as patterns; additive, the status parameters stay `Int` until the later step of decision 0269.
- PERF (std/http): idle HTTP/2 connections park (decision 0449 stage 1c): 40,000 idle h2 connections take 470 mappings and 919 MB of server RssAnon, and every one answers a second request. A connection with a ping interval does not park yet.
- FIX (XO_PROF=heap): a big block that grows by resizing (a list or text grown to megabytes) counts in the heap profile's in use at its grown size; it counted at its first size, or not at all, so the self build's profile read 2.2 GB in use of about 7 GB.
- Tools: when `XO_DUMP_FN=NAME` matches no function, the note lists up
  to five functions whose qualified names end with NAME (a method of
  another module is named with its module: `ssa.Builder.rc_prepare`, not
  `Builder.rc_prepare`).
- FIX (native backends): a `while true` loop whose exit carries values
  builds again when a call in it faults only on some targets: the
  backend kept the loop's exit as a second jump target without the
  exit's moves, and the build failed with "reads virtual register N
  before it is written" (seen building xo for linux/arm64 from a std
  change).
- Native backend, smaller landing pads: a pad that releases most of a
  root (a method's `var` receiver threaded out of the call that faulted,
  but the part given to that call) releases each fully released subtree
  as one value (compiler/ssa grouppads.xo, from 8 released leaves of a
  root) instead of one field read and release per leaf, and a struct
  release in a landing block drops a field of a value held in memory
  through its type's drop helper at the field's address (arm64 isel.xo
  chain_mem). ssa.Builder.net_err_func had 24 pads of about 712 releases
  and 1,900 field reads each. xo's code by cause: 63.34 to 55.33 MB
  (landing reads 6.07 to 0.45 MB, landing releases 12.43 to 10.14 MB);
  stage 2 __text 64,321,440 to 56,330,136 bytes (-12.4%;
  bench/results/landing-pads-2026-10-31.md).
- Native backend (arm64), static zero images: a fault exit that resets a
  `var` receiver to its zero value stored it word by word (about 1,000
  words, 8 KB of code, for ssa.Builder). A zero_val call written back to
  a var parameter is inlined (compiler/ssa inline.xo find_zero_ret), and
  the MIR pass `zero_images` (after copy_prop; XO_PASSES can turn it off)
  turns a run of 32 or more constant word stores to consecutive offsets
  of one base into one memcpy from a read-only image, keyed by its
  contents and shared across split parts (compiler/arm64 zimage.xo).
  Stage 2 __text 56,430,920 to 50,821,296 bytes (-9.9%); speed within
  noise (bench/results/landing-pads-2026-10-31.md).
- Tools: `xo dev size`'s usage shows `--diff [--top=N] A B` with flags
  before the files, the order it accepts (a flag after the files is read
  as a third file); it showed `--diff A B [--top=N]`.
- FIX (darwin builds): a program built in a directory whose path has a
  comma links again on the LLVM backend: the build directory's linker
  options (-oso_prefix, -object_path_lto, the race runtime's rpath) go
  through -Xlinker, since `-Wl,` split the path at the comma and ld read
  its tail as an input file. `use c` objects compiled with -g (decision
  0446) record their source directory relative to the working directory
  under --trimpath and are named by their file name, so a binary carries
  no build path and two builds are identical again on both native
  backends.
- Native backend: the inliner inlines a shared zero result (zero_val.T,
  from 2d51a8403) where an inlined callee's unwind exit passes it to the
  caller's join: the call's result of a large struct took its own frame
  copy there, and internal/arm64 TestRun/byref_var's main passed the frame
  limit (105,104 bytes) with Huge's. A struct of more than 3,072 words
  keeps its inline zero (FAULT_ZERO_MAX_WORDS): even returned from its
  own exit, the call result and the copy into the result were two frame
  copies (Huge.bump, 69,504 bytes).
- Compiler (ADR 0448 stage 4): the self-build allocates 27.5% less (725
  to 525 GB at the heap profile's rate): List.sort_by sorts in place, and
  the RC pass, DCE, the tuple fold and the operand split stop copying
  lists per use. A warm build maps std's store instead of copying it.
  `XO_PROF=heap` with `XO_PROF_HEAP_AT` no longer counts the snapshot's
  own symbolization as the program's allocation (about 50 MB of a warm
  build's exit profile).
- Memory: a native program's heap on darwin gives freed memory back to
  the system sooner (decision 0448 stage 1): a freed large block's cached
  mapping has its pages marked reusable while it waits
  (`XO_HEAP_CACHE_ADVISE=0` keeps the old behavior), the 16 KiB class's
  full magazines give their pages back as the larger classes' did, and
  `debug.mem_trim()` gives back the calling thread's free 16 KiB and
  larger blocks (Linux unchanged: every variant cost a warm build 3 to
  4.7% of wall there). xo trims after
  its front_end_freed, emit and link phases. A warm `xo build` of
  bench/perf/xo on darwin/arm64: peak footprint 101 to 55 MB, max RSS
  125 to 95 MB, mapped heap peak 118 to about 80 MB (ADR 0448, Stage 1 as
  built).
- Compiler: a std function's parameter defaults are checked under its own
  file when the std records path joins its tree late; they were recorded
  under the caller's file, so `http.new_request("GET", url)` (the
  `headers = {}` default) could fail with XO1201 "this literal", or the
  checker could fault in check_key_types, depending on whether std's
  records were cached (gotchas/need-tree-defaults-current-file.md). An
  empty `{}` or `#{}` default with no recorded type now lowers natively.
- Tools: `xo bench` on Windows measures each round's cpu_ms, from
  what `Proc.children_usage` (decision 0426) grew by across the round;
  max_rss_kb is still not measured there (children_usage keeps the
  largest waited child's peak, not each child's), and the note under
  the table says so.
- std: a child's own usage (decision 0426's addendum): `ProcOutput.usage`
  (`run`, `pipeline`, `Cmd.output`) and `Child.wait_usage()` give each
  child's CPU time and peak resident set, where `children_usage` keeps
  only the largest peak. `ProcOutput` literals without the field still
  compile.
- Tools: `xo bench` reads each run's own CPU time and peak memory
  from `ProcOutput.usage` on every OS, so Windows now has max_rss_kb
  too; `/usr/bin/time -l` stays only on macOS, for instructions and
  cycles, and GNU time is no longer used on Linux.
- Tools: `xo dev size --by-cause` reports struct and tuple copies as their
  own cause, `copy` (decision 0443): a struct, tuple or variant value of
  more than a word built, taken apart or updated, and block arguments of
  more than a word stored into memory; 2.7 MB (4.2%) of xo's code, until
  now counted as body. `--diff` with a flag after the files says that
  flags go first.
- Std (decision 0302, owner 2026-10-30): a failed name resolution on the
  native backends reports Xo's own texts, Go's where Go has them (`no
  such host`, `server misbehaving`, the errno's text for EAI_SYSTEM)
  instead of glibc's or libSystem's gai_strerror texts; on macOS a
  temporary resolver failure no longer reads as `no such host`.
- Diagnostics: XO0520's note names what counts as a write-back:
  `m.put(k, v)`, `xs[i] = v`, the whole value passed to a call, or
  `update` in place; returning the changed copy does not count, since the
  collection keeps the old value (core 5.2; a test helper that returned
  its copy of `m.funcs[fi]` read the error as a false positive).
- Release (decision 0302 point 4): scripts/release.sh checks each staged
  tree with scripts/release-licenses.sh, so an archive cannot ship a
  `[binary]` item's binary without the license file its notice names.
- std/http (decision 0444, accepted): `http.pipe()` holds at most 64 KiB
  written before its reader's first read; a write past that waits for
  the reader, so a writer task running ahead of a late `Client.open` no
  longer grows memory without bound.
- Memory (decision 0448 stage 2): `xo test` lets the front end go once
  the program is lowered, as other native builds have since decision
  0352: it lists its tests first. Live heap at the link of `xo test
  --std-module=native/url` falls from 156 MB to 15 MB and max RSS from
  about 309 MB to 283 MB; `XO_KEEP_FRONT=1` keeps the old path.
- FIX (native builds): the cleanup cache key (decision 0382) of a
  build that lets the front end go (decision 0352) read the default
  settings, since Checker.link_view kept none of them: an `-s` or
  `--no-preempt` build keyed its cleanup entries as a default build's.
  No wrong output was found (`XO_BACKEND_CACHE=verify` passed: the
  function bodies differ where the settings matter); link_view now
  keeps the settings, so these builds' cleanup keys change once
  (gotchas/link-view-dropped-build-settings.md).
- Tools: `xo dev size --by-cause PROG` (decision 0443): a native arm64
  or amd64 program's code bytes by cause (body, frame, fault exit, landing pads,
  fault stubs, preemption stubs, rc, inlined runtime, data), per function
  and module, from cause labels the emitter writes, which change no
  output byte; `--diff` compares two saved runs. xo 0.35's 71.6 MB of
  code: 26% body, 26% landing pads, 22% fault exits, 20% rc.
- FIX (`use go`, Go backend): a binding's call site forms (decision
  0441) left out for an adapter the program's package cannot paste: an
  implements constructor (`io.reader`, `http.handler`: rt's unexported
  `xoNew_` helpers) and a generic type's method (its type parameters);
  the generated Go named `rt.xoNew_Go_io_Reader` and `rt.T` and did not
  build (TestUseGoImplements, TestUseGoGenericTypes). Binding version
  34: older bindings are rebound.
- Native backend: a function that always faults no longer tells its
  callers that fields of its result are immortal (compiler/ssa rc.xo
  imm_return_of: its one return is its unwind exit's zero). The std store
  failed reference count verification after inlining when
  Request.with_body_reader always faulted under XO_STD_CONC=0 (74 errors
  in http.ReverseProxy.serve, after 82a509844); 2d51a8403 hid it for
  structs of eight fields or more. Test compiler/ssa immret_test.xo; the
  std store at 110086203 builds with the parent of 2d51a8403 plus the fix.
- Valued enums (decision 0269): `enum Level: Str { Low = "low", High = "high" }`
  or `enum Code: Int { Ok = 200, Missing = 404 }` give each variant a
  value, with `value()`, `E.from(v) -> E?` and `E.all()`. `Json` encodes
  and decodes the value, and decoding refuses a value no variant has.
  A variant without `=` is the previous value plus one (Int, starting at
  0) or its own name (Str). Duplicates are XO0428, a value type other
  than `Int` or `Str` is XO0429.
- `--phase-times` after a run cache miss says why: `cache run miss:` and
  the first recorded input that no longer holds (a changed file,
  listing, tree, probe or variable; no entry; the binary gone), then the
  run key's parts as `cache run key HASH12 TEXT`, so two builds that
  should share an entry can be compared.
- `xo dev edges` caches the std graph (decision 0381): the edges whose
  sites are in std's files are the same for every program checked by
  one xo over one std, so they are stored once under the backend cache
  (`edges/`, keyed on xo's identity, the program's bindings, --impls
  and std's sources) and a program is checked alone, about 0.3 s
  instead of 16 s; the output is unchanged. `XO_EDGES_CACHE=off`
  checks std's bodies with every program, `XO_BACKEND_CACHE=verify`
  compares both ways.
- Repository (decision 0302): code copied or ported from outside the
  repository carries an `// Origin: KEY ...` line, each
  THIRD_PARTY_NOTICES item its `[key]`, and the -short
  TestThirdPartyOrigins fails on an origin with no notice, a notice with
  no origin, or a shipped comment naming musl, glibc, BoringSSL, zlib
  and the other listed projects with neither a marker nor a reviewed
  line in internal/repotest/testdata/origins-allow.txt.
- FIX (std/http, native): a streamed client request (`Client.open` with
  a BodyReader body) no longer frees its connection's TLS state and
  record while the task sending the body may still write on them, at
  the response's end or failure: the descriptor closes and the rest goes
  with the exchange's last reference (ThreadSanitizer, tier 302 on
  linux/arm64: http_reverse_proxy, tls_mtls).
- `use c` sources are compiled with debug information (decision 0446):
  a crash report or traceback names a C frame with its file and line,
  and a C function the link inlined into its Xo caller (Linux LLVM
  builds) as `name (file.c:LINE) [inlined]` instead of leaving it out.
  The C sources are compiled to objects before the link (bitcode under
  LTO, so the inlining is unchanged), reused while their bytes and
  flags are the same.
- Native heap (darwin): the size classes' limit at start is 16 KiB
  (was 256 KiB): a freed block above it goes back to the system at
  once, while a freed class block stays on its free list. The self
  build's peak resident set fell 21% (9453 to 7473 MB) at the same wall;
  on linux the limit stays 256 KiB (16 KiB there cost 11.5% wall for no
  memory change). `XO_HEAP_MID_MAX=<bytes>` (1024 up to 256 KiB) still
  sets it.
- `use go` (decision 0445, binding format 32): a `[]byte` parameter Go
  writes into (io.Reader's `Read`, `ReadAt`, `io.ReadFull`,
  `crypto/rand.Read`, hex's and base64's `Encode` and `Decode`) is no
  longer skipped: it is an `Int`, the buffer's length, and the bytes Go
  wrote come back in place of the `n` result (`conn.read(4096) -> Bytes
  ! go.Error`); bytes that come with `io.EOF` are returned and the next
  call gives the EOF. The tester's 87 package survey: std 90.3% to 92.5%
  of functions and methods bound, third party 98.6% to 98.7%.
- FIX (std/http): a client done with a request (a timeout, an error,
  the response's end) closes its `http.pipe()` body, so a writer waiting
  on it fails with "io: read/write on closed pipe" instead of hanging
  the program (the Go backend's transport, and the native client at
  exit, waited for a pipe nobody would close).
- FIX (std/http, decision 0444): `PipeWriter.write` before the
  pipe's reader has read is held and returns at once, so writing a
  request body's first pieces and then calling `Client.open` in the same
  task works; it waited forever on the Go backend (from the second
  write natively). After the first read each write still waits for the
  reader.
- FIX (Go backend, std/http): an HTTP/1.1 streamed response with a
  short body lost a trailer set without `with_trailer_names` (net/http
  sent it with a Content-Length); setting a trailer now sends it
  chunked, as the native backends do, and the trailer arrives.
- Native backends: a load is reused across a branch and at a join
  (compiler/arm64 reuse_loads). A block's own compare and branch at its
  end no longer forgets the loads before it, so a successor reached by a
  jump or a branch starts with them (no edge carried any before), and a
  block whose predecessors all come first (reverse postorder) keeps what
  they all end holding in the same register: `if b[i] == 45 || b[i] ==
  43 { if b[i] == 45 ...` loads the byte once (codegen pattern sign_of).
  bench/perf/text dur_parse 1.000 of the instructions (its sign read is
  already once in source; std's parse_duration has 15 ldrb, was 17, on
  cold paths); xo's native __text 71,425,028 to 71,425,196 bytes (stage
  2). arm64 goldens; LLVM duration goldens with Go parity; amd64 sample.
- FIX (Go backend): builds of one program at the same time (two
  terminals, an editor and a test run, make -j) share its build tree,
  which each build rewrote under the others: most failed with "rt:
  directory not empty", "main.go: no such file or directory" or "gofmt
  failed on the generated Go". Each build now holds a lock on the tree
  from the rewrite until go build ends (a kernel lock, released if the
  build dies).
- `use go`: a named Go map type (`jwt.MapClaims`, a `map[string]any`)
  gets `T.of(m)`, made from an Xo Map, and `to_map()`; before, a program
  could not make one, so a Go function taking it was unusable (the
  owner's Windows testing). Binding format 31.
- Go backend: a `use go` call runs its adapter's body at the call, under
  the Xo call's line (decision 0441), so a Go library that records its
  caller (zap's AddCaller, log's Lshortfile) names `main.xo:LINE`; a
  program that added a caller skip for the adapter frame
  (`zap.add_caller_skip(1)`, 0.35.0's workflow) drops it. Bindings are
  version 33 and are rebound on the next build.
- FIX (`use go`): builds that bound Go packages at the same time into
  one binding directory (two builds of a program, an editor and a test
  run) ran `go get` together in its shared workspace, and some failed
  with XO1101 "go: updating go.mod: existing contents have changed
  since last read". A bind now holds a lock on the workspace (a kernel
  lock, released if the process dies).
- FIX (--race, decision 0273): a `with_read` snapshot of a shared Map or
  List read by one task while another task's `with` changed the value
  was reported as a data race (TestTSanSharedMaps since a81de74f2, when
  Mutex.with began moving its payload instead of retaining its leaves);
  the program was sound. The runtime's reference count paths now carry
  their happens-before edges by hand: obj.xo's `rc.claim` in rl_copy is
  followed by an acquire, and a race build's generated drop helpers
  decrement a shared count through `obj.dec_shared_race` (release,
  decrement, acquire on the last reference); a plain build is unchanged.
  Golden conc_mutex_snapshot (8 tasks taking snapshots while the others
  put, push, remove and trim, arm64, LLVM and Go parity).
- Native and LLVM backends: a function's fault exit gets a struct
  result's zero (eight fields or more; a `var` parameter's out is one) from
  one generated function per type, zero_val.T, instead of building it
  field by field in every function (compiler/ssa finish_fn, fault_zero).
  xo's own native __text 71,005,440 to 62,590,056 bytes (-11.9%; xo
  built from the same source by main's xo and by this one): every `var
  g: G` method of the arm64 generator with a fault path built a zero G of
  about 1,200 instructions on it (gotchas/var-method-fault-reset.md).
  Hot paths unchanged: bench/perf/json small, parse, enc_small and maps
  cycles within noise (xo bench --ab n=15). Fixed point; arm64 goldens;
  LLVM goldens with Go parity on linux/arm64 (the failures there are
  main's); amd64 sample.
- Diagnostics name the Xo form for more Go and Rust habits (decision
  0438): a Result's `.unwrap()` (use `?` or `.or_fault`) and
  `.unwrap_or(x)` (`r ?? _ => x`, fixed), a Result operand of `+` and
  the other operators, `os.args` (`os.env.args()`, without the program
  name), a keyword such as `test` used as a name, `fn(T) uses a, b`
  inside type arguments (now `XO0170` with the parenthesizing fix, not a
  type argument count error), `T ! E` as a parameter's type
  (`Result[T, E]`, fixed), and `xs.sort()` as a statement (assign it
  back). `--backend=native` names the default native backend.
- **Breaking** (decision 0440): a std/uuid `Uuid`'s `hi` and `lo` are
  private to std, as spec std 24 says: `uuid.Uuid{...}`, `u.hi` and a
  pattern or `with` naming them are `XO0605` in user code (they checked
  clean in 0.34.0 and 0.35.0). A std struct documented `@internal` keeps
  its fields to std; other std fields stay public.
- `xo fix` turns `flag.continue_on_error()` into `flag.CONTINUE_ON_ERROR`:
  XO0601's fix to a constant drops the call's `()` (decision 0440; it
  left XO0407 before).
- `use go "sort"`: `sort.slice`, `slice_stable`, `ints`, `strings` and
  `float64s` are skipped (a call is XO1102 naming List.sort, sort_by and
  sort_in_place): they sort their argument's Go value in place, and an
  Xo List passed to Go is a converted copy, so the List stayed unsorted
  with no error (the owner's Windows testing). internal/gobind
  TestSortSliceSkipped; binding format 30.
- FIX (linux): a `-s` build's ELF has an empty symbol table, as ld -s
  leaves it: Xo's global function symbols stayed, so a stripped binary's
  fault traceback still named its frames (darwin's said it had no
  symbols) and `nm` listed every function.
- `use go` of github.com/samber/lo builds: a constraint that is an alias
  declared in an internal package (lo's internal/constraints.Ordered =
  cmp.Ordered) is written in the glue as what it names, so the adapter
  imports cmp, not the internal package Go refuses (darwin feedback b20;
  internal/gobind TestInternalAliasConstraint, golden go_lo); binding
  format 29.
- `go.out[T]()` of a List or Map allocates T's Go type (`*[]int64`,
  `*map[string]int64`, nested collections too), not `*[]any` or
  `*map[any]any`, so `json.unmarshal` into it and `get()` work
  (darwin feedback b21, Windows bug 22; golden go_out_collections);
  std/changes/go.md.
- `${x:?}` uses a type's own `debug()` (spec core 1.6), as `x.debug()`
  does, on the native and Go backends, also inside a List, an Option, a
  Map, a field of a derived type, log fields and error frames: a user
  type printed its derived form (`P{x: 1}`) since 0.24.0, when `${x:?}` arrived, and std's
  `uuid.Uuid` its internal words (`Uuid{hi: ..., lo: ...}`) instead of
  `Uuid("...")` since 0.34.0 (owner report b18); on the Go backend
  `big.BigInt` inside a List printed `BigInt{key: ...}`. Golden own_debug.
- FIX (Go backend, `use go`): an Xo fault inside a Go callback that Go
  itself recovers (net/http's per connection recover) is logged as Xo's
  fault text ("index 7 out of range for List of length 3 at
  main.xo:20:13") instead of the raw value (`&{7 3 105 main.xo:20:13}`):
  the checked operations' panic values render through Error and String
  (std/rt); golden go_http_fault (an httptest server whose handler faults).
- `use go` docs (core 4.4): a Go library that records its caller (zap's
  AddCaller) sees the binding's adapter frame; skip one more
  (`zap.add_caller_skip(1)` logs `main.xo:LINE`); the zap workflow checks it.
- Native backends: a branch on a register just set to a constant of
  two to four instructions (movz or movn, then movk) goes straight to
  its outcome, as one of a single mov already did (compiler/arm64
  konst_value): text.parse_duration's unit_of tested 10^6, 10^9, 6*10^10
  and 3.6*10^12 after setting them. bench/perf/text dur_parse 0.984 of
  the instructions (xo bench --ab n=15; wall and cycles within noise);
  xo's native __text 70,913,656 to 70,915,488 bytes (the threaded jumps
  carry copies of their moves).
- Native backends: `v < lo || v > hi` as a Bool is one subtraction and
  an unsigned compare (compiler/arm64 isel logic_value, range_value), as
  `v >= lo && v <= hi` already was: std's parse_duration end test
  `c < 9 || c > 13` was two csets and an orr. Duration.parse reads its
  sign's byte once (std/changes/time.md). bench/perf/text dur_parse 0.993
  of the instructions (xo bench --ab n=15; wall and cycles within noise);
  xo's native __text 70,913,656 to 70,921,048 bytes, all of it the new
  range_value helper (7,772 bytes; logic_value 376 smaller).
- `xo test` replays a passed run (decision 0439): a native
  test binary that links no Go or C binding stores its passed run's
  report, and the next run of the same binary and flags prints it with
  ` (cached)` instead of running, as `go test` does; `--count=1` or
  XO_TEST_CACHE=off runs the tests, and `--real`, `--std-module`,
  `--profile`, `--trace` and `--only` runs are never stored.
- Native backends: a range test's subtraction is reused by the code it
  guards: `c >= 48 && c <= 57` then `c - 48` (and the `||` form)
  subtracts once, the later `c - 48` taking the range test's register,
  its overflow check decided by the test's bounds (compiler/arm64 isel
  range_subs); std's parse_duration subtracted a fraction digit's `0`
  twice. The `||` form is emitted inside logic_value again, without the
  range_value helper. bench/perf/text dur_parse 0.988 of the
  instructions (xo bench --ab n=15; wall and cycles within noise); xo's
  native __text 70,970,408 to 70,965,012 bytes (range_value -7,772,
  logic_value +992, range_subs +1,316). A small `var g: G` helper with a
  fault path cost about 7 KB (gotchas/var-method-fault-reset.md).
- `Duration.parse` reads a fraction's digits without an overflow test a
  digit (std/native/llrt/text.xo): bench/perf/text dur_parse 0.95 of the
  wall time and 0.923 of the cycles on arm64 (xo bench --ab n=15);
  std/changes/time.md.
- Native backends: a negation whose operand cannot be the smallest Int
  is not checked (compiler/arm64 isel Neg, the bounds a checked add
  already used): text.parse_duration's unit limit and result negations.
  bench/perf/text dur_parse 0.995 of the instructions (xo bench --ab
  n=15; wall and cycles within noise); xo's native __text 70,866,992 to
  70,861,672 bytes.
- Native backends: a 1, 2 or 4 byte memory load has the range its zero
  extension gives (compiler/arm64 ranges.xo), so arithmetic on a byte
  read through std's raw.byte_at needs no overflow check (every backend
  zero-extends these loads; a packed list's signed elements are other
  loads and keep their sign). bench/perf/text dur_parse 0.979 of the
  instructions (xo bench --ab n=15; wall and cycles within noise),
  parse_int 0.999; xo's native __text 70,877,952 to 70,866,280 bytes;
  golden load_ranges.
- No silent success in the tools (decision 0437, Proposed): `xo test`'s
  summary names its skips without -v (`1 skipped (1 uses fs: run with
  --real)`); `xo test --std-module=base64` runs native/base64 (it ran the
  Go backend's std/base64, which has no tests, and passed), an unknown or
  untested module exits 2 with a did-you-mean, and the flag implies
  `--fail-empty`; `xo test` on a path in std names the flag; XO_DUMP_FN,
  XO_INLINE_REPORT and the stats and profile variables turn the run cache
  off for that build (a hit wrote no dump), and XO_DUMP_FN the backend
  caches too (a cached function is not generated); `xo query` outside a module
  exits 2 naming --dir; a `go test -run` that names no test fails in the
  packages with goldens.
- Native arm64: a test of a negated Bool is one test with its targets
  swapped, not an `eor` and a test (compiler/arm64 opt.xo neg_chain,
  fold_not_tests; isel's branch on a negated join parameter): a constant
  edge through the negation jumps straight to its outcome. bench/perf/text
  dur_parse 0.991 of the instructions (xo bench --ab n=15; wall and
  cycles within noise), against LLVM 1.016 to 1.006; xo's native __text 70,687,520 to
  70,681,816 bytes.
- `xo test --std-module=M` links std's test variant (decision 0436),
  building M and the std modules that import it from source, and after
  an edit of M takes a variant that differs only in those modules: an
  edit's run on darwin/arm64 0.40 to 0.25 s for base64, 0.54 to 0.29 s
  for url, 0.45 to 0.21 s for json, peak RSS about 570-614 to 314-350
  MB; on linux/arm64 (`xo bench --ab`) wall 0.58 for base64, 0.512 for
  url and 0.406 for json, peak RSS 0.59 to 0.62. Editing a std module's `_test.xo` no longer changes std's
  variants.
- `xo test` links std's separately compiled test variant (decision
  0436, Proposed; `xo dev stdcache --test`), as `xo build` links std's
  store: a one-test program's edit on darwin/arm64 0.99 to 0.20-0.38 s,
  peak RSS 971 to 758-794 MB. The variant costs a 6.25 MB store per
  concurrency setting and a 2 s background build on the first `xo test`;
  `--std-module` stays whole.
- LLVM builds of a program that imports std/html (or template) are
  faster: a constant's initializer over 2000 SSA instructions is built
  `optnone`, so clang uses its fast register allocator on it (std/html's
  ENTITY table: clang -O1 on template_basic 41.8 to 5.2 s;
  gotchas/llvm-big-const-init-regalloc.md).
- HTTP/2 without TLS and HTTP/2 settings (decision 0434):
  `with_protocols(#{Http1, Http2, UnencryptedHttp2})` on a server or
  client (Go's `http.Protocols`, h2c with prior knowledge) and
  `with_h2_config(H2Config{...})` (Go's `HTTP2Config`). Go backend
  first; the native h2c server and client follow.
- Mutual TLS (decision 0433): `http.Server.with_client_auth(mode,
  roots)` asks clients for a certificate in one of Go's five
  `tls.ClientAuth` modes, `http.Client.with_cert(cert)` and
  `tls.client(..., cert:)` present one, and `TlsState.verified_chains`
  shows what verified it. `TlsCert` moved to std/tls (`http.TlsCert`
  stays). Go backend first; the native handshake follows.
- `xo prof` warns when a heap profile lost samples (its table holds 65,536): the totals undercount and the in use figure is unreliable, and it names an `XO_PROF_HEAP_RATE` that keeps about 50,000 samples.
- std/http full duplex (decision 0433): `Response.with_full_duplex()`
  and `http.pipe()` (Go's `io.Pipe`: a PipeWriter that fills a
  BodyReader), so one task can write a request body while another reads
  the response.
- FIX (native heap, --race): a program with threads built with `--race`
  could die in ThreadSanitizer's own code once a thread had freed a
  magazine's worth of 32 KiB or larger blocks (free_mt's count of the
  central magazines read a page table link, decision 0425's layout for
  page blocks, which a sanitizer build keeps off; gotchas/
  page-table-link-with-pages-off.md). internal/llvm TestRuntimeAlloc
  caught it at the first main check.
- `WsConn` has deadlines (`set_deadline`, `set_read_deadline`,
  `set_write_deadline`), `on_ping`, `on_pong` and `pong` (decision 0430,
  gorilla's); a write error sticks, as in gorilla.
- `xo test` parses std's function bodies only where the check needs
  them, as `xo build` does (decision 0351): a one-test program's test
  build after an edit takes 0.728 of the wall time and 0.485 of the
  memory (773 to 375 MB on linux/amd64). XO_LAZY_PARSE=off parses every
  body.
- `UInt64.from_bits(x)` and `u.to_bits()` reinterpret 64 bits between Int
  and UInt64.
- On Linux an unchanged `xo build`, `xo run` or `xo test` hits the run
  cache again: the build's record of what it read listed /proc/meminfo
  (read for the build's memory budget), whose contents change on every
  read, so since 0.28.0 every Linux build missed and built again.
- `List.filter_map(f)` keeps f's Some values in order; std.md 2 says
  `Str.bytes()` makes no copy.
- `task.deadline(clock)` gives the nearest `with_timeout` deadline the
  current task works under, or None (decision 0430, Go's
  `ctx.Deadline()`); a spawned task keeps the one in force where it was
  spawned.
- std/http trailers (decision 0433): `BodyWriter.set_trailer`, `Response.with_trailer_names`, `BodyReader.trailers`, `ClientStream.trailers` and `Request.with_trailers(names, f)`, as net/http's TrailerPrefix and Request/Response.Trailer; the Go backend sends and reads them, the native backend has the API and its trailers stay empty until its wire part (Xo Lang 3) lands.
- A connection deadline set before each read costs about what Go's does
  (it was 13% slower than Go): each connection rearms one timer, and
  moving a deadline later no longer wakes the poller.
- `tls.TlsConn` has the same deadlines (decision 0430). A deadline set on
  the `Conn` before `tls.client` also limits the handshake.
- A linux/amd64 program that links with a C compiler (a `use c` source)
  built from a linux/arm64 machine fails with xo's message ("links with a
  C compiler ... build it on linux/amd64") and a --json report, as from any
  other machine; it handed the program's assembly to the arm64 C compiler,
  which printed assembler errors.
- `Conn` and `ServerConn` have Go's deadlines (decision 0430):
  `set_deadline`, `set_read_deadline` and `set_write_deadline(clock,
  t)`. A read or write past the deadline fails with `Timeout`, and the
  connection stays usable once the deadline moves.
- std/deque: a double ended queue with O(1) pushes and pops at both ends.
- `backoff.retry_notify` calls a function with each error and the next
  delay before it sleeps (cenkalti's RetryNotify).
- An effect variable shared by several callback parameters is the union
  of their arguments' effects (decision 0432): `both(pure_fn, clock_reader)`
  for `fn both[fx: Effects](a: fn() uses fx, b: fn() uses fx)` compiles
  whatever the argument order, and charges the caller the clock; before,
  the first argument fixed the set and the second was XO0701.
- On the Go backend, a stop now waits for WebSocket handlers (and proxied
  upgrades) as it waits for requests, as the native backends did:
  `serve` returned while a handler that had upgraded its connection
  still ran, since net/http's Shutdown does not track a hijacked
  connection (decision 0429).
- FIX (type checking): a function could perform effects it did not
  declare through a struct's effect parameter (a named pure function
  passed first fixed the call's effect variable, and a `Box[clock]`
  argument then passed unchecked); such programs now fail XO0701. A
  function parameter of function type, `if`/`match` branches that are
  functions and a closure's annotated parameter are checked the same
  way. Every program that did not leak an effect still checks.
- An edit build of a native program parses only the std declarations it
  needs (decision 0428): std's record keeps each file's declaration
  ranges, and the check parses one declaration where it needs its tree
  (a generic the SSA builder instantiates, a constant, a default, a
  type's fields) instead of the declaration's whole module. An HTTP
  server edit build on linux/arm64 checks in about 22.5 ms instead of
  27.5 (3 parses instead of 16); xo bench --ab, 150 rounds, the HTTP
  edit build from warm std caches: wall 107.5 to 98.6 ms, 0.917 (0.847
  to 0.976, better), and 0.92 (0.851 to 0.996) on a repeat.
  XO_STD_DECL_PARSE=off parses whole modules as before.
- std/trace: a ring that is full no longer copies its spans on every
  `record` or request: it grows to twice its cap and drops its older
  half at once: 200,000 records on a ring of 1,000 take 0.156 of their
  time (4.4 s to 0.69 s on linux/arm64).
- `xo refs` no longer stops at a function body with a syntax error in a
  module it checks (bench/paper's solutions written from an old spec):
  the body's errors are reported and the lookup goes on. Over std
  (`--dir=std`, or a root holding it) it also finds references in the
  runtime files no checked module imports (std/native/llrt/pg.xo).
- `xo bench` takes a value flag's value as the next word too (`--rounds 10`, as `--rounds=10`); before, `--rounds 10` failed with "unknown flag --rounds".
- `xo run -o PATH` writes PATH every time: when the run cache served
  an unchanged program, the second run wrote no file there. `xo run -o`
  now builds without the run cache, as `xo test -o` does.
- std's separately compiled objects no longer depend on the directory a
  build ran in: `xo dev stdobj` built std in the caller's working
  directory, so its .debug_str comp_dir slots named that directory's
  view of the build (the temporary build path, or "."), two identical
  builds from different directories linked different bytes, and a deleted
  working directory failed the std cache (gotchas/stdobj-cwd-in-std-bytes.md).
- windows/amd64: a link from std's half (decision 0409) caches the PDB's std part beside the half, named for the half's id: an edit's PDB reads neither std.store.pdb nor std's parts (HTTP edit, Mac cross link: the PDB parts 13 to 4.6 ms, the link 42.5 to 34.9 ms), with the same PDB bytes as a full link. The PDB writer's std part (std's functions' records and line blocks) is cached the same way, std's CodeView types now coming first in a link through the store: with std's CodeView types: an HTTP server edit's PDB 14.5 to 2.3 ms, its link 34.9 to 18.4 ms (57.0 before std's half; Mac cross link).
- A separately compiled Windows build links std from a cached half: std's
  sections as the last full link laid them out, with only the
  relocations an edit can change, so an edit's link no longer reads std's
  38 MB store (an HTTP server's edit link 57 ms to 36 ms in a cross
  build); the output is the same bytes as a full link.
- `xo run` and `xo test` on Windows start the program before its PDB is
  written: the .exe names the PDB by a GUID that does not depend on the
  PDB, so the PDB is made while the program runs and xo waits for it
  before exiting (a small program's link 29 ms to 5 ms on a native
  windows/amd64 host); `xo build` is unchanged, and the files are the
  same bytes either way.
- A push (or any change) inside `Mutex.with(fn(var l) { ... })` no
  longer copies the protected list: the value moves into the closure on
  the native backends and LLVM. 200,000 pushes, one per `with`, took
  31.4G instructions and now take 120M; an error or fault in the
  closure still leaves the value unchanged.
- Native heap: blocks of 16 KiB and larger (size classes 68 to 72) are page aligned and carved
  from 4 MiB aligned page chunks whose first page is a table of their classes and list links
  (decision 0425; std/native/llrt alloc.xo, heapos.xo pchunk and map_aligned, cabi.xo,
  heapprof.xo), so a free block of those classes keeps no resident page for its prefix and links
  and heapos.xo scavenge gives back every page of it (classes 69 and up, as before); 0383's cut stops at the 8 KiB class (CUT_MAX_CLASS 67). Sanitizer and --race builds keep
  the prefixed layout (heapos.pages_on). Self build, cache off: peak memory footprint 7688 to 6855 MB; --ab wall 1.020 (0.999 to 1.030), CPU 1.024.
- **Fix**: `XO_PROF=cpu` profiles count time on macOS and Linux: macOS
  dropped most profiling signals (a 4-task program at 1 kHz got 0.14 of
  the samples its CPU time implies; now 0.970), so a profile's counts
  were only good for shares. A sampler thread now samples each thread
  once per period of CPU it used; on Linux each sample counts the
  thread's CPU time since its last one, so ticks the process-wide timer
  merged are not lost (4 tasks at 1 kHz on linux/arm64: 0.683 to 0.999).
- BREAKING: the `Net` interface gains `interfaces() -> List[NetInterface]
  ! NetErr` (Go's net.Interfaces with addresses, decision 0426): a type
  implementing `Net` adds it.
- BREAKING: the `Proc` interface gains `usage()` and `children_usage()`
  (`ProcUsage`: CPU time and peak memory, Go's getrusage, decision 0426):
  a type implementing `Proc` adds both.
- BREAKING: the `Fs` interface gains `disk_usage(path) -> DiskUsage !
  FsErr` (Go's statfs, decision 0426): a type implementing `Fs` adds it.

## v0.35.0 (2026-10-30)

- Native Windows DNS record lookups (`lookup_mx`, `lookup_txt`,
  `lookup_srv`, `lookup_addr`) work: Xo's own DNS client asks the network
  adapters' DNS servers and reads the Windows hosts file, as Go's pure Go
  resolver does (Go's default asks the system resolver, so Windows' NRPT
  and DNS over HTTPS settings are not consulted; decision 0427); they
  returned "not supported" before.
- A native build that rebuilt nothing hits the binary cache again: the
  per-function cache's spill files (decision 0418) are written to the
  build directory's spill/ subdirectory, which the link's cache key
  skips; in the directory itself a cold build's spills made its key
  differ from an identical warm build's, so the second build linked
  again (TestMachoBinCache).
- The native back end's parts own their functions' SSA bodies and drop
  them as each part is emitted; the module keeps shells with body facts
  (decision 0424). The self build's heap past emit 9452 to 8180 MB and
  its peak 10764 to 9837 MB (footprint 7667 to 7287 MB); the output is
  the same.
- The back-end cache's pack segments hold one LZ4 block per entry and
  are written and read one entry at a time (decision 0418): a build's
  new entries leave the heap as each part finishes instead of at the
  store, and a read decodes only the entries it wants. The pack
  directory's name carries the format, so older xos never read the new
  segments; the first build after the upgrade stores its entries again.
  Self build with the cache on: the cold build's footprint 10428 to
  8371 MB (its cache-off build 7924 to 8350), the second build's
  5809 to 4807 MB and its CPU 21.4 to 9.7 s.
- std/crc32 on x86-64: IEEE (and gzip's and zip's CRC-32) folds 64 bytes
  a step with PCLMULQDQ (on 256 bit registers with VPCLMULQDQ), 0.12 of
  its time, Go's speed (was 8.08x); Castagnoli past 504 bytes runs three crc32q
  streams at once, 0.85x Go's time (was 1.74x).
- std/crc32 on arm64: Castagnoli past 504 bytes runs three crc32cx chains
  at once, 0.48 of its time (about twice Go's speed).
- Native DNS lookups keep /etc/resolv.conf and /etc/hosts in a process
  cache, rechecked every 5 seconds as Go's resolver does: an MX lookup
  runs 0.637 of its former instructions, 1.004x Go's.
- `use go`: Go's functional options (a variadic of an unnamed function type,
  `optFns ...func(*s3.Options)`) bind as a List of Xo functions, so AWS
  SDK v2's `s3.new_from_config` and every s3 client operation bind
  (decision 0422). Binding format 23.
- `use go`: a Go type that implements another package's interface its
  package's signatures name gets an `as_` method for it, so chi's router
  goes where Go takes net/http's Handler
  (`httptest.new_server(r.as_handler())`, decision 0416 addendum).
  Binding format 26.
- `use go`: the `as_` upcasts also cover the exported interfaces of the
  packages a package imports, named by its signatures or not, so AWS SDK
  v2's `credentials.new_static_credentials_provider(...)` goes to
  `aws.Config.set_credentials` as `as_credentials_provider()` (decision
  0416 addendum, widened). Binding format 28.
- `use go`: a package in a nested Go module (aws-sdk-go-v2's
  `service/s3`, its own module inside the root's path) no longer takes the
  enclosing module's `require go` pin: it binds at its own version, `xo
  check` asks for its pin (XO1319), and `xo mod tidy` adds it.
- `use go`: a Go channel given to Xo is a `go.Recv[T]` (decision 0421):
  `recv()`, `try_recv()` and `each(f)` receive what Go sends (fsnotify's
  events, go-redis's pub/sub messages); a waiting receive is a
  cancellation point. Binding format 25.
- Linux edit builds link faster again: a separately compiled ELF link reuses std's half of the last link, std's code, read only data and DWARF already relocated (decision 0420; XO_STD_HALF=off turns it off). The HTTP server's edit link went from 39.1 to 13.8 ms on linux arm64 (against the previous xo) and from 60.1 to 39.3 ms on linux amd64 (against the same layout without the half); the program's code now sits in its own segment after std's.
- darwin edit builds: a program that defines a name std defines weak no longer leaves a std half that a later program could link against without that definition (decision 0409).
- Linux edit builds link faster: a separately compiled ELF link no longer walks std's objects a second time and computes its undefined names once per step (decision 0420). Dropping the second walk took the HTTP server's edit link from 48.6 to 38.3 ms on linux arm64; the binary can keep a few more std bytes (xo: 0.004%).
- std/crc32: Castagnoli runs on arm64's CRC32CX (0.21 of its time, Go's speed);
  std/fnv's 32 bit sums 0.79 of their time.
- `use go`: methods of a named basic type bind as package functions
  taking the value first (`time.month_string(3)` is "March",
  `fs.file_mode_is_dir(m)`), decision 0416. Binding format 20.
- std/crc32 and std/fnv: Go's hash/crc32 (IEEE and Castagnoli,
  `checksum` and `update`) and hash/fnv (the 32, 64 and 128 bit FNV-1
  and FNV-1a sums, and `update` to continue one).
- `use go`: a struct field or package variable of a Go function type binds
  a setter taking an Xo function (`s.set_on_error(fn(msg: Str) { ... })`),
  converted as a callback parameter is, so hooks such as an error handler
  or a check function can be set from Xo. Binding format 17.
- `use go`: a Go pointer to a basic type binds as `T?`, a copy at the
  boundary (decision 0419): options structs with optional fields
  (`opts.set_limit(Some(10))`, `opts.name() ?? "none"`) bind; a parameter
  Go writes through stays skipped. Binding format 21.
- `use go`: go.uber.org/zap binds again: the binding named its generic
  constraint interface `ObjectMarshalerPtr[T]` (`interface{ *T;
  ObjectMarshaler }`) as a type, which Go rejects, so the whole package's
  build failed. A constraint interface, and a function constrained by one
  (zap's `object_values`, `objects`), is skipped now. Binding format 27.
- std/dns: MX, TXT, SRV and reverse (PTR) lookups over a Net, Go's
  LookupMX, LookupTXT, LookupSRV and LookupAddr, with `Resolver{server}`
  to ask one server (decision 0417). Native on Linux and macOS; Windows
  native lookups return `Io` for now.
- `use go`: a Go function value given to Xo (a result such as
  `fnval.adder(2)`, a function field or variable read back) is an Xo
  function `uses go` that calls Go. Binding format 22.
- `use go`: a callback or Go function value with several results returns
  them as an Xo tuple (`fn() -> (Int, Str) ! go.Error`). Binding format 24.
- std/crypto: `ed25519_sign` also takes Go's 64 byte private key (the
  seed, then its public key) and signs without deriving the public key:
  0.55 of the seed form's time, 0.65 of Go's.
- macOS arm64 edit builds link faster: a separately compiled build keeps std's laid-out half in the back-end cache and links only the program against it (decision 0409). The HTTP server's edit link went from 23.7 to 9.9 ms, fib's from 9.4 to 3.3 ms. The program's code is now in its own section (`__TEXT,_ptext`) after std's; lldb, dsymutil, codesign, Xo tracebacks and profiles read it as before. `XO_STD_HALF=off` turns it off; a `--layout` build keeps one `__text`.
- **Fix** (0.34.0): a linux/arm64 build assembled through a stock `cc` (GNU as, or clang with its default processor) failed on `crc32x` ("selected processor does not support" / "instruction requires: crc"): the assembly header declares `.arch_extension crc` beside crypto, aes and sha2.
- std/crypto: Ed25519 signing reduces its scalars with Go's Montgomery
  products instead of bit by bit: sign 0.66 and verify 0.89 of their
  time (sign 1.19x Go's, was 1.81x).
- BREAKING: prelude `FileInfo` gains `is_symlink: Bool` (default
  false): `read_dir` and `walk` report a symbolic link itself (Go's
  Lstat), `stat` follows it. A pattern that destructures FileInfo field
  by field adds the field; struct literals keep working.
- std/backoff: exponential backoff with jitter and `retry`, cenkalti/
  backoff v4's ExponentialBackOff and Retry, over the Clock and Rand it
  is given; `retryable` decides which errors are retried.
- `use go`: Go's `error` outside a final result binds as `go.Error?`
  (`errors.is`, `errors.as_`, error parameters and fields), and sentinel
  error variables as functions (`io.eof()`), so
  `errors.is(Some(e), Some(io.eof()))` matches a Go error (decision
  0416). Binding format 15.
- `use go`: a handle converts to an interface its Go type satisfies with
  `as_<interface>()` (`resp.body().as_reader()`, `buf.as_writer()`,
  `url.as_stringer()`; decision 0416), since Xo does not convert handles
  implicitly; gobind adapter errors quote the Go line. Binding format 14.
- `use go`: Xo functions implement Go interfaces (decision 0416): a
  binding declares a constructor per interface, one function parameter
  per method (`io.writer(write: fn(p: Bytes) -> Int ! go.Error { ... })`,
  `io.reader(read: ...)`, `http.handler(serve_http: ...)`,
  `sort.interface_(len: ..., less: ..., swap: ...)`), so `io.copy`,
  `http.handle` and `sort.sort` take Xo implementations. A Read method's
  function is given the buffer length and returns the bytes. Binding
  format 13.
- `use go` binds Go callbacks that return an error (decision 0416, step
  1): `func(int) error` is an Xo `fn(Int) -> () ! go.Error`, its `Err`
  Go's error (the Go error itself when it came from Go, so `errors.Is`
  works); `go.error(msg)` makes one (Go's `errors.New`). Binding
  format 12.
- `use go` binds generic Go functions (decision 0415, stage 1): a Go
  generic is an Xo generic with its constraints mapped (`any`: none,
  `comparable`: `Eq`, `cmp.Ordered`: `Ord`, `~[]E`: `List[E]`,
  `~map[K]V`: `Map[K, V]`), instantiated by Go at build; an Xo struct or
  List passes through an `any` type parameter untouched; a type argument
  Go must compare with no comparable Go value is `XO1106`. Go's `slices`
  and `maps` stay unbound (the prelude covers them). Generic types are
  stage 2. Bindings an earlier xo cached are made again (binding
  format 10).
- `use go` binds generic Go types (decision 0415, stage 2): a generic
  type is a generic handle (`lru.Cache[K, V]` is `Cache[K: Eq, V]`) with
  its methods and fields bound over its type parameters, and a function
  or method that takes or returns an instance (`*Cache[K, V]`) uses it.
  Instances over a type Go and Xo represent differently (`Int` for Go's
  `int`) and generic types of another package are skipped. Binding
  format 11.
- std/crypto: Ed25519 key generation, signing and verification on Go's
  edwards25519 algorithms (a fixed base table, a variable time double
  multiplication for verify): 0.27, 0.35 and 0.40 of their time.
- std/rate: a token bucket rate limiter, golang.org/x/time/rate's
  Limiter (`allow`, `reserve`, `wait`, `set_limit`, `every`), reading
  the Clock it is given, so tests run on the virtual clock.
- std/toml: `toml.encode(v)` writes a record or map as a TOML document in
  pelletier/go-toml v2's Marshal layout (literal strings where they can
  be, tables and arrays of tables after plain keys), so a program can
  write its configuration file back.
- std/toml: `toml.encode(v)`, a value as a TOML document in
  go-toml v2's Marshal layout (std survey gap 16).
- std/x509: creating certificates and requests and parsing CRLs, as Go's
  crypto/x509: `create_certificate` from a `Template` (self-signed or
  issued by a parent), `self_signed(r, hosts, now)` for development
  certificates (an ECDSA P-256 key, both as PEM), `create_request`,
  `parse_request`, `parse_revocation_list` and their signature checks;
  std/crypto `marshal_private_key` (PKCS #8). Ed25519 and RSA
  certificates and requests are byte for byte Go's (corpus x509create).
- prelude: `create_dir_all_mode(fs, dir, mode)`, create_dir_all with
  the directories it makes given an exact mode (Go's os.MkdirAll with a
  permission, without the umask).
- prelude: `write_atomic(fs, path, data)` replaces a file so a reader or
  a crash sees the old contents or the new, never a part (temporary file,
  sync, rename, directory sync), and `File.sync` (Go's File.Sync). The
  Go backend's MemFs rename keeps the file's mode.
- prelude: `walk_dir(fs, dir, visit)` with `WalkStep` (Continue,
  SkipDir, Stop): Go's filepath.WalkDir over any Fs, returning the
  visited entries.
- std/cli: `float_flag` and `Parsed.float` and `float_opt`, a floating
  point flag in `Float.parse` syntax (Go's flag.Float64).
- `use go` binds Go's `any` (decision 0412): a parameter or result of
  type `any` is a `go.Any`, an opaque Go value; `go.any(x)` makes one
  (the elements of a list literal for `...any` convert implicitly:
  `fmt.sprintf("%d %s", [n, s])`), `as_int()`, `as_str()`, `as_list()`,
  `as_map()` and `as_handle[T]()` read one back, and `go.out[T]()` is a pointer
  a Go function fills (`rows.scan`, `json.unmarshal`). A value with no Go
  value is `XO1106`. Bindings an earlier xo cached are made again
  (binding format 9).
- Fix (`use go`, a Windows tester's bug 18): a Go function that writes
  into a `[]byte` parameter (an `io.Reader`'s `Read(p)`, a
  `Decode(dst, src)`) is skipped, as `use c` skips mutable buffers: an
  Xo `Bytes` is a value, so what Go wrote was lost and the program saw
  zero bytes. Using one is `XO1102` with the reason; a function that
  also returns a `[]byte` (`AppendEncode`) is still bound.
- Fix (`use go`, bug 19): a function or method with a parameter of an
  unexported Go type (chi's `MethodNotAllowedHandler(...methodTyp)`,
  bluemonday's `urlRewriter` callback) is skipped; before, the binding
  named the unexported type and the program's Go build failed ("a code
  generator bug") even when the program never called it. Bindings an
  earlier xo cached are made again (binding format 8).
- Fix (`use go`, bug 20): a build whose bindings were made one at a
  time no longer fails on a Go module requirement the binding workspace
  left out (`go build` runs with `-mod=mod`); a Go module failure shows
  go's message and says that removing `.xo/gobind` binds every package
  again, instead of "a code generator bug".
- **Fix** (0.34.0): a program that uses `scope`, `spawn` or `Chan` failed to build with `--backend=wasm` ("the wasm backend does not support the call `rt.stack_switch`, in sched.fiber_direct"): `Chan` word operations (decision 0353) are native only now. TestSelfhostWasm fails when a golden becomes unsupported that is not in `internal/selfhost/testdata/wasm_unsupported.txt`.
- **Breaking** (decision 0410): the prelude's `Proc` interface gains
  `pid()` and `ppid()`, so a user type that implements `Proc` needs the
  two methods (interfaces have no default bodies, core 2.4); a wrapper
  forwards them to its inner `Proc`.
- **Breaking** (decision 0407): the prelude's `Proc` interface gains
  `notify(signals)`, `stop_notify(c)` and `request_stop()`, so a user
  type that implements `Proc` needs the three methods (interfaces have no
  default bodies, core 2.4); a wrapper forwards them to its inner `Proc`.
- **Breaking** (decision 0410): the prelude's `Env` interface gains `hostname()`, so a user type that implements `Env` needs the method (interfaces have no default bodies, core 2.4); a wrapper forwards it to its inner `Env`.
- macOS edit builds (separate compilation, the default): the binary no
  longer embeds std's DWARF. Xo's own tracebacks read segment __XODW, and
  lldb and dsymutil read std's full DWARF (variables included) through a
  debug map from std's part objects and the program's objects kept in the
  back-end cache (decision 0401). A small program's binary went from 2.03
  to 1.32 MB; the link time is unchanged. A binary copied elsewhere after
  the cache was pruned still prints tracebacks with lines; lldb then has no
  std names or variables, and `dsymutil ./prog` keeps them for good.
- Windows: a path given with backslashes (a path flag, a package
  argument, or a path variable such as XO_STD, XO_SEPCOMP_STORE or
  XO_DUMP_DIR) is read as the `/` form at entry, and a UNC path
  (`\\server\share\x`) keeps its share as its volume; before, some
  variables were taken as relative paths and a UNC root lost a slash.
- **Breaking** (decision 0406): the prelude's `Net` interface gains
  `dial_timeout(addr, d)` and `lookup_host(host)`, so a user type that
  implements `Net` (a fake or wrapper passed where a `Net` is expected)
  needs both methods; interfaces have no default bodies (core 2.4). A
  wrapper forwards them to its inner `Net`; a refusing fake returns
  `Err(NetErr.Denied(addr: ...))` as its `dial` does.
- std/template: Go's html/template as the html mode (decision 0408):
  `parse_html` escapes every action's output for the HTML, attribute,
  URL, JavaScript or CSS context it lands in; `template.html(s)`, `css`,
  `js`, `jsstr`, `url`, `attr` and `srcset` make trusted content that
  passes through in its own context; custom functions through
  `parse(funcs:)` (`TemplateFn`, Go's FuncMap). std/html (spec 39):
  `escape_string` and `unescape_string`, Go's html package.
- **Breaking** (decision 0408): `json.Value` gains the variant
  `Trusted(kind: Str, s: Str)`, content a template trusts in one context
  (`template.html(s)` and its siblings make it; `parse_value` and `decode`
  never do; `encode` writes the plain string). An exhaustive `match` on
  json.Value needs an arm: `xo fix` adds it as a hole (XO0301), or add a
  wildcard.
- Fix (miscompile): two modules whose paths end in the same name
  (app/a/util and app/b/util, used with `as`) had their functions,
  methods and constants share one name, so on the native and wasm
  backends a call to one ran the other's body (LLVM refused the build;
  the Go backend was right). Such a module is now named by its path.
- xo build: when std's store build fails (a std edit only the store's
  full check rejects), every separately compiled build prints one
  warning with the std file:line and builds the whole program; before,
  the fallback was silent. internal/arm64 TestStdStoreBuilds (run under
  -short too) builds the store from scratch.
- std/x509 (new, milestone 0.35): X.509 certificates as Go's
  crypto/x509: `parse` and `parse_pem` give a `Certificate` with its
  names, validity, key, SANs, basic constraints, key usages, key ids and
  every extension; `verify` builds and checks the chains to given roots
  at a given time (Go's Verify, with its error texts);
  `verify_hostname`, `check_signature_from` and `system_roots(fs)` (the
  roots TLS uses). std/tls: `TlsConn.peer_certificates()` and
  `roots_of(certs)`. Spec std.md 41; the corpus x509 compares every
  field, error and verifyTests row with Go's.
- Profile-guided code layout, stage 1 (decision 0403): `xo prof FILE
  --layout=xo.layout` reduces a CPU profile to a layout file, and `xo
  build` and `xo run` order the program's functions by it (the sampled
  ones first by weight, a callee after its caller) when the module root
  has `xo.layout` or `--layout=FILE` names one; `--layout=off` ignores it.
  The file is a source of the build (its hash is in the build info); a
  layout of another target is ignored with one line.
- std/crypto: authenticated encryption and key derivation (milestone
  0.35): `enum Aead { AesGcm, ChaCha20Poly1305 }`, `aead_key(alg, key)`,
  and on an `AeadKey` `seal_random` and `open_random` (a random nonce
  kept with the message, the way to seal unless a protocol counts
  nonces) and `seal` and `open` with an explicit nonce; `hkdf_extract`,
  `hkdf_expand` and `hkdf` over any `Hash` (Go's cipher.AEAD and
  crypto/hkdf; spec std.md 11). Vectors from Go's tests and Wycheproof
  in internal/stdtest/testdata/corpus/aead; bench/perf/aead against Go.
  A separately compiled program's link places the std atoms the file
  names first too (stage 1b, darwin), next to its own hot code.
- Windows: the path variables (XO_STD, XO_MODCACHE, XO_BACKEND_CACHE_DIR,
  the XO_SEPCOMP_STORE and _FACTS paths, XO_STD_STORE, the sysroots,
  XO_BUILD_DIR, XO_GOBIND, XO_GOCACHE and the binding directories) given
  as `C:\x` are taken as `C:/x` when xo starts, as the path flags already
  were (compiler/xo opts.xo path_env): a backslashed one was taken as a
  relative path.
- xo build for windows: the PDB GUID is made from the objects' content,
  not their cache keys, so a build with the cache off, or with separate
  compilation's facts given explicitly, has the same GUID as the default
  build.

## v0.34.0 (2026-10-29)

- Windows: xo starts its child builds without an `env` program, which a
  Windows host has only under Git Bash: `xo dev stdcache` (std's
  variants for separate compilation) failed in 30 ms, and `--backend=go`
  (and `use go`) could not start the Go build from PowerShell or cmd
  (compiler/xo tools.xo env_command: the variables set on the command).
  Also on Windows: xo started from Git Bash finds itself without the
  `.exe` in argv[0], an `XO_BACKEND_CACHE_DIR` given as `C:\x` is taken
  as absolute, and `xo dev stdobj` takes `C:/x` as absolute (it prefixed
  the working directory to any path not starting with `/`).
- xo build: the first build of a program (which writes the std record)
  and every later one (which load it) have the same build id and bytes;
  the loader hashed empty sources for the std files it had not parsed
  into the build info's `<std>` entry (112 bytes of id strings differed,
  130 on Windows with the PDB GUID; code identical).
- xo build on x86 Linux: a build that assembles through cc (`XO_NOLIBC=0`,
  xotool's seed smoke build, the self build) failed with GNU as ("unknown
  pseudo-op: .arch_extension"): the linux assembly carried the arm64
  crypto directives on every architecture; they are arm64 only now.
  xotool's seed smoke message keeps the assembler's and linker's error
  lines (it said only "cc failed").
- xo: an edit more than a minute after the previous one no longer
  rebuilds std's cached entries twice: the backend cache's identity
  named a std facts entry by its modification time, which the cache's
  own touch moves (gotchas/cache-key-stamped-by-touched-mtime.md).
- Separate compilation (decision 0388) stage 2 is on by default: a
  `xo build` or `xo run` that compiles separately checks the program
  against std's records (XO_STD_EXPORT=1's path) without parsing std;
  XO_STD_EXPORT=0 turns it off, verify compares. The readiness list
  (the full cmd/xo and compiler/check suites, the native goldens on and
  under verify, the fixed point, a new user's first build) is in
  bench/results/sepcomp-edit-stage2-2026-10-28.md.
- xo: the host OS is the OS xo was built for (compiler/hostpath host),
  not a `uname -s` subprocess run four times a build; the run cache's
  miss check on a fib edit drops from 3 to 17 ms to 0 (8 interleaved
  edits against main, a loaded machine).
- Compiler: a loop that stores into a List field of a struct it carries
  (`h.chunks[off] = c`, `s.lanes[l] ^= w`) checks the list's copy on
  write once on the way into the loop, as a loop over a local list
  already did (compiler/ssa rc.xo hoist_reuse, decision 0208 addendum),
  and the loop keeps such a field's length in a register (compiler/arm64
  isel.xo): the store was a count check, a length load and an address
  computation each time. Instructions against the parent's xo (outputs
  equal): flate's hdec_init in its earlier field form (std at
  07a089cec), archive unzip 0.9567 (the hand-hoisted locals, 3de077d62:
  0.9509); SHA3-256 of 1 MiB 0.962, its quiet --ab wall 0.987 (0.981 to
  0.993); archive zip 0.994 (wall within noise); a 512-store fill
  through a struct field 2.403G to 2.299G instructions, a local list's
  2.298G.
- `xo build` and `xo run` compile separately by default on darwin and
  linux, arm64 and amd64, and windows/amd64 (decision 0388 stage 3): std's functions come from std's prebuilt
  variants in the backend cache (its store and facts), so an edit
  compiles and links only the program's own code. An llvm-fib edit
  takes 111.5 ms median against 229.0 with 0.33.0, the HTTP server's
  225.0 against 579.5 (bench/results/sepcomp-edit-fib-2026-10-28.md,
  sepcomp-edit-http-2026-10-28.md). The first build after std changes
  builds the whole program and std's variants in the background.
  --release, --race, a cc link, a program that uses C, and flags or
  variables that change std's code build the whole program as before;
  XO_SEPCOMP_DEFAULT=0 or XO_SEPCOMP=0 turns it off.
- Separate compilation (decision 0388) stage 2, opt in with
  XO_STD_EXPORT=1: the stdx entry carries a header (std's files and
  directories stamped by size and time, the content hashed within 2 s
  of recording) and std's module closure, so a build whose stamps hold
  makes std's modules from the record without reading a std file, and
  a separately compiled build parses only the std files holding a
  generic object (23 of 239), joining other trees on demand; a std body
  outside the facts that meets a pending tree rebuilds the front end
  with every tree. fib's edit checks in 18 ms instead of 33, the HTTP
  server's in 27 instead of 60; the edits take 0.08 and 0.16 s
  (bench/results/sepcomp-edit-stage2-2026-10-28.md).
- Compiler: reference counting insertion (compiler/ssa rc.xo) does the
  same work with fewer copies: the live leaf sets sort by one Int key
  (the paths' ranks, no string compared), the walk's lists are made with
  their capacity and the block's pre-code list is no longer copied on
  every edge, dead field reads go in one worklist pass,. A cold
  self build of xo retires 4.4 percent fewer instructions (2,157 to
  2,062 billion; insert_rc was 24 percent of the build's CPU, its
  largest single cost); output identity against the parent (202 compared,
  0 differing) and the fixed point hold
  (bench/results/insert-rc-2026-10-28.md).
- `xo bench --ab` without --max-load counts a round as loaded from the
  load before its first round plus 3 (at least 6), not a fixed 6, and
  prints that baseline in its load line: an idle machine at 4.4 to 5 lost
  most rounds of multi-threaded workloads.
- amd64: Xo's x86-64 assembler pads every jump (jmp, jcc, call, ret) and
  every cmp/test/add/sub/and/inc/dec a jcc macro-fuses with off 32 byte
  boundaries with NOPs before it, and 32 byte aligns code sections, so
  no jump runs from the legacy decoder on the Intel cores with the JCC
  erratum (Skylake through Comet Lake; decision 0398, compiler/macho
  asm_amd64.xo x86_jump_pad). sort1M on an i7-9750H ran 73 to 90 ms over
  32 placements of the same code (Go 67) depending only on where
  pdq_partition's loops landed; 69 to 72 ms over the same 32 placements (Go 67), every one under the unpadded best of 73; interp 160 to 128 ms
  (bench/results/sort1m-x86-2026-10-28.md). `assemble_elf_amd64_raw` and
  `assemble_macho_amd64_raw` keep clang's bytes for the encoder goldens.
- `xo vet --cost` notes a Str or Bytes slice in a loop read only by index,
  length or equality (XO0913) and a small List made and only read every
  iteration (XO0914); a repo test keeps std free of new ones
  (knowledgebase/std-performance-guide.md).
- Native backends: a loop that dispatches through a jump table (a `match` of
  8 or more arms, decision 0051) gets its latch, header and dispatch copied
  into each arm, so each arm ends in its own table branch (decision 0397,
  compiler/arm64 threadsw.xo; XO_PASSES=-thread_switch turns it off). The
  interp benchmark ran 204.5M to 281.4M cycles depending only on where its
  one `br` landed; threaded it runs 158.4M to 169.1M over the same 16
  placements (bench/results/interp-placement-2026-10-28.md). `XO_ARM64_PAD=K`
  puts K nops before every function label for such placement sweeps
  (decision 0075's knob, in the Xo emitter)
- `xo bench --ab` started by heavy.sh as a gate or a slot run exits 2 at once
  saying to run it as its own HEAVY_CLASS=measure job, where it waited for the
  quiet window that was waiting for it (a 28 minute deadlock, 2026-10-27)
- The windows/amd64 linker builds each output section as bytes appended
  whole, with its relocations written over them, where it pushed every input
  byte into a list and wrote every output byte alone; the HTTP server's edit
  719 to 694 ms (the .exe and .pdb byte for byte the same)
- A windows/amd64 edit rebuild no longer rewrites the DWARF slots of every
  part's assembly text: the COFF parts are keyed and assembled with the
  placeholders and the real paths patched into each object, as the Mach-O
  parts are; the HTTP server's edit 795 to 719 ms (the .exe and .pdb byte
  for byte the same)
- Breaking: a `uuid.Uuid` is two Ints (its 128 bits) instead of its canonical
  text (decision 0387; deprecated in 0.33.0 as vet's XO0912). Migration: `u.0`
  becomes `u.display()` (or `"${u}"`); `uuid.Uuid(s)` becomes `uuid.parse(s)?`;
  a pattern `uuid.Uuid(t)` becomes a binding and `t = u.display()`; `u.0 < v.0`
  becomes `u < v` (the bytes' order, as before). The checker names
  `display()` on `u.0`. Against google/uuid: parse 1.18, string 1.02, bytes
  1.75 times Go's time (from 1.23, 0.35 and 4.24).
- A windows/amd64 build writes its PDB faster: the DWARF reader pushes each
  variable and inlined call in place instead of copying its function out and
  back, keeps its abstract origins' records in a list indexed by a map, and
  the module stream is sized first and then written into one buffer, and an
  inline site's ranges are sorted only when out of order and its children
  found once, and a location list's expressions are read in place (one
  that repeats the entry before shares its pieces); the HTTP server's edit
  spends 66 ms in the PDB instead of 105
  (the PDB and the .exe byte for byte the same)

## v0.33.1 (2026-10-28)

- `use go` with an xo-gobind from another xo (an old one on PATH, or
  XO_GOBIND) is XO1101 naming the helper and both binding formats
  ("xo-gobind at PATH wrote binding format 5, this xo reads 7"), where every
  check said only that no current binding existed
- `use go` keeps working when the installed Go is newer than the one the
  release's xo-gobind was built with (decision 0393; a 0.33.0 tester with Go
  1.27 had every bind panic on its export data): a release carries the
  helper's Go source under lib/xo (go.mod, cmd/xo-gobind, internal/gobind,
  internal/gotool: 96 KB, about 30 KB more in the archive), and xo builds
  the helper with the installed Go once into
  `<user cache>/xo/gobind/<source>-<go version>/` and uses that build. A
  helper that still meets newer export data says so, naming both Go
  versions and the XO_GOBIND workaround, instead of panicking.
- `use go`: a Go type two bound packages use is one Xo type (decision 0392):
  `net.tcp_addr_from_addr_port` takes the `netip.AddrPort` netip makes, and
  golang.org/x/text/cases' functions take `language.Tag`, where each binding
  declared its own copy that nothing converted (Intel tester, 0.33.0, b14);
  bindings are regenerated (format 7)
- `==` on a Go value the package hands out by value (`netip.Addr`,
  `language.Tag`) compares by value as Go does, where two equal addresses
  were unequal (pointer identity); a struct the package passes only as `*T`
  (`*url.URL`) still compares by pointer, as Go's `==` on the pointers;
  bindings are regenerated (format 6) (Intel tester, 0.33.0, b15)
- `use go` on Windows finds the shipped bin/xo-gobind.exe (beside xo.exe, a
  release layout, or PATH split on `;`), where it looked for `xo-gobind`
  with no `.exe` and took only `/` paths as directories (Windows tester,
  0.33.0, bug 13)
- `xo mod tidy` on Windows no longer doubles `C:/` paths (`C:/w/C:/w/x`):
  its absolute path check, and six others in the CLI, use the host's path
  rules (Windows tester, 0.33.0, bug 15)
- `use go` of a Go module whose go.mod has a patch-level go line
  (golang.org/x/text: `go 1.26.0`) builds with the Go backend: the generated
  go.mod's go line is at least the binding workspace's, where `go 1.26`
  stopped go build with "updates to go.mod needed" (Intel tester, 0.33.0,
  b16)
- `xo mod tidy` in a fresh clone with a `require go` pin and no binding yet
  stops with XO1320 ("run `xo check` once, then `xo mod tidy` again")
  instead of exiting 0 without the pin's xo.lock lines (Intel tester,
  0.33.0, b17)
- `xo check --no-gc` (and a native build) of a `use go` program reports one
  XO1201 per Go package and file, at its `use go` line with the count of its
  uses, instead of one per Go call (a tester's program had 45)

## v0.33.0 (2026-10-27)

- A windows/amd64 edit rebuild assembles only the parts it changed (their
  objects kept in the back-end cache, the rest assembled on parallel tasks as
  on darwin and linux): the HTTP server's body edit 2783 to 1179 ms, llvm-fib's
  917 to 560 ms
- `xo build` and `xo run` skip inline `test` blocks, as they skip `_test.xo`
  files (decision 0389): a block is not type-checked by a build, so an error in
  it fails `xo check` and `xo test` but not `xo build`, and a build never loads
  std/testing (with its http, sql, log and json imports) for one. `xo test`,
  `xo check`, vet, fix and the language server check them as before.
- AES-GCM on amd64 is about 3.4 times faster: eight blocks a round with AES-NI
  and PCLMULQDQ, as Go's assembly does (16 KiB records on an i7-9750H: sealing
  1.09 and opening 1.02 times Go's time, from 3.67 and 3.49); an AES key's setup
  takes half the time with AES instructions (1.28 times Go's)
- ChaCha20 is about 4 times faster where it runs the portable code (amd64,
  wasm): its block keeps the state in locals instead of lists (ChaCha20-Poly1305
  on an i7-9750H 5.9 times Go's time, from 20.4)
- ChaCha20-Poly1305 on amd64 runs ChaCha20 and Poly1305 in one loop, with AVX2
  where the CPU has it (SSE otherwise) and Poly1305 in 64 bit limbs: sealing
  16 KiB records takes 1.25 times Go's time on an i7-9750H, from 3.10
- ChaCha20 is about 4 times faster where it runs the portable code (wasm): its
  block keeps the state in locals instead of lists; on amd64 it runs SSSE3, two
  blocks at a time, about 10 times faster than before (ChaCha20-Poly1305 on an
  i7-9750H 3.1 times Go's time, from 20.4)
- A native build no longer hashes the 2.1 MB of std/rt's files for its build
  information each time (a memo keyed by their sizes and modified times), and a
  test build's link cache key reuses each object's back-end cache key instead of
  hashing the objects again
- The first edit after a cold build of a mid-sized program (the HTTP server's 35
  parts) regenerates only the edited part instead of all of them: its parts
  are kept from the first build when they are under 128 MiB in all (before, only
  a module of fewer than 16 parts).
- `xo build` and `xo run` load std/testing only when a program file has a test
  block (it imports http, sql, log and json, so every build parsed them): an
  llvm-fib edit rebuild 283 to 244 ms. `xo check`, `xo test`, vet and the language
  server load it as before, and a build still type-checks inline test blocks.
- `--backend=amd64` edit rebuilds for windows reuse every unchanged function
  and part through the back-end cache too, as darwin and linux builds have since
  2026-10-26 (each cache entry carries the Win64 thunks its functions call through)
- An edit rebuild is a few ms faster: the checker's syntax trees and tables are
  released on a task beside the passes after the SSA is built, not on the build's
  thread. The landings and the cleanup per function go through the back-end
  cache (decision 0382, default on; XO_CHAIN_KEYS=0 turns it off), keyed by the
  front end entry each body came from and what its replay set, and the reference
  counting's keys are chained from each body's cleaned-up form: quiet --ab, one
  xo with it off and on, the HTTP server's edit 603.5 to 580.8 ms, llvm-fib's
  263.8 to 259.8 ms.
- `--backend=amd64` edit rebuilds on darwin and linux reuse every unchanged
  function and part, as arm64 builds do (the per-function and part back-end
  cache, lazy inline-cache decode and the deferred inline verification): a body
  edit of the HTTP server for linux/amd64 rebuilds in 676 ms instead of
  1244 ms (arm64: 596 ms), llvm-fib in 290 ms instead of 465 ms, and each
  edited binary is byte for byte a cold build's
  (bench/results/amd64-edit-cache-2026-10-26.md). windows/amd64 keeps building
  every function on an edit for now.
- An unchanged `xo build`, `xo run` or `xo test` (a run cache hit) checks its
  inputs on tasks: the program's own files first in order, so an edit still misses
  at its first file, then the std files (hundreds) in parallel.
- `--race` no longer reports a data race between tasks that only reused one stack
  (the Windows tester's report on v0.32.0: tasks looping only over
  `m.with(fn(var c: Map[Int, Int]) { c[k] = v })` reported WARNING: DATA RACE
  every run; a spawn site that takes a Mutex in a loop runs its tasks one after
  another on one fiber stack, and the finished task's accesses to the
  same stack slot were still in ThreadSanitizer's shadow). A task now starts with
  the shadow of the dead stack below it reset (sanhook.xo dead_stack_reset).
  Checked on darwin and linux/arm64 (the arm64 backend with clang's
  ThreadSanitizer) and on windows/amd64 (CI run 40418639701: 120 of 120 runs,
  the planted race still reported in all 60 of its runs).
- darwin/amd64 builds empty the functions nothing reaches by default, as every
  other native target already did (the hollow pass, decision 0371; it was
  `XO_PASSES=+hollow` until an x86_64 Mach-O binary of it had run: the Intel
  tester's v0.32.0 round ran a hollowed web server through CRUD, 404, load and
  SIGINT). `XO_PASSES=-hollow` turns it off.
- `xo query api std/json` lists std/json's surface outside a module too (it
  printed an empty list: the module was not loaded, and std's declarations
  carry no `pub`); `xo query deps` and `imports` of a std module say std
  packages are not followed instead of "no package among the checked
  modules".
- Every native build is about 10 ms faster to start: the C toolchain's identity
  (`cc --version` and a stat(1) of it, which the run cache's key reads) is
  remembered across builds in the backend cache, keyed by the size and
  modified time of the tool and, on macOS, of the clang xcode-select points to.
- `xo def`, `xo refs`, `xo symbols`, `xo doc NAME` and `xo type` print
  compact text by default, a record a line, also when standard output is
  not a terminal (decision 0386; they printed JSON on one line there:
  `xo symbols --dir=compiler/ssa` was one 540 KB line, now 1,935 lines
  and 173 KB). `xo symbols [--dir=D] NAME` filters by name (`check_*`),
  `--limit=N` cuts symbols and refs, `--doc` adds symbols' doc comments,
  and `--json` prints the same JSON shape broken over lines. Scripts
  that read the JSON pass `--json`.
- An edit rebuild hollows only the changed parts on linux and on amd64 too (it was
  darwin/arm64 only): an ELF part's facts also key on every part's extra labels
  (hextra/ entries). Per edit, hollow on linux/amd64 went from 196 to 86 ms for
  the HTTP server and 51 to 30 ms for llvm-fib; each edit's binary is the file a
  cold build writes on linux/arm64, linux/amd64, darwin/arm64 and darwin/amd64.
  The store log now counts the hfacts and hextra entries a build writes.
- `xo fix` adds a missing `require go` pin once: each fix round's check now
  reads the xo.mod the previous round edited, where it read the file on
  disk and added the pin again every round (25 copies in one run; Intel
  tester b12).
- `xo build -h` lists `--pack-lists` and `--inline-str`; `--inline-str` on a
  build other than native arm64 warns that it has no effect (decision 0370).
- JSON: a number out of Float's or Float32's range fails with Go's words,
  `cannot unmarshal number 1e400 into Float`, in `decode` and `parse_value`
  on every backend (was `expected number`).
- Native amd64 packs lists of sized integers as arm64 and LLVM do (decision 0369, on
  by default): it kept every `UInt8`, `Int16`, `UInt32`, `Rune` or `Float32` element
  in 8 bytes. A 20M `List[UInt8]` on darwin/amd64 peaks at 44 MB instead of 175
  (field bug b13). The x86 loads of signed narrow elements and the equality of packed
  lists, which the change exposed, are fixed with it.
- The back-end cache stores its entries and pack segments LZ4 compressed
  (decision 0365; a port of the LZ4 block format in xo itself,
  std/native/llrt/lz4.xo): about a third of the bytes written (a warm
  llvm-fib's cache 12.1 MB instead of 34.1), for 9 ms more on a warm
  build of llvm-fib with whole-build reuse off and 8 ms on an edit
  rebuild. Compressed files have their own names (`z<KEY>`, `z-<ID>`), so
  older xos miss them rather than misread them. `XO_CACHE_COMPRESS=off`
  stores plain files.
- `xo def`, `xo doc` and `xo symbols` by name, and `xo query` def, api,
  imports and deps, parse and check no function body, and `xo query
  callers` only the bodies that spell the name: at the xo root `xo def`
  takes 0.38 s and 0.38 GB instead of 1.4 s and 2.0 GB, `xo doc` 0.53 s
  and 0.49 GB instead of 2.3 s and 2.7 GB, `xo query callers` 0.38 s
  instead of 1.6 s; in compiler/ 0.24 to 0.37 s instead of 1.1 to 2.0 s,
  with the same answers. A position's lookup (`xo type`, `xo query type`)
  and `xo query effects` still check every body. `XO_LOOKUP_EAGER=1`
  checks every module and body for every lookup.
- A native build of fewer than 4,096 functions is split into parts four times
  smaller, so an edit regenerates and reassembles less: the HTTP server bench's edit
  rebuild 585 ms to 520, its cold build and size unchanged; xo itself keeps its
  parts (smaller ones made its edits 10% slower).
- A split darwin build hollows and assembles part by part through the back-end cache:
  an edit rescans, hollows and assembles only the parts it changed, and the
  undefined-symbol check combines kept per-part facts (`phase hollow` now includes
  assembling the changed parts). Changing a reachable function's body: llvm-fib's
  rebuild about 330 ms to 280, the HTTP server bench's 740 to 590; the binaries are
  byte for byte a cold build's.
- The whole-build cache records the program's own files ahead of std's, so an edit's
  miss stops at the edited file instead of first hashing every std file: an edit
  rebuild of llvm-fib or conc-mutex 260 ms to 250.
- `xo refs` at a root also leaves unparsed and unchecked each function
  body that spells none of the names looked for: at the xo root with
  `--testdata`, `trim_prefix` (350 references) takes 1.35 s and 1.0 GB
  instead of 15.5 s and 5.8 GB, `json.decode` 0.8 s and 0.7 GB, with the
  same references (`XO_REFS_SPELL=off` checks every body).
- `xo check`, `xo vet` and `xo query` over directories holding two modules
  with one module path (copies of a program) check each of them on its own:
  they read only the first module's files under the path, so an error in
  another copy passed the check.
- `xo def`, `xo refs` and `xo symbols` at a root holding two modules with
  one module path check the first and name the others (JSON `same_path`, a
  note) instead of silently reading only the first's files, which lost
  the others' references (the xo checkout's `example.com/notes`, three
  copies).
- `xo refs` at a workspace or repository root checks only the modules whose
  text spells the name looked for (its last segment, as a whole
  identifier): at the xo root a rare name's query takes 0.9 s and 0.9 GB
  instead of 4.4 s and 3.1 GB (with `--testdata`, 1.4 s and 1.2 GB instead
  of 6.5 s and 3.2 GB), with the same references; it also no longer loses
  the references of a module whose path another module under the root
  shares (`example.com/notes` three times in the xo checkout).
  `XO_REFS_SPELL=off` checks every module.
- An edit rebuild whose every part comes from the back-end cache skips hollowing,
  the undefined-symbol check and assembling (since the entry above, per part):
  llvm-fib's and conc-mutex's edit rebuilds take 270 ms instead of 320.
- An edit rebuild whose edit adds no reachable function no longer decodes every
  cached inlining result it does not verify: `inline.verify` about 18 ms to 7.
  With the entry above, llvm-fib's and conc-mutex's edit rebuilds take 260 ms
  instead of 320.
- `xo bench --ab` with no `--max-load` now marks a round loaded when a side
  starts at a 1 minute load of 6 or more, and leaves it out of the
  statistics unless `--keep-loaded` (it does not wait for the load, as
  `--max-load` does). Before, without `--max-load` no round was ever
  loaded, and a run at a steady load of 20 reported "0 loaded". The summary
  gives each side's median load and "loaded: N of M rounds", with a warning
  when the machine was busy through the run (`--json`: `load_note`).
- A front end cache entry of a closure that made a Map type's helper now
  replays in a program where another body made the helper first; such a
  build printed "the front end cache entry ... did not replay" and was
  made again without the cache. `XO_FE_STATS=1` also prints the counts
  of a build the cache dropped (`fe dropped ...`), which name the miss.
- `xo dev edges` exits 1 with the reason when its program does not check: a
  `use go` or `use c` package with no binding stopped the check before names
  resolve and the command wrote only the standard library's references,
  exiting 0, so a per-directory sweep read it as a program with no references
  of its own. The reason names the package and the `.xo/gobind` file `xo
  bind` or a Go check writes.
- The Go backend builds a call of a std function whose default value is a
  call or another expression (`metrics.Registry.histogram`'s `buckets =
  latency_buckets()`), evaluated at each call as on the native backends; it
  was "unsupported std default value".
- arm64: a retain before a call that only borrows the value moves into the paths after
  it, where a release meets it: a list's Str passed to `Duration.parse`, which keeps it
  only in its error, is no longer counted up and down on every successful parse
  (dur_parse 0.94 of the wall time, 0.979 of the instructions).
- arm64: a match arm whose variant holds no heap value drops nothing: the `Ok(d)` arm
  of a `Result[Duration, DurationErr]` called the Result's drop helper on every parse.
  `Duration.parse` loops 0.973 of the instructions, `cut_prefix` and `cut_suffix` 0.80
  and 0.79, `cut` 0.88, JSON ints 0.97.
- `xo bench --ab` on macOS reports cycles, cycles per op and instructions
  per cycle (ipc, higher is better) beside instructions, each with its
  B/A ratio and interval, from `time -l`'s "cycles elapsed" line, so a
  change that runs fewer instructions but more slowly (a lower ipc)
  shows why; on Linux, whose GNU time has neither counter, the text output
  says `n/a` under the table instead of leaving the rows out silently.
- `xo refs A B C` answers several names from one check, in order (JSON
  `{"results": [...]}`, a name with no answer an entry with its error and
  exit status 1), so a sweep pays the program and std check once.
- `xo refs` at a repository root says which `testdata` directories it
  did not search (`"testdata_skipped"`, a `note: not checked` line), and
  `--testdata` searches them, so the program goldens' calls are found; a
  module there whose requirement is not in the module cache is left out
  and named instead of stopping the check. Refs of a std name checks
  only the std and runtime files that spell the name: a rare name's
  query takes 0.08 to 0.4 s instead of about 1.2 s, with the same
  references.
- `var (a, b) = f()`, `var Point{x, y} = p`: `var` takes the irrefutable
  patterns `let` takes, and every name it binds is mutable (decision 0384,
  the owner, 2026-10-26). It was a parse error and a "name not found" for
  every later use of each name; error `XO0179`, which briefly reported it
  with a fix to `let`, is retired. A `let` pattern's name that is assigned
  gets the fix that writes `var`.
- arm64: a compare, add or sub with an immediate of 12 bits shifted left by 12 (0x2000,
  0x3000, 0x10000) takes the immediate (`cmp x, #2, lsl #12`) instead of a constant in
  a register: unicode runecase 0.983 of the instructions, classify and quote 0.995.
- A Map type's cold put paths share one body (decision 0372's stage 0, arm64): the
  lists' put is one cold `xo.maph.putbody`, called by `xo.maph.putrest` (which keeps
  the shared mark) and by a forked hybrid map's replay, so the second copy of the
  body and its `xo.maph.listput` wrapper are gone. A Map type is 848 B smaller in an
  8 type program (2.6% of the text), and a CRUD server 3,976 B (0.28%); copymut runs
  in 0.993 of the wall time and putget in 0.961, with instructions at parity.
- Debug information changes no inlining: in a build that has the DWARF readers, the inliner decides
  for a reader, and for a function only a reader reaches, as a build without debug information would
  (no call site counted inside one, one instruction, never inlined), so both builds inline alike; a
  build without debug information is unchanged, byte for byte. TestDebugInfoSameCode now builds both
  variants with inlining on, so the same-code promise covers inlining.
- arm64: a function's result bounded by one of its parameters is known to its callers (decision
  0376): `i < n` for an n from `strings.space_start(b, lo, b.len())` needs no bounds check.
  compiler/xo itself has 4% fewer bytes index checks and 2.5% fewer list index checks.
- A `std/NAME` module's test file is checked and its calls are built, the prelude's
  included: `xo test --std-module=prelude` reported XO1201 "support is planned" for
  every list literal and every call on a list in it, and XO1201 "the std function
  `NAME.f`" for a call of the module's own function, though the same code compiled in
  a program; only a `std/native/NAME` module's tests worked (decision 0262).

## v0.32.0 (2026-10-25)

- `xo build --inline-str` (experimental, decision 0370, arm64 and amd64, default off): a Str
  of up to 11 bytes keeps its text in its two words. A list of a million short keys takes
  0.38 of the memory, a `Map[Str, Int]` 0.69, its sort 0.62 (wall 0.77, 0.84 and 0.65);
  Str heavy benches run 1 to 11% more instructions and a release server is 8.4% larger.
- Release binaries keep the function symbols a traceback reads and drop the rest
  (decision 0371's second addendum): a release hello world is 213,337 bytes instead
  of 216,777 and a CRUD server 1.4% smaller, with the same tracebacks. A build with
  no function symbols left (`-s`) now prints
  `traceback: (no function symbols: built with -s, or stripped)` instead of naming
  every frame after the image header.
- Lists of `Int8` to `UInt32`, `Rune` and `Float32` take 1, 2 or 4 bytes an element on the
  native and LLVM backends (decision 0369; `--pack-lists=false` turns it off): 10 million
  `UInt32` and 10 million `UInt8` in lists take 0.27 of the memory and run in 0.53 of the
  time.

## v0.31.0 (2026-10-25)

- Faster Unicode classification and text splitting on darwin/arm64 and linux/arm64:
  the native inliner counts 23 more runtime operations as leaf instructions, and a
  call in tail position stays a branch instead of pushing its caller over the inline
  limit (decision 0184 addendum): `unicode.is_*` class tests 0.80 of the wall time,
  `map_runes` 0.97, `split` 0.98; xo itself 0.46% larger.
- linux/arm64 binaries are smaller too: the code and data of functions nothing calls
  go, as on darwin/arm64 (decision 0371's ELF addendum): a release hello world is
  283,672 bytes instead of 379,320 (-25%), a CRUD server 3.8% smaller.
- darwin/arm64 binaries also drop the fault-location strings and string literal
  objects that only removed functions used (decision 0371's addendum): a release
  hello world is 299,289 bytes instead of 332,314 (-9.9%), a CRUD server 1.6% smaller.

## v0.30.0 (2026-10-25)

- Programs with several Map types are smaller on the native and LLVM backends: a
  Map's key-side code is generated once per key type, its values in a list or value
  log of their own (decision 0372). Eight `Map[Str, V]` types take 388,280 bytes of
  __text instead of 444,252; a CRUD server 1.2% less. Map speed and memory are
  unchanged within 3% (quiet `--ab`); `XO_PASSES=-map_core` turns off the lists'
  half.
- A Map used with literal keys (`m["id"] = ...`) no longer gets copies of its put
  and lookup code per key on the native and LLVM backends (decision 0368's addendum:
  a literal clones a callee only when the callee compares it and does not hash or
  store it): a release CRUD server's __text goes from 1,519,088 to 1,467,848 bytes
  (-3.4%), with the closure and compare specializations as fast as before.
- darwin/arm64 binaries no longer carry the code of functions nothing calls that the
  earlier dead function removal had to keep (unused C ABI exports, the helpers only
  they reach): each becomes one `brk #0x484f` after code generation (decision 0371,
  `XO_PASSES=-hollow` turns it off). A release hello world's __text goes from
  235,612 to 164,896 bytes (-30%), a CRUD server's by 3%.
- A keyword where a pattern binds a name (`Some(pub) =>`) is its parse error alone:
  the bindings only the unparsed part read are no longer "never used" (they came
  first and named the wrong lines), a keyword read as a name says so (XO0160, not
  "declarations are only allowed at top level"), and a block ending in a statement
  that did not parse adds no type mismatch.

## v0.29.0 (2026-10-24)

- A spawned task that loops over a Mutex (every call in its loop is a `Mutex.with`,
  `with_read` or an Atomic method) starts its spawn site small, so a one-shot burst
  of lock-bound tasks runs on the spawner instead of waking a worker per spawn
  (decision 0363): conc `rwmutex` 0.25 and `mutex` 0.65 of the wall time, a
  read-mostly lock 0.57; worker pools, CRUD and the other conc rows within noise.
- JSON text nested deeper than 10,000 levels is an error on the native backends too
  (`invalid character '[' exceeded max depth`, as Go's and the Go backend's).
- LLVM builds write their IR and split modules in a directory of their own and
  remove it after the link (they shared one per split setting, like the native
  path did, and left every `prog*.ll` until the prune); `XO_KEEP_ASM=1` keeps them.
- The build directories (`<user cache>/xo/build`) thin themselves: every file but the
  programs in a `bin/` goes two hours after its last use, and the cap is 6 GiB
  (was 20): 837 directories held 12 GB, mostly part objects, with nothing removed.
- Concurrent `xo build` of one program no longer share the files they link: each
  build writes its assembly and part objects in its own directory under the
  build directory (removed after the link; `XO_KEEP_ASM=1` keeps them in
  place). Before, one build could truncate a part object another was linking
  ("not a 64 bit Mach-O file").
- Decoding a `Time` from JSON on the native backends parses the text in place
  instead of copying each time string first: a list of times decodes in 0.90 of
  the wall time.
- std/json on the native backends decodes and encodes the sized integers
  (Int8, Int16, Int32, UInt8, UInt16, UInt32, UInt64) and Float32; a struct with
  one of them used to fail to build there ("converting `Int` to `Int16`"), with
  the Go backend's range errors and a UInt64 up to 18446744073709551615.
- `Time.parse_rfc3339` and a `Time` decoded from JSON refuse a time outside
  the range of `Time` (1677-09-21 to 2262-04-11) with `None` or the decode
  error "expected RFC 3339 time string", where they returned a wrapped time
  (2300-01-01 came back in the 1700s); native and Go backends agree (decision
  0364).
- The back-end cache's prune removes the empty directories a build target
  leaves (one per build kind on its first build, and most targets are built
  once or twice) after an hour unused instead of a week: one of the 256 shards
  held 1,467 of them on 2026-10-24 (`Policy.empty_idle`, sliced runs).
- `XO_COLD_PACK` is on by default (owner, 2026-10-24; `XO_COLD_PACK=off` writes
  loose files as before). A build's new cache entries of a kind go to the
  shared pack as one segment, fn included (fn_cache_load dropped the shared
  pack fields of its Pack, so fn had been written loose and copied into every
  target's pack), and a build target's pack no longer copies the entries the
  shared pack served. A compiler self-build's cache after three builds: 3,164 MB
  and about 48,000 files before, about 1,800 MB and 126 files now; a cold
  http_server build 2.3 s against 6.7 s on the Mac. (Decision 0351 addendum.)
- The back-end cache's cap counts disk, not bytes: each file takes whole
  4 KiB blocks (prune.Policy.block), so the 16 GiB cap means 16 GiB
  allocated. The cache held about 20 GB on disk under a 16 GiB cap
  because its many small entries (a few hundred bytes each) take a block
  each; the first prune of a full cache after this removes the
  difference (about 2 to 3 GB on the 2026-10-24 cache), least recently
  used first. `XO_BACKEND_CACHE_MAX` is counted the same way.
- A build no longer tries to open cache entries in a shard the cache does
  not have: it lists the kind's shard directories by name only (new
  std/internal dir_names: no stat of any entry, which fs.read_dir does, and
  which made the first form of this, 284b87da9, time out against a 19 GB
  cache). A cold build in an empty cache opens next to nothing; a cache
  that has every shard (the user cache: 23 GB, 256 shards of about 2,000
  entries) opens as before, at no cost: listing each shard to open only its
  keys was measured and dropped (7 ms a shard, 1.8 s a build).
- `xo build` and `xo run` of an unchanged program reuse its binary
  through the run cache `xo test` uses, printing what the build printed
  (a warm build of a small HTTP server 0.54 s to 0.039 s, hello 0.28 s
  to 0.040 s); on by default since 2026-10-23 (the owner's decision),
  `XO_WHOLE_BUILD=off` turns it off (decision 0360). `xo
  test` of a program with a warning is now cached too, the warning
  printed on each hit (it was never stored before). The entries list
  what the build actually read, looked for (an `xo.work` above the
  module, a vendor directory) and the environment variables it read;
  `XO_BACKEND_CACHE=verify` rebuilds on a hit and reports a difference
  as XO1512.

## v0.28.0 (2026-10-24)

- Every released xo is built by its platform's native backend (decision
  0362): linux/amd64 joins (it was the Go backend; a static binary with
  no C library, which rebuilds itself to the same bytes), and seeds are
  cross built natively. Development builds of xo on x86-64 hosts are
  native too: about 4 times faster to build than LLVM -O0, and the xo
  they make builds 2.5 times faster.
- Windows: the checkout's `xo.exe` (scripts/xobuild) is built natively
  (`--backend=amd64`, as the release's), not with the Go backend, whose
  build of xo spent 540 to 600 s in each program's link (CI's runner);
  builds there are 9.5 to 18 s again (run 40057967924). The CI script
  suite takes `--seed-archive NAME SHA256` to seed xobuild from a
  release archive.
- xo warns when it is older than the std it runs with (`std/VERSION`):
  `xo: warning: this xo (0.24.0) is older than std at DIR (0.27.0);
  rebuild it`, so a stale `bin/xo` on PATH is noticed.

## v0.27.0 (2026-10-23)

- 0.27.0 (2026-10-23): breaking, a third-party `use go` needs a `require
  go` pin (XO1319, decision 0356) and std's errors print plain messages
  (0358); `xo check` about 2.5x faster warm and `--support` 2.3 to 2.6x;
  warm builds with the module check cache, the shared pack and lazy body
  parsing on by default; `--release` as a preset of per-setting flags
  (0354), `--debug-info=split` (0355), build information in every binary
  (`xo version -m`); native `--seed` and `--explore` (0350); one-word
  channel sends (0353); an x86_64 miscompile of stack-passed parameters
  and the 0.26.0 field reports' fixes (Intel Mac, Windows). Known gaps:
  spawning many short tasks, sorting Strs (1.18x Go), a contended
  RWMutex. The entries below, down to 0.26.0's, are in it.
- `xo doc NAME` and `xo def NAME` run outside a module (a scratch or home
  directory too large to check, or one with no `.xo` file) answer a std or
  prelude name from std, with a note, instead of failing; `--dir` keeps
  the refusal. A name from another language (`String`, `str`, `int`,
  `dict`, `Vec`, `nil`, ...) gets a note naming Xo's type (`Str`, `Int`,
  `Map`, `List`, `Option`).
- `xo check --support` is about 2.5 times faster on a warm run
  (compiler/xo 3.7 s to 1.6 s): it keeps the module check cache and
  builds through the front end cache (decision 0351 addendum).
- darwin programs linked through cc (`use c`, `--ld=cc`) are
  reproducible: two builds of the same sources are byte-identical (ld64
  wrote each object's modification time into the debug map, which the
  UUID and code signature hash; the link now runs with ZERO_AR_DATE=1).
- `xo check` is about 2.5 times faster on a warm run (compiler/xo 1.8 s
  to 0.67 s, a small server 0.59 s to 0.26 s) and peaks a third lower in
  memory: it skips a module unchanged since its last check, replaying
  its diagnostics and warnings, and checks the native runtime's bodies
  only as a build does (decision 0351 addendum). The output is
  unchanged; `XO_CHK_CACHE=off` checks everything.
- `xo build` and `xo run` parse a std or runtime function body only
  when the checker needs it (decision 0351 stage 2, on by default;
  `XO_LAZY_PARSE=off` parses every body): the output is identical, and a
  small program's warm build peaks about 40% lower in memory.
- Native binaries carry their build information, as Go backend ones
  always did, now with every effective setting of `--release`'s preset
  (decision 0354): `xo version -m BINARY` prints it (the xo, backend,
  target, ID, settings, stamps and sources' hashes), a native crash
  report adds a `build:` line, and `xo replay` rebuilds with the
  recorded settings.
- xo.lock records each pinned Go module's go.sum hashes (`go <module>
  <version> h1:...` and its `/go.mod` line; decision 0356): a changed
  module is `XO1304`, a missing line `XO1305` (run `xo mod tidy`).
- **Breaking** (decision 0356): a `use go` of a package outside Go's
  standard library needs its Go module pinned with `require go <module>
  <version>` in xo.mod; without it the use is `XO1319`. Builds used to
  follow the module's latest version, recorded only in the gitignored
  `.xo/`, so they were not reproducible. `xo fix` adds the line with
  the version the binding resolved, and `xo mod tidy` adds missing
  pins. Go's standard library packages need nothing.
- `"${r?:?}"` (the try operator, then the Debug form) parses; it was
  read as Kotlin's elvis `?:` (XO0177 and XO0160), and only
  `"${(r?):?}"` worked.
- `xo query type --dir=DIR FILE:LINE:COL` (and `xo mcp`'s query tool
  with `dir`) finds a relative FILE under DIR; it looked only under the
  working directory.
- `xo serve` with a socket path over the kernel's limit (103 bytes on
  macOS, 107 on Linux) says so and names `--socket` and
  `XO_SERVE_SOCKET`, instead of a bare "bind: invalid argument".
- Spec 6.1 describes the `[module@version]` tag on a dependency's log
  records (decision 0173); it still said "[later]".
- `XO_TRACEBACK=locals` shows a list's first elements for any element
  type (`names = ["a-2", "b"]`; a `List[Str]` or a list of structs
  showed only its length), shows `os = Os` instead of `<unavailable>`,
  and leaves out a local that is not set yet at the fault (`let r =
  f()` faulting in `f`).
- `--debug-info=split` (decision 0355) keeps the DWARF beside the
  program instead of in it: PROG.dSYM on darwin, PROG.debug on linux
  (a GNU build id in both and a `.gnu_debuglink` in the program, as
  `objcopy --only-keep-debug` makes). Tracebacks, `xo dev symbolize`,
  lldb, gdb, llvm-symbolizer and addr2line find it there.
- `xo dev symbolize` no longer prints `NAME+0x0x...` for a pc no table
  names.
- `--release` is a preset (decision 0354): each of its settings has a
  flag of its own in any build (`xo build`, `run`, `test`) that wins
  over the preset whatever the order: `--debug-contracts`, `--dbg`,
  `--error-args`, `--debug-info`, `--profile-support`,
  `--trace-support` (`on|off`, `true|false`, a bare flag is on) and
  `--opt=O0..O3` (LLVM; a usage error on arm64 and amd64).
  `--error-args=off` no longer needs `--release`, and native frames
  print `(...)` for its parameters as the Go backend does.
  `--debug-info=split` is a usage error until decision 0355 lands.
- Every `DIR/...` walk skips `vendor/` directories, with or without
  `modules.txt`, as the go command does (owner, 2026-10-23); vendored
  code is checked only when its directory is named.
- `xo fmt ./...` and `xo parse ./...` skip directories named `testdata`
  and names starting with `.` or `_`, as `check`, `vet`, `test`, `build`
  and `fix` already did, so a deliberately broken directory stays out of
  every `./...` (decision 0210). `fmt ./...` rewrote files under
  `testdata/`.
- A parse error in a parameter list (`r: Int ! E`) no longer cascades:
  the function's parameters and result take any type, so its body and
  its callers report nothing more.
- `xo fix` removes a `?` after an expression that cannot fail (XO0401);
  the XO0601 fix left it.
- `--targets` no longer says "the wasm backend: the wasm backend".
- `scripts/release-verify.sh` accepts Windows ThreadSanitizer's
  "WARNING: DATA RACE"; decision 0273 notes that Windows `--race` works.
- `--race` with `--backend=llvm` links xo's own ThreadSanitizer runtime
  (lib/xo/race) instead of clang's, copied beside the binary on darwin as
  the native backends do: Apple clang 17's runtime stopped at SIGILL on
  an Intel Mac. A race build served from the build cache also copies the
  runtime beside its new output.
- `xo check` checks by the native backends' rules by default, as a build
  does (owner, 2026-10-23): `use c` passes, and `--backend=go` checks by
  the Go backend's. The native support check (XO1201) is `--support`
  (its old name `--no-gc` still works).
- XO1201 says "not available on the native backends (arm64, amd64,
  LLVM)" instead of naming `--no-gc`, which the build may not have been
  given.
- `xo vet` no longer offers to rewrite `x ?? _ => continue` (XO0906)
  into the same text.
- Cross builds link or fail: a darwin program links with Xo's Mach-O
  linker from any host (from Windows or Linux, darwin targets were
  reported built and only their assembly written), and a cross build
  that needs a C compiler (a `use c` source, `--ld=cc`) fails naming
  the target instead of exiting 0 with no binary (`--targets=all`
  skips it with a note). Darwin/amd64 builds that link through cc
  (`use c`, `--ld=cc`) link again (undefined `___tsan_*` symbols), and
  a generic struct's field default that mentions its type parameter
  (`items: List[T] = []`) builds on the native backends.
- `r ?? e => body` (decision 0321) builds when `r` is a plain variable,
  a parameter or a field: it failed on the native backends (XO1201
  converting `()` to `Int`) and the Go backend (`undefined:
  MISSING_VAR_ok`) while `xo check` passed it, and only `(r) ?? e =>`
  worked.
- Warm builds are faster by default (owner, 2026-10-23): the module check
  cache is on (`XO_CHK_CACHE=auto`; a warm build of xo itself 0.885 of
  the wall time with 0.914 of the peak memory), and the cache's shared
  pack (decision 0351; a new program's first build 0.831 of the wall
  time, a warm build in a new directory 0.857). `XO_CHK_CACHE=off` and
  `XO_SHARED_PACK=off` turn them off.
- `xo build --targets=all` skips a target the program cannot support, with
  a note naming it and why (a network program and wasip1/wasm, which has
  no sockets), and exits 0 when the rest built; a target named in
  `--targets` still fails. `--targets=wasip1/wasm` alone now builds with
  the wasm backend (it picked the host's backend and failed naming it).
- A hole interpolated into a string (`"${???}"`) has type `Str`, with the
  values in scope that fit it, instead of `hole of type unknown`.
- `xo test --explore` prints the exact command that reproduces a failure
  on its first seed too, as it did for later seeds (the Go backend said
  only `seed 1`, and `xo test --seed=1` without `--backend=go` passed).
- A test block's `opt?` failure names where the value was missing:
  `error: missing value: find(x) at main.xo:61:11`, as decision 0347
  says and as `expect` failures do, so two `?` of the same text in one
  test are told apart. Every backend.
- `xo test --seed=N` and `--explore=N` run natively on the deterministic
  scheduler (decision 0350, stage 2), as does a test that pins its seed
  (`test "x" seed N`): each test runs with its own seed, else `--seed`'s,
  else 1, and `--explore=N` runs a test under seeds 1 to N until one
  fails, printing how to reproduce (`xo test --seed=S --run=...`) and pin
  it. Before, `--explore` chose the Go backend and native tests ignored
  their seeds. The seeds that expose a race differ from the Go backend's.
- `XO_PROF=cpu` keeps the Xo caller of a sample taken in a C library
  system call (a file's open or read): the profile walk now follows
  the C library's frames above the system call stub back into the
  program, where before such samples showed `open` alone.
- `xo run --seed=N` runs natively on a deterministic scheduler (decision
  0350, stage 1): one thread runs every task, and at each scheduling
  point (channel operations, `select`, `Mutex.with`, `spawn`, `await`,
  `Atomic` operations, `task.is_canceled()`, every wait) a generator
  seeded with N picks the next ready task, so a seed reproduces an
  interleaving. `xo build --seed=N` builds such a program, which takes
  its seed from `XO_SEED` (default 1). Programs built without `--seed`
  are unchanged. Before, `xo run --seed` chose the Go backend.
- Warm builds no longer look up, on every build, the front end cache
  entries of bodies the program never builds (one key per checked body,
  4,146 of a one-line program's 5,373): the build target's pack lists
  the keys found nowhere and skips them. A warm build of a one-line
  program uses about 7% less CPU (decision 0351).
- `XO_CHK_CACHE=auto` skips the check of a module whose closures make a
  generic instance (a Map method first called in a `Mutex.with`
  closure): such a closure now has only its owning function checked
  again, as a body without a front end entry does; before, its whole
  module was checked on every build (bench/perf/http's never skipped).
- `XO_BACKEND_CACHE=verify` no longer reports front end cache entries
  that another program recorded as differing: it compared the modules a
  body was first to build code of and its closure and constant numbers,
  which depend on what the build did before the body and which a replay
  redoes. Builds through the cache were already identical.

## v0.26.0 (2026-10-22)

- 0.26.0 (2026-10-22): Windows binaries signed (Azure Artifact Signing)
  and native windows/amd64 I/O on completion ports (decision 0324); large
  Maps and Sets branch instead of copying (0291); fault tracebacks by
  default; darwin DWARF embedded (0346); native `--race` without clang;
  xo's memory budget (0349) and the LLVM split default; `xo run DIR` runs
  exactly DIR (0345), build and run skip `_test.xo` (0348), `opt?` in
  tests (0347), and the daylight saving gap fix (Earlier and Later were
  swapped). The entries below, down to 0.25.2's, are in it.
- LLVM builds of large programs split their IR: over 100 MB (xo itself),
  modules of about 50 MB with thin LTO, and the clang jobs sized to
  memory (three quarters of it, less xo's own heap, at 3.5 GB a job).
  The LLVM build of xo, which a single clang took past 20 GB, finishes at
  an 11.1 GB peak (bench/results/llvm-split-default-2026-10-22.md).
  Smaller programs stay one module with full LTO. XO_LLVM_SPLIT and
  XO_LLVM_JOBS still override.
- `XO_CHK_CACHE=auto`: a skipped module whose body calls `xml.encode_value`
  or `xml.decode` and is built from source (its front end cache entry
  gone) builds again; the call reached the build unrewritten and failed
  with XO1201 before the recheck could run (TestModuleCheckAuto
  xml_derive). check_lazy now rewrites the calls of the bodies it checks.
- `xo build -o /dev/null` works again: the hidden stage of an output
  whose directory cannot hold it (/dev) goes to the user cache, and the
  program's bytes are written to the output.
- Native runtime on Linux: an idle worker waiting out a run-next grace
  (50 us) in the poller uses epoll_pwait2 (a nanosecond timeout, Linux
  5.11) instead of epoll_wait, which rounded the wait up to 1 ms; older
  kernels fall back to epoll_wait. HTTP/2 download and CRUD within noise
  (`xo bench --ab`).
- xo stops itself past three quarters of physical memory, at least 16
  GiB (decision 0349's default, owner): a runaway build ends with
  `fatal error: memory budget exceeded` and its phase instead of swapping
  the machine. Builds of xo peak at 9.9 to 11.2 GB counted (18 GiB on a
  24 GB Mac). `XO_MAX_MEM` sets another budget, `off` none.
- The memory budget (decision 0349) counts what the heap uses (large
  blocks by the bytes handed out, not the room a growing block reserves),
  which tracks the resident set: a cold self build of xo peaks at 9.9 GB
  counted against 9.1 GiB RSS. `xo build --phase-times` prints the heap
  and its peak after each phase, and `debug.mem_peak()` is new. xo sets
  no default budget for now.
- The module check cache stays opt in (`XO_CHK_CACHE=auto`): it was
  made the default on 2026-10-22 and reverted the same night, when
  internal/arm64 TestModuleCheckAuto's xml_derive failed its warm build
  on main. scripts/gate.sh runs the TestModuleCheckAuto tests for any
  change to compiler/check or compiler/ssa.
- `xo run --holes` and `xo test --holes` build natively (owner,
  2026-10-22): an evaluated `???` faults with `evaluated a hole \`???\``
  as on the Go backend, so `--holes` no longer needs Go installed.
- `--hybrid` is deprecated (owner, 2026-10-22) and warns on every use:
  since the Go compiler's removal it has been a plain Go backend build.
  Use `--backend=go`, or the native backend (the default). It will be
  removed.
- Native programs print a fault's frames by default (owner,
  2026-10-22): an uncaught fault's one line report is followed by
  `traceback:` and `  FUNCTION (FILE:LINE)` per frame down to main, as a
  hardware fault's report already was. `XO_TRACEBACK=0` turns it off.
  Each fault pays about 0.55 us for its trace; the binary is unchanged.
- Messages: XO1201's note says to build with `--backend=go` (it said
  "build without --no-gc", also on default native builds that passed no
  `--no-gc`); "needs a native backend" names arm64, amd64, and llvm;
  `xo explain XO1504` says no build reports it today.
- scripts/release-verify.sh checks what 0.25.2 shipped broken: `xo build
  --targets=all` gives the six native binaries named NAME-OS-ARCH, `xo
  build --race` with no clang on PATH reports a planted race with its
  main.xo line, the time_civil golden (daylight saving gaps and overlaps)
  matches, a Str view past 2 GiB (internal/arm64 TestStrViewPast2GiB,
  with 5 GB free), and on darwin atos names main.xo from the embedded
  DWARF (run it on the Intel laptop too).
- A memory budget for native programs and for xo (decision 0349, owner):
  `XO_MAX_MEM=12G` (or `512M`, bytes; `off`) stops a program whose heap
  maps more, with status 70, `fatal error: memory budget exceeded: ...`
  and what it was doing (`debug.mem_label`). xo labels its phases, so a
  runaway build stops with the phase named; it sets no default budget yet
  (the first default, half of physical memory, was removed the same day).
  `debug.mem_budget`, `debug.mem_label`, `debug.mem_mapped` and
  `debug.mem_total` are new in std/debug.
- Native runtime: `List.join`, `Bytes.zeroed`-style buffers and
  `to_hex` producing more than 4 GiB fault ("strings: Join output over
  4 GiB", "Str or Bytes longer than 4 GiB") instead of returning a cut
  result.
- Debug information for functions with thousands of overflow checks
  and variables shares one location entry across a run of fault stubs:
  a generated 24,000 line function wrote over 4 GiB of assembly.
- Crash bundles go to `<user cache>/xo/crash` (macOS
  `~/Library/Caches/xo/crash`) instead of the system temporary
  directory, where they were easy to lose (owner, 2026-10-22). The
  newest 100 are kept, the path is printed on standard error as before,
  `XO_CRASH_DIR` still overrides, and `xo clean -cache` leaves them.
- Native runtime: a fault caught by `task.isolate` (an HTTP handler's
  500 included) under `XO_TRACEBACK` no longer leaks its trace: the
  block was released at the wrong address, about 1 KB a fault (200,000
  faults: 203 MB against 2.8 MB).
- `xo build --targets=all` (and any target list mixing architectures)
  builds each target with its own native backend: 0.25.2 failed with
  "the arm64 backend builds for darwin/arm64 and linux/arm64, not
  linux/amd64". With no `--backend`, `all` is the six targets a native
  backend builds; windows/arm64 needs `--backend=go`, whose `all` still
  builds all seven (owner, 2026-10-22). Native builds for several targets also gave
  every binary the same name, so one overwrote another; they are now
  `NAME-OS-ARCH`, as the Go backend's.
- `xo build --targets=windows/amd64 -o app` writes `app.exe` (0.25.2
  wrote `app`, which Windows does not run).
- Native runtime: a `Str` or `Bytes` slice 2 GiB or more into its
  string read the wrong memory (a crash, or zeroed text), and appending
  to such a slice could overwrite the start of the string. A huge
  windows/amd64 build failed in the assembler because xo's own 3.2 GB
  assembly text came out with 1 GB of NUL bytes.
- Fixes from a 0.25.2 field report:
  - The Go backend refuses a program that listens or dials for
    wasip1/wasm, as the wasm backend does (WASI preview1 has no sockets);
    such a server printed "listening", took no port (Go's wasip1 net is
    an in-memory fake), and spun at full CPU. std/rt's listen and dial
    fail there too.
  - A std module used without its `use` (`json.encode` without
    `use std/json`) is XO0601 with the note and fix that add the `use`,
    ahead of members of imported modules that share the name
    (`http.json`).
  - A failed contract prints the values its condition reads inside calls
    and methods too: `ensures(ok(result))` and
    `ensures(result.len() == xs.len())` printed nothing.
  - `xo test --explore`'s failing seed names the exact command:
    `xo test --backend=go --seed=N --run='NAME'` (`--seed` alone runs
    natively, where only Rand is seeded).
  - `xo build .` no longer counts its own files' warnings as outside the
    directories built.
  - `xo edit add-field` makes the new field `pub` when every field of the
    struct is.
  - `xo query holes DIR` takes the directory (`xo query holes .`).
  - `xo run` sends a stop request it gets on to the program as SIGTERM
    when standard input is not a terminal (process managers, IDEs,
    Docker, scripts).
- `xo build` and `xo run` (and `--watch`) no longer read `_test.xo`
  files (decision 0348, owner): a type error in a test file no longer
  fails a build, a helper declared only in a test file is not visible to
  the program, a `use` only tests have is not fetched or bound, and
  `xo run --watch` does not rebuild after a test file changes. `xo test`
  and `xo check` report test files' errors as before.
- New warning `XO1511`: `SITE.read("index.html")`, `read_text` or
  `contains` on an `embed.Dir` constant (or a literal `.sub` of one) with
  a literal path the constant does not hold. It caught a server that
  served a blank page because the key was `static/index.html`; when one
  key ends with the path it is offered as a fix, with a note that
  `SITE.sub("static")` drops the prefix. Paths computed at run time are
  not checked.
- macOS 26's `atos` crashed on every native darwin executable's DWARF,
  so `--race` reports there named no Xo function, file or line: the
  line table's file names are now encoded the way clang encodes them
  (DW_FORM_line_strp). macOS 27's `atos` was not affected.
- `--race` with no `--backend` uses the native backend (arm64 or amd64)
  wherever a prebuilt ThreadSanitizer runtime ships (darwin/arm64,
  darwin/amd64, linux/arm64, linux/amd64, windows/amd64), so it needs
  no clang (owner, 2026-10-22, decision 0273 addendum). In 0.25.2 `xo build --race .`
  picked the LLVM backend and failed without clang, although `--race
  --backend=arm64` worked. Other targets still use LLVM, and a missing
  clang there says no native race runtime ships for the target.
- Native runtime: idle workers no longer loop on a run-next slot they
  may not take yet (its 50 us grace); they wait the grace out in the
  poller or on their futex. An HTTP/2 download server on linux/arm64
  uses 0.664x the CPU (`xo bench --ab`), at Go's rate with 1.21x Go's
  CPU (bench/results/h2-idle-loop-2026-10-22.md).
- `opt.or(x)`, `.unwrap_or(x)`, `.get_or_else(x)`, `.value_or(x)` and
  `.or_else(f)` on an Option stay `XO0601`, now with the note that Xo
  writes `opt ?? x` and a fix that rewrites the call
  (`os.env.get("PORT") ?? "8090"`); `.or_else` with a fn literal gets
  the note only.
- A guide for Go programmers, knowledgebase/guides/option-result-for-go.md:
  Go's `(T, error)` and `(T, bool)` habits against `??`, `?`, `.or_err`,
  `.map_err`, `.ok()`, `.err()`, `r ?? e =>` and `if let`, and the first
  errors (`XO0204`, `XO0205`, `XO0406`, `XO0601`), whose `xo explain`
  text links it.
- Each release archive's README.md starts with getting started for that
  archive: `bin` on the PATH, `xo version`, a three line hello world
  with `xo run .`, then `xo doc NAME`, `xo explain CODE` and the
  website's docs (scripts/release-readme.md).
- `opt?` on an Option directly in a test block fails the test with
  `error: missing value: opt` instead of `XO0204` (decision 0347, owner):
  `let u = store.find(7)?` reads as in an Option function and still
  names the expression that came back empty. Property tests shrink such
  a failure like any other. Helper functions and fn literals keep the
  usual rules; in a `_test.xo` helper, `XO0204` and `XO0205` now note
  that the form is allowed directly in test blocks.
- darwin executables carry their DWARF (decision 0346, owner): Xo's
  Mach-O linker writes it uncompressed into a `__DWARF` segment of the
  executable instead of a `NAME.dSYM` beside it, so a copied, cached,
  renamed or packaged binary keeps its file:line names in crash reports,
  fault tracebacks, the profiler, `--race` reports, atos and lldb.
  `--dsym` writes the bundle too; `-s` leaves both out. Release binaries
  (`xo` itself included) ship with their DWARF: the darwin archive grows
  by about 11 MB (xo's tar.gz 23.2 MB to 34.4 MB). Links through cc (the
  LLVM backend, `--ld=cc`, `use c`) do the same: dsymutil's DWARF is
  moved into the executable after the link and the bundle kept only for
  `--dsym`.
- DWARF fixes on darwin: atos names the first function of each code
  part (xo_f_main was nameless: a marker symbol shared its address), a
  build from outside the module (`xo build DIR`) records the module's
  directory as the compilation directory so lldb opens the right file,
  and `dwarfdump --verify` passes on programs with `List[()]` or fields
  of type `()`.
- `xo clean -cache [-n]` (owner, 2026-10-22), like `go clean -cache`:
  removes every cache under `<user cache>/xo` (build directories, the
  native back end's cache, GOCACHE, test binaries, watch builds, xo dev
  outputs, and the test infrastructure's caches, from one table in
  compiler/prune that a repository test keeps complete) and prints the
  bytes freed per cache; `-n` measures without removing. The module
  cache and the prebuilt seeds stay, each cache's stamp and lock files
  stay, an entry a running build holds the lock of is left, and nothing
  outside `<user cache>/xo` is touched. `xo clean` alone is a usage error.
- A directory argument means that directory alone (decision 0345,
  owner): `xo run` runs exactly the directory it is given, never a
  program found below it (in a parent of two programs `xo run .` ran the
  first it found), and says which subdirectories hold a program; `build`,
  `check`, `test`, `vet`, `doc`, `fmt`, `fix`, `parse`, and `audit` cover
  subdirectories only with `DIR/...`, which stops past 6,000 .xo files or
  60,000 entries (`xo build /...` refuses). A plain directory with no .xo
  file is an error naming `DIR/...`; `xo run FILE.xo` gives the fix `xo
  run DIR`. Write `xo check ./...` where `xo check .` covered the tree.
- Build outputs (the owner's 0.25.2 reports): `-o DIR` naming an existing
  directory writes `DIR/NAME` and `DIR/NAME.dSYM`, as `go build -o`
  does; every final output is built in a hidden `.NAME.tmp-TAG-RAND`
  directory beside it and renamed into place, so no visible file
  appears while a build runs and two builds of one output both succeed;
  a failed build, or one stopped by SIGINT or SIGTERM (exit 130),
  removes it and says why in words (it printed `IsDir(path: ...)` and
  left `OUT.tmp`); `xo run --watch` and
  `xo test --watch` build and keep `last.json` in
  `<user cache>/xo/watch/HASH`, not `.xo/watch` in the project, with the
  debug information named after the binary; `xo init` adds `/.xo/` (the
  `use go` and `use c` binding caches) to `.gitignore`.
- A native program on Linux or macOS reports a hardware fault (SIGSEGV,
  SIGBUS, SIGILL, SIGFPE, SIGTRAP: a miscompile, a runtime bug, or C code
  behind `use c`) before the signal's default action ends it, with the
  same exit status and core file: the signal and address, the pc, the
  registers, and the frames named from the program's DWARF (decision
  0343; `XO_CRASH_REPORT=0` turns it off). windows/amd64 programs report
  an unhandled exception the same way (`fatal error:
  EXCEPTION_ACCESS_VIOLATION: access violation (code 0xc0000005, write)
  at address 0x10`), and keep the NTSTATUS as exit code.

## v0.25.2 (2026-10-22)

- 0.25.2 (2026-10-22), the first binary release: archives for
  darwin/arm64, darwin/amd64 (signed and notarized), linux/arm64,
  linux/amd64 and windows/amd64, each `xo` stamped with the commit it was
  built from (`xo version -v`). 0.25.1 is a tag with no binaries: its
  windows/amd64 xo.exe faulted on every build, because the COFF writer
  wrote a section of 65,535 relocations or more with a wrapped 16 bit count;
  it now writes the extended count (IMAGE_SCN_LNK_NRELOC_OVFL), as LLVM's
  does (3cd6e6d3e). Also since 0.25.0: RSA's secret exponent loop
  (bigmod.exp_into) allocates nothing, so the constant-time checks see no
  select in it at clang -O2; no secret-dependent select was found and
  RSA's output is unchanged (74eb6a305). `json.decode` and `parse_value`
  reject a byte after the value, as RFC 8259 and Go do (f910b349c). Map
  helpers of `Map[K, Bytes]` are named by their types, not by which a build
  made first, which had let a cached caller call one with the other's
  result type (3b8975312). The arm64 inliner no longer inlines a function
  into itself after a callback brings its own call in (a compiler fault on
  generics, 1201c3153).

## v0.25.1 (2026-10-22)

- Diagnostics: an unknown method on a Set suggests `add` and `remove`
  (`insert`, `push`, `put`, `discard`, `delete`); `sub`, `add`,
  `elapsed` and the like on a Time or Duration suggest the operators or,
  for `clock.now().sub(t)` and `t.elapsed()`, `clock.since(t)`; other
  languages' method names now open with "did you mean". XO0410 on
  `m[k]?` and `m[k] ?? d` suggests `m.get(k)` (one error, with a fix),
  and on `m[k] += v` for a number or Str element `m.update(k, 0, fn(var
  e) { e += v })` (no new codes).

## v0.25.0 (2026-10-22)

- Any integer type indexes a List or Bytes: reads, assignments, `get`,
  and slice bounds, and a Str's slice bounds (decision 0331, 5aff68252).
- `x ?? return v`, `?? break`, and `?? continue` on an Option, and the
  Result form `r ?? e => body` for an early error exit, which replaces
  the four line `match` (decision 0321; cec4bfb6f, 937331d29).
- A top-level `const` may call effect-free functions; it is computed
  once, on first use (`const ISO: Layout = time.layout(...)`; XO0415 for
  an effect, XO0416 for a handle in the value; decision 0332, 33288eb37).
- Slices of a Str or Bytes are views of the original, with no copy, and
  `Str.clone` and `Bytes.clone` make an explicit copy (decision 0330;
  d644daae2, 44099405f). `mime.parse_media_type` takes 25.6% fewer
  instructions, `multipart.parse` 16.1%
  (bench/results/views-step3-measured-2026-10-22.md). `url.parse_query`
  and `mime.parse_media_type` copy their tokens when the input is over 4
  KiB, so a kept token does not keep a large input alive: 318 MB to 6 MB
  resident in a probe (bench/results/views-parsers-clone-2026-10-22.md;
  4438a0bf0).
- `time` layouts are named fields (`"{year}-{month}-{day}"`), checked at
  compile time when constant, and `time.layout(text)` gives a `Layout`
  parsed once: native format 2.6 times and parse 2.1 times fewer
  instructions than with a layout string
  (bench/results/time-layout-measured-2026-10-22.md).
- A Mutex release that wakes a writer, on a Mutex `with_read` has taken,
  yields to it (decision 0118 addendum, owner: the default;
  `XO_MUTEX_YIELD=0` turns it off; f367eb970, 0ae49494d): the CRUD
  server on linux/arm64 from 88.6k to 190.8k requests per second on 3
  cores and 70.5k to 136.0k on 6; bench/perf/conc rwmutex costs 19 to 28%
  more CPU.
- `std/debug`: a server's CPU profile, heap profile, and scheduler state
  over HTTP behind an auth function, and `xo prof URL` fetches and
  summarizes one (decision 0325; 0c17dba55, a38859220).
- XO0540, a checker warning: a `Mutex.with` closure that writes its
  `var` value and then has a path that returns `Err`, which undoes the
  write (d4d420f20).
- `--race` on amd64 (darwin and linux) and reports with the call stack
  on every native target (decision 0273 addenda; 64a4f5fb3);
  windows/amd64 builds with it but is not supported until a Windows run
  with threads passes.
- LLVM builds mark only the loops with Float arithmetic for full
  unrolling instead of raising the unroll threshold for the whole module
  (decision 0338, superseding 0333; 8c54d5b9a): nbody keeps its gain
  (2,308 M to 1,160 M instructions) without 12.8% more CPU for xo's own
  LLVM build.
- `xo vet --cost` (decision 0327): XO0907 to XO0911 report costs the
  source does not show (a map copied before a loop, an element counted
  up and down each iteration, a list copied by each iteration's update,
  a large value copied into a closure or Option in a loop, a stored view
  of a parameter's text that keeps the whole input alive; 9b526de4f).
- A function value borrows its arguments (decision 0337): a callback
  that only reads an element (`xs.any(fn(u) { u.name == n })`,
  `filter`, `fold`, a `fn` parameter) no longer counts its heap fields
  up and down per call, except an argument of the function's result
  type (an accumulator) or a `var` closure's value, still handed over
  and updated in place. Callback walks over structs of two strings:
  -34% instructions native, -27% LLVM, -43% and -50% on a list shared by
  two tasks (bench/results/callbacks-0337-2026-10-22.md). `xo vet
  --cost` XO0908 now notes only the callbacks that still take their
  element.
- The back-end cache's objects and parts name no directory, so a build
  in another worktree at the same commit reuses them (xo: 0/117 objects
  before): the arm64 emitter's DWARF names the compile directory and
  std/'s root through .debug_str slots filled as each object leaves the
  compiler. A string literal binding's location list no longer depends
  on the part's other functions (linux/arm64 builds through the cache
  differed from cache-off ones in their DWARF).
- The Go backend compiles a std method call on a value holding a Map
  again (`Request.client_ip`, `Embed.Dir.paths`): since decision 0335 the
  own-marked receiver was not addressable for std/rt's pointer methods.
- `XO_CHK_CACHE=auto` warm builds are the cache-off build's binary
  again: a skipped main module's check entry records whether main is
  named only by its declaration (check cache v6), so main's own Os is
  folded to the runtime's capabilities as on a cold build.
- The back-end cache stores module check entries (chk) only when a
  build reads them (`XO_CHK_CACHE=1|auto` or verify); `--phase-times`
  says `cache chk off` otherwise. Every store appends a line with its
  kind, bytes and code generation key to the cache's `store-log`, so
  the prune's churn can be attributed to new keys or repeats.
- `go run ./scripts/xobuild` builds an older commit (a bisect step) with
  the newest prebuilt seed cut from an ancestor of HEAD, skips a bin/xo
  built from a newer commit, and rejects a built xo that cannot run:
  a commit before seed 0.24.0 got an xo that stopped at `dyld: Symbol
  not found: _xo_x_preempt`.
- `xo dev unwind` and `xo dev debug` name a frame without DWARF in any
  instruction section, not only `__text`: an LLVM build's functions in
  `__xo_text` (decision 0318 stage 4) showed as `?`, and `frame N`
  selected the wrong frame.
- `XO_TRACEBACK=locals` prints an inlined call's variables under its
  `[inlined]` frame instead of the caller's (LLVM printed every frame's
  under main), each line once, a Str missing its length as
  `<unavailable>`, and on arm64 a literal's binding (`let label =
  "order-7"`) with its value instead of `<unavailable>`.
- The back-end cache packs a large module's parts (xo's 650 MB) on its
  build target's second build, not its first: each gate's one-shot
  self-build in a new worktree wrote one no build read (9.3 GB of the
  16 GiB cap, about 27 GB an hour of the prune's churn). A pack none
  of whose entries a build used (after a rebase) is rewritten instead
  of appended to.
- The back-end cache names a build target without its flags' values:
  `--stamp NAME=VALUE` (scripts/xobuild stamps the commit and the
  source key) made every self-build a new target that wrote a 678 MB
  parts pack no later build read. A second stamped self-build now
  reuses 115 of 116 parts (9.5 s against 11.0 s) and leaves half the
  packs (666 against 1,295 MB).
- `xo vet --cost` XO0908 also notes a loop handing struct elements to a
  function value and the prelude's callback walks (`xs.any(fn ...)`,
  `map`, `filter`, `find`, `all`, `fold`) over elements holding heap
  memory, which count each element up and down (3.3 times a `for`
  loop's instructions in a measured walk; decision 0327 addendum).
- The Go backend's Map overwrites an existing key in place while no copy
  shares the map (decision 0335): the generated code marks a map where it
  copies one, as it marks lists. bench/perf putget -39%, update -40%;
  maps that are copied cost what they did.
- `xo vet`'s `XO0906` also notes the four line Result `match`
  (`Ok(v) => v` and `Err(e) => return w`, `break`, or `continue`), with
  the fix `r ?? e => return w` (`Err(_)` gives `_ =>`; decision 0321).
- A code generator failure names the Xo source: the native emitters'
  internal errors and amd64 template failures, the LLVM emitter's
  unsupported constructs, a clang error on the generated IR (mapped from
  the IR line to its function), and the Go generator's errors with no node
  of their own now start `file:line:col: in \`function\`:` (the line of
  the value being lowered, or the function's first; an inlined callee is
  named in its own file). The SSA builder's were already XO1201
  diagnostics at the expression.
- Linux builds with `--backend=llvm` link and run again: since asynchronous
  preemption for LLVM (decision 0318 stage 4) every one failed to link
  with ld.bfd's LLVM plugin and lld ("__start_xo_text can not be
  undefined in a subtraction expression"), and with that fixed crashed at
  start. Checked in Docker on linux/arm64 and linux/amd64 with both
  linkers.
- A by value receiver that is a variable or a field path is read after the
  call's arguments, as a `var` receiver always was (decision 0326):
  `t.size(t.add(v))` sees the item `add` pushed. `xo vet`'s XO0537, which
  reported the old order, is retired.
- Allocation and free on one thread: the frees count (for XO_LEAKCHECK,
  XO_HEAPSTATS, XO_RTSTATS) only while counting is on, the free lists'
  lengths are left to the magazines of a program with threads (recounted
  once when threads start), and a string's capacity is computed instead
  of reread from the heap: each was a load and store chain through the
  heap record on every allocation or free. A loop allocating a 4-byte
  Bytes runs in 20% fewer cycles natively; bench/perf on LLVM 35 of 114
  workloads faster (HMAC 0.84), none slower; arm64 21 faster, two about
  1% slower.
- WebAssembly: `Stdio.write` wrote nothing (its buffer was never flushed in a
  WASI module); it now writes through, in order with print and println.
- A program's own Stdio, Clock, and Rand, and an `Os` built with a
  literal, work on the native backends (decision 0307, complete); the
  native capability values shrank (an Fs from about 66 words to 5);
  `os.tasks` compiles on wasm.

## v0.24.0 (2026-10-21)

- Raw multi-line strings (decision 0320): `r"""..."""` has no escapes
  and no interpolation and removes common indentation as `"""` does;
  `r#"""..."""#` may contain `"""`.
- HTTP server: a connection marks itself idle and checks whether the
  server stops with atomics instead of the server's lock, twice a
  request (40% fewer contended lock slow paths at 32 connections);
  XO_RTSTATS counts futex calls and slow lock paths by lock.
- main's body runs on a fiber (decision 0286 step 1): a parked main
  moves to an idle worker while main's thread computes, so a program
  that sends work to a computing task no longer has its timers and wakes
  wait for that task (a 20 ms ticker 164 ms late before, 0 now). A ping
  pong between main and one task costs about 65 ns more a hop (two more
  stack switches); spawn and fan out are unchanged. XO_MAIN_FIBER=0 keeps
  main on its thread until 0.24.0 is cut.

## v0.23.0 (2026-10-20)

- std/http: header fields with repeated names, sent and received each:
  `header_values` and `add_header` on requests and responses, and
  `Response.with_cookie` and `cookies()`. A client response with several
  `Set-Cookie` fields no longer arrives as one joined value.
- std/http: cookies, ported from net/http: `http.Cookie` and its
  `display()` (a Set-Cookie value), `parse_cookie`, `parse_set_cookie`,
  and `Request.cookie(name)`, `cookies()`, and `with_cookie`.
- std/tls: a TLS client on a connection the program dialed
  (`tls.client(conn, host)`), for protocols that upgrade a plaintext
  connection (Postgres's sslmode, SMTP STARTTLS, Redis). It verifies the
  certificate and host name by default; `Verify.ChainOnly` skips the
  name and `Verify.None` only encrypts (`xo vet` warns, XO0902).
- A server whose handlers compute no longer stalls its accept loop: a
  task running on main's thread (main's body, or a task its join runs)
  no longer waits for work that thread took on while the task was parked,
  when another worker is free to take it (decision 0286 step 0): HTTP
  dial to response p99 with 8 computing clients 70 to 13 ms on a Mac.
- `xo build --race --backend=arm64` on macOS: the arm64 backend checks
  races itself (decision 0273), with no clang: it calls
  ThreadSanitizer at the program's loads, stores, and atomics, and Xo's
  linker links ThreadSanitizer's runtime (XO_RACE_RUNTIME names it until
  releases ship one). Linux and amd64 still use --backend=llvm.
- The backend caches survive rebuilding xo: they key on a hash of the
  code generation sources instead of xo's binary, so an xo rebuilt for
  a change elsewhere (the driver, std, tools) builds from a warm cache;
  an arm64 darwin build linked by xo's own linker also uses the binary
  cache.
- The TLS server seals a response without copying it first and takes a
  whole record without slicing it, and HTTP/2 header names are compared
  in words: TLS requests 2.2% and HTTP/2 requests about 2% fewer
  instructions.
- A cold build of a large program spreads its code generation better:
  the parts go to the tasks largest first and a part of large functions
  is cut further (xo's emit 11 to 8 s of wall on 8 tasks), and the
  passes after each function's generation split its text once.
- --race checks the program's tasks, as Go's race detector checks
  goroutines (decision 0273): a race between two tasks on one thread is
  reported now (the runtime's fiber switches used to order them); the
  runtime is left out of the check and says what orders tasks itself
  (spawn and await, scopes, channels, select, mutexes, Atomic), each
  tested both ways (a race reported without it, none with it). The
  runtime's own race tests keep checking the runtime (XO_TSAN_RUNTIME=1).
- XO_HEAP_GUARD=1 when building: the runtime's records end against an
  inaccessible page, so an overrun faults where it happens, and an
  rt.slot_* on a List checks its index (the class of the SV_ROOTS
  crash).
- The native backend is the default on every host: amd64 on x86-64
  hosts (macOS, Linux, Windows) as arm64 on arm64 ones, chosen by the
  targets' architecture, so a default build needs no clang (decision
  0270). Its code is still slower than LLVM's on amd64 (HTTP about 1.15
  times the instructions; on an Intel Mac JSON 1.24, RSA 1.44);
  `--backend=llvm` keeps LLVM's, and `--race` uses it.
- Reference counting insertion sorts each block's live set once, in
  O(n log n), and keys leaves without building text: a cold build of xo
  spends about 18% less CPU (insert_rc 16 to 6.5 s of wall after the
  first step).
- HTTP/2 keeps common header names and values as constants, and AES-GCM
  encrypts only the counter blocks a record needs: HTTP/2 requests 4.6%
  (arm64) and 3.6% (LLVM) fewer instructions, TLS requests 1.3%.
- Fix: on Windows, `Fs.create_new` over a directory reported `IsDir`
  instead of `Exists`, and over a dangling symbolic link it created the
  link's target instead of reporting `Exists` (seen in the Windows golden
  kit's run of fs_create_new, 2026-10-19).

## v0.22.0 (2026-10-19)

- The files a build target's last build parsed are parsed on tasks
  before the check, and the front end cache also keeps the bodies that
  reuse generic instances made before (xo after an edit: 0.6 to 1.3 s
  less wall, about 8.5 s). A module check cache (an unchanged module's
  bodies checked only when the build needs them, its warnings replayed)
  is opt in, XO_CHK_CACHE=1, until it covers the whole-program checks.
- The back-end cache's prune removes empty directories (one per build
  target) unused for a week.
- The native TLS server keeps a connection's state where only its task
  reads it, instead of sharing the whole state again at every read and
  write: TLS requests 8.2% and HTTP/2 requests 9.2% fewer instructions
  on arm64 (2.9% and 3.2% on LLVM).
- Fix: every native program (the arm64, amd64 and LLVM backends, every
  OS) wrote a pointer past the end of the runtime's services record at
  start, since 67c52321 (2026-10-17, decision 0251's registry of root
  contexts): ctx.xo passed the byte offset SV_ROOTS to rt.slot_*, which
  takes a word index. On Linux, macOS and under Wine the heap word there
  was 0 and the overwrite went unseen; on real Windows the environment
  strings lay there and every program faulted before main (0xC0000005,
  both backends). Regression test std/native/llrt/ctx_test.xo; gotcha
  svc-roots-slot-index.
- The LLVM backend keeps a release's rare paths out of line (a shared
  count's drop, the releases of a fault's cleanup): xo built by LLVM
  51.5 MB to 32.6 MB of code, xo.exe 80.6 MB to 63.7 MB, HTTP and TLS
  unchanged or up to 1.1% fewer instructions.
- The back-end cache keeps the SSA of each function body the front end
  built, keyed by its module's interface and the body's own text: a
  body whose module's view of the program did not change is replayed,
  not built again (xo after an edit: the SSA phase about 2.5 times
  shorter, 1.2 to 1.9 s less CPU). A program using tasks is
  no longer built twice (the SSA phase of xo 3.7 s to 2.7 s cold).
  XO_FE_CACHE=off turns it off.
- Borrow inference runs its rounds on tasks (the same result: the
  greatest fixed point does not depend on the order): after an edit of
  xo, insert_rc.plan 1.1 s to 0.4 s of the wall time; --phase-times
  shows insert_rc.borrows, insert_rc.types, and insert_rc.keys.
- The back-end cache keeps each part of a split build (its functions'
  code, exception tables, and debug sections) under the keys of its
  functions: an unchanged part is read, not generated (xo after an
  edit: 0.8 s less CPU generating parts, the parts' 218 MB of function
  entries no longer read).
- Windows builds with the LLVM backend split into modules link again
  (the release recipe for xo.exe, split 16 with ThinLTO: 294 s on the
  Mac), and at -O0: shared globals get COFF comdats, weak C references
  are alternate names, and calls of functions that only test the build
  target (the runtime's layer()) fold to their constant.
- The back-end cache no longer decodes a function's reference counting
  when its inlining is read from the cache too (the inliner's facts come
  from a small summary kept beside the entry): after an edit of xo,
  0.4 s less CPU decoding and about 0.5 s less user CPU, the wall time
  0.2 to 0.7 s shorter.
- The back-end cache keeps each build target's entries in a few pack
  files besides the per-entry files, read with one open each: after an
  edit of xo, the cache's reads take 0.03 to 0.11 s instead of 0.2 to
  0.5 s per phase, and the build 1.1 to 3 s less system CPU.
- The back-end cache keeps functions with float constants too, and the
  emitter's key comes from the inlining key instead of hashing the
  function again: a one-constant edit of xo takes 14.1 s to 10.7 s of
  CPU.
- The back-end cache's reference counting and inlining entries are
  binary: a one-constant edit of xo takes 16.8 s to 14.1 s of CPU.
- The back-end cache also keeps each function's inlining, under a key
  chained from its reference counting key: a one-constant edit of xo
  rebuilds in 9.5 s (11.1 s before).
- Faster rebuilds after an edit: borrow inference rescans only the
  callers of a function whose flags changed, the back-end cache's entries
  are read in parallel, and the verification after inlining skips
  functions that verified before. A one-constant edit of xo rebuilds in
  11.1 s instead of 14.1 s (17.0 s of CPU instead of 25.2 s), and the
  binary is the same file as a build without the cache.

## v0.21.0 (2026-10-18)

- macOS x86_64 programs are assembled by Xo's own assembler (objects byte
  identical to clang's) and linked by Xo's own linker: no C toolchain.
- Xo's own x86_64 backend builds macOS x86_64 programs
  (`--backend=amd64 --target=darwin/amd64`; linked by Apple's cc for now).
- Outside text is always valid UTF-8 (decision 0259): HTTP header values,
  files read as text, file names, standard input, child output, the
  environment and arguments, and archive names replace each invalid byte
  with U+FFFD; URL paths and queries keep it as a percent escape. A
  request path with a raw `\x82` used to fault a handler that sliced it,
  and a redirect to such a host ended an HTTP client.
- x86_64 operates on spilled values in place (SHA-3's permutation 26%
  fewer instructions; a TLS handshake with ML-KEM 5%).
- x86_64 multiprecision arithmetic keeps its carries in the flags
  (X25519's field multiply 22% fewer instructions; a TLS handshake 5%).
- Full TLS 1.3 handshakes: -13.9% (arm64) and -13.6% (LLVM)
  instructions on the callgrind benchmark, -22% on linux/amd64: X25519's
  public key from a fixed base table (one ladder instead of two), the
  transcript hashed incrementally, cheaper encoders, and list literals
  allocated at their final size.
- HTTP/2 server: -12.3% (arm64) and -8.2% (LLVM) instructions per
  request on the callgrind benchmark: the request checks compare in
  place, a request's parts are no longer packed and copied out again,
  and the TLS layer copies less per record and per call. HTTP/1.1 over
  TLS -5.7% on arm64.
- darwin/amd64 (LLVM): a fault that task.isolate or a server's handler
  should catch no longer ends the program when the walk passes a frame
  with compact unwind information before a DWARF one (the unwinder's
  frame cache reset the return address register; 13 tests on the Intel
  Mac).
- An addition after a checked multiplication by a constant skips its
  overflow check when the product's range proves it safe (Collatz: 7%
  fewer instructions on x86_64, 4% on arm64).

## v0.20.0 (2026-10-18)

- HTTP/1.1 responses on the native backends take the Date header's text
  from a cache of the current second shared by the threads (a sequence
  lock in runtime static words 69 to 74), as net/http does: plain HTTP
  -1.1% instructions per request on arm64.
- Maps of up to 5 entries keep no hash table: a put appends without
  hashing or rebuilding, a lookup scans the keys (their lengths first),
  and the sixth put builds the table. Plain HTTP -4.5% (arm64) and -5.3%
  (LLVM) instructions per request (its headers Map); lookups in such a
  map cost 0.88 (4 entries) to 1.00 (5) times the table's, and a lookup
  in a map with a table about 1% more (it checks for the table).
- x86_64 functions make their stack frame only on the paths that need
  it (recursive Fibonacci: 26% fewer instructions, now fewer than
  LLVM's).
- A Map's lists are sized at each rebuild for every entry until the next
  one, so small maps (an HTTP request's headers) do not grow them:
  plain HTTP -1.4% (arm64) and -1.2% (LLVM) instructions per request.
- x86_64 code drops the register copy before most arithmetic (n-body
  23% and collatz 13% fewer instructions).
- Plain HTTP/1.1 servers on the native backends: a request's header
  fields are copied once (not the whole line first), the field lists
  start with room for 8, and `to_upper`/`to_lower` of text already in
  that case return it without a copy: 3.0% (arm64) and 3.7% (LLVM)
  fewer instructions per request (bench/results/http-callgrind-2026-10-17.md).
- x86_64 programs without a C library copy 64 bytes a loop iteration
  (copying a large map: 21% fewer instructions, even with LLVM).
- TLS servers on the native backends no longer copy a connection's state
  at every read and write (rt.any_take moves it out of its holder and
  back): 19% fewer instructions per request on arm64 and 27% on LLVM for
  HTTPS keep-alive, 13% and 19% for HTTP/2
  (bench/results/http-callgrind-2026-10-17.md).
- `xo build --backend=wasm` embeds std/time's zone data as native builds
  do: the TZif data of each constant zone name, only when the program
  looks zones up (hello world and the playground's compiler do not
  grow); a wasm program reads the wall clock through WASI.
- Programs without a C library copy memory with vector loads and
  stores on arm64 and x86_64 (copying a large map: 65% fewer
  instructions on arm64, now even with LLVM; 36% on x86_64). The
  runtime intrinsic behind it, rt.mem_copy_block, was approved by the
  owner on 2026-10-17 (decision 0207).
- WebAssembly builds (WASI) read `Env.program`, `Env.vars` (sorted),
  `Proc.set_grace` and `task.stop_requested` (no signals: never), request
  values (`Any`), and `Fs.case_sensitive` (probed in the working
  directory, not assumed); reading a directory as a file is `IsDir`. A
  program that starts processes fails to build for wasm with "WASI
  preview1 has none", as one that uses sockets does.
- LLVM debug builds show the parts of a parameter or a call's result
  that the code itself reads (a string parameter's length, a map's
  count), where before such values showed as not available.
- arm64: pushing a byte or a word onto a string the code holds alone and
  that has room is inline (a count and capacity check, a store), the
  call only for a shared, literal, or full string: json/enc_strings 3.7%
  fewer instructions, json and text workloads 0.7 to 2%.
- LLVM debug builds describe Str, List, Box, Map, Set, enum, function,
  and handle values to lldb and gdb as arm64 builds do (decision 0252
  stage 4): a list through its object, a struct, enum, or string the
  function builds by its parts; a value that arrives whole (a parameter,
  a call's result) shows as not available rather than with an earlier
  value. A Float32 variable now shows its value (it was read as half of
  the double the register holds). --release and -s builds are unchanged.
- arm64 debug builds describe a variable's word that holds a constant by
  the constant (DW_OP_constu, or DW_OP_addrx of a string literal's
  static object): a literal field that no register keeps (an immortal
  string, which reference counting no longer retains) shows its value in
  lldb and gdb. On macOS a program linked with cc (it links C sources)
  shows the string's length but not its bytes: dsymutil cannot relocate
  a data address in a location list.
- linux/amd64 floating point loops read their operands from memory
  directly (n-body 3% fewer instructions).
- WebAssembly builds (WASI) rename, remove, set modification times,
  create and read symbolic links, and copy files (goldens fs_create_new
  and sys_files_clock now run on wasm). WASI preview1 has no permission
  bits and no advisory locks: `mode`, `set_mode`, and `lock` report
  `Io(msg: "operation not supported (WASI has no file modes or locks)")`
  (after NotFound and the other stat errors), and `set_modified` before
  1970 reports `Io(msg: "WASI has no times before 1970")`. `os.fs.cwd()` under WASI,
  which has no working directory, is rooted at "." (its paths resolve
  against the working directory's preopen, not against `/`).
- WebAssembly builds (WASI) open files as handles: `Fs.open`, `create`,
  `open_append`, and `create_new` with their reads, line reads, writes,
  and close, and `create_dir_all`, `remove_all`, and `create_temp`, with
  the native backends' results (golden fs_handles).
- Files of more than 2 GB can be written and read on macOS (one system
  call refused more than INT_MAX bytes): the native runtime moves at most
  1 GiB a call. Toolchain tests shrink the chunk through std/internal's
  rt_probe "io_chunk" (runtime static word 47).
- Debuggers see Str, List, Map, Set, enum, and function values of arm64
  native builds (decision 0252 stage 4): lldb's `frame variable` shows a
  list's object (count, length, capacity, items), a string's bytes, and
  an enum's variant by name with its fields.
- SHA-256 uses x86-64's SHA-NI instructions when CPUID reports them
  (owner approved, 2026-10-17; decision 0254), on Xo's amd64 backend and
  on LLVM, with the portable code kept for CPUs without them.
- `Fs.create_new(path)`: a handle on a new file, or `Exists(path)` when
  anything is already there (a file, a directory, a symbolic link even
  when it dangles), as O_EXCL; on the native backends (Linux, macOS,
  Windows CREATE_NEW), the Go backend, MemFs, and wasm.
- The LLVM backend's Linux arm64 programs without a C library take the
  same single instruction atomics (one thread: task spawning 34% and
  fan-out 25 to 32% less CPU time).
- Linux arm64 programs linked without libgcc use ARMv8.1's single
  instruction atomics when the CPU has them (XO_LSE=0 turns them off):
  task spawning and fan-out take 21 to 33% less CPU time.
- arm64: a reload of a spilled value that x16 or x17 already holds is
  dropped (13.8% of reloads in the TLS client; fault/defer 10% fewer
  instructions, TLS handshakes 0.7 to 2%).
- The amd64 backend selects x86's own forms for checked multiplies (imul
  and jo), constant offsets (displacements), and logical immediates:
  collatz 13%, iface 24%, hof 18% fewer instructions.
- Debuggers see Int, Float, and Bool locals and parameters of LLVM
  native builds too (decision 0252 stage 3): lldb's `frame variable`
  prints them. -s and release builds carry none of it and cost what they
  did; with debug information LLVM's code can differ, so every golden
  built with `--release --debug-info` is checked to print what its
  `--release` build prints.
- The native runtime's memcpy, memmove, and memset move 32 bytes an
  iteration (no C library builds): copy-heavy programs 35 to 49% fewer
  instructions on amd64, arm64, and LLVM
  (bench/results/amd64-vs-llvm-2026-10-17.md).
- arm64: small fixed-size copies are loads and stores (no memcpy call),
  and a chain of subtractions with borrow is subs and sbcs: P-256 and
  TLS 1.2 handshakes 12% fewer instructions.
- Xo builds for linux/amd64 with its own x86_64 backend and no C
  toolchain: `xo build --backend=amd64` (decision 0254). All 182 native
  goldens pass on linux/amd64, assembled and linked by Xo's own
  assembler and ELF linker.
- The amd64 backend lowers the carry-less multiply and the AES rounds to
  PCLMULQDQ and AES-NI when CPUID has them (decision 0254, stage 3):
  AES-GCM about 15 times faster on linux/amd64.
- ML-KEM in the native TLS client costs less than half as much
  (bench/results/mlkem-client-2026-10-17.md): the hybrid handshake's
  ML-KEM part is 62% smaller on arm64 and 59% on LLVM, and
  encapsulation and decapsulation 28% and 29% smaller.
- arm64: a chain of adds with carry is one instruction per pair with the
  carry in the flags, and each product it adds is made right before its
  pair: P-256's field product saves 1 register pair where it saved 5,
  TLS handshakes 3.1 to 3.3% fewer instructions.
- arm64: a constant that is a logical immediate or a 32 bit movn is one
  instruction, and the inliner counts an add with carry and its carry
  as one, so P-256's field add and subtract inline: bench/perf 0 of 114
  workloads slower, 19 faster (TLS handshakes 1.5 to 2.5% fewer
  instructions, json/parse 3.4%).
- selfhost/macho elflink links x86-64 static executables (decision 0254,
  stage 4; `macho elflink --static`): LLVM-compiled goldens assembled by
  Xo's x86-64 assembler and linked by it pass on linux/amd64 (29 of 29),
  and glibc (dynamic) x86-64 links too (12 of 12).
- P-256's final subtraction takes its first limb as t0 + 1 and its masks
  as (carry - 1): three instructions fewer per field add, subtract and
  multiply (bench/perf/tls p256 on arm64: 1.3% fewer instructions, about
  4% fewer cycles).

## v0.19.0 (2026-10-17)

- Xo's own x86-64 assembler (decision 0254, stage 1): selfhost/macho
  encodes the amd64 emitter's AT&T text into ELF objects byte for byte
  as clang does (1,953 instruction forms, 3,192 forms of LLVM's own
  output, whole files, and 42 LLVM-generated programs compared with
  clang); `macho asm --amd64`.
- RWMutex: readers a writer's release grants run on the granting worker
  for a short grace (20 us) before another worker may take them
  (decision 0077's addendum): bench/perf/conc rwmutex 90 to 40 ms wall,
  half the CPU; a reader's wait stays bounded (testdata/sched/rwbusy) and
  bench/perf/http p99 is unchanged or better.
- stdio's mode word is read and written with relaxed atomics: a first
  print racing a task's flush was a ThreadSanitizer report
  (TestGoldenTasks/http_wire, 2 of 40 runs under load).
- `xo prof FILE` (decision 0245): a native program under XO_PROF writes a
  raw profile (xo-prof.xoraw: the samples and their locations, named by
  the program) and `xo prof` writes xo-cpu.pprof, xo-heap.pprof and their
  summaries from it; `xo run --profile` and `xo test --profile` do both
  steps as before. The pprof and summary writers left every binary:
  hello 66.6 KiB smaller (633,314 to 565,106 bytes, darwin/arm64).
  XO_PROF_OUT now names the raw file; XO_PROF_HEAP_OUT is gone.
- Smaller frames from the wasm backend (decision 0179's addendum): wide
  parameters by address, wide values retained and released through an
  address, and the cold locals of big functions in a memory frame. The
  playground's compiler is 19.4 MB instead of 29.1, builds the sample in
  1,086 ms instead of 1,654 under Node, and compiles calls nested 40
  deep in Chrome where 10 did, at the same run time.
- Debuggers see local variables of arm64 native builds (decision 0252
  stage 2): Int, Float, Bool, and struct and tuple locals and parameters
  get DWARF types and location lists from the register allocator, so
  lldb's `frame variable` and gdb's `info locals` print them (Str, List,
  Map, and enums come later). Code is the same with and without debug
  information, checked on every golden.
- A scope's join takes its own tasks' queue entries as it runs them
  (decision 0077's addendum), instead of visiting each task a second
  time later: bench/perf/conc spawn at XO_THREADS=1 83.5 to 66.2
  Mcycles on macOS (about 1.18 times rust-ct's cycles a spawn).
- A task whose handle is dropped no longer boxes its value result (it
  cannot be read): spawn 1,835 to 1,620 instructions a spawn on macOS,
  1.12 times rust-ct's (decision 0068's addendum).
- arm64: if-conversion (a branch whose sides only pass values to one
  block, or run up to four instructions that cannot fault, becomes csel,
  csinc, or fcsel), `c >= lo && c <= hi` as one unsigned compare,
  `a && b` and `a || b` as Bool values without branches, and madd/msub
  for a wrapping multiply and add: json floats 0.965 and text lines
  0.941 of the cycles, no workload slower in cycles
  (bench/results/arm64-float-text-2026-10-17.md). Conditions on loaded
  values keep their branches (gotchas/arm64-if-conversion-cost.md).
- `xo dump` and SIGQUIT on native programs (decision 0251): the task tree
  with each task's wait in the Go backend's words and its line (`task 2
  (spawned at main.xo:6): blocked in sleep at main.xo:9`), on standard
  error and in `$XO_DUMP_DIR/xo-dump-<pid>.txt` (mode 0600, never through
  a symlink). The program keeps running; one worker or an idle server
  dumps too (the poller's thread writes it).
- Native contract fuzzing draws small numbers, as the Go backend's does
  (std/rt GenRand.Small): it drew MaxInt and MinInt, so a function that
  overflows only at the extremes failed natively and passed on Go
  (the website tour's deposit; TestContractFuzzSmallInts).
- An `else if` chain is parsed, checked, walked by the flow passes, and
  lowered to SSA in a loop instead of a call per `if`: in the wasm build
  of the compiler (the playground) a 200-branch chain needed more than
  2 MB of stack and now builds in 0.6 MB. The same code on every golden;
  golden else_if_chain (300 branches, a 300-term sum).
- Time zones need no Go: std ships the IANA database (std/tzdata,
  2026e; decision 0094's addendum), which native and Go backend builds
  embed per use as before; scripts/tzdata-update.sh refreshes it per
  release. `--tzdata=system` still reads the operating system's.
- A plain HTTP server links no TLS server and no HTTP/2 (decision 0244,
  owner): they are reached only through what `Server.with_tls` sets up,
  so json_server is 62 percent smaller on arm64 (2.5 MB to 944 KB
  stripped) and 70 percent on LLVM; HTTPS servers are unchanged.
- A native spawn passes its closure as its code and environment, not in
  a list of one, and a task with a () result needs no result list
  (decision 0068's addendum): bench/perf/conc spawn at XO_THREADS=1 on
  macOS 2,250 to 1,843 instructions a spawn (1.27 times rust-ct's,
  from 1.55), about 15% fewer cycles. The task object is zeroed with
  constant-size stores (Linux: 168 instructions a spawn fewer).
- ELF objects from the arm64 backend give each function symbol its
  size (to the next named symbol), so valgrind and perf name Xo
  functions on Linux (callgrind showed ??? for all of them).
- XO_THREADS=1: main's own runtime calls no longer wake the one worker
  for tasks main deferred and will run at its join (decision 0077); on
  Linux spawn-heavy code used two threads for one's work (bench/perf/conc
  spawn: 93 to 36 ms of CPU, 4.7 to 1.8 times rust-ct's).
- Mutex: an unlock no longer signals a waiting writer whose park is
  already signaled and that has not run yet (found with the execution
  trace, decision 0240); bench/perf/conc mutex at the default threads
  31 to 39 Mcycles against 46 to 57 (macOS, three rounds of 15 runs at
  load 17 to 29), rwmutex within noise.
- Contract fuzzing on the native backends (decision 0250): `xo test`
  fuzzes every function with contracts natively, with the Go backend's
  targets, cases, seeds, shrinking, and regression tests (a regression
  written by one backend replays on the other). A 20 contract module:
  the check 0.19 to 0.27 s before (20 skipped), 0.40 to 0.44 s now (20
  fuzzed, 100 cases each), the whole `xo test` 0.98 to 1.02 s.
- An execution trace for native programs (decision 0240): XO_TRACE=FILE
  (`xo run --trace=FILE`, `xo test --trace=FILE`) records spawns, task
  runs, parks with their reason (chan send and recv, select, mutex,
  join, sleep, net, http), wakes and hand offs, deferred and late
  wakes, worker idling, the monitor and the poller; `xo trace FILE`
  writes Chrome trace JSON for ui.perfetto.dev and a summary (time
  parked by reason, runnable latency, top wakers, longest parks). Off,
  a hook is a load and a branch; `xo build --release` leaves the
  recorder out unless `--trace-support`. arm64 branches on a compare
  with 0 as cbz or cbnz.
- The wasm build of the compiler (the playground, decision 0242) is
  28.7 MB instead of 51.7 MB and builds a program in 1.53 s under Node
  instead of 8.5 s: the SSA builder's RC pass runs sequentially in a
  wasm build, so nothing in the module waits and no function needs
  suspension frames. `--annotate` notes why a function uses the
  dispatch loop. The SSA builder's read_var walks single-predecessor
  chains in a loop (the same code on every golden), and `--play build`
  refuses a program that imports std/http before checking the HTTP
  runtime: the new playground downloads 2.13 MB instead of 23.5 MB and
  runs a program in 0.45 s instead of about 2.7 s in Chrome.
- The native profiler on windows/amd64 (decision 0238 "Windows"):
  XO_PROF=cpu runs a sampler thread that suspends each thread whose CPU
  moved and walks it by the image's .pdata and RtlVirtualUnwind;
  XO_PROF=heap walks the allocating thread the same way. Windows links
  keep a COFF symbol table (lld-link /debug:symtab), which names the
  functions, also in a fault's XO_TRACEBACK (which had no frames on
  Windows). Checked under Wine with Box64 only.
- Native is the default backend (decision 0248): `xo build`, `run` and
  `test` with no `--backend` use arm64 on arm64 hosts and LLVM elsewhere.
  `--backend=go` stays; a `use go` program with no `--backend` is a usage
  error naming the package; `--hybrid`, `--holes`, `xo test --explore`,
  `xo run --seed`/`--record` pick the Go backend and `--race` LLVM. A
  native `xo test` says how many contracts it did not fuzz (contract
  fuzzing needs `--backend=go` until native fuzzing lands).
- Native builds check the runtime's function bodies only as the SSA
  builder reaches them (decision 0247): a hello build 947 to 622 ms,
  the 180 goldens 21% faster on arm64, the same binaries and LLVM IR on
  every golden. `xo check --no-gc` still checks every body, and
  TestStdChecks (-short) checks all of std's.
- The checker walks a long chain of operators (`a + b + c + ...`) in a
  loop instead of recursing once per term, and std/native/llrt/tzhost.xo's
  138-term string is one literal: the wasm build of the compiler
  overflowed a browser worker's stack on it.
- Cross builds: `xo build --targets=linux/arm64` on a Mac (or any host)
  now produces a runnable static Linux binary for a program with no C
  library, linked by Xo's ELF linker (decision 0243); `-s` drops the ELF
  linker's local symbols.
- linux/arm64: with no `--ld`, a program with no C library now links with
  Xo's own ELF linker (static, no C toolchain at link time; decision 0243
  step 3); `XO_NOLIBC=0` and `use c` programs keep cc and glibc.
- `xo build --release` leaves the native profiler out unless
  `--profile-support` (decision 0238's addendum, the owner's rule): the
  SSA builders fold prof.supported(), so neither prof.xo's sampler nor
  heapprof.xo is linked; XO_PROF on such a binary prints one line. A
  profile file is created new: O_EXCL, no symbolic link followed, mode
  0600 (internal/llvm TestProfGating). `xo run` and `xo test` help name
  --profile=heap and cpu,heap.
- Linux without C (decision 0243): a Linux program with no `use c` links
  no C library by default, on the arm64 and LLVM backends (XO_NOLIBC=0
  links glibc). selfhost/macho's ELF linker has a static mode (plain
  ET_EXEC, no loader), so `--ld=macho` links these with no C toolchain;
  its assembler gains `:got_lo12:` (a prefix length bug), `msr
  tpidr_el0`, `.size .-SYM` and 4 byte debug pointers. The toolchain's
  own Linux self build keeps the C library until a Linux fixed point
  passes with none.
- The heap profile samples in the heap's counting branch instead of
  switching the program to the threaded heap (decision 0238): with the
  profile on, a single threaded allocation bound program pays 1.22x to
  1.33x (was up to 2.05x); off, the heap is as before the profile
  (bench/results/prof-heap-2026-10-16.md).
- The wasm backend runs the TLS servers, signing, and every crypto
  golden: in a WASI module the native runtime's entropy and environment
  reads go to the wasm runtime's WASI random_get and environ_get
  (decision 0231's addendum, owner 2026-10-16). TestSelfhostWasm: 154
  pass, 26 unsupported, 0 fail of 180 (was 148, 31, 0).
- XO_THREADS=1 (decision 0077's addendum): main's spawns no longer wake
  the one worker per task; main's join or next park runs them, else the
  monitor's tick (about 1 ms), as Go's GOMAXPROCS=1. bench/perf/conc at
  one thread: spawn 0.37x CPU, fanout 0.51x, pingpong 0.69x
  (internal/llvm TestOneThreadSpawnJoin).
- The heap profile off costs about 1% at most (decision 0238): the
  profile's armed bit is bit 1 of a thread's heap word (obj.xo ARMED),
  which the threaded allocation and free already hold, instead of a load
  of the heap record's H_PROF word: against no hooks, tasks 1.009 (was
  1.023), maps 1.010, the rest 1.000 to 1.006
  (bench/results/prof-heap-2026-10-16.md).
- arm64 inliner: the runtime's cold slow paths (the list LLVM marks cold,
  now ssa.cold_fn) are never inlined, and a leaf's constants do not count
  toward its size. arm64 sweep, 151 workloads: 13 faster (atomic
  contended 0.915, ctx budget 0.922, ctx mutex 0.973, float_fmt 0.973),
  1 slower at 1.001. Variants that freed every constant made the
  digests 5 to 8% slower (bench/results/arm64-inline-cost-2026-10-16.md).
- Constants fold in the SSA builder for `*`, `/` and `%` as for `+`
  and `-` (selfhost/ssa expr.xo): `W_DEFER_AT / 8` was a `mov` and an
  `asr` at run time on arm64 (the LLVM backend folded it). A product
  that overflows, a division by zero, and MIN / -1 or MIN % -1 stay the
  checked operation and fault at run time. test/codegen/arith:
  word_index, word_rem, by_zero, fold (now the constant), times3.
- Fix: the native TLS client and server sent records through the raw
  address of a Bytes the compiler had already released (a value is
  released after its last named use, and a raw address is not a use),
  so a send that parked in the event loop could write freed memory.
  An audit of every raw address use in std/native and selfhost
  (bench/results/raw-address-audit-2026-10-16.md) fixed 15 such sites
  (TLS flush, HTTP/2 frames and headers, the HTTP client's key, the
  peer address, process spawn and executable path, the test world's
  environment) with the new `raw.alive` and `raw.alive_str`, which keep
  a value until that point; the rt_addrs golden checks it after
  allocations that would reuse the bytes.
- arm64: four instruction selections for bit tests and atomics. A
  negative mask is a logical immediate (`x & -4` one `and`, was a `mov`
  and an `and`; a negative literal reaches isel as a negation of its
  constant); `(x & C) == 0` or `!= 0` is `tst x, #C` with no `and`; a
  one bit C branches with `tbz`/`tbnz` on that bit (was bit 0 only); a
  relaxed `rt.slot_load` or `slot_store` with a constant index is an
  `ldr`/`str` at the base plus the offset (was an `add` and the access:
  stdio's buffer length). arm64 sweep (bench/perf measure.sh suites but
  the socket ones): 14 faster (json parse 0.965, strings 0.977, ctx
  none 0.858), none slower beyond noise. test/codegen/arith checks the
  three folds. Also: bench/perf gen, glob, report and testworld's
  measure.sh skip the .dSYM's DWARF file when finding the test binary
  (it was found first since the line tables, decision 0239).
- The native HTTP client decodes gzip bodies (std.md 4.5): it asked for
  gzip (Accept-Encoding, as Transport does) but returned the compressed
  bytes; now a gzip body is decoded without Content-Encoding and
  Content-Length on HTTP/1.1 and HTTP/2, as on the Go backend, and a
  request with its own Accept-Encoding or Range gets the body as sent
  (gotcha native-http-client-gzip-body, golden http_gzip).

## v0.18.0 (2026-10-16)

- Fix: the DWARF reader (tracebacks, profiles) read the debug sections
  through addresses into a Bytes that was already released, so some
  builds (seen on macOS with LLVM) got wrong or missing lines and inlined
  frames; it now holds the Bytes (gotcha raw-address-outlives-bytes).
  The heap profile names inlined callees too (TestProfHeap's start), and
  TestTraceback and TestTracebackInlined run on LLVM as well as arm64, so
  CI's linux/arm64 runner checks LLVM's tracebacks.
- `--race` on the LLVM backend (decision 0241's addendum): `xo
  build|run|test|asm --backend=llvm --race` marks every function, the
  runtime's too, sanitize_thread and builds with ThreadSanitizer (about
  25 times the time, 12 times the memory: a checking build); arm64 and
  wasm refuse it ("use --backend=llvm"). TestGoldenTasks and the
  runtime tests build with it, and the runtime is clean: plain accesses
  to words other threads update atomically became relaxed atomics or
  acquire/release pairs (pool.xo's deferral words, poll.xo's timer
  flag, stdio.xo's buffer length, obj.xo's count checks, rtstats.xo's
  switch, mutex.xo's reader grant), checked over the 40 golden
  programs that use tasks and the three runtime tests.
- Inlined calls in the profiler and tracebacks (decision 0239): dwline.xo
  reads .debug_info's DW_TAG_inlined_subroutine entries (arm64's and
  LLVM's), so pprof shows inlined callees as their own (inline) lines
  and the summary as their own rows, and XO_TRACEBACK prints them marked
  `[inlined]`. arm64 writes nested inlined frames (lldb: inner, then
  outer, both [inlined], then main).
- The last C of the runtime's tests is gone but win_consts.c (decision
  0241): TestCryptoDiff and crypto_diff.c/crypto_ref.c (which checked
  the C hashes decision 0198 had already deleted, not std/crypto's Xo,
  which TestDigestDiff and TestCryptoXoDiff check), xcalls.h and xrec.h,
  and the 20 C ABI exports only the C drivers called.
- The event loop, real-time section, and C library fault tests are Xo
  (decision 0241): evloop.c, rawpoll.c, realtime.c, fault_shared.c,
  fault_shared.ll, and fault_resume.c became internal/llvm/testdata/rt
  evloop, realtime, and fault_shared, verified on darwin/arm64 and
  linux/arm64; std/internal gains rt_queued and rt_allocs (real-time)
  and rt_probe ops (qsort_fault, workers, cpus, inherited).
- arm64: x15 is an allocatable register (the last caller saved choice;
  16 instead of 15). The emitter keeps x16 and x17 as its scratch
  registers; a third spilled operand takes a register free at its
  instruction, a fault stub's recomputed operand any caller saved
  register no argument holds, a switch's spilled index x17, and the
  atomic templates that use w15 declare it (Inst.clobbers). arm64 sweep,
  150 workloads: 10 faster (argon2 0.985, chacha 0.985, p384 0.990, the
  other handshakes 0.995 to 0.998), sysio copy 1.031 in the sweep and a
  tie rerun five times. The forced spill test (XO_ARM64_REGS) passes.
- arm64: `0 - b` of rt.int_wrap is `neg` (ct.mask_bit's mask was
  `mov x9, #0; sub`). Xo Lang 2's finding.
- arm64 inlined frames in the line tables (decision 0239): the inliner
  keeps the callee's own lines and its call site; .debug_info has a
  DW_TAG_inlined_subroutine per run of inlined code, so lldb shows the
  inlined callee as a frame (`scale at main.xo:2:3 [inlined]` over
  `main at main.xo:9:5`). The function cache key holds the lines when
  debug information is on (a line-only change reused stale rows).
- The shared count and heap stress tests are Xo (decision 0241):
  rc_threads.c and alloc_threads.c (876 lines of C) became
  internal/llvm/testdata/rt/rc_threads and alloc_threads, run under
  ThreadSanitizer with the test programs' own code instrumented (xo's
  IR had never been: clang instruments only functions marked
  sanitize_thread). It found the in place string append's count check
  (obj.xo reserve) racing with another thread's release: a relaxed
  atomic load now.
- A native heap profile (decision 0238): XO_PROF=heap (XO_PROF_HEAP_RATE,
  XO_PROF_HEAP_OUT; XO_PROF=cpu,heap for both), `xo run --profile=heap`,
  `xo test --profile=heap` sample allocations every 512 KiB on average
  as Go does, with their frames, and track the sampled blocks' frees;
  at exit pprof with Go's alloc and inuse objects and bytes, and a text
  top 30 by inuse_space and alloc_space; darwin and linux, arm64 and
  LLVM (std/native/llrt/heapprof.xo, internal/llvm TestProfHeap,
  bench/results/prof-heap-2026-10-16.md).
- arm64: an adc chain takes constant operands (made before the chain's
  instruction; only 0 was taken before) and a constant carry in of 1 is
  `cmp xzr, xzr` (no mov and no register; nor does it cost the chain a
  pair). arm64 TLS handshakes: p256 0.968, tls12 0.973, x25519 0.973,
  rsa2048 0.978, ed25519 0.980, p384 0.986 (151 workloads: 7 faster; 4
  slower rows with no function changed). Xo Lang 2's finding (5).
- The task runtime's stress test is Xo (decision 0241):
  std/llrt/testdata/tasks.c (561 lines of C) became
  internal/llvm/testdata/rt/tasks, run under ThreadSanitizer with 1, 3,
  and 8 workers; std/internal gains `rt_probe` and `obj_word` for the
  toolchain's runtime tests.
- The profiler names lines (decision 0239's tables, read back by
  dwline.xo): pprof's Line.line and Function.filename (`go tool pprof
  -list fib` shows the source), and the text summary's hottest line per
  function; leaf samples are no longer charged to the previous function
  when at a function's first instruction. XO_TRACEBACK=1 prints an
  uncaught fault's frames (`  FUNCTION (FILE:LINE)`) after the one line
  report, on every native backend (spec core 8); `xo test` turns it on
  for its tests. TestTraceback, TestProfCPU checks the line.
- macOS: builds linked through cc (the LLVM backend, arm64 `--ld=cc`)
  get PROG.dSYM too: `dsymutil` runs after the link (0.15 s), and an LTO
  link keeps its object for it, so lldb and the profiler see .xo lines
  on every darwin build. A build from the binary cache gets its dSYM
  back (decision 0239).
- With 0.17.0 as the seed floor, what remained only for older compilers'
  code is gone: 42 C ABI exports nothing calls (the C runtime's, not
  the emitters' or the C test drivers'), the second personality
  routine (pers_old) and the `xo_personality` link alias (every emitter
  names `xo_x_personality` since 0.17.0), LLVM's unused `xo_print`
  declarations, and the stale forwarder comments. Proved by building
  from the 0.17.0 seed: fixed point, -short, all arm64 and LLVM goldens.
- `xo dev goldens` prunes its build directories after every run (a day
  unused, then least recently used past 2 GiB, `XO_DEV_BUILD_MAX`):
  xo prunes a build directory only where it chose the location, and
  `bin-arm64/build` had reached 15 GB.
- Scheduler (decision 0077's addendum, owner 2026-10-16): a deferred
  wake is woken by the waker's own next channel, Mutex, or spawn call
  after 50 us (the monitor being the last resort); XO_DEFER_WAKE=0 turns
  deferral off, and a program with a `uses realtime` function never
  defers (the compiler marks it at main's start). Mutex wakes stay
  direct (a deferred grant was measured and rejected). The latency model
  is in the addendum; TestDeferWakeOff, TestDeferredWakeBound (with a
  Mutex case).
- DWARF line tables (decision 0239) on the arm64 and LLVM backends, on
  by default for build, run, and test (`-s` and `xo asm`: none;
  `--release`: none unless `--debug-info`). darwin: PROG.dSYM next to
  the executable from the selfhost/macho link (lldb `b main.xo:9`
  stops there with the source); Linux: .debug_* in the ELF. Sizes in
  bench/results/dwarf-line-tables-2026-10-16.md (TLS client: dSYM 25%,
  linux arm64 +25%, LLVM +39%; compile +3%). SSA values carry their
  statement's line (rc cache v2, arm64 function cache v2).
- Scheduler (decision 0077's addendum, owner 2026-10-16): a channel's
  hand off and a ring's only spawn no longer wake an idle worker; a
  monitor thread (Go's sysmon, deferred wakes only) wakes one after 1 ms
  if the work is still queued, and sleeps when nothing is deferred; idle
  workers no longer spin (XO_SPIN_ROUNDS default 0). pingpong 0.47x CPU,
  rwmutex 0.80x, mutex 0.86x; HTTP p50 and p99 unchanged
  (bench/results/park-wake-2026-10-16.md, internal/llvm
  TestDeferredWakeBound).
- arm64: constant 0 addends of adds, adcs, and adc are xzr (no mov of
  0) and no longer stop an adc chain, and const_int and same_arg see
  through an inlined call's argument and result parameters (a literal 0
  passed to cpu.adc reached it as a block parameter, so it was hoisted
  into a register and the pairing broke). x25519.fe64_mul 173 to 148
  instructions, fe64_sq 113 to 102, nistec.mul4p 172 to 151,
  bigmod.mac_row 149 to 124. arm64 TLS handshakes: rsa2048 0.946,
  tls12 0.951, x25519 0.953, p256 0.956, ed25519 0.961, p384 0.978
  (151 workloads: 8 faster; json enc_small 1.002 and sysio tree 1.007
  with only poll.afd_done changed, Windows code: noise). Xo Lang 2's
  TLS findings (1) and (2).
- arm64: a funnel shift, `shl(a, k) | shr(b, 64 - k)` of rt.int_wrap
  (or `^`), selects extr, also when the shifts reach the `|` through an
  inlined call's continuation parameter; selfhost/macho encodes extr.
  aesgcm.ghash_hw 400 to 388 instructions (6 extr; 6 lsl and 6 lsr
  gone), 31 extr in the TLS client. arm64 sweep, 151 workloads: 4
  faster (httpclient h2big 0.994), testworld 5 1.001 at a 1.001 spread.
- A native CPU profiler (decision 0238): XO_PROF=cpu (XO_PROF_HZ,
  XO_PROF_OUT), `xo run --profile=cpu`, `xo test --profile=cpu` sample
  the program's CPU time with SIGPROF, walk the frames with the fault
  unwinder's tables, and write pprof (`go tool pprof` reads it) and a
  text top 30 at exit; darwin and linux, arm64 and LLVM
  (bench/results/prof-cpu-2026-10-16.md, internal/llvm TestProfCPU).
- darwin/arm64 links with selfhost/macho by default again (cc only with
  `--ld=cc`, `--as=cc` or `use c` sources): the launch stalls that made
  cc the default that morning were an XProtect false positive and a
  shared dev goldens path, both fixed; all 179 goldens pass three macho
  rounds and none matches XProtect. Goldens build 17% faster than with
  cc at 0.5% more bytes (decision 0182 addendum).
- arm64: `a & ~b`, `a | ~b`, and `a ^ ~b` select bic, orn, and eon (the
  complement's mvn is then dead). sha3.keccak 1098 to 998 instructions
  (100 mvn gone; its stack spills unchanged, 216 loads and 75 stores);
  an ML-KEM-768 loop (21 iterations) 0.976 of the instructions on the
  Mac. arm64 sweep, 151 workloads: 3 faster (p384 0.997, ed25519 0.996,
  text replace 0.996), text quote 1.002 with no function of it changed.
- Benchmarks: Rust baselines for bench/perf/llvm (std only) and
  bench/perf/conc (tokio and std threads; run.sh's `rust` and `rust-ct`
  configurations), bench/perf/llvm/rust.sh and rust-docker.sh (Linux
  instruction counts in Docker); results in
  bench/results/rust-baseline-2026-10-16.md.
- arm64 darwin: thread locals without the xo_tlocal_get call. The TLV
  descriptor's thunk is called inline (x0 and lr saved around it; it
  keeps every other register), and its base is reused in the block
  until the next call (a task may resume on another thread after any
  call, so never across one). Mac, instructions retired, XO_THREADS=1,
  5 reps: conc pingpong 0.866, spawn 0.974. Xo lang 4's (b).
- arm64: thread locals inline on Linux (rt.tlocal_get, tlocal_set,
  tlocal_addr: tpidr_el0 plus xo_tlocal's local exec offset, then the
  slot, instead of a call of xo_tlocal_get), and rt.mem_set of zeros
  with a constant length up to 512 bytes as stores of xzr (stp pairs)
  instead of a memset call, on every OS. callgrind linux/arm64,
  XO_THREADS=1: conc pingpong 229.7M to 219.2M instructions (0.954),
  spawn 413.4M to 388.4M (0.939; the C runtime's was 400.7M). Mac
  spawn 0.99; darwin's thread locals still call the TLV getter.
- macOS: the TLS client loads the Security framework with dlopen at its
  first certificate verification instead of every https program linking
  Security and CoreFoundation: an https client's launch drops from 28.5M
  to 14.4M instructions (llvm) and 29.2M to 15.4M (arm64); verification
  results are unchanged (badssl.com's expired, wrong host, self signed
  and untrusted root cases). Needs the 0.17.0 seed (rt.call_c4).
- Tests: FuzzHTTPDiff no longer sits idle for 20 minutes and more in a
  full internal/llvm run: its shared native server, started with the
  first seed input's t, was killed by that input's Lifeline cleanup; the
  servers now live for the fuzz test (f), http1Send stops dialing a
  server that has exited and reports its exit, and testtmp.Lifeline's
  deadline extends to the test's own (gotchas/lifeline-subtest-once.md,
  TestHTTP1SendServerExited).
- P-256 handshakes: nistec's final subtraction for P-256 with constant
  limbs, and add4p and sub4p as add with carry chains: 7.7% to 9.0%
  fewer instructions on arm64, 4.2% to 5.3% on LLVM
  (bench/results/tls-arm64-gap-2026-10-16.md).
- RSA and P-521 on arm64: bigmod's multiply and add rows at 7
  instructions a word, the squaring's carries as chains, the
  exponentiation's window selection in registers, and P-521's field
  product on those rows: RSA server handshakes 26% fewer instructions on
  arm64 (2% to 5% on LLVM), P-521 handshakes 35% (18% on LLVM)
  (bench/results/tls-arm64-gap-2026-10-16.md).
- X25519 on arm64: the generated 64 bit field
  (scripts/x25519fe64.py) adds no literal zeros: fe64_mul 148 to 138
  instructions, handshakes 1.5% to 2.4% fewer on arm64
  (bench/results/tls-arm64-gap-2026-10-16.md).
- P-256 and the NIST curves: nistec's final subtraction as one add with
  carry chain and the scalar multiply's constant time table selection
  over the live words only: P-256 handshakes 9.3% fewer instructions on
  arm64 and 6.2% on LLVM (bench/results/tls-arm64-gap-2026-10-16.md,
  with the arm64 against LLVM table of every TLS workload).
- SHA-256 with the CPU's instructions (decision 0231's SHA-256
  section, owner 2026-10-16): cpu.sha256_block, SHA256H, SHA256H2,
  SHA256SU0, and SHA256SU1 on arm64 through both native backends, the
  portable body elsewhere; TLS and std/crypto's sha256, hmac_sha256,
  and PBKDF2 take it. Handshakes 3% to 8% fewer instructions (an ECDSA
  server's 13% to 14%), PBKDF2 4.2 to 4.7 times fewer
  (bench/results/sha256-hw-2026-10-16.md); TestSHA256HWDiff.

## v0.17.0 (2026-10-16)

- The back-end cache (`<user cache>/xo/backend`) holds its 8 GiB cap
  under bursts of builds: entries stay protected for 2 minutes instead
  of 2 hours, and a prune runs whenever an eighth of the cap has been
  stored since the last one (`prune.Policy.burst`, `prune.note_stored`),
  not only hourly; it had grown to 19 GiB in 15 minutes
  (gotchas/backend-cache-burst-past-cap.md, decision 0223 addendum).
- Linux: the auxiliary vector (AT_PHDR for the fault unwinder, AT_HWCAP,
  AT_PAGESZ) is read from memory after the start's environment instead
  of /proc/self/auxv (now a fallback): under valgrind the unwinder found
  no AT_PHDR and a fault escaped task.isolate, and without /proc (a
  chroot, a sandbox) every fault would have (gotchas/linux-auxv-proc.md,
  golden rt_addrs). Fault unwinding on arm64 against pre-zero-C main
  dd33dd13: fault defer, owned and isolate 0.63x, 0.64x and 0.71x wall
  time on the Mac, 0.43x, 0.41x and 0.37x instructions on Linux
  (bench/results/zero-c-perf-sweep-2026-10-15.md).
- arm64: the immortal empty list and zero handle come first in a
  program's data (page offset 0): in selfhost/macho's layout the empty
  list sat at page offset 0x880, and code loading it into x11 then x12
  matched XProtect's MACOS.SOMA.AUENB rule, so macOS blocked 3 of 179
  goldens as malware; now none match the Mac's rules (both linkers,
  both backends). TestEmptyListAtPageStart; TestXProtectRules with yara
  (gotchas/xprotect-false-positive-empty-list.md).
- ML-KEM: the NTT loops on raw coefficients in byte offsets, SHAKE128
  read a block at a time in sample_ntt, and Keccak's lanes as raw memory:
  per CCTV iteration arm64 5.11M to 4.68M instructions, llvm 4.19M to
  3.70M (bench/results/tls-perf-2026-10-15.md).
- AES-GCM: GHASH folds four blocks into one reduction (H^2 to H^4 kept
  with the key) and CTR runs 64 byte chunks by address: a 16 KiB record
  228K to 145K instructions on arm64, 171K to 114K on llvm; bulk TLS
  AES-128-GCM 18.8M to 13.6M a MiB on arm64 (Mbed 14.0M)
  (bench/results/tls-perf-2026-10-15.md step 15).
- Native standard input from a FIFO on macOS sees its end of input: poll(2)
  and kqueue report nothing for a FIFO whose last writer closed, so the
  reader waited forever; stdin.xo now probes a FIFO with a read that does
  not block (gotchas/native-stdin-fifo-eof.md, internal/llvm
  TestStdinFIFO).
- arm64: every spilled operand of one instruction gets its own register.
  Before, a template's fourth spilled use was reloaded into the same
  scratch register as its third, and two spilled definitions both went
  to x16 (add_with_flag's adds and cset, long adc chains): a silent
  wrong value. emit.xo now takes x16, x17, x15, then a register free at
  that instruction, and fails the build when none is left. Templates
  name any number of operands ($u10 and up). `XO_ARM64_REGS=N` (test
  only) limits the allocator so most values spill; TestGoldenRunSpill.
- Tests: internal/testtmp Lifeline: a long-running native child a Go test
  starts (the HTTP parse and fuzz servers, the TLS, TLS matrix, H2 and
  TLS server diff peers, TestGoldenASan's goldens, cmd/xo's notes
  server) runs behind internal/testtmp/lifeline, which kills it when the
  test process is gone however it ended (a pipe only the test holds,
  watched by a separate process; the program keeps its own pid, signals
  and exit status), plus a cleanup kill and a deadline
  (gotchas/test-server-children-orphaned.md).
- nistec.xo: P-384's and P-521's [k]G from a fixed base table made once
  per process on first use (pt_mul_g_n beside P-256's pt_mul_g; the
  table in static words 44 and 45, nistec_gtab.xo, rt.heap_large memory
  for the process's life), constant time as pt_mul: key generation
  and signing 0.34 to 0.45 of the instructions, verification 0.66 to
  0.69, 100 TLS handshakes 0.81 (P-384) and 0.68 (P-521)
  (bench/results/nistec-gtab-2026-10-16.md). bench/perf/tls gains a
  p521 workload. Compiled in, P-521's table had cost every TLS build
  27 s and 2.5 MB.
- A constant List[Int] of 64 or more literals is kept as data and read
  at first use (selfhost/ssa show.xo int_list_data, the native prelude's
  llrt_list_of_le64), not built by code element by element: the P-256
  table's builder was 434 to 524 KB of code; TLS binaries are 13 to 17%
  smaller on both backends (httpclient llvm 2.51 to 2.12 MB, arm64 2.85
  to 2.35 MB) at the same handshake speed.
- darwin/arm64 links with cc by default again when the host has one
  (`--ld=macho` still selects selfhost/macho), a mitigation: some ad hoc
  binaries fail the kernel's signature check (AMFI) and wait at exec on
  a Gatekeeper assessment queued behind pending dialogs; the fix is the
  Developer Tools setting for the terminal
  (gotchas/amfi-gatekeeper-macho-layout.md).
- Allocation counting is off when nothing reads it: alloc.xo counts
  allocations and their bytes (ALLOCS, ABYTES) only when XO_LEAKCHECK,
  XO_HEAPSTATS, or XO_RTSTATS is set (from the first allocation, so their
  reports are unchanged) or after a budget's first stretch (budget.xo reads
  the bytes); FREES stays counted. heapos.xo counting_off at the start,
  counting_on at a budget's mark. bench/perf on both backends: alloc small
  arm64 0.977, text split llvm 0.983, quote arm64 0.978, and most text and
  alloc rows 0.98 to 0.995.
- The unwinder's frame cache is two way set associative (32 sets of 2):
  direct mapped, two hot frames of fault isolate collided after a layout
  change and missed on every lookup (1.14x); fault defer llvm 0.908.
- selfhost/macho's assembler encodes adc, adcs, sbc, and sbcs: since
  cpu.adc's carry chains (dd3b3e2d) and the C runtime's deletion, every
  darwin/arm64 build of a TLS program failed ("unsupported instruction:
  adcs"). scripts/golden-run.sh runs without coreutils' timeout on macOS.
- rt.static_word's table grows from 64 to 256 words on every backend
  (decision 0237; no cost per access). std claims only words 0 to 63
  until a seed whose SSA builder accepts more (TestStaticWords); words
  12-13 and 44-47, the C runtime's leftovers, are free now (poll.xo's
  event loop record moves to word 43).
- XO_NOLIBC=1 (decision 0230's Xo C library): the 68 cabi_libc.xo
  exports nothing calls in such a build are deleted with the libc*.xo
  helpers only they used (736 lines; found from the arm64 Linux assembly
  of every golden, the C runtime's undefined symbols, and the mem*
  calls code generation makes, then run in Docker on linux/arm64 and
  linux/amd64). New std/native/llrt/libcmath.xo: trunc, floor, ceil,
  round and fmod in Xo by the IEEE 754 bits (fmod: musl's exact
  algorithm), the calls LLVM makes for Float's rounding on x86-64
  without SSE4.1 and for `%` of Floats on every target, which no XO_NOLIBC
  build linked before (golden float_libm).
- std/llrt/xo_rt.c is deleted (decision 0234): seed 0.16.0's driver
  compiles no C runtime, so the empty file kept for the 0.15.0 seed goes.
  std/llrt holds only the C tests (testdata).
  With it go the prebuilt runtime packs (decision 0157, superseded):
  `xo rtpack` and `xo dev rtpack`, the runtime object cache, the pack
  lookups of --ld=macho and the ELF linker, the pack part of the binary
  cache keys, and release.sh's pack builds (and its zig requirement).
- Env.only on Windows: the lists admit variable names without ASCII case,
  as Windows (and Go's os) compares them, in both backends (prelude.xo
  env_admits, std/rt attenuate.go): `only(["path"]).get("PATH")` and the
  `Path` Windows sets under `only(["PATH"])` were refused. Spec std.md 3.5;
  golden internal/llvm/testdata/windows/env_case, passing under Wine with
  Box64.
- Windows faults: unwind.xo win_raise compares the frame's own stack
  pointer with the fault boundary (it compared its caller's after
  RtlVirtualUnwind and stopped before main's or a task body's cleanups and
  catches). First run of the Windows fault path, under Wine with Box64:
  24 windows/amd64 fault and task goldens pass (10 failed before; two
  http goldens differ only by Box64's library messages on stdout).
- arm64 emitter: the element callbacks (dupp, dropp, sharep) of a struct
  or tuple count its heap leaves in place, reading each from the element
  (selfhost/arm64 rc.xo elem_helper), instead of loading all its words
  for the struct's helper, which saved them again (past 8 words with a
  frame and a stack copy). std's memfs test (a Map of 9 word nodes,
  shared on every operation): 12.27G to 11.42G instructions on arm64.
- bench/perf/tls: server workloads (srv-rsa2048, srv-rsa4096,
  srv-p256): the Xo server's instructions per handshake against Go's
  client; RSA 2048 server handshakes 30% to 33% fewer instructions with
  the bigmod change, 4096 43% to 46%
  (bench/results/rsa-bigmod-2026-10-16.md).
- RSA: bigmod.xo's Montgomery product as a double width product (or a
  dedicated square) and Montgomery's reduction in single pass rows on
  cpu.adc: signatures 32% to 46% fewer instructions, verifications 44%
  to 53%, on both backends (bench/perf/rsa, new;
  bench/results/rsa-bigmod-2026-10-16.md); TestRSADiff against
  crypto/rsa for 1024 to 4096 bit keys.
- arm64: the cpu.adc chains are back on (the emitter's distinct
  registers for spilled operands, 4bf54541), up to 8 pairs an
  instruction: TLS handshakes 7% to 9% fewer instructions on arm64
  (bench/results/tls-perf-2026-10-15.md).
- arm64: each cpu.adc pair is an instruction template of its own again
  (calls.xo ADC_CHAINS off): a chain of up to ten operands could reload
  a fourth spilled operand into x15 over the third, silently; arm64
  handshakes about 10% slower until the emitter serves longer templates
  (gotchas/arm64-template-scratch-reuse.md, internal/arm64
  TestNoSharedScratchReload).
- TLS: a P-256 squaring of 10 products (nistec.xo sqr4p) and X25519 on
  four 64 bit limbs modulo 2^256 - 38 on adc chains (x25519.xo,
  scripts/x25519fe64.py): the X25519 handshake 7.5M to 7.1M instructions
  on LLVM (10.8M to 10.5M on arm64), RSA-2048 8.4M to 7.9M, TLS 1.2 9.1M
  to 8.4M; TestX25519Diff (bench/results/tls-perf-2026-10-15.md steps 13
  and 14).
- cpu.adc and cpu.adc_carry, add with carry in (decision 0231's
  addendum): adcs chains on arm64 and LLVM; P-256's field product sums
  with them, the X25519 handshake with a P-256 chain 8.8M to 7.5M
  instructions on LLVM and 11.5M to 10.8M on arm64
  (bench/results/tls-perf-2026-10-15.md step 12).
- TLS: P-256's field product reduces by shifts (nistec.xo mul4p,
  generated by scripts/nistecmul4p.py) and P-256's point formulas call
  the 4 limb field functions without dispatch: the X25519 handshake
  with a P-256 chain 10.5M to 8.8M instructions on LLVM (11.5M on
  arm64), RSA-2048 10.4M to 9.3M, TLS 1.2 12.1M to 10.4M; TestNistecDiff
  checks every NIST curve against crypto/ecdsa
  (bench/results/tls-perf-2026-10-15.md step 11).

## v0.16.0 (2026-10-16)

- No runtime C (decision 0234): Windows' stack overflow handler is Xo
  (std/native/llrt/entry.xo on_overflow, the cabi.xo export registered
  with AddVectoredExceptionHandler through rt.fn_addr; it flushes
  standard output with flush_try's try lock, writes "fatal error: stack
  overflow" with WriteFile, its count in rt.static_word 61, and ends the
  program with status 2; no allocation). stop.xo's C services record,
  sys_c.xo xo_c_stop_svc and E_OVERFLOW are gone. The driver no longer
  compiles std/llrt/xo_rt.c into a program (link_inputs), xo's own
  linkers no longer take a pack's rt.o, and xo rtpack compiles xo_rt.c
  only if it exists; xo_rt.c is empty and stays only for the 0.15.0
  seed's driver, to be deleted after the next seed. The C tests no
  longer include it. Tested under Wine: internal/llvm/testdata/windows/
  stack_overflow passes for windows/amd64 with Debian's amd64 Wine run by
  Box64 in a native arm64 container (scripts/docker-wine.sh box64, new;
  Rosetta's amd64 emulation cannot run Wine's exception dispatch,
  gotchas/wine-rosetta-no-exceptions.md); windows/arm64 is cross linked
  only.
- Fault speed: std/native/llrt unwind.xo caches each frame's lookup
  (the FDE or compact entry and its rules after the CFA program) by pc,
  64 entries per thread, so a fault unwinding through frames it has seen
  skips read_fde and exec. bench/perf fault (instructions, darwin/arm64):
  defer arm64 1957M to 993M, llvm 1221M to 575M; owned arm64 1128M to
  535M, llvm 705M to 618M; isolate arm64 318M to 187M, llvm 297M to 146M;
  output identical. Against the resweep's pre-zero-C base (arm64 defer
  1.224, owned 1.206, isolate 1.088) about 0.62, 0.57 and 0.64.
- Linux in Docker: compiler-rt's sanitizer runtimes in the image; the
  sanitizer tests (TestSysCTSan, TestGoldenTasks under ThreadSanitizer,
  TestGoldenASan, TestRuntime*, TestDeadlock) run on linux/arm64 with Go
  1.26 and clang 19 (XO_DOCKER_BASE=golang:1.26-trixie, XO_DOCKER_RW=1):
  all pass but fs_ops_edges, whose times, read only mode, and locks a
  directory shared from macOS does not keep. rawpoll.c includes unistd.h.
- Unwinder, x86_64: a landing pad's stack pointer gets the frame's
  DW_CFA_GNU_args_size added (std/native/llrt unwind.xo), as libgcc does:
  a fault through a call whose stack arguments x86_64 LLVM pushed
  (std/cli's command) crashed. Docker linux/amd64 (emulated), all 178
  goldens with the LLVM backend: 175 before, the 3 fault goldens fixed.
  golden-run.sh ends a hung program after XO_GOLDEN_TIMEOUT (600) s.
- The checker treats `File`, `FileLock`, `Child`, and std/internal's
  `SharedLock` as handles (decision 0112 addendum): `==`, `!=`, Map keys,
  Set elements, and `derive Eq` on values holding one are XO0404 on every
  backend. Before, `Result[File, FsErr] == ...` compared by identity on
  the Go backend and stopped at XO1201 natively.
- LLVM backend, linux/arm64: the thread local table is read through
  llvm.threadlocal.address. LLVM had folded its address into callers,
  which kept tpidr_el0 across a park, so a task resumed on another worker
  used the first thread's table and switched to that thread's scheduler
  stack: 19 of 178 goldens crashed in Docker (scopes, channels, net, http,
  timers; an old bug, the 0.14.0 seed's builds too). Docker runs now use
  the host's uid (fs_ops_edges' read-only check fails as root) and
  golden-run.sh keeps a golden's directory name (fs_cwd_path).
- A native test binary's MemFs has every Fs method: `open`, `create`,
  `open_append` (File handles: `read`, `read_line`, `write`, `close`),
  `append`, `copy`, `mode`, `set_mode`, `glob`, `lock`, and `try_lock`
  (a held lock makes another task wait; FileLock `unlock`), with std/rt's
  behaviour and error texts (std/native/testing.xo; the native prelude's
  File and FileLock carry a MemFs number, rt.mem_file and rt.mem_lock;
  selfhost/ssa routes File and FileLock methods in test binaries). No
  XO1201 is left for MemFs. cmd/xo testdata/nogc/same has a test per
  method and testdata/nogc/real real handles under `--real`, each the Go
  backend's report on arm64 and LLVM.
- Runtime C (owner, 2026-10-15): xo_rt.c is Windows' stack overflow
  handler and its services record only. The C tests' setup is a
  constructor in std/llrt/testdata/xcalls.h (XO_RT_NO_MAIN is gone); the
  Winsock, errno and OVERLAPPED_ENTRY asserts are
  std/llrt/testdata/win_consts.c, compiled for windows/amd64 and arm64
  by internal/llvm TestWinConsts with the Windows cross toolchain; the
  Windows headers but windows.h and the #pragma comment(lib) lines are
  gone, and the driver passes the import libraries (kernel32, ws2_32,
  bcrypt, synchronization, ntdll, shell32, crypt32) on a Windows link.
- LLVM backend: the runtime's slow paths (the pool lock's, the futex
  wake, the heap's reserve and push, budget, mutex, stdio) are noinline
  and cold, and a test block's function is noinline, so neither takes
  the registers of a caller's hot loop: testworld rand against
  pre-zero-C main 1.081 to 1.028, atomic get 1.058 to 0.996, the rest of
  bench/perf within noise (bench/results/llvm-rand-atomic-2026-10-16.md).
- `xo test --no-gc` runs its batches as parallel processes: chunks of
  whole tests (a property test's cases together, one module directory
  each), XO_TEST_JOBS at once, else one per physical core; the report is
  the sequential one (226 comparisons). nogc/prop's fixture 0.46 s to
  0.26 s warm on 12 cores. The Go tests give the xo they run
  XO_TEST_JOBS=2 (internal/xotool TestJobsEnv); the run cache's key
  leaves XO_TEST_JOBS out (decision 0235).
- `xo test --no-gc`: the time limit's watchdog no longer polls (a
  select on the end of the run's output and `after limit`): the 20 ms
  poll made each test process and shrinking replay up to 20 ms slower,
  nogc/prop's fixture 0.92 s to 20.6 s warm, now back under 0.5 s;
  TestNoGCShrinkOverhead guards it (gotchas/polling-watchdog-scope-wait.md).
- `xo test --timeout=D`: the real time each test, property case, and
  shrinking replay may take (default 60s, the Go backend's limit; 0 for
  none, also on the Go backend). Natively a test past it fails with the
  Go backend's message and its log records, its process is killed, and
  the next test runs (decision 0235, spec core 9.2; TestNoGCTimeout).
  The native harness now reads each test process's streams as they come.
- `xo test --no-gc` shrinks a failing property test's input over a
  pipe: one test binary serves the replays (XO_TEST_SERVE), a case not
  smaller than the best skips its body without ending it, and only an
  improving replay starts a new one; nogc/prop's fixture 2.4 s to 0.9 s
  warm, reports unchanged (decision 0235,
  bench/results/xo-test-batched-2026-10-15.md).
- XO_NOLIBC=1: the backends' process entry ran in Docker (linux/arm64
  native, linux/amd64 emulated: hello and five goldens, cross linked on
  the Mac), so std/llrt/xo_nolibc.c's C entry (_start, xo_nolibc_start,
  nl_run) and XO_NOLIBC_C_START are deleted, and with the data symbols
  already the emitters' (decision 0234) the whole file goes: an
  XO_NOLIBC build has no C beyond xo_rt.c. The entry stubs no longer
  store environ and the standard streams (cabi_nolibc.xo nl_start does).
  New scripts/docker-linux.sh (a command in a Debian container with
  clang and lld, either architecture) and scripts/golden-run.sh (a built
  golden program against its want.txt).
- The test binary cache (XO_BIN_CACHE, `<user cache>/xo/testbin`)
  prunes itself to 4 GiB (XO_BIN_CACHE_MAX bytes or XO_CACHE_MAX_GB),
  least recently used first, at most every 2 minutes, keeping only
  entries used in the last 10 minutes (it had grown to 12 GB because
  every entry was younger than the two hour keep of decision 0223);
  selfhost/prune's Policy gains `keep` and mark_used_within.
- Native test binaries' MemFs has symbolic links: `symlink` and
  `read_link`, and `stat`, `exists`, `read`, and `read_text` follow a
  link as the Go backend's MemFs does (std/native/testing.xo). selfhost/check's
  tests build and pass on arm64 and LLVM with the Go backend's report
  (they stopped at XO1201 before); cmd/xo TestNoGCTests compares them,
  and testdata/nogc/same has a symbolic link test.
- Decision 0234, step 2 (after seed 0.15.0): `main` is Xo
  (std/native/llrt/cabi_c.xo, exported under its C name): entry.xo init
  does what xo_rt.c's main and fault_init did (the main heap record,
  fault.xo and ctx.xo, the event loop's record, stop.xo with the C's
  services record through sys_c.xo xo_c_stop_svc), then entry.xo main
  with rt.sym_addr("xo_entry"). xo_rt.c keeps Windows' on_overflow and
  its services record, the Windows headers and asserts, and the C
  tests' constructor (cabi.xo rt_init); cabi.xo's heap_start, rt_start,
  poll_svc, stop_init and entry_main exports and XO_RT_TEST_THREADS are
  gone. Runtime C 343 to 262 lines.
- `xo test --no-gc` starts each test binary directly (os.proc's cmd
  with the directory and environment) instead of through `sh -c 'cd
  ... && exec env ...'`: about 7 ms less per run; nogc/prop's fixture
  5.7 s to 2.4 s, selfhost/lexer with XO_TEST_BATCH=0 4.1 s to 2.0 s;
  reports unchanged (428 old against new comparisons)
  (bench/results/xo-test-batched-2026-10-15.md).
- `xo test` on the native backends keeps a run cache (decision 0236
  item 3, selfhost/xo testcache.xo): with nothing changed (every std
  file, each module directory, xo.mod and xo.lock up the tree, xo
  itself, the toolchain, XO_ variables), the stored test binary and test
  list run without a check or build. examples/notes-service warm: arm64
  4.0 s to 1.5 s, LLVM 6.4 s to 2.6 s; selfhost/prune 1.1 s to 0.1 s.

## v0.15.0 (2026-10-15)

- `xo test --no-gc` runs tests and property cases in batches, many per
  process (decision 0235, XO_TEST_BATCH): the test binary's main loops
  over the test world's next run and resets the test world between
  runs, and a run the process does not survive runs again alone, so
  reports are unchanged (both modes compared byte for byte over the xo
  unit tests, cmd/xo nogc fixtures, notes-service, the testing goldens
  and bench/xo's tests, on arm64 and LLVM). selfhost/lexer's warm `xo
  test` 4.65 s to 1.24 s (614 processes to 1); plain test packages 4 to
  7 percent faster (bench/results/xo-test-batched-2026-10-15.md).
  XO_TEST_BATCH=0 restores one process per test and per case.
- `xo test` (decision 0236): the LLVM backend builds test binaries at
  -O0 with no LTO unless `XO_LLVM_OPT` names a level, and test binaries
  are cached in the user cache's xo/testbin when `XO_BIN_CACHE` is unset
  (`off` turns it off). examples/notes-service on LLVM: 42.8 s to
  11.9 s cold, 43.2 s to 6.4 s when nothing changed
  (bench/results/xo-test-time-2026-10-15.md).
- Decision 0234, step 1: std/native/llrt/cabi_c.xo exports under exact
  C names in every native program (for `main`, step 2 after seed
  0.15.0); rt.sym_addr("name") gives a C level symbol's address
  (xo_entry, a C function: adrp/add or a GOT load on arm64, a declared
  `@name` on LLVM); an XO_NOLIBC build's environ, stdin, stdout, and
  stderr are defined by the emitters and set by cabi_nolibc.xo nl_start
  (xo_nolibc.c no longer defines them); the XO_NOLIBC printf family
  (four C shells, cabi_libc.xo vsnprintf and vfprintf, libcio.xo's
  formatter) is deleted, as no C of such a build calls it.
- Compiler speed: the compiler's identity for the back-end caches (the
  SHA-256 of the 54 MB xo executable, computed by three phases on every
  build) is memoized in <backend cache>/selfid/ under the hash of the
  executable's path, size, and modified time (selfhost/xo bcache.xo
  self_id). With the add_landings fix, a warm arm64 `xo test` of
  examples/notes-service went from 3.8 s to 2.3 s (insert_rc about 390 to
  280 ms, fn_keys 210 to 107 ms).
- Compiler speed: the SSA pass add_landings fills the rest of a split
  block once, when it reaches it, instead of copying the block's tail at
  every operation that can fault (quadratic in a block's operations):
  examples/notes-service's arm64 test build spent 1,407 ms in it on every
  run, warm or cold, now 32 ms; the generated code is byte identical
  (notes-service, conc_scopes, json_text).
- XO_NOLIBC=1 (Linux, no C library): the process entry is emitted by
  the backends (selfhost/ssa ir.xo entry_stub_arm64 and
  entry_stub_amd64, through the arm64 emitter's assembly and the LLVM
  emitter's module asm, first split module only): _start records the
  initial stack in Xo, stores environ and the standard streams, sets
  tpidr_el0 (arm64), switches to main's 1 GiB stack, and calls
  main(argc, argv, envp), then exit. std/llrt/xo_nolibc.c's C entry
  stays behind XO_NOLIBC_C_START=1 until CI has run the stubs. Also: the
  nolibc flags follow the target architecture (a linux/amd64 LLVM cross
  build from an arm64 Mac took arm64's), and a weak platform call of a
  name the module exports (__errno_location) no longer declares it a
  second time. Cross linked on the Mac for linux/arm64 and linux/amd64
  (hello and five goldens); UNTESTED on linux.
- LLVM builds of one module pick their LTO by optimization level:
  none at `-O0`, full otherwise, `XO_LLVM_LTO=full|thin|none` to
  choose. The LLVM self build of selfhost/xo at O0 takes 129 s instead
  of 1,871 s; O2 keeps full LTO (thin and none lose run time,
  bench/results/llvm-single-lto-2026-10-15.md).
- arm64 emitter: Int operations on constants are folded again after
  inlining (selfhost/arm64 inline.xo fold_consts), so a helper's
  parameter that is a constant at the call (a shift or rotation by
  64 - n) no longer leaves a run-time subtraction whose result is
  hoisted and spilled; the whole bench/perf set on arm64: 14 workloads
  faster (up to 1.6%), none slower beyond noise. Counting one-block
  callees as no block was measured and rejected (41 workloads slower);
  bench/results/arm64-inline-2026-10-15.md, and
  gotchas/arm64-inline-one-level.md corrected (nested inlining works;
  the block limit is what kept such helpers calls).
- Native runtime: xo_rt.c keeps only what is C by design (244 lines,
  with xo_nolibc.c 372 lines of runtime C): the C tests' types,
  placeholders, ev_start and XO_NORETURN moved to
  std/llrt/testdata/xrec.h, and Windows' _setmode calls on the
  standard streams are deleted (Xo writes and reads them with
  WriteFile and ReadFile on their handles, and opens files with
  _O_BINARY, so the C runtime's text mode never applies; UNTESTED on
  windows). The zero-C audit lists the end state and why each piece
  stays.
- Native runtime (after seed 0.14.0): the C only the 0.13.0 seed's code
  called is deleted: xo_heap_large, xo_heap_large_resize and
  xo_heap_release (libcmem.xo's exports), xo_sched_run_task (cabi.xo
  fiber_run_task), xo_flush and xo_set_grace (cabi.xo flush and
  stop_set_grace), xo_rl_copy and xo_rl_grow (obj.xo rl_copy_n and
  rl_grow_n), and the weak definitions of the immortal placeholders
  (every program defines them). The C tests call obj.xo's exports
  through testdata/xcalls.h.

## v0.14.0 (2026-10-15)

- ML-KEM and SHA-3 (std/native/llrt mlkem.xo, sha3.xo): Keccak in locals
  in Go's in-place form, wrapping field arithmetic, in-place sums of
  products, constant tables read once, lane-wide squeezes. ML-KEM-768
  per TLS handshake: arm64 4.66M to 1.64M instructions, llvm 1.90M to
  1.31M (bench/results/tls-perf-2026-10-15.md); outputs unchanged.
- Native runtime (decision 0233 step 2, the last services): rt.sched_rt
  and xo_rt.c's xo_sched_rt are gone (the empty list a canceled
  operation returns is a `[]` in tasks.xo; op 16 had no caller left).
  entry.xo starts the poller, installs the signal or console handler,
  frees the constants, reads the statistics and sets the heap's mid_max
  itself (rt.fn_addr of cabi.xo's exports, heapos.xo), so the C's
  stop_svc keeps only Windows' on_overflow, and fault_init makes the
  event loop's record. xo_rt.c 348 lines.
- Native emitters, before the 0.14.0 seed (zero-C inventory's emitter
  items): rt.flush and rt.set_grace call cabi.xo's flush and
  stop_set_grace; the LLVM emitter calls obj.xo's rl_copy_n and rl_grow_n
  exports for `reuse` and a full list's growth (no C level, as arm64);
  every program defines the immortal placeholders xo_empty_list and
  xo_zero_handle (arm64 end_data, LLVM globals). xo_rt.c keeps weak
  placeholders and the xo_flush, xo_set_grace, xo_rl_copy and xo_rl_grow
  forwarders for seed 0.13.0's code (delete after 0.14.0), and loses the
  dead Windows xo_personality handler, the unused sanitizer macros and
  XO_ATOMIC_V; the C tests' helpers (rc_*, xo_chunks_now, ev_poke, the
  listener and connection views) moved to testdata/xrec.h.
- Native runtime (decision 0233): a test binary's main starts the test
  world itself (the native prelude's llrt_tw_start, which
  selfhost/ssa testmode.xo calls first), and twrun.xo start puts
  cabi_tw.xo's tw_kick in the test world's record (twflags.xo TW_KICK)
  for pool.xo's clock move, so the C's weak xo_x_tw_start, tw_kick and
  tw_sleep, rt.sched_rt op 2, the services record's word 11, cabi_tw.xo's
  tw_start and tw_sleep, and the dead weak stubs of the network's free
  functions are gone. xo_rt.c's comments are cut to what is still C
  (the runtime they described is Xo), and its includes to what
  xo_nolibc.c needs (the C tests include their own); 1052 to 610 lines
  of std/llrt C.
- Checker: XO0608, a function name two C ABI export modules of the
  native std (std/native/llrt/cabi*.xo, not cabi_libc) both define,
  which would be one symbol xo_x_<name>; reported at check time with
  the other definition as a note, where the assembler or linker failed
  before (gotchas/duplicate-cabi-export-name.md).
- The runtime's start glue leaves the C (decision 0233 step 2): cabi.xo rt_start starts fault.xo and ctx.xo (ThreadSanitizer is found by sanhook.xo, the second personality routine is kept in ctx.xo's SV_PERS_OLD), and cabi.xo fault_raise_msg raises, so xo_rt.c's ctx_init and fault_raise_msg are gone and fault_init is three lines.
- Native runtime (decision 0233): optional features register their own
  end functions when they start (std/native/llrt/atexit.xo): tzhost.xo
  keep registers cabi_time.xo's tz_free, hserve.xo, hclient.xo and
  tlsio.xo register cabi_http.xo's streams_free, twrun.xo start
  registers cabi_tw.xo's tw_end, and entry.xo calls what is registered
  at exit. The C's weak stand-ins of streams_free and tw_end, the
  services record's tz_free word, C main's address passing, and with
  them xo_http.c and xo_std.c (only includes and comments left) are
  deleted; -DXO_TIME selects nothing now, so the runtime pack is format
  5 with one variant (rt.o) and the driver no longer passes the flag.
  The test world's start (services word 11) stays a weak C stand-in
  until the test binary's entry starts it.
- Native runtime (zero-C inventory rank 13): xo_rt.c keeps no copy of
  the task runtime's record layouts: the context, park, node, lock, wait
  list and queue entries, task, budget, channel and select structs and
  their layout asserts are gone (the records are pool.xo's, ctx.xo's,
  tasks.xo's, chan.xo's, selects.xo's and budget.xo's), and raising a
  fault is cabi.xo's fault_raise_cur (the C passes the personality
  routines' addresses); ctx(), cur_get and the C lock helpers are gone.
  The C tests see the records through testdata/xrec.h.
- Native runtime (decision 0233 step 2): Windows' console handler
  (Ctrl-C, Ctrl-Break, closing the console, shutdown) is poll.xo
  on_console (cabi.xo on_console) instead of xo_rt.c's, which goes with
  the C's pointer to the event loop's record. on_overflow stays C by
  design (it runs on the overflowed stack's small reserve). UNTESTED on
  windows; cross linked for windows/amd64 and arm64.
- The heap's last C leaves (zero-C rank 8, decision 0233 step 2): heapos.xo makes the main heap record and the central lists, cabi.xo heap_start and heap_threads replace obj_heap_init and xo_rt_threads_begin, so main_heap, the xo_heap type and its asserts, heap(), heap_slow, hw_slow_c, xo_oom and rt.sched_rt op 20 are gone.
- Native runtime (zero-C inventory rank 10): the runtime's records
  (rt.heap_large, its resize, rt.heap_release) come from libcmem.xo's
  allocator on every build, through a cache per thread, not from the C
  library's malloc; libcmem.xo maps through heapos.xo and locks through
  pool.xo, so it runs on Linux, macOS and Windows. The emitters call
  cabi.xo's exports; xo_rt.c's xo_heap_large and the rest forward for
  seed 0.12.0's code. bench/perf/conc on the Mac, 21 interleaved runs
  (median ms, main against this): spawn 74.1/68.3 LLVM, 70.5/76.9 arm64;
  pmap 92.7/93.1, 73.6/73.2; fanout 29.2/29.5, 30.4/32.9; pingpong
  41.5/46.1, 43.7/46.2 (minimums 33.1/36.4, 40.0/39.3): noise but for
  pingpong's medians, to measure again on a quiet machine. Without the
  per-thread cache pmap took 1.54 times as long (one lock).
- Native runtime (decision 0233 step 2, entry; zero-C inventory ranks 9
  and 15): main's program is entry.xo main (the start, main's threads,
  the end: flush, the stop record's end, statistics, the leak check),
  and C main keeps only the heap's and the faults' setup, Windows'
  binary streams, and one call of cabi.xo's entry_main. run_main is
  entry.xo run_main (cabi.xo's export is main's thread function), and a
  task's entry call is tasks.xo run_entry: both set the unwinding's
  boundary with rt.frame_addr, so xo_rt.c's run_main, run_entry and
  rt.sched_rt op 29 are gone. The weak stand-ins of cabi_http.xo's
  streams_free and cabi_tw.xo's tw_end stay in C (only some programs
  carry the exports): C main passes their addresses to entry_main.
- Native runtime (decision 0233 step 2, poll.xo's services): the park
  wait (cabi.xo poll_park_wait through rt.fn_addr), a context's park
  offset (ctx.xo C_PARK) and the poller thread's start
  (rt.fn_addr("poll_thread")) are Xo; xo_rt.c's pdsvc_wait, park_wait_n
  and pd_svc go (poll.xo's services record is gone: static word 44 is
  unused), with cabi.xo's park_wait_n export.
- Native runtime (zero-C inventory rank 11): the event loop's record is
  made and owned by poll.xo (static word 45); xo_rt.c's ev, xo_pd and
  xo_timer structs, the AFD types and their layout asserts are gone
  (the C keeps a pointer for its signal handlers). The C tests evloop.c
  and rawpoll.c treat descriptors as opaque (testdata/xcalls.h).
- Windows faults (zero-C inventory rank 14, the Windows part): the C
  fault_raise no longer captures a CONTEXT; unwind.xo win_raise captures
  its own (RtlCaptureContext through sys_windows.xo) and walks from
  there, three frames more per raise. UNTESTED on windows.
- Native runtime (decision 0233 step 2, stop and signals): stop.xo arms
  and disarms the grace timer, makes and closes task.stopping's channel
  and names the timer's function through rt.fn_addr of cabi.xo's
  exports (poll_timer_add, poll_timer_del, chan_close, the new
  stop_chan_new, stop_cancel) instead of the C's services record; SIGINT
  and SIGTERM's handler is poll.xo on_signal (cabi.xo on_signal: errno
  kept on macOS, no allocation); task.await runs a claimed task through
  tasks.xo run_claimed directly. xo_rt.c's pdsvc_tadd, pdsvc_tdel,
  stopsvc_chan, stopsvc_close, stop_grace_fire and on_signal go;
  stop_svc keeps only the entry's words (88 on).
- The worker and fiber records, the fiber cache record and the runtime statistics leave the C (decision 0233 step 2, zero-C rank 7): rtstats.xo keeps the statistics (static word 15), ctx.xo makes the fiber cache record, pool.xo sets the statistics hooks itself and reaches oom, deadlock, run_claimed and fiber_map_failed through rt.fn_addr, and rt.sched_run_task calls cabi.xo's fiber_run_task.
- ctx.xo's services record is Xo (decision 0233 step 2): ctx.xo init makes it, and every handle constructor names its free function with rt.fn_addr, so the C record, its initializer, asserts, free function declarations, pool_rec and the weak HTTP and network free stand-ins are gone.
- Native runtime (after seed 0.13.0-d770aa15): the C forwarders only
  older compilers' code called are deleted, std/llrt 2325 to 1967
  lines: the fault raisers and fault_raise, continue, take, msg, loc,
  detail (and xo_http.c's xo_fault_at), string equality and order, the
  number text builders, the entries batches N1 to N3 (scope deadlines,
  stop requests, task.stopping, real-time sections, the network, the
  clock and cancellation checks) with their helpers and the network's
  weak declarations, and the xo_personality forwarder off Windows (the
  unwinder gets xo_x_personality twice there). cabi_net.xo's
  nc_listener_addr and nc_conn_read, which only those forwarders
  called, go too. The C tests call the exports through
  std/llrt/testdata/xcalls.h.
- Native runtime (the event loop): poll.xo checks a context's
  cancellation (budget.xo canceled), signals a park (pool.xo
  park_signal, released for ThreadSanitizer first) and runs a signal's
  shutdown step (stop.xo signal) itself instead of through the C's
  services record; xo_rt.c's pdsvc_canceled, poll_signal_cb,
  poll_stop_cb, stop_signal and park_signal, and cabi.xo's park_signal
  export, go.

## v0.13.0 (2026-10-15)

- Native runtime (two phase shutdown): stop.xo cancels main's root
  (pool.xo node_cancel), reads the timers' clock and makes the third
  signal's exit (stdio.xo flush, process.xo os_exit(130)) itself instead
  of through the C's services record; xo_rt.c's stopsvc_cancel,
  stopsvc_exit, stopsvc_now, tnow and node_cancel, and cabi.xo's
  node_cancel export, go. Services words 2, 7 and 8 are unused.
- Faults on x86_64 Linux and macOS unwind in Xo (decision 0221 stage
  2): unwind.xo reads x86_64's DWARF registers and macOS's x86_64
  compact unwind, the LLVM emitter writes x86_64 save and resume
  trampolines and names xo_x_personality everywhere, and xo_rt.c's
  libgcc forced unwind and C personality are deleted. The LLVM backend
  cross builds darwin/amd64 on Apple silicon and linux/amd64 from macOS
  with XO_LINUXSYSROOT. UNTESTED on linux/amd64 and darwin/amd64 (the
  fault goldens compile and link for both).
- Native backends (decision 0233, step 1): rt.fn_addr("name"), the
  address of the C ABI export xo_x_<name> as a word, and rt.frame_addr,
  the calling function's frame address (its frame kept, never inlined),
  for std/native only, on arm64 and LLVM (a fault when run on wasm).
  Nothing xo's own build reaches uses them yet, so seed 0.12.0 still
  builds xo; the services records, callbacks, signal handlers and entry
  move onto them after seed 0.13.0. Golden rt_addrs and codegen test
  fnaddr.
- The C allocator entries (xo_alloc, xo_free, xo_resize, alloc_in, free_in, alloc_mt, free_mt, alloc_usable, hw, solo_heap) are gone (zero-C inventory rank 8, first part): the C's strings and lists come from obj.xo's exports, and the C tests allocate through them (xcalls.h t_alloc and friends).
- The C handle code (h_init, h_retain, h_release, h_free, rt_defer, rc_dec_shared) is gone (zero-C inventory rank 5): stop.xo retains and releases its stopping channel itself, and the C tests free through obj.xo's exports.
- Native runtime: sanitizer builds map the heap through the C library's
  mmap (heapos.xo over sanhook.xo heap_map, decided at run time with
  rt.sym_present, as the fiber stacks are), so ThreadSanitizer and
  AddressSanitizer see the heap. xo_rt.c's heap_libc switch never took
  effect (gotchas/c-macro-tested-before-defined.md) and is deleted with
  heapos.xo's W_LIBC arm and its calls of rt.sched_rt ops 11 and 12,
  which the C no longer had. TestSysCTSan checks a ThreadSanitizer
  build's heap mapping.
- Native runtime (zero-C B32 part 5): main's 1 GiB thread is started
  and joined from Xo (pool.xo thread_run: pthreads on Linux and macOS,
  CreateThread on Windows); run_main stays C as the fault boundary.
  std/llrt/xo_win.c is deleted: its Windows headers and Winsock asserts
  are in xo_rt.c's _WIN32 block. UNTESTED on windows (the 17 http, net,
  fs, proc and stdin goldens cross link for both architectures).
- Native runtime (xo_rt.c inventory rank 1 and its dead code): the C
  record types of a scope, a Mutex and an Atomic, which no C read, are
  opaque declarations, and their layout asserts are gone (tasks.xo,
  mutex.xo and atomic_new's constants are the layouts); deadline(),
  pd_wait, and the declarations and weak stubs of xo_x_net_peername and
  xo_x_net_ntop, which nothing called, are deleted with cabi_net.xo's
  net_peername, net_ntop, net_read and net_send. xo_rt.c 2902 to 2816
  lines. The C test tasks.c reads those records at Xo's offsets.
- Native runtime: xo_bytes.c is deleted. Its xo_fault_bytes_index had
  no caller: the arm64 emitter's Bytes index check goes through
  isel.xo fault_entry to cabi.xo's fault_raise_bytes_index export, and
  LLVM calls that export directly, in this compiler and in seed 0.12.0
  alike.
- The test world's record (on, the virtual clock, in_main, the effects made real) moved from the C runtime into twflags.xo (zero-C inventory rank 4): rt.sched_rt op 30 and the record's C readers are gone.
- Windows event loop (zero-C B22's Windows pass, B32 part 4): the
  poller's start (completion port and AFD device, or the WSAPoll
  fallback's socket pair), a socket's registration, close and shutdown,
  the poke, and the WSAPoll loop are Xo (poll.xo; the socket pair is
  sock.xo loopback_pair). xo_rt.c loses about 310 lines and xo_win.c's
  socket shims go (176 lines left). UNTESTED on windows (the 16 http,
  net, fs, proc and stdin goldens cross link for both architectures).
- Native runtime: a started command's record is made in Xo (proc.xo
  spawn through tasks.new_handle, freed by cabi_proc.xo proc_child_drop
  through the services record's SV_PROC_CHILD_FREE); rt.proc_child_new
  is gone, so xo_proc.c's xo_proc_child_new and child_free_x have no
  caller left.
- Native runtime (zero-C small files): xo_proc.c is deleted (its
  xo_proc_child_new lost its last caller with proc.xo's own child
  records), and the Str results of `use c` adapters come from cabi.xo's
  new cffi_str export instead of xo_std.c's xo_cffi_str, so xo_std.c
  loses its helpers too (crypto_ref.c, the test, keeps its own byte
  buffer) and cabi.xo's utf8_encode export goes with them. With
  xo_proc.c went -DXO_PROC, the last flag link.xo io_flags (and xotool
  IOFlags) detected, so both are deleted, and the runtime pack is format
  4 with 2 variants (with and without -DXO_TIME).
- Native backends (generated-code entries): faults (raise, continue,
  take, msg, loc, detail, at) through fault.xo's exports, and a number's
  text (`a + "${n}"`, `"${n}"` for Int and Float) through obj.xo's and
  cabi.xo's, on both backends; the LLVM module head drops the
  declarations of the C fault raisers and number builders. The C entries
  stay for seed 0.12.0's code.
- Build: the prebuilt runtime pack is format 3, with 4 variants (the
  subsets of -DXO_TIME and -DXO_PROC) instead of 16; -DXO_FS and
  -DXO_STDIN, which select nothing since xo_fs.c and xo_stdin.c went,
  are gone from selfhost/xo rt.xo, rtpack.xo and io_flags (and xotool
  IOFlags). The emitters' comments no longer say deleted C entries stay.
  xo_rt.c drops 13 declarations of Xo exports nothing in C calls.
- Native backends (generated-code entries): string equality and order
  are obj.xo's str_eq and str_cmp (rt.mem_cmp) called through their
  exports on both backends; xo_str_eq and xo_str_cmp stay for code of
  the 0.12.0 seed.
- Windows runtime (zero-C B32 part 3): with Mbed TLS gone, xo_win.c's
  shims only its threading and xo_tls.c used (pthread mutexes, condition
  variables, pthread_once, localtime_r) are deleted; xo_win.c is at 331
  lines. UNTESTED on windows (the 15 http, net, fs, proc and stdin
  goldens cross link for both architectures on the Mac).
- Native backends (generated-code entries N1): task.with_timeout's
  deadline and check, proc stop requests and task.stopping, real-time
  section enter and exit, and a connection's write and close and a
  listener's close call their Xo exports (ssa/exports.xo, shared by
  arm64 and LLVM) instead of xo_rt.c's forwarders, which stay for code
  of earlier compilers and can go after the next seed.
- Native backends (generated-code entries N2): Net.listen and dial,
  Listener.accept and addr, Conn.read, and the NetErr's status and
  message call cabi_net.xo's exports (addr, read and the message build
  their List[Str] in netconn.xo; the emitters turn a 0 handle or list
  into the zero handle or empty list) instead of xo_rt.c's forwarders.
  The dead xo_net_dial_timeout and its export (xo_http.c's client, gone
  with the C TLS) are deleted.
- Native backends (generated-code entries N3): rt.clock_now (the test
  world's virtual clock), clock.sleep and sleep_or_cancel, a select's
  `after` arm and task.is_canceled call cabi.xo's exports (over poll.xo
  wall_now, selects.xo after, tasks.xo is_canceled and twrun.xo's
  sleep record) instead of xo_rt.c's forwarders. With N1 and N2, 184
  lines of xo_rt.c can go after the next seed.
- Native runtime (zero-C audit item B06): the last fault entries of
  generated code are Xo exports (cabi.xo fault_raise, fault_continue,
  fault_take, fault_msg, fault_loc, fault_detail over fault.xo); the C
  xo_fault_raise, xo_fault_continue, xo_fault_take, xo_fault_msg,
  xo_fault_loc and xo_fault_detail forward to them for code from seed
  0.12.0 and older. The unwind itself (fault_raise, the Windows context
  capture and the libgcc path of x86_64 with a C library) stays in C.
- Native runtime (zero-C audit end pass, after seed 0.12.0-26641183):
  the C entries no generated code of 0.12.0 or later calls are
  deleted, 4486 to 3832 lines of std/llrt C. Gone: xo_rt.c's
  forwarders of channels, select, Mutex, Atomic.new, tasks, scopes,
  shields, the program's group, budgets, xo_tick, xo_unwinding,
  xo_fault_rethrow, xo_landing, xo_net_dial_timeout, the
  heap's platform calls (heap_big, heap_grow, heap_lock), the counted
  objects' entries (rc_alloc, rc_free, rc_defer, rc_inc, rc_dec,
  rc_claim, rc_mark, rs_concat, rl_new, rl_new_n, rl_share, rl_free,
  h_free, h_zero, rl_empty, rt_live) and decision 0232's seed shims
  (xo_sched_hook, xo_sym_present, the weak sanitizer, pthread, mmap
  and errno names); xo_bytes.c's builders, slices, const_once, the
  Float32 conversions and the -DXO_INTS_C intrinsics; xo_std.c's
  str_slice, str_repeat, rs_append; xo_http.c's xo_any_new and
  xo_any_get; all of xo_fs.c and xo_sys.c, with
  -DXO_FS and -DXO_INTS_C in the drivers (link.xo io_flags, xotool
  IOFlags). The C tests that play generated code call the Xo exports
  through std/llrt/testdata/xcalls.h. xo_set_grace stays: the SSA
  builders still lower Proc.set_grace to it, which no golden reached
  until the new proc_set_grace golden (every backend).
- Mbed TLS and fiat-crypto removed (owner approval 2026-10-15; decision
  0202 supersedes 0105 and 0134): third_party/ (Mbed TLS 4.1.1 and
  fiat-crypto, 9 MB), their vendor scripts, std/llrt/xo_tls.c and
  xo_http.c's TLS section, std/native/llrt tlsio_c.xo, tlssrv_c.xo,
  cabi_tls.xo and tlscert.xo's Mbed parts, rthttp.xo's TLS declarations,
  the build glue (selfhost/xo tls.xo: needs_tls, the library's build and
  cache; the link's tls flags; rtpack's libxotls.a and TLS variants, pack
  format 2 with 16 variants; internal/xotool tls.go), the
  `<user cache>/xo/mbedtls` cache, $XO_TLS_CACHE, `xo rtpack --ar`, and
  TestTLSLeaks (Mbed's own allocations). `XO_LLRT_C=tlsio` and `tlssrv`
  now fail as unknown C paths; XO_NOLIBC builds take TLS programs. Needs
  a seed of 0.12.0 or later: the 0.11.0 seed cannot build xo from these
  sources (gotchas/seed-0.11-links-frameworks-only-for-mbed.md).

## v0.12.0 (2026-10-15)

- LLVM backend: the module head no longer declares the C entries
  generated code stopped calling in the entries batches E1 to E3
  (xo_rc_alloc, rc_free, rc_defer, rs_concat, rl_new, rl_new_n,
  rl_empty, rl_share, rl_free, h_free), so their C forwarders can go
  once a seed built from this exists.
- Native backends (generated-code entries E3): the empty list and the
  unwinding placeholders are the addresses of xo_rt.c's xo_empty_list
  and xo_zero_handle in generated code, not calls (xo_rl_empty and
  xo_h_zero stay for code of earlier compilers); alloc small 0.98 on
  arm64, nothing slower.
- Native runtime (zero-C audit item B31, part 20, decision 0202): the
  Xo HTTPS server takes Go 1.26's groups (SecP256r1MLKEM768,
  SecP384r1MLKEM1024 and P-521 next to X25519MLKEM768, X25519, P-256
  and P-384), chosen as Go's server chooses: post-quantum first, then
  a group with a key share. ECDSA P-521 certificates work on TLS 1.3
  (0x0603) and 1.2, and P-224 on TLS 1.2. The interop matrix checks
  them against Go's clients.
- Windows standard input (zero-C B32 part 2): the pump that joins a pipe
  or the console to a loopback socket is Xo (stdin.xo); xo_stdin.c is
  deleted and xo_win.c is at 395 lines. UNTESTED on windows (the 15
  http, net, fs, proc, and stdin goldens cross link for both
  architectures).
- Windows runtime (zero-C B32 part 1): xo_win.c 914 to 484 lines, the
  shims nothing reached deleted; the UTF-8 environment built in Xo
  (process.xo win_env). Windows cross builds now link on the Mac
  (toolchain.md). UNTESTED on windows.
- Native backends (generated-code entries E2): both backends allocate
  and free strings, boxes, and closure environments, and free handles,
  through obj.xo's exports (xo_x_obj_rc_alloc, rc_free, h_free) instead
  of the C entries, which stay for code of earlier compilers. arm64 at or
  under the step before; LLVM string heavy text 1.02
  (bench/results/generated-entries-2026-10-15.md).
- Fix: `xo test --no-gc` hung on tests that sleep under the virtual
  clock since B22 remnants batch 2 (0e1771fd): poll.xo read the virtual
  clock at a word index where its constant was a byte offset
  (gotchas/slot-atomics-index-words.md).
- arm64 builds say so when the inlined module does not verify (they go
  on without inlining, slower) instead of falling back silently, and
  fail with XO_INLINE_STRICT=1, which the Go tests set.
- Native runtime performance: a task's run reuses its thread's spare
  context (thread local word 13) instead of a heap block per run
  (tasks.xo run_claimed): ctx spawn 0.98 and 0.96, conc spawn 0.97 and
  0.99 of the step before (arm64, llvm). A new repository test checks
  that no two runtime modules use one thread local word
  (TestThreadLocalWordOwners; the first try collided with sysio.xo's
  word 12).
- AES-GCM: GHASH with the CPU's multiply as a loop over H's words (no
  Gcm passed per block). AES-128-GCM on LLVM 14.1M instructions a MiB
  (Mbed 14.0M; TLS 1.3 13.4M against 13.9M), on arm64 17.7M.
- AES-GCM: the keystream xor written in place into the output, and the
  body read in place for its tag (no copy). AES-128-GCM on LLVM 17.9M to
  15.6M instructions a MiB (Mbed 14.0M), on arm64 26.3M to 21.0M.
- ChaCha20-Poly1305: wrapping arithmetic in the quarter rounds and
  Poly1305's products (no overflow branches), and on arm64 a 32 bit add
  for an add masked to 32 bits. Bulk on LLVM 2652M to 2086M
  instructions for 64 MiB, on arm64 3702M to 2518M.
- Wasm backend: rt.heap_large, rt.heap_release and rt.heap_large_resize
  in native-only arms (sysio.set_err behind layer() == 0) compile to a
  fault when run, as sys6 and fs_set_err do. TestSelfhostWasmFsWrite
  passes again; it had failed since a4ed9cd0
  (gotchas/wasm-rejects-calls-in-dead-native-arms.md).
- AES-GCM: whole block AES intrinsics (cpu.aes_enc10/12/14, the state
  in a register) and one pmull for both halves of a GHASH product on
  arm64. Bulk AES-128-GCM on LLVM 27.3M to 17.9M instructions a MiB
  (Mbed 14.0M), on arm64 37.8M to 26.3M. UNTESTED on linux, x86-64,
  and windows.
- Compiler (selfhost/ssa): `==` and `!=` on two enum variants known at
  build time, such as `target.os == TargetOs.Darwin`, fold to a
  constant on every backend. The arm64 backend used to call the enum's
  equality at run time. test/codegen/enums covers it. sysio.clock_now
  uses `==` again (sysio clock on arm64: 0.93 of main).
- Native runtime performance (the zero-C perf sweep's scheduler paths):
  a context's wait makes no C call outside ThreadSanitizer builds
  (tasks.xo park_wait_n reads the test world's flags from static words),
  ctx.cur inlines again (root behind an out of line function), and the
  output flush before a wait inlines its empty check. ctx budget and
  defer are back to main's instruction counts, sysio chan from 1.17 to
  1.09 of main on arm64 (bench/results/zero-c-perf-sweep-2026-10-15.md).
- arm64 backend: an add or subtract and its carry or borrow
  (std/native/llrt/cpu.xo) become one adds or subs and a cset; the SSA
  builder folds + and - of two Int constants that do not overflow;
  nistec.xo's mul4 and mul6 lose their terms of 0. arm64 TLS handshakes
  12 to 22% fewer instructions (P-256 group 4930M to 3989M for 200).
- Mbed TLS path (XO_LLRT_C=tlssrv, and main's C): http.tls_cert accepts
  an RSA certificate with its PKCS#8 key. TF-PSA-Crypto 1.1.1's PKCS#8
  parse left the RSA public half unset, so mbedtls_pk_check_pair failed;
  xo_tls.c now sets it after the parse. X25519 and X448 PKCS#8 keys are
  an unknown key type, as Go's (gotchas/mbedtls-pkcs8-rsa-check-pair.md).
- Native runtime (decision 0232, the port): the sanitizer fiber hooks,
  ThreadSanitizer's edges, pthread_create on the Linux C library, and
  fiber stacks mapped through libc under ThreadSanitizer moved from
  xo_rt.c to std/native/llrt/sanhook.xo. A sanitizer build is detected
  at run time (rt.sym_present). The C keeps xo_sched_hook as a
  forwarder and xo_<name> shims for the 0.11.0 seed. UNTESTED on linux
  and windows.
- Native runtime performance (the zero-c perf sweep,
  bench/results/zero-c-perf-sweep-2026-10-15.md):
  - std/native/llrt/mutex.xo: held_add has a fast path that calls
    nothing when no Mutex is held yet and there is room for one. The
    XO-F004 message moved into held_fault, and the growth into
    held_grow. held_del searches from the last entry and skips the move
    when only one entry is held. ctx mutex on arm64 went from 1.20x
    main to 1.04x; on LLVM it is 0.86x main.
  - std/native/llrt/sysio.xo: clock_now takes a macOS fast path, written
    with `match` because the arm64 backend does not fold `==` on the
    target enums (gotchas/arm64-target-enum-eq-not-folded.md). sysio
    clock went from 1.08x main to 0.99x on arm64 and 0.96x on LLVM.
- Native backends (zero-C audit, generated-code entries E1): LLVM code
  calls obj.xo's list and string entries through their exports instead of
  the C forwarders (xo_rl_free, rl_share, rc_defer, rl_new_n,
  rs_concat), and both backends call heapos.xo's platform calls and
  anyval.xo's Any directly; the C forwarders stay for code of earlier
  compilers. No bench/perf alloc, text, or conc workload past 5%; LLVM
  alloc strings 0.950 (bench/results/generated-entries-2026-10-15.md).
- std/http (native): a fault in the server's own connection code ends
  that connection only, as net/http recovers per connection: each
  connection's task is isolated (std/native/http.xo
  serve_conn_isolated), logged `ERROR http: panic serving fault=<msg>`,
  the connection closed, the server serving on, nothing live at exit.
  Before, such a fault stopped the server for every client (shown with
  the new test probe). A test hook, XO_HTTP_FAULT_PROBE=1, faults on
  /xo-fault-probe/conn (http1.xo's reader), /frame (h2srv.xo's frame
  handling) and /stream (an HTTP/2 stream's request; the stream is
  reset), on the native and Go backends (std/rt faultProbe: logged the
  same, then http.ErrAbortHandler). Golden http_conn_fault (HTTP/1.1 and
  HTTP/2, every backend, the leak check). main is affected too: with
  main's own bin/xo and std (4be43460), a fault in an `r.wrap`
  middleware leaves the native server answering nobody (checked
  2026-10-15); main has neither fix.
- Tests (zero-C audit B28 follow up): the HTTP parser coverage the C
  drivers had is back, in Xo. TestHTTPParseDiff and FuzzHTTPDiff send
  their corpus and random requests (3,081 inputs) to http1DiffProgram
  built with LLVM and arm64 and compare with net/http in process;
  TestHTTPFuzz mutation fuzzes the HTTP/1.1 server, HTTP/2 frames and
  HPACK over TLS, the client's response reading, and std/json decoding,
  each program run with XO_LEAKCHECK=1 (XO_FUZZ_SECONDS, FUZZ_SEED,
  XO_FUZZ_REPLAY). std/llrt/testdata/http_diff.c, http_fuzz.c and
  http_ref.c deleted.
- std/http: a fault in a middleware (`r.wrap`) is isolated as a
  handler's (500, logged, the server keeps serving) on every backend. It
  was not: the Go backend dropped the connection (net/http's recover),
  and the native server stopped answering anyone
  (gotchas/native-server-unisolated-fault-wedges.md). Found by
  TestHTTPFuzz; golden http_fault has the case.
- Native runtime (zero-C audit item B31, part 19, decision 0202): the
  Xo TLS client offers Go 1.26's groups in its order: X25519MLKEM768,
  SecP256r1MLKEM768, SecP384r1MLKEM1024, X25519, P-256, P-384, P-521
  (key shares for the first and its ECDH part, as Go's).
  - nistec.xo: P-521 (ECDH, ECDSA sign and verify, constant time, nine
    limbs; Go's masking of the top byte of random scalars, hashToNat's
    shift) and P-224 (ECDSA sign and verify, for certificates). The
    workspace's elements widened to 72 bytes; R mod m and m - 2 made
    general. P-521's base point multiplication is the windowed pt_mul,
    as P-384's: a compiled in fixed base table cost every TLS build 27 s
    and 2.5 MB (gotchas/large-const-list-costs-every-build.md).
  - x509.xo: KEY_P521 and KEY_P224 (KEY_EC_OTHER gone); P-521 and P-224
    ECDSA signatures checked (the "P-521 signatures refused" gap closed).
  - The clients: P-521 ECDHE on TLS 1.3 and 1.2, ECDSA P-521 SHA-512
    (0x0603) on TLS 1.3, P-224 and P-521 leaves accepted as Go's.
  - mlkem.xo: ML-KEM-1024 (k 4, du 11, dv 5; ML-KEM-768 unchanged byte
    for byte) and the hybrids by group (SecP256r1MLKEM768 and
    SecP384r1MLKEM1024 put the ECDH part first).
  - Checks: a scratch diff of 40 random cases per curve against Go
    (public keys, ECDH, signatures both ways, hashes of 20 to 70 bytes);
    golden tls_nistec (P-521, P-224), crypto_mlkem (ML-KEM-1024's
    accumulated 100, crypto/mlkem's digest: Go's tests carry no CCTV value
    for 1024; the SecP hybrids) equal to the Go backend; tls13_go replays
    Go 1.26 server traces of P-521 with a P-521 certificate,
    SecP256r1MLKEM768 and SecP384r1MLKEM1024, whole and a byte at a time,
    and TestTLS13ReplayDiff fuzzes them; TestTLSInteropMatrix adds Go
    servers on P-521 (certificate and group) and each hybrid for the Xo
    client. The Xo server's P-521 and hybrids are next (xo-2b).
- Native runtime (zero-C audit item B31, part 18, decision 0202): a
  default https program links no Mbed TLS and no fiat-crypto (nm: 0
  mbedtls, fiat or psa symbols on arm64 and LLVM, http_tls). tlscert.xo
  apple_trust calls the Security and CoreFoundation frameworks directly
  (sys_darwin.xo declarations) instead of xo_tls.c's table, which needed
  Mbed's tls_init; the build links the two frameworks when the generated
  code calls SecTrustEvaluateWithError (selfhost/xo link.xo
  framework_args, ld.xo, internal/xotool FrameworkFlags). The system's
  roots are an Xo record (tlsio.roots_system, static word 31) instead of
  the C's sys_roots. needs_tls (selfhost/xo tls.xo, internal/xotool
  tls.go) compiles -DXO_TLS and links libxotls.a only for the C paths'
  symbols (xo_tls_, xo_cl_tls_: XO_LLRT_C=tlsio or tlssrv). XO_TLS_MLKEM=0
  (spec/std.md section 4, mirroring Go's GODEBUG=tlsmlkem=0, on the
  native and Go backends) makes the client offer no X25519MLKEM768, X25519
  the only key share (a 291 byte ClientHello instead of 1,513), for
  like with like handshake measurements against Mbed; golden
  tls_mlkem_off (tls13.xo client_groups through the tls13.groups op; the
  Go backend's op states the same groups). spec/std.md also documents
  XO_HTTP_MAX_BODY, which it lacked.
- Native runtime (zero-C audit item B31, part 17, decision 0202): the
  Xo TLS 1.3 client offers X25519MLKEM768 (0x11ec) first, as Go 1.26's
  client: groups [X25519MLKEM768, X25519, P-256, P-384], the hybrid key
  share and an X25519 share from the hybrid's own X25519 key, either
  taken from the ServerHello, a HelloRetryRequest for a group already
  shared refused as Go's; the hybrid itself is xo-2b's mlkem.xo
  (ML-KEM-768 and sha3.xo). Go 1.26's server negotiates X25519MLKEM768
  with it (by hand: curve=X25519MLKEM768), as do google.com,
  cloudflare.com, github.com and pq.cloudflareresearch.com. The Go
  reference port does the hybrid with crypto/mlkem; tls13_go replays a
  Go server's X25519MLKEM768 trace (whole and a byte at a time), and
  TestTLS13ReplayDiff fuzzes it too (0 differences).
- Native runtime (decision 0232, items 1 and 2): std/native/sys_c.xo
  calls C library and sanitizer functions on every native OS, with weak
  references and rt.sym_present for symbols a build may not link (arm64:
  .weak_reference/.weak and GOT loads, which selfhost/macho now
  assembles and links; LLVM: extern_weak). On macOS the driver passes
  -Wl,-U for each weak reference. New golden sys_c and test
  TestSysCTSan. UNTESTED on linux and windows.
- Fix (B31 parts 15 and 16): the Xo TLS client left one allocation live
  at exit (http_tls and http_tls_keys on LLVM; xo-2b bisected it to
  165eb6a3): tzrules.load_host kept the host's zone in tzhost's table,
  which only std/time programs free at exit. The offset now comes from
  tzrules.host_offset, which parses without keeping (a zone std/time
  kept is used as it is), and the system roots part 16 parses once
  (static word 31) are freed at exit too (tlsio.roots_free from
  cabi_http.xo's streams_free). TestGolden and TestGoldenRun pass for
  http_tls and http_tls_keys on both TLS paths.
- Native runtime (zero-C audit item B31, part 16, decision 0202): the
  Xo client's system roots off macOS are Xo's: tlscert.xo collects the
  DERs (Linux: $SSL_CERT_FILE or the distribution's bundle, then
  $SSL_CERT_DIR or the default directories, as crypto/x509's
  root_unix.go; Windows: the ROOT store), and tlsio.xo parses them once
  per process with x509.xo into static word 31 (published with a
  compare and swap). The Xo path no longer reads Mbed TLS's chain
  (xo_tls_c_roots_crt removed); macOS keeps the Security framework. The
  Mbed path still loads its roots through tlscert.xo's Mbed loaders.
  UNTESTED on linux and windows (cross built for linux/arm64; Windows
  needs XO_WINSYSROOT).
- Native runtime (zero-C audit item B31, part 15; decision 0193 step
  5's zones): tz.xo splits so that the host's zones link without
  std/time's zone table: tzrules.xo (the rules: TZif parsing, lookup,
  load_host from the host's database), tztable.xo (the program's zone
  data through rttime.tz_table, moved out of tzhost.xo), and tz.xo
  (load over both, as before; std/time names tzrules.Rules). The Xo TLS
  client's expiry text takes Go's time.Local offset from tzrules.xo
  (TZ, the machine's zone, /etc/localtime), so part 14's C accessor
  (xo_tls_c_local_off) is gone again; the TLS 1.2 hand-off passes it too
  (xo-fa's tls12 zone_off). The time goldens (clock_timers, realtime_*,
  sys_files_clock, tz_table) pass.
- TLS 1.2 server (tls12srv.xo): every handshake message is decoded as
  Go's unmarshalHandshakeMessage does for its type before the state
  check (decode_error, not unexpected_message, for a message of the
  wrong type that does not decode), and the ClientHello's
  status_request, extended_master_secret, SCT, early_data, and
  pre_shared_key extensions are as strict as Go's. TestTLSServerReplayDiff
  (tls12, seeds 22 to 24, 16000 cases each): 0 byte differences (was
  11). UNTESTED on linux and windows.
- Native runtime (zero-C audit item B31, part 14, decision 0202): the
  Xo client's certificate expiry text shows the current time in the
  local zone as Go's (time.Local: "current time
  2026-10-15T04:43:17-04:00 is after 2001-01-01T00:00:00Z"; checked with
  TZ unset, UTC and Asia/Kolkata), through x509verify.full_text_zone and
  tls13.Conf.zone_off. The offset comes from xo_tls.c's localtime
  (xo_tls_c_local_off): tz.xo would bring std/time's embedded zone table
  into every https program, so the end pass needs tz.xo's host lookup
  apart from the table before this C goes (done in part 15).
- Native runtime (zero-C audit item B31, part 13, decision 0202): the
  Xo client's custom roots (Client.with_roots) are parsed once, in Xo,
  as Go's AppendCertsFromPEM (x509.xo, so exactly the certificates Go
  takes), into a record the HTTP/2 pool counts; Mbed TLS no longer parses
  them on the Xo path and a connection no longer re-parses them.
  std/native/http.xo asks tlsio.xo (or tlsio_c.xo, XO_LLRT_C=tlsio) for
  roots. The system's roots stay the C's record: macOS verifies through
  the Security framework; on Linux and Windows the Xo client still reads
  them from Mbed's chain (the next step).
- TLS 1.2 server session tickets (tls12srv.xo with tlsticket.xo, RFC
  5077): golden tls12_tickets, crypto/tls's client resuming against the
  Xo server byte for byte (a ticket issued, resumed, resumed a byte at a
  time, and the cases Go declines). UNTESTED on linux and windows.
- TLS performance (decision 0231 parts 2 and 3): AES-GCM uses the CPU's
  AES rounds (AESE/AESMC, AESENC) and carry-less multiply (PMULL,
  PCLMULQDQ) when it has them (std/native/llrt/cpu.xo hw(): macOS arm64,
  Linux AT_HWCAP, x86-64 CPUID), the bitsliced code otherwise. Bulk
  AES-128-GCM on LLVM 138.6M to 27.1M instructions a MiB (arm64 205.0M
  to 38.0M). New golden cpu_prims. UNTESTED on linux, x86-64, and
  windows.
- Native runtime (zero-C audit, scheduler block S2): the worker pool's
  record and its deadlock counts are made by std/native/llrt/ctx.xo at
  start instead of being C statics (xo_rt.c 3,665 to 3,638 lines).
  Decision 0232 (Proposed, parked for the owner) describes the compiler
  feature the sanitizer fiber hooks and the Linux C library services
  would need to leave the C.
- Native runtime (zero-C audit item B31, part 12, decision 0202): Go's
  certificate policy validation in x509verify.xo (policiesValid: RFC
  5280 6.1 as updated by RFC 9618, the policy graph with Go's default
  options), with x509.xo keeping the policies, policy mappings, policy
  constraints and inhibitAnyPolicy, and Verify's order (policies, then
  key usages, then name constraints) and its "x509: no valid chains
  built: N candidate chains with invalid policies" text. This closes part
  11's gap. TestX509VerifyDiff adds random policies, mappings, policy
  constraints and inhibitAnyPolicy: 20,000 chains over two seeds, no
  difference (about 5 percent refused for their policies).
- Native runtime (zero-C audit item B31, post-quantum, decision 0202):
  ML-KEM-768 (FIPS 203) in Xo (std/native/llrt/mlkem.xo, as Go's, with
  the implicit rejection in constant time) over SHA-3 and SHAKE
  (std/native/llrt/sha3.xo). The Xo TLS server negotiates
  X25519MLKEM768, Go's default group, first as Go's server does.
  internal.crypto_op gains the sha3 and mlkem areas (Go's crypto/sha3
  and crypto/mlkem as the reference). Golden crypto_mlkem matches
  FIPS 202's digests, C2SP CCTV's accumulated ML-KEM test and crypto/mlkem;
  TestMLKEMAccumulated runs CCTV's 10,000 iterations; tls13_server
  replays Go 1.26's default client negotiating the hybrid; the interop
  matrix has Go's clients taking it against the Xo servers.
- Native runtime (zero-C audit item B31, part 11, decision 0202): name
  constraints as Go 1.26 checks them (its constraints.go: per
  certificate, sorted and pruned sets of IP, DNS, URI and e-mail
  subtrees searched as Go's, wildcard names against excluded parents,
  full mailboxes, URIs by host), replacing part 9's refusal of every
  IP, e-mail and URI constraint; Go's texts ("x509: a root or
  intermediate certificate is not authorized to sign for this name: IP
  address \"10.0.0.1\" is excluded by constraint \"10.0.0.0/8\"", the
  code 5 text gained Go's "to sign" and detail). x509verify.xo's
  full_text gives a verification's whole Go text (tls13.xo uses it).
  TestX509VerifyDiff (internal/llvm, not -short) verifies random chains
  made by Go (constraints on the root and an intermediate, every kind of
  name on the leaf and the intermediate) with x509verify.xo and Go's
  Verify: 20,000 chains over two seeds, no difference. Known gap, next:
  Go's certificate policy validation (policiesValid) is not done, so a
  chain Go refuses for its policies verifies here (closed by part 12).
- Native runtime (zero-C audit, scheduler block S1): a context's wait
  on its park is Xo (std/native/llrt/tasks.xo park_wait_n: the output
  flush, the budget's pause, the root thread's helping record, the test
  world's counted wait), and a helper's dequeue signals the scope's
  joiner from pool.xo; rt.sched_rt ops 10 and 17, the dead C wait lists
  and helpers, and eight cabi.xo exports only the C called are deleted.
  xo_rt.c 3,809 to 3,665 lines.
- TLS performance (decision 0231 part 1): the carries of the P-256,
  P-384, and RSA field products are CPU flags (std/native/llrt/cpu.xo,
  cmn/cmp and cset on arm64, llvm.uadd.with.overflow on LLVM, a
  constant time Xo body elsewhere and for older xo builds). LLVM
  handshakes: X25519 with a P-256 chain 14.7M to 10.9M instructions,
  P-256 18.6M to 13.4M, P-384 33.6M to 23.7M, RSA-2048 12.3M to 9.4M.
  UNTESTED on linux and windows.
- Native runtime (zero-C audit item B22, remnants batch 2): on Linux and
  macOS the event loop starts in Xo (std/native/llrt/poll.xo ev_start:
  the self pipe, kqueue or epoll, the poller thread), and registers
  descriptors (pd_open), shuts and closes them, wakes the poller, and
  adds and removes timers there; clock.sleep's wait, select's `after`
  timer and task.with_timeout's deadline are Xo too (poll.xo clock_wait,
  timer_fn with FN_SELECT and FN_SCOPE; tasks.xo scope_deadline,
  scope_timed_out). The Linux ThreadSanitizer edge through epoll gets its
  acquire back. xo_rt.c 4,030 to 3,836 lines. Linux untested (written on
  macOS); Windows' start and WSAPoll loop stay C until the Windows pass.
- Native runtime (zero-C audit, xo_rt.c's main thread context): the root
  context of a thread running Xo code outside any task is ctx.xo root
  (the C's ctx forwards; rt_once, rt_init, cur_set, park_init deleted).
  The rest of "Fault unwinding" and the process environment is labelled
  GLUE for the end pass (generated code and seed entry points, Windows
  and libgcc x86_64 paths) in the audit row.
- Native runtime (zero-C audit item B31, part 10, decision 0202): the
  net/url parser of std/http (url_parse, unescape, ports, IPv4 and IPv6
  literals, go_quote) moves from http1.xo into std/native/llrt/neturl.xo,
  unchanged (the http_* and net_* goldens and TestHTTP1ClientDiff and
  TestHTTP1ParseDiff pass), so x509.xo parses a certificate's URI names
  as Go's url.Parse does, with Go 1.26's parseHost texts
  (neturl.go_host_error). TestX509ParseDiff gains twelve URI classes
  (61 in all, no difference). The TLS 1.2 hand-off passes the Security
  framework's table to tls12.xo (xo-fa's apple_svc), so on macOS with the
  system's roots both versions verify as Go.
- Native TLS performance, step 4: Go's point doubling formula and
  inversion by addition chain (P-256's field) or a fixed window (the
  other exponents): handshakes about 8% fewer instructions on LLVM
  (X25519 with a P-256 chain 15.9M to 14.7M, Mbed 5.3M).
- TLS server checks (zero-C audit item B31, decision 0202):
  TestTLSServerReplayDiff fuzzes tls13srv.xo and tls12srv.xo with mutated
  client records against the Go references on LLVM and arm64 (64,000
  cases over four seeds). TestTLSInteropMatrix crosses the Xo and Go
  clients and servers over TLS 1.2 and 1.3, suites, groups, certificate
  keys, ALPN, and resumption against crypto/tls on both ends. Fixes: the
  servers' alerts before version negotiation use record version 0x0301
  as Go's, and session ticket keys use Go's SHA-512 slices (tickets
  interoperate with crypto/tls's, checked by std/rt's TestTicketsAsGo).
- Native TLS 1.2 server: session tickets (RFC 5077, as Go's
  handshake_server.go: the extension, NewSessionTicket after a full
  handshake, the abbreviated handshake with Go's resumption checks;
  tls12srv.Conf ticket_keys, now, Server.resumed; tlsticket.xo seals),
  dormant until tlssrv.xo passes keys. Fuzz fixes: "unexpected EOF" only
  when the stream did not close; no handshake message read while waiting
  for ChangeCipherSpec (server and client).
- Native TLS 1.2 client: tls12.Conf.apple_svc, the chain verified by the
  Security framework on macOS with system roots (tlscert.apple_trust, as
  tls13.xo and Go's systemVerify; bad_certificate for every failure);
  x509verify.error_text for the other verification errors (Go's
  unknown-authority hint).
- Native TLS 1.2 (xo-2b's server differential fuzz, 137 differences to
  0): alerts before the version is agreed use record version 0x0301 as
  crypto/tls (server and client); a ClientHello's server name is
  acknowledged whatever its bytes; the tls12 ops read the peer's bytes as
  one stream and report "unexpected EOF" inside a record; the server op
  takes the three groups' ECDHE keys and uses a hooked signature only
  when it signs the exchange, and its mask covers the ServerKeyExchange
  record (ECDSA signatures vary in length).
- Native runtime (zero-C audit item B31, part 9, decision 0202): X.509
  parsing and chain errors as strict as Go's, with Go's texts.
  std/native/llrt/x509.xo's parser is now a port of Go 1.26's
  crypto/x509 parser.go, over the new cbyte.xo (golang.org/x/crypto's
  cryptobyte reading in Xo: minimal lengths and integers, OID arcs,
  booleans, bit strings, Go's time.Parse rules for UTCTime and
  GeneralizedTime). It covers RDN string types, keys (RSA's NULL
  parameters, P-224 to P-521 points on their curves through bigmod.xo,
  Ed25519, DSA), and every extension Go reads (SAN, name constraints
  with IP, e-mail and URI subtrees, CRL distribution points, policies,
  policy mappings and constraints, AIA, inhibit any policy). x509verify.xo
  picks candidates in Go's order (matching key identifiers first), uses
  Go's alreadyInChain, gives an unknown authority Go's hint ("possibly
  because of ... while trying to verify candidate authority certificate
  ..."), and reports the signature check limit. IP, e-mail and URI name
  constraints refuse a chain whose lower certificates carry such names
  (Go checks them; this is stricter until x509verify.xo does). On macOS
  with the system's roots the Xo client asks the Security framework
  (tlscert.xo apple_trust), as Go does. The first record not looking like
  TLS gets Go's text. TestX509ParseDiff (internal/llvm, not -short)
  diffs x509.xo against Go's ParseCertificate on mutated certificates and
  49 named classes: 150,000 cases, no difference. TestTLS13ReplayDiff now
  fails on any difference in a refused certificate's text: 0 in 20,000.
  Known gaps: a SAN URI is checked as IA5 only (Go also parses it with
  net/url, whose port is in http1.xo; closed by part 10); P-224 and P-521
  signatures are not verified (refused).
- Native TLS 1.2 client: offers the four ECDHE CBC-SHA suites after the
  AEADs, as Go's client does by default (tls12.default_suites, which
  tlsio.xo's combined ClientHello uses too); golden tls12_client adds a
  CBC trace.
- bench/results/tls-perf-2026-10-15.md: a proposal for three compiler
  intrinsics the remaining TLS gap needs (add and subtract with carry,
  AES rounds, carry-less multiply), with measurements.
- Native TLS performance, step 3: P-384's field arithmetic unrolled, and
  RSA's modulus setup by Go's rr chain (12 squarings in place of 4,096
  doublings): P-384 handshakes 56.3M to 36.9M instructions on LLVM (Mbed
  22.9M), RSA-2048 18.5M to 13.1M (Mbed 4.9M).
- Native TLS 1.2 server: the four ECDHE CBC-SHA suites Go's server
  enables by default (c009, c013, c00a, c014), after the AEADs: SHA-1
  and HMAC-SHA1 (std/native/llrt/sha1.xo), AES decryption and CBC
  (aesgcm.xo, BearSSL's bitsliced inverse cipher), and Go's constant
  time CBC record check (extractPadding, the MAC over a constant amount
  of data, one bad_record_mac for every failure). Goldens cbc_prims
  (FIPS 197, SP 800-38A, RFC 2202 against Go) and tls12_cbc (crypto/tls's
  client, records made with the session's keys: padding 255, bad
  padding, bad MAC, short, not whole blocks), byte identical on Go, LLVM
  and arm64. Server side only.
- Native TLS performance, step 2: P-256's field arithmetic unrolled over
  local limbs and a fixed base table for [k]G (nistec_g256.xo, made by
  scripts/nistecg256): an X25519 handshake with a P-256 chain 47.3M to
  15.9M instructions on LLVM (Mbed 5.3M), the P-256 group 62.2M to 20.2M
  (Mbed 12.9M) (bench/results/tls-perf-2026-10-15.md).
- Native runtime (zero-C audit item B31, session resumption, decision
  0202): the Xo TLS server issues session tickets and resumes TLS 1.3
  sessions as Go's crypto/tls does. std/native/llrt/tlsticket.xo holds
  Go's ticket encoding, AES-CTR plus HMAC-SHA256 sealing, and automatic
  key rotation. tls13srv.xo sends a NewSessionTicket after its Finished
  and accepts psk_dhe_ke with a constant time binder check (no 0-RTT).
  Golden tls13_server replays a recorded Go 1.26 client that resumes,
  plus a bad binder, an expired ticket, and a ticket of another key.
  TestTLSDiff's TLS 1.3 resumption probe now equals Go. TLS 1.2 tickets
  come with tls12srv.xo; Xo's client does not resume.
- Native TLS performance, step 1: ChaCha20 on 16 local words with 32
  bit rotates, Poly1305 absorbing the AEAD's pieces in place (no copy of
  the ciphertext): ChaCha20-Poly1305 bulk reads 107M to 41M instructions
  a MiB on LLVM, 173M to 57M on arm64 (bench/results/tls-perf-2026-10-15.md).
- bench/perf/tls: TLS handshakes per group and server key, and bulk
  reads per AEAD, of std/http's client with the Xo TLS against Mbed TLS
  (`XO_LLRT_C=tlsio`), against crypto/tls servers. Baseline in
  bench/results/tls-perf-2026-10-15.md: the Xo handshakes take 3.8 to
  8.9 times Mbed's instructions on LLVM (P-256 field arithmetic about 90%
  of them), bulk AES-GCM about 10 times and ChaCha20-Poly1305 7.8 times.
- Native runtime (zero-C audit item B31, server wiring, decision 0202):
  the HTTP server's TLS is Xo by default. std/native/llrt/tlssrv.xo
  runs tls13srv.xo over the accepted connection's socket with xo_tls.c's
  waits, cancellation, HTTP detection and close_notify. It hands TLS 1.2
  ClientHellos to tls12srv.xo (tls13srv.xo's new HANDOFF state) and picks
  the certificate by server name. http.tls_cert is tls.X509KeyPair in Xo:
  RSA PKCS #1/#8, ECDSA SEC 1/PKCS #8, Ed25519 PKCS #8, with Go's errors
  (golden http_tls_keys equals Go). XO_LLRT_C=tlssrv keeps Mbed TLS
  (tlssrv_c.xo). http_tls passes on both paths. TestH2Diff and
  TestTLSDiff match Go except for the TLS 1.2 CBC suites and session
  resumption (no tickets yet), plus the client-side differences already
  known. UNTESTED on linux and windows.
- Native runtime (B31, TLS 1.2 part 2): the TLS 1.2 server in Xo
  (std/native/llrt/tls12srv.xo, as Go's handshake_server.go): the
  server's suite order (ChaCha20-Poly1305 first when the client prefers
  it), the client's curve and signature scheme order, ECDHE over X25519,
  P-256 and P-384 signed with ECDSA, Ed25519, RSA-PSS or PKCS #1 v1.5,
  the extended master secret, ALPN with Go's h2 fallback, the downgrade
  sentinel when it also speaks TLS 1.3; tls12srv.resume takes over from
  tls13srv.xo's HANDOFF. The golden tls12_server replays crypto/tls's
  client against crypto/tls's own server as the Go reference: RSA-PSS
  and PKCS #1 v1.5 signatures byte for byte, ECDSA through the trace's
  signature and checked when made here, 21 cases on Go, LLVM and arm64.
- Native runtime (zero-C audit item B31, part 8, decision 0202): the Xo
  client negotiates TLS 1.2 and 1.3 as Go's does: one ClientHello
  offering both (Go 1.26's suites, extensions and signature schemes in
  its order), RFC 8446's downgrade sentinel checked, and on a ServerHello
  choosing 1.2 tls13.xo stops (HANDOFF) and tlsio.xo goes on in xo-fa's
  tls12.xo (resume) from that ServerHello; no second try. ALPN offers h2
  and http/1.1 as the C path does. This closes part 7's TLS 1.2 gap: by
  hand on 2026-10-15, badssl.com's TLS 1.2 hosts (tls-v1-2, rsa2048,
  rsa4096, ecc256, ecc384) answer 200 and its expired, wrong host,
  self-signed and untrusted root hosts fail with Go's texts.
  TestTLS13ReplayDiff (internal/llvm, not -short; decision 0202's
  differential fuzzing) feeds the TLS 1.3 client mutated server records
  (bytes flipped, cut, inserted; records dropped, repeated, swapped;
  handshake messages changed under a valid record protection; fed in
  pieces) and diffs the Xo client on LLVM and arm64 against the Go
  reference port: 60,000 cases over three seeds, no difference in what
  the client does; about 19 percent differ only in a refused
  certificate's text (x509.xo parses some certificates Go's parser
  refuses, such as a malformed OID or an invalid PrintableString, and
  Go adds a hint to an unknown authority), the next item to tighten.
- Native runtime (B31, TLS 1.2 version negotiation): tls12.resume takes
  over from tls13.xo when a TLS 1.2 ServerHello answers one ClientHello
  offering TLS 1.3 and 1.2 (as Go's client: no second, 1.2 only hello),
  with RFC 8446's downgrade sentinels refused and the offered signature
  schemes read from that hello. The golden tls12_client adds crypto/tls's
  combined hello against a TLS 1.2 server and both sentinels (24 cases).
- Native runtime (zero-C audit item B31, TLS 1.2 part 1, decision 0202):
  the TLS 1.2 client in Xo (std/native/llrt/tls12.xo, as Go's
  handshake_client.go, key_agreement.go, prf.go and cipher_suites.go):
  ECDHE over X25519, P-256 and P-384, ECDSA, RSA PKCS #1 v1.5, RSA-PSS
  and Ed25519 signatures, the AES-GCM and ChaCha20-Poly1305 suites, the
  extended master secret, ALPN and SNI, an empty certificate when asked
  for one; Go's error texts and alerts. internal.crypto_op's "tls12"
  area; the golden tls12_client replays traces of crypto/tls's server,
  with crypto/tls's own client as the Go reference (std/rt
  internal_tls12.go), over 21 cases on Go, LLVM and arm64. Not on the
  TLS path yet (Xo Lang 2 integrates).
- Native runtime (zero-C audit item B31, part 7, decision 0202): the
  HTTP client's TLS is Xo's. std/native/llrt/tlsio.xo runs tls13.xo's
  client over the connection's socket with xo_tls.c's waits (poll
  descriptor, deadline, cancellation, the 10 s handshake timeout) and
  its texts of a failed handshake; hclient.xo calls it. XO_LLRT_C=tlsio
  selects its C path, tlsio_c.xo, which forwards to xo_tls.c on Mbed TLS
  (decision 0193). The roots stay the C's records: a new
  xo_tls_c_roots_crt hands the Xo client their mbedtls_x509_crt chain,
  whose DERs x509.xo parses. http_tls passes on both paths, arm64 and
  LLVM. Fetched by hand on 2026-10-15 with the Xo path: google.com,
  github.com, proxy.golang.org (which the Mbed path refuses with a host
  name error), cloudflare.com, letsencrypt.org and apple.com.
  Known gaps before merge: the Xo client refuses servers that only
  speak TLS 1.2 (all of badssl.com, for one) until xo-fa's tls12 client
  lands (closed by part 8), and XO_LLRT_C=tlsio restores Mbed;
  macOS's system roots are checked by x509verify.xo, not the Security framework as Go does; a
  certificate's expiry text gives the time in UTC, not the local zone.
  The server's TLS stays Mbed's until xo-2b's tls13srv.xo lands.
- Native runtime (zero-C audit item B31, TLS 1.3 server, decision 0202):
  the TLS 1.3 server in Xo, sans I/O (std/native/llrt/tls13srv.xo, as
  Go's handshake_server_tls13.go: ClientHello checks, Go's choice of
  suite and group, HelloRetryRequest, ALPN, EncryptedExtensions,
  Certificate, CertificateVerify signed with RSA-PSS, ECDSA P-256 or
  P-384, or Ed25519, Finished, KeyUpdate, Go's error texts and alerts)
  over tls13.xo's key schedule and tlsrec.xo's records. internal.crypto_op
  gains the tls13srv area (std/rt/internal_tls13srv.go, the server in Go
  and a pair over Go's crypto/tls); the golden tls13_server replays RFC
  8448 section 3 from the server's side (ServerHello, encrypted flight,
  ticket, data and alert records equal the RFC's, whole and a byte at a
  time), ten failures and choices, three recorded Go 1.26 client
  handshakes, and ten client and server pairs. Not on the TLS path yet
  (Mbed TLS stays selectable).
- Native runtime (zero-C audit item B31, part 6, decision 0202): the
  TLS 1.3 client checked against Go's crypto/tls server. The golden
  tls13_go replays traces recorded from a Go server (HelloRetryRequest
  from X25519 to P-256 with ChaCha20-Poly1305 and ALPN; a
  CertificateRequest answered by an empty Certificate with AES-256-GCM,
  SHA-384 and a P-384 ECDSA server, then a KeyUpdate asking for the
  client's; an Ed25519 server over a P-256 share; fed whole and a byte
  at a time; an expired certificate and no root). The client's records
  equal the trace's, which the Go server accepted. The Go reference is
  now a full port of tls13.xo (std/rt/internal_tls13.go), and the client
  takes fixed random, session id and key hooks. rsa.xo gains
  sign_pss_salt (a fixed salt) for the TLS 1.3 server's RFC 8448 replay.
- Native runtime (zero-C audit, the xo_rt.c memory block): real-time
  sections (core 6.5, decision 0133) are Xo: obj.xo queues and drains
  the deferred frees, std/native/llrt/rtsec.xo enters and leaves the
  sections and faults with XO-F007; xo_rt.c 144 lines deleted, 24
  added. hclient.xo dials through netconn.xo's dial_timeout.
  TestSpecListsEveryFaultCode reads std/native's .xo files too.
  UNTESTED on linux and windows.
- Native runtime fix: a task's context, allocated from the Xo heap
  (8 aligned) since B18 part 3, embedded the unwinder's 16 aligned
  exception object, which UndefinedBehaviorSanitizer reported as a
  misaligned xo_ctx in every program with tasks (TestGoldenASan). The
  exception now sits at the first 16 byte aligned address of an 8
  aligned area in the context (xo_rt.c ctx_exc); no offset moved.
- Native runtime (zero-C audit item B31, part 5, decision 0202): the
  TLS 1.3 client's key exchange over X25519 (x25519.xo), now its default
  share before P-256 and P-384, a low order share refused as
  crypto/ecdh does; tls13.xo exposes its message encoders, the key
  schedule (handshake_secrets, app_secrets), Finished, the signature
  scheme mapping and key shares for the TLS 1.3 server. The golden
  tls13_rfc8448 also replays RFC 8448's trace from the client's X25519
  private key and a low order server share.
- Native runtime (zero-C audit items B22 and B23, remnants batch 1): the
  network is Xo (std/native/llrt/netconn.xo): Net.listen and Net.dial
  (TCP and "unix:PATH"), Listener.accept, addr and close, Conn.read,
  write and close, and the NetErr outcomes, over sock.xo, dns.xo and
  poll.xo. xo_rt.c keeps one line forwarders under the names the
  generated code calls. The C library's network path (XO_LLRT_C=net,
  net.xo, net_c.xo) and the test world's listener exports (tw_listen, tw_ml_*) are
  deleted; xo_rt.c 4,959 to 4,108 lines. Linux and Windows code
  untested (written on macOS); the Winsock shim stays C until the
  Windows pass.
- Native runtime (zero-C audit item B31, part 4, decision 0202): the
  TLS 1.3 client in Xo, sans I/O (std/native/llrt/tls13.xo, as Go's
  handshake_client_tls13.go: ClientHello with compatibility mode,
  ServerHello and HelloRetryRequest checks, the RFC 8446 key schedule
  over hkdf.xo, EncryptedExtensions with ALPN, the server's Certificate
  checked by x509verify.xo, CertificateVerify by x509.check, Finished,
  an empty client Certificate when asked, NewSessionTicket dropped,
  KeyUpdate, Go's error texts and alerts; ECDHE over P-256 and P-384)
  and its record layer (std/native/llrt/tlsrec.xo: AES-128-GCM,
  AES-256-GCM, ChaCha20-Poly1305 records, the nonce, inner content type,
  key updates). internal.crypto_op gains the tls13 area; the golden
  tls13_rfc8448 replays RFC 8448's 1-RTT trace (the client's Finished,
  data and alert records equal the RFC's, fed whole and a byte at a
  time) and six failures against a Go replay. X25519 (x25519.xo) is next;
  not on the TLS path yet (Mbed TLS stays, decision 0193).
- Native runtime (zero-C audit item B15, part 3): the rest of the test
  world is Xo and std/llrt/xo_testing.c is deleted (252 lines): the
  start (twrun.xo start; SIGPIPE in entry.xo), the virtual clock's move
  when every context waits (twrun.xo kick), FakeProc.signal_after's
  timer (poll.xo fire, FN_SIGNAL, on the poller thread or the clock's
  move), and the end's releases for the leak check (twrun.xo end).
  cabi_tw.xo drops five exports no C called. UNTESTED on linux and
  windows.
- Native runtime (zero-C audit, small files, 2026-10-15): a Time's Unix
  nanoseconds are std arithmetic (xo_time_of and xo_time_ns deleted);
  the Fs cancellation check is the native prelude's llrt_fs_canceled;
  on the native targets the SSA builders lower the wasm layer 0 calls
  (rt.fs_*) and rt.stdin_* off Windows to a fault, so xo_fs.c, xo_sys.c,
  and xo_stdin.c's stubs are kept only for the seed; BytesBuilder.write_rune
  is raw.xo push_rune; the LLVM backend calls obj.xo's string builder
  exports and both native backends cabi.xo's const_once, as arm64 did.
  xo_std.c's unused helpers and seven unused cabi.xo exports deleted;
  the C kept for the seed is labeled for the end pass. UNTESTED on linux
  and windows.
- Native runtime (zero-C audit item B28, part 3): the HTTP server's
  registration and connections, streamed bodies (sinks and the streams
  table), request values (the peer's address), and the client's dial,
  TLS start, and close are Xo (std/native/llrt/hconn.xo, hserve.xo,
  hclient.xo); Any values and fault_at are anyval.xo and cabi.xo's, with
  C forwarders kept for generated code. xo_http.c 1,079 to 115 lines
  (the Mbed TLS wrappers, weak free functions, and forwarders).
  UNTESTED on linux and windows.
- Native runtime (zero-C audit item B31, part 3, decision 0202): X.509
  chain verification in Xo (std/native/llrt/x509verify.xo, as Go 1.26's
  Certificate.Verify: chains through the intermediates to a root, roots
  first, each link a signature from a CA allowed to sign certificates,
  validity times, path lengths, unhandled critical extensions, extended
  key usages nested through the chain, DNS name constraints per chain
  after building as Go 1.26 does, the host name through tlsname.xo).
  internal.crypto_op gains the chain area; the golden tls_verify diffs 41
  cases against Go's x509.Verify (outcome and chain). Not on the TLS path
  yet.
- Native runtime (zero-C audit item B31, TLS primitives 4, decision
  0202): X25519 in Xo (std/native/llrt/x25519.xo), RFC 7748, as Go's
  crypto/ecdh X25519, constant time: the Montgomery ladder over all 255
  bits with masked swaps on ed25519.xo's field arithmetic (now shared:
  its field functions are pub, field_workspace gives x25519.xo its own
  slots). A low order point gives all zeros, which the TLS layer must
  reject as Go's ECDH does. crypto_op's "x25519" area; the golden
  crypto_prims checks RFC 7748's 5.2 vectors and 1,000 iterations, 6.1's
  key exchange, low order and non canonical points, and random scalars
  against Go. Not on the TLS path yet.
- Native runtime (zero-C audit item B31, TLS primitives 3, decision
  0202): ChaCha20, Poly1305, and the ChaCha20-Poly1305 AEAD in Xo
  (std/native/llrt/chacha.xo), RFC 8439 (12 byte nonce, 16 byte tag),
  constant time: 32 bit additions, rotations, and xors, and
  poly1305-donna's 26 bit limbs with a masked final reduction; open
  checks the tag with ct.bytes_equal before decrypting. crypto_op's
  "chacha" area (Go's standard library has none, so internal_crypto.go
  writes RFC 8439 out, Poly1305 with math/big); the golden crypto_prims
  checks RFC 8439's 2.3.2, 2.4.2, 2.5.2, 2.6.2, 2.8.2 and appendix A.3's
  Poly1305 edge cases, tag failures, and every length to 200 against Go.
  Not on the TLS path yet.
- Native runtime (zero-C audit item B31, TLS primitives 2, decision
  0202): AES and AES-GCM in Xo (std/native/llrt/aesgcm.xo),
  as Go's crypto/aes and cipher.NewGCM (12 byte nonce, 16 byte tag),
  constant time: BearSSL's bitsliced aes_ct64 (no table indexed by a
  secret) and ghash_ctmul64 GHASH; open checks the tag with
  ct.bytes_equal before decrypting. crypto_op's "aes" area; the golden
  crypto_prims checks FIPS 197 appendix C, the GCM test cases 1 to 4,
  15, 16, tag failures, and every length to 80 against Go. Not on the
  TLS path yet.
- Native runtime (zero-C audit item B31, part 2, decision 0202): P-256
  and P-384 (std/native/llrt/nistec.xo: ECDH and ECDSA signing and
  verification, Montgomery field arithmetic and the complete addition
  formulas of Renes, Costello, and Batina, a masked 4 bit window, as Go's
  nistec), DER (asn1.xo, as cryptobyte), X.509 certificate parsing and
  signature checks (x509.xo, as Go's crypto/x509 parser: names as raw
  DER, validity, keys, SANs, basic and DNS name constraints, key and
  extended key usages, unhandled critical extensions), constant time
  integers modulo any odd modulus (bigmod.xo, as Go's bigmod), and RSA
  (rsa.xo: PKCS #1 v1.5 and PSS verification and signing, PKCS #1 and
  PKCS #8 private keys, CRT with a fault check). internal.crypto_op gains
  the areas p256, p384, rsa, and x509; the goldens tls_nistec, tls_x509
  (under -short), and tls_rsa diff them against Go's crypto/ecdh,
  crypto/ecdsa, crypto/rsa, and crypto/x509 (PKCS #1 v1.5 signatures byte
  for byte). Not on the TLS path yet.
- Native runtime (zero-C audit item B31, TLS primitives 1, decision
  0202): SHA-256, SHA-384, and SHA-512 (std/native/llrt/sha256.xo,
  incremental with clone, SHA-384 and SHA-512 on B08's SHA-512
  compression), HMAC (hmac.xo) and HKDF with TLS 1.3's
  HKDF-Expand-Label (hkdf.xo), as Go's crypto/sha256, crypto/sha512,
  crypto/hmac, and crypto/hkdf. std/internal's crypto_op runs them: one
  dispatcher, an arm per area calling that file's op (std/rt's
  internal_crypto.go is the Go backend's, over Go's crypto packages); the
  golden crypto_prims checks FIPS 180-4, RFC 4231, RFC 5869, and RFC
  8448 vectors and runs under -short. Not on the TLS path yet.
- Native runtime (zero-C audit, next small files batch): file and lock
  handles are records of fsops.xo with Xo free functions (the services
  record's words 128 and 136); collection constants are consts.xo's
  (its table at word 144; xo_const_once and xo_consts_free forward to
  it); Str and Bytes slicing (`s[lo..hi]`) calls the prelude's
  llrt_str_slice_at and llrt_bytes_slice_at. xo_fs.c 133 to 62 lines,
  xo_bytes.c 232 to 200. TestFarOutSlot now checks the rs_push_rune
  call, the last runtime call that returns a Str through a length
  pointer in that program. UNTESTED on linux and windows.
- Native runtime (zero-C audit item B30): the TLS runtime's certificate
  work that needs no TLS state is Xo (std/native/llrt/tlscert.xo):
  http.tls_cert's PEM scan and tls.X509KeyPair's error texts,
  Client.with_roots' certificates, the system's roots (the Security
  framework on macOS, the ROOT store on Windows, crypto/x509's files and
  directories on Linux), the expiry texts in RFC 3339, and macOS's chain
  verification. Mbed TLS calls stay in xo_tls.c behind a services
  record. Linux and Windows code untested (written on macOS).
- Native runtime (zero-C audit, small files batch): standard input's
  waits, registration, raw read, isatty, terminal width, and echo are
  Xo (stdin.xo; Windows keeps its pump in C); the test world's switches
  moved to twflags.xo so sysio.xo and stop.xo read them without the C;
  the outcome of a file operation (status, path, message) lives in
  thread local words 11 and 12 (sysio.xo); getauxval reads
  /proc/self/auxv (linux.xo); the string helpers behind str_byte,
  str_slice, str_join, str_repeat, and bytes_decode are raw.xo's.
  xo_stdin.c 226 to 66 lines, xo_sys.c 64 to 24, xo_bytes.c 272 to 232,
  xo_std.c 226 to 191. UNTESTED on linux and windows.
- Native runtime (zero-C audit item B28, part 2): the HTTP/2 server is
  Xo (std/native/llrt/h2srv.xo): the connection's fiber (the preface,
  the frames and their checks, header blocks through hpack.xo, flow
  control, the stream table, the handler queue and its rapid reset
  limit, GOAWAY and the deadlines), the responses of the stream tasks
  (whole, streamed, the backlog wait, the reset after a handler's fault)
  and the sending (HPACK encoding in send order, DATA within the
  windows). The connection's and the streams' shared state are malloc'd
  records under a lock word; the fiber waits with poll.xo's new
  pd_wait_or_signal. The C keeps the TLS handshake and non-blocking
  reads, the socket's writes, and the stream connections (xo_h2_stream).
  std/llrt/xo_h2.c is deleted (2,068 lines), xo_http.c 1,284 to 1,079;
  a stream's response header is http1.xo's (hdr_*), so the C header
  list, request record, and their accessors went too. Windows' linger
  after a weak cipher GOAWAY is untested on windows.
- Native runtime (zero-C audit item B26, part 2): the program's start
  and end around C main are Xo (std/native/llrt/entry.xo): the
  arguments (UTF-8 from the UTF-16 command line on Windows),
  XO_HEAP_MID_MAX, the choice of the test world or the signal handlers
  and their installation (sigaction on Linux and macOS,
  SetConsoleCtrlHandler, the vectored stack overflow handler and the
  stack guarantee on Windows), XO_LEAKCHECK's and XO_HEAPSTATS' reports,
  and XO_RTSTATS' line. C keeps the handlers themselves, the program
  thread and its fault boundary, and the standard streams' binary mode on
  Windows. Linux and Windows code untested (written on macOS).
- Native runtime (zero-C audit item B28, part 1): the HTTP/1.1 server
  connection is Xo (std/native/llrt/http1.xo Reader, respond, emit,
  stream_end: the input buffer, the request's body, Go's error answers,
  Expect: 100-continue, the response and a stream's chunks over
  http1w.xo); the C keeps the socket and TLS reads and writes, the
  server's registration, and HTTP/2. The C drivers of TestHTTPParseDiff
  and TestHTTPFuzz are skipped until they become Xo programs (end pass).
  xo_http.c 1,909 to 1,265 lines (with B29's client).
- Native runtime (zero-C audit item B22, stage 4): on Windows the event
  loop's descriptor operations and waits are Xo too (poll.xo), and so are
  the AFD polls (pd_arm, their completions) and the poller thread's loop
  over the I/O completion port (poll_main_win); the C keeps opening the
  device, registering a socket, and the WSAPoll fallback. Written on
  macOS and untested on Windows.
- Native runtime (zero-C audit item B25, stage 5): on Windows, Proc.run,
  Cmd.output, run, and spawn, pipelines, and children are Xo too
  (std/native/llrt/proc.xo over windows.xo: CreateProcessW with an
  explicit handle list, exec.LookPath with PATHEXT, the program's pipe
  ends in PIPE_NOWAIT mode polled in short steps instead of the C's
  socket pumps). xo_proc.c's Windows code is deleted (1,431 to 24
  lines). Written on macOS and untested on Windows.
- Native runtime (zero-C audit item B15, part 2): the test world's
  FakeClock (sleeps, advance, set), FakeNet's in memory listeners,
  testing.run_main, FakeProc.signal_after, and os.proc.exit's unwind in a
  test are Xo (std/native/llrt/twrun.xo); xo_testing.c keeps the clock's
  move when every context waits, the signal timer's callback, and
  forwarders (617 to 252 lines).
- Native runtime (zero-C audit item B04, stage (e), decision 0230): in a
  program built with no C library (XO_NOLIBC=1, Linux) the start (the
  environment, the auxiliary vector, the main thread's TLS block and
  stack), getenv, getauxval, vsnprintf and vfprintf, FILE, and
  directories are Xo (std/native/llrt/libcio.xo), and the thread and
  lock work moved from cabi_nolibc.xo to libcthr.xo, which fixes a
  duplicate `xo_x_mutex_lock` (cabi.xo's Mutex[T]) that broke every
  XO_NOLIBC arm64 link; xo_nolibc.c 658 to 128 lines. The malloc state
  and strerror's table share static word 63 (words 30 and 31 freed).
  Written on macOS and untested on Linux.
- Native runtime (zero-C audit item B04, decision 0230): a program built
  with no C library (XO_NOLIBC=1, Linux) takes its C library from Xo,
  exported under the C names (std/native/llrt/cabi_libc.xo): malloc and
  friends (libcmem.xo), the string and memory functions, strerror, the
  strto* family and qsort (libcstr.xo), and the system calls, errno,
  exit, signals, locks, and threads (libcsys.xo); xo_nolibc.c keeps the
  entry, FILE and printf, and directories (1,415 to 658 lines).
  Written on macOS and untested on Linux.
- Native runtime (zero-C audit item B25, stage 4b): Cmd.spawn's
  children (write, close_stdin, read, read_err, read_line, wait, kill,
  and FakeProc's children) are Xo on macOS and Linux
  (std/native/llrt/proc.xo; standard input data is written by the
  child's own waits instead of a thread; Linux UNTESTED). Off Windows,
  xo_proc.c is a 40 line shim (the child record's allocation and free
  function, and faulting stubs the prelude's Windows branch names); the
  rest of it compiles on Windows only (UNTESTED there: the Mac cannot
  build Windows).
- Native runtime (zero-C audit item B23, stage 2a): on Windows the
  network's socket calls go through Xo too (sock.xo's Windows arms over
  ws2_32, Winsock errors mapped to the C runtime's errno; names through
  ws2_32's getaddrinfo in cabi_net.xo, whose errors now read as glibc's
  texts, "Name or service not known"). Written on macOS and untested on
  Windows.
- Native runtime (zero-C audit item B25, stage 4a): Proc.run,
  Cmd.output and run, and pipelines run from Xo on macOS and Linux
  (std/native/llrt/proc.xo run and exec: the pipes, the reads on the
  event loop's poller, standard input written in the same loop instead
  of a thread, the exit polled with waitpid in cancelable steps; Linux
  UNTESTED); the C keeps them for Windows only, and Cmd.spawn's
  children until stage 4b.
- Native runtime (zero-C audit item B29, HTTP/2 client): the client's
  HTTP/2 connections, the pool of idle ones, and the exchange's records
  are Xo (hclient.xo); xo_h2.c keeps only the server.
- Native runtime (zero-C audit item B29, HTTP/1.1): the client's
  connection reads and writes, the request it writes (net/http's
  Request.write with Transport's additions), the reading side of the
  response, and the client's errors are Xo (std/native/llrt/hclient.xo;
  the errors are no longer cut at 511 bytes). UNTESTED on linux and
  windows (the would block errno per OS). Fixed: growing a block the C
  frees lost its first word (raw.c_resize; select arms, a scope's old
  task lists, a context's held locks).
- Native runtime (zero-C audit item B20, part 3): the deadlock check
  (XO-F001) is Xo (pool.xo dl_check, cabi.xo deadlock); in the test
  world with a virtual clock it still records the verdict for the C's
  clock move (tw_kick).
- Native runtime (zero-C audit item B18): running a claimed task is Xo
  (tasks.xo run_claimed: the task's context, from the heap, its budget,
  the end of its run and its scope's counts); only the call of the entry
  function stays C (xo_rt.c run_entry, sched_rt op 29), whose frame is
  the unwinding's boundary.
- Native runtime (zero-C audit item B18): the free functions of tasks,
  scopes, mutexes, channels, selects and Atomics are Xo (tasks.xo,
  mutex.xo, chan.xo, selects.xo), and runtime objects allocate through
  obj.xo's alloc_obj, which refills from the central lists when several
  threads run.
- Native runtime (zero-C audit item B20, part 2): the fiber stacks'
  settings (XO_TASK_STACK_MB, the page size per OS) are Xo
  (poolsetup.xo fibers_setup).
- Native runtime (zero-C audit item B26, part 1): two phase shutdown's
  state machine (core 7.5: the signals counted, the stop request, the
  grace timer, task.stopping's channel, proc.set_grace, main's root
  context, testing.run_main's fresh state) is Xo
  (std/native/llrt/stop.xo); the C keeps the signal and console
  handlers, the entry, and a services record of the C calls it needs.
- Native runtime (zero-C audit item B19, part 3): `select` (its arms,
  the wait over every channel's lock in address order, take) is Xo
  (std/native/llrt/selects.xo), which generated code calls directly.
- Native runtime (zero-C audit item B19, part 2): channels (new, send,
  recv, try_send, try_recv, close, len) are Xo
  (std/native/llrt/chan.xo), which generated code calls directly; a
  waiting context's queue entry is part of the context.
- Native runtime (zero-C audit items B25 stages 2 and 3, B15 part 1):
  commands start from Xo (std/native/llrt/proc.xo: the PATH lookup,
  posix_spawn on macOS, fork and execve on Linux), one Proc.run path for
  every OS, and a test binary's report channel in testworld.xo;
  xo_proc.c and xo_testing.c lose about 400 lines.
- Native runtime (zero-C audit item B19, part 1): Mutex[T] (lock,
  unlock, with_read's shares, the reader handoff, XO-F004's held list)
  is Xo (std/native/llrt/mutex.xo), which generated code calls directly.
- Native runtime (zero-C audit item B29, part 1): the HTTP/2 client's
  exchange is Xo (std/native/llrt/http1.xo h2_exchange, H2X): the
  request's HEADERS and DATA within the server's windows, the server's
  frames (SETTINGS, PING, WINDOW_UPDATE, GOAWAY, RST_STREAM, HEADERS and
  CONTINUATION, DATA), the response's status and header, and Go's error
  texts; the connection's windows, settings, and next stream are part of
  its H2State. The C keeps the socket and TLS reads and writes, the pool,
  and the retry (xo_cl_h2_read, write, end). http_fuzz.c no longer runs
  the client's frame code (it is Xo's).
- Native runtime (zero-C audit item B24): standard input's reading
  (read_line, read_all, lines, read_bytes, the buffer kept across a
  canceled read, the readers' turn) is Xo (std/native/llrt/stdin.xo); the
  C keeps the poller registration, the raw read, and the waits.
- Native runtime (zero-C audit item B28, part 6): a server request's
  url.host (net.SplitHostPort of the Host) and url.port (of an absolute
  target) are Xo (std/native/llrt/http1.xo host_name, host_port); the C
  hands over the raw Host and URL host (xo_hc_host, xo_hc_urlhost), and
  its splitting moved to the test copies in std/llrt/testdata/http_ref.c.
- Native runtime (zero-C audit item B28, part 5): HTTP/2 the SETTINGS
  checks that need no state (the payload's shape, duplicates,
  ENABLE_PUSH, INITIAL_WINDOW, MAX_FRAME_SIZE) are Xo (h2w.xo
  settings_check); a failing setting still fails when the C reaches it,
  after the ones before it apply.
- Native runtime (zero-C audit item B28, part 4): HTTP/2 the server's
  request checks (malformed pseudo fields, 431 for a cut header list,
  the 400 texts of connection specific fields and TE, OPTIONS *) are Xo
  (h2w.xo request_check).
- Native runtime (zero-C audit item B28, part 3): HTTP/2 the checks of
  each received header field (readMetaFrame: values, names, pseudo
  fields after regular ones, the header list's size) and checkPseudos
  are Xo (h2w.xo field_keep, pseudos_ok).
- Native runtime (zero-C audit item B28, part 2): HTTP/2 the server's
  frame checks before it acts on a frame (checkFrameOrder and the
  Framer's parsers: lengths, stream ids, padding, priority) are Xo
  (std/native/llrt/h2w.xo frame_check).
- Native runtime (zero-C audit item B28, part 1): the HTTP/2 frames the
  server and the client write (frame headers, RST_STREAM, WINDOW_UPDATE,
  GOAWAY, SETTINGS, HEADERS and CONTINUATION) and the server's response
  heads (writeChunk's :status, sorted and checked fields, content-type,
  content-length, date) are Xo (std/native/llrt/h2w.xo); a head goes to
  the HPACK encoder as bytes instead of a C header list. xo_h2.c loses
  152 lines and gains 78 (40 of them the weak definitions). A handler
  setting one name twice keeps the values' order (qsort did not).
- Native runtime (zero-C audit item B23, stage 1): on macOS the network's
  socket calls go through Xo (std/native/llrt/sock.xo's darwin arms over
  libSystem; names through libSystem's getaddrinfo in cabi_net.xo), as on
  Linux.
- Native runtime (zero-C audit item B22): the event loop's timer heap and
  the poller thread's loop (kqueue on macOS, epoll on Linux) are Xo
  (std/native/llrt/poll.xo); Windows' loop stays C for now. The event
  loop's mutex and a descriptor's are lock words and the pending signals
  a word; the epoll arms were written on macOS and are untested on Linux.
  A descriptor's waits (with a deadline), close, and free are poll.xo's
  too (pd_wait, pd_close, pd_free), callable from Xo.
- Native runtime (zero-C audit item B25, stage 1): Proc.kill,
  FakeProc.killed, and the environment and working directory a command
  starts from are Xo (std/native/llrt/proc.xo); xo_proc.c loses 106
  lines.
- Native runtime (zero-C audit item B21, part 2): a thread's heap record
  and the list of every record are std/native/llrt/heapos.xo's (a
  mapping, a lock word) instead of calloc and a pthread mutex; the
  unused list of exited threads' records is deleted
  (bench/results/heap-platform-2026-10-14.md).
- Native runtime (zero-C audit item B21, part 1): the heap's 4 MiB chunks
  and its big blocks (above 256 KiB) are mapped from Xo
  (std/native/llrt/heapos.xo: mmap, VirtualAlloc) instead of the C
  library's malloc, with a cache of given back mappings, and the central
  lists' lock is a lock word instead of a pthread mutex. bench/perf
  text, json, alloc, and nested are 0.973 to 1.030 of main's
  instructions, the self build 1.002 and 1.004
  (bench/results/heap-platform-2026-10-14.md).
- Native runtime (zero-C audit item B18, part 2): the spawn and a scope's
  open and close are Xo (std/native/llrt/tasks.xo), which generated code
  calls directly; xo_rt.c loses 145 lines and gains 70. Single threaded
  spawn and await on the Mac are 1.006 to 1.026 of main's instructions.
- Native runtime (zero-C audit item B18, part 1): a task's end, `await`,
  a scope's failed task, `s.cancel()`, and `os.tasks` are Xo
  (std/native/llrt/tasks.xo), which generated code calls directly; a
  context's wait list entry is part of the context. xo_rt.c loses 158
  lines and gains 71; bench/perf/ctx 0.942 to 1.022 on the Mac.
- Native runtime (zero-C audit item B17, decision 0229): the shields of
  deferred code, the unwinding flag, and resource budgets are Xo
  (std/native/llrt/ctx.xo, budget.xo), which generated code calls
  directly; ctx.xo holds the context record's layout as one asserted
  table. xo_rt.c loses 287 lines and gains 87; bench/perf/ctx 0.921 to
  1.029 of main's instructions on the Mac. XO-F005 prints its time as a
  Duration, as the Go backend does.
- std/time on Windows: `time.local` builds the zone as Go's time.Local
  does (transitions for 100 years each side of now, no rule past them,
  Go's abbreviations), so times before 1926 and after 2125 match the Go
  backend; the C before it extended the current rule to every year.
- Native runtime (zero-C audit item B27): std/time's zone data and the
  table of loaded zones are Xo (std/native/llrt/tzhost.xo): the
  program's zone data through a `xo_tz_table` accessor the build writes
  beside it, the host's zone files, and Windows' local zone from
  GetDynamicTimeZoneInformation. std/llrt/xo_time.c (519 lines) is
  deleted.
- Native runtime (zero-C audit item B06, part 3): a fault on Windows
  unwinds through the Xo walker (std/native/llrt/unwind.xo win_raise,
  over RtlVirtualUnwind) instead of xo_rt.c's C walk, which is deleted
  with its LSDA reader. Windows goldens 157 of 157. The walk starts at
  the C fault_raise's captured context, and the unwind tables name the
  Xo personality export on Windows too; fault paths about 0.97 to 1.02
  of the C walk's wall clock time on windows/amd64.
- Native runtime (zero-C audit item B13, stage 3): the string objects'
  appends and builders are Xo (std/native/llrt/obj.xo): `a + b`, and
  the runtime's rs_append, push_byte, push_word, push_words,
  append_bytes, and with_cap. arm64 generated code and std/native call
  them with no C level, and a unique string with room is appended to
  without a call. bench/perf text, json, alloc, and nested are 0.776 to
  1.040 of main's instructions on arm64 and LLVM (json enc_small 0.776,
  text debug 0.801), the self build 0.998 and 0.999
  (bench/results/string-list-objects-2026-10-14.md). The C rs_new stays
  for the C's own string creators.
- bench/perf/sysio/windows-ci.sh runs the sysio Windows measurement on
  CI's Windows runner (`-f suite=script -f runner=xo-windows`).
- `XO_LEAKCHECK=1` on a native program that ends with `os.proc.exit` (or
  whose main returns an error) prints `xo leakcheck: skipped
  (os.proc.exit)` instead of nothing: the report runs only when main
  returns (gotchas/leakcheck-skipped-at-exit.md).
- Native code generation (decision 0228, zero-C audit item B06 part 2):
  a failed check (overflow, division by zero, an index out of range, a
  shift, a Float to Int conversion) and `fault(msg)` call the runtime's
  Xo exports `xo_x_fault_raise_*` directly; the C entry points forward
  to them until the next seed. The fault paths on the Mac are 0.962 to
  1.036 of main's instructions.
- Native runtime (zero-C audit item B16, option D): macOS on x86_64
  makes its file calls from Xo too (std/native/llrt/darwin.xo, through
  libSystem's stat64, lstat64, fstat64, and __getdirentries64, which
  both macOS architectures now use), so the C Fs operations
  (std/llrt/xo_fs.c) and the C fs.read are deleted: 831 lines net.
  macOS figures unchanged (bench/results/fs-ops-2026-10-14.md).
- Native runtime (decision 0227): the C path of the number and time text
  (`XO_LLRT_C=text`, std/native/llrt/text_c.xo and 514 lines of
  std/llrt/xo_std.c) is deleted; the owner accepted Duration text at
  1.112 of the C's instructions on arm64 with 0.925 on LLVM.
  `XO_LLRT_C=text` now fails the build.
- Native runtime (zero-C audit item B06, part 1): a context's fault
  record and the report of an uncaught fault are Xo
  (std/native/llrt/fault.xo); xo_rt.c loses 57 lines and gains 23. The
  fault paths on the Mac are 0.993 to 1.006 of main's instructions. A
  new test raises a fault through the C library's qsort, covering the
  unwinder's shared object lookup on macOS and Linux.
- Native runtime (decision 0221 point 10): a fault on macOS arm64
  unwinds through the Xo walker, which reads the compact unwind of
  `__unwind_info` itself, instead of libunwind. bench/perf/fault is
  0.083 to 0.123 of libunwind's instructions on the Mac. C frames
  between a fault and its catch are passed over on macOS arm64 too.
  darwin/amd64 keeps libunwind until stage 2.
- Native runtime (zero-C audit item B16, part 2): on Windows the Fs
  operations past read, write, and stat (directory names, rename,
  remove, set_modified, file handles, copy, modes, links, locks) call
  kernel32 from Xo (std/native/llrt/windows.xo under fsops.xo), with
  the C path's errors and messages. xo_win.c's POSIX shims for them are
  deleted (260 lines); xo_fs.c's operations stay only for darwin/amd64.
  macOS figures unchanged (bench/results/fs-ops-2026-10-14.md).
- Native runtime (zero-C audit item B02, part 2): the Bytes primitives of
  the system call layers (`bytes_addr`, `bytes_buf`, `bytes_len`) are Xo
  in std/native/llrt/raw.xo, and the per thread system call scratch is
  256 bytes of the thread's heap record (obj.xo `scratch`) in place of a
  C `__thread` buffer; std/llrt/xo_sys.c loses 48 lines net.
- Native code generation (decision 0221 point 7): the unwind tables name
  the runtime's Xo personality export `xo_x_personality` directly, except
  on Windows and x86_64. The C forwarder `xo_personality` stays for
  code built by the 0.11.0 seed and goes after the next seed.
- Native runtime (zero-C audit item B05, decision 0221 stage 3): a fault
  on glibc linux/arm64 unwinds through the Xo unwinder
  (std/native/llrt/unwind.xo) instead of libgcc's forced unwind; shared
  objects' unwind tables are found through ld.so's link_map. On macOS
  the personality routine is Xo over libunwind. C frames between a
  fault and its catch are passed over on Linux arm64 and their cleanups
  no longer run (only the runtime's own C can sit there; `use c` cannot
  call back into Xo). The TSan test builds drop function entry and exit
  instrumentation. bench/perf/fault is 1.001 to 1.009 of the C's
  instructions on the Mac and 0.405 to 0.624 of libgcc's on Linux arm64
  (bench/results/unwinder-glibc-2026-10-14.md).
  glibc linux/amd64 keeps libgcc until stage 2.
- Native runtime: the C the 0.10.0 seed still called is deleted now that
  seed 0.11.0 is out (xo_static_word, xo_ct_barrier and xo_crypto.c,
  the print, exit, env, and rune count forwards; about 200 lines), and
  `Stdio.write` writes through std/native/llrt/stdio.xo instead of the C
  `xo_print` (gotchas/runtime-c-the-seed-still-calls.md).

## v0.11.0 (2026-10-14)

- Native runtime (zero-C audit item B13, stage 2; decision 0226): the
  list objects (a new list, growth, the copy of a shared list, the
  release of a list's elements) and the drop worklist are Xo
  (std/native/llrt/obj.xo). arm64 generated code calls them directly,
  with no C level: they find the thread's heap themselves, and their
  common cases make no call. The C entry points forward to them for
  LLVM and the seed. bench/perf alloc, nested, text, json and xo are
  0.883 to 1.021 of the C's instructions on arm64 and LLVM, the self
  build 1.000 (bench/results/string-list-objects-2026-10-14.md). The
  string objects stay C.
- Native runtime (zero-C audit item B14): the test world's part 1 is
  Xo (std/native/llrt/testworld.xo): `xo test --real`'s switches, seeded
  Rand, the generators of property tests and testing.gen, captured
  output, FakeEnv, FakeProc.exit_code and on_run, FakeStdio.set_input,
  log records, FakeNet's handlers, failures, and requests, MemFs, and
  the cleanup; std/llrt loses 916 lines and gains 87. Test reports are
  unchanged (TestNoGCTests, TestNoGCTestLeaks on both native backends);
  instructions in bench/results/test-world-2026-10-14.md (every test within
  5 percent of the C, rand 1.006 and gen 0.924 on arm64). The virtual
  clock, in memory listeners, and testing.run_main stay C (B15).
- Compiler: a constant Int expression (`const MIN_INT: Int =
  -9223372036854775807 - 1`, `5 - 1`) is one constant at every use, not
  its operations; testing.gen's generators no longer record their
  choices (only property tests report them).
- arm64 backend (decision 0224): shrink wrapping and tail calls. A
  function makes its frame (frame record, callee saved registers) only
  on the paths that need it, and a call whose results are returned as
  they are is a branch after the epilogue. The self build of xo runs
  0.985 of the instructions; bench/perf 0.963 to 1.004 of before; the
  Xo list objects of B13 move from 1.242 to 1.201 (alloc small) of the
  C's instructions on the Mac (bench/results/shrink-wrapping-2026-10-14.md).
- Tests: `go test -short` over the repository 2.2 times faster (35.0 s
  to 15.7 s on the shared Mac) and `./cmd/xo -short` 4.3 times (24.6 s
  to 5.7 s): every cmd/xo test is parallel (a per test environment for
  the xo processes, cmd/xo/env_test.go), internal/llvm caches its C
  compiles by content (XO_CC_CACHE), internal/gen keeps `use go`
  bindings and generated programs across runs, the harness self test
  runs per method in parallel; scripts/seed-pack.sh takes
  XO_SEED_GZIP_LEVEL (bench/results/short-tests-2026-10-14.md).
- Faster native rebuilds, reference counting per function (decision
  0220 addendum stage C): each function's reference counting is cached
  beside its assembly, keyed by the function before the pass, the types
  it reaches, and the borrowed parameters it calls with; verify checks
  it too. A one-module edit of xo now rebuilds in about 12 s (31 s
  without the cache) and 20 to 25 s of CPU (131 s) on the Mac.
- Faster arm64 rebuilds, per function (decision 0220 addendum stage B):
  each function's assembly is cached in <user cache>/xo/backend under
  the hash of its SSA, the types it reaches, the signatures of the
  functions it names, and the compiler, so a rebuild generates only the
  functions an edit changed; `XO_BACKEND_CACHE=verify` generates every
  function and fails on a cached text that differs, `off` turns the
  cache off, and all three give the same binary. After a one-module
  edit of xo the emit phase drops from 6 to 9.5 s to about 0.2 s and
  the build's CPU time from about 140 s to about 65 s on the Mac.
  --release builds do not use it.
- Faster arm64 rebuilds (decision 0220 addendum stage A): the parts of a
  large program's assembly are cut by their contents and named by their
  first function, and each part's object is cached in
  <user cache>/xo/backend (`XO_BACKEND_CACHE=off` turns it off), so an
  unchanged part is not assembled again: after a one-module edit of xo
  the assemble phase drops from about 6 s to 1.5 s on the Mac, and the
  binary is the same as without the cache
  (bench/results/fast-builds-2026-10-13.md).
- Native runtime (zero-C work item B16, part 1): on Linux and
  darwin/arm64 every Fs operation past read, write, and stat (read_dir,
  walk, rename, remove, remove_all, create_dir_all, create_temp,
  cwd_path, set_modified, file handles, copy, modes, links, and locks,
  with lock's 10 ms polled wait) makes its system calls from Xo
  (std/native/llrt/fsops.xo over linux.xo and darwin.xo); results and
  messages are unchanged, read_line costs 0.68 to 0.82 of the C's
  instructions, the rest within noise
  (bench/results/fs-ops-2026-10-14.md). Windows and darwin/amd64 still
  use the C runtime's xo_fs.c.
- Native runtime (zero-C audit item B13, stage 1): std/http's parser
  and client search text with std/native/llrt/scan.xo (SIMD) instead of
  the C `xo_str_find`, which is deleted; single byte searches scan only
  their range. The stack trace's padding counts runes in Xo. HTTP/1.1
  server 0.961 to 1.013 of the C's instructions
  (bench/results/string-list-objects-2026-10-14.md). The string and
  list objects were ported to Xo and measured, and stay C: on arm64
  they took up to 1.27 times the C's instructions (no shrink wrapping
  in the arm64 emitters); the results file ranks the next steps.
- Native runtime (zero-C audit item B11): the HTTP/2 client's header
  blocks are encoded and decoded by Xo (std/native/llrt/hpack.xo, which
  the server already used); the client's request fields are listed in
  Xo (http1.xo `h2_exchange`) and the C HPACK copy leaves the runtime
  (xo_h2.c 3,606 to 3,056 lines). HTTP/2 client requests measure 0.982
  to 1.009 times the C's instructions
  (bench/results/http2-client-hpack-2026-10-14.md; new h2len and h2big
  workloads in bench/perf/httpclient).
- Native runtime (zero-C audit item B09, decision 0222): a value barrier
  for constant time runtime code (`rt.ct_barrier`, internal: no
  instruction on arm64, an empty asm on LLVM) and constant time masks in
  std/native/llrt/ct.xo; `crypto.equal`, verify_password's comparison,
  and Ed25519 (std/native/llrt/ed25519.xo) are Xo, the same results, the
  C deleted (std/llrt/xo_crypto.c 540 lines to 16). Ed25519 takes 0.944
  to 0.971 of the C's instructions on arm64 and 0.757 to 0.768 on LLVM
  (bench/results/ed25519-consttime-2026-10-14.md) and now builds for
  wasm too. `xo dev codegen` patterns can
  name another module's function with a `// func MOD.NAME` line
  (test/codegen/consttime). Tests: internal/llvm TestConstantTimeLLVM
  (clang -O2 keeps the barriers; no branch or select in the masks) and
  TestCryptoXoDiff (crypto.equal and Ed25519 against Go on both native
  backends).
- xo prunes its caches by age and size again (decision 0223): the build
  directories and the Go backend's cache (whose trims went away with the
  Go driver), the binary cache, and the test harness's xo builds
  (`checkout/<key>`, the newest 4 kept). Entries unused for 24 hours go
  (`XO_CACHE_MAX_AGE`, e.g. `6h`, `0` off), then the least recently used
  past 20 GiB per cache (`XO_CACHE_MAX_GB`); nothing used within two
  hours is removed, and a prune runs at most once an hour.
- Native runtime (zero-C audit item B03, stage 1): standard output's
  64 KiB buffer, its flush, and standard error are Xo
  (std/native/llrt/stdio.xo, process globals in rt.static_word);
  Stdio.print and friends call it through the native prelude, and the C
  runtime flushes through cabi.xo's exports. 1,000,000 println cost
  0.788 (arm64) and 0.859 (LLVM) of the C path's instructions
  (bench/results/stdio-2026-10-14.md). os.proc.exit, env.get, env.vars,
  env.args, and env.program are Xo too (std/native/llrt/process.xo).
- Runtime process globals (zero-C work item B02, decision 0207): an
  internal `rt.static_word(k)` intrinsic (64 zeroed words) in the arm64,
  LLVM, and wasm emitters; std/log's state (log.configure's level,
  format, and output; the dependency attribution of decision 0173 as a
  thread local word; the record time) is Xo, and the 66 line logging
  section of the C runtime is gone. The wasm backend now lowers the
  runtime's thread local words and runs std/log programs.
- Native runtime (zero-C audit item B12): the HTTP/1.1 response writer
  is Xo (std/native/llrt/http1w.xo: status text, DetectContentType, the
  Date header, chunkWriter.writeHeader's rules, the error answers),
  called by the C connection code through cabi_http.xo's exports; HTTP/2
  sniffs and dates through it. 514 lines of xo_http.c deleted; the bytes
  on the wire are unchanged; http workloads 0.976 to 1.001 of the C's
  instructions on HTTP/1.1, HTTP/2 within noise
  (bench/results/http-writer-2026-10-14.md).
- Programs linked with no C library (XO_NOLIBC=1) on linux/arm64 unwind
  faults: deferred code runs and tasks and `task.isolate` catch faults,
  through an unwinder written in Xo (std/native/llrt/unwind.xo:
  .eh_frame_hdr lookup, DWARF CFI interpreter, the personality routine;
  decision 0221). The 12 fault goldens that ended at the fault now pass
  on the arm64 and LLVM backends; xo_nolibc.c loses its unwinder stubs.
- Native runtime (zero-C audit item B10): std/http's client reads
  HTTP/1.1 responses, follows redirects, and parses URLs in Xo
  (std/native/llrt/http1.xo `client_do`, `parse_response`); the C keeps
  the connection, TLS, HTTP/2, and the request's writing. The HTTP/2
  server's request URLs are parsed by Xo too. 1,629 lines of C leave the
  runtime (the C request parser stays as test data for the C fuzzers);
  the client measures 0.953 to 1.001 and the HTTP/2 server 1.006 to
  1.008 times the C's instructions (bench/results/http-client-2026-10-14.md),
  and its answers to 457 responses match the C client's byte for byte.
  Chunked bodies decode faster (5 to 6 percent fewer instructions for
  the server's chunked requests).
- Version 0.10.0 and its prebuilt seeds (decision 0216); the C Rand
  that only the 0.9.0 seed called is deleted (113 lines of xo_crypto.c
  and xo_win.c).
- Smaller native output and faster x86 self builds (decision 0220):
  reference counting releases a dead struct once instead of once per
  heap field (arm64 assembly of xo 17 percent smaller, 73 percent fewer
  calls; LLVM IR 72 percent smaller); `XO_LLVM_OPT` sets clang's level,
  and development builds of xo on x86 use -O0 (xo rebuilds itself in
  1:23 on c7i.8xlarge, was about 42 minutes); parallel jobs default to
  the physical cores and the memory.
- Native runtime (zero-C audit item W1): the scheduler's C fallback,
  `XO_LLRT_C=sched`, is deleted: 1,284 lines of std/llrt/xo_rt.c (its
  fiber switch assembly, thread locals, run queue ring, worker pool,
  parks, fiber stacks, spawn and join copies), std/native/llrt/sched_c.xo,
  `rt.sched_c`, and -DXO_SCHED_C. The scheduler is sched.xo and pool.xo
  only; `XO_LLRT_C=sched` now fails the build. The live C path names
  are net and text.
- Fixes from the Linux arm64 milestone run of 2026-10-14: `--ld=macho`
  links every object of a program whose assembly was split into parts
  (decision 0220; it took only the first and rejected the runtime's
  source); `xo bind` finds or builds the Go binder xo-gobind from the
  std beside xo instead of "std" in the working directory. Tests:
  TestDevGoldensELF builds the linux/arm64 runtime pack it links with
  (`xo dev rtpack`, cached by pack key); TestCrossCompile looks up the
  wasm binary by xo's name, wasip1/wasm (xotool.Target);
  TestSelfhostLLVMEndToEnd compares its IR with the recording only when
  dump replays are on (decision 0217) and keeps its build and output
  check. From the linux/amd64 milestone: internal/llvm's diff tests skip
  the arm64 backend off arm64 hosts (xotool.Arm64Skip), and TestHarness
  builds xo before the Python self test (its 600 s adapter timeout no
  longer includes the build).
- Native runtime (zero-C audit item B08): SHA-512 is Xo
  (std/native/llrt/digest.xo, called by the C Ed25519 through
  cabi_crypto.xo's export; 0.887 of the C's instructions on arm64, 0.641
  on LLVM, bench/results/sha512-rand-2026-10-14.md) and Rand is Xo
  (std/native/llrt/rand.xo over getrandom, getentropy, BCryptGenRandom,
  or the test world's seeded draws, the same values as before). The C
  SHA-512 is deleted; the C Rand functions stay until the seed is a
  release with this change (gotchas/runtime-c-the-seed-still-calls.md).
- The clocks are read from Xo on every OS (work item B01, decision
  0213 item 6): Clock.now on macOS (clock_gettime_nsec_np) and Windows
  (GetSystemTimePreciseAsFileTime), and the monotonic clock of the
  scheduler, timers, and budgets everywhere (the vDSO on Linux,
  libSystem on macOS, QueryPerformanceCounter on Windows), the clock of
  the build chosen once into a word so the hot path tests no target.
  The C runtime's mono_ns, xo_clock_now, and xo_tz_now call the Xo
  exports; xo_win.c's clock_gettime shim is deleted. Clock.now on macOS
  takes 0.969 (arm64) and 0.977 (LLVM) times the C path's instructions,
  on Windows (LLVM) 0.928 to 0.952 times its CPU cycles
  (bench/results/clocks-2026-10-14.md). bench/perf/sysio gains a sleep
  workload.
- Native runtime: the C with no caller is deleted (zero-C audit item
  W0): xo_utf8_valid, xo_str_contains, starts_with, ends_with, split,
  lines, xo_bytes_span, rune_count, and hex (141 lines of std/llrt,
  their std/native/rt.xo declarations), and the -D flags of deleted C
  paths that xo's io_flags still added. A build with an `XO_LLRT_C`
  name that has no C path (no `std/native/llrt/<name>_c.xo`; `all`
  aside) now fails with `XO_LLRT_C=<name>: no C path named <name>`
  instead of silently building the Xo path; the live names are net,
  sched, and text.
- Faster native builds (decision 0220 stage 1): the arm64 backend
  generates a large program's functions in parts on parallel tasks and
  assembles the parts apart before one link; reference counting and the
  inlined module's verification run on tasks too; the runtime flags come
  from one scan of the assembly. xo builds itself in 59.00 s on the
  development Mac (was 337.28 s) and 49.83 s on r8g.8xlarge with
  `XO_EMIT_JOBS=16` (was 496.82 s), the output byte identical for any
  job count. `XO_EMIT_JOBS` sets the tasks (default the cores, at most
  8); `--phase-times` prints the `assemble` phase.
- Developer tooling (decision 0209): hidden `xo dev goldens|errorcheck|
  codegen|dump|rtpack|build-each` in xo. Golden programs are built,
  run, and compared byte for byte by xo itself, in parallel workers,
  largest first, with passes cached by input hash (arm64 set: 49.74 s
  with the Python script, 16.93 s with `-j 8`, 0.21 s cached). Error
  check and codegen pattern suites start in test/ (decision 0217).
  selfhost/macho assembles `svc`, so linux/arm64 `--ld=macho` builds
  work again.
- `xo lsp` answers `textDocument/completion` and
  `textDocument/signatureHelp` (decision 0219): fields and methods
  after `x.` (prelude methods included), variants and statics after a
  type name, public members after a package name, and elsewhere the
  locals in scope, the module's names, imports, prelude names, and
  keywords, with the hover's declaration line and doc comment, ranked
  first when their type is the one expected at the cursor; signature
  help shows the callee and its active parameter. A dangling `.` or an
  open call no longer needs to parse: the server checks a copy patched
  at the cursor.
- std: `Fs.cwd_path()` is the working directory's absolute path from the
  OS (decision 0218), on the Go, arm64, and LLVM backends; a test's MemFs
  gives `/`. The toolchain uses it instead of `$PWD`, so `xo lsp` started
  without a shell (VS Code from the macOS Dock passes `PWD=/`) resolves
  std paths again and Go to Definition into std works.
- Prebuilt seeds (decision 0216 item 1): a checkout with no xo fetches
  the newest seed (release N-1) from a private S3 bucket with the aws
  CLI, checks its sha256, and builds its xo in one hop
  (internal/xotool); a failed fetch is an error naming the cause, and
  the go-compiler-final root and the seed chain run only when asked for
  (`XO_SEED_FALLBACK=chain`, `go run ./scripts/xobuild --from-source`). `scripts/seed-pack.sh XO OUTDIR` packs a built xo as a
  seed. `XO_SEED_BUCKET` and `XO_SEED_URL` choose the location.
- The Go implementation of the compiler is deleted (decision 0215): Go
  cmd/xo, the hidden comparison dumps, and the Go compiler packages
  (lexer, parser, checker, SSA builder, Go, arm64, and LLVM emitters,
  build driver, modules, and the tools), 95,011 lines of non-test Go
  and 18,837 of tests. `xo` is the self hosted toolchain alone; the
  last commit with the Go compiler is tagged `go-compiler-final`. A
  checkout's `xo` is built by an earlier xo (`go run ./scripts/xobuild`;
  with none, by the xo1 of that tag). The Go backend stays (selfhost/gen
  and std/rt), as does `use go` (xo-gobind). The playground's compiler
  half (cmd/xoplay) is gone with it: the site builds it from the tag
  until an Xo replacement exists.
- Native runtime: the C paths of the runtime pieces ported to Xo that
  passed the 2026-10-13 batch 8 full tier are deleted (decision 0198,
  second round): tz, report, show, atomic, fspath, gen, glob, digest,
  ints, rc, alloc, scan, sysio, http1, hpack, and procspec, with their
  `std/native/llrt/<name>_c.xo` modules and their `-DXO_*_C` C: std/llrt
  is 3,223 lines shorter. `XO_LLRT_C` naming one of them now selects
  nothing; only `text`, `sched`, and `net` keep a C path.
- Native backends on Linux: the network's system calls (socket, bind,
  listen, accept4, connect, reads, sends with MSG_NOSIGNAL, socket
  options, names, shutdown, close, and the poller's epoll) are made from
  Xo (std/native/llrt/sock.xo), and host names are resolved by a
  resolver written in Xo (std/native/llrt/dns.xo) instead of glibc's
  getaddrinfo: /etc/nsswitch.conf's files and dns, /etc/hosts,
  /etc/resolv.conf (nameservers, search, ndots, timeout, attempts,
  rotate, single-request, use-vc), A and AAAA over UDP with TCP on
  truncation, and RFC 6724 ordering, following Go's resolver with
  glibc's error texts (decision 0206 stage 3). Its differences from
  glibc are listed at the top of dns.xo. `XO_LLRT_C=net` builds the C
  library path. With `XO_NOLIBC=1`, programs that dial or listen now
  link and run with no C library (std/http still needs it until
  decision 0202).
- Linux: Clock.now calls the kernel's vDSO from Xo instead of the C
  library (0.864 to 0.967 of the C path's instructions,
  bench/results/linux-syscalls-2026-10-13.md); `XO_LLRT_C=sysio` keeps
  the C clock. Static programs (`XO_NOLIBC=1`, decision 0206) take their
  clock, locks, signal handlers' installation, threads, and thread local
  storage layout from Xo, and link again with the arm64 backend (they
  failed on libgcc's atomics helpers). Output is unchanged.
- Fixed: ThreadSanitizer builds on Linux ran out of address space for
  task stacks under load (`fault: out of memory` in conc_stress, not a
  leak); their task stacks are now 2 MiB (XO_TASK_STACK_MB overrides).
  `XO_RTSTATS=1` reports `fiber_live` and `fiber_peak`, and a failing
  task stack mapping says how many stacks were mapped
  (knowledgebase/gotchas/linux-tsan-fiber-stacks.md).
- Native backends on macOS (arm64) and Windows: `os.fs` read, write,
  and stat call libSystem and kernel32 directly from Xo (decision 0213)
  instead of going through the C runtime, with the same errors and
  messages byte for byte; on macOS within the C path's instructions
  (0.562 to 1.013 times, bench/results/platform-calls-2026-10-13.md).
  `XO_LLRT_C=sysio` builds the C path.
- The self-hosted toolchain's Go backend holds the shared lock on the Xo
  Go cache while go build runs, as the Go implementation does, so a
  concurrent cache trim no longer removes entries a build is reading
  (decision 0214). The lock comes from `std/internal`, a module only std
  and the toolchain can import; Xo's public `fs.lock` is unchanged.
- `xo` run with no std library to find (no $XO_STD and no release
  layout beside the binary), or with a std whose prelude lacks a core
  type, now says so (`std library not found: ...`, exit 2) instead of
  faulting in the checker with `prelude type missing: Int`.
- Native backends: the rest of the task scheduler's machinery is Xo
  (std/native/llrt/pool.xo, decision 0212 stage 2): the worker pool
  (waking, idling, stealing, the inject queue), the runtime locks' slow
  paths and their futex waits (libSystem's __ulock, WaitOnAddress,
  futex(2)), worker thread starts (pthread_create from Xo on macOS,
  CreateThread on Windows), task stacks with their guard pages and
  caches, parks, the cancellation tree, a spawn's queueing, and a
  scope's join. Within the 5 percent bar on both backends
  (bench/results/task-switch-2026-10-13.md, Stage 2); `XO_LLRT_C=sched`
  builds the C path. The C runtime's default build is 523 lines shorter.
- Native backends: the task switch is emitted by the compiler (no
  assembly left in the C runtime's default build), and the scheduler's
  core (each worker's run queue, starting, parking, and waking fibers,
  task states) is Xo (std/native/llrt/sched.xo, decision 0212), called
  from the C runtime through C ABI exports; thread local state lives in
  a table the compiler emits. Within the 5 percent bar on both backends
  (bench/results/task-switch-2026-10-13.md); `XO_LLRT_C=sched` builds the
  C path. Fixed on the way: `--as=macho` builds failed on `prfm` (since
  the heap moved to Xo) and on `sxtw` (http programs).
- Native backends: the memory allocator (size classes, free lists,
  chunks, and the magazines that hand freed blocks between threads) is
  Xo (std/native/llrt/alloc.xo, decision 0207 stage 3), called from the
  C runtime through C ABI exports; within 5 percent of the C's
  instructions on both backends and below it on LLVM
  (bench/results/raw-memory-2026-10-13.md, bench/perf/alloc).
  `XO_LLRT_C=alloc` builds the C path.
- Faster list code on the LLVM backend (decision 0211): the compiler
  tells LLVM which lists cannot share storage (a `var` list once made
  unique, a new list, the borrowed parameters, as Xo's value semantics
  guarantee), so it keeps lengths, drops index checks, and vectorizes
  code that writes one list while reading another. Argon2id and
  BLAKE2b in std/crypto are Xo again on the native backends, at 1.043
  times the C's instructions on LLVM and 0.980 on arm64
  (bench/results/llvm-noalias-2026-10-13.md); `XO_LLRT_C=digest` builds
  the C. Output is unchanged.
- Fixed: go commands that ran on the Xo Go cache outside an Xo build
  (`go vet` in tests, the Go binder's `go list`, tool builds) could lose
  cache entries to a concurrent trim and fail with `could not import
  strings (... no such file or directory)`; they now hold the cache's
  shared lock (gotchas/go-commands-outside-build-race-trim.md).
- Native backends: the C runtime's reference count operations (retain,
  release, claim, and marking a value shared between threads) are Xo
  (std/native/llrt/rc.xo, decision 0207 stage 2), called from the C
  through C ABI exports; within 5 percent of the C's instructions on
  both backends (bench/results/raw-memory-2026-10-13.md).
  `XO_LLRT_C=rc` builds the C path. Lists of zeros made by std's
  implementation (deflate's tables, regexp's queue, JSON object key
  tables) take one allocation and a memset instead of a push per
  element. Fixed: the wasm backend reported std code using the raw
  memory intrinsics as unsupported.
- Added: `./...` and `DIR/...` on every command that takes directories
  (check, test, build, vet, doc, fmt, fix, parse, audit). It means DIR,
  which those commands already walk below, so `xo check ./...` equals
  `xo check .`; a `DIR/...` with no `.xo` file under it is an error
  (exit 1) (decision 0210).
- Changed: directories whose name starts with `_` are skipped like
  `testdata` and `.` names, as the go command skips them (decision 0210).
- Fixed: `xo help` lists every command with its purpose, and every
  command takes `-h`/`--help` (usage on stdout, exit 0), also after a
  subcommand (`xo edit rename --help`); `xo` alone and `xo build -h` no
  longer print the internal xo1 usage line or its internal flags; an
  unknown flag exits 2 with the command's usage on stderr.
- The LLVM backend lowers std's internal spin loop hint to the target's
  pause instruction (`yield` on arm64, `pause` on x86-64) instead of
  nothing (decision 0200).
- Windows builds are deterministic: the link passes lld-link `/Brepro`,
  so rebuilding the same sources gives a byte identical `.exe` (the COFF
  time stamp is a hash of the output, not the link time; decision 0197).
- Native backends: more of the C runtime is Xo (decisions 0204, 0207):
  the text of every arithmetic, index, and conversion fault, Int and
  Float text, UTF-8 decoding, white space, Int parsing, Duration and Time
  text used by the runtime itself, `Net.only`'s address checks, and the
  TLS client's and server's name checks, PEM decoding, and alert texts.
  Messages are unchanged byte for byte; TLS name checks now follow Go's
  `net.ParseIP` exactly. Under the hood the C runtime can call runtime
  functions written in Xo, and std's implementation gets raw memory
  intrinsics (internal only). A program built with the arm64 backend is
  about 20 KB larger (LLVM builds are not).
- Added: on Linux, the native backends' os.fs.read, write, and stat
  (and read_dir's and walk's stats) make their system calls from Xo
  (std/native/llrt/linux.xo and sysio.xo, decision 0206) with the C
  runtime's semantics and messages: reads take 0.45 to 0.67 times the
  C path's user instructions on Graviton, the rest within 1 percent
  (bench/results/linux-syscalls-2026-10-13.md). `XO_LLRT_C=sysio`
  builds the C path. Clock.now stays on the vDSO.
- Added: `XO_NOLIBC=1` (experimental, Linux, xo1's arm64 and LLVM
  backends): a static executable with no C library at all (decisions
  0203, 0206 stage 1); a hello world and a file and clock program run in
  an empty root on linux/arm64 and linux/amd64. Faults end such a
  program without running deferred code; sockets past epoll, DNS,
  std/http's TLS, and `use c` still need the C library.
- Faster list code on arm64 (decision 0208): an element access is one
  load or store with an immediate or a scaled register offset (the
  list's data address computed once per loop when the loop cannot move
  the list), bounds checks a guard before an `a || b` proved stay
  removed, 32 by 32 bit products of masked values are `umull` and
  `umaddl`, and a loop that stores into a list it received shared makes
  it unique once before the loop instead of checking at every store
  (all native backends). Argon2id written in Xo went from 2.21 to 1.13
  times the C's instructions on arm64 (1.29 to 1.25 on LLVM); it stays
  C. Output is unchanged.
- Faster on the native backends: Str.split, Str.lines, Str.rune_count,
  Str.find and contains, Bytes.to_hex, Bytes.rune_count, and
  Bytes.to_str (UTF-8 validity) are now Xo in the runtime, scanning 16
  bytes a step with NEON on arm64 and vector compares on LLVM (decision
  0201). They retire from 0.32 to 1.01 times the instructions of the C
  they replace (rune_count about a third); `XO_LLRT_C=scan` builds the
  C path for comparison. Output is unchanged.
- Faster: `Atomic[T]` on the native backends no longer calls the C
  runtime: get, set, swap, and compare_and_swap are one inline atomic
  instruction each (get is a single `ldar` on arm64) and add and max are
  Xo code (std/native/llrt/atomic.xo), 0.60 to 0.94 times the C path's
  instructions (bench/results/atomics-2026-10-13.md; `XO_LLRT_C=atomic`
  restores the C). Under the hood, std's implementation modules get
  atomics with C11 memory orders (decision 0200, internal only).
- **Sized integers are much faster on the native backends, and more of
  the runtime is Xo** (decision 0195's portable group): Int8 to UInt64
  arithmetic, shifts, and conversions are checked inline instead of a C
  call each (5 to 20 times fewer instructions on bench/perf/portable),
  Float32 operations round inline, and the faults, UInt64 division,
  `Time.unix`, the Str Map key hash, Int's checked_ and saturating_
  methods, MemFs.fail_next's patterns, SHA-256, HMAC, PBKDF2,
  verify_password's parsing, and the values of property tests are Xo
  (std/native/llrt/ints.xo, glob.xo, digest.xo, gen.xo). Output is
  unchanged (TestIntsDiff, TestDigestDiff, TestGlobDiff, TestGenDiff
  against the Go backend). Argon2id stays C (its Xo version was 2.07
  times the C's instructions on arm64). `XO_LLRT_C=ints,glob,digest,gen`
  builds the C paths for comparison
  (bench/results/runtime-port-portable-2026-10-13.md).
- Changed: on the native backends, the HTTP/2 server's HPACK (header
  block decoding and encoding), the HTTP/1.1 server's request parsing
  (request line, header fields, request targets and queries, chunked
  bodies and trailers, and std/http's URL helpers), the Fs path walks
  (create_dir_all, remove_all, create_temp, the working directory), and
  the environments and Windows command lines of child processes are Xo
  (std/native/llrt hpack.xo, http1.xo, fspath.xo, procspec.xo; decision
  0193 step 6), as fast as the C or faster (HTTP/1.1 GETs 13 to 16
  percent fewer instructions, HTTP/2 within 2 percent;
  bench/results/runtime-port-step6-2026-10-13.md). `XO_LLRT_C=hpack`,
  `http1`, `fspath`, `procspec` build the C paths for comparison.
- Fixed: `--backend=arm64` (the Go driver and xo1) failed with
  "internal: reads virtual register N before it is written" on a loop
  that clears a flag and breaks, followed by a test of the flag and code
  that goes on from the loop's index; a block entered through a Bool
  join (`a && b`, `a || b`, such a flag) now reuses only the registers
  of the block that dominates it (gotchas/arm64-vreg-read-before-write-break-flag.md).
- Fixed: a chunked request body with a chunk size of 2^63 or more made
  the native HTTP/1.1 server copy a negative length; an IPv6 request
  host with an IPv4 part written with a leading zero is now rejected as
  the Go backend rejects it.
- **The xo1 golden scripts no longer report show_table as failing**:
  scripts/selfhost-goldens.py (and selfhost-gogoldens.py,
  elf-goldens.py) read want.txt in Python's text mode, which turned the
  raw `\r` show_table prints into `\n`, so the golden "differed" on xo1
  although xo1's output matched it byte for byte. They now read it with
  `newline=''`; internal/diag's TestScriptsReadWantBytes keeps it so
  (gotcha python-text-mode-want-cr.md). No compiler change.
- **The C paths of the ported runtime pieces are gone** (decision
  0198): the Unicode operations (`XO_UNICODE=c`, xo_unicode.c), std/json's
  text (`XO_LLRT_C=jsontext`, xo_json.c), the number text
  (`XO_LLRT_C=num`), and the Str operations (`XO_LLRT_C=strings`), 3,373
  lines of std/llrt. Those settings now select nothing; the Xo versions,
  the default since decisions 0180 and 0193, are the only ones. No pack
  object changes (packs never held these paths).
- **xo for Windows can be built by Xo** (decision 0197 stage 7): `xo
  build --backend=llvm --targets=windows/amd64` (or windows/arm64) now
  cross builds from Linux or macOS when `XO_WINSYSROOT` names a Windows
  sysroot (MSVC's C library and the Windows SDK, e.g. made by xwin)
  and an upstream clang with lld-link is used. xo built this way from
  Linux runs on Windows, passes the 145 Windows goldens, and builds
  itself on Windows to the same output. Fixed: on Windows, `xo` started
  by name from cmd.exe did not find its standard library
  (`fault: prelude type missing: Str`).
- Faster: the self hosted compiler (xo1) compiles selfhost/xo 3.6 times
  faster in 37 percent of the memory (588.86 s to 163.83 s, 26.1 GB to
  9.66 GB on the Mac; bench/results/xo1-speed-2026-10-13.md), with the
  same assembly: liveness and dce by worklists over sparse sets, fewer
  allocations per instruction, insert_rc's liveness and borrow sites
  without per pass maps. On the native backends an empty list literal
  `[]` allocates nothing until its first push (decision 0199), and the
  heap prefetches on each allocation from a free list. `XO_HEAPSTATS=1`
  prints a native program's heap by size class at exit.
- Changed: the xo1 that native builds of the development `xo` run
  (switch point A) is cached on its own inputs (selfhost/, the std
  modules it uses, the `xo` version) in `<user cache>/xo/xo1/bin/<key>`,
  so a change to another std module, the C runtime (std/llrt), or
  third_party no longer rebuilds it (5 to 12 minutes); the std beside it
  is still written from the full embedded set.
- The self hosted toolchain runs on x86-64 hosts: on darwin/amd64 and
  linux/amd64, `xo build|run|test --backend=llvm` (and `--no-gc`, whose
  default backend is LLVM there) go through xo1, which `xo` builds with
  the LLVM backend split into 12 modules without LTO (decision 0178
  stage 7, decision 0196). That xo1 passes the LLVM goldens on both
  hosts and rebuilds itself to a byte identical fixed point on both
  with no Go on PATH. scripts/bootstrap-xo.sh picks the
  LLVM backend on x86-64 hosts; scripts/remote-xo1-x86.sh and
  scripts/xo1-host-check.sh run the check on EC2 and the Intel Mac.
- **More of the native runtime is Xo** (decision 0193 step 5): std/time's
  zone rules (TZif parsing, the POSIX TZ footer, the lookup and Go's
  cache) are std/native/llrt/tz.xo, the C keeping only the zone data
  and the table of loaded zones; a Rune's Display and Debug text and a
  UInt64's text (the leaves of the Debug text of collections) are
  show.xo; the report of a property test's case to the harness is
  report.xo. Output is unchanged (TestTZDiff over every zone of Go's
  database, the new goldens show_table and tz_table, TestNoGCTests).
  `XO_LLRT_C=show,tz,report` builds the C paths for comparison
  (bench/results/runtime-port-step5-2026-10-13.md).
- Fixed: in a native test (`xo test --no-gc`, arm64 and llvm), an http
  request to an in memory server sent after a stop request waited in
  the listener's backlog instead of failing, and under load could end
  the test with `XO-F001: deadlock`; it now fails at once, as on the Go
  backend (gotchas/mem-listener-backlog-after-serve.md). Also fixed: on
  a loaded machine the virtual clock of a native test could move twice
  for one idle instant, so a task woken by the first move saw the time
  of the second (gotchas/virtual-clock-double-kick.md).
- **A native build on macOS needs no C compiler** (decision 0182 next
  steps 1 and 2): `xo build --backend=arm64` (and run, test) now
  assembles and links with Xo's own Mach-O assembler and linker when the
  release's runtime pack covers the program and no `use c` source is
  linked; otherwise it uses cc as before. `--ld=cc` keeps cc, `--ld=macho`
  insists on Xo's linker. Linux hosts keep cc for now. Release archives
  carry Go's zone database as `lib/xo/zoneinfo.zip`, which `xo` reads
  before asking `go env GOROOT`, so programs that name time zones build
  with no Go installed. Fixed on the way: a native build for several
  targets of different OSes (`--targets=darwin/arm64,linux/arm64`) gave
  every target the host's predeclared `target`; each OS now gets its
  own; `xo rtpack --status` on linux/amd64 named linux/arm64.
- **`xo` is written in Xo** (decision 0178, switch point B): the release
  archives ship the self hosted toolchain as `bin/xo`, with
  `bin/xo-gobind` (for `use go`) and `lib/xo/` (std, third_party, the
  prebuilt runtime) beside it; keep that layout, `bin/xo` alone does not
  run. The Go `cmd/xo` only builds the first one: scripts/release.sh
  builds it, it builds the darwin/arm64 `xo`, and that `xo` builds the
  runtime packs, the linux/arm64 `xo` (linked by its own ELF linker, no C
  compiler), and the linux/amd64 `xo` (Go backend).
  `scripts/release-verify.sh` checks an archive on its host; cmd/xo's
  suite passes against the archive's `xo` on darwin/arm64 and
  linux/arm64. Fixed on the way: the ELF assembler's `.file`, glibc's
  `stat` family for binaries linked without cc (glibc before 2.33 has no
  `stat` in libc.so.6), runtime flags turned on by symbol names inside
  string literals, the predeclared `target` of a cross build (it was the
  compiler's), the Go backend and `--no-gc` of the self hosted `xo` on
  an amd64 host, and paths printed by `xo serve` on Linux.
- Windows, decision 0197 stages 5 and 6: native programs wait for
  sockets with AFD polls on a completion port (a round trip stays at
  44 us with 4000 idle connections, where WSAPoll took 11.9 ms; set
  `XO_WINPOLL=wsapoll` for the old poller), read standard input from a
  thread so reads can be cancelled, take the local time zone from the
  system setting (as the Go backend), read the environment as UTF-8,
  report a stack overflow as the Go backend does (`fatal error: stack
  overflow`, status 2), and no longer close a socket when closing one of
  hundreds of open files. The LLVM runtime tests and `xo test
  --backend=llvm` run on Windows; `scripts/remote-windows.sh --batch`
  runs the Windows checks of a batch (scripts/windows-batch.sh). Fixed:
  a native test's client waiting for an in memory listener that was
  freed slept forever (test_shutdown deadlocked on Windows).
- Windows paths (decision 0197 stage 4, std.md 3.1 and 3.5): on
  Windows `Fs` takes `\` as a separator, drive paths (`C:\x`) and UNC
  paths (`\\host\share`) as absolute, and a path rooted at `/` on the
  working directory's drive; `Env.program`, `home`, `config_dir`,
  `cache_dir`, and every path an `Fs` returns use `/`. Native builds
  read the home directory from `USERPROFILE` and the user directories
  from `%AppData%` and `%LocalAppData%` on Windows, as the Go backend
  did. Other OSes are unchanged. All 145 LLVM goldens pass on Windows
  built by the self hosted `xo`.
- Windows, decision 0197 stage 2: native programs run processes
  (`Proc.run`, `Cmd`, `Child`, pipelines) on Windows through
  `CreateProcessW` (PATH and PATHEXT lookup, arguments quoted as Go's
  EscapeArg and on line ends, only the three standard handles
  inherited); XO1504 no longer stops any Windows build. On Windows
  `Child.kill`, cancellation, and `Proc.kill(pid, "KILL")` end a process
  with status 137 on both backends (the Go backend's was 1), and other
  signal names are an `Io` error. The self hosted `xo` builds Windows
  programs too (`--backend=llvm` on a windows/amd64 host, and
  `--targets=windows/arm64` cross builds): 143 of 144 LLVM goldens pass
  built by it, and all 144 build for windows/arm64.
- The LLVM backend builds Windows programs (windows/amd64 host, decision
  0197 stage 1): `xo build --backend=llvm` with LLVM's clang
  (x86_64-pc-windows-msvc, lld) and the MSVC build tools. The runtime's
  POSIX use maps onto Win32 and Winsock (std/llrt/xo_win.c): threads,
  tasks on fibers, faults with deferred code, timers, files, sockets,
  HTTP and TLS, standard input. 140 of 144 LLVM goldens pass on Windows
  Server 2025. A program using processes (Proc) stops with the new
  XO1504 (a std API the native runtime does not support on the target
  yet). A Windows host also cross builds the other Windows architecture
  (`--targets=windows/arm64`: 141 of 144 goldens build and link; none
  run yet, for lack of a Windows on Arm host). scripts/remote-windows.sh
  runs a command on, or holds, a temporary Windows EC2 instance.
- The LLVM backend builds and passes the golden suite on darwin/amd64
  (decision 0196): on an Intel Mac with macOS 26.5.2 the whole
  internal/llvm package passes, TestGolden 143 of 143, with no emitter
  or runtime change. `scripts/intel-mac-test.sh` runs a test command for
  a commit on that Mac. The LLVM tests now drop AddressSanitizer where
  it builds but cannot start, as they did for ThreadSanitizer.
- The WebAssembly backend (decision 0179) coalesces each function's
  locals by liveness and lays out reducible functions as structured
  control flow (block, loop, br) instead of the dispatch loop: the self
  hosted checker's module is 8.3 MB (8.9 MB), runs seven goldens under
  Node in about 0.55 s and 340 MB (2.3 s and 2.1 GB), and checks all 144
  LLVM goldens in a Chrome worker (63 before, the rest overflowed the
  worker's stack). `os.fs.write` works in wasm (WASI `path_open` and
  `fd_write`).
- internal/selfhost scales with cores: every native build, Xo process,
  and Go side comparison draws from one pool of `XO_SELFHOST_JOBS`
  slots (default min(GOMAXPROCS, 4); scripts/remote-full.sh passes the
  core count), builds and the heavy runs also from
  `XO_SELFHOST_HEAVY_JOBS` (default one per 8 GiB of memory, 16 GiB in
  the full tier); heavy runs get a process each, backends and
  comparisons run at once, and the full tier prebuilds every component.
  The full tier takes 3,490 s on r8g.8xlarge with 32 jobs (over 3 hours
  before); scripts/remote-full.sh defaults to r8g.8xlarge (256 GiB).
  `-short` no longer samples the heavy runs (175 s to 31 to 52 s on the
  development Mac).
- The arm64 backend (both emitters) lowers a division or remainder by
  an Int constant to a multiply high and shifts instead of `sdiv`
  (decision 0194): faster, with the same faults (only the constants 0
  and -1 can fault). A negative literal is now a constant there (no
  overflow check). Duration text in Xo is still 1.171x of the C on
  arm64 and 1.087x on LLVM in instructions, so it keeps its C path.
- The self hosted `xo` can be bootstrapped without Go:
  `scripts/bootstrap-xo.sh SEED` builds selfhost/xo with a given xo and
  then with itself twice, with no Go on PATH, and checks the fixed point
  (identical assembly and binary); it passed on a clean Linux arm64
  machine with Go deleted (decision 0178 stage 7). Fixed on the way: the
  self hosted driver run with the default relative `--std` could not
  build the TLS library on an empty cache. The selfhost differential
  tests can record their Go side and replay it
  (`XO_SELFHOST_GOLDENS=record|replay`); internal/progen now gives one
  program per seed. The recording is committed as hashes (6 MB:
  internal/selfhost/testdata/gogoldens), per unit, and per function for
  the SSA, LLVM, arm64, and Go generator comparisons, so a replayed
  mismatch names the function; the mutation generators no longer need
  internal/lexer.
- The self hosted `xo` has `xo rtpack` (decision 0178): the prebuilt
  runtime packs scripts/release.sh ships, byte identical to the Go
  command's. Switch point B's gate passes: cmd/xo's whole suite against
  the self hosted binary laid out as a release, 69 of 71 tests passing
  and the two hidden comparison dumps (ssadump, llvmdump) exempt.
- `xo bind --c` is written in Xo (decision 0178 stage 6,
  selfhost/cli/bind): xo1 binds C headers with the same output and
  cache files, byte for byte, as the Go binder. `xo bind` for Go
  packages runs the new Go helper `xo-gobind` (cmd/xo-gobind), which
  stays Go. The self hosted checker now binds a `use go` package or a
  `use c` header missing from the binding cache, and fetches a module
  version missing from the module cache, before checking again, as the
  Go checker does; xo1 runs `xo publish` and prints the API changes of
  `xo get`. `xo publish` in a module of a repository subdirectory under
  a symbolic link (macOS's /var) now finds its tags.
- Linux fixes from the first full suite run on EC2 (Amazon Linux 2023,
  arm64; bench/results/linux-2026-10-12.md): the native runtime
  unregisters a socket or pipe from epoll when it closes it (a child
  process holding the file kept the registration, and the poller then
  touched freed memory) and makes descriptors close-on-exec at creation
  (SOCK_CLOEXEC, accept4, pipe2); HTTP/2 responses with no header fields
  no longer pass NULL to memcpy; Ed25519's constants initialize once
  (pthread_once) instead of racing; ThreadSanitizer builds on Linux use
  8 MiB task stacks; the arm64 backend's binaries are reproducible with
  gcc as `cc` (a fixed `.file`); the bin cache's copy fallback no longer
  makes a parallel exec fail with "text file busy". scripts/remote-full.sh
  gains `--cmd`, `--hold`, and per-package durations at the end of its log.
- The self hosted `xo` (xo1) closes the gaps of decision 0178's switch
  point B outside stage 6: `build`, `run`, and `test` default to the Go
  backend as `xo` does; std is found beside the binary (lib/xo/std of a
  release) through `os.env.program()`, without XO_STD; `xo check
  --no-gc` reports XO1201; `build --ci`, the workspace check of
  `--release`, and native `test --real` work; `xo lsp` answers hover,
  definition, references, rename, formatting, and semantic tokens as the
  Go server does; `xo replay` reads the rebuilt program's build
  information again. The Go `xo` can build xo1 from its embedded sources
  again (the nested selfhost/cli packages were missing).
- The server commands in Xo (decision 0178 stage 5, selfhost/cli/servers):
  xo1 runs `mcp`, `serve`, `dump`, `replay`, and `lsp` (diagnostics,
  quick fixes, symbols) with the Go servers' responses byte for byte,
  and forwards `check` and `query` to a running `xo serve`. Natively,
  `os.env.program()` builds, and removing from both a `Map[Str, Str]`
  and a `Map[Str, Bytes]` in one program no longer fails the SSA
  verifier.
- `os.proc.kill(pid, signal)` sends a signal (by name: `TERM`, `QUIT`,
  ...) to another process, and `os.net.listen` and `dial` take
  `unix:PATH` addresses for Unix domain sockets, on every backend; an
  attenuated `Proc` must list `"kill"`, an attenuated `Net` lists the
  socket as `unix:PATH`; `FakeProc` records signals (`killed()`) and
  `FakeNet` listens on sockets in memory (decision 0190).
- The core commands of `xo` are written in Xo too (decision 0178 stage
  2): `check`, `parse`, `explain`, `version`, `init`, `fmt`, `fix`,
  `vet`, and `doc` run in the self hosted driver xo1 with the same flags,
  exit codes, and output; the Xo formatter writes the same bytes as the
  Go one on every file of the repository. The self hosted checker now
  reports holes (XO0900). Two types of one name in different modules no
  longer share a generated SSA helper (the native build of such a
  program failed).
- The LLVM backend drops the overflow checks that value ranges prove
  (loop counters, binary search midpoints, operations under a branch or
  after an index), tells LLVM the ranges of loop variables, and inlines
  the functions the arm64 backend inlines (decision 0192): the Unicode
  operations written in Xo are now within 5 percent of their C versions
  on LLVM too.
- std/crypto signs and verifies Ed25519 (RFC 8032, decision 0189):
  `crypto.ed25519_public_key(seed)`, `crypto.ed25519_sign(seed, msg)`,
  `crypto.ed25519_verify(public_key, msg, sig)`, with the results of Go's
  crypto/ed25519 on every backend (native builds compute them in C).
- `archive.untar` skips a PAX global header (the one `git archive`
  writes) instead of failing on it, on every backend.
- Native builds of a program whose packages declare types of the same
  name no longer fail in the SSA verifier when both are printed with
  Debug, encoded as JSON, decoded from SQL, or generated in property
  tests (gotchas/ambiguous-type-generated-function-names.md).
- The module commands (`get`, `mod tidy|accept-effects|clean|proxy`,
  `vendor`, `audit`) are written in Xo too (selfhost/cli/modules,
  decision 0178 stage 4); xo1 runs them.
- A native program that asks whether a stream is a terminal
  (`stdout_is_tty`, `width`) without reading standard input links again
  (the runtime's terminal functions were left out).
- `xo query` and `xo edit` are written in Xo too (selfhost/cli/semantic,
  decision 0178 stage 3): `xo1 query|edit` print what the Go tool
  prints (37 of 37 command lines byte identical on cmd/xo's test
  programs; TestQueryCLI and TestEditCLI pass against xo1). The
  definition hashes of `xo query hash` (decision 0125) are byte identical
  to the Go ones on 270 of 270 modules (13,662 definitions).
- Native builds run the self hosted driver (decision 0178 switch point
  A, approved 2026-10-12): `xo build|run|test --backend=arm64|llvm` (and
  `--no-gc`) execute xo1, the driver written in Xo, which `xo` builds
  once from its embedded sources into the user cache (a few minutes the
  first time). Output, diagnostics, JSON, exit codes, and paths are the
  Go driver's; `XO_SELF_DRIVER=0` restores the Go driver. xo1 gained
  `run`, `xo build`'s flags, several directories, the build directory
  and binary cache, split LLVM builds, `--release`, `--stamp`, and the
  check's diagnostics (stage 1).
- `selfhost/macho` also writes ELF: `macho asm --elf` assembles the
  linux/arm64 emitter's assembly into the object `clang -c` writes (byte
  identical on the 159 arm64 goldens and on xo1), and `macho elflink`
  links it with the linux runtime pack into a dynamically linked glibc
  executable (versioned imports, stubs, TLS relaxation,
  `.eh_frame_hdr`). `xo1 build --target=linux/arm64 --ld=macho` builds a
  Linux program from any host with no C toolchain; every golden runs on
  glibc 2.31 and 2.41 (decision 0182 stage 3).
- The native backends no longer count the element of `for x in <place>`
  or an inner list read through an outer one (`a[i][j]`) when nothing
  changes the container while it is in use (decision 0186): on
  bench/perf/nested the read workloads went from 600,041 retains to 1
  (walk) and from 201,001 to 1 (index2) on arm64, allocations unchanged.
- The arm64 backend (and its Xo twin, byte identical) inlines small
  functions that call others and larger ones with at most two call
  sites, and drops the bounds, overflow, and shift checks that value
  bounds, loop conditions (also through `&&` and `||`), and binary
  search midpoints prove (decision 0184). The Unicode runtime in Xo is
  now within 5 percent of the C path on every bench/perf/unicode
  workload on arm64 (39 percent fewer instructions on mixed script case
  mapping, 42 on Rune case mapping).
- `selfhost/macho`, a Mach-O assembler written in Xo, turns the arm64
  emitter's assembly into the same object `cc -c` writes (every section,
  function, and relocation identical on the 158 arm64 goldens and on
  xo1's own assembly; all 158 golden objects byte identical), 6.8 times
  faster; `xo1 build --as=macho` uses it. Its linker links the objects
  with a prebuilt runtime pack into a signed executable, so `xo1 build
  --ld=macho` needs no C compiler at all for programs without `use c`
  sources (decision 0182).
- The WebAssembly backend's modules are much smaller (decision 0179,
  stage 3): the self hosted checker went from 43.2 MB to 8.9 MB and
  runs under Node in 1.9 s and 2.5 GB instead of 10.7 s and 5.9 GB.
  Large `var` parameters are passed by reference and kept in memory,
  programs where nothing waits keep no suspension frames, field
  releases are one call, locals are shared and renumbered.
  `selfhost/wasm --annotate` attributes a module's bytes to SSA opcodes.
- A WebAssembly backend written only in Xo (`selfhost/wasm`, decision
  0179): `xo1 build --backend=wasm` lowers the self hosted SSA to WAT,
  assembles it with an assembler written in Xo, and links a runtime of
  its own over WASI preview1; no C compiler, linker, or Go toolchain.
  71 of the 133 LLVM goldens run under Node with the output of the
  native backends; the rest (tasks, network, files, time, strconv
  quoting, more of the std runtime) fail the build with a clear reason.
- The WebAssembly backend, stage 2 (decision 0179): the Unicode code
  in Xo (decision 0180) compiles to wasm with the program, and the
  backend's runtime adds the text primitives it calls, number and
  duration parsing, and base64; tasks, scopes, channels, select, Mutex,
  Atomic, timers, and budgets run on one thread under a deterministic
  cooperative scheduler (a waiting task's wasm stack is unwound and
  rewound); `rand` uses WASI `random_get`; files are read through WASI
  (`path_open`, `fd_read`, `fd_readdir`): 116 of the 134 LLVM goldens
  pass, and the network fails the build with a clear error. A module
  carries only the runtime functions it reaches (recursion: 7.5 KB, 16.7
  KB before). Values share wasm locals by liveness, so large programs
  build: the self hosted lexer, parser, and checker run as wasm under
  Node with the output of their go backend builds (the checker: a
  40 MB module); `selfhost/wasm --why` lists every construct a program
  needs that the backend lacks.
- The self hosted driver xo1 (`selfhost/xo`, not the released `xo`)
  builds with the LLVM backend (`--backend=llvm`), runs Go backend tests
  (`xo1 test --backend=go`), and builds `use go` programs on the Go
  backend; every golden suite passes through it (decision 0178, which
  proposes the plan for retiring the Go implementation). The Go code
  generator no longer imports a module's package that the generated
  text does not name (go build failed with "imported and not used" on
  selfhost/xo).
- Native builds (arm64, LLVM, `--no-gc`): the Unicode operations of the
  runtime are written in Xo (decision 0180, the runtime pilot):
  `std/native/llrt/unicode.xo` with generated tables
  (`unicode_tables.xo`) does Str and Rune case mapping, `is_letter`,
  `is_digit`, `is_print`, strconv quoting, and std/regexp's `\pL` and
  `\p{Nd}` ranges; the C runtime keeps two bulk byte primitives. Output
  is unchanged on every backend. ASCII case mapping and quoting are
  faster than before; per rune work on arm64 is 1.45 to 1.8 times the
  C's instructions, so `XO_UNICODE=c` at build time still selects the C
  implementation (compiled only then, never in the prebuilt packs).
- More of the native runtime is Xo (decision 0193, which also orders the
  rest of the port): `std/native/llrt/text.xo` does Int.parse, a
  Duration's text and Duration.parse, a Time's RFC 3339 text and
  std/json's Time parse, and the Debug quoting of Str and Bytes;
  `strings.xo` does Str.replace and the trims. Output is unchanged on
  every backend, and the wasm backend runs the Xo versions. Int.parse,
  Duration.parse, Time text, Debug quoting, and replace retire fewer
  instructions than the C did (Time text about a quarter); Duration text
  does not yet meet the 5 percent bar, so `XO_LLRT_C=text,strings` at
  build time selects the C implementations (`XO_UNICODE=c` still works).
- Int and Float text, Float.parse, Bytes.from_hex, and base64 on the
  native backends are Xo (`std/native/llrt/num.xo`, decision 0193 step
  3), checked line by line against Go's strconv on 336,386 inputs. Float
  text retires under 1/50 of the instructions it did (the C ran snprintf
  up to 17 times a Float), Float.parse about 0.28x, Int text 0.73x to
  0.80x, base64 0.31x to 0.39x. Float.parse on the native backends now
  takes what the Go backend takes: hex floats (`0x1p-2`), underscores
  between digits (`1_000`), and any length. `XO_LLRT_C=num` at build time
  selects the C implementations.
- std/json on the native backends is Xo (`std/native/llrt/jsontext.xo`,
  decision 0193 step 4): the parser, the readers the generated decoders
  use, and the text of strings, Floats, and Bytes, checked against the Go
  backend on about 28,000 inputs. Decoding takes 0.41x to 0.96x of the
  instructions it did, encoding strings about 0.9x, structs about 0.12x,
  and Floats about 1/50 (the C ran snprintf up to 17 times a Float).
  std/json now also works on the wasm backend. `XO_LLRT_C=jsontext` at
  build time selects the C implementation.
- A Go backend build with no go command (`$XO_GO` not executable, or no
  `go` on PATH) now fails with XO1503 naming the fix, instead of a
  "code generator bug" message with no detail (decision 0176).
- `xo1 --phase-times` and `XO_PHASE_TIMES=1 xo asmdump` print the wall
  clock of each compiler phase. The self-hosted arm64 emitter's dead code
  elimination and register allocation liveness no longer copy every MIR
  instruction and bit set per pass: xo1 compiles selfhost/xo with 32
  percent fewer instructions and 45 percent fewer cycles, output byte
  identical (bench/results/xo1-perf-2026-10-12.md).
- The self hosted checker (`selfhost/check`) checks `use go` programs
  from the binding the Go toolchain cached, and reports what the Go
  checker reports for escaping scope handles and task groups (XO0802),
  skipped Go names (XO1102), `edition 2026` (XO1315), unvouched escape
  hatches of dependencies (XO1316), and effects beyond the effect lock
  (XO1317) (decision 0177). `xo check` reports XO1102 with the same text
  whether the binding was just made or read from the cache.
- Native builds (arm64, LLVM, `--no-gc`) have `Net.only` and
  `task.with_budget` (decision 0175): a `Net` carries its attenuation
  lists, and dial, listen, each HTTP request and redirect of a client
  made from it are checked (`sql.open` refuses an attenuated `Net`);
  `with_budget` bounds steps, running time, and allocation (counted
  exactly per task) through polls at loop iterations and at the entry of
  the program's functions, in programs that call it. Output is the Go
  backend's (goldens `net_only`, `task_budget`, `test_net_only`); the
  supply-chain replication's run time rows also block natively.
- Go versions (decision 0176): the Go backend needs Go 1.24 or newer
  (std/rt uses crypto/pbkdf2, maphash.Comparable, http.Protocols);
  `xo build`, `xo run`, and `xo test` read `go env GOVERSION` once per
  process and report the new XO1502 for an older go command. The
  generated go.mod and the `use go` binding workspace get
  `go <min(installed, 1.26)>` instead of a fixed `go 1.26`, so an older
  Go is never made to download a newer one. New
  `scripts/go-version-check.sh` runs the version sensitive tests with
  `GOTOOLCHAIN=goX.Y` (no download without `--download`). Every go
  command the tests run uses Xo's capped Go cache (`build.GoEnv`), held
  by the new TestGoCommandsUseXoCache; `go build` in reducediff_test and
  `go tool objdump` in internal/arm64 used the default cache.
- Native backends: an update of a collection inside a list element
  (`g.blocks[i].insts.push(x)`, `m[i][j] = v`, `rows[i].cells[j].g = v`,
  `rows[i].m[k] = v`, `rows[i].text += "x"`) is in place when the outer
  list is unique, instead of copying the inner collection every time
  (decision 0169, `list.take`): 20,000 pushes 63.6 ms to 0.1 ms on
  arm64. A shared outer list still copies (value semantics).
- The Go code generator in Xo (`selfhost/gen`, decision 0167), compared
  with internal/gen through the new hidden `xo gendump`
  (TestSelfhostGen, TestSelfhostGenMutations): every declaration and
  every whole file identical on the repository runs the Xo checker
  checks. The Xo driver `selfhost/xo` gains `--backend=go`: it compiles
  selfhost/check to the same Go as `xo build` and compiles itself to a
  fixed point. The released `xo` is unchanged.
- LLVM builds can split the IR into modules compiled by parallel clang
  processes: `XO_LLVM_SPLIT=n`, `XO_LLVM_JOBS` (default min(cores, 6)),
  `XO_LLVM_LTO=thin|none` (decision 0168). Builds without the variable
  are unchanged (one module, full LTO). The self hosted compiler's
  tests split (12 modules, no LTO): its LLVM build of selfhost/ssa
  takes 512 s instead of 2,394 s.
- The LLVM emitter in Xo (decision 0166, stages 1 to 3):
  `selfhost/llvm` lowers the self hosted SSA module to the LLVM IR
  internal/llvm prints, compared function by function and module by
  module through the new hidden `xo llvmdump` (TestSelfhostLLVM,
  TestSelfhostLLVMMutations); every module both lower is byte
  identical, and the self hosted pipeline lowers selfhost/ssa to IR
  byte identical to internal/llvm's, from which clang builds a working
  binary (TestSelfhostLLVMEndToEnd).
- Spec audit, fifth pass (bench/results/spec-audit-2026-10-11.md): core
  10.1's `xo build` row lists `--stamp`; core 14 no longer calls
  `std/time` Go backend only. New tests: `xo replay` keeps `--stamp`
  values (cmd/xo `TestRecordReplayStamp`); test_cli and test_term in
  `TestNoGCTests`; formats_toml in `TestGenGoldensNative`.
- Native builds (arm64, LLVM, `--no-gc`) run commands like the Go
  backend (decision 0172): `Proc.cmd` with `dir`, `env`, `set_env`,
  `stdin`, `inherit`, `merge_stderr`; `output`, `run`, `spawn` and every
  `Child` method; `Proc.pipeline` with pipefail; and `Proc.only` and
  `Env.only` are enforced natively (`Env.vars` and `Env.home` too).
  File handles (`open`, `create`, `open_append`), `append`, `copy`,
  `mode`/`set_mode`, `symlink`/`read_link`, `glob` with `**`, and
  `lock`/`try_lock` build natively as well, and so does `std/regexp`
  (Go's RE2 parser and Pike VM ported to Xo: the same matches, groups,
  replacements, and errors; Unicode classes other than `\pL`, `\p{Nd}`,
  `\p{Any}`, `\p{ASCII}` are an error natively for now), and
  `std/archive` (Go's compress/flate, gzip, tar, and zip ported to Xo:
  the same bytes and errors; zip64 is an error natively).
- Log attribution and resource budgets (decision 0173). A log record
  written by a dependency's code names it: `[<module>@<version>]` after
  the level in text, `"module"` in JSON (a field of that name cannot
  forge it), `log.Record.module` in tests; `xo audit` lists each
  dependency's log call sites. `task.with_budget(clock, b, f)` with
  `task.budget(cpu:, alloc:, steps:)` runs f under ceilings on running
  time, allocation, and steps and returns `Err(Exceeded(resource))` when
  one is passed; in a program that calls it, generated Go polls at every
  loop iteration and at the entry of functions that call user code
  (Go backend; native XO1201 planned; programs without a budget are
  unchanged). New fault `XO-F008`. The supply-chain replication blocks 12
  of 17 scenarios (was 10 of 15).
- xo1 (`selfhost/xo`, decision 0174) does what internal/build adds for
  native builds, with the same cache keys (shared caches): the TLS
  library of std/http, the zone data of std/time, prebuilt runtime packs
  and the runtime object cache, `use c` inputs, `--target=linux/arm64`
  (assembly), and `xo1 test`. The self compiled compiler passes all 147
  arm64 goldens; `scripts/selfhost-samebin.py` finds its binaries byte
  identical to `xo build --backend=arm64`'s (147 of 147).
  `scripts/selfhost-goldens.py` passes args.txt, env.txt, and stdin.txt.
- `List[T].with_capacity(n)` (decision 0170, every backend): an empty
  list with room for n elements before it grows.
- The `xo <edition>` line of xo.work is validated as xo.mod's `edition`
  line is (decision 0155): `xo 2026` gets the fixable note `XO1315` and
  `xo fix` rewrites it to `xo preview`; any other unknown name is
  `XO1301`.
- The arm64 emitter in Xo (`selfhost/arm64`, decision 0158), compared
  with internal/arm64 piece by piece through the new hidden `xo
  asmdump` (TestSelfhostArm64, TestSelfhostArm64Mutations): every
  function and every whole file identical on the repository runs both
  SSA builders build completely. `selfhost/xo`, a compiler driver all
  in Xo for the switch-over experiment (`scripts/selfhost-switchover.sh`,
  `scripts/selfhost-goldens.py`); the released `xo` is unchanged.
- `xo get` and `xo mod accept-effects` refuse a version with an
  escape hatch (`use c`, impure `use go`) the main module does not
  vouch for (XO1316) before writing xo.mod or xo.lock; `--accept-effects`
  accepts effects, not escape hatches (decision 0156).
- Shell completions (std.md 14.5, decision 0165): `cli.completion(cmd,
  shell)` returns a bash, zsh, or fish script that completes
  subcommands, flags, and choice values from the declaration, on every
  backend. Command names are now limited to letters, digits, `.`, `_`,
  and `-`.
- Version stamping (core 10.1, decision 0165): `xo build --stamp
  NAME=VALUE` (repeatable; also `xo run`) sets `const NAME: Str = "..."`
  of the main module for that build, on every backend, so `--version`
  can print a version set by the build script. A name that is not such
  a constant is the new error XO1501. Stamps are part of the build
  information, so `xo replay` rebuilds the same program.
- Formats (std.md 16 to 19, decision 0164): `std/csv` (`parse`,
  `parse_maps`, `format`; RFC 4180, any separator) on every backend;
  `std/regexp` (`compile`, `must`, `quote`, `is_match`, `find`,
  `find_index`, `find_all`, `captures`, `named`, `replace_all`,
  `replace_all_literal`, `split`; RE2), `std/archive` (`gzip`,
  `gunzip`, `tar`, `untar`, `zip`, `unzip` in memory; entries leaving the
  root are refused), and `std/toml` (`decode[T: Json]`, `to_json`; TOML
  1.0) on the Go backend, XO1201 (planned) on native builds. A std
  parameter's default may be a rune literal.
- `Env.config_dir()` and `cache_dir()` build natively too (native
  prelude; both SSA builders route them there).
- `std/toml` builds natively too (`std/native/toml.xo`, the same JSON
  text and errors as the Go backend).
- Files (std.md 3.1, 3.5, 8.3, decision 0163), Go backend and MemFs:
  streaming handles `os.fs.open(path)`, `create`, `open_append` (a
  `File` with `read`, `read_line`, `write`, `close`); `append`, `copy`
  (keeps permission bits), `mode` and `set_mode`, `symlink` (a sub
  capability refuses a target that escapes it) and `read_link`, `glob`
  (`*`, `?`, `[...]`, `**`), advisory locks `lock` and `try_lock` (a
  `FileLock`, `flock`/`LockFileEx`); `Env.config_dir()` and
  `cache_dir()` (XDG variables, else ~/.config, ~/Library/..., or
  %AppData%). Native builds report them as XO1201 (planned).
- Terminals (std.md 3.6, 15, decision 0162), on every backend:
  `Stdio.stdin_is_tty()`, `stdout_is_tty()`, `stderr_is_tty()`,
  `width()`, `read_secret(prompt)` (a line with the echo off, for
  passwords), `read_bytes(max)` and `read_all_bytes()` (binary input);
  `FakeStdio.set_tty(width)` and `set_input_bytes(data)` for tests; the
  new `std/term` module: `color_enabled(stdio, env)` (NO_COLOR,
  FORCE_COLOR, CLICOLOR_FORCE, TERM=dumb, a terminal), `painter(...)`
  with `bold`, `red`, ... (plain text when color is off), and `strip`.
- Golden programs of internal/llvm and internal/arm64 read `stdin.txt`
  as standard input, as internal/gen's do.
- Richer processes (std.md 3.8, decision 0161), Go backend and test
  fakes: `os.proc.cmd(name, args)` builds a `Cmd` (`dir`, `env(e)` with
  exactly the variables an `Env` shows, so `Env.only` narrows the child,
  `set_env`, `stdin`, `inherit`, `merge_stderr`) and runs it with
  `output()`, `run()` (on the terminal, returns the exit status), or
  `spawn()` (a `Child` with `write`, `close_stdin`, `read`, `read_err`,
  `read_line`, `wait`, `kill`, `pid`); `os.proc.pipeline(cmds)` pipes
  commands together (pipefail status). A child ended by a signal has
  status 128 + n. `Proc.only` applies to every way of running, and a
  `Cmd` keeps the lists of the `Proc` that made it. `FakeProc` answers
  them from `on_run`. Native builds report them as XO1201 (planned).
- `std/cli` (std.md 14, decision 0160), on every backend: command line
  parsing for tools. `cli.command(...)` with `bool_flag`, `str_flag`,
  `int_flag`, `duration_flag`, `choice_flag`, `strs_flag` (repeated),
  `arg`, `rest`, and subcommands; `cli.parse(cmd, args, env)` returns a
  `Parsed` (typed accessors `bool`, `str`, `int`, `duration`, `strs`,
  `_opt` forms, `arg`, `rest`, `command()`) or a `CliErr` (`Help`,
  `Version`, `Usage`); `cli.parse_or_exit(cmd, os.env, os.stdio,
  os.proc)` prints help or version (exit 0) or a usage error (exit 2).
  Flags fall back to variables (`env:`), read through the `Env`.
- Golden programs may set extra environment variables in `env.txt`
  (internal/gen, internal/llvm, internal/arm64); the arm64 golden runner
  passes `args.txt` too.
- Logging is the effect `log` (decision 0156): `std/log`'s `debug`,
  `info`, `warn`, `error` perform `log`, so a `pub` function that logs
  declares `uses log` (inferred for non-pub functions; `log.configure`
  still `stdio`). std's own records stay ambient within std. XO0701 for
  a missing `log` carries a fix, and `xo fix` added it across the repo's
  programs. The effect label list in diagnostics and ceilings includes
  `log`.
- `xo audit [--json] [--no-gc] [<dir>]` (decision 0156): a supply chain
  report per dependency (effects, xo.lock effects state, ceiling, `use c`
  and impure `use go` with their vouches) plus this module's capability
  attenuations, the capabilities it passes into dependencies (attenuated
  or not), and unused vouches.
- Capability attenuation (decision 0156): `os.net.only(hosts)` (exact
  hosts, `*.domain`, `host:port`; checked for raw dials and listens, each
  HTTP request and redirect of a client made from it, and refused for
  `sql.open`), `os.env.only(names)`, and `os.proc.only(cmds)`, on the Go
  backend and its test fakes. `NetErr.Denied(addr)` and
  `ProcErr.Denied(cmd)` are new variants (an exhaustive `match` needs
  the arm). Native builds report `only` as XO1201 (planned).
- Supply chain (decision 0156): an effect lock by default. xo.lock
  records each dependency's effects (`<path> effects <labels|none>`, the
  union of its pub functions' `uses`). `xo get` and `xo mod tidy` record
  them the first time and narrow them; an update that widens them fails
  `xo get`, `xo mod tidy`, and every load with `XO1317` until `xo mod
  accept-effects [<path>...]` or `xo get --accept-effects` records them.
- Supply chain (decision 0156): only the consuming module vouches for a
  dependency's escape hatches. A required module's `use c` lines and its
  `use go` of Go packages that are not pure need a `vouch <module>
  <version> c "<header>" [uses ...]` or `vouch <module> <version> go
  "<package>"` line in the consumer's xo.mod, else `XO1316`; a
  dependency's own `use c ... uses none` no longer counts. A
  dependency's `use c` binding is now written to the main module's
  binding cache (it failed on the read only module cache before).
- Prebuilt runtime (decision 0157): `scripts/release.sh` builds release
  archives (darwin/arm64, linux/arm64, linux/amd64) with the arm64
  backend's C runtime prebuilt in `lib/xo/rtpack/<os>-<arch>/` (every
  variant of std/llrt and the TLS library, byte for byte reproducible;
  linux/arm64 cross compiled with zig cc for glibc 2.31). A native build
  links the pack's object when its key (the runtime sources and flags)
  and checksum match, else compiles the runtime locally as before;
  `XO_RTPACK=<dir>|off` chooses, and the hidden `xo rtpack` builds or
  inspects packs. The first arm64 build of a small program drops from
  1.94 s to 0.13 s (an HTTPS server 4.27 s to 0.28 s). `cc` still
  assembles and links (decision 0150's "no clang" corrected). The zone
  data of std/time is now `xo_tzdata.c`, compiled beside the runtime.
  A failed local runtime compile, and a missing `cc`, name what to
  install.
- Editions (decision 0155): until 1.0 the only edition is `preview`;
  `xo init` writes `edition preview`, and every xo.mod and xo.work of
  the repository says it. `edition 2026` stays an alias of `preview`
  during the 0.x releases: `xo check` gives the fixable note `XO1315` on
  it, and `xo fix` (also `xo fix --edition=preview`) rewrites xo.mod.
  The compatibility promise of core 13 starts with the first frozen
  edition, named at 1.0.
- arm64 backend: enum parameters of 256 bytes or more of direct calls
  are passed by address too (decision 0153); tags and payloads of enums
  in memory are read in place, and large fields and payloads of read
  only memory are passed on by address (the arm64 build of the self
  hosted SSA builder 5 to 9% faster).
- Self hosting: SSA stage 8 (decision 0150): selfhost/ssa runs the
  passes after the build (pruneUnwind, addLandings, cleanup, InsertRC)
  and the verifier exactly as internal/ssa does; the SSA lowering is
  self hosted. `xo ssadump --stage=verify,mutants` prints the
  verifier's verdicts.
- Self hosting: SSA stage 7 (decision 0150): selfhost/ssa builds the
  test binaries of `xo test --no-gc` exactly as internal/ssa does;
  `xo ssadump --test` prints them.
- Self hosting: SSA stage 6 (decision 0150): selfhost/ssa lowers the
  generic intrinsics (JSON codecs, SQL rows, any, cast, status codes)
  and calls of `use c` bindings exactly as internal/ssa does; the Xo
  checker binds `use c` from the binding cache (decision 0152).
- `use c`: two `use c` lines of one header, one with `uses none` and
  one without, no longer share one binding in a process (the second
  line had the first one's effects).
- Self hosting: SSA stage 5 (decision 0150): selfhost/ssa lowers
  scopes, tasks, `await`, channels, `select`, Mutex, Atomic, std/task,
  os.tasks, and the operations that wait exactly as internal/ssa does
  (0 differences, three backends, 1,900 mutations).
- Self hosting: the go build of the Xo SSA builder is 7 to 9% faster
  (`comparable` copied its list of types per recursive call).
- arm64 backend: struct parameters of 256 bytes or more of direct calls
  are passed by address (decision 0151); `var` ones stay in the
  caller's memory, read and updated in place (decision 0148's
  dataflow), non `var` ones are read in place. The arm64 build of the
  self hosted SSA builder is 5.8 times faster (13.2x to 2.3x the Go
  builder) and half the size.
- arm64 backend: register allocation merges live ranges in one pass
  instead of sorting at every assignment (code generation of
  selfhost/ssa 100 s to 60 s).
- Self hosting: SSA stage 2 (decision 0150): selfhost/ssa lowers
  interface values and calls, Error/Display/Debug values, method values,
  `derive Ord` comparisons, and the generated equality and order helpers
  exactly as internal/ssa does (0 differences, three backends).
- Self hosting: SSA stage 3 (decision 0150): selfhost/ssa lowers Map
  and Set (helpers, methods, literals, `m[k] = v`, loops, Debug text)
  and constants of collection types exactly as internal/ssa does.
- Self hosting: SSA stage 4 (decision 0150): selfhost/ssa lowers
  contracts (`requires`, `ensures`, invariants), `defer` with its
  landings and fault continuations, loop bounds, and real-time sections
  exactly as internal/ssa does; stages 1 to 4 of the SSA builder are
  done.
- arm64 backend: a function past 1 MiB of code failed to assemble
  (`b.hs` to a fault stub out of range); its conditional branches now
  go through an unconditional `b` as tbz already did.
- arm64 backend: an overflow fault of `c + x` (constant left) named the
  operands swapped (`6 + 9223372036854775807`); it follows the source
  order, as on the Go and LLVM backends. Found by `progen.Arith`, now
  widened to Float, Str, List[Int], structs, enums with payloads,
  closures, and edge operands (shifts by 63, the minimum divided by -1).
- Go backend: a float `+`, `-`, or `*` of two literals whose result is
  out of range (`2.5e300 * 1e10`) failed to build (a Go constant
  overflow); it is `+Inf` at run time, as on the native backends.
- Tests: TestArithProperty and TestCompileProperty compare a program's
  exit status, all of its standard output, and all of its standard
  error across backends (was the first line of standard error),
  dropping only what native builds legitimately leave out (frames, the
  deadlock's blocked task list, crash bundle paths). bench/nightly.sh
  runs TestArithProperty on 500 programs.
- scripts/reduce-diff.py shrinks a program while two backends run it
  differently (ddmin over lines, then smaller edits; about 40 s for a
  74 line program); TestArithProperty prints the command for a failing
  program.
- Generated Go no longer repeats a `//line` directive on consecutive
  lines (positions are unchanged), declares the unused task `tk` in
  constants whose value does not need it, or ends a function whose body
  already terminates (an `if`/`else` or `switch` returning in every
  branch, by the Go spec's rule) with an unreachable panic. `match`
  emits no `break` after an arm that returns or jumps, declares its
  label only when an arm breaks to it, emits a catch-all arm as a plain
  block (no `Unreachable` after it), and matches an immutable binding in
  place instead of copying it; a `scope` body that returns skips its
  dead epilogue. The generated Go of every golden program now passes
  `go vet` (it had 108 unreachable code reports) and `gofmt -l`
  (TestGeneratedGoVets), and 11 programs keep a snapshot of their Go
  (TestGeneratedGoSnapshot).
- Generated Go: an exhaustive `match` ends in
  `panic(rt.Unreachable(loc))` (Go needs no trailing panic after it),
  statements after one that never completes are not emitted, `x = x` is
  dropped, and the `_ = x` lines Go does not need are removed (191 to 15
  in the snapshot programs; the last ones, `_ = osv` in XoMain and the
  unused trace of a scope's failure, followed on 2026-10-11: the Os
  parameter is `_` when main does not take it, and the trace is `_`
  when the failure becomes a fault). go vet is clean on the examples, the LLVM
  golden programs, the perf benchmarks, and the self hosted compiler too
  (TestGeneratedGoVetsLarge).
- arm64 backend: a conditional branch whose two targets are the same
  block kept its compare out of the output, while the next block reused
  those flags; it branched on stale flags (wrong `if` results after an
  `if` with identical arms). Found by `progen.Arith`, random integer
  programs compared across the Go, LLVM, and arm64 backends
  (TestArithProperty).
- Self hosting (decision 0150): the order of the remaining stages is
  SSA lowering, arm64 emitter, LLVM emitter, Go code generator, and the
  self hosted compiler takes over native builds on arm64 hosts once it
  builds itself to a fixed point there. `selfhost/ssa`, the SSA builder
  in Xo, lowers the core subset (functions, generics, numbers, Str,
  structs, enums, patterns, loops, calls, closures, Option and Result
  with `?` and error frames, Display and Debug text) exactly as
  internal/ssa does: 0 differences on every function it completes over
  the repository and 400 mutations, on the go, arm64, and LLVM builds
  (53% of the Go builder's functions; maps, interfaces, defer, and
  concurrency are later stages). New hidden `xo ssadump [--stage=build,
  unwind,landings,cleanup,rc]`; `xo typedump --native`; the self hosted
  checker gains native mode.
- arm64 backend: the address of a frame slot past 4095 bytes is made
  with a shifted add (the assembler rejected `add x6, sp, #4808`).
- Go backend: `==` on an enum whose variants have no fields compares
  tags instead of boxing both values.
- Spec 5.2: a receiver that is not `var` is evaluated before the
  arguments, like any operand (the behavior of every backend).
- LLVM backend: enums of 256 bytes or more are passed by reference, and
  values in memory nothing writes during the call (by reference
  parameters, their fields and payloads, box contents and list elements
  under a borrowed parameter) are read in place and passed by address
  (decision 0147); `var` parameters passed by reference stay in the
  caller's memory, with fields read and updated there (decision 0148).
  The self hosted checker's LLVM build went from 1.88 times the Go
  checker's time to parity (5.4 s to 2.9 s for 20 checks of selfhost).
- Native backends: an enum parameter is borrowed unless every path
  consumes it, so tree walks pass nodes down without reference count
  traffic (decision 0149).
- The self hosted checker loads modules as internal/check does (decision
  0141): xo.mod, xo.work, xo.lock, the module cache (read, never
  fetched), vendor/, deny rules (XO1312), dependency rules (XO1301 to
  XO1307), and effect ceilings of dependencies (XO1309). Every
  repository run without `use go` or `use c` (610 of 626) is compared
  and identical on the go, arm64, and LLVM builds, and module mutations
  (ceilings, deny rules, versions, lock lines) give no difference. New
  Go goldens for XO1309: `effect_ceiling_work` (xo.work ceilings) and
  `effect_ceiling_vendor` (require ceilings, vendored).
- `cmd/xoplay`, the compiler half of the xolang.dev playground (decision
  0144): `check`, `fmt`, and `gen` as JSON, built for wasip1 with
  `-tags xo_playground`, which leaves the runtime, native, and LLVM runtime
  sources out of the binary. `build.Generate` is the code generation step
  of `xo build` without a build directory or the Go toolchain.
  `xoplay gen --test` generates test binaries, with `xo_nohttp` when they do
  not reach std/http (`gen.ReachesStd`). The playground underlines
  diagnostics, sets `--seed` and `--explore` for tests, downloads brotli
  compressed assets (22.5 MB instead of 33), and is tested in CI before
  every deploy of the site.
- LLVM backend: struct parameters of 256 bytes or more are passed by
  reference in direct calls, `var` ones written back through the
  pointer, instead of field by field (decision 0145); the self hosted
  checker's LLVM build is about 15% faster.
- The self hosted checker reports naming (XO0101, with the rename fix
  that covers every use of a local), time layouts (XO0420, and the
  XO0177 habit of a date pattern from another language), and the
  checker's other XO0177 habits as internal/check does (stage 8 of
  decision 0141): 587 of 609 repository runs are compared whole and
  identical on the go, arm64, and LLVM builds; the 22 left use `use go`
  or `use c` (16) or break dependency rules the port does not have (6).
- The self hosted checker gives every diagnostic the notes and machine
  fixes of internal/check and internal/parser (stage 7 of decision
  0141): edit distance suggestions, habit notes and fixes, effect call
  chains, previous declarations, missing arms and fields as holes;
  `xo typedump` has a `full` section (the `xo check --json` form), and
  every compared run and mutation gives identical JSON on the go, arm64,
  and LLVM builds. `xo astdump` prints notes and fixes too.
- Notes and fixes attached after more diagnostics were reported are no
  longer lost (`xo check --json`, `xo fix`).
- The self hosted parser resynchronizes after a hard error as the Go
  parser does and reports the same errors with the same recovered tree
  (every file and token mutation compared); the self hosted checker now
  checks runs with parse errors too. `xo typedump` no longer panics on a
  use of an unresolved import.
- arm64 backend: spilled values share stack slots when their live
  ranges do not overlap (frames of long functions shrink up to 8 times;
  the self hosted checker's largest went from 28 KiB to 6.4 KiB), and a
  frame past 28 KiB no longer fails to build: such a function addresses
  its far slots through x28 (decision 0146).
- The self hosted checker checks matches for exhaustiveness (stage 6 of
  decision 0141): XO0301 with the same missing patterns, refutable `let`
  and `for` patterns (XO0303), and the XO0305 warning, as internal/check
  does on every repository module (go, arm64, and LLVM backends).
- The self hosted checker applies the value semantics rules (stage 5 of
  decision 0141): `var` places (XO0501, XO0502), overlapping `var`
  arguments (XO0503), moves (XO0510), lost and stored updates (XO0520),
  split critical sections (XO0804), and unused bindings (XO0110,
  XO0201), with the same diagnostics as internal/check on every
  repository module (go, arm64, and LLVM backends).
- The self hosted parser reports the habits of other languages
  (decision 0087) and the other soft errors as internal/parser does,
  with the same messages and spans, and recovers the same tree, so the
  self hosted checker now checks programs written with Go, Rust,
  Python, TypeScript, Kotlin, or Swift habits and gives the same
  diagnostics (the 107 habit fixtures of internal/fix among them).
- The self hosted checker checks generics, effects, and real-time
  functions (`selfhost/check`, stages 3 and 4 of decision 0141): it
  prints the sigs section of `xo typedump` (type parameters, constraints,
  implicit parameters, declared and inferred effects) and reports XO0402,
  comparability (XO0404), XO0701, and XO1401 to XO1405 as internal/check
  does, on every repository module (go, arm64, and LLVM backends). Effect
  ceilings of dependencies (XO1309) are not ported yet.
- The self hosted checker types every expression (`selfhost/check`,
  stage 2 of decision 0141): inference, literals, operators, expected
  types and implicit conversions, calls with named arguments, fields,
  methods, statics, variants, closures, and the Option and Result rules,
  with the same types as internal/check on every repository module it
  accepts (go, arm64, and LLVM backends) and the same diagnostics on
  modules rejected only for names and types. The names section of `xo
  typedump` now also names the fields, methods, statics, variants, and
  parameters (of named arguments) that identifiers resolve to.
- A call reads a `var` receiver or `var` argument after computing its
  arguments (spec 5.2, decision 0142). On the native backends
  `t.get(t.add(7))` ran `get` without the item `add` pushed, and
  `xs.push(f())` dropped what `f` pushed onto `xs`.
- `NAMES[i]`, a constant indexed by a lowercase name, is an index
  (decision 0143); it parsed as type arguments with an effect argument
  and was XO0407.
- The type checker's name resolution written in Xo (`selfhost/check`,
  decision 0141), the first stage of the self hosted checker: the same
  resolution of every identifier as internal/check on every repository
  module the Go checker accepts (on the go, arm64, and LLVM backends),
  and the same diagnostics on modules rejected only for names. Hidden
  `xo typedump [--section=names,types,sigs,diags] [--each] <dirs>`
  prints what the Go checker resolved, a section at a time
  (bench/results/selfhost-checker-2026-10-10.md).
- An assignment computes its value before it reads the binding it
  stores into (spec 5.2, decision 0140). On the native backends
  `t.objs[o].kids = t.add_kids()` dropped what `add_kids` pushed onto
  `t.objs`.
- Native backends: two modules may declare types of the same name; they
  were one type (a field of one was "not available without a garbage
  collector", or the wrong layout was used).
- Go backend: `??` on a nested optional (`opt.ok() ?? None` where `opt`
  is a `T? ! E`) generated Go that did not compile.
- `XO0401` on an `if` without `else` where a value is expected now has
  a note naming the missing `else`; when the expected type came from a
  sibling branch (a closure ending with `if a { n.add(1) } else if b
  { ... }`), a fix discards the branch values with `let _ =`.
- New error `XO0178` (decision 0136): a line that starts with a binary
  operator (`|| b`, `&& c`, `+ d` continuing the line above) gets one
  diagnostic and a fix that moves the operator to the end of the
  previous line. Before, a leading `||` was taken for a Rust closure
  (a wrong XO0177 fix) and cascaded into XO0160 and XO0175.
- `for b in data` over `Bytes` (spec 3.5, decision 0138) yields each
  byte as a `UInt8`; it was `XO0406`. Go's `for _, b := range data`
  gets the fix `for b in data`.
- `while let` (spec 3.5, decision 0137): `while let Some(v) = q.pop() { }`
  loops while a refutable pattern matches; `while let v = opt` is the
  Option shorthand, as for `if let`. Labels, `continue`, and `bound N`
  work; every backend and the self hosted parser.
- Import paths with a `.` or `..` segment (`use example.com/app/./lib`,
  `use ./lib`) are `XO0158`. They were accepted, and since `deny` rules
  compared the path as written while the loader cleaned it, they got
  past `deny` (decision 0095). The loader and `deny` now both use the
  cleaned path, and `XO0158` is the only error such an import gets
  besides a `deny` match.
- Spec: the grammar defines `PathSeg` (ASCII letters, digits, `_`, `-`,
  `.`), matching the lexer; section 4.1 states that dashes outside the
  last segment need nothing (`use github.com/xo-lang/xo/lexer`). No
  behavior change.
- Real-time functions (spec 6.5, decision 0133): `uses realtime` on a
  function makes the checker reject allocation (XO1401), loops without a
  bound (XO1402), calls of functions that are not real-time, function
  values, and interface methods (XO1403), recursion (XO1404), and
  blocking (XO1405). Native builds defer the frees of a real-time
  section to its end (a 256 entry queue per thread, `XO_RTSTATS=1`
  counts) and fault with XO-F007 when a section allocated. Demo
  `examples/realtime-control`: the tick that drops a 20,000 point
  schedule writes its output in about 0.2 us instead of 30 to 114 us
  (bench/results/realtime-2026-10-10.md).
- Loop bounds: `for x in xs bound N { }` and `while c bound N { }` on
  every backend; a constant range longer than N is XO1402, otherwise
  iteration N + 1 faults with XO-F006, and `xo test` fuzzes functions
  with bounded loops.
- Native TLS: ECDSA P-256 signing and verification run on fiat-crypto's
  verified field arithmetic (vendored at a pinned commit,
  `third_party/fiat-crypto`, decision 0134) instead of Mbed TLS's bignum
  code: signatures byte identical, 4.8 times faster (23 us), a full
  HTTPS handshake on the native server takes 251 us of CPU (was 354; Go
  backend 227).
- `bench/perf/http/run.sh` takes `CONFIGS=xo-base-llvm` with
  `XO_BASE=<xo binary>` for before and after runs of the LLVM backend.
- `xo build --hybrid`: loops in Go assembler poll for preemption at every
  back edge (decision 0131), so a long hybrid loop no longer holds up the
  GC's stop the world or other goroutines on its P (11.6 s to 0.058 ms
  during an 11.5 s loop); the hybrid benchmarks are 0 to 7 percent slower
  than before (median 2), still 9 to 31 percent faster than the Go
  backend.
- `xo build --hybrid` compiles loops of programs that start tasks (was
  "no assembly": an RC verifier error on the task runner).
- `bench/perf/hybrid/run.sh` takes `XO_BASE=<xo binary>` to compare two
  compilers' hybrid builds in the same interleaved runs.
- The parser written in Xo (`selfhost/parser`, decision 0127): the whole
  grammar, built with the Go, arm64, and LLVM backends; for every file the
  Go parser accepts it prints the same syntax tree dump, and it rejects
  every file the Go parser rejects (repository, std, spec blocks,
  generated programs, token mutations). Its LLVM build parses 1.3x faster
  than internal/parser (bench/results/selfhost-parser-2026-10-10.md).
- Hidden `xo astdump [--sig] [--bench=N]`: the canonical syntax tree dump.
- arm64: functions with frames up to 28 KiB build (probed a page at a
  time; was a "frame too large" error past 4000 bytes), and values of
  80 or more words no longer fail to assemble (decision 0128).
- The program generator of the compile property test is the package
  internal/progen.
- Native test binaries now report test_once, test_logs, and
  test_shutdown byte for byte as the Go backend (`TestNoGCTests` runs
  them): a fault in a `task.once` function is stored and raised again
  in every caller; `log.configure(os.stdio, ...)` in a test writes
  records to the fake standard error (still kept for `testing.logs()`);
  `os.proc.set_grace` before `testing.run_main` sets that run's grace
  period, and a third signal makes `run_main` return 130 (with
  `exit_code()` `Some(130)`) instead of ending the test binary.
- `==` on `http.Request` works on the native backends (was XO1201): it
  compares the six spec fields and ignores typed request values, as on
  the Go backend (decision 0112 note; internal/llvm golden `request_eq`).
- internal/llvm `TestGolden` runs `fault_defer_chain` and `request_eq`
  under `-short` too.
- Tests for items that had none: native TLS session resumption
  (`TestTLSDiff`, TLS 1.3 and 1.2), decision 0118's reader handoff,
  scope pruning, and magazines (std/llrt/testdata/tasks.c), and decision
  0098's binary trimming (internal/build `TestGoBinaryTrimming`).

## v0.9.0 (2026-10-10)

Spec draft 0.9.

- Module proxies (decision 0126): `XO_PROXY` lists proxy URLs, `direct`
  (git), and `off`, with Go's fallback rules (comma after 404/410, pipe
  after any error; default `direct`), and `XO_NOPROXY` patterns go to
  git. The read only protocol serves `@v/list`, `.mod`, `.zip`, and
  `.lock` per module; `xo mod proxy serve [--fetch] [<cache dir>]`
  serves a module cache and can fill it from git, as a team cache.
  Proxied trees are checked against xo.lock exactly as git fetches are.
- Checksum log (decision 0124): with `XO_SUMDB=<name>+<id>+<key>
  [<url>]`, the first fetch of every module version must match the
  log's record, be in its signed Merkle tree, and extend every tree the
  module cache saw before; otherwise `XO1313` and nothing is cached. An
  unreachable log or malformed settings is `XO1314`; `XO_NOSUMDB` keeps
  private modules out. The default stays `off` (no public log yet).
- Definition hashes (decision 0125, the last step of 0086): `xo query
  hash <name>` prints a content hash per top level definition that
  survives renaming locals and changes with what the definition, or one
  it calls in the module, computes. `xo publish --check` lists the
  definitions (private ones too) changed since the last tag, including
  those changed only through a helper, next to the API comparison.

- std/http speaks HTTP/2 over TLS on every backend (decision 0121):
  `with_tls` servers and `https` clients agree on `h2` by ALPN, plain
  `http` stays HTTP/1.1, and nothing in the API changes. Requests of a
  connection run at once, each as a task; a fault in a streamed body
  resets only its stream. The native backends implement it in C (frames,
  HPACK, flow control) with net/http's limits (250 streams, the header
  list limit with 431, the rapid reset limit) and its error texts, and
  their client keeps HTTP/2 connections for later requests as Go's does.
  Over one connection the native server does 87.8k requests per second
  in the HTTP benchmark, the Go backend 58.2k
  (`bench/results/http2-2026-10-10.md`).
- Native test binaries (`xo test --no-gc`, decision 0120): property tests
  and `testing.gen` work, with the Go backend's generated values for a
  seed, the same failing case, and the same shrunk input in the report.
  A `Set` or `Map` keyed by a sized integer (`Set[Int8]`) now builds
  natively. `xo test --real` gives native tests real capabilities for
  the effects they declare (`fs`, `fs.read`, `fs.write`, `net`, `clock`,
  `env`, `stdio`, `proc`), as on the Go backend.
- Native backends: deferred code that faults no longer skips the rest
  of the cleanup. The deferred code registered before it and that of
  the blocks around it runs, the last fault is reported, as on the Go
  backend (core 3.5, decision 0085 amendment), and a task that caught
  such a fault with `task.isolate` sees cancellation again (it could
  deadlock before).
- LLVM backend (decision 0119): generated code is compiled for the same
  CPU and features as the C runtime (clang's defaults): LSE atomics for
  shared reference counts on darwin/arm64, outline atomics (LSE when the
  CPU has it) on Linux arm64. HTTP benchmark +3.5 percent.
- Native `Mutex` (decision 0118): a writer's release hands the lock to
  the readers waiting, so they no longer wake only to park again: a
  contended readers and writer load (`bench/perf/conc` `rwmutex`, new)
  went from 967 to 131 ms and from 6.3 to 0.25 s of CPU. Long lived
  scopes (the native HTTP server's connections) no longer keep every
  finished task until they close, and the native allocator moves freed
  blocks between threads, so a server's memory stays flat (28 MB instead
  of 295 MB after 300k TLS connections).
- Native HTTPS (decision 0117): full TLS handshakes about 1.6 times as
  fast and at half the CPU (9.7k to 15k per second in the HTTP benchmark,
  Go backend 17k): X25519 key shares through HACL*, faster P-256
  inverses, a spinning lock for Mbed TLS's key store, SHA instructions.
  The native server now sends session tickets as Go's does (TLS 1.3
  resumption with ECDHE, TLS 1.2 tickets; keys rotate daily), so
  returning clients skip the certificate signature. `bench/perf/http`'s
  loadgen has `-resume` (`RESUME=1` in run.sh).
- `xo lsp` (decision 0114): a Language Server Protocol server with
  diagnostics and their fixes as quick fixes, hover (signature, doc, or
  type), definition (into std too), references, rename, document
  symbols, semantic tokens, and formatting. The VS Code extension starts
  it; ```xo fences in Markdown are highlighted.
- VS Code syntax highlighting (decision 0113): `editors/vscode/` registers
  `.xo` files with a TextMate grammar covering spec section 1 (keywords,
  contextual words, interpolation, raw and bytes strings, durations, sets,
  effects in `uses`). Install by symlinking it into `~/.vscode/extensions`.
- `use c "<header>" [link "<lib>"]... [as name] [uses ...]` on the
  native backends (decisions 0093 stage 2 and 0116): bindings generated
  from the header with clang (`xo bind --c`), scalars, Str, Bytes with a
  length, flat structs, and opaque handles at the boundary, the `ffi`
  effect unless the line narrows it, XO1104/XO1105 for headers and names
  that do not bind, XO1201 on the Go backend. Calls are not recorded
  yet (native builds do not record).
- Decision 0111: passing one variable, or overlapping places (`x` and
  `x.f`, `xs[i]` and `xs[j]` unless both indexes are different
  literals, a `var` receiver and an argument naming it), to two `var`
  parameters of one call is `XO0503` on every backend; the native
  backends no longer report XO1201 for it.
- Decision 0112: a value that holds a handle (`Mutex`, `Atomic`, `Chan`,
  `Task`, `Scope`, `Listener`, `Conn`, `task.Group`, the std/http and
  std/sql handles, the test fakes) or a function value is not
  comparable: `==`/`!=`, Map keys, Set elements, `derive Eq`/`Hash`, and
  `T: Eq`/`Hash` arguments are `XO0404` with a note naming the field
  that holds it; `derive Ord` already was. The checker now looks into
  struct fields and enum payloads for `Eq` (it looked only at type
  arguments).
- Native backends (decisions 0107 to 0109): `Proc.run`, `os.tasks` (a
  scope around main and around each test), method values
  (`let f = x.method`), `map_concurrent_until`, base64,
  `Range.to_list`, `Rand.shuffle`, `target` (a compile time constant),
  and in native test binaries MemFs (every method, `fail_next`, case
  sensitivity, `files`), FakeProc `run` and `on_run`, `os.proc.exit`
  inside `testing.run_main`, and `run_main` of a main that cannot fail.
  Fixed natively: a receive arm after an `after` arm lost its value; a
  `?` in a closure printed the function's frame name without
  `.closure`, and one in a `Mutex.with` closure none;
  `FakeClock.advance` returned before the tasks it woke ran; the
  success type of `Err(e)?` was XO1201. One binding passed to two `var`
  parameters is now XO1201 natively (the Go backend shares it, the
  native backends copied it).
- TestCompileProperty (decision 0110): random checker valid programs over
  the optional syntax must build on the Go backend and with `--no-gc`,
  and run alike.
- Fixes from Codex r3: a `select` arm that receives without binding the
  value no longer generates Go that fails to compile; the "propagate with
  ?" fix is offered only where `?` can propagate; help notes for XO0205
  in closures and for passing `TestOs` where `Os` is expected.
- Native backends (`--no-gc`, LLVM and arm64): interface types as values
  (decision 0100): dynamic dispatch, adapters for methods that cannot
  fail, error conversion, interface to interface conversion, Display and
  Debug of the dynamic value, and `==`; `x.debug()` on any value.
- Native backends: newtypes (`Email("x")`, `e.0` read and assigned,
  `Email(p)` patterns, Debug, `==`, Map keys) and list patterns
  (`[]`, `[a, .., z]`). Fixed: an or pattern whose alternatives bind the
  same name (`Leaf(v) | Node(left: v, ..)`) read the first alternative's
  binding natively, a stale value when another alternative matched.
- Native backends (decision 0101): Float32, `Secret[T]` redacted in every
  output path, `Buf[T]`, `<` on `derive Ord` types, `Int32.try` and the
  other sized `try`s, `Int.pow`, `clamp`, `min`/`max` on Str, Set union,
  intersect, difference, `Map.filter`, `List.insert`, `remove_at`,
  `indexed()`, `xs + ys`, std defaults (`crypto.token(r)`,
  `Chan.new()`), `get_or_fault` on any key type, builtin collections
  through interfaces, shorthand field patterns. `==` on a value holding
  a function or runtime handle outside an interface is now XO1201
  natively (it failed in code generation). New test
  TestGenGoldensNative runs 66 internal/gen goldens on Go, LLVM, and
  arm64 and compares them.
- Native backends: `std/path` (std/native/path.xo), `task.semaphore`,
  `task.once` (a fault in its function is not stored natively: the next
  caller runs it again), and `task.map_concurrent`
  (std/native/task.xo); Debug text of `Result[T, Never]` values. Fixed:
  natively, a task whose value is a Result failed its scope when that
  value was an `Err`; shorthand struct patterns `Bag{items}`.
- Native backends (decision 0102): every Fs method and attenuation
  (`sub`, `cwd`, `read_only`, `write_only`, escapes `Denied`),
  `Stdio.write`, and standard input reads (`read_line`, `read_all`,
  `lines`) that a cancellation or a stop request ends with
  `IoErr.Canceled`. Fixed natively: `task.with_timeout` returns
  `TimedOut` when its closure finishes after the deadline without a
  cancellation point, as on the Go backend.
- Native backends: error frames (decision 0104): each `?` records the
  function, location, and parameters lazily, and main's error report
  prints `  at ...` lines identical to the Go backend's.
- Native Fs and standard input code is compiled into a program only when
  it calls them (XO_FS, XO_STDIN; hello world unchanged). Fixed: hybrid
  builds (`--hybrid`) declared a Bool result's argument size rounded up
  (go vet -asmdecl).
- `xo test --no-gc`: `FakeStdio.set_input` feeds the reads; fixed a hang
  after `FakeProc.signal_after` fired (the virtual clock stopped moving).
- Native backends: all of `std/time` (decision 0094; std/native/time.xo
  and std/llrt/xo_time.c, a port of Go's TZif reader and zone lookup):
  zones with the same per use embedded data (or `--tzdata=system`), civil
  time, gaps and overlaps, layouts, strict parsing with the same error
  texts and faults; also `Duration.from_secs`, `scale`, `ceil_seconds`,
  `Time.parse_rfc3339`, and `Time.UNIX_EPOCH` as a value. Programs that
  do not use std/time do not grow. TestTimeDiff compares about 70,000
  lines with the Go backend. Fixed: the arm64 backend failed to assemble
  functions over 8192 instructions (`tbz` range).
- HTTPS in std/http on every backend (std.md 4.6, decisions 0105 and
  0106): `http.tls_cert(cert_pem, key_pem)`, `Server.with_tls(certs)`
  (SNI picks among the certificates), `Client.with_roots(pem)`, and
  `TlsErr`. The native backends (`--no-gc`) speak TLS 1.2 and 1.3 through
  Mbed TLS 4.1.1 (vendored in `third_party/mbedtls`, built once per
  compiler into the user cache, linked only into programs that use
  std/http), verify against the system's roots on macOS and Linux, and
  report Go's error texts; an `https` URL is no longer `XO1201` there.
  std/http speaks HTTP/1.1 only, also over TLS: the Go backend's client no
  longer negotiates HTTP/2. Failed TLS handshakes are not logged.
- `bench/perf/http/run.sh`: `SCHEME=https` serves the Xo configs over TLS
  and `NEWCONN=1` opens a connection (and a handshake) per request.

## v0.8.0 (2026-10-09)

Spec draft 0.8.

- Modules (decision 0086 steps 1 and 2): `require <path> <version>` of Xo
  modules, minimal version selection, git fetch into a read only module
  cache, `xo.lock` hashes verified on every build, `xo get`, `xo mod
  tidy`, `xo vendor`, `xo mod clean`, `--offline`, and `xo.work`
  workspaces (`--workspace=off`). Diagnostics XO1301 to XO1308.
- Codex r2 first run failures: `XO0175` for several match arms on one
  line has a split fix and no longer cascades into a false `XO0301`;
  `.display()` works on every `Display` type (derived, std errors,
  builtins); a closure that never completes infers `Never` instead of
  `XO0402`.
- Effect ceilings and checked semver (decision 0086 steps 3 and 4):
  `require <path> <version> uses none` in xo.mod and `use <dir> uses ...`
  in xo.work (XO1309 at a call above the ceiling), API and effect diffs
  from `xo get` (and `xo get -u`), `xo publish [--check]` against the
  previous tag (XO1310, XO1311; prints the tag command, never pushes),
  `xo init`, `/vN` major version module paths, and `xo serve` noticing a
  new or changed xo.work above the directories.
- `std/time` (decision 0094, Go backend): zones with per use embedded
  data (`--tzdata=system`), civil dates and times with explicit daylight
  saving gaps and overlaps, layouts with named fields checked at compile
  time (XO0420; XO0177 for `{yyyy}`, `%Y`, `2006-01-02` habits).
- Import direction rules (decision 0095): `deny <pkg> -> <pkg>, ...`
  lines in xo.mod with `/...` patterns, checked at every `use` line
  (new code XO1312; a rule naming no package is XO1301), kept by `xo mod
  tidy`; `xo query imports` and `xo query deps` list the `use` lines
  (also in the MCP `query` tool).
- std/time error text (std.md 13): `ZoneErr` and `CivilErr` display as
  sentences (`unknown time zone "Mars/Olympus"`, `2026-03-08T02:30:00
  America/New_York does not exist (skipped by a daylight saving
  change)`) instead of the derived `Skipped(at: ...)` form, matching
  `ParseErr` and `LayoutErr`.
- Newtypes (decision 0097, spec audit gap 4): `e.0` reads the underlying
  value and `Email(s)` destructures it in `let` and `match`.
- `xo check --fix` (decision 0096): applies the unambiguous machine fixes
  (as `xo fix`), reformats, then reports what remains plus an `applied`
  list; the MCP `check` tool takes `fix`, and the bench harness agent
  loop uses it while still scoring first runs as written and after fix.
- Go backend output (decision 0098): hello world 7.9 to 3.6 MB, Go build
  cache growth per program 34 to 2.9 MB, compile memory 286 to 123 MB.
  Binaries carry no DWARF or symbol table (`XO_GO_DWARF=1` keeps them for
  a debugger); programs that do not import std/http do not link net/http.
- Spec audit second pass: `x.debug()` works on every value (std.md 1;
  was XO0601 on concrete types); new tests for single field positional
  variants, `Secret` redaction in Debug and log fields, `target` at run
  time, `Stdio.write`, `Fs.cwd`, `Fs.case_sensitive`, a real `Proc.run`,
  `XO-F005`, `xo test --real`, and byte identical rebuilds (spec 12.1 now
  says "in the same directory").
- Modules in repository subdirectories (decision 0086): a module path
  `github.com/acme/tools/cli` is the directory `cli/` of the repository
  `github.com/acme/tools`, versioned by tags `cli/vX.Y.Z` (as Go);
  fetch, MVS, xo.lock, `xo vendor`, `xo get`, and `xo publish [--check]`
  (prefixed tag command) handle it; nested modules are left out of a
  module's tree and hash.
- Go calls in record and replay (decision 0093 stage 1): `--record`
  records `use go` calls whose arguments and results are values (an
  argument hash and the results) and `xo replay` answers them without
  calling Go; calls with a Go handle or a callback run again and the
  replay reports ``re executed foreign call `<name>` ``; pure std
  packages and xo.mod `replay rerun go <path> [names]` lines are not
  recorded. Binding format v5; traces gain `"foreign": 1`, and older
  traces still replay (every Go call runs again).
- Release builds (decision 0099): `xo build --release` compiles out
  `requires(debug)` and `ensures(debug)` on every backend and reports
  XO1308 for workspace overrides; `--ci` does not imply it.
- Lazy error frames (decision 0092, Go backend): frames keep copies of
  the parameter values and format them, bounded to 64 bytes, only when a
  trace is printed. 1,000,000 errors through 5 frames: 0.93 s to 0.10 s
  with short parameters, 2.78 s to 0.10 s with 90 byte ones; error output
  unchanged. `xo build --release --error-args=false` drops the values.

## v0.7.0 (2026-10-09)

First tagged release. Spec draft 0.7.

- Language: request scoped arenas by default, `use go` packages, two
  phase shutdown, `Mutex.with_read`, `BytesBuilder`, rune and integer
  conversions, native contracts and fault unwinding, habit diagnostics
  (XO0177), `clock.sleep_or_cancel`, cancellable stdin, tuple JSON,
  `Duration.parse` (decisions 0041 to 0088).
- Backends: Go (default), LLVM, native arm64, `--no-gc`, `--hybrid`.
- Toolchain: `xo version`.
- Planned before 1.0: modules and workspaces (0086), `std/time`, native
  TLS, and decisions on the Appendix B questions.
