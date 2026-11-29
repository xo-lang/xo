#include <dlfcn.h>
#include <pthread.h>
#import <Foundation/Foundation.h>
#import <Metal/Metal.h>
#include <CommonCrypto/CommonDigest.h>
#include <string.h>
#include <stdlib.h>
#include <sys/mman.h>
#include <errno.h>
#include <mach/mach_time.h>
#include <pthread.h>
#include <pthread/qos.h>
#include <libproc.h>
#include <unistd.h>
#include <unistd.h>
#include <fcntl.h>
#include "xometal.h"

static id<MTLDevice> dev;
static id<MTLCommandQueue> queue;
static NSMutableDictionary<NSNumber *, id> *objs;
static NSMutableDictionary<NSNumber *, NSNumber *> *offs; // in place buffers: where the data starts
static NSLock *lock;
static NSMutableDictionary<NSNumber *, NSNumber *> *aliases; // alias handle: its buffer
static NSMutableDictionary<NSNumber *, NSNumber *> *alias_at; // alias handle: its byte offset there
static int64_t next_id = 1;
static char err[1024];
static int64_t last_gpu_us;
static int64_t last_encode_us;
static int64_t group_rows = 1;
static char xg_devname[256];

// A kernel's time on the GPU inside a batch (xg_prof): each run gets
// its own compute pass whose start and end the GPU stamps (a counter
// sample buffer; Apple's GPUs sample at a pass's boundaries only), and
// xg_commit adds the differences up by kernel. The passes follow one
// another as the runs of one pass do, so this is the run's time in its
// place, which leaving it out or running it twice did not give (steps
// 76 to 79). A pass a run costs a little itself: the whole reads
// higher than unprofiled.
// (a sample buffer holds 32,768 bytes at most: 4096 stamps, 2048
// runs; PROF_BUFS of them)
#define PROF_PER 2048
#define PROF_BUFS 8
#define PROF_MAX (PROF_PER * PROF_BUFS)
static int prof_on;
static id<MTLCounterSampleBuffer> prof_sb[PROF_BUFS];
static id<MTLCounterSet> prof_set;
static NSUInteger prof_n;
static int64_t prof_k[PROF_MAX];
static NSMutableDictionary<NSNumber *, NSString *> *knames;
static NSMutableDictionary<NSNumber *, NSNumber *> *prof_ticks;
static NSMutableDictionary<NSNumber *, NSNumber *> *prof_cnt;
static char prof_text[32768];

static void fail(NSString *s) { strlcpy(err, s.UTF8String ?: "error", sizeof err); }

static int ready(void) {
  static dispatch_once_t once;
  dispatch_once(&once, ^{
    dev = MTLCreateSystemDefaultDevice();
    if (dev) queue = [dev newCommandQueue];
    objs = [NSMutableDictionary new];
    offs = [NSMutableDictionary new];
    aliases = [NSMutableDictionary new];
    alias_at = [NSMutableDictionary new];
    lock = [NSLock new];
  });
  if (!dev) fail(@"no Metal device");
  return dev != nil;
}

// What a handle resolves to for xg_add (its buffer and the byte offset
// kernels are handed), kept by handle so that a run's buffers cost an
// array read each: the dictionaries above, with a boxed number a
// lookup, were most of a token's 0.7 ms of encoding. An entry is
// dropped when its handle is pointed elsewhere, all of them when a
// handle is freed. Read and written with `lock` held.
static __unsafe_unretained id<MTLBuffer> *rc_buf;
static NSUInteger *rc_off;
static unsigned char *rc_ok;
static int64_t rc_cap;

static void rc_drop(int64_t h) {
  if (h >= 0 && h < rc_cap) rc_ok[h] = 0;
}

static void rc_clear(void) {
  if (rc_cap > 0) memset(rc_ok, 0, (size_t)rc_cap);
}

static void rc_room(int64_t h) {
  if (h < rc_cap) return;
  int64_t cap = rc_cap ? rc_cap : 4096;
  while (cap <= h) cap *= 2;
  rc_buf = (__unsafe_unretained id<MTLBuffer> *)realloc((void *)rc_buf, (size_t)cap * sizeof(void *));
  rc_off = (NSUInteger *)realloc(rc_off, (size_t)cap * sizeof(NSUInteger));
  rc_ok = (unsigned char *)realloc(rc_ok, (size_t)cap);
  memset(rc_ok + rc_cap, 0, (size_t)(cap - rc_cap));
  rc_cap = cap;
}

static int64_t keep(id o) {
  [lock lock];
  int64_t h = next_id++;
  objs[@(h)] = o;
  [lock unlock];
  return h;
}


// h, or what the alias h points at (the lock held).
static int64_t target(int64_t h) {
  NSNumber *t = aliases[@(h)];
  return t ? t.longLongValue : h;
}

static id get(int64_t h) {
  [lock lock];
  id o = objs[@(target(h))];
  [lock unlock];
  return o;
}

const char *xg_device(void) {
  if (!ready()) return "none";
  strlcpy(xg_devname, dev.name.UTF8String, sizeof xg_devname);
  return xg_devname;
}

const char *xg_last_error(void) { return err; }

const char *xg_self_path(void) {
  Dl_info info;
  if (dladdr((const void *)&xg_self_path, &info) == 0 || info.dli_fname == NULL) {
    return "";
  }
  return info.dli_fname;
}

// Per kernel handle: (used << 32) | writes, the buffer indexes it has and may write.
static NSMutableDictionary<NSNumber *, NSNumber *> *kaccess;

// (task #1051, xw #512: one library a (compile options, source) and one pipeline a (library, kernel name),
// kept for the process, backed by an on-disk MTLBinaryArchive per source digest so cold starts load
// compiled pipelines without recompiling from scratch; XO_METAL_ARCHIVE=0 disables the disk archive)
static NSMutableDictionary<NSString *, id<MTLLibrary>> *klibs;
static NSMutableDictionary<NSString *, NSMutableDictionary<NSString *, NSNumber *> *> *kpipes;
static NSMutableDictionary<NSString *, id<MTLBinaryArchive>> *karchs;
static NSMutableDictionary<NSString *, NSNumber *> *karch_loaded;
static NSMutableDictionary<NSString *, NSString *> *karch_paths;
static NSMutableSet<NSString *> *karch_dirty;
static int karch_atexit_set;

static void flush_archives(void) {
  @autoreleasepool {
    if (!karch_dirty || karch_dirty.count == 0) return;
    for (NSString *ckey in [karch_dirty allObjects]) {
      id<MTLBinaryArchive> arch = karchs[ckey];
      NSString *apath = karch_paths[ckey];
      if (!arch || !apath) continue;
      NSError *ae = nil;
      NSString *tmp = [NSString stringWithFormat:@"%@.tmp.%d", apath, (int)getpid()];
      if ([arch serializeToURL:[NSURL fileURLWithPath:tmp] error:&ae]) {
        rename(tmp.UTF8String, apath.UTF8String);
      } else {
        unlink(tmp.UTF8String);
      }
    }
    [karch_dirty removeAllObjects];
  }
}

static NSString *archive_dir_path(void) {
  const char *env = getenv("XO_METAL_ARCHIVE");
  if (env && !strcmp(env, "0")) return nil;
  const char *dir = getenv("XO_METAL_ARCHIVE_DIR");
  NSString *base = nil;
  if (dir && dir[0]) {
    base = @(dir);
  } else {
    const char *home = getenv("HOME");
    if (!home || !home[0]) return nil;
    base = [NSString stringWithFormat:@"%s/Library/Caches/xo/metal-archive", home];
  }
  [[NSFileManager defaultManager] createDirectoryAtPath:base withIntermediateDirectories:YES attributes:nil error:nil];
  return base;
}

static NSString *archive_path_for(NSString *ckey) {
  NSString *dir = archive_dir_path();
  if (!dir) return nil;
  NSString *osv = [[NSProcessInfo processInfo] operatingSystemVersionString] ?: @"";
  NSString *full = [NSString stringWithFormat:@"%@\n%@\n%@", dev.name ?: @"", osv, ckey];
  NSData *data = [full dataUsingEncoding:NSUTF8StringEncoding];
  unsigned char dig[CC_SHA256_DIGEST_LENGTH];
  CC_SHA256(data.bytes, (CC_LONG)data.length, dig);
  char hex[33];
  for (int i = 0; i < 16; i++) snprintf(hex + i * 2, 3, "%02x", dig[i]);
  hex[32] = '\0';
  return [NSString stringWithFormat:@"%@/%s.binarch", dir, hex];
}

