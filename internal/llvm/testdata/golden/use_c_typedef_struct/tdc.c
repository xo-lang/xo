#include "tdc.h"

static unsigned char store[8] = {1, 2, 3, 4, 5, 6, 7, 8};

td_win tdc_win(void) { td_win w = {store, 8}; return w; }
td_buf tdc_buf(void) { td_buf b = {store + 2, 3}; return b; }
td_pt tdc_pt(int x, int y) { td_pt p = {x, y}; return p; }
int tdc_dot(td_pt a, td_pt b) { return a.x * b.x + a.y * b.y; }
td_sz tdc_sz(int w, int h) { td_sz s = {w, h}; return s; }
