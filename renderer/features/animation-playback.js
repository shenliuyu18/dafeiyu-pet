/*
 * 视频/立绘/单次动作播放。图集细节在 sprite.js。
 */

function refreshFlip() {
  flipEl.classList.toggle('left', P.facing === 'left' && !curNoMirror);
}

function setPose(pose, pop) {
  if (!pose) return;
  const ch = charNow();
  const changed = pose !== curPose;
  if (changed) {
    curPose = pose;
    petImgEl.src = ch.dir + pose + '.webp';
  }
  if (pop && changed) {
    petImgEl.classList.remove('pop');
    void petImgEl.offsetWidth;
    petImgEl.classList.add('pop');
  }
}

function startVideo() {
  if (document.hidden) {
    vidEl.pause();
    return;
  }
  const pr = vidEl.play();
  if (pr && pr.catch) pr.catch(() => {});
}

// 切换形象时立即释放解码器与缓冲；只 removeAttribute 不 load() 时，
// WebView2 何时回收旧视频的缓冲不确定。双 video 时两个都要释放。
function releaseVideo() {
  for (const el of [vidElA, vidElB]) {
    try { el.pause(); } catch { /* 播放器可能已销毁 */ }
    el.removeAttribute('src');
    try { el.load(); } catch { /* 加载器状态异常时忽略 */ }
  }
  vidElB.classList.remove('active');
  vidElA.classList.add('active');
  vidEl = vidElA;
  if (typeof setCanvasVideoMode === 'function') setCanvasVideoMode(false);
  hideSnap();
}

function poseForName(name) {
  const ch = charNow();
  if (name && name.startsWith('__pose:')) return name.slice(7);
  return ch.map[name] || pick(ch.fallback);
}

// Linux 的 WebKitGTK 播放管线（GStreamer）读不了 wails:// 自定义协议的 <video src>，
// 会直接报 FormatError（MEDIA_ERR_SRC_NOT_SUPPORTED）。同一页面里 fetch() 拿同一份资源
// 正常（200/206 video/webm），而 blob: URL 可以正常解码。所以在 Linux 上先把动画
// fetch 成 Blob，再用 blob: URL 喂给 <video>。其它平台直接返回原地址，行为不变。
const MEDIA_BLOB_CACHE_MAX = 24;
const mediaBlobCache = new Map(); // 源地址 -> Promise<blobUrl>
const mediaBlobUrlOf = new Map(); // blobUrl -> 源地址（用于 currentSrc 判断）
function needsBlobMedia() {
  return window.PetLib.mediaSrc.needsBlobMedia(window.__petPlatform);
}
function mediaBlobInUse(url) {
  return [vidElA, vidElB].some((el) => el && (el.currentSrc === url || el.src === url));
}
function resolveMediaSrc(src) {
  if (!needsBlobMedia() || !src) return Promise.resolve(src);
  let p = mediaBlobCache.get(src);
  if (p) {
    // LRU：命中后移到队尾，避免正在循环播放的动画被优先淘汰。
    mediaBlobCache.delete(src);
    mediaBlobCache.set(src, p);
    return p;
  }
  p = fetch(src).then((r) => {
    if (!r.ok) throw new Error('media fetch ' + r.status);
    return r.blob();
  }).then((b) => {
    const u = URL.createObjectURL(b);
    mediaBlobUrlOf.set(u, src);
    return u;
  });
  mediaBlobCache.set(src, p);
  // 加载失败要把缓存项摘掉，否则下次一直命中这个 rejected Promise 永不重试。
  p.catch(() => { if (mediaBlobCache.get(src) === p) mediaBlobCache.delete(src); });
  while (mediaBlobCache.size > MEDIA_BLOB_CACHE_MAX) {
    const oldest = mediaBlobCache.keys().next().value;
    if (oldest === undefined || oldest === src) break;
    const oldP = mediaBlobCache.get(oldest);
    mediaBlobCache.delete(oldest);
    oldP.then((u) => {
      mediaBlobUrlOf.delete(u);
      // 双缓冲/当前播放仍在用的 blob 不能 revoke，等它被换下后再由后续淘汰回收。
      if (!mediaBlobInUse(u)) URL.revokeObjectURL(u);
    }).catch(() => {});
  }
  return p;
}

let videoSwapSeq = 0;

