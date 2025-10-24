#include <time.h>
#include <stdio.h>
#include <errno.h>
#include <string.h>

int set_time(long sec, long nsec) {
    struct timespec ts;
    ts.tv_sec = sec;
    ts.tv_nsec = nsec;

    if (clock_settime(CLOCK_REALTIME, &ts) == -1) {
        return -errno; // Return a negative value to signal an error
    }
    return 0; // Success
}