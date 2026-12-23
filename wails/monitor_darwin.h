#ifndef DAFEIYU_MONITOR_DARWIN_H
#define DAFEIYU_MONITOR_DARWIN_H

typedef struct {
    int x;
    int y;
    int w;
    int h;
    int main;
} dafeiyu_screen_geom;

// 枚举 NSScreen，返回逻辑坐标下的屏幕几何（左上角为原点，相对主屏）。
int dafeiyu_darwin_screen_geoms(dafeiyu_screen_geom *out, int max);

#endif