// 双 video 预载：在隐藏元素上加载新动作，等首帧真正可用后再交换可见性，
// 避免在唯一 <video> 上换源导致解码器重建、画面空白与数百毫秒主线程阻塞。
// 预载失败或超时回退到原来的单元素换源路径。
function playAnimDouble(name, src, loop) {
  const prev = vidEl;
  const next = prev === vidElA ? vidElB : vidElA;
  const token = ++videoSwapSeq;
  let settled = false;
  next.onended = null;
  try { next.pause(); } catch { /* ignore */ }
  next.classList.remove('hide');
  next.classList.remove('active');
  next.loop = !!loop;

  const swap = () => {
    if (settled || token !== videoSwapSeq || curAnim !== name) return;
    settled = true;
    next.onended = prev.onended;
    prev.onended = null;
    prev.classList.remove('active');
    next.classList.add('active');
    try { prev.pause(); } catch { /* ignore */ }
    vidEl = next;
    // 看门狗以当前活动元素为准：刚交换时重置观察窗口，避免把预载阶段算成卡帧。
    vfSeenAt = 0;
    vfWatchFrom = performance.now();
    const pr = next.play();
    if (pr && pr.catch) pr.catch(() => {});
    if (typeof restartCanvasVideoPump === 'function') restartCanvasVideoPump();
    hideSnapWhenReady();
    reportRegionNow(true);
  };

  const fallback = () => {
    if (settled || token !== videoSwapSeq || curAnim !== name) return;
    settled = true;
    next.classList.remove('active');
    next.classList.add('hide');
    prev.classList.add('active');
    vidEl = prev;
    if (typeof restartCanvasVideoPump === 'function') restartCanvasVideoPump();
    prev.loop = !!loop;
    resolveMediaSrc(src).then((out) => {
      if (curAnim !== name) return;
      prev.src = out;
      startVideo();
    }, () => { if (curAnim === name) { prev.src = src; startVideo(); } });
  };

  next.addEventListener('loadeddata', () => {
    if (token !== videoSwapSeq) return;
    const pr = next.play();
    if (pr && pr.catch) pr.catch(() => {});
    if (typeof next.requestVideoFrameCallback === 'function') {
      next.requestVideoFrameCallback(() => requestAnimationFrame(swap));
    } else {
      requestAnimationFrame(swap);
    }
  }, { once: true });
  next.addEventListener('error', fallback, { once: true });
  const startNext = (out) => {
    if (settled || token !== videoSwapSeq || curAnim !== name) return;
    next.src = out;
    try { next.load(); } catch { /* ignore */ }
  };
  if (needsBlobMedia()) {
    resolveMediaSrc(src).then(startNext, fallback);
  } else {
    startNext(src);
  }
  setTimeout(() => { if (!settled) fallback(); }, 1200);
}

// 动画文件路径：形象包用 animFile；macOS 上如果该动作有 HEVC-with-Alpha 的 .mov
// 透明素材（CI 生成的 assets/anims-mac/manifest.json 名单），优先用它 ——
// WKWebView 不支持 VP9 WebM 的透明通道，会渲染成黑底。其它平台仍用 .webm。
// 具体选择逻辑在 renderer/lib/media-src.js（纯函数，单测覆盖）。
let macAlphaSet = null; // Set<string> | null；init 里由 st.macAlpha 填充
function setMacAlphaList(list) {
  macAlphaSet = Array.isArray(list) && list.length ? new Set(list) : null;
}
function animSrc(name) {
  return window.PetLib.mediaSrc.animSrc({
    name,
    animDir,
    baseDir: ANIM_DIR,
    macDir: '../assets/anims-mac/',
    file: animFile[name],
    dir: plusSrc[name],
    platform: window.__petPlatform,
    macAlpha: macAlphaSet ? Array.from(macAlphaSet) : null,
  });
}

