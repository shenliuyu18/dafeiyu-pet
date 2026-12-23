#ifndef DAFEIYU_DARWIN_H
#define DAFEIYU_DARWIN_H

// macOS 窗口适配：Wails 的 WindowIsTranslucent 在 macOS 上只是加一层
// NSVisualEffectView（毛玻璃，不是透明），且没有逐像素点击穿透。
// 这里直接拿 NSWindow 做透明化与命中区域（ignoresMouseEvents）控制。

int dafeiyu_darwin_make_transparent(void);
int dafeiyu_darwin_set_ignore_mouse(int ignore);
int dafeiyu_darwin_mouse_in_window(double *x, double *y);
int dafeiyu_darwin_cursor_pos(double *x, double *y);
int dafeiyu_darwin_set_focusable(int on);
int dafeiyu_darwin_heal_window(int expectVisible);
int dafeiyu_darwin_warp_cursor(double x, double y);
int dafeiyu_darwin_mouse_click(const char *button);
int dafeiyu_darwin_window_info(char *out, int cap);
// 全屏避让：前台应用是否有窗口铺满整块显示器。只读 bounds / layer / PID，不读窗口标题。
// 返回写入 out 的 JSON 字节数（0 表示失败）；JSON: {"active":0|1,"signal":"...","class":"...","rect":"x,y,w,h"}
int dafeiyu_darwin_fullscreen_probe(char *out, int cap);
// 不激活应用地显示/隐藏宠物窗口（恢复时不抢前台应用焦点）。
int dafeiyu_darwin_window_set_visible(int visible);

#endif
