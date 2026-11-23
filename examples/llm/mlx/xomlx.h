// xomlx: a small C surface over Apple's MLX (C++), shaped for Xo's
// `use c` (core 4.5). An array is an int64 handle; 0 is "no array". An
// op given a 0 handle returns 0, so a chain of ops needs one check at the
// end; xm_last_error() has the text of the first failure since
// xm_clear_error(). Data goes in and out as (pointer, length) bytes.
#ifndef XOMLX_H
#define XOMLX_H

#include <stdint.h>

typedef struct xm_bytes {
  const void *p;
  int64_t n;
} xm_bytes;

const char *xm_version(void);
const char *xm_device(void);
const char *xm_last_error(void);
void xm_clear_error(void);
// Arrays alive (weights files not counted).
int64_t xm_live(void);
// Probe counters since the last call with reset != 0: which 0 is the
// number of shim calls, 1 the nanoseconds inside them (waits included),
// 2 the nanoseconds of those spent in xm_argmax (where the graph runs),
// 3 MLX's peak memory in bytes, 4 its memory in use now.
int64_t xm_stat(int64_t which, int64_t reset);

// Arrays made between xm_scope_begin and xm_scope_end are freed by
// xm_scope_end unless xm_keep took them out. Scopes nest. An array made
// outside any scope lives until xm_free.
void xm_scope_begin(void);
void xm_scope_end(void);
int64_t xm_keep(int64_t a);
// Ends the innermost scope as xm_scope_end does, but a (made in it)
// lives on in the scope around it: a loop body's one result. Dropping
// the body's other handles lets MLX release each intermediate as soon as
// the graph has used it; held, a long prompt's intermediates of every
// layer stay allocated at once.
int64_t xm_scope_pass(int64_t a);
void xm_free(int64_t a);

// count float32 values (rows * cols of them), row major.
int64_t xm_from_f32(const float *data, int64_t count, int64_t rows, int64_t cols);
// count int32 values as a 1 x count array.
int64_t xm_from_i32(const int32_t *data, int64_t count);
int64_t xm_random_normal(int64_t rows, int64_t cols, int64_t seed);

// An array from a tensor's bytes as a safetensors file holds them:
// dtype is the file's name for the type ("F32", "BF16", "U32", ...), the
// first ndim (0 to 4) of d0..d3 the shape. The bytes are copied. The
// file itself is read by the caller (std/safetensors in Xo).
// in_place 1: MLX uses the bytes where they are (no copy), so the caller
// must keep them alive and unchanged as long as the array; 0 copies.
int64_t xm_in_place(void);
int64_t xm_from_tensor(const unsigned char *data, int64_t n, const char *dtype, int64_t ndim,
                       int64_t d0, int64_t d1, int64_t d2, int64_t d3, int64_t in_place);
// Makes w a quantized weight (MLX's affine scheme) from its scales and
// biases (0 for none), which are consumed; returns w. xm_linear and
// xm_take_rows use such a weight as quantized; other ops must not be
// given it.
int64_t xm_quantized(int64_t w, int64_t scales, int64_t biases, int64_t group, int64_t bits);
// Records msg as the error (kept when it is the first since
// xm_clear_error), for a failure found on the Xo side.
void xm_fail(const char *msg);

int64_t xm_matmul(int64_t a, int64_t b);
int64_t xm_add(int64_t a, int64_t b);
int64_t xm_mul(int64_t a, int64_t b);
int64_t xm_sum(int64_t a);
int64_t xm_silu(int64_t a);
// a as float32.
int64_t xm_f32(int64_t a);
// x @ w.T, w as a Linear layer stores it (out x in).
int64_t xm_linear(int64_t x, int64_t w);
int64_t xm_rms_norm(int64_t x, int64_t w, double eps);
// RMS norm with no learned scale.
int64_t xm_rms_norm_plain(int64_t x, double eps);
// GELU, the tanh approximation (gelu_pytorch_tanh).
int64_t xm_gelu(int64_t a);
// gelu(gate) * x, as one fused kernel.
int64_t xm_geglu(int64_t gate, int64_t x);
// a * f.
int64_t xm_scale(int64_t a, double f);
// a[..., index, ...] along axis (that axis is dropped).
int64_t xm_take_axis(int64_t a, int64_t index, int64_t axis);
// Rotary positions over the first `rotated` of dims (the rest are left
// alone), frequencies base^(2i / dims): Gemma's "proportional" kind.
int64_t xm_rope_partial(int64_t x, int64_t dims, int64_t rotated, double base, int64_t offset);
// Rows of table picked by the integer array ids: ids' shape + (dim).
int64_t xm_take_rows(int64_t table, int64_t ids);
// The first ndim of d0..d3 are the new shape (-1 infers one).
int64_t xm_reshape(int64_t a, int64_t ndim, int64_t d0, int64_t d1, int64_t d2, int64_t d3);
int64_t xm_swapaxes(int64_t a, int64_t i, int64_t j);
int64_t xm_concat(int64_t a, int64_t b, int64_t axis);
// Rotary position embedding over the last axis, positions from offset.
int64_t xm_rope(int64_t x, int64_t dims, double base, int64_t offset);
// softmax(q @ k.T * scale) @ v. causal != 0 masks later positions (the
// queries are the last positions of the keys). window > 0 also masks
// keys more than window - 1 positions back (sliding attention).
int64_t xm_attention(int64_t q, int64_t k, int64_t v, double scale, int64_t causal, int64_t window);
// The first n positions of a along axis.
int64_t xm_prefix(int64_t a, int64_t axis, int64_t n);
// x[:, -1:, :] of a 3 axis array.
int64_t xm_last_pos(int64_t x);

int64_t xm_ndim(int64_t a);
int64_t xm_dim(int64_t a, int64_t i);
// Evaluates a (the lazy graph runs here) and returns 0, or -1 on failure.
int64_t xm_eval(int64_t a);
// Evaluates a and returns the index of its largest value (a flattened);
// -1 on failure.
int64_t xm_argmax(int64_t a);
// A scalar array's value.
double xm_item(int64_t a);
// A probe: wraps the n bytes at data as a uint8 array through MLX's
// no-copy constructor and sums them on the device. The sum, plus 2^40
// when MLX used the memory in place (it copies when it cannot).
int64_t xm_nocopy_probe(const unsigned char *data, int64_t n);
// The values as float32, row major; valid until a is freed (Xo copies).
xm_bytes xm_to_f32(int64_t a);

#endif