int64_t xg_kernel(const char *src, const char *name) {
  @autoreleasepool {
    if (!ready()) return 0;
    if (!klibs) {
      klibs = [NSMutableDictionary new];
      kpipes = [NSMutableDictionary new];
      karchs = [NSMutableDictionary new];
      karch_loaded = [NSMutableDictionary new];
      karch_paths = [NSMutableDictionary new];
      karch_dirty = [NSMutableSet new];
    }
    if (!karch_atexit_set) {
      karch_atexit_set = 1;
      atexit(flush_archives);
    }
    const char *mm = getenv("XO_METAL_MATH");
    NSString *ssrc = @(src);
    NSString *sname = @(name);
    NSString *ckey = [NSString stringWithFormat:@"%s\n%@", mm ? mm : "", ssrc];
    NSMutableDictionary<NSString *, NSNumber *> *pmap = kpipes[ckey];
    if (pmap) {
      NSNumber *hit = pmap[sname];
      if (hit) return hit.longLongValue;
    }
    NSError *e = nil;
    // Metal 4's language for the tensor types and MetalPerformancePrimitives
    MTLCompileOptions *opts = [MTLCompileOptions new];
    if (@available(macOS 26.0, *)) opts.languageVersion = MTLLanguageVersion4_0;
    // XO_METAL_MATH=safe: no reordering or contraction of float
    // arithmetic (the default is Metal's fast math, under which the
    // same source gave other bits in another kernel); relaxed: Metal's
    // middle mode
    if (mm && @available(macOS 15.0, *)) {
      if (!strcmp(mm, "safe")) { opts.mathMode = MTLMathModeSafe; opts.mathFloatingPointFunctions = MTLMathFloatingPointFunctionsPrecise; }
      else if (!strcmp(mm, "relaxed")) opts.mathMode = MTLMathModeRelaxed;
    }
    id<MTLLibrary> lib = klibs[ckey];
    if (!lib) {
      lib = [dev newLibraryWithSource:ssrc options:opts error:&e];
      if (!lib) {
        // the description lists warnings first; keep from the first error's
        // line so the 1,024 byte message holds the error
        NSString *d = e.localizedDescription ?: @"error";
        NSRange r = [d rangeOfString:@"error:"];
        if (r.location != NSNotFound) {
          NSRange ln = [d lineRangeForRange:NSMakeRange(r.location, 0)];
          d = [d substringFromIndex:ln.location];
        }
        fail(d);
        return 0;
      }
      klibs[ckey] = lib;
    }
    id<MTLFunction> fn = [lib newFunctionWithName:sname];
    if (!fn) { fail([NSString stringWithFormat:@"no kernel function named %s", name]); return 0; }
    // (the kernel's own account of its buffers, for XO_METAL_CONC=7: bit
    // i of `used` when it has a buffer at index i, of `writes` when it
    // may write it; a kernel whose account cannot be had writes all)
    id<MTLBinaryArchive> arch = karchs[ckey];
    NSString *apath = karch_paths[ckey];
    BOOL from_disk = [karch_loaded[ckey] boolValue];
    if (!arch) {
      apath = archive_path_for(ckey);
      if (apath) {
        MTLBinaryArchiveDescriptor *ad = [MTLBinaryArchiveDescriptor new];
        if ([[NSFileManager defaultManager] fileExistsAtPath:apath]) {
          ad.url = [NSURL fileURLWithPath:apath];
          NSError *ae = nil;
          arch = [dev newBinaryArchiveWithDescriptor:ad error:&ae];
          if (arch) from_disk = YES;
        }
        if (!arch) {
          ad.url = nil;
          NSError *ae = nil;
          arch = [dev newBinaryArchiveWithDescriptor:ad error:&ae];
          from_disk = NO;
        }
        if (arch) {
          karchs[ckey] = arch;
          karch_paths[ckey] = apath;
          karch_loaded[ckey] = @(from_disk);
        }
      }
    }
    MTLComputePipelineReflection *refl = nil;
    id<MTLComputePipelineState> p = nil;
    if (arch) {
      MTLComputePipelineDescriptor *pd = [MTLComputePipelineDescriptor new];
      pd.computeFunction = fn;
      pd.binaryArchives = @[arch];
      BOOL arch_hit = NO;
      if (from_disk) {
        NSError *me = nil;
        p = [dev newComputePipelineStateWithDescriptor:pd options:(MTLPipelineOptionBindingInfo | MTLPipelineOptionFailOnBinaryArchiveMiss) reflection:&refl error:&me];
        if (p) arch_hit = YES;
      }
      if (!p) {
        p = [dev newComputePipelineStateWithDescriptor:pd options:MTLPipelineOptionBindingInfo reflection:&refl error:&e];
      }
      if (p && !arch_hit && apath) {
        NSError *ae = nil;
        if ([arch addComputePipelineFunctionsWithDescriptor:pd error:&ae]) {
          [karch_dirty addObject:ckey];
        }
      }
    } else {
      p = [dev newComputePipelineStateWithFunction:fn options:MTLPipelineOptionBindingInfo reflection:&refl error:&e];
    }
    if (!p) { fail(e.localizedDescription); return 0; }
    uint32_t used = 0xffffffffu, writes = 0xffffffffu;
    if (refl) {
      used = 0; writes = 0;
      for (id<MTLBinding> bd in refl.bindings) {
        if (bd.type != MTLBindingTypeBuffer || bd.index >= 30) continue;
        used |= 1u << bd.index;
        if (bd.access != MTLBindingAccessReadOnly) writes |= 1u << bd.index;
      }
    }
    int64_t kh = keep(p);
    if (!knames) knames = [NSMutableDictionary new];
    knames[@(kh)] = sname;
    if (!kaccess) kaccess = [NSMutableDictionary new];
    kaccess[@(kh)] = @(((uint64_t)used << 32) | writes);
    if (!pmap) { pmap = [NSMutableDictionary new]; kpipes[ckey] = pmap; }
    pmap[sname] = @(kh);
    return kh;
  }
}

int64_t xg_buffer(const unsigned char *data, int64_t n) {
  if (!ready() || n <= 0) { fail(@"empty buffer"); return 0; }
  id<MTLBuffer> b = [dev newBufferWithBytes:data length:(NSUInteger)n options:MTLResourceStorageModeShared];
  if (!b) { fail(@"buffer allocation failed"); return 0; }
  return keep(b);
}

// Keeps n bytes of mapped memory resident (mlock on whole pages): a
// model's weights mapped from its file are otherwise the first thing
// the system takes back when memory is short, and the next token
// waits for the disk. 0, or errno.
int64_t xg_wire(const unsigned char *data, int64_t n) {
  if (n <= 0) return 0;
  uintptr_t page = (uintptr_t)getpagesize();
  uintptr_t off = (uintptr_t)data % page;
  size_t len = ((size_t)n + off + page - 1) / page * page;
  if (mlock((void *)((uintptr_t)data - off), len) != 0) return errno;
  return 0;
}

// XO_METAL_PREFAULT=1: a mapped buffer's pages are read on other
// threads from the moment it is handed over (a byte a page, 64 MB a
// block, every core), so the GPU's first use of the weights finds them
// in memory instead of faulting them in one at a time (the first prompt
// of a process: 0.26 to 0.95 s). Nothing waits for it.
// XO_METAL_WARM=N: before the first batch, every mapped buffer is bound
// once (a 16 byte blit) from N threads, a command buffer each, so the
// GPU's mapping of the weights is made on several threads at once and
// not buffer by buffer inside the first prompt (a probe, step 88).
// (a set: xg_free takes a freed buffer out, or it would stay alive, and
// its pages wired, for the life of the process: qwen.xo frees the
// buffers of experts it no longer holds)
static NSMutableSet *inplace;
static void warm_inplace(void) {
  static int done = 0;
  if (done) return;
  done = 1;
  const char *e = getenv("XO_METAL_WARM");
  int groups = e ? atoi(e) : 0;
  if (groups <= 0) return;
  NSArray *bs;
  [lock lock];
  bs = [inplace allObjects];
  [lock unlock];
  if (bs.count == 0) return;
  dispatch_apply((size_t)groups, dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^(size_t g) {
    @autoreleasepool {
      id<MTLBuffer> dst = [dev newBufferWithLength:16384 options:MTLResourceStorageModeShared];
      id<MTLCommandBuffer> cb = [queue commandBuffer];
      id<MTLBlitCommandEncoder> en = [cb blitCommandEncoder];
      for (NSUInteger i = g; i < bs.count; i += (NSUInteger)groups)
        [en copyFromBuffer:bs[i] sourceOffset:0 toBuffer:dst destinationOffset:0 size:16];
      [en endEncoding];
      [cb commit];
      [cb waitUntilCompleted];
    }
  });
}

