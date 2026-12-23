//go:build linux && !windows

package main

// Linux（X11）逐像素点击穿透：用 XShape 扩展把窗口的“输入区域(ShapeInput)”
// 设置为前端上报的可见命中盒并集，透明区域不接收鼠标事件，从而点穿到下层窗口。
// 视觉仍由 Wails 的 RGBA 透明窗口负责，这里只改输入区域，不改可见形状。

/*
#cgo pkg-config: x11 xext
#include <X11/Xlib.h>
#include <X11/Xatom.h>
#include <X11/Xutil.h>
#include <X11/extensions/shape.h>
#include <stdlib.h>
#include <string.h>

static int has_name(Display *d, Window w, const char *needle) {
  Atom nameAtom = XInternAtom(d, "_NET_WM_NAME", True);
  char *name = NULL;
  if (nameAtom) {
    Atom type; int fmt; unsigned long n, after; unsigned char *data = NULL;
    if (XGetWindowProperty(d, w, nameAtom, 0, 1024, False, AnyPropertyType,
                           &type, &fmt, &n, &after, &data) == Success && data) {
      name = (char*)data;
    }
  }
  if (!name) {
    if (XFetchName(d, w, &name) == 0 || !name) return 0;
  }
  int ok = (strstr(name, needle) != NULL);
  XFree(name);
  return ok;
}

static int pid_of(Display *d, Window w, unsigned long *out) {
  Atom a = XInternAtom(d, "_NET_WM_PID", True);
  if (!a) return 0;
  Atom type; int fmt; unsigned long n, after; unsigned char *data = NULL;
  if (XGetWindowProperty(d, w, a, 0, 1, False, XA_CARDINAL,
                         &type, &fmt, &n, &after, &data) != Success || !data) return 0;
  *out = *(unsigned long*)data;
  XFree(data);
  return 1;
}

// 是否是真正的客户端窗口（带 WM_STATE，可被 WM 管理）。
static int is_client(Display *d, Window w) {
  Atom a = XInternAtom(d, "WM_STATE", True);
  if (!a) return 0;
  Atom type; int fmt; unsigned long n, after; unsigned char *data = NULL;
  int ok = (XGetWindowProperty(d, w, a, 0, 0, False, AnyPropertyType,
                               &type, &fmt, &n, &after, &data) == Success) && (type != None);
  if (data) XFree(data);
  return ok;
}

// 递归查找：Openbox 会把应用窗口重父化到 frame 下。按「标题匹配 或 (同进程且是客户端窗口)」
// 收集候选，并取面积最大的那个，避免选中进程里的小辅助窗口（输入法/工具窗）。
static Window find_best(Display *d, Window w, unsigned long pid, const char *title,
                        int depth, long *bestArea) {
  if (depth <= 0) return 0;
  Window root, parent, *children = 0;
  unsigned int n = 0;
  if (!XQueryTree(d, w, &root, &parent, &children, &n) || !children) return 0;
  Window best = 0;
  for (unsigned int i = 0; i < n; i++) {
    unsigned long wpid = 0;
    int named = has_name(d, children[i], title);
    int sameproc = pid_of(d, children[i], &wpid) && wpid == pid && is_client(d, children[i]);
    if (named || sameproc) {
      XWindowAttributes at;
      if (XGetWindowAttributes(d, children[i], &at)) {
        long area = (long)at.width * (long)at.height;
        if (area > *bestArea) { *bestArea = area; best = children[i]; }
      }
    }
  }
  for (unsigned int i = 0; i < n; i++) {
    long before = *bestArea;
    Window r = find_best(d, children[i], pid, title, depth - 1, bestArea);
    if (r && *bestArea > before) best = r;
  }
  XFree(children);
  return best;
}

static Window find_target(Display *d, unsigned long pid, const char *title) {
  long area = 0;
  return find_best(d, DefaultRootWindow(d), pid, title, 4, &area);
}

static void apply_input_shape(Display *d, Window w, int nrects, int *coords) {
  if (!d || !w) return;
  if (nrects <= 0) {
    // None = 恢复默认整窗输入区域
    XShapeCombineMask(d, w, ShapeInput, 0, 0, None, ShapeSet);
  } else {
    XRectangle *rects = (XRectangle*)calloc((size_t)nrects, sizeof(XRectangle));
    if (!rects) return;
    for (int i = 0; i < nrects; i++) {
      rects[i].x = (short)coords[i*4+0];
      rects[i].y = (short)coords[i*4+1];
      rects[i].width = (unsigned short)coords[i*4+2];
      rects[i].height = (unsigned short)coords[i*4+3];
    }
    XShapeCombineRectangles(d, w, ShapeInput, 0, 0, rects, nrects, ShapeSet, Unsorted);
    free(rects);
  }
  XFlush(d);
}

// 同时把输入区域应用到窗口的父 frame：Openbox 会重父化，只改 client 时，
// 透明处仍会命中 frame 而无法穿透到下层窗口。
static void apply_input_shape_frame(Display *d, Window w, int nrects, int *coords) {
  Window root, parent, *children = 0;
  unsigned int n = 0;
  if (!XQueryTree(d, w, &root, &parent, &children, &n)) return;
  if (children) XFree(children);
  if (parent && parent != root) apply_input_shape(d, parent, nrects, coords);
}

// 与 Windows 的 WS_EX_NOACTIVATE 对齐：非交互/未开设置时不让 WM 在点击窗口时把键盘焦点给它。
// 设置面板打开（focusable=1）时恢复输入焦点，让输入框可正常打字。
static void apply_input_hint(Display *d, Window w, int focusable) {
  if (!d || !w) return;
  XWMHints *hints = XGetWMHints(d, w);
  if (!hints) hints = XAllocWMHints();
  if (!hints) return;
  hints->flags |= InputHint;
  hints->input = focusable ? True : False;
  XSetWMHints(d, w, hints);
  XFree(hints);
  if (focusable) {
    XEvent e;
    memset(&e, 0, sizeof(e));
    e.xclient.type = ClientMessage;
    e.xclient.window = w;
    e.xclient.message_type = XInternAtom(d, "_NET_ACTIVE_WINDOW", False);
    e.xclient.format = 32;
    e.xclient.data.l[0] = 1;
    e.xclient.data.l[1] = CurrentTime;
    XSendEvent(d, DefaultRootWindow(d), False, SubstructureRedirectMask | SubstructureNotifyMask, &e);
  }
  XFlush(d);
}

// 读窗口当前是否 mapped（IsViewable）：用于自愈巡检发现“应该可见却被 WM 取消映射”。
static int window_is_mapped(Display *d, Window w) {
  XWindowAttributes at;
  if (!XGetWindowAttributes(d, w, &at)) return -1;
  return at.map_state == IsViewable ? 1 : 0;
}

// 通过 EWMH 重新声明 _NET_WM_STATE_ABOVE（在自建 X 连接里发送，避免在非主线程直接调 GTK）。
static void apply_above_hint(Display *d, Window w) {
  XEvent e;
  memset(&e, 0, sizeof(e));
  e.xclient.type = ClientMessage;
  e.xclient.window = w;
  e.xclient.message_type = XInternAtom(d, "_NET_WM_STATE", False);
  e.xclient.format = 32;
  e.xclient.data.l[0] = 1; // _NET_WM_STATE_ADD
  e.xclient.data.l[1] = XInternAtom(d, "_NET_WM_STATE_ABOVE", False);
  e.xclient.data.l[2] = 0;
  e.xclient.data.l[3] = 1;
  XSendEvent(d, DefaultRootWindow(d), False, SubstructureRedirectMask | SubstructureNotifyMask, &e);
  XFlush(d);
}
*/
import "C"

