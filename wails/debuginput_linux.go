//go:build linux && !windows

package main

// 调试桥：在 X11 下移动真实光标并模拟点击（优先 XTest，缺失时退回 XSendEvent）。

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

typedef int (*dafeiyu_xtest_fake_button_fn)(Display *, unsigned int, int, unsigned long);

static int dafeiyu_x11_warp(int x, int y) {
    Display *d = XOpenDisplay(NULL);
    if (!d) return -1;
    XWarpPointer(d, None, DefaultRootWindow(d), 0, 0, 0, 0, x, y);
    XFlush(d);
    XCloseDisplay(d);
    return 0;
}

static int dafeiyu_x11_click(const char *button) {
    Display *d = XOpenDisplay(NULL);
    if (!d) return -1;
    unsigned int b = 1;
    if (button && strcmp(button, "right") == 0) b = 3;
    else if (button && strcmp(button, "middle") == 0) b = 2;
    void *h = dlopen("libXtst.so.6", RTLD_LAZY);
    if (h) {
        dafeiyu_xtest_fake_button_fn fn =
            (dafeiyu_xtest_fake_button_fn)dlsym(h, "XTestFakeButtonEvent");
        if (fn) {
            fn(d, b, 1, CurrentTime);
            XFlush(d);
            usleep(30000);
            fn(d, b, 0, CurrentTime);
            XFlush(d);
            dlclose(h);
            XCloseDisplay(d);
            return 0;
        }
        dlclose(h);
    }
    Window root = DefaultRootWindow(d);
    Window rr, cr;
    int rx = 0, ry = 0, wx = 0, wy = 0;
    unsigned int mask = 0;
    XQueryPointer(d, root, &rr, &cr, &rx, &ry, &wx, &wy, &mask);
    Window target = cr ? cr : root;
    XButtonEvent ev;
    memset(&ev, 0, sizeof(ev));
    ev.type = ButtonPress;
    ev.display = d;
    ev.window = target;
    ev.root = root;
    ev.subwindow = None;
    ev.time = CurrentTime;
    ev.x = wx;
    ev.y = wy;
    ev.x_root = rx;
    ev.y_root = ry;
    ev.same_screen = True;
    ev.button = b;
    ev.state = mask;
    XSendEvent(d, target, True, ButtonPressMask, (XEvent *)&ev);
    ev.type = ButtonRelease;
    XSendEvent(d, target, True, ButtonReleaseMask, (XEvent *)&ev);
    XFlush(d);
    XCloseDisplay(d);
    return 0;
}
*/
import "C"

import "unsafe"

func setCursorPhysical(x, y int) {
	C.dafeiyu_x11_warp(C.int(x), C.int(y))
}

func mouseClick(button string) {
	cs := C.CString(button)
	defer C.free(unsafe.Pointer(cs))
	C.dafeiyu_x11_click(cs)
}