static void prefault(const void *p, size_t len) {
  static int on = -1;
  if (on < 0) { const char *e = getenv("XO_METAL_PREFAULT"); on = (e && e[0] == '1') ? 1 : 0; }
  if (!on) return;
  dispatch_queue_t q = dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0);
  dispatch_async(q, ^{
    size_t chunk = (size_t)64 << 20, blocks = (len + chunk - 1) / chunk;
    dispatch_apply(blocks, q, ^(size_t i) {
      const volatile unsigned char *b = (const volatile unsigned char *)p + i * chunk;
      size_t end = (i + 1) * chunk > len ? len - i * chunk : chunk;
      unsigned sum = 0;
      for (size_t o = 0; o < end; o += 16384) sum += b[o];
      (void)sum;
    });
  });
}

int64_t xg_buffer_in_place(const unsigned char *data, int64_t n) {
  if (!ready() || n <= 0) { fail(@"empty buffer"); return 0; }
  // XO_METAL_COPY=1 (a probe): the bytes copied into memory Metal
  // allocates, as xg_buffer does, in place of the mapped file's pages
  {
    static int copy = -1;
    if (copy < 0) { const char *e = getenv("XO_METAL_COPY"); copy = (e && e[0] == '1') ? 1 : ((e && e[0] == '2') ? 2 : 0); }
    if (copy == 1) return xg_buffer(data, n);
    if (copy == 2) {
      // (2: into a private buffer, the GPU's own memory, by a blit)
      uintptr_t pg = (uintptr_t)getpagesize();
      uintptr_t o2 = (uintptr_t)data % pg;
      NSUInteger l2 = ((NSUInteger)n + o2 + pg - 1) / pg * pg;
      id<MTLBuffer> src = [dev newBufferWithBytesNoCopy:(void *)((uintptr_t)data - o2) length:l2 options:MTLResourceStorageModeShared deallocator:nil];
      id<MTLBuffer> dst = [dev newBufferWithLength:l2 options:MTLResourceStorageModePrivate];
      if (!src || !dst) { fail(@"no private buffer"); return 0; }
      id<MTLCommandBuffer> cb = [queue commandBuffer];
      id<MTLBlitCommandEncoder> en = [cb blitCommandEncoder];
      [en copyFromBuffer:src sourceOffset:0 toBuffer:dst destinationOffset:0 size:l2];
      [en endEncoding];
      [cb commit];
      [cb waitUntilCompleted];
      int64_t h2 = keep(dst);
      [lock lock];
      offs[@(h2)] = @(o2);
      [lock unlock];
      return h2;
    }
  }
  // a kernel reads 4 byte words through this memory: at an odd address
  // it reads other values, with no error (Gemma 4 E4B's file as
  // downloaded gave plausible, wrong embeddings)
  if ((uintptr_t)data % 4 != 0) { fail(@"the tensor is not 4 byte aligned in its file: align the file first (mlxgen align IN OUT)"); return 0; }
  // Metal wants whole pages: the buffer starts at the page holding data
  // and the kernels are handed the offset
  uintptr_t page = (uintptr_t)getpagesize();
  uintptr_t off = (uintptr_t)data % page;
  NSUInteger len = ((NSUInteger)n + off + page - 1) / page * page;
  id<MTLBuffer> b = [dev newBufferWithBytesNoCopy:(void *)((uintptr_t)data - off) length:len options:MTLResourceStorageModeShared deallocator:nil];
  if (!b) { fail(@"Metal refused the memory in place"); return 0; }
  int64_t h = keep(b);
  prefault((void *)((uintptr_t)data - off), (size_t)len);
  [lock lock];
  if (!inplace) inplace = [NSMutableSet set];
  [inplace addObject:b];
  [lock unlock];
  [lock lock];
  offs[@(h)] = @(off);
  [lock unlock];
  return h;
}

int64_t xg_alloc(int64_t n) {
  if (!ready() || n <= 0) { fail(@"empty buffer"); return 0; }
  id<MTLBuffer> b = [dev newBufferWithLength:(NSUInteger)n options:MTLResourceStorageModeShared];
  // a new buffer is zero filled by Metal; clearing it again here would
  // touch every page of scratch space that may never be used
  if (!b) { fail(@"buffer allocation failed"); return 0; }
  return keep(b);
}

static int64_t run(int64_t kernel, int64_t *hs, int64_t gx, int64_t gy, int64_t threads, uint32_t *ps) {
  @autoreleasepool {
    id<MTLComputePipelineState> p = get(kernel);
    if (!p) { fail(@"no such kernel"); return -1; }
    uint64_t t0 = mach_absolute_time();
    id<MTLCommandBuffer> cb = [queue commandBuffer];
    id<MTLComputeCommandEncoder> enc = [cb computeCommandEncoder];
    [enc setComputePipelineState:p];
    for (int i = 0; i < 4; i++) {
      if (!hs[i]) continue;
      id<MTLBuffer> b = get(hs[i]);
      if (!b) { [enc endEncoding]; fail(@"no such buffer"); return -1; }
      [lock lock];
      NSUInteger off = offs[@(hs[i])].unsignedIntegerValue;
      [lock unlock];
      [enc setBuffer:b offset:off atIndex:i];
    }
    [enc setBytes:ps length:4 * sizeof(uint32_t) atIndex:4];
    if (threads > 0) {
      [enc dispatchThreadgroups:MTLSizeMake((NSUInteger)gx, (NSUInteger)gy, 1) threadsPerThreadgroup:MTLSizeMake((NSUInteger)threads, 1, 1)];
    } else {
      NSUInteger w = p.threadExecutionWidth;
      NSUInteger h = p.maxTotalThreadsPerThreadgroup / w;
      if (gy == 1) { w = p.maxTotalThreadsPerThreadgroup; h = 1; }
      if (w > (NSUInteger)gx) w = (NSUInteger)gx;
      if (h > (NSUInteger)gy) h = (NSUInteger)gy;
      [enc dispatchThreads:MTLSizeMake((NSUInteger)gx, (NSUInteger)gy, 1) threadsPerThreadgroup:MTLSizeMake(w, h, 1)];
    }
    [enc endEncoding];
    [cb commit];
    [cb waitUntilCompleted];
    if (cb.error) { fail(cb.error.localizedDescription); return -1; }
    last_gpu_us = (int64_t)((cb.GPUEndTime - cb.GPUStartTime) * 1e6);
    mach_timebase_info_data_t tb;
    mach_timebase_info(&tb);
    return (int64_t)((mach_absolute_time() - t0) * tb.numer / tb.denom / 1000);
  }
}

int64_t xg_run(int64_t kernel, int64_t b0, int64_t b1, int64_t b2, int64_t b3,
               int64_t gx, int64_t gy, int64_t p0, int64_t p1, int64_t p2, int64_t p3) {
  int64_t hs[4] = {b0, b1, b2, b3};
  uint32_t ps[4] = {(uint32_t)p0, (uint32_t)p1, (uint32_t)p2, (uint32_t)p3};
  return run(kernel, hs, gx, gy, 0, ps);
}

int64_t xg_run_groups(int64_t kernel, int64_t b0, int64_t b1, int64_t b2, int64_t b3,
                      int64_t gx, int64_t gy, int64_t threads,
                      int64_t p0, int64_t p1, int64_t p2, int64_t p3) {
  int64_t hs[4] = {b0, b1, b2, b3};
  uint32_t ps[4] = {(uint32_t)p0, (uint32_t)p1, (uint32_t)p2, (uint32_t)p3};
  if (threads <= 0) { fail(@"xg_run_groups: threads must be positive"); return -1; }
  return run(kernel, hs, gx, gy, threads, ps);
}

static id<MTLCommandBuffer> batch_cb;
static id<MTLComputeCommandEncoder> batch_enc;
static uint64_t batch_t0;
static int batch_bad;
// A batch is handed to the GPU a part at a time: after batch_chunk runs
// the command buffer so far is committed and encoding goes on in a new
// one, so the GPU works while the rest is encoded (a token of Gemma 4
// E4B is about 450 runs and 0.7 ms of encoding, which the GPU otherwise
// sat out). The queue keeps the parts in order. 0: one command buffer.
static int64_t batch_chunk = 32;
static int64_t batch_runs;
static NSMutableArray<id<MTLCommandBuffer>> *batch_sent;
void xg_batch_chunk(int64_t runs) { batch_chunk = runs < 0 ? 0 : runs; }
static int batch_spin;
void xg_batch_spin(int64_t on) { batch_spin = on != 0; }

