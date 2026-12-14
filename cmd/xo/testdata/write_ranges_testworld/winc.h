#include <stdint.h>

// Windows over two C buffers that C fills, for write_ranges.
struct winc_win {
  void *p;
  int64_t n;
};

struct winc_win winc_buf(int64_t which);
void winc_fill(int64_t which, int64_t at, int64_t n, int64_t seed);
int64_t winc_sum(int64_t which, int64_t at, int64_t n);
