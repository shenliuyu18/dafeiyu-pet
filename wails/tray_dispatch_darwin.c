#include <dispatch/dispatch.h>

extern void trayMainStart(void);

void dispatch_tray_start(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        trayMainStart();
    });
}
