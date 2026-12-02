#include <stdint.h>

/* -1 and errno ENOENT for "missing", else a descriptor of 3 */
int fails_open(const char *path);

/* a status: 0 for success, the error number otherwise */
int fails_status(int code);

/* 0xFFFFFFFF and errno EACCES when ok is 0, else 7 */
unsigned int fails_flags(int ok);

/* -1 and errno EINVAL when b is 0, else 0 with *q = a / b */
int fails_div(int a, int b, int *q);

struct fails_cell;

/* NULL and errno EINVAL below 0, else a cell */
struct fails_cell *fails_alloc(int64_t n);

/* a double result, not named by fails */
double fails_ratio(int a);
