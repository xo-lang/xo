#include "winc.h"

// 0: 64 bytes; 1: 4 MiB (more than one read piece)
static unsigned char small[64];
// (page aligned, for the reads of a file opened by open_direct; a COFF
// object aligns to 8192 bytes at most, and 4096 is a Windows page and
// more than an unbuffered read's sector, task #1135)
#ifdef _WIN32
static _Alignas(4096) unsigned char big[4 << 20];
#else
static _Alignas(16384) unsigned char big[4 << 20];
#endif

struct winc_win winc_buf(int64_t which) {
  struct winc_win w = {small, sizeof small};
  if (which == 1) {
    w.p = big;
    w.n = sizeof big;
  }
  return w;
}

int64_t winc_sum(int64_t which, int64_t at, int64_t n) {
  const unsigned char *b = which == 1 ? big : small;
  int64_t s = 0;
  for (int64_t i = 0; i < n; i++) s += b[at + i];
  return s;
}

int64_t winc_byte(int64_t which, int64_t at) {
  return which == 1 ? big[at] : small[at];
}
