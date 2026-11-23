# 0755: Float16 and BFloat16 as storage types

Status: Accepted (owner, 2026-11-21: "Storage only. Go with your recommendations for the others, match the conventions we already see in Xo."; merge approved 2026-11-23; task #638). Built 2026-11-21.

## Context

- Xo's float types were `Float` (64 bit) and `Float32`. Floats are strict: nothing is fused and every backend gives the same bits (decisions 0287, 0385).
- Model files hold 16 bit floats: SmolLM2 and Gemma 4 are bfloat16 (safetensors "BF16"), GGUF files carry F16 and BF16 tensors, and a key and value cache in 2 bytes halves an inference server's memory a conversation.
- They were handled as integers by hand, a value at a time. A `List[UInt16]` holds the bits packed (decision 0369) but does not say what they mean.
- bfloat16 has 8 bits of mantissa: a long batch computed in it gave a visibly worse answer than float32 (xo-ai notes, step 1e), so arithmetic in these types is an accuracy trap.

## Decision

Two numeric types, `Float16` (IEEE 754 binary16) and `BFloat16` (the high 16 bits of a binary32), as storage types: a value is held, packed, compared, converted and printed. There is no arithmetic on them; `a + b` on two `Float16` is a compile error naming the conversion. Arithmetic is done in `Float32` or `Float`.

1. **Conversions**, explicit as every numeric conversion: `Float32(h)` and `Float(h)` widen exactly; `Float16(x)` and `BFloat16(x)` from `Float32` or `Float` round to nearest, ties to even, in one step from the source (no double rounding through `Float32`). A magnitude past the largest finite value becomes an infinity, as `Float32(x)` from a `Float` does; never a fault. `h.to_bits() -> UInt16` and `Float16.from_bits(b)` (and `BFloat16`'s) keep a NaN's payload. Narrowing a NaN gives a quiet NaN with the top payload bits kept; widening a binary16 signalling NaN gives a quiet one.
2. **Same bits everywhere.** The results are defined by the rule, not by an instruction: integer code on every backend (arm64, x86-64, LLVM, wasm, the Go backend's std/rt/half.go) and in constant folding.
3. **Layout.** 2 bytes, packed in `List[Float16]` and `List[BFloat16]`, and members of `Packed` (decision 0754), so `region.view[BFloat16](offset, n)` reads a tensor in place.
4. **Compare, order, print.** By the widened value, under decision 0053's float rules, also inside structs, lists and tuples.
5. **No literals.** `Float16(1.5)` folds at compile time.
6. **`std/float16`** has the same conversions over `UInt16` bits for code that holds the bits as integers: `half_bits`, `bf16_bits`, `half_value`, `bf16_value` and the four list forms.
7. **`use c`.** Not bound as C's `_Float16` or `__bf16`; a buffer of either crosses as a `View`.

## Consequences

- Tensors and caches have a type that says what the bits are, at no cost in memory.
- Two more numeric types in the spec, the checker, every code generator and the Go backend, with a conversion matrix to keep (rounding boundaries, subnormals, both zeros, infinities, NaN payloads): std/float16_test.xo.
- A program cannot compute in half precision by accident. A kernel that wants half arithmetic on a GPU does it there.

## Alternatives

- **Library functions only** over `List[UInt16]`. No language change; the bits stay untyped and views of tensors stay `UInt16`.
- **Full arithmetic types.** Uneven hardware (arm64 needs FEAT_FP16, amd64 AVX512-FP16), slow fallbacks, and about 3 decimal digits in bfloat16 after every operation. Adding arithmetic later breaks nothing; removing it would.
- **Only `Float16`.** bfloat16 is the type the model files use.
