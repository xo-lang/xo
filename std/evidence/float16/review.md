kind: review
module: float16
result: pass
commit: 1e6c969d81
source: 7406ddd9cb8a60f04d3da838ecce0ef4da2a1fe843d96fe79352561a2417e548
date: 2026-12-17
host: darwin/arm64 (tests, probes), linux/arm64 host 2 (fuzz, race, stress)
command: none (section 3 does not apply: no secret); read against knowledgebase/infrastructure/std-security-checklist.md
measure: no Go package in Go's standard library (the class read: x448/float16 and the bfloat16 converters of model file readers, NaN and rounding handling); inputs a peer controls are the bits and values a model file stores (std/safetensors, std/gguf F16 and BF16 tensors); 0 defects found; 0 bounds documented; no fault site (every result fits 16 or 32 bits, checked by fuzz and by every exponent in the plain tests); 0 insecure defaults; re-read 2026-12-17 after 773c20118c (task #2361: is_normal, is_quiet_nan, from_nan32ps and Float16Err, Precision and precision_from_float32) added pure bit operations and a returned error, no new input, allocation or fault surface, 0 defects

Security review of std/float16 (std/float16.xo) against
knowledgebase/infrastructure/std-security-checklist.md (decision 0616),
by xo-4c (task #788). std/float16 converts binary16 and bfloat16 bits to
and from Float32 and Float (decision 0755): pure functions over
integers, no I/O, no state, no allocation but the list forms' output.

## 1. CVE history

Go's standard library has no 16 bit float package. The classes from
float16 converters (x448/float16, model loaders' bfloat16 code):

- A signalling NaN that widens signalling, or a NaN that narrows to an
  infinity when its payload sits only in the low bits: half_value sets
  the quiet bit; narrow keeps the top payload bits and sets the quiet
  bit, so a NaN stays a NaN. Test: fuzz TestFloat16Fuzz (NaNs with
  random payloads and either sign, against a Go model of IEEE 754's
  rules); no plain test checks a NaN (noted).
- Double rounding (narrowing through Float32, then to 16 bits): narrow
  rounds once from the Float. Test: "bf16_bits rounds as narrow does,
  ties and carries included" and the binary16 tie cases.
- A rounding carry that runs past the largest finite value into the
  exponent's all ones without becoming the infinity: the carry steps to
  exactly the infinity's bits (narrow's out + 1; bf16_bits' min(32640)).

## 2. Limits on hostile input

| Input a peer controls | Limit | Where | Test at and past it |
|---|---|---|---|
| A 16 bit pattern (any of 65,536) | every pattern widens; none faults | half_value, bf16_value | fuzz (random 16 bit patterns, both formats); "bfloat16 is the high half of a binary32" |
| A Float or Float32 to narrow (any bits) | every value narrows; none faults | narrow, bf16_bits | fuzz (hostile and random bits, ties, overflow edges); "bf16_bits rounds as narrow does" (every high half, 8 low halves, over 500,000 values) |
| A list's length | the output is one element per input, allocated once | half_values, bf16_values, half_list, bf16_list | stress (lists from tasks at once) |

## 3. Constant time

Not applicable: std/float16 handles no secret.

## 4. Fault behaviour

### Fault sites

None. narrow's result is at most 15 bits plus the sign (the infinity's
bits or a NaN with its top payload, under 2^16), and bf16_bits' fast
path clamps to the infinity's 32640 before the sign, so each UInt16
conversion fits; half_value's result fits 32 bits. The shifts are by
constants or by at most 54 (narrow returns a signed zero past that).

## 5. Insecure defaults

None: no option, no configuration.

## 6. Notes

- bf16_bits' fast path (2026-11-23, task #788) covers the normal range
  only; zeros, subnormals, overflow, infinities and NaNs take narrow.
  The test checks the two against each other over every exponent.
- No plain test widens or narrows a NaN; the fuzz does on every run.
Advisories checked 2026-12-12 (https://vuln.go.dev, fetched 2026-12-12): the entries published since this row's 2026-11-24 check (six on 2026-12-08, in net/http, net/http/httputil, mime/multipart, encoding/json and golang.org/x/net idna) touch none of the Go packages this module ports; 0 new.

Re-read 2026-12-14 at fd5ca8b54: the module's own files are unchanged
since 0fa1905643, and the Go vulnerability database index
(https://vuln.go.dev/index/modules.json, fetched 2026-12-14) carries no
entry at all for github.com/x448/float16, the class this row reads, so the
check above stands. Result stays pass.

Re-read 2026-12-14 after e1a9f22375 (task #2171): half_list and bf16_list
now narrow each element from its 32 bits (half_of32, bf16_of32) instead of
widening to a Float and narrowing that. Both take the same one input per
output and allocate the result list once; the new code is shifts, masks
and one small multiply on a UInt32 widened to Int, so no input faults and
no length or secret surface is added. The row for narrowing covers it.


Re-read 2026-12-17 after 773c20118c (task #2361): is_normal (exp mask
0x7c00), is_quiet_nan (0x7c00 with a payload and the quiet bit) and
from_nan32ps (sign, exponent and payload shifts; a NaN narrowing to an
infinity sets payload bit 0; a non-NaN returns the error, not a fault)
and precision_from_float32 (exponent arithmetic on a 32 bit pattern;
coef mask 0x7f8000) are pure functions over UInt16/UInt32 with constant
widths and no I/O, allocation or secret. Tests: std/float16_test.xo
covers each case class and the x448 reference; no new fault site or
bound. Result stays pass.