// XO_METAL_CONC=1 (task #811): the batch's encoders dispatch
// concurrently, with a buffer barrier before every run but one that
// xg_free_next marks as independent of the run before it.
static int conc_on = -1, free_next;
// XO_METAL_CONC=7 (task #1026, a prototype): the shim places the
// barriers itself. Since the last barrier (or the encoder's start) it
// keeps the buffers runs wrote and the buffers they only read; a run
// gets a barrier only when it has a buffer one of them wrote, or writes
// one that one of them read. A buffer is the Metal buffer under the
// handle. Without a hint a run is taken to touch the whole buffer, so
// two ranges of one buffer conflict; xg_ranges before a run gives the
// bytes it touches at each binding, and two runs then conflict only
// where their bytes of one buffer overlap. Past AUTO_CAP entries the
// next run takes a barrier.
#define AUTO_CAP 96
// (a buffer here is its object's address, or a made-up id from the
// test hook xg_auto_judge)
static uintptr_t auto_w[AUTO_CAP], auto_r[AUTO_CAP];
static NSUInteger auto_wlo[AUTO_CAP], auto_whi[AUTO_CAP], auto_rlo[AUTO_CAP], auto_rhi[AUTO_CAP];
static int auto_nw, auto_nr;
// XO_METAL_CONC_HIST=1: which runs got level 7's barriers and why, for
// the line at exit: the kernel that got the barrier, its binding, the
// kernel whose earlier write (or read) of that buffer caused it.
static int64_t auto_wk[AUTO_CAP], auto_rk[AUTO_CAP];
#define HIST_CAP 2048
static struct { int64_t k, ck; int idx, kind; int64_t n; } hist[HIST_CAP];
static int hist_n, hist_on = -1;
static int64_t hist_lost;
// kind: 0 an earlier write, 1 an earlier read (this run writes), 2 the
// tracked list was full
static void hist_add(int64_t k, int64_t ck, int idx, int kind) {
  for (int i = 0; i < hist_n; i++) {
    if (hist[i].k == k && hist[i].ck == ck && hist[i].idx == idx && hist[i].kind == kind) { hist[i].n++; return; }
  }
  if (hist_n == HIST_CAP) { hist_lost++; return; }
  hist[hist_n].k = k; hist[hist_n].ck = ck; hist[hist_n].idx = idx; hist[hist_n].kind = kind; hist[hist_n].n = 1;
  hist_n++;
}
// The next xg_add's hint: binding i touches bytes lo_hi[2i] up to (not
// including) lo_hi[2i+1], counted from where the binding starts (an
// alias's offset is added by the shim). hi <= lo: the whole buffer. A
// wrong hint is a data race the shim cannot see.
static int64_t hint_lo[30], hint_hi[30];
static int hint_n;
void xg_ranges(const int64_t *lo_hi, int64_t count) {
  int64_t pairs = count / 2;
  hint_n = pairs < 0 ? 0 : pairs > 30 ? 30 : (int)pairs;
  for (int i = 0; i < hint_n; i++) { hint_lo[i] = lo_hi[2 * i]; hint_hi[i] = lo_hi[2 * i + 1]; }
}
static int64_t auto_barriers, auto_runs;
int64_t xg_auto_barriers(void) { return auto_barriers; }
// (a line on standard error when a process that used level 7 ends)
static void auto_report(void) {
  fprintf(stderr, "xometal: XO_METAL_CONC=7 placed %lld barriers for %lld runs\n", (long long)auto_barriers, (long long)auto_runs);
  for (int shown = 0; shown < 20 && shown < hist_n; shown++) {
    int best = -1;
    for (int i = 0; i < hist_n; i++) if (hist[i].n > 0 && (best < 0 || hist[i].n > hist[best].n)) best = i;
    if (best < 0) break;
    NSString *a = knames[@(hist[best].k)], *b = knames[@(hist[best].ck)];
    if (hist[best].kind == 2) fprintf(stderr, "xometal: barriers %lld: %s, the tracked list full\n", (long long)hist[best].n, a ? a.UTF8String : "?");
    else fprintf(stderr, "xometal: barriers %lld: %s binding %d after %s's %s\n", (long long)hist[best].n, a ? a.UTF8String : "?", hist[best].idx, b ? b.UTF8String : "?", hist[best].kind ? "read" : "write");
    hist[best].n = 0;
  }
  if (hist_lost) fprintf(stderr, "xometal: barriers %lld more not counted by cause (over %d causes)\n", (long long)hist_lost, HIST_CAP);
}
int64_t xg_auto_runs(void) { return auto_runs; }
// One binding of a run for the judgment: the buffer, the bytes of it
// the run touches (lo up to hi), whether the run may write them, and the
// binding's index (for the histogram).
typedef struct { uintptr_t b; NSUInteger lo, hi; int w, idx; } auto_use;
// Level 7's judgment of one run: 1 when it needs a barrier before it,
// which is when one of its bindings overlaps bytes a run since the last
// barrier wrote (a read after a write, a write after a write), or it
// writes bytes one of them read (a write after a read), or the lists
// are full. Two reads never conflict. The run's own bindings are then
// kept for the runs after it (after a barrier they are all that is
// kept); one already kept with the same bytes is not kept twice.
static int auto_judge(const auto_use *u, int n, int64_t kernel) {
  if (hist_on < 0) { const char *e = getenv("XO_METAL_CONC_HIST"); hist_on = e && e[0] == '1'; }
  int need = auto_nw + n > AUTO_CAP || auto_nr + n > AUTO_CAP;
  if (need && hist_on) hist_add(kernel, 0, 0, 2);
  for (int i = 0; i < n && !need; i++) {
    for (int j = 0; j < auto_nw && !need; j++) {
      need = auto_w[j] == u[i].b && u[i].lo < auto_whi[j] && auto_wlo[j] < u[i].hi;
      if (need && hist_on) hist_add(kernel, auto_wk[j], u[i].idx, 0);
    }
    if (u[i].w) for (int j = 0; j < auto_nr && !need; j++) {
      need = auto_r[j] == u[i].b && u[i].lo < auto_rhi[j] && auto_rlo[j] < u[i].hi;
      if (need && hist_on) hist_add(kernel, auto_rk[j], u[i].idx, 1);
    }
  }
  if (need) { auto_nw = 0; auto_nr = 0; }
  for (int i = 0; i < n; i++) {
    int have = 0;
    if (u[i].w) {
      for (int j = 0; j < auto_nw && !have; j++) have = auto_w[j] == u[i].b && auto_wlo[j] == u[i].lo && auto_whi[j] == u[i].hi;
      if (!have) { auto_w[auto_nw] = u[i].b; auto_wk[auto_nw] = kernel; auto_wlo[auto_nw] = u[i].lo; auto_whi[auto_nw++] = u[i].hi; }
    } else {
      for (int j = 0; j < auto_nr && !have; j++) have = auto_r[j] == u[i].b && auto_rlo[j] == u[i].lo && auto_rhi[j] == u[i].hi;
      if (!have) { auto_r[auto_nr] = u[i].b; auto_rk[auto_nr] = kernel; auto_rlo[auto_nr] = u[i].lo; auto_rhi[auto_nr++] = u[i].hi; }
    }
  }
  return need;
}
// The judgment alone, for tests without a GPU: a run of count / 4
// bindings, each (a made-up buffer id, lo, hi, 1 when written); hi <= lo
// is the whole buffer. Gives 1 when xg_add would place a barrier. It
// shares the lists with real runs: call xg_auto_reset before and after.
int64_t xg_auto_judge(const int64_t *uses, int64_t count) {
  auto_use u[30];
  int n = (int)(count / 4);
  if (n > 30) n = 30;
  for (int i = 0; i < n; i++) {
    u[i].b = (uintptr_t)uses[4 * i];
    u[i].lo = 0; u[i].hi = NSUIntegerMax;
    if (uses[4 * i + 1] >= 0 && uses[4 * i + 2] > uses[4 * i + 1]) { u[i].lo = (NSUInteger)uses[4 * i + 1]; u[i].hi = (NSUInteger)uses[4 * i + 2]; }
    u[i].w = uses[4 * i + 3] != 0;
    u[i].idx = i;
  }
  return auto_judge(u, n, 0);
}
// Forgets what runs read and wrote, as a barrier or a new encoder does.
void xg_auto_reset(void) { auto_nw = 0; auto_nr = 0; }
static id<MTLComputeCommandEncoder> new_enc(id<MTLCommandBuffer> cb) {
  if (conc_on < 0) { const char *e = getenv("XO_METAL_CONC"); conc_on = e && e[0] >= '1' && e[0] <= '7' ? e[0] - '0' : 0; }
  // (a new encoder runs after the one before it: what was read and
  // written before it is settled)
  auto_nw = 0; auto_nr = 0;
  return conc_on > 0 ? [cb computeCommandEncoderWithDispatchType:MTLDispatchTypeConcurrent] : [cb computeCommandEncoder];
}
void xg_free_next(void) { free_next = 1; }
// (XO_METAL_CONC=2 only: the norms' marks)
void xg_free_more(void) { if (conc_on >= 2) free_next = 1; }
// (XO_METAL_CONC=3 only: the expert setup's marks)
void xg_free_more3(void) { if (conc_on >= 3) free_next = 1; }
// Sets the level for the batches begun after it (over XO_METAL_CONC).
void xg_conc_set(int64_t level) { conc_on = level < 0 ? 0 : level > 7 ? 7 : (int)level; }
// The XO_METAL_CONC level (0 when off).
int64_t xg_conc(void) { if (conc_on < 0) { const char *e = getenv("XO_METAL_CONC"); conc_on = e && e[0] >= '1' && e[0] <= '7' ? e[0] - '0' : 0; } return conc_on; }

