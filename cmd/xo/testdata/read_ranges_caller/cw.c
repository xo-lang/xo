#include "cw.h"
#include <stdlib.h>
#include <time.h>

static void *bufs[2];

struct cw_win cw_buf(int64_t which, int64_t n) {
  struct cw_win w = {0, 0};
  if (which < 0 || which > 1) return w;
  if (!bufs[which] && posix_memalign(&bufs[which], 16384, (size_t)n) != 0) return w;
  w.p = bufs[which];
  w.n = n;
  return w;
}

int64_t cw_thread_cpu_us(void) {
  struct timespec ts;
  if (clock_gettime(CLOCK_THREAD_CPUTIME_ID, &ts) != 0) return -1;
  return (int64_t)ts.tv_sec * 1000000 + (int64_t)ts.tv_nsec / 1000;
}
