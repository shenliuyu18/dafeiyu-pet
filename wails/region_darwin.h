#ifndef DAFEIYU_DARWIN_H
#define DAFEIYU_DARWIN_H

// macOS 窗口适配：Wails 的 WindowIsTranslucent 在 macOS 上只是加一层
// NSVisualEffectView（毛玻璃，不是透明），且没有逐像素点击穿透。
// 这里直接拿 NSWindow 做透明化与命中区域（ignoresMouseEvents）控制。

int dafeiyu_darwin_make_transparent(void);
int dafeiyu_darwin_set_ignore_mouse(int ignore);
int dafeiyu_darwin_mouse_in_window(double *x, double *y);
int dafeiyu_darwin_window_info(char *out, int cap);

#endif
