# std/big changes

## 2026-12-05: perf: text in a power-of-two base is linear without division (task #874)

- Kind: perf
- Commit: this push
- Found by: the scaling evidence of task #874 (decision 0769): text(16) of 8,000,000 bytes took 880 ms, 93% of it in the divisor conversion (XO_PROF=cpu: convert_words, nat_divmod_basic)
- Go reference: go1.26.11 math/big natconv.go, nat.itoa's power-of-two branch
- Test: std/big_test.xo "a power-of-two base prints in linear time (task #874)" (64,000,000 hex digits under 2 s: fails before, passes after) and "power-of-two bases print words, word edges and signs as the divisor path did (task #874)"
- Shipped in: not yet released

`BigInt.text(b)` for b in 2, 4, 8, 16 and 32, on a number of more than
one word, now reads each digit's bits from the words with a shift and a
mask, a digit that spans two words included. The output is unchanged; 16
million hex digits take 23 ms where they took 880 ms on the Mac.

## 2026-12-03: test: Go's math/big test tables ported to std/big's tests (task #1297)

- Kind: test
- Commit: this push
- Found by: task #1297 (DeepSeek trial, owner 2026-12-03)
- Go reference: go1.26.11 math/big (intconv_test.go stringTests; int_test.go bitLenTests, int64Tests, expTests, bitwiseTests, notTests, tzbTests, lshTests, rshTests, cmpAbsTests, gcdTests, quoTests, divisionSignsTests, bitsetTests, modInverseTests; rat_test.go ratCmpTests, ratBinTests; ratconv_test.go setStringTests, setStringTests2, floatStringTests; floatconv_test.go TestFloatSetFloat64String)
- Test: std/big_test.xo, 15 tests over 355 Go table rows plus 117 float literal rows; `xo test --std-module=big` 22 passed
- Shipped in: not yet released

No std/big behavior changed. Two Go rows are left out: Exp with a negative
exponent and no inverse (Go answers nil, std/big faults, as its doc says)
and TestZeroRat's division by zero (Go panics). Float.SetString compares
values and sign bits against `Float.parse(want)`, as Go compares Cmp and
Signbit against the float64, since a BigFloat's `text('g', -1)` is not
float64's shortest text for a denormal (`5e-324` parses to a different
53-bit value than the f64 bits).

## 2026-12-02: perf: BigInt add, sub, a one word multiply and a small shift of positive values work on the key directly