void xg_begin(void) {
  if (!ready()) return;
  batch_t0 = mach_absolute_time();
  batch_cb = [queue commandBuffer];
  batch_enc = new_enc(batch_cb);
  free_next = 0;
  batch_bad = 0;
  batch_runs = 0;
  batch_sent = [NSMutableArray array];
}

// The i-th sample buffer, made on its first use (nil when it cannot be).
static id<MTLCounterSampleBuffer> prof_buf(NSUInteger i) {
  if (i >= PROF_BUFS || !prof_set) return nil;
  if (!prof_sb[i]) {
    MTLCounterSampleBufferDescriptor *sd = [MTLCounterSampleBufferDescriptor new];
    sd.counterSet = prof_set;
    sd.storageMode = MTLStorageModeShared;
    sd.sampleCount = 2 * PROF_PER;
    NSError *e = nil;
    prof_sb[i] = [dev newCounterSampleBufferWithDescriptor:sd error:&e];
    if (!prof_sb[i]) fail(e.localizedDescription);
  }
  return prof_sb[i];
}

int64_t xg_add(int64_t kernel, const int64_t *bufs, int64_t buf_count,
               int64_t gx, int64_t gy, int64_t group_width, const uint32_t *params, int64_t count) {
  if (!batch_enc) { fail(@"xg_add outside a batch"); return -1; }
  id<MTLComputePipelineState> p = get(kernel);
  if (!p || buf_count > 29) { fail(@"no such kernel, or more than 29 buffers"); batch_bad = 1; return -1; }
  if (prof_on && prof_n < PROF_MAX && prof_buf(prof_n / PROF_PER)) {
    [batch_enc endEncoding];
    MTLComputePassDescriptor *pd = [MTLComputePassDescriptor computePassDescriptor];
    pd.sampleBufferAttachments[0].sampleBuffer = prof_sb[prof_n / PROF_PER];
    pd.sampleBufferAttachments[0].startOfEncoderSampleIndex = 2 * (prof_n % PROF_PER);
    pd.sampleBufferAttachments[0].endOfEncoderSampleIndex = 2 * (prof_n % PROF_PER) + 1;
    batch_enc = [batch_cb computeCommandEncoderWithDescriptor:pd];
    // XO_METAL_LABELS=1 (with the per-kernel profile, which gives every run its own encoder): the encoder is
    // labeled with the kernel's name, so a GPU trace (xctrace's Metal instruments) shows runs by kernel
    static int labels = -1;
    if (labels < 0) labels = getenv("XO_METAL_LABELS") ? 1 : 0;
    if (labels) { NSString *kn = knames[@(kernel)]; if (kn) batch_enc.label = kn; }
    prof_k[prof_n++] = kernel;
  }
  [batch_enc setComputePipelineState:p];
  uint64_t kacc = ~0ull;
  auto_use run_u[30];
  int run_n = 0;
  if (conc_on == 7) {
    // (a small table in front of the dictionary: a lookup a run was a
    // third of level 7's encode cost)
    static int64_t kc_key[256];
    static uint64_t kc_val[256];
    int s = (int)(kernel & 255);
    if (kc_key[s] != kernel) {
      NSNumber *ka = kaccess[@(kernel)];
      kc_val[s] = ka ? ka.unsignedLongLongValue : ~0ull;
      kc_key[s] = kernel;
    }
    kacc = kc_val[s];
  }
  [lock lock];
  for (int64_t i = 0; i < buf_count; i++) {
    int64_t a = bufs[i];
    if (a <= 0) continue;
    rc_room(a);
    if (!rc_ok[a]) {
      int64_t h = target(a);
      id<MTLBuffer> b = objs[@(h)];
      if (!b) { [lock unlock]; fail(@"no such buffer"); batch_bad = 1; return -1; }
      rc_buf[a] = b;
      rc_off[a] = offs[@(h)].unsignedIntegerValue + alias_at[@(a)].unsignedIntegerValue;
      rc_ok[a] = 1;
    }
    [batch_enc setBuffer:rc_buf[a] offset:rc_off[a] atIndex:(NSUInteger)i];
    if (conc_on == 7 && i < 30 && ((kacc >> 32) >> i) & 1) {
      if (run_n < 30) {
        run_u[run_n].b = (uintptr_t)(__bridge void *)rc_buf[a]; run_u[run_n].w = (kacc >> i) & 1; run_u[run_n].idx = (int)i;
        run_u[run_n].lo = 0; run_u[run_n].hi = NSUIntegerMax;
        if (i < hint_n && hint_lo[i] >= 0 && hint_hi[i] > hint_lo[i]) {
          run_u[run_n].lo = rc_off[a] + (NSUInteger)hint_lo[i];
          run_u[run_n].hi = rc_off[a] + (NSUInteger)hint_hi[i];
        }
        run_n++;
      }
    }
  }
  [lock unlock];
  if (count > 0) [batch_enc setBytes:params length:(NSUInteger)count * sizeof(uint32_t) atIndex:30];
  NSUInteger w = p.threadExecutionWidth;
  NSUInteger h = p.maxTotalThreadsPerThreadgroup / w;
  if (gy == 1) { w = p.maxTotalThreadsPerThreadgroup; h = 1; }
  if (group_width > 0) { w = (NSUInteger)group_width; h = (NSUInteger)group_rows; }
  if (w > (NSUInteger)gx) w = (NSUInteger)gx;
  if (h > (NSUInteger)gy) h = (NSUInteger)gy;
  if (conc_on == 7) {
    if (auto_judge(run_u, run_n, kernel)) {
      [batch_enc memoryBarrierWithScope:MTLBarrierScopeBuffers];
      auto_barriers++;
    }
    if (auto_runs++ == 0) atexit(auto_report);
  } else if (conc_on > 0 && !free_next) [batch_enc memoryBarrierWithScope:MTLBarrierScopeBuffers];
  free_next = 0;
  hint_n = 0;
  // XO_METAL_SKIP=name,name (task #1051): a measurement of a kernel's wall ceiling, not for output: the runs of these kernels are
  // not dispatched, so the results are wrong and the time is the batch's without them.
  static NSSet<NSString *> *skip_set; static int skip_init;
  if (!skip_init) {
    skip_init = 1;
    const char *e = getenv("XO_METAL_SKIP");
    if (e && e[0]) skip_set = [NSSet setWithArray:[@(e) componentsSeparatedByString:@","]];
  }
  if (skip_set && [skip_set containsObject:(knames[@(kernel)] ?: @"")]) { batch_runs++; return 0; }
  [batch_enc dispatchThreads:MTLSizeMake((NSUInteger)gx, (NSUInteger)gy, 1) threadsPerThreadgroup:MTLSizeMake(w, h, 1)];
  batch_runs++;
  // the first part goes after 4 runs, so the GPU starts at once
  if (batch_chunk > 0 && (batch_runs % batch_chunk == 0 || batch_runs == 4)) {
    [batch_enc endEncoding];
    [batch_cb commit];
    [batch_sent addObject:batch_cb];
    batch_cb = [queue commandBuffer];
    batch_enc = new_enc(batch_cb);
  }
  return 0;
}

