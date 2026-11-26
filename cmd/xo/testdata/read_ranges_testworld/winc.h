#include <stdint.h>

// Windows over two C buffers, and what C sees in them afterwards.
struct winc_win {
  void *p;
  int64_t n;
};

struct winc_win winc_buf(int64_t which);
int64_t winc_sum(int64_t which, int64_t at, int64_t n);
int64_t winc_byte(int64_t which, int64_t at);