import (
	"os"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const x11RegionMinInterval = 80 * time.Millisecond

var (
	x11Once   sync.Once
	x11SendCh chan []int32 // nil 表示恢复整窗输入
)

func (a *App) updateWindowRegion(force bool) {
	if a.ctx == nil {
		return
	}
	a.regionMu.Lock()
	if force {
		a.regionAt = time.Time{}
	} else if time.Since(a.regionAt) < x11RegionMinInterval {
		if !a.regionPending {
			a.regionPending = true
			time.AfterFunc(x11RegionMinInterval, func() {
				a.regionMu.Lock()
				a.regionPending = false
				a.regionMu.Unlock()
				a.updateWindowRegion(false)
			})
		}
		a.regionMu.Unlock()
		return
	}
	a.mu.Lock()
	hidden, fsHidden, panel, drag := a.hidden, a.fsHidden, a.panelOpen, a.dragging
	init := a.petInit
	px, py, ps := a.petX, a.petY, a.petScale
	wa := a.workArea
	scale := a.dpi
	hold := time.Now().Before(a.panelHold) || time.Now().Before(a.regionHold)
	boxes := append([]RegionBox(nil), a.regionBoxes...)
	a.mu.Unlock()
	a.regionAt = time.Now()
	a.regionMu.Unlock()

	if hidden || fsHidden {
		return
	}
	if scale <= 0 {
		scale = 1
	}
	if ps <= 0 {
		ps = 1
	}
	var rects []int32
	full := panel || drag || hold
	if !full {
		if !init {
			// 前端尚未上报时的兜底：贴近主体可见范围（与 Windows 兜底一致，按位置/缩放换算）
			boxes = []RegionBox{{X: px + 76*ps, Y: py + 132*ps, W: 150 * ps, H: 187 * ps, Hit: true}}
		} else if len(boxes) == 0 {
			boxes = []RegionBox{{X: px + 76*ps, Y: py + 132*ps, W: 150 * ps, H: 187 * ps, Hit: true}}
		}
		// 窗口物理像素尺寸：工作区为 GTK 逻辑坐标，乘以显示缩放得到 X11 物理像素。
		physW := float64(wa.Right-wa.Left) * scale
		physH := float64(wa.Bottom-wa.Top) * scale
		for _, b := range boxes {
			if !(b.W > 0) || !(b.H > 0) {
				continue
			}
			x0 := b.X * scale
			y0 := b.Y * scale
			x1 := (b.X + b.W) * scale
			y1 := (b.Y + b.H) * scale
			if x0 < 0 {
				x0 = 0
			}
			if y0 < 0 {
				y0 = 0
			}
			if physW > 0 && x1 > physW {
				x1 = physW
			}
			if physH > 0 && y1 > physH {
				y1 = physH
			}
			if x1 <= x0 || y1 <= y0 {
				continue
			}
			rects = append(rects, int32(x0), int32(y0), int32(x1-x0), int32(y1-y0))
		}
	}
	x11SubmitShape(rects)
}

// x11SubmitShape 把矩形集交给专用 X11 工作协程；nil/空切片表示整窗可交互。
func x11SubmitShape(rects []int32) {
	x11Once.Do(func() {
		x11SendCh = make(chan []int32, 4)
		go x11ShapeWorker()
	})
	// 非阻塞：积压时丢弃旧的，保证 UI 线程不被 X11 拖住
	for {
		select {
		case x11SendCh <- rects:
			return
		default:
			select {
			case <-x11SendCh:
			default:
			}
		}
	}
}

func x11ShapeWorker() {
	dpy := C.XOpenDisplay(nil)
	if dpy == nil {
		return
	}
	defer C.XCloseDisplay(dpy)
	var win C.Window
	title := C.CString("大肥鱼")
	defer C.free(unsafe.Pointer(title))
	pid := C.ulong(os.Getpid())
	for rects := range x11SendCh {
		if win == 0 {
			win = C.find_target(dpy, pid, title)
		}
		if win == 0 {
			continue
		}
		if len(rects) == 0 {
			C.apply_input_shape(dpy, win, 0, nil)
			C.apply_input_shape_frame(dpy, win, 0, nil)
			continue
		}
		var coords []C.int
		for _, v := range rects {
			coords = append(coords, C.int(v))
		}
		C.apply_input_shape(dpy, win, C.int(len(rects)/4), (*C.int)(unsafe.Pointer(&coords[0])))
		C.apply_input_shape_frame(dpy, win, C.int(len(rects)/4), (*C.int)(unsafe.Pointer(&coords[0])))
	}
}

// platformWindowInfo 在 Linux 上没有对应实现（Windows/macOS 才有原生窗口句柄体系）。
func platformWindowInfo() string { return "" }

// 以下 macOS 原生符号只在 platform_other.go 的 darwin 分支里调用（运行时守卫），
// Linux 构建给出空实现。
func darwinHideWindowNative() bool     { return false }
func darwinShowWindowNoActivate() bool { return false }

// applyInteractive 在 Linux 上没有额外的整窗交互开关（穿透由 ShapeInput 区域控制）。
func (a *App) applyInteractive() {}

// linuxPetWindowMapped 查询宠物 X11 窗口是否存在以及是否 IsViewable。
func linuxPetWindowMapped() (found bool, mapped bool) {
	dpy := C.XOpenDisplay(nil)
	if dpy == nil {
		return false, false
	}
	defer C.XCloseDisplay(dpy)
	title := C.CString("大肥鱼")
	defer C.free(unsafe.Pointer(title))
	win := C.find_target(dpy, C.ulong(os.Getpid()), title)
	if win == 0 {
		return false, false
	}
	return true, C.window_is_mapped(dpy, win) == 1
}

// linuxEnsureAbove 用独立 X 连接发 EWMH _NET_WM_STATE_ABOVE，重新声明置顶（不触碰 GTK 主线程）。
func linuxEnsureAbove() bool {
	dpy := C.XOpenDisplay(nil)
	if dpy == nil {
		return false
	}
	defer C.XCloseDisplay(dpy)
	title := C.CString("大肥鱼")
	defer C.free(unsafe.Pointer(title))
	win := C.find_target(dpy, C.ulong(os.Getpid()), title)
	if win == 0 {
		return false
	}
	C.apply_above_hint(dpy, win)
	return true
}

var lastLinuxTopmost atomic.Int64

// selfHealWindow 周期性兜底：重新声明 keep_above（每 10 秒一次，避免和其它置顶窗口互顶），
// 发现窗口应在显示却未 mapped 时重新 WindowShow。
func (a *App) selfHealWindow() bool {
	a.mu.Lock()
	ok := a.shown && !a.hidden && !a.fsHidden && !a.quitting
	ctx := a.ctx
	a.mu.Unlock()
	if !ok || ctx == nil {
		return false
	}
	fixed := false
	if time.Since(time.Unix(0, lastLinuxTopmost.Load())) > 10*time.Second {
		lastLinuxTopmost.Store(time.Now().UnixNano())
		linuxEnsureAbove()
	}
	if found, mapped := linuxPetWindowMapped(); found && !mapped {
		runtime.WindowShow(ctx)
		crashLog("self-heal", "linux pet window unmapped -> show")
		fixed = true
	}
	return fixed
}

// applyFocusable 通过 WM_HINTS.input 控制点击时是否让窗口管理器把键盘焦点给桌宠，
// 与 Windows 的 WS_EX_NOACTIVATE / 设置面板聚焦语义对齐。
func (a *App) applyFocusable(on bool) {
	f := 0
	if on {
		f = 1
	}
	go func() {
		dpy := C.XOpenDisplay(nil)
		if dpy == nil {
			return
		}
		defer C.XCloseDisplay(dpy)
		title := C.CString("大肥鱼")
		defer C.free(unsafe.Pointer(title))
		win := C.find_target(dpy, C.ulong(os.Getpid()), title)
		if win != 0 {
			C.apply_input_hint(dpy, win, C.int(f))
		}
	}()
}
