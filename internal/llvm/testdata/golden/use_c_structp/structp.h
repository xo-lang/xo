#ifndef STRUCTP_H
#define STRUCTP_H
#include <stdint.h>
#include <stdbool.h>
/* pointers to defined structs, copied in and out (decision 0748 part 3) */
struct structp_rect {
	int32_t x;
	int32_t y;
	uint32_t w;
	uint32_t h;
};
typedef struct structp_info {
	uint32_t cb;
	int64_t pid;
	double load;
	bool alive;
} STRUCTP_INFO;
/* const pointer: copied in */
int64_t structp_area(const struct structp_rect *r);
/* in-out pointer beside a result */
int structp_grow(struct structp_rect *r, int by);
/* in-out pointer, no result: the struct is the result */
void structp_fill(STRUCTP_INFO *info, int64_t pid);
/* two out values: a struct and a number */
bool structp_query(int64_t pid, STRUCTP_INFO *info, uint32_t *flags);
#endif