// XO_METAL_CBLOG=1 (task #1051): after each batch's wait, one stderr line: the parts (command buffers), the
// GPU busy time (the union of the parts' start to end), the gaps between parts, the gap before the batch's
// first part since the last batch's end, the batch's span, and (xg_commit) the encode and wait microseconds.
static CFTimeInterval cblog_last_end;
static int64_t cblog_wait_prev;
static void cblog(NSArray<id<MTLCommandBuffer>> *parts, const char *kind, int64_t enc_us, int64_t wait_us) {
  static int on = -1;
  if (on < 0) { const char *e = getenv("XO_METAL_CBLOG"); on = e && e[0] == '1'; }
  if (!on || parts.count == 0) return;
  CFTimeInterval prev = 0, busy = 0, gaps = 0;
  int first = 1;
  for (id<MTLCommandBuffer> c in parts) {
    CFTimeInterval a = c.GPUStartTime, b = c.GPUEndTime;
    if (first) { prev = a; first = 0; }
    if (a > prev) gaps += a - prev;
    CFTimeInterval s0 = a > prev ? a : prev;
    if (b > s0) busy += b - s0;
    if (b > prev) prev = b;
  }
  CFTimeInterval lead = cblog_last_end > 0 ? parts[0].GPUStartTime - cblog_last_end : 0;
  fprintf(stderr, "CBLOG %s parts=%lu busy_us=%lld gaps_us=%lld lead_gap_us=%lld span_us=%lld enc_us=%lld wait_us=%lld\n",
          kind, (unsigned long)parts.count, (long long)(busy * 1e6), (long long)(gaps * 1e6), (long long)(lead * 1e6),
          (long long)((prev - parts[0].GPUStartTime) * 1e6), (long long)enc_us, (long long)wait_us);
  cblog_last_end = prev;
}

// Batches committed and not yet waited for, oldest first: each is its
// parts (command buffers) in order. A token's batch can be handed over
// before the one before it has finished (the queue runs them in order),
// so the GPU never waits for the calling thread between tokens.
static NSMutableArray<NSArray<id<MTLCommandBuffer>> *> *flying;

int64_t xg_commit_async(void) {
  @autoreleasepool {
    if (!batch_enc) { fail(@"xg_commit_async outside a batch"); return -1; }
    [batch_enc endEncoding];
    [batch_cb commit];
    [batch_sent addObject:batch_cb];
    if (!flying) flying = [NSMutableArray array];
    [flying addObject:[batch_sent copy]];
    batch_enc = nil;
    batch_cb = nil;
    batch_sent = nil;
    return batch_bad ? -1 : 0;
  }
}

// Waits for the oldest batch xg_commit_async handed over: its
// microseconds on the GPU, -1 on failure or when there is none.
int64_t xg_wait(void) {
  @autoreleasepool {
    if (flying.count == 0) { fail(@"xg_wait with no batch in flight"); return -1; }
    NSArray<id<MTLCommandBuffer>> *parts = flying[0];
    [flying removeObjectAtIndex:0];
    id<MTLCommandBuffer> last = parts.lastObject;
    [last waitUntilCompleted];
    NSError *e = nil;
    for (id<MTLCommandBuffer> c in parts) {
      if (c.error && !e) e = c.error;
    }
    if (e) { fail(e.localizedDescription); return -1; }
    last_gpu_us = (int64_t)((last.GPUEndTime - parts[0].GPUStartTime) * 1e6);
    cblog(parts, "async", 0, 0);
    return last_gpu_us;
  }
}

// The oldest batch in flight is no longer waited for (it still runs,
// and before anything handed over after it).
void xg_forget(void) {
  if (flying.count > 0) [flying removeObjectAtIndex:0];
}

// (task #987: the microseconds of every xg_commit batch from xg_begin to the wait's return, and of the part
// from the commit to the wait's return)
static int64_t batch_us_all, wait_us_all;
int64_t xg_batch_us(void) { return batch_us_all; }
void xg_qos(int64_t cls) {
  pthread_set_qos_class_self_np(cls == 1 ? QOS_CLASS_USER_INTERACTIVE : QOS_CLASS_USER_INITIATED, 0);
}
int64_t xg_wait_us(void) { return wait_us_all; }
int64_t xg_commit(void) {
  @autoreleasepool {
    if (!batch_enc) { fail(@"xg_commit outside a batch"); return -1; }
    [batch_enc endEncoding];
    warm_inplace();
    {
      mach_timebase_info_data_t tb0;
      mach_timebase_info(&tb0);
      last_encode_us = (int64_t)((mach_absolute_time() - batch_t0) * tb0.numer / tb0.denom / 1000);
    }
    uint64_t c0 = mach_absolute_time();
    [batch_cb commit];
    if (batch_spin) {
      // a probe: watch the status in place of sleeping until woken
      while (batch_cb.status < MTLCommandBufferStatusCompleted) {}
    }
    [batch_cb waitUntilCompleted];
    {
      mach_timebase_info_data_t tb1;
      mach_timebase_info(&tb1);
      uint64_t c1 = mach_absolute_time();
      wait_us_all += (int64_t)((c1 - c0) * tb1.numer / tb1.denom / 1000);
      batch_us_all += (int64_t)((c1 - batch_t0) * tb1.numer / tb1.denom / 1000);
    }
    CFTimeInterval g0 = batch_sent.count > 0 ? batch_sent[0].GPUStartTime : batch_cb.GPUStartTime;
    last_gpu_us = (int64_t)((batch_cb.GPUEndTime - g0) * 1e6);
    {
      NSMutableArray<id<MTLCommandBuffer>> *all = [NSMutableArray arrayWithArray:batch_sent ? batch_sent : @[]];
      [all addObject:batch_cb];
      cblog(all, "sync", last_encode_us, wait_us_all - cblog_wait_prev);
      cblog_wait_prev = wait_us_all;
    }
    if (prof_on && prof_n > 0) {
      for (NSUInteger at = 0; at < prof_n; at += PROF_PER) {
        NSUInteger cnt = prof_n - at < PROF_PER ? prof_n - at : PROF_PER;
        NSData *d = [prof_sb[at / PROF_PER] resolveCounterRange:NSMakeRange(0, 2 * cnt)];
        const MTLCounterResultTimestamp *ts = d.bytes;
        if (!d || d.length < 2 * cnt * sizeof(MTLCounterResultTimestamp)) continue;
        for (NSUInteger i = 0; i < cnt; i++) {
          uint64_t a = ts[2 * i].timestamp, b = ts[2 * i + 1].timestamp;
          if (a == MTLCounterErrorValue || b == MTLCounterErrorValue || b < a) continue;
          NSNumber *k = @(prof_k[at + i]);
          prof_ticks[k] = @(prof_ticks[k].unsignedLongLongValue + (b - a));
          prof_cnt[k] = @(prof_cnt[k].longLongValue + 1);
        }
      }
      prof_n = 0;
    }
    NSError *e = batch_cb.error;
    for (id<MTLCommandBuffer> c in batch_sent) {
      if (c.error && !e) e = c.error;
    }
    batch_sent = nil;
    batch_enc = nil;
    batch_cb = nil;
    if (e) { fail(e.localizedDescription); return -1; }
    if (batch_bad) return -1;
    mach_timebase_info_data_t tb;
    mach_timebase_info(&tb);
    return (int64_t)((mach_absolute_time() - batch_t0) * tb.numer / tb.denom / 1000);
  }
}

xg_bytes xg_read_at(int64_t buffer, int64_t offset, int64_t n) {
  xg_bytes out = {0, 0};
  id<MTLBuffer> b = get(buffer);
  if (!b || offset < 0 || n < 0 || (NSUInteger)(offset + n) > b.length) { fail(@"read outside a buffer"); return out; }
  out.p = (const char *)b.contents + offset;
  out.n = n;
  return out;
}

void xg_write_at(int64_t buffer, int64_t offset, const unsigned char *data, int64_t n) {
  id<MTLBuffer> b = get(buffer);
  if (!b || offset < 0 || n <= 0 || (NSUInteger)(offset + n) > b.length) return;
  memcpy((char *)b.contents + offset, data, (size_t)n);
}