function playAnim(pool, loop, restart) {
  let name = Array.isArray(pool) ? pick(pool) : pool;
  const ch = charNow();
  if (ch.kind === 'sprite') {
    playSprite(name, loop, restart);
    return;
  }
  if (ch.kind === 'pose') {
    curAnim = name;
    curNoMirror = true; // 立绘不做左右镜像，避免看起来怪
    refreshFlip();
    setPose(poseForName(name), true);
    return;
  }
  // macOS 上只有 HEVC 名单里的动作能真透明（其余 webm 会黑底）。CI 会把内置动画
  // 全量转成 .mov，但万一某个动作缺素材（转码失败/新增动作未覆盖），这里回退到
  // 名单里最接近的待机动作，保证不出现黑底。形象包不走这条路（保持各自动作）。
  if (animDir === ANIM_DIR && window.__petPlatform === 'darwin' && macAlphaSet && !macAlphaSet.has(name)) {
    const alt = window.PetLib.mediaSrc.transparentName(name, 'darwin', Array.from(macAlphaSet), ANIM.idle);
    if (alt && alt !== name) name = alt;
  }
  if (name === curAnim) {
    if (!restart) return;
    // 「选个动作」重播同一个动画时不必重载 src，从头播即可
    if (vidEl.duration) vidEl.currentTime = 0;
    vidEl.loop = !!loop;
    startVideo();
    return;
  }
  curAnim = name;
  curNoMirror = NO_MIRROR.has(name);
  refreshFlip();
  const src = animSrc(name);
  if (typeof setCanvasVideoMode === 'function') {
    setCanvasVideoMode(window.PetLib.mediaSrc.needsCanvasVideo(window.__petPlatform, src));
  }
  snapshotFrame();
  vidEl.loop = !!loop;
  if (doubleVideoOn() && !document.hidden && !powerIdle) {
    playAnimDouble(name, src, loop);
    return;
  }
  // 换源会让 <video> 立刻变成空白；部分机器上解码器初始化会把渲染线程堵住几百毫秒
  // （实测 raf-gap 889ms、此时 readyState=1 / currentTime=0），同步换源就正好露出空白。
  // 先让浏览器把快照合成出去（下一个任务再换源），空白窗口就被旧帧盖住了。
  const applySrc = (out) => {
    if (curAnim !== name) return; // 期间又切了别的动作
    window.__lastSrcAt = performance.now();
    window.__lastSrcAnim = name;
    const t0 = performance.now();
    vidEl.src = out;
    startVideo();
    const cost = performance.now() - t0;
    if (cost > 150) reportVisualStall('src-slow', `ms=${cost.toFixed(0)} anim=${name} rs=${vidEl.readyState}`);
  };
  setTimeout(() => {
    if (curAnim !== name) return; // 期间又切了别的动作
    if (!needsBlobMedia()) { applySrc(src); return; }
    resolveMediaSrc(src).then(applySrc, () => { if (curAnim === name) applySrc(src); });
  }, 0);
  // 换成新动画后，上一段动画的 alpha 形状还挂在 Region 上（缓存兜底）。
  // 等新动画首帧可用就立刻按它的真实形状上报一次，避免切换瞬间边缘被裁。
  vidEl.addEventListener('loadeddata', () => {
    if (curAnim === name) reportRegionNow(true);
  }, { once: true });
}

function playOnce(pool, restart) {
  clearTimeout(oneShotTimer);
  const seq = ++oneShotSeq;
  oneShotPlaying = true;
  if (typeof wakeLoop === 'function') wakeLoop();
  // 动画形状会突变：先让 Go 短暂保持整窗 Region，再扩盒、开播。
  if (api.holdRegion) api.holdRegion(220);
  const back = () => {
    if (!oneShotPlaying || seq !== oneShotSeq) return;
    oneShotPlaying = false;
    clearTimeout(oneShotTimer);
    // 专注中：动作播完先休息「播放间隔」这么久，再播下一个工作动作
    if (S.pomoRunning && charNow().kind !== 'pose') enterPomoGap();
    else applyBase();
  };
  // 先把 Region 扩到整块画布，再切动作。反过来做的话，动作开播后的头几帧
  // （IPC + SetWindowRgn 大约 10~25ms）还在旧 Region 外，边缘会被裁一下才补齐。
  const go = () => {
    if (!oneShotPlaying || seq !== oneShotSeq) return;
    playAnim(pool, false, restart);
    // 视频切换后 vidEl.duration 可能还是上一段的旧值（或 0），不能拿它定返回时间；
    // 先挂一个硬上限，等 metadata 到达后再按真实时长重新计时，避免长动作后半段被截断。
    oneShotTimer = setTimeout(back, 13000);
    if (charNow().kind === 'sprite') {
      clearTimeout(oneShotTimer);
      oneShotTimer = setTimeout(back, Math.min(8000, spriteDuration(curAnim) + 220));
    } else if (charNow().kind === 'pose') {
      clearTimeout(oneShotTimer);
      oneShotTimer = setTimeout(back, 2600);
    } else {
      const arm = () => {
        if (seq !== oneShotSeq) return;
        const d = Number(vidEl.duration);
        if (!Number.isFinite(d) || d <= 0) return;
        clearTimeout(oneShotTimer);
        oneShotTimer = setTimeout(back, Math.min(15000, d * 1000 + 400));
      };
      vidEl.addEventListener('loadedmetadata', arm, { once: true });
      // 换源已推迟到下一个任务；此时 readyState/duration 还是上一段视频的，
      // 直接 arm 会按旧时长提前结束新动作。只有确认 currentSrc 已经是这段动画才立刻计时。
      const wantBase = String(animSrc(curAnim)).split('/').pop();
      let srcBase = '';
      try {
        const cur = vidEl.currentSrc || '';
        srcBase = decodeURIComponent(mediaBlobUrlOf.get(cur) || cur).split('/').pop();
      } catch { srcBase = ''; }
      if (vidEl.readyState >= 1 && (srcBase === wantBase || window.__lastSrcAnim === curAnim)) arm();
    }
  };
  Promise.resolve(reportRegionNow(true)).then(go, go);
  vidEl.onended = back;
}
