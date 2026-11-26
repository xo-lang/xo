# compress992.py (task #992): how well do expert weights compress with the fast codecs, and how fast do they
# decode. For each model directory: 12 samples of 8 MiB spread through its largest weight files (past the first
# 256 MiB, so headers and small tensors are not what is measured), each compressed and decoded with Apple's
# libcompression (LZ4, LZFSE, ZLIB level 5) through ctypes, one thread. Prints the ratio (raw / compressed) and the
# decode speed in GB/s of raw bytes, the best of 3. No model is loaded. Run with python3 -I.
import ctypes, os, sys, time, glob

lib = ctypes.CDLL("/usr/lib/libcompression.dylib")
for f in (lib.compression_encode_buffer, lib.compression_decode_buffer):
    f.restype = ctypes.c_size_t
    f.argtypes = [ctypes.c_char_p, ctypes.c_size_t, ctypes.c_char_p, ctypes.c_size_t, ctypes.c_void_p, ctypes.c_int]
ALGS = [("lz4", 0x100), ("lzfse", 0x801), ("zlib", 0x205)]
N = 8 << 20

def samples(d):
    files = sorted(glob.glob(os.path.join(d, "*.gguf")) + glob.glob(os.path.join(d, "*.safetensors")), key=os.path.getsize, reverse=True)[:4]
    out = []
    for f in files:
        z = os.path.getsize(f)
        if z < (512 << 20):
            continue
        with open(f, "rb") as fh:
            for k in range(3):
                fh.seek((256 << 20) + (z - (300 << 20)) * (2 * k + 1) // 6)
                out.append(fh.read(N))
    return out

for name, d in [a.split("=", 1) for a in sys.argv[1:]]:
    ss = samples(os.path.expanduser(d))
    if not ss:
        print(name, "no large weight files in", d)
        continue
    raw = sum(len(s) for s in ss)
    line = "%-22s %2d samples of 8 MiB:" % (name, len(ss))
    for an, code in ALGS:
        comp, best = 0, 0.0
        for s in ss:
            dst = ctypes.create_string_buffer(len(s) + (1 << 16))
            n = lib.compression_encode_buffer(dst, len(dst), s, len(s), None, code)
            if n == 0:
                n = len(s)
                comp += n
                continue
            comp += n
            c = dst.raw[:n]
            back = ctypes.create_string_buffer(len(s))
            t = 1e9
            for _ in range(3):
                t0 = time.perf_counter()
                m = lib.compression_decode_buffer(back, len(back), c, n, None, code)
                t = min(t, time.perf_counter() - t0)
            assert m == len(s) and back.raw == s, (an, m)
            best += t
        line += "  %s %.3fx" % (an, raw / comp) + (" at %.2f GB/s" % (raw / 1e9 / best) if best > 0 else " (not compressible)")
    print(line)