// File ranges read straight into a buffer's memory, several at once
// (qwen.xo's pool of experts: a mapped file's pages read through a
// buffer made over them come by page faults, 0.7 GB a second, and stay
// wired; these are ordinary reads into memory that is the process's
// own). xg_fread_add queues a read, xg_fread_run makes the queued ones
// on the system's threads: 0, or -1 when a read or a queued range failed.
typedef struct { void *dst; int fd; off_t off; size_t n; } fread_job;
static fread_job *fr_jobs;
static size_t fr_n, fr_cap;
static int fr_bad;
// (not 0: the reads go through the OS file cache, xg_fread_cached)
static int fr_cached;
static NSMutableDictionary *fr_fds;
// A line on standard error (a server's progress where the caller has no
// stream to write to).
void xg_note(const char *text) { if (text) fprintf(stderr, "%s\n", text); }
int64_t xg_max_buffer(void) { if (!ready()) return 0; return (int64_t)dev.maxBufferLength; }
// One range read whole, past the file cache. F_NOCACHE keeps a read out of the cache only when the file offset,
// the length and the memory are all page aligned; an unaligned read (every expert's: its tensor starts where the
// file's header ends) left about 40% of its bytes in the cache, measured, and a run's reads filled the free
// memory until the GPU's weights were no longer kept resident (knowledgebase/gotchas/gpu-weights-not-resident.md).
// So an unaligned range is read as the page aligned span around it into an aligned buffer, 8 MB at a time, and
// copied; an aligned one goes straight to its place.
static _Atomic int64_t fr_unaligned;
int64_t xg_fread_unaligned(void) { return fr_unaligned; }
void xg_fread_cached(int64_t on) {
  fr_cached = on != 0;
  for (NSString *k in fr_fds) fcntl(((NSNumber *)fr_fds[k]).intValue, F_NOCACHE, fr_cached ? 0 : 1);
}
struct xg_win xg_contents(int64_t buffer) {
  struct xg_win w = {0, 0};
  id<MTLBuffer> b = get(buffer);
  if (b) { w.p = b.contents; w.n = (int64_t)b.length; }
  return w;
}
int64_t xg_now_us(void) {
  mach_timebase_info_data_t tb;
  mach_timebase_info(&tb);
  return (int64_t)(mach_absolute_time() * tb.numer / tb.denom / 1000);
}
static inline void fr_note(const void *mem, size_t len, off_t off) {
  if (((uintptr_t)mem % 16384) != 0 || (len % 16384) != 0 || ((size_t)off % 16384) != 0) fr_unaligned++;
}
static int fr_read(int fd, char *dst, size_t n, off_t off) {
  const size_t PG = 16384, CH = (size_t)8 << 20;
  size_t done = 0;
  if (fr_cached) {
    // (through the file cache: the range as it is, a copy from the cache where it is held)
    while (done < n) {
      ssize_t r = pread(fd, dst + done, n - done, off + (off_t)done);
      if (r <= 0) return -1;
      done += (size_t)r;
    }
    return 0;
  }
  if (((uintptr_t)dst % PG) == 0 && ((size_t)off % PG) == 0 && (n % PG) == 0) {
    while (done < n) {
      fr_note(dst + done, n - done, off + (off_t)done);
      ssize_t r = pread(fd, dst + done, n - done, off + (off_t)done);
      if (r <= 0) return -1;
      done += (size_t)r;
    }
    return 0;
  }
  size_t cap = ((n + 2 * PG - 1) / PG) * PG;
  if (cap > CH) cap = CH;
  void *mem = NULL;
  if (posix_memalign(&mem, PG, cap) != 0) return -1;
  char *buf = (char *)mem;
  int ok = 1;
  while (done < n) {
    off_t at = off + (off_t)done;
    off_t a = at - (off_t)((size_t)at % PG);
    size_t skip = (size_t)(at - a);
    size_t want = n - done + skip;
    if (want > cap) want = cap;
    size_t span = ((want + PG - 1) / PG) * PG;
    fr_note(buf, span, a);
    ssize_t r = pread(fd, buf, span, a);
    if (r <= (ssize_t)skip) { ok = 0; break; }
    size_t got = (size_t)r - skip;
    if (got > n - done) got = n - done;
    memcpy(dst + done, buf + skip, got);
    done += got;
  }
  free(mem);
  return ok ? 0 : -1;
}
void xg_fread_add(int64_t buffer, int64_t at, const char *path, int64_t file_off, int64_t n) {
  id<MTLBuffer> b = get(buffer);
  if (!b || !path || at < 0 || n <= 0 || (NSUInteger)(at + n) > b.length) { fr_bad = 1; return; }
  NSString *key = [NSString stringWithUTF8String:path];
  if (!fr_fds) fr_fds = [NSMutableDictionary dictionary];
  NSNumber *have = fr_fds[key];
  int fd;
  if (have) {
    fd = have.intValue;
  } else {
    fd = open(path, O_RDONLY);
    if (fd < 0) { fr_bad = 1; return; }
    // (not through the file cache: the pool is the copy kept; fr_read keeps its reads page aligned for it)
    if (!fr_cached) fcntl(fd, F_NOCACHE, 1);
    fr_fds[key] = @(fd);
  }
  if (fr_n == fr_cap) {
    fr_cap = fr_cap ? fr_cap * 2 : 256;
    fr_jobs = realloc(fr_jobs, fr_cap * sizeof(fread_job));
  }
  fr_jobs[fr_n++] = (fread_job){(char *)b.contents + at, fd, (off_t)file_off, (size_t)n};
}
// The microseconds xg_fread_run has taken in all, and the bytes it has read.
static int64_t fr_us, fr_bytes;
int64_t xg_fread_us(void) { return fr_us; }
int64_t xg_fread_bytes(void) { return fr_bytes; }
int64_t xg_fread_run(void) {
  size_t n = fr_n;
  fr_n = 0;
  uint64_t fr_t0 = mach_absolute_time();
  for (size_t i = 0; i < n; i++) fr_bytes += (int64_t)fr_jobs[i].n;
  __block int bad = fr_bad;
  fr_bad = 0;
  if (n == 0) return bad ? -1 : 0;
  fread_job *jobs = fr_jobs;
  dispatch_apply(n, dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^(size_t i) {
    if (fr_read(jobs[i].fd, (char *)jobs[i].dst, jobs[i].n, jobs[i].off) != 0) bad = 1;
  });
  {
    mach_timebase_info_data_t tb1;
    mach_timebase_info(&tb1);
    fr_us += (int64_t)((mach_absolute_time() - fr_t0) * tb1.numer / tb1.denom / 1000);
  }
  return bad ? -1 : 0;
}
// xg_fread_run's reads made behind the caller: xg_fread_start takes the
// queued reads and returns at once (-1 when reads it started are still
// going or a queued range was bad), xg_fread_join waits for them (0, or
// -1 when one failed). The caller keeps the GPU off the ranges meanwhile
// (qwen.xo's soft picks: a slot is in no table until its reads are joined).
static dispatch_semaphore_t fr_sem;
static int fr_flying, fr_flew_bad;
// The microseconds xg_fread_join has waited in all.
static int64_t fr_wait_us;
int64_t xg_fread_wait_us(void) { return fr_wait_us; }
int64_t xg_fread_start(void) {
  if (fr_flying) return -1;
  size_t n = fr_n;
  fr_n = 0;
  int bad0 = fr_bad;
  fr_bad = 0;
  if (bad0) return -1;
  if (n == 0) return 0;
  fread_job *jobs = malloc(n * sizeof(fread_job));
  memcpy(jobs, fr_jobs, n * sizeof(fread_job));
  for (size_t i = 0; i < n; i++) fr_bytes += (int64_t)jobs[i].n;
  if (!fr_sem) fr_sem = dispatch_semaphore_create(0);
  fr_flying = 1;
  fr_flew_bad = 0;
  dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
    uint64_t t0 = mach_absolute_time();
    __block int bad = 0;
    dispatch_apply(n, dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^(size_t i) {
      if (fr_read(jobs[i].fd, (char *)jobs[i].dst, jobs[i].n, jobs[i].off) != 0) bad = 1;
    });
    mach_timebase_info_data_t tb1;
    mach_timebase_info(&tb1);
    fr_us += (int64_t)((mach_absolute_time() - t0) * tb1.numer / tb1.denom / 1000);
    fr_flew_bad = bad;
    free(jobs);
    dispatch_semaphore_signal(fr_sem);
  });
  return 0;
}
// 1 when no started reads are still going (they are then joined), 0
// while they are, -1 when one failed.
int64_t xg_fread_poll(void) {
  if (!fr_flying) return 1;
  if (dispatch_semaphore_wait(fr_sem, DISPATCH_TIME_NOW) != 0) return 0;
  fr_flying = 0;
  return fr_flew_bad ? -1 : 1;
}
int64_t xg_fread_join(void) {
  if (!fr_flying) return 0;
  uint64_t t0 = mach_absolute_time();
  dispatch_semaphore_wait(fr_sem, DISPATCH_TIME_FOREVER);
  mach_timebase_info_data_t tb1;
  mach_timebase_info(&tb1);
  fr_wait_us += (int64_t)((mach_absolute_time() - t0) * tb1.numer / tb1.denom / 1000);
  fr_flying = 0;
  return fr_flew_bad ? -1 : 0;
}

