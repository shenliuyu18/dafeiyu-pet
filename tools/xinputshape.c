/* 查询某个 X 窗口的输入区域（ShapeInput）矩形，用于验证点击穿透是否生效。
 * 用法：xinputshape <window-id>
 */
#include <X11/Xlib.h>
#include <X11/extensions/shape.h>
#include <stdio.h>
#include <stdlib.h>

int main(int argc, char **argv) {
    if (argc < 2) { fprintf(stderr, "usage: %s <window-id>\n", argv[0]); return 2; }
    Display *d = XOpenDisplay(NULL);
    if (!d) { fprintf(stderr, "cannot open display\n"); return 2; }
    Window w = (Window)strtoul(argv[1], NULL, 0);
    int n = 0, ord = 0;
    XRectangle *r = XShapeGetRectangles(d, w, ShapeInput, &n, &ord);
    if (!r) { printf("NO_INPUT_SHAPE\n"); XCloseDisplay(d); return 1; }
    long area = 0;
    printf("RECTS=%d\n", n);
    for (int i = 0; i < n; i++) {
        printf("RECT %d %d %u %u\n", r[i].x, r[i].y, r[i].width, r[i].height);
        area += (long)r[i].width * (long)r[i].height;
    }
    printf("AREA=%ld\n", area);
    XFree(r);
    XCloseDisplay(d);
    return 0;
}
