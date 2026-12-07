# 0797: Effect-tracked std/mmap and std/quant (FP8 E4M3/E5M2 and affine Q4/Q5/Q8)

Status: Accepted 2026-12-07 (owner, xw decision #770; proposed 2026-12-07 by xo-ai-2).

## Context

Large model weights, checkpoints, and dataset shards in `xo-lang/llm` exceed RAM when eagerly copied and mix multiple numeric encodings across safetensors, GGUF, and GPU engines:

- `std/region` provides general mapped file regions, while callers loading multi-gigabyte model shards and zero-copy `NdArray[T]` / GPU upload buffers want a direct, effect-tracked read-only file mapping value (`Mmap`) with sliceable `Bytes` and typed `View[T: Packed]` projections, explicit `fs.read` capability tracking, and automatic cleanup on drop.
- Quantized inference and training code (`engine/metal`, `engine/vulkan`, `engine/train`, `std/safetensors`) previously re-implemented bit-packing and dequantization loops for affine Q4/Q5/Q8 blocks and had no standard FP8 (`E4M3` / `E5M2`) codecs despite `std/safetensors` already accepting `F8_E4M3` and `F8_E5M2` headers.
- Both modules belong in `std/` outside `compiler/xo`'s closure so pure-Xo code on arm64, x86-64, LLVM, and wasm shares one verified implementation.

## Decision

1. **Standard module `std/mmap` (effect-tracked read-only file mapping).**
   - `Mmap` wraps a read-only mapped file (`open(fs, path)`, `open_range(fs, path, offset, length)` requiring `uses fs.read`), exposing `len()`, `is_empty()`, `path()`, `as_bytes()`, `slice(offset, length)`, `view[T: Packed](byte_offset, count)`, and `close()`.
   - Integrates directly with `std/ndarray` via `ndarray.from_mmap[T](m, byte_offset, shape)` and `NdArray[T].from_mmap(...)` for zero-copy shaped views over mapped weight files, while preserving CoW safety (mutating a mapped `NdArray` copies on write and never mutates the mapping).
   - Works across native targets (OS `mmap` via runtime backing) and falls back cleanly on wasm without changing existing `std/region` or `Fs` APIs.

2. **Standard module `std/quant` (affine Q4/Q5/Q8 block codecs and FP8 E4M3/E5M2).**
   - Provides pure-Xo, bit-exact encoders/decoders and dot-product helpers for affine group-quantized blocks (Q4, Q5, Q8 with `group_size`, `scales`, and `biases` matching MLX / `QTensor` layouts) and IEEE/OCP FP8 formats (`F8E4M3` / `F8E5M2`: scalar `f32_to_e4m3`, `e4m3_to_f32`, `f32_to_e5m2`, `e5m2_to_f32`, plus bulk `Bytes` <-> `List[Float32]` conversions).
   - `std/safetensors` `File.floats` decodes `F8_E4M3` and `F8_E5M2` tensors via `std/quant`.
   - Documented in `spec/std.md`, covered by `std/mmap_test.xo`, `std/quant_test.xo`, `std/ndarray_test.xo`, and `std/safetensors_test.xo` (including `--check=free,guard`, `xo vet --std-module`, and wasm tests).

## Consequences

- `std/mmap` and `std/quant` landed in commit `721254bd95` (owner approval, xw decision #770) alongside `std/changes/mmap.md` and `std/changes/quant.md`.
- Zero-copy weight loading (`std/mmap` + `NdArray.from_mmap`) and FP8/Q4/Q5/Q8 quantization live in one tested place in `std/` instead of being duplicated across Metal, Vulkan, and CPU training engines.
- Both modules stay outside `compiler/xo`'s closure (`scripts/gatelib/xo-closure.txt`), adding zero compiler or seed bootstrap coupling.

## Alternatives

- **Keep mmap and quantization helpers inside `xo-lang/llm`.** Avoids adding two `std/` modules, but leaves `std/safetensors` unable to decode `F8_E4M3`/`F8_E5M2` in `File.floats`, forces every downstream project to re-implement FP8/Q4/Q5/Q8 bit-packing and effect-tracked `Mmap` wrappers, and splits `NdArray` zero-copy file views from `std/ndarray`.
- **Fold `Mmap` into `std/region` and FP8/Q4 into `std/ndarray`.** Keeps the module count fixed, but mixes low-level OS file-mapping lifecycle with `std/region`'s arena/region API and bloats `std/ndarray` with format-specific FP8 and 4/5/8-bit block codecs that callers (such as `std/safetensors` and CPU quantizers) want without pulling in full tensor ops.
- **Make `Mmap` mutable (`PROT_WRITE` / `MAP_SHARED`).** Would break Xo's value-semantics / CoW invariant on `Bytes` and `View[T]` and introduce cross-process data races; keeping `std/mmap.Mmap` strictly read-only preserves immutability guarantees.
