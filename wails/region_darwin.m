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
#include <unistd.h>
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

// 全屏避让会 orderOut 宠物窗口，之后 isVisible=NO、mainWindow/keyWindow 都为 nil；
// 记住找到过的宠物窗口，恢复时才能重新 orderFront。
static NSWindow *g_petWindow = nil;

static NSWindow *dafeiyu_main_window(void) {
    if (g_petWindow != nil) {
        BOOL still = NO;
        for (NSWindow *w in [NSApp windows]) {
            if (w == g_petWindow) {
                still = YES;
                break;
            }
        }
        if (still) return g_petWindow;
        g_petWindow = nil;
    }
    NSWindow *w = [NSApp mainWindow];
    if (dafeiyu_is_pet_candidate(w)) {
        g_petWindow = w;
        return w;
    }
    w = [NSApp keyWindow];
    if (dafeiyu_is_pet_candidate(w)) {
        g_petWindow = w;
        return w;
    }
    // Wails 的窗口不一定成为 main/key（置顶无焦点窗口常见）；StartHidden 启动时窗口
    // 甚至尚未可见。先找可见且面积最大的候选，找不到再退而求其次接受隐藏窗口
    // （状态栏项与菜单弹窗已被 dafeiyu_is_pet_candidate 排除）。
    NSWindow *best = nil;
    CGFloat bestArea = 0;
    NSWindow *hiddenBest = nil;
    CGFloat hiddenArea = 0;
    for (NSWindow *cand in [NSApp windows]) {
        if (!dafeiyu_is_pet_candidate(cand)) continue;
        NSRect f = [cand frame];
        CGFloat area = f.size.width * f.size.height;
        if ([cand isVisible]) {
            if (area > bestArea) {
                bestArea = area;
                best = cand;
            }
        } else if (area > hiddenArea) {
            hiddenArea = area;
            hiddenBest = cand;
        }
    }
    if (best == nil) best = hiddenBest;
    if (best != nil) g_petWindow = best;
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
        // 非 ARC 下 [[content subviews] copy] 返回 +1 引用，必须手动 release。
        NSView *content = [win contentView];
        NSArray *subs = [[content subviews] copy];
        for (NSView *sub in subs) {
            if ([sub isKindOfClass:[NSVisualEffectView class]]) {
                [sub removeFromSuperview];
            }
        }
        [subs release];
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

// 读鼠标在宠物窗口内的 CSS 坐标（左上角原点，单位=点），不要求鼠标在窗口范围内。
// 用于鼠标跟随 / 倾身 / 看向鼠标 / 悬停唤醒（对应 Windows cursorLoop 的 cursor 事件）。
int dafeiyu_darwin_cursor_pos(double *x, double *y) {
    __block int ok = 0;
    __block double cx = 0, cy = 0;
    dafeiyu_run_on_main(^{
        NSWindow *win = dafeiyu_main_window();
        if (!win) return;
        NSPoint m = [NSEvent mouseLocation];
        NSRect f = [win frame];
        cx = m.x - f.origin.x;
        cy = f.size.height - (m.y - f.origin.y);
        ok = 1;
    });
    if (x) *x = cx;
    if (y) *y = cy;
    return ok;
}

// 设置面板需要键盘输入时激活并成为 key window（对应 Windows applyFocusable(true)）；
// 关闭面板后只撤销 key 状态，不隐藏窗口、不激活其它应用。
int dafeiyu_darwin_set_focusable(int on) {
    dafeiyu_run_on_main(^{
        NSWindow *win = dafeiyu_main_window();
        if (!win) return;
        if (on) {
            [NSApp activateIgnoringOtherApps:YES];
            [win makeKeyAndOrderFront:nil];
        } else if ([win isKeyWindow]) {
            [win resignKeyWindow];
        }
    });
    return 0;
}

// 兜底巡检：窗口被系统/其它程序改回非置顶、丢失跨空间行为或不透明时恢复；
// expectVisible=1 且窗口消失时重新 orderFront（不激活应用）。
int dafeiyu_darwin_heal_window(int expectVisible) {
    __block int fixed = 0;
    dafeiyu_run_on_main(^{
        NSWindow *win = dafeiyu_main_window();
        if (!win) return;
        NSWindowCollectionBehavior want =
            (NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorStationary | NSWindowCollectionBehaviorIgnoresCycle);
        if ([win level] != NSFloatingWindowLevel) {
            [win setLevel:NSFloatingWindowLevel];
            fixed = 1;
        }
        if (([win collectionBehavior] & want) != want) {
            [win setCollectionBehavior:([win collectionBehavior] | want)];
            fixed = 1;
        }
        if ([win isOpaque]) {
            [win setOpaque:NO];
            [win setBackgroundColor:[NSColor clearColor]];
            fixed = 1;
        }
        if (expectVisible && ![win isVisible]) {
            [win orderFront:nil];
            fixed = 1;
        }
    });
    return fixed;
}

// 调试桥：移动真实光标（全局坐标，左上角原点）。
int dafeiyu_darwin_warp_cursor(double x, double y) {
    CGWarpMouseCursorPosition(CGPointMake(x, y));
    CGAssociateMouseAndMouseCursorPosition(true);
    return 0;
}

// 调试桥：在当前位置模拟鼠标点击（left / right / middle）。
int dafeiyu_darwin_mouse_click(const char *button) {
    CGMouseButton b = kCGMouseButtonLeft;
    CGEventType downType = kCGEventLeftMouseDown;
    CGEventType upType = kCGEventLeftMouseUp;
    if (button && strcmp(button, "right") == 0) {
        b = kCGMouseButtonRight;
        downType = kCGEventRightMouseDown;
        upType = kCGEventRightMouseUp;
    } else if (button && strcmp(button, "middle") == 0) {
        b = kCGMouseButtonCenter;
        downType = kCGEventOtherMouseDown;
        upType = kCGEventOtherMouseUp;
    }
    CGEventRef cur = CGEventCreate(NULL);
    if (!cur) return -1;
    CGPoint loc = CGEventGetLocation(cur);
    CFRelease(cur);
    CGEventRef down = CGEventCreateMouseEvent(NULL, downType, loc, b);
    if (down) {
        CGEventPost(kCGHIDEventTap, down);
        CFRelease(down);
    }
    usleep(30000);
    CGEventRef up = CGEventCreateMouseEvent(NULL, upType, loc, b);
    if (up) {
        CGEventPost(kCGHIDEventTap, up);
        CFRelease(up);
    }
    return 0;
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

// 不激活应用地显示 / 隐藏宠物窗口。Wails 的 WindowShow 会 makeKeyAndOrderFront + activate，
// 从全屏应用退出后恢复桌宠时会把前台应用抢走；这里只用 orderFront / orderOut。
// 恢复时窗口处于 orderOut 状态（isVisible=NO），dafeiyu_main_window 的遍历会跳过它，
// 所以这里单独在 [NSApp windows] 里按候选条件（不限 isVisible）找。
int dafeiyu_darwin_window_set_visible(int visible) {
    __block int ok = 0;
    dafeiyu_run_on_main(^{
        NSWindow *win = g_petWindow;
        if (win == nil) {
            for (NSWindow *cand in [NSApp windows]) {
                if (dafeiyu_is_pet_candidate(cand)) {
                    win = cand;
                    g_petWindow = cand;
                    break;
                }
            }
        }
        if (!win) return;
        ok = 1;
        if (visible) {
            [win orderFront:nil];
        } else {
            [win orderOut:nil];
        }
    });
    return ok;
}

// ---------------- 全屏避让：前台窗口是否铺满整块显示器 ----------------
// 只看 CGWindowList 的 bounds / layer / PID，不读窗口标题（读标题会触发屏幕录制权限）。
// 判定思路：layer=0 的窗口（普通应用层）、可见、属于非本进程、且 bounds 覆盖它所在显示器的
// 完整 frame，即认为有全屏应用。Dock / 菜单栏 / 桌面背景等系统进程排除。
// 注意：本文件按 MRC（非 ARC）编译，不能把 @[...] 这类自动释放对象存进 static 缓存
// 而不 retain，否则 autorelease pool 回收后就是野指针（全屏探测会随机 SIGSEGV）。
// 这里直接用 C 字符串表比较，不走任何 Objective-C 对象生命周期。
static BOOL dafeiyu_is_system_fullscreen_owner(NSString *owner) {
    if (owner.length == 0) return YES;
    static const char *sys[] = {
        "Window Server", "Dock", "Finder", "Control Center", "Notification Center",
        "Spotlight", "SystemUIServer", "TextInputMenuAgent", "TextInputSwitcher",
        "Wallpaper", "loginwindow", "UniversalAccessAuthWarn",
        "CursorUIViewService"
    };
    const char *o = owner.UTF8String;
    if (!o) return NO;
    size_t n = sizeof(sys) / sizeof(sys[0]);
    for (size_t i = 0; i < n; i++) {
        if (strcmp(o, sys[i]) == 0) return YES;
    }
    return NO;
}

int dafeiyu_darwin_fullscreen_probe(char *out, int cap) {
    __block char *buf = out;
    __block int n = cap;
    dafeiyu_run_on_main(^{
        @autoreleasepool {
            pid_t selfPid = getpid();
            // CGDisplayBounds 给出每块显示器的 frame（global display 坐标，左上角原点）。
            CGDirectDisplayID disps[16];
            uint32_t dispCount = 0;
            CGGetActiveDisplayList(16, disps, &dispCount);
            CGRect dispBounds[16];
            for (uint32_t i = 0; i < dispCount && i < 16; i++) {
                dispBounds[i] = CGDisplayBounds(disps[i]);
            }

            CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID);
            NSArray *windows = list ? (__bridge NSArray *)list : nil;

            int active = 0;
            NSString *signal = @"none";
            NSString *cls = @"";
            NSString *rectStr = @"";

            for (NSDictionary *w in windows) {
                NSNumber *layerNum = w[(id)kCGWindowLayer];
                if (layerNum.intValue != 0) continue; // 只要普通应用层
                NSNumber *pidNum = w[(id)kCGWindowOwnerPID];
                if (pidNum.intValue == selfPid) continue;
                NSNumber *onscreen = w[(id)kCGWindowIsOnscreen];
                if (onscreen && !onscreen.boolValue) continue;
                NSString *owner = w[(id)kCGWindowOwnerName] ?: @"";
                if (dafeiyu_is_system_fullscreen_owner(owner)) continue;
                NSDictionary *b = w[(id)kCGWindowBounds];
                if (!b) continue;
                CGRect r = CGRectMake([b[@"X"] doubleValue], [b[@"Y"] doubleValue],
                                      [b[@"Width"] doubleValue], [b[@"Height"] doubleValue]);
                // 窗口必须覆盖某块显示器的完整 frame（容差 ±2 点，处理菜单栏/圆角像素）
                for (uint32_t i = 0; i < dispCount && i < 16; i++) {
                    CGRect db = dispBounds[i];
                    if (r.size.width < db.size.width - 2 || r.size.height < db.size.height - 2) continue;
                    if (r.origin.x > db.origin.x + 2 || r.origin.y > db.origin.y + 2) continue;
                    active = 1;
                    signal = @"cgwindow-fullscreen";
                    cls = owner;
                    rectStr = [NSString stringWithFormat:@"%d,%d,%d,%d",
                               (int)r.origin.x, (int)r.origin.y, (int)r.size.width, (int)r.size.height];
                    break;
                }
                if (active) break;
            }
            if (list) CFRelease(list);

            NSDictionary *res = @{
                @"active": @(active),
                @"signal": signal,
                @"class": cls,
                @"rect": rectStr,
            };
            NSData *json = [NSJSONSerialization dataWithJSONObject:res options:0 error:nil];
            if (json) {
                NSUInteger len = json.length;
                if (len >= (NSUInteger)n) len = (NSUInteger)n - 1;
                memcpy(buf, json.bytes, len);
                buf[len] = '\0';
            }
        }
    });
    return (int)strlen(out);
}
