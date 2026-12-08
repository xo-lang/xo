# x86-64: a three-part lea saves an instruction and loses time

Status: Observed (2026-12-08, task #1749)

## Symptom

Folding the view data address of a Bytes value, `leaq (%rA,%rB), %rC;
leaq 16(%rC), %rD`, into one `leaq 16(%rA,%rB), %rD` (str_base_heap on
x86) cut std/timego's 9M-parse run from 8.30 to 8.01 G instructions under
callgrind, yet the run on the linux/amd64 host (AMD Ryzen 9 9955HX, Zen 5)
went from 262.1 to 267.5 and 268.9 ms (medians of 7, twice).

## Cause

A lea with base, index and displacement is a "complex" or "slow" lea:
longer latency and fewer ports than a one or two part lea on Intel cores
and on AMD Zen alike. On a dependent chain (the data address feeds each
byte load of two_digits) the two simple leas finish sooner than the one
complex lea.

## Fix

Keep the two simple leas for an address on a dependent chain; a complex
lea is worth it only off the critical path. Judge x86 address changes by
wall time on the amd64 host, never by callgrind's instruction count alone
(callgrind counts instructions, not latency). Folding the index and a
displacement into a load's own address (`movzbl 1(%rB,%rI)`) is fine: the
load's address unit takes all three parts at no extra latency.
