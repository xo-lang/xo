#include "cw.h"
#include <stdlib.h>

static void *bufs[2];

struct cw_win cw_buf(int64_t which, int64_t n) {
  struct cw_win w = {0, 0};
  if (which < 0 || which > 1) return w;
  if (!bufs[which] && posix_memalign(&bufs[which], 16384, (size_t)n) != 0) return w;
  w.p = bufs[which];
  w.n = n;
  return w;
}
