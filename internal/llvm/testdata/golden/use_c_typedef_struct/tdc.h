#include <stdint.h>

// structs with no tag, named only by their typedef: a window over C
// memory (MutBytes), a buffer (Bytes, copied) and a flat struct
typedef struct { void *p; int64_t n; } td_win;
typedef struct { const void *p; int64_t n; } td_buf;
typedef struct { int x; int y; } td_pt;
// a tagged struct through a typedef, as before
typedef struct td_sz { int w; int h; } td_sz;

td_win tdc_win(void);
td_buf tdc_buf(void);
td_pt tdc_pt(int x, int y);
int tdc_dot(td_pt a, td_pt b);
td_sz tdc_sz(int w, int h);
