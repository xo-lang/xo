/* C twin of bench/perf/kernels/main.xo (task #395): the same kernels in
   the same order. Built with -O2 -ffp-contract=off (twin.txt) so no
   multiply and add is fused, as Xo rounds every operation. Ints are
   int64_t; the Map kernel uses an open addressing table of its own. */
#include <inttypes.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef int64_t I;

static I lcg(I x) { return (x * 1103515245 + 12345) & 2147483647; }

static I bits(double f) {
  I b;
  memcpy(&b, &f, sizeof b);
  return b;
}

static I matmul(I reps) {
  I n = 200;
  double *a = calloc(n * n, sizeof *a), *b = calloc(n * n, sizeof *b);
  for (I i = 0; i < n; i++)
    for (I j = 0; j < n; j++) {
      a[i * n + j] = (double)((i * j) % 7) * 0.5 - 1.0;
      b[i * n + j] = (double)((i + 2 * j) % 5) * 0.25 + 0.125;
    }
  double sum = 0.0;
  for (I r = 0; r < reps; r++) {
    a[r % (n * n)] = a[r % (n * n)] + 0.5;
    double *c = calloc(n * n, sizeof *c);
    for (I i = 0; i < n; i++)
      for (I j = 0; j < n; j++) {
        double s = 0.0;
        for (I k = 0; k < n; k++) s += a[i * n + k] * b[k * n + j];
        c[i * n + j] = s;
      }
    for (I i = 0; i < n * n; i++) sum += c[i];
    free(c);
  }
  free(a);
  free(b);
  return bits(sum);
}

static I sieve(I reps) {
  I n = 2000000, total = 0;
  for (I r = 0; r < reps; r++) {
    char *comp = calloc(n, 1);
    I count = 0;
    for (I i = 2; i < n; i++)
      if (!comp[i]) {
        count++;
        for (I j = i * i; j < n; j += i) comp[j] = 1;
      }
    total += count;
    free(comp);
  }
  return total;
}

static void qsortk(I *v, I l, I h) {
  while (l < h) {
    I p = v[l + (h - l) / 2], i = l, j = h;
    while (i <= j) {
      while (v[i] < p) i++;
      while (v[j] > p) j--;
      if (i <= j) {
        I t = v[i];
        v[i] = v[j];
        v[j] = t;
        i++;
        j--;
      }
    }
    if (j - l < h - i) {
      qsortk(v, l, j);
      l = i;
    } else {
      qsortk(v, i, h);
      h = j;
    }
  }
}

static I sortk(I reps) {
  I n = 200000, sum = 0, x = 7;
  for (I r = 0; r < reps; r++) {
    I *xs = malloc(n * sizeof *xs);
    for (I i = 0; i < n; i++) xs[i] = x = lcg(x);
    qsortk(xs, 0, n - 1);
    for (I i = 0; i < n; i++) sum += xs[i] * (i % 7);
    free(xs);
  }
  return sum;
}

static I crc(I reps) {
  I table[256];
  for (I i = 0; i < 256; i++) {
    I c = i;
    for (int k = 0; k < 8; k++) c = (c & 1) ? (0xedb88320 ^ (c >> 1)) : (c >> 1);
    table[i] = c;
  }
  I n = 1 << 20, x = 99;
  unsigned char *data = malloc(n);
  for (I i = 0; i < n; i++) {
    x = lcg(x);
    data[i] = (unsigned char)((x >> 16) & 255);
  }
  I acc = 0;
  for (I r = 0; r < reps; r++) {
    I c = 0xffffffff ^ r;
    for (I i = 0; i < n; i++) c = table[(c ^ data[i]) & 255] ^ (c >> 8);
    acc = acc ^ (c ^ 0xffffffff);
  }
  free(data);
  return acc;
}

