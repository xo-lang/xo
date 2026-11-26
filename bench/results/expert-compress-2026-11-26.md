# Do expert weights compress? (task #992, 2026-11-26)

Question (owner): can very fast compression make working with the models faster, by reading fewer bytes from
the SSD or by holding more experts in the same memory.

Method: `bench/qwen-lowbit/expert_compress.py` (python3 -I; Apple's libcompression through ctypes, one thread,
no model loaded): from each build's largest weight files, samples of 8 MiB spread through the file past its
first 256 MiB, compressed and decoded with LZ4, LZFSE and ZLIB. Ratio = raw / compressed bytes; speed = raw GB/s
of the decode, the best of 3. Mac Studio M3 Ultra.

| build | samples | LZ4 | LZFSE | ZLIB |
|---|---|---|---|---|
| GLM-5.3-Flash Maya-XS (GGUF, IQ1 to IQ3 experts) | 6 | 1.000x | 0.999x | 1.001x |
| GLM-5.3-Flash unsloth UD-Q2_K_XL (GGUF) | 9 | 1.000x | 1.011x at 1.9 GB/s | 1.016x at 0.39 GB/s |
| GLM-5.3-Flash MLX 4 bit | 12 | 1.034x at 16.4 GB/s | 1.180x at 1.30 GB/s | 1.183x at 0.39 GB/s |
| DeepSeek-V4.1-Flash oQ2e (MLX, 2 bit experts, 4 to 8 bit dense) | 12 | 1.048x at 15.6 GB/s | 1.148x at 1.33 GB/s | 1.152x at 0.38 GB/s |

Result: no. The low-bit GGUF experts do not compress at all (their codes are as good as random to a byte
codec), and the MLX builds give 15 to 18% only with the slow codecs, at 1.3 GB/s a thread; LZ4, the one fast
enough, saves 3 to 5%. The engine reads experts at 7.7 GB/s (Maya-XS at a 52,000 MB pool: 6,543 MB in 849 ms)
to 11.4 GB/s (the MLX 4 bit build: 244 GB in 21.4 s) with its threads, so at best a fifth fewer bytes would be
bought with a decode slower than the read it replaces. A compressed warm tier in memory would hold no more
experts than an uncompressed one for the builds worth running.

What is left of the idea: fewer bits a weight is the compression that works here (the quantised builds are
that already; task #991 looks at a factorised form below one bit), and the 4 bit build's 18% says its codes
are not used evenly, which a better quantiser, not a byte codec, would turn into quality.