- Kind: perf
- Commit: this push
- Found by: task #1183 (bench/perf/clbg pidigits 4.32x of Go, task #1180)
- Go reference: Go 1.26 math/big (arith.go addVV, subVV, mulAddVWW, shlVU; bits.Add64, Sub64)
- Test: std/big_test.xo "positive add, sub, word multiply and small shift paths carry, borrow and trim as math/big" (17 cases of 1 to 10 words, expected values from Python's integers)
- Shipped in: not yet released

Adding two positive BigInts, subtracting a smaller positive one, multiplying a positive one by a one word positive one and shifting a positive one left by under 64 bits now write the result's key directly, instead of copying both keys into limb lists and back. The add and multiply loops take four words a round through one carry chain (cpu.adc). The word helpers add_ww and sub_ww use cpu.adc and cpu.borrow, not compares. Lists that are filled completely are no longer zeroed first. bench/perf/clbg pidigits 10000: `xo bench --ab` on linux/arm64 host 1 gives 0.337 of the time before (4120 to 1387 ms, 95% interval 0.335 to 0.339). On the Mac it is 1.37x of Go, down from 4.32x.

## 2026-11-24: fix: BigFloat.sqrt of a long mantissa at a small precision no longer faults

- Kind: fix
- Commit: this push
- Found by: task #867, the owner's v0.55.1 evaluation (decision #380)
- Go reference: Go 1.26 math/big (sqrt.go sqrtInverse)
- Test: std/big_test.xo ("sqrt of a long mantissa at 53 bits answers as Go's math/big"): 3^400 at precision 1000, its root at 53 bits, Go's text; it faulted before the fix
- Shipped in: not yet released

`x.sqrt(prec: 53)` of an operand whose mantissa is longer than the fixed width path's words indexed past them (repro b56). Such an operand takes the general path, which gives Go's 0x.feac31e1f58238p+317.

## 2026-11-19: perf: parse of a power-of-two base is linear

- Kind: perf, security (denial of service)
- Commit: this push
- Found by: task #241 (owner's v0.51.1 evaluation, b46: 800,000 hex digits took 2.6 s)
- Go reference: math/big natconv.go nat.scan (bases 2, 4 and 16 packed into words)
- Test: std/big_test.xo "a power-of-two base parses in linear time" (16,000,000 hex digits; times out at 60 s before, the module's 5 tests take 1.1 s after) and "power-of-two bases round trip"

Native `parse` in base 2, 4, 8, 16 or 32 multiplied the number so far by
each group of digits, quadratic in the length. It now checks the digits
and separators as before, then packs each digit's bits into words from
the last digit, linear in the length. Bases 8 and 32 are linear too,
where math/big is still quadratic. The Go backend calls math/big.

## 2026-11-19: fix: parse_float reports exponent overflow before trailing text

- Kind: fix
- Commit: this push
- Found by: task #241 (owner's v0.51.1 evaluation, b47)
- Go reference: math/big floatconv.go Float.scan and Float.Parse
- Test: std/big_test.xo "parse_float reports exponent overflow before trailing text" (fails before: "expected end of string, found 'p'")

Native `parse_float("1e812830353317p5")` reported the trailing "p5"; Go's
scan checks the exponent range first, so the error is "exponent
overflow". A zero mantissa is not range checked, as in Go, so
"0e812830353317p5" still reports the trailing text. The Go backend
calls math/big.

## 2026-11-19: fix: BigFloat add and sub of far apart exponents keep Go's precision (Go backend)

- Kind: fix
- Commit: this push
- Found by: main red after 308558569 (TestStdCorpora/go/bigfloat, task #434)
- Go reference: math/big Float.Add and Sub at precision 0 (the larger operand precision)
- Test: corpus bigfloat "Float add is Go's" and "Float sub is Go's" (fail before); golden bigfloat_far_exps
- Timing: none

On the Go backend, an add or sub whose small operand stood in as a sticky
bit took 53 bits of precision from that stand in, so a result at
precision 0 could be 53 or 64 bits where Go gives 65.

## 2026-11-18: fix: BigFloat add and sub of far apart exponents on the Go backend

- Kind: fix
- Commit: this push
- Found by: task #242 (owner's v0.51.1 evaluation, b48: 25-big corpus)
- Go reference: math/big float.go uadd and usub (the sticky bit of the rounding)
- Test: internal/gen TestGolden/bigfloat_far_exps (fails before: a nil pointer fault inside math/big), answers from native's port

On `--backend=go`, BigFloat add and sub called math/big with both
operands, and math/big shifts the larger mantissa by the exponents'
distance: about 2^32 bits for exponents at Go's range ends, which took
minutes or faulted. An operand wholly below the other's lowest bit and
the result's rounding bit is now passed as one bit just under both,
which rounds the same at every mode. Native was right.

## 2026-11-18: perf: multiply rows on x86-64 with MULX, ADCX and ADOX

- Kind: perf
- Commit: this push
- Found by: task #271 (bench/perf/big exp 1.13 of Go on linux/amd64; the rows were 80% of its time)
- Go reference: crypto/internal/fips140/bigmod nat_amd64.s addMulVVW (the ADX path)
- Test: std/native/llrt cpu_test (mac_row_adx is its body for lengths 0 to 40, where the CPU has ADX); bench/perf/big outputs same as Go on linux/amd64
- Timing: bench/perf/big on the linux/amd64 host, exclusive, 9-run medians, 3 rounds: exp 0.981, 0.979, 0.986 of Go (1.129, 1.122, 1.130 before); mul 0.84 (0.89), quorem 0.67 (0.69), text 0.69 (0.76), parse 0.58 (0.60)

bigmod's mac_row, the inner loop of Montgomery multiplication, runs Go's
addMulVVW kernel on x86-64 CPUs with ADX and BMI2: one MULX a word, the
carry word on the CF chain (ADCX) and dst's word on the OF chain (ADOX),
4 words a step. Other CPUs keep the unrolled loop. Output is unchanged.

## 2026-11-17: perf: BigFloat.mul reads both mantissas from their keys

- Kind: perf
- Commit: this push
- Found by: task #89 (std/evidence/big/perf.md: bench/perf/bigfloat mul 1.262 of Go, the module's worst)
- Go reference: math/big float.go umul (one product list, rounded in place)
- Test: internal/stdtest TestStdCorpora big, bigfloat, bigrat, randbig (go, arm64, llvm) and the module tests; output unchanged
- Timing: bench/perf/bigfloat mul on linux/arm64 host 1, xo bench --ab 3 rounds: 0.66 of before (95% interval 0.547 to 0.689; 17.71 to 11.69 ms); std/evidence/big/perf.md worst Xo / Go 1.028 (was 1.262), bigfloat mul 0.830 of Go

The product of two BigFloat mantissas is one list: the second
mantissa's limbs are decoded into its tail, the multiply rows read them
there, and the tail and zero top words are cut with one store of the
length instead of a pop a word. Before, the second mantissa was decoded
into a list of its own on every multiply.

## 2026-11-17: perf: BigInt.text's decimal digit loop

- Kind: perf
- Commit: this push
- Found by: task #4 (bench/perf/big text)
- Go reference: math/big natconv.go convertWords
- Test: internal/arm64 TestBigTextFast (instruction ceiling 880M for 20,000 texts of a 2048 bit number; 931,953,259 before, 836,024,541 after on the Mac)
- Timing: bench/perf/big text on linux/arm64 host 1, xo bench --ab 3 rounds: 0.935 of before (95% interval 0.93 to 0.959; 5.089 to 4.76 ms)

convert_words' base-10 loop splits each word into digits with wrapping
operations and bounds hoisted out of the loop, as Go's convertWords.
Output is unchanged.

## 2026-11-16: feature: BigInt in JSON (decision 0673)

- Kind: feature
- Commit: this push
- Found by: task #89: stdaudit gaps big.Int.MarshalJSON, UnmarshalJSON
- Go reference: math/big Int.MarshalJSON, UnmarshalJSON, UnmarshalText (Go 1.25)
- Test: golden big_json (go, arm64, LLVM): Go's bare number out, a 20 digit number and -0 in, Go's error texts for 1.5 and 1e3, a string refused
- Timing: none

A BigInt field encodes as a bare JSON number and decodes from one
(`int_marshal`, `int_unmarshal`), as Go's *big.Int does.

## 2026-11-16: feature: BigRat and BigFloat in JSON as Go writes them

- Kind: feature
- Commit: this push
- Found by: task #89 (features Proven): std-coverage's math/big row listed Json missing; the stdaudit map called Go's MarshalText forms mapped
- Go reference: math/big ratmarsh.go and floatmarsh.go MarshalText and UnmarshalText (encoding/json uses them for *big.Rat and *big.Float)
- Test: std/big_test.xo and golden big_json (arm64, llvm, wasm, Go parity): Go 1.26's texts for encode, decode, precision 64 after decode (0 for an infinity) and both error texts
- Timing: none (new surface)

BigRat and BigFloat derive `Json(via: Str)` (decision 0478): a BigRat is
the string `rat_text` makes (`"-3/4"`, `"5"`), a BigFloat
`text('g', -1)` (`"1e+100"`, `"-Inf"`). New functions rat_marshal,
float_marshal and float_unmarshal are those conversions. A decoded
BigFloat has precision 64, as in Go. BigInt has no JSON form yet: Go
writes it as a bare number (decision 0673).

## 2026-11-15: perf: BigInt.text writes its digit characters into the result

- Kind: perf
- Commit: this push
- Found by: std/evidence/big/perf.md (bench/perf/big text 1.107 of Go's wall on linux/arm64 host 1) and an XO_PROF=cpu profile: the digit values went into a zeroed List[Int] and a second pass mapped them to characters (27% of the run)
- Go reference: math/big natconv.go itoa and convertWords (the characters written into the []byte directly)
- Test: the big, bigrat, bigfloat and randbig corpora (113 text rows in every base to 1,500 bits, both signs), go, arm64 and llvm; bench/perf/big text output equal before and after
- Timing: bench/perf/big text 5.723 to 5.45 ms (0.952, 0.914 to 0.962; xo bench --ab, 3 rounds, linux/arm64 host 1), about 1.05 of Go

For a number of more than 8 words, convert_words now stores each digit's
character straight into the result's bytes (base 10 two digits a step,
d / 100 as a multiply), fills the zero runs with one memset, and the
leading zeros are cut with one move; the width bound uses log2(10) as a
constant. No output change.

## 2026-11-15: perf: BigFloat.sqrt's Newton steps in fixed width, and rounding up in place

- Kind: perf
- Commit: this push
- Found by: the bigfloat timing row (bench/perf/bigfloat sqrt 1.334x Go's math/big on linux/arm64 host 1)
- Go reference: math/big sqrt.go sqrtInverse (u and v reused across the steps) and float.go round (z.mant's words incremented in place)
- Test: internal/stdtest/testdata/corpus/bigfloat (scripts/stdcorpus bigfloat): 576 new Sqrt rows against Go at the precisions around each word boundary to 449 bits, every mode, mantissas of every length and odd and even exponents (go, arm64, llvm); the big, bigrat and randbig corpora; bench/perf/bigfloat outputs of all six workloads equal before and after; the corpus fails with the round's tie rule broken
- Timing: bench/perf/bigfloat sqrt 13.93 to 8.85 ms (0.635, 0.635 to 0.652; xo bench --ab, 3 rounds, linux/arm64 host 1), about 0.85 of Go

For a precision up to 392 bits (Newton steps of at most 7 words),
sqrtInverse's values live in five Lists made once per call, in Go's form
(words with the top bit set), and each step rounds as Go's Float.round
does; the last product rounds through u_round in the value's mode as
before. A sqrt at 256 bits made about 25 Lists, now 7. Wider precisions,
and a step whose 3 - u is not positive, take the general path. Elsewhere
a result that rounds up (u_round's nat_shr_inc_tz) adds one in its own
words where it made a new list.

## 2026-11-15: feature: jacobi (Go's big.Jacobi)

- Kind: feature
- Commit: this push
- Found by: the stdaudit features line (decision 0655): big.Jacobi
- Go reference: math/big int.go Jacobi (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (scripts/stdcorpus big): 400 pairs (zero, multiples, primes, both signs, up to 600 bits) against Go's big.Jacobi (arm64, LLVM, Go)
- Timing: none

`big.jacobi(x, y)` is the Jacobi symbol, on the nat routine
probably_prime's Lucas test already used.

## 2026-11-15: perf: BigRat cmp and float_text on small values

- Kind: perf
- Commit: this push
- Found by: std Proven perf evidence (std/evidence/big/perf.md: bigrat text 1.460 and cmp 1.221 of Go's wall on linux/arm64 host 1)
- Go reference: math/big Rat.Cmp, Rat.FloatString, nat.itoa; go1.26.11
- Test: corpora big, bigrat and bigfloat and the std module tests, native, go and llvm; the llvm goldens of big; twincheck of bench/perf big, bigrat and bigfloat (21 cases agree); xo bench --ab on linux/arm64 host 1, 3 rounds

`cmp` of two fractions whose numerators and denominators are one word each compares the two cross products as 128 bit words instead of building two BigInts (24.87 to 1.763 ms, 0.071). `float_text` makes 10^prec by multiplies of words of 10^19 instead of nat_exp's squarings, and the decimal text of a nat writes each 19 digit chunk by descending powers of ten instead of filling a digit buffer, with a one word value below 2^63 printed as an Int (26.95 to 16.03 ms, 0.595). No output change.

## 2026-11-15: feature: random_below and random_prime (Go's crypto/rand.Int and Prime)

- Kind: feature
- Commit: this push
- Found by: Lang 3's crypto and TLS gap audit (C11)
- Go reference: crypto/rand Int, Prime; go1.26.11
- Test: corpus randbig (Int over every max from 1 to 256, the powers of two to 2^31 and the byte and limb edges to 1024 bits from seeded streams, with the bytes Go read; TestIntMask; Prime of 2 to 11 bits and the edges to 1024 bits, the bytes Go read after MaybeReadByte's skip, which the generator sees on the stack; TestPrimeBitsLt2; Text over fixed and seeded bytes and TestText's every character at every index), native, go and llvm
- Shipped in: not yet released

`random_below(r, max)` is Go's crypto/rand.Int: bytes of r as many as max - 1 takes, the first masked to its top bits, until a number below max; it faults when max is not positive, where Go panics. `random_prime(r, bits)` is Go's crypto/rand.Prime: candidates with the top two bits and the low bit set until one passes probably_prime(20), and Go's error below 2 bits. Both read only the Rand: Go's own Prime reads the system's randomness unless a program sets cryptocustomrand=1 and then skips a byte at random, so the Go backend runs Go's loop over the Rand's bytes and a seeded Rand gives the same number on every backend.

## 2026-11-11: perf: BigFloat add and sub of operands far apart in exponent

- Kind: perf
- Commit: this commit
- Found by: the lead's tier 68 (2026-11-11): TestStdCorpora/{arm64,llvm}/bigfloat hit the 60 s test limit on a loaded Mac; its add and sub rows include exponents 2^31 apart (MaxExp against a small value), whose alignment made a list of about 268 MB
- Go reference: math/big float.go uadd, usub (go1.26.1), which shift the same way
- Timing: the bigfloat corpus on llvm 25.2 s to 4.9 s (Mac, TestStdCorpora); every per-operation test under 2 s on arm64 and llvm
- Test: the bigfloat corpus, now a test per operation and a check that every row's operation has one, on go, arm64, llvm
- Shipped in: not yet released

When one operand lies wholly below every bit the rounding of the sum
reads (below the other's last bit and below bit prec + 2 of the sum), it
is replaced by a single bit under that line: any such nonzero value
rounds the sum alike, with the same accuracy, so the result is Go's
without building the shifted list.

## 2026-11-11: perf: BigFloat add, sub, mul and sqrt read mantissa keys in place

- Kind: perf
- Commit: this commit
- Found by: bench/results/bigfloat-vs-go-2026-11-11.md (add 1.98, sqrt 1.73, mul 1.66 of Go's wall time after the first change) and XO_PROF=cpu profiles: each operand's mantissa decoded from its key into a new list (parts, 22% of add), a shift and an add per round up, a shift per trailing zero strip, min_prec decoding the whole mantissa
- Go reference: math/big float.go uadd, usub, round, Sqrt, sqrtInverse (go1.26.1)
- Timing: bench/results/bigfloat-vs-go-2026-11-11.md (third table): add 1.98 to 1.04 of Go, sqrt 1.73 to 1.29, mul 1.66 to 1.19, quo 1.06 to 0.86
- Test: big, bigfloat and bigrat corpora on go, arm64, llvm
- Shipped in: not yet released

Add and sub align the two mantissas reading their limbs straight from
the BigInt keys; mul reads one operand's limbs from its key. A round up
makes `(m >> s) + 1` with its trailing zeros dropped in one list, and a
round down shifts in place. `min_prec` reads the top limb from the key.
`sqrt` multiplies and scales its result on the unpacked form and packs
once.

## 2026-11-11: perf: Lehmer's gcd and fewer allocations in BigFloat (Go's fast paths)

- Kind: perf
- Commit: this commit
- Found by: bench/results/bigfloat-vs-go-2026-11-11.md (add 2.40, sqrt 2.54, text 1.59, parse 1.43 of Go's wall time) and XO_PROF=cpu profiles: raw.zero_ints's memset call, a copy per alignment shift, two shifts per rounding, a new list per decimal digit shift and per parsed digit, and BigInt.gcd by plain Euclid (a division and a list per step)
- Go reference: math/big int.go lehmerGCD, lehmerSimulate, lehmerUpdate; decimal.go shr; natconv.go scan; float.go round (go1.26.1)
- Timing: bench/results/bigfloat-vs-go-2026-11-11.md and bigrat-vs-go-2026-11-11.md (second tables): BigFloat add 2.40 to 1.98 of Go, sqrt 2.54 to 1.73, text 1.59 to 0.98, parse 1.43 to 0.79; BigRat add 4.88 to 0.88, mul 6.50 to 0.88, parse 5.26 to 0.74
- Test: internal/stdtest/testdata/corpus/big gains 250 gcd rows from Go (common factors to 600 bits, consecutive Fibonacci numbers to 1,400 bits, one and two word operands); big and bigfloat corpora on go, arm64, llvm; timing rows in bench/results/bigfloat-vs-go-2026-11-11.md
- Shipped in: not yet released

`BigInt.gcd` is Lehmer's algorithm: single word steps simulated on the
top words and applied in one fused pass (`u x - v y`), a Euclidean step
when none applies. BigFloat rounds with one shift after the decision,
does not copy an operand aligned by 0, shifts its decimal in place for
`text` (unchecked arithmetic, which cannot overflow there), and
`parse_float` gathers a word of digits before each multiply-add. Add
reads the aligned operand's words shifted instead of making a shifted
copy, and `sqrt` runs its Newton steps on an unpacked form, so it
decodes and encodes the mantissa once per call instead of per step. raw.zero_ints (std/native/llrt) stores up to 8 zeros
without calling memset, which every small std list made with it gains.

## 2026-11-11: feature: BigRat, Go's big.Rat as an immutable value (decision 0608)

- Kind: feature
- Commit: this commit
- Found by: the std audit of Go programs (Xo Lang 3, 2026-11-11, gap 15: math/big.Rat)
- Go reference: math/big rat.go, ratconv.go, ratmarsh.go, float.go SetRat and Rat (go1.26.1)
- Test: internal/stdtest/testdata/corpus/bigrat (go, arm64, LLVM; 5,200 rows of Go's results: add, sub, mul, quo, neg, abs, inv, cmp, Float64 near float64's limits and halfway points, FloatPrec, String, RatString, FloatString, SetRat at every mode, SetString as UnmarshalText on valid and malformed texts, SetFloat64, SetInt64, SetFrac, Float.Rat); bench/perf/bigrat with its Go twin (twincheck agrees on 8 workloads)
- Shipped in: not yet released

`big.BigRat` in lowest terms: rat, rat_from_int, BigInt.to_rat,
rat_from_float, parse_rat; add, sub, mul, quo, neg, abs, inv; num,
denom, sign, cmp, is_int; to_float, float_prec, text, rat_text,
float_text, to_big_float, display; BigFloat.to_rat. The Go backend calls
math/big (std/rt/bigrat.go); the native backends port it over BigInt's
limbs (std/native/big.xo), with Go's quotToFloat64 rounding and its
parser's limits (5^1,000,000 and 2^10,000,000).

## 2026-11-11: feature: BigFloat, Go's big.Float as an immutable value (decision 0602)

- Kind: feature
- Commit: this commit
- Found by: the std audit of Go programs (Xo Lang 3, 2026-11-11, gap 7: math/big.Float in 25 programs)
- Go reference: math/big float.go, sqrt.go, floatconv.go, ftoa.go, decimal.go (go1.26.1)
- Test: internal/stdtest/testdata/corpus/bigfloat (go, arm64, LLVM; 5,600 rows of Go's results: arithmetic at every rounding mode, Sqrt, SetPrec, SetMantExp, MantExp, Int64, Float64, Int, Text in every format, ParseFloat on valid and malformed texts); bench/perf/bigfloat with its Go twin (twincheck agrees on 7 workloads)
- Shipped in: not yet released

`big.BigFloat` with `RoundingMode` and `Accuracy`: from_float,
float_from_int, BigInt.to_big_float, inf, parse_float; add, sub, mul,
quo, sqrt, neg, abs, cmp, with_prec, with_mode, mul_pow2, mant_exp;
prec, min_prec, mode, acc, sign, signbit, is_inf, is_int; to_int,
to_float, to_big; text and display. The Go backend calls math/big
(std/rt/bigfloat.go); the native backends port it (std/native/big.xo),
including Go's quirks: Float64 of a value at the smallest exponent is an
infinity (Go's int32 exponent wraps), and Sqrt's result is Exact.

## 2026-11-10: refactor: integer bounds as `Int.max` and `Int.min` (decision 0587 point 4)

- Kind: refactor
- Commit: this commit
- Found by: decision 0587 point 4 (std's literal bounds become the type constants)
- Go reference: none (no behavior change; Go's math.MaxInt64 and MinInt64)
- Test: the std module tests and goldens of the gate; the self build

`9223372036854775807` and `-9223372036854775807 - 1` in std/big's code are
`Int.max` and `Int.min`; masks, Float literals, comments and texts keep their
digits. No behavior change.

## 2026-10-28: perf: decimal text writes eight digit characters a word into a Str sized once

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big text CPU profile after the trims (writing the text a byte a digit into a BytesBuilder, then its UTF-8 check: 17%)
- Go reference: math/big natconv.go itoa (the digits written into one []byte, made a string once) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (go, arm64, LLVM; it compares the text with Go's); twincheck's checksums agree on none, mul, quorem, text, parse, exp

A number past LEAF words writes its digits' characters into a Str of
its final length (rt.rs_with_cap), eight to a word (rt.rs_push_word),
with no builder and no UTF-8 check of digits it made itself. Output is
unchanged. Quiet --ab, 15 rounds, the parent's std as A: text wall 0.958
(0.951 to 0.965), instructions 0.959; Xo / Go about 1.23 (estimate: 1.35
x 0.945 x 0.958).

## 2026-10-28: perf: results are trimmed in place; the digit divisors grow in place

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big text at about 1.35x Go; its CPU profile (norm's List slice, a copy whenever a result's top word is zero, 9%; divisors trying each larger power of the base as a new product)
- Go reference: math/big nat.go norm (a reslice, no copy) and natconv.go divisors (mulAddVWW in place while it leaves no carry) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (go, arm64, LLVM); twincheck's checksums agree on none, mul, quorem, text, parse, exp

The functions that build a result in a list of their own (nat_mul,
nat_mul_add_ww, nat_div_w, the shifts and the add and subtract) drop its
zero top words in place (trim), where norm sliced, and so copied, the
list. divisors multiplies each table entry by the base in place while
mul_carry says no word carries out, where it made a product per try.
Output is unchanged. Quiet --ab, 15 rounds, the parent's std as A: text
wall 0.945 (0.934 to 0.950), instructions 0.929; Xo / Go about 1.28
(estimate: 1.35 x 0.945); mul, quorem and exp instructions within 0.1%.

## 2026-10-28: perf: bit_len and trailing_zeros read the key; make trims without a copy

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big mul at 1.29x Go; its CPU profile (parts 15% and make 16%: the key unpacked into a list of limbs and packed back at every operation; bit_len unpacked a whole copy to read the top limb)
- Go reference: math/big nat.go bitLen and trailingZeroBits (read the limbs in place) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (go, arm64, LLVM); twincheck's checksums agree on none, mul, quorem, text, parse, exp

bit_len and trailing_zeros read the limb count and the limb they need
straight from the key (the count, then the limbs most significant first,
each flipped by its sign's mask), where each copied every limb out first;
make finds the top nonzero limb in place, where norm sliced (copied) the
list when its top word was zero, as a product's often is. Output is
unchanged. Quiet --ab, 15 rounds, the parent's std as A: mul wall 0.906
(0.892 to 0.917), instructions 0.927; quorem instructions 0.939; Xo / Go
for mul about 1.17 (estimate: 1.291 x 0.906).

## 2026-10-27: perf: long division's row runs its two carry chains one after the other

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big quorem at about 1.30x Go after the buffer change; the arm64 code of bigmod.msub_row (inlined into nat_divmod_basic): the multiply chain and the subtract chain interleaved word by word, so the borrow went through a register at every word (cmp, adcs, cset): about 11 instructions a word
- Go reference: math/big arith_arm64.s (mulAddVWW and subVV: one carry chain per loop) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (go, arm64, LLVM); internal/llvm and internal/arm64 big_basic; a differential of 3,000 quo_rem calls over 1 to 70 word dividends and 2 to 65 word divisors (top words near all ones and near zero for the add-back case) equal on the Go backend (math/big), arm64 and llvm; twincheck's checksums agree on mul, quorem, text, exp

Each 4-word round of msub_row now forms the four products as one carry
chain (each high half added into the next word's low half, the last high
half plus the carry as the next carry word) and then subtracts them as
another, so each chain stays in the flags: per round 4 loads of pairs, 8
multiplies, 5 adds, 4 complements, one compare, 4 adds with carry, one
carry set and 2 stores of pairs, about 8 instructions a word. Output is
unchanged. Quiet --ab, 15 rounds, the parent's std as A: quorem wall
0.779 (0.770 to 0.792), instructions 0.889, cycles 0.752; Xo / Go about
1.01 (estimate: 1.451 x 0.898 x 0.779), from 1.30.

## 2026-10-27: perf: long division shifts into its buffers and trims in place

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big quorem at 1.45x Go (re-measured on main d088ecee3); its CPU profile (msub_row 58%, and about 20% in the temporaries around it: two nat_shl copies, the copy of u into un, norm's slices, un[0..n], nat_shr)
- Go reference: math/big natdiv.go divBasic and divLarge (shlVU into the divisor and u buffers, the remainder shifted back with shrVU, norm in place) (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (go, arm64, LLVM); internal/llvm and internal/arm64 big_basic; twincheck's checksums agree on all six bench/perf/big workloads

nat_divmod_basic shifted the divisor and the dividend into new lists,
copied the dividend into its working buffer, and built the remainder by
slicing that buffer (a List slice copies), trimming it and shifting it
into another list; the quotient was trimmed by a slice too. The divisor
and the dividend are now shifted straight into their buffers, the
remainder is written once from the working buffer, and both results are
trimmed by popping their zero top words. Output is unchanged. Quiet --ab,
15 rounds, the parent's std as A: quorem wall 0.898 (0.883 to 0.907),
instructions 0.811; Xo / Go about 1.30 (estimate: 1.451 x 0.898), from
1.451.

## 2026-10-27: perf: decimal text divides by a constant 10

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big text at 1.49x Go; its CPU profile (convert_words 29%: a divide and a remainder by the base in a variable for every digit)
- Go reference: math/big natconv.go convertWords (the base 10 loop "hard-coded for speed") (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (go, arm64, LLVM); internal/llvm and internal/arm64 big_basic; twincheck bench/perf/big

A word's decimal digits are taken by a division by the constant 10,
which the compiler turns into a multiply, and a subtraction, as Go's
convertWords does; other bases keep the division by the base. Output is
unchanged. Quiet --ab, 15 rounds, the parent's std as A: text wall 0.907 (0.895 to 0.934), instructions
0.972 (the divisions removed were the slow instructions, not the many).

## 2026-10-27: perf: long division subtracts qhat times the divisor in one pass

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big quorem at 1.95x Go; its CPU profile (nat_divmod_basic 84%, a serial carry chain)
- Go reference: math/big arith.go subVV and mulAddVWW as used by nat.go divBasic (go1.26.1)
- Test: internal/stdtest big corpus (go, arm64, llvm); internal/llvm and internal/arm64 big_basic, big_struct and tls_rsa goldens; TestStdAPICovered

nat_divmod_basic cleared a row, filled it with qhat times the divisor
(mac_row) and then ran a second borrow chain to subtract it; it now calls
bigmod.msub_row, which subtracts src times k from dst in one pass and
returns the borrow word: unrolled by 4, the product chain as mac_row's
and the subtraction an add of the product's complement with a not-borrow
carry. Quiet --ab, 15 rounds: the fused row against the parent's std,
quorem wall 0.89 (0.885 to 0.897), instructions 0.699; the unrolled
chains against the fused row, wall 0.857 (0.84 to 0.873), instructions
0.895.

## 2026-10-27: perf: multiplication and division by machine word rows

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big, the std Go twin (mul 3.00x Go)
- Go reference: math/big arith.go addMulVVW, mulAddVWW, subVV; nat.go basicMul, divBasic (go1.26.1)
- Test: internal/stdtest big corpus; internal/llvm big and rsa goldens; bench/perf/big twincheck

The schoolbook product adds each row with bigmod.mac_row (the RSA code's
row, unrolled by 4, in place of a loop over list elements), and long
division subtracts qhat times the divisor as a mac_row product and one
borrow chain. Quiet --ab, 10 rounds, the parent's std as A: mul 0.435
(1.29x Go), quorem wall within noise (instructions 0.848; 1.95x Go).

## 2026-10-27: perf: exp with an odd modulus uses Montgomery multiplication

- Kind: perf
- Commit: this commit
- Found by: bench/perf/big, the std Go twin (exp 12.75x Go: a full division after every product)
- Go reference: math/big nat.expNNMontgomery (go1.26.1)
- Test: internal/stdtest big corpus; bench/perf/big twincheck

`x.exp(y, Some(m))` with m odd and above one word runs in
native/llrt/bigmod's Montgomery domain (its 4 bit window, the RSA code's
exp), as Go does for an odd modulus of more than one word. Quiet --ab, 10
rounds: a 1024 bit exp wall 0.072 against the parent (instructions
0.196), 0.92x Go.

## 2026-10-21: perf: divide and conquer text natively

- Kind: perf
- Commit: abbb97c3
- Found by: decision 0311 stage 4 (text of 3^300000 took 942 ms against Go's 5)
- Go reference: math/big natconv.go itoa, convertWords, divisors, leafSize 8 (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big; internal/llvm/testdata/golden/big_basic

Natively, `text` of a number of more than 8 words splits it by a table of
powers of the base near its square root (recursive division and Karatsuba
squaring), converts the halves, and joins the digits, as Go's itoa does;
smaller numbers keep word division. On 3^300000 (143,137 digits, paired runs of 3 on a busy machine), `text` went from 178 to 191 ms down to 53 to 56 ms (3.4 times); `parse` and `quo_rem` are unchanged.

## 2026-10-21: perf: recursive division natively

- Kind: perf
- Commit: f601176a
- Found by: decision 0311 stage 3
- Go reference: math/big natdiv.go divRecursive, divRecursiveThreshold 40 (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big; internal/llvm/testdata/golden/big_basic

Natively, `quo_rem` (and so `div` and `mod`) with a divisor of 40 words or
more and a quotient of 40 words or more uses Burnikel-Ziegler recursive
division; smaller operands keep Knuth D. On a 3^300000-sized
quotient, quo_rem went from about 270 ms to 35 ms (best two of three paired
runs; the third after run overlapped other load at 161 ms). `text` and `parse`
divide by a word and are unchanged.

## 2026-10-21: perf: parse and text of large numbers natively

- Kind: perf
- Commit: f676659d
- Found by: measurement against the Go backend (3^300000, 143,137 digits: text 942 ms against Go's 5, parse 3,654 ms against 12)
- Go reference: math/big arith.go reciprocalWord and divWW, natconv.go scan's digits per word (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big; internal/llvm/testdata/golden/big_basic

Natively, dividing by a word uses Go's reciprocal (two multiplications
instead of a 128-by-64 division), `text` divides one copy in place, and
`parse` takes 18 digits per multiply-add, in place. On 3^300000 (paired
runs on a busy machine) parse is 18 to 40 times faster and text 3 to 6
times. quo_rem's change, the reciprocal in its quotient estimate, was
within the noise. Go's divide-and-conquer conversion is still to come,
so the Go backend stays faster.

## 2026-10-21: perf: Karatsuba multiplication natively

- Kind: perf
- Commit: e2bed9a0
- Found by: decision 0311 stage 2
- Go reference: math/big nat.go karatsuba, karatsubaThreshold 40 (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big (now with 2,600 to 8,000 bit operands)

Natively, multiplying numbers of 40 words or more uses Karatsuba: 3^300000,
and its product with that plus one, from 0.31 s to 0.06 s on arm64 (median
of 5, the same output). Squaring in `exp` and every `mul` use it.

## 2026-10-21: port: std/big, Go's math/big Int

- Kind: port
- Commit: 432d314e
- Found by: survey (gap 10: public RSA and ECDSA keys, big integers; decision 0311)
- Go reference: math/big int.go, nat.go, natdiv.go, natconv.go (scan), prime.go (ProbablyPrime, probablyPrimeLucas); math/bits Div64 (go1.26.1)
- Test: internal/stdtest/testdata/corpus/big; internal/llvm/testdata/golden/big_basic

New module: `big.BigInt`, an immutable integer of any size. It has
arithmetic with Go's truncated and Euclidean division, exp, gcd,
mod_inverse, sqrt, shifts and bitwise operations on two's complement,
probably_prime, and Go's SetString and Text in bases 2 to 62. Its order
and equality are the numbers', so it sorts and keys maps.