// The queued reads made in stages behind the caller, a stage after
// another in order (qwen.xo's experts read in a layer at a time while
// the first prompt already runs): xg_fread_mark ends a stage of the
// reads queued since the last, xg_fread_chain starts them all,
// xg_fread_chain_wait(k) returns when stage k is done (0, or -1 when a
// read in a stage up to it failed).
static size_t *ch_end;
static size_t ch_n, ch_cap;
static fread_job *ch_jobs;
static pthread_mutex_t ch_mu = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t ch_cv = PTHREAD_COND_INITIALIZER;
static int64_t ch_done;
static int ch_bad;
int64_t xg_fread_mark(void) {
  if (ch_n == ch_cap) {
    ch_cap = ch_cap ? ch_cap * 2 : 128;
    ch_end = realloc(ch_end, ch_cap * sizeof(size_t));
  }
  ch_end[ch_n++] = fr_n;
  return (int64_t)ch_n - 1;
}
int64_t xg_fread_chain(void) {
  size_t n = fr_n, stages = ch_n;
  if (fr_bad) { fr_bad = 0; fr_n = 0; ch_n = 0; return -1; }
  ch_jobs = malloc((n ? n : 1) * sizeof(fread_job));
  memcpy(ch_jobs, fr_jobs, n * sizeof(fread_job));
  for (size_t i = 0; i < n; i++) fr_bytes += (int64_t)ch_jobs[i].n;
  fr_n = 0;
  size_t *ends = malloc((stages ? stages : 1) * sizeof(size_t));
  memcpy(ends, ch_end, stages * sizeof(size_t));
  ch_n = 0;
  ch_done = 0;
  ch_bad = 0;
  fread_job *jobs = ch_jobs;
  dispatch_async(dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
    size_t from = 0;
    for (size_t st = 0; st < stages; st++) {
      size_t to = ends[st];
      __block int bad = 0;
      if (to > from) {
        dispatch_apply(to - from, dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^(size_t i) {
          fread_job j = jobs[from + i];
          if (fr_read(j.fd, (char *)j.dst, j.n, j.off) != 0) bad = 1;
        });
      }
      from = to;
      pthread_mutex_lock(&ch_mu);
      if (bad) ch_bad = 1;
      ch_done = (int64_t)st + 1;
      pthread_cond_broadcast(&ch_cv);
      pthread_mutex_unlock(&ch_mu);
    }
    free(ends);
  });
  return 0;
}
int64_t xg_fread_chain_wait(int64_t stage) {
  pthread_mutex_lock(&ch_mu);
  while (ch_done <= stage) pthread_cond_wait(&ch_cv, &ch_mu);
  int bad = ch_bad;
  pthread_mutex_unlock(&ch_mu);
  return bad ? -1 : 0;
}

xg_bytes xg_read(int64_t buffer) {
  xg_bytes out = {0, 0};
  id<MTLBuffer> b = get(buffer);
  if (!b) { fail(@"no such buffer"); return out; }
  out.p = b.contents;
  out.n = (int64_t)b.length;
  return out;
}

int64_t xg_last_gpu_us(void) { return last_gpu_us; }
int64_t xg_last_encode_us(void) { return last_encode_us; }

void xg_group_rows(int64_t rows) { group_rows = rows < 1 ? 1 : rows; }

int64_t xg_alias(void) {
  if (!ready()) return 0;
  [lock lock];
  int64_t h = next_id++;
  aliases[@(h)] = @0;
  [lock unlock];
  return h;
}

void xg_point_at(int64_t alias, int64_t buffer, int64_t offset) {
  [lock lock];
  if (aliases[@(alias)]) {
    aliases[@(alias)] = @(buffer);
    alias_at[@(alias)] = @(offset);
    rc_drop(alias);
  }
  [lock unlock];
}

void xg_point(int64_t alias, int64_t buffer) { xg_point_at(alias, buffer, 0); }

int64_t xg_target(int64_t handle) {
  [lock lock];
  int64_t t = target(handle);
  [lock unlock];
  return t;
}

void xg_copy_at(int64_t dst, int64_t doff, int64_t src, int64_t soff, int64_t n) {
  id<MTLBuffer> d = get(dst), s = get(src);
  if (!d || !s || n <= 0 || doff < 0 || soff < 0 || (NSUInteger)(doff + n) > d.length || (NSUInteger)(soff + n) > s.length) return;
  memmove((char *)d.contents + doff, (char *)s.contents + soff, (size_t)n);
}

int64_t xg_len(int64_t buffer) {
  id<MTLBuffer> b = get(buffer);
  return b ? (int64_t)b.length : 0;
}

void xg_copy(int64_t dst, int64_t src, int64_t n) {
  id<MTLBuffer> d = get(dst), s = get(src);
  if (!d || !s || n <= 0 || (NSUInteger)n > d.length || (NSUInteger)n > s.length) return;
  memcpy(d.contents, s.contents, (size_t)n);
}

void xg_zero(int64_t buffer) {
  id<MTLBuffer> b = get(buffer);
  if (b) memset(b.contents, 0, b.length);
}

void xg_free(int64_t handle) {
  [lock lock];
  id gone = objs[@(handle)];
  if (gone && inplace) [inplace removeObject:gone];
  [objs removeObjectForKey:@(handle)];
  [offs removeObjectForKey:@(handle)];
  [aliases removeObjectForKey:@(handle)];
  [alias_at removeObjectForKey:@(handle)];
  rc_clear();
  [lock unlock];
}

int64_t xg_peak_footprint(void) {
  struct rusage_info_v4 ri;
  if (proc_pid_rusage(getpid(), RUSAGE_INFO_V4, (rusage_info_t *)&ri) != 0) return 0;
  return (int64_t)ri.ri_lifetime_max_phys_footprint;
}
int64_t xg_live(void) {
  if (!ready()) return 0;
  [lock lock];
  int64_t n = (int64_t)objs.count;
  [lock unlock];
  return n;
}

// Profiling on (1, the sums cleared) or off (0). -1 when the device
// does not sample counters at a pass's boundaries.
int64_t xg_prof(int64_t on) {
  @autoreleasepool {
    if (!ready()) return -1;
    prof_on = 0;
    prof_n = 0;
    prof_ticks = [NSMutableDictionary new];
    prof_cnt = [NSMutableDictionary new];
    if (!on) return 0;
    if (!prof_set) {
      if (![dev supportsCounterSampling:MTLCounterSamplingPointAtStageBoundary]) { fail(@"no counter sampling at pass boundaries"); return -1; }
      for (id<MTLCounterSet> c in dev.counterSets) {
        if ([c.name isEqualToString:MTLCommonCounterSetTimestamp]) prof_set = c;
      }
      if (!prof_set) { fail(@"no timestamp counter set"); return -1; }
    }
    if (!prof_buf(0)) return -1;
    prof_on = 1;
    return 0;
  }
}

// The sums since xg_prof(1), a kernel a line, the largest first:
// "name runs microseconds". The GPU's stamps are taken as nanoseconds.
const char *xg_prof_report(void) {
  @autoreleasepool {
    prof_text[0] = 0;
    if (!prof_ticks) return prof_text;
    NSArray<NSNumber *> *ks = [prof_ticks keysSortedByValueUsingComparator:^NSComparisonResult(NSNumber *x, NSNumber *y) { return [y compare:x]; }];
    size_t at = 0;
    unsigned long long all = 0;
    for (NSNumber *k in ks) all += prof_ticks[k].unsignedLongLongValue;
    at += (size_t)snprintf(prof_text + at, sizeof prof_text - at, "all %llu us\n", all / 1000);
    for (NSNumber *k in ks) {
      if (at + 128 > sizeof prof_text) break;
      at += (size_t)snprintf(prof_text + at, sizeof prof_text - at, "%s %lld %llu\n", (knames[k] ?: @"?").UTF8String, prof_cnt[k].longLongValue, prof_ticks[k].unsignedLongLongValue / 1000);
    }
    return prof_text;
  }
}
