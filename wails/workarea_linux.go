//go:build linux && !windows

package main

// 读取 EWMH 面板 struts：_NET_CLIENT_LIST 里的窗口若带 _NET_WM_STRUT_PARTIAL，
// 说明它是任务栏 / Dock / 面板。用 Xlib 直接查，避免每 2 秒 spawn 多个 xprop。

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>
#include <X11/Xatom.h>

static int dafeiyu_x11_struts(int *out, int maxPanels, int *screenW, int *screenH) {
    Display *d = XOpenDisplay(NULL);
    if (!d) return 0;
    Window root = DefaultRootWindow(d);
    *screenW = DisplayWidth(d, DefaultScreen(d));
    *screenH = DisplayHeight(d, DefaultScreen(d));
    Atom listAtom = XInternAtom(d, "_NET_CLIENT_LIST", True);
    Atom strutAtom = XInternAtom(d, "_NET_WM_STRUT_PARTIAL", True);
    int n = 0;
    if (listAtom && strutAtom) {
        Atom type;
        int fmt;
        unsigned long cnt = 0, after = 0;
        unsigned char *data = NULL;
        if (XGetWindowProperty(d, root, listAtom, 0, 256, False, AnyPropertyType,
                               &type, &fmt, &cnt, &after, &data) == Success && data) {
            unsigned long *ids = (unsigned long *)data;
            for (unsigned long i = 0; i < cnt && n < maxPanels; i++) {
                Atom st;
                int sf;
                unsigned long scnt = 0, safter = 0;
                unsigned char *sd = NULL;
                if (XGetWindowProperty(d, ids[i], strutAtom, 0, 12, False, AnyPropertyType,
                                       &st, &sf, &scnt, &safter, &sd) == Success && sd) {
                    if (scnt >= 4) {
                        unsigned long *vals = (unsigned long *)sd;
                        for (int k = 0; k < 12; k++) {
                            out[n * 12 + k] = (k < (int)scnt) ? (int)vals[k] : 0;
                        }
                        n++;
                    }
                    XFree(sd);
                }
            }
            XFree(data);
        }
    }
    XCloseDisplay(d);
    return n;
}
*/
import "C"

func x11Struts() ([]strutRect, int, int) {
	var out [32 * 12]C.int
	var sw, sh C.int
	n := int(C.dafeiyu_x11_struts(&out[0], 32, &sw, &sh))
	if n <= 0 {
		return nil, int(sw), int(sh)
	}
	if n > 32 {
		n = 32
	}
	var rects []strutRect
	for i := 0; i < n; i++ {
		var vals [12]int
		for k := 0; k < 12; k++ {
			vals[k] = int(out[i*12+k])
		}
		rects = append(rects, strutRectsFromPartial(vals, int(sw), int(sh))...)
	}
	return rects, int(sw), int(sh)
}