static I bodies(I reps) {
  enum { n = 32 };
  double sum = 0.0;
  for (I r = 0; r < reps; r++) {
    double px[n], py[n], vx[n], vy[n], m[n];
    for (I i = 0; i < n; i++) {
      px[i] = (double)((i * 37 + r) % 101) - 50.0;
      py[i] = (double)((i * 59) % 103) - 51.0;
      vx[i] = (double)(i % 5) * 0.01;
      vy[i] = (double)(i % 3) * -0.01;
      m[i] = 1.0 + (double)(i % 4);
    }
    double dt = 0.01;
    for (int s = 0; s < 1000; s++) {
      for (I i = 0; i < n; i++) {
        double ax = 0.0, ay = 0.0;
        for (I j = 0; j < n; j++)
          if (i != j) {
            double dx = px[j] - px[i], dy = py[j] - py[i];
            double d2 = dx * dx + dy * dy + 0.01;
            double inv = m[j] / (d2 * sqrt(d2));
            ax += dx * inv;
            ay += dy * inv;
          }
        vx[i] = vx[i] + ax * dt;
        vy[i] = vy[i] + ay * dt;
      }
      for (I i = 0; i < n; i++) {
        px[i] = px[i] + vx[i] * dt;
        py[i] = py[i] + vy[i] * dt;
      }
    }
    for (I i = 0; i < n; i++) sum += px[i] + py[i];
  }
  return bits(sum);
}

typedef struct tree {
  struct tree *l, *r;
} tree;

static tree *build(I d) {
  tree *t = malloc(sizeof *t);
  if (d == 0) {
    t->l = t->r = NULL;
  } else {
    t->l = build(d - 1);
    t->r = build(d - 1);
  }
  return t;
}

static I count(tree *t) { return t->l ? count(t->l) + count(t->r) + 1 : 1; }

static void drop(tree *t) {
  if (t->l) {
    drop(t->l);
    drop(t->r);
  }
  free(t);
}

static I countdrop(tree *t) {
  I c = count(t);
  drop(t);
  return c;
}

static I trees(I reps) {
  I total = 0;
  for (I r = 0; r < reps; r++) {
    for (I d = 4; d < 17; d++)
      if ((d + r) % 2 == 0) total += countdrop(build(d));
    total += countdrop(build(16));
  }
  return total;
}

/* An open addressing Int to Int table, linear probing, doubling at half
   full; a key is never negative here, so -1 marks an empty slot. */
typedef struct {
  I *keys, *vals, cap, len;
} map;

static void map_init(map *m, I cap) {
  m->cap = cap;
  m->len = 0;
  m->keys = malloc(cap * sizeof(I));
  m->vals = malloc(cap * sizeof(I));
  for (I i = 0; i < cap; i++) m->keys[i] = -1;
}

static I slot(map *m, I k) {
  uint64_t h = (uint64_t)k * 0x9e3779b97f4a7c15ull;
  I i = (I)(h >> 32) & (m->cap - 1);
  while (m->keys[i] != -1 && m->keys[i] != k) i = (i + 1) & (m->cap - 1);
  return i;
}

static void map_put(map *m, I k, I v);

static void grow(map *m) {
  map n;
  map_init(&n, m->cap * 2);
  for (I i = 0; i < m->cap; i++)
    if (m->keys[i] != -1) map_put(&n, m->keys[i], m->vals[i]);
  free(m->keys);
  free(m->vals);
  *m = n;
}

static void map_put(map *m, I k, I v) {
  if (2 * (m->len + 1) > m->cap) grow(m);
  I i = slot(m, k);
  if (m->keys[i] == -1) {
    m->keys[i] = k;
    m->len++;
  }
  m->vals[i] = v;
}

