#include <stdint.h>

// A window over one of two page aligned C buffers of n bytes each.
struct cw_win {
  void *p;
  int64_t n;
};

struct cw_win cw_buf(int64_t which, int64_t n);

// The calling thread's processor time in microseconds
// (CLOCK_THREAD_CPUTIME_ID): the work it did itself, whatever else the
// host runs.
int64_t cw_thread_cpu_us(void);
