# A Metal thread that walks its own run of memory loses to adjacent threads reading adjacent floats

Status: Observed (2026-11-26, tasks #1012 and #1020, xo-lang/llm:engine/metal/kernels/ink.metal, Apple M5 Ultra)

## Symptom

Three kernels written to read less memory, or to read it "in order", were slower than the kernels they
replaced, with the same output tokens:

- One position's attention with a key's and a value's row read once a key/value head, a thread a key walking
  its 128 values for three heads (`ikattsc1`, `ikattvp`): generation after 5,113 tokens fell from 41.7 to 32.3
  tokens a second; the scores went from 1.91 to 3.72 ms a token at 16,468 tokens of context. The kernels it
  replaced read each row three times.
- The 16 relative-position terms of a key added inside the softmax's SIMD group, each lane walking a 32nd of
  the row's keys: 10 ms a token (the whole of a token's attention before it was 12). As a kernel of its own
  with a thread a (row, distance) the same terms take 0.44 ms.
- The message gate's gain and forget weights copied so that an output's 128 weights lie side by side, a thread
  an output reading its own run (`ikctlo2`): generation after 5,113 tokens 45.1 to 43.1, a 5,113-token read
  4,841 to 5,199 ms. In the stored layout an output's weights are 2H floats apart, and thread i's k-th read is
  next to thread i+1's k-th read.

## Cause

Not measured below the kernel level. What the three have in common: a thread's own loop over many elements is
slow on this GPU whatever the layout, and a layout in which the threads of a dispatch read neighbouring
addresses at the same step is fast even when one thread's own reads are far apart. Counting bytes read was the
wrong predictor each time.

## What works

- Give a thread little: a thread a (row, key) or a (row, distance), not a thread a row.
- For a product over a long run, matmul2d with the operand copied a tile at a time into threadgroup memory
  (each thread copies a few floats next to its neighbour's): one position's values over 16,468 keys went from
  8.06 to 1.93 ms a token, a batch's read of a 5,113-token prompt from 7.3 to 5.2 s.
- A sum that must walk a whole row (a softmax over 65,788 keys): chunks of 256 keys a thread and a second pass
  over the chunks' sums, 12.6 ms to about 2 ms a token.
- Measure the kernel alone (`XO_INK_KPROF`) before and after; keep the old kernel behind a switch until the
  figure is in.
