#import <Cocoa/Cocoa.h>
#import <math.h>
#include "monitor_darwin.h"

int dafeiyu_darwin_screen_geoms(dafeiyu_screen_geom *out, int max) {
    NSArray<NSScreen *> *screens = [NSScreen screens];
    if (screens.count == 0 || max <= 0) {
        return 0;
    }
    NSScreen *mainScreen = screens[0];
    CGFloat mainTop = mainScreen.frame.origin.y + mainScreen.frame.size.height;
    int n = 0;
    for (NSScreen *s in screens) {
        if (n >= max) {
            break;
        }
        NSRect f = s.frame;
        int x = (int)llround(f.origin.x);
        int y = (int)llround(mainTop - (f.origin.y + f.size.height));
        int w = (int)llround(f.size.width);
        int h = (int)llround(f.size.height);
        out[n].x = x;
        out[n].y = y;
        out[n].w = w;
        out[n].h = h;
        out[n].main = (s == mainScreen) ? 1 : 0;
        n++;
    }
    return n;
}