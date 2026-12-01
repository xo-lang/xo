# 0754: Mapped ranges of large files, typed views and numeric buffers

Status: Accepted (owner, 2026-11-23: "merge it in", the xo-ai session; drafted for the owner 2026-11-21; tasks #637 and #639). Built 2026-11-21 to 2026-11-23.

Moved 2026-11-30: the AI code this decision names lives in the private repository xo-lang/llm (task #1055, xw decision #516); its paths are written xo-lang/llm:PATH. The decision stays in xo.

## Context

- A `Str` or `Bytes` is two words, the object and a length word that packs a view's offset (`len | off << 32`, decisions 0330 and 0402), so a `Bytes` holds under 4 GiB. `read_mapped` (0402) maps a whole file as one `Bytes` and reads a file of 4 GiB or more instead.
- Model files are larger than that: Gemma 4 26B's 4 bit weights are 13.5 GB in one safetensors file.
- A program that reads numbers out of bytes did it a value at a time (`binary.get_u32_le` and a conversion), and `use c` could hand C bytes only, each way a copy. A list of numbers had no bulk form as bytes.
- A `List[T]` of a sized number packs its elements (decision 0369) and a `var` list is written in place when held once (0488), but a kernel that updates a buffer (`y += a * x`) had no type that says "this is mine to overwrite" the way `Buf` does for bytes.

## Decision

Everything here is read-only and a value, as `Bytes` is, except `NumBuf`, which is move only as `Buf` is. No raw address reaches user code (decisions 0080, 0207).

1. **A range of a file.** `read_mapped_at(fs, path, offset, n) -> Bytes ! FsErr` is `read_mapped` for the n bytes at offset (n under 4 GiB, offset any size): mapped on the native linux and darwin backends, read whole and sliced elsewhere. `maps_files(fs) -> Bool` says which. A fault when offset or n is negative or the range ends past the file.
2. **`std/region`.** `Region` is a read-only range of a file of any size: `map(fs, path)`, `len`, `slice(offset, n)` (O(1)), `bytes(offset, n)`, `view[T](offset, count)`, and the unaligned readers `u8`, `u16_le`, `u32_le`, `u64_le`, `i32_le`, `f32_le`, `f64_le`. It is an ordinary struct in one pure source (decision 0312): the file is mapped with `read_mapped_at` in pieces of `CHUNK` (1 GiB), and a `Region` is a window over them. Where files cannot be mapped, a file up to `CHUNK` is read whole and a larger one is an error, never a silent copy of gigabytes. `Str` and `Bytes` keep their two-word layout.
3. **`Packed` and `View[T]`.** `Packed` is the bound of the number types that have a packed size: `Int`, the sized integers, `Float`, `Float32`, `Float16` and `BFloat16` (decision 0755). `View[T: Packed]` is a read-only window of count elements over bytes that are not copied, little endian, at any alignment: `b.view[T]()` over a `Bytes`, `region.view[T](offset, count)`, `view_of(xs)` over a list (one copy today), then `len`, `at`, `get`, `slice`, `to_list`, `as_bytes`. `size_of[T]()` is the packed size. `packed_bytes(xs)` is a list's elements as bytes in one copy, with `f32_bytes`, `f32_list`, `i32_bytes`, `i32_list` as the non-generic forms.
4. **`NumBuf[T]`.** The mutable form: `NumBuf.zeroed(n)`, `len`, `at`, `set`, and `freeze()` to a `View` without a copy; `view.into_buf()` takes a view's memory when nothing else holds it and copies otherwise. Move only.
5. **Two float kernels** with a stated order, so every target gives the same bits (decisions 0287, 0385: nothing fused): `View[Float32].dot(w) -> Float` (each whole 16 elements in four Float32 lanes, the lanes added as (0 + 1) + (2 + 3), blocks and the tail added to a Float in order) and `NumBuf[Float32].axpy(a, x)` (each product and sum rounded to Float32). NEON on arm64 and SSE on amd64 where the backend has the lowering, the same loop in Xo elsewhere.
6. **`use c`.** A C parameter pair `(const T *p, integer n)` of a `Packed` element type binds as one `View[T]` parameter, passed without a copy and kept alive for the call (decision 0460). Results stay copies.
7. **Little endian.** A view's element order is the target's, and every target Xo builds is little endian; the spec says so.

Built on them, std only: `std/safetensors` and `std/gguf` (headers parsed and checked, tensors as regions, no tensor read at load), and `xo-lang/llm:engine`, an inference engine on Metal through `use c`.

## Consequences

- A model file of any size is read in Xo, and a tensor is handed to C or the GPU in place. Loading Gemma 4 26B touches the header only.
- Three prelude types (`View`, `NumBuf`, and the `Packed` bound) and one module (`std/region`). `Bytes` and `Str` do not change.
- `read_mapped`'s rule covers more code: the file must not be truncated or changed in place while a `Bytes`, `Region` or `View` of it is alive; a truncated file is a fault with a crash report.
- The lowering is in the checker, the SSA, arm64, x86-64 (compiler/ssa/x86f32.xo), LLVM, wasm and the Go backend's runtime (std/rt/half.go, caps.go). A compiler built before it cannot build a std that uses `View`, so a seed follows (the lead cuts it).
- `view_of(xs)` copies today; sharing the list's buffer is a later change that keeps the signature.
- Open: `xo vet --cost` XO0911 (a view keeping a large input alive) does not know `Region` and `View` yet; a mapping on Windows.

## Alternatives

- **Widen `Str` and `Bytes` to 64 bit lengths.** One type instead of three, but it changes the layout the runtime and every emitter assume (0330) and costs every string a word.
- **Only `read_mapped_at`.** Enough for a reader; leaves the per-value conversions and gives C no number buffers.
- **Keep model loading in C.** Works for GPU weights; rules out tokenizer caches, model file tools and caches on disk in Xo.
- **Raw pointers for user code.** Refused for 0080's and 0207's reasons.
- **A mutable view over a writable mapping.** Left out until something needs it: two views of one mapping alias, which values avoid.
