/* twincheck (task #1180): the Game's binarytrees.gcc includes <malloc.h>,
 * which macOS does not have; it uses only malloc and free, so this stands
 * in for it on every host (cflags -I.). */
#include <stdlib.h>
