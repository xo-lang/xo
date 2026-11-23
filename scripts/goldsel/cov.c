// scripts/goldsel/cov.c (decision 0737 step 3, task #678): function entry hits of an instrumented xo (clang
// -fsanitize-coverage=func,trace-pc-guard,pc-table). XO_COV_OUT=FILE: a byte
// per function in a MAP_SHARED file (so a process ending with _exit, or
// several processes, still record); XO_COV_NAMES=FILE writes guard index ->
// PC offset once. Unset: hits go to a private buffer.
// glibc declares Dl_info and dladdr only under _GNU_SOURCE (darwin always):
// without it the linux/arm64 trace failed to compile (host 2, 2026-11-23)
#define _GNU_SOURCE
#include <stdint.h>
#include <stdlib.h>
#include <stdio.h>
#include <fcntl.h>
#include <unistd.h>
#include <dlfcn.h>
#include <sys/mman.h>
#define MAXF (1 << 22)
static uint8_t priv[MAXF];
static uint8_t *hits = priv;
static uint32_t nguards;
static int mapped;
static void map_out(void) {
  if (mapped) return;
  mapped = 1;
  const char *p = getenv("XO_COV_OUT");
  if (!p) return;
  int fd = open(p, O_RDWR | O_CREAT, 0600);
  if (fd < 0) return;
  if (ftruncate(fd, MAXF) != 0) { close(fd); return; }
  void *m = mmap(0, MAXF, PROT_READ | PROT_WRITE, MAP_SHARED, fd, 0);
  close(fd);
  if (m != MAP_FAILED) hits = m;
}
void __sanitizer_cov_trace_pc_guard_init(uint32_t *start, uint32_t *stop) {
  map_out();
  if (start == stop || *start) return;
  for (uint32_t *x = start; x < stop; x++) *x = ++nguards;
}
void __sanitizer_cov_trace_pc_guard(uint32_t *g) {
  uint32_t i = *g;
  if (!i) return;
  if (i < MAXF) hits[i] = 1;
  *g = 0;
}
static uint32_t pcbase;
void __sanitizer_cov_pcs_init(const uintptr_t *beg, const uintptr_t *end) {
  // called once per module after its guards' init, in the same order;
  // XO_COV_NAMES gets each guard's PC as an offset in its image, which
  // trace.sh names with nm (dladdr names only exported symbols on Linux)
  const char *p = getenv("XO_COV_NAMES");
  uint32_t n = (uint32_t)((end - beg) / 2);
  if (p) {
    FILE *f = fopen(p, "a");
    Dl_info di;
    uintptr_t base = 0;
    if (n && dladdr((void *)beg[0], &di)) base = (uintptr_t)di.dli_fbase;
    if (f) {
      for (uint32_t k = 0; k < n; k++)
        fprintf(f, "%u\t%lx\n", pcbase + k + 1, (unsigned long)(beg[2 * k] - base));
      fclose(f);
    }
  }
  pcbase += n;
}
