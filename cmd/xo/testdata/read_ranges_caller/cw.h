#include <stdint.h>

// A window over one of two page aligned C buffers of n bytes each.
struct cw_win {
  void *p;
  int64_t n;
};

struct cw_win cw_buf(int64_t which, int64_t n);