static I hashmap(I reps) {
  I total = 0, x = 3;
  for (I r = 0; r < reps; r++) {
    map m;
    map_init(&m, 8);
    for (I i = 0; i < 200000; i++) {
      x = lcg(x);
      map_put(&m, x % 1000003, i);
    }
    I hits = 0;
    for (I i = 0; i < 200000; i++) {
      x = lcg(x);
      I s = slot(&m, x % 1000003);
      if (m.keys[s] != -1) hits += m.vals[s] & 15;
    }
    total += m.len + hits;
    free(m.keys);
    free(m.vals);
  }
  return total;
}

static I stencil(I reps) {
  I n = 200;
  double sum = 0.0;
  for (I r = 0; r < reps; r++) {
    double *g = calloc(n * n, sizeof *g), *h = malloc(n * n * sizeof *h);
    for (I i = 0; i < n; i++) {
      g[i] = 100.0 + (double)r;
      g[(n - 1) * n + i] = -50.0;
    }
    memcpy(h, g, n * n * sizeof *g);
    for (int s = 0; s < 200; s++) {
      for (I i = 1; i < n - 1; i++)
        for (I j = 1; j < n - 1; j++) {
          I k = i * n + j;
          h[k] = (g[k - 1] + g[k + 1] + g[k - n] + g[k + n]) * 0.25;
        }
      double *t = g;
      g = h;
      h = t;
    }
    for (I i = 0; i < n * n; i++) sum += g[i];
    free(g);
    free(h);
  }
  return bits(sum);
}

static I mandel(I reps) {
  I total = 0;
  for (I r = 0; r < reps; r++) {
    I w = 320, h = 240;
    for (I py = 0; py < h; py++)
      for (I px = 0; px < w; px++) {
        double cx = (double)px * (3.0 / (double)w) - 2.0 + (double)r * 0.001;
        double cy = (double)py * (2.4 / (double)h) - 1.2;
        double zx = 0.0, zy = 0.0;
        I it = 0;
        while (it < 200 && zx * zx + zy * zy <= 4.0) {
          double t = zx * zx - zy * zy + cx;
          zy = 2.0 * zx * zy + cy;
          zx = t;
          it++;
        }
        total += it;
      }
  }
  return total;
}

static I words(I reps) {
  I n = 2 << 20, x = 5;
  unsigned char *text = malloc(n);
  for (I i = 0; i < n; i++) {
    x = lcg(x);
    I v = (x >> 16) % 32;
    text[i] = v < 26 ? (unsigned char)(97 + v) : 32;
  }
  I total = 0;
  for (I r = 0; r < reps; r++) {
    I count = 0, sum = r, h = 0;
    int inword = 0;
    for (I i = 0; i < n; i++) {
      I c = text[i];
      if (c == 32) {
        if (inword) {
          count++;
          sum = (sum + h) & 0xffffffffffff;
          inword = 0;
        }
      } else {
        if (!inword) {
          h = 2166136261;
          inword = 1;
        }
        h = ((h ^ c) * 16777619) & 0xffffffff;
      }
    }
    total += count + sum;
  }
  free(text);
  return total;
}

int main(int argc, char **argv) {
  const char *k = argc > 1 ? argv[1] : "matmul";
  const char *e = getenv("KSCALE");
  I reps = e && *e ? strtoll(e, NULL, 10) : 10;
  I sum = -1;
  if (!strcmp(k, "matmul")) sum = matmul(reps);
  else if (!strcmp(k, "sieve")) sum = sieve(reps);
  else if (!strcmp(k, "sort")) sum = sortk(reps);
  else if (!strcmp(k, "crc")) sum = crc(reps);
  else if (!strcmp(k, "bodies")) sum = bodies(reps);
  else if (!strcmp(k, "trees")) sum = trees(reps);
  else if (!strcmp(k, "map")) sum = hashmap(reps);
  else if (!strcmp(k, "stencil")) sum = stencil(reps);
  else if (!strcmp(k, "mandel")) sum = mandel(reps);
  else if (!strcmp(k, "words")) sum = words(reps);
  printf("%s %" PRId64 "\n", k, sum);
  return 0;
}
