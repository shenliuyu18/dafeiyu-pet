// macOS 窗口适配（Objective-C）：
// 1. 把 Wails 建出来的 NSWindow 变成真正透明的无边框置顶窗口
//    （Wails 的 WindowIsTranslucent 在 macOS 上只是叠一层 NSVisualEffectView 毛玻璃，
//    不是透明窗口；这里直接改 NSWindow 的 opaque / backgroundColor / shadow / level）。
// 2. 逐像素点击穿透：按前端上报的命中矩形，在鼠标落在透明区域时开关窗口的
//    ignoresMouseEvents（WKWebView 没有 X11 ShapeInput 那种输入区域）。
//
// 所有 UI 操作都要在主线程执行（AppKit 只在主线程安全）；Go 轮询协程需要同步拿到
// 鼠标位置与设置结果，因此用「主线程直接调用 / 其他线程 dispatch_sync」的同步包装。

#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include <dispatch/dispatch.h>
#include <stdio.h>
#include <string.h>
#include "region_darwin.h"

static void dafeiyu_run_on_main(void (^blk)(void)) {
    if ([NSThread isMainThread]) {
        blk();
    } else {
        dispatch_sync(dispatch_get_main_queue(), blk);
    }
}

// 状态栏项（NSStatusItem）的窗口也是 NSApp 里的一个窗口。启动早期宠物窗口还未显示时，
// 它可能是唯一可见的窗口；一旦被当成主窗口去改 opaque/level/collectionBehavior，
// 状态栏图标就会从菜单栏消失。所有选择逻辑都必须把它排除。
// 另外要求最小 200×200：状态项 32×24、菜单弹窗都很小，宠物窗口至少 800×600。
static BOOL dafeiyu_is_status_bar_window(NSWindow *w) {
    if (!w) return NO;
    Class cls = NSClassFromString(@"NSStatusBarWindow");
    if (cls != nil && [w isKindOfClass:cls]) return YES;
    // 状态栏窗口位于 NSStatusWindowLevel（25）；宠物窗口只用到 floating(3) 及以下。
    return [w level] >= NSStatusWindowLevel;
}

static BOOL dafeiyu_is_pet_candidate(NSWindow *w) {
    if (!w || dafeiyu_is_status_bar_window(w)) return NO;
    NSRect f = [w frame];
    return f.size.width >= 200 && f.size.height >= 200;
}

static NSWindow *dafeiyu_main_window(void) {
    NSWindow *w = [NSApp mainWindow];
    if (dafeiyu_is_pet_candidate(w)) return w;
    w = [NSApp keyWindow];
    if (dafeiyu_is_pet_candidate(w)) return w;
    // Wails 的窗口不一定成为 main/key（置顶无焦点窗口常见），遍历所有窗口，
    // 取可见的、尺寸最大的候选（主窗口 800×600 或铺满屏幕）。
    NSWindow *best = nil;
    CGFloat bestArea = 0;
    for (NSWindow *cand in [NSApp windows]) {
        if (![cand isVisible] || !dafeiyu_is_pet_candidate(cand)) continue;
        NSRect f = [cand frame];
        CGFloat area = f.size.width * f.size.height;
        if (area > bestArea) {
            bestArea = area;
            best = cand;
        }
    }
    return best;
}

// 把主窗口改成真正透明，并去掉 Wails 加上的毛玻璃层（NSVisualEffectView）。
int dafeiyu_darwin_make_transparent(void) {
    __block int ok = 0;
    dafeiyu_run_on_main(^{
        NSWindow *win = dafeiyu_main_window();
        if (!win) return;
        ok = 1;
        [win setOpaque:NO];
        [win setBackgroundColor:[NSColor clearColor]];
        [win setHasShadow:NO];
        [win setLevel:NSFloatingWindowLevel];
        [win setCollectionBehavior:(NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorStationary | NSWindowCollectionBehaviorIgnoresCycle)];
        // 去掉 Wails 因 WindowIsTranslucent 添加的毛玻璃；否则白底仍会盖住透明窗口。
        NSView *content = [win contentView];
        for (NSView *sub in [[content subviews] copy]) {
            if ([sub isKindOfClass:[NSVisualEffectView class]]) {
                [sub removeFromSuperview];
            }
        }
        // 再兜底一次 WKWebView 的 drawsBackground=NO（Wails 的 WebviewIsTransparent 已设，
        // 防止某些路径下被重置回不透明背景）。
        for (NSView *sub in [content subviews]) {
            @try {
                [sub setValue:@NO forKey:@"drawsBackground"];
            } @catch (NSException *e) { /* 非 WKWebView 视图没有这个 KVC 键 */ }
        }
        [win display];
    });
    return ok;
}

int dafeiyu_darwin_set_ignore_mouse(int ignore) {
    dafeiyu_run_on_main(^{
        NSWindow *win = dafeiyu_main_window();
        if (!win) return;
        BOOL want = ignore ? YES : NO;
        if ([win ignoresMouseEvents] != want) {
            [win setIgnoresMouseEvents:want];
        }
    });
    return 0;
}

// 读鼠标在窗口坐标系里的位置（点，origin 在左下角，与 CSS 的左上角不同）。
// 返回 1 表示鼠标在窗口内；x/y 输出 CSS 坐标（左上角原点，单位=点）。
int dafeiyu_darwin_mouse_in_window(double *x, double *y) {
    __block int inside = 0;
    __block double cx = 0, cy = 0;
    dafeiyu_run_on_main(^{
        NSWindow *win = dafeiyu_main_window();
        if (!win) return;
        NSPoint local = [win mouseLocationOutsideOfEventStream];
        NSRect frame = [win frame];
        if (local.x < 0 || local.y < 0 || local.x > frame.size.width || local.y > frame.size.height) {
            return;
        }
        inside = 1;
        cx = local.x;
        cy = frame.size.height - local.y; // 换成左上角原点，与前端 getBoundingClientRect 一致
    });
    if (x) *x = cx;
    if (y) *y = cy;
    return inside;
}

// 诊断：把主窗口的关键属性拼成 JSON 返回（调用方须提供足够大的 buffer）。
// keys: frame={x,y,w,h} opaque= isVisible= level= alpha= shadows= ignoreMouse= subviews=N
int dafeiyu_darwin_window_info(char *out, int cap) {
    __block char *buf = out;
    __block int n = cap;
    dafeiyu_run_on_main(^{
        NSWindow *win = dafeiyu_main_window();
        if (!win) {
            snprintf(buf, n, "{\"found\":false}");
            return;
        }
        NSRect f = [win frame];
        NSView *content = [win contentView];
        NSInteger nVisual = 0;
        for (NSView *sub in [content subviews]) {
            if ([sub isKindOfClass:[NSVisualEffectView class]]) nVisual++;
        }
        snprintf(buf, n,
            "{\"found\":true,\"x\":%d,\"y\":%d,\"w\":%d,\"h\":%d,\"opaque\":%d,\"visible\":%d,"
            "\"level\":%ld,\"alpha\":%.2f,\"shadow\":%d,\"ignoreMouse\":%d,\"subviews\":%lu,\"visualEffect\":%ld}",
            (int)f.origin.x, (int)f.origin.y, (int)f.size.width, (int)f.size.height,
            (int)[win isOpaque], (int)[win isVisible],
            (long)[win level], (double)[win alphaValue], (int)[win hasShadow],
            (int)[win ignoresMouseEvents], (unsigned long)[[content subviews] count], (long)nVisual);
    });
    return (int)strlen(out);
}
