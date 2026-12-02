#include "structp.h"

int64_t structp_area(const struct structp_rect *r) {
	return (int64_t)r->w * (int64_t)r->h;
}

int structp_grow(struct structp_rect *r, int by) {
	if (by < 0) {
		return -1;
	}
	r->x -= by;
	r->y -= by;
	r->w += 2 * (uint32_t)by;
	r->h += 2 * (uint32_t)by;
	return 0;
}

void structp_fill(STRUCTP_INFO *info, int64_t pid) {
	/* the caller sets cb, as Win32 asks (cbSize) */
	if (info->cb != sizeof *info) {
		info->alive = false;
		return;
	}
	info->pid = pid;
	info->load = 0.5;
	info->alive = true;
}

bool structp_query(int64_t pid, STRUCTP_INFO *info, uint32_t *flags) {
	info->pid = pid * 2;
	info->load = 1.25;
	info->alive = pid > 0;
	*flags = 0x2000u | (uint32_t)info->cb;
	return pid > 0;
}
