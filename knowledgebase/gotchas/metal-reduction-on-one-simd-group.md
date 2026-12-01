# A reducing GPU kernel on one SIMD group is slow in a chain of small kernels

Status: Observed (2026-11-26, xo-lang/llm:engine/metal/ink.xo, task #1001).

## Symptom

Inkling 2 Mini's token took 34.8 ms on the GPU though its heavy kernels (the experts, the 8 bit projections)
were about 15 ms of it by the kernel profile. The profile showed the small kernels at the top: the RMS norm
alone 37% of the time, 445 calls a token of about 30 us each. Fusing kernels to cut their number (about 1,650
to 1,150 a token) changed nothing (36.7 ms), and fusing a wide kernel into one SIMD group made a token 220 ms.

## Cause

A kernel that needs a sum over a whole vector (a norm, a product of two vectors) was written as one SIMD group
of 32 threads, each walking its share of the vector (72 of 2,304 elements) one element after the other, then
`simd_sum`. A GPU thread is slow at a serial walk, and nothing else runs meanwhile when the next kernel waits
for this one. A token is a chain of several hundred such kernels, so their serial length, not their count and
not their work, set the token's time. (The per-kernel profile, which runs each kernel in a batch of its own,
also adds a fixed cost a kernel, which made "too many kernels" look like the cause.)

## Fix

Run such a kernel as one threadgroup of 256 threads: a thread takes elements tid, tid + 256, ...; each SIMD
group's `simd_sum` goes to threadgroup memory (`threadgroup float part[8]`, written by the group's thread 0);
after `threadgroup_barrier(mem_flags::mem_threadgroup)` every thread adds the 8 partial sums. kernels/ink.metal:
ikrms, ikmixq, ikctlh2 (`IKW`, `IKG`); the caller passes the group width (`kadd(k, bufs, 256, rows, 256, ps)`).
The token went from 34.8 ms to 17.6 ms with the same output. A kernel with real work a element (the loop's
message gate, 128 terms a value) stays a thread a element.
