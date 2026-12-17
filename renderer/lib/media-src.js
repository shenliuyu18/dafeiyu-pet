/*
 * 动画素材地址选择：根据平台与可用素材决定用哪个文件。
 * 纯函数，不读 DOM，方便单测。
 *
 * 背景：
 * - Windows(WebView2/Chromium) 原生支持 VP9-alpha WebM，直接用 .webm。
 * - Linux(WebKitGTK) / macOS(WKWebView) 的视频管线不支持 VP9 的 alpha（透明区渲染成黑底），
 *   且 Linux 的 GStreamer 还无法从 wails:// 自定义协议取流。所以：
 *   · macOS 构建时会另备 HEVC-with-Alpha 的 .mov（苹果原生支持透明），名单由主进程下发；
 *   · Linux 前端改用 fetch→blob: 播放（见 animation-playback.js 的 resolveMediaSrc）。
 */
(function (root) {
  'use strict';

  /**
   * @param {object} p
   * @param {string} p.name   动作名
   * @param {string} p.animDir 当前形象默认目录
   * @param {string} p.baseDir 内置动画目录（ANIM_DIR）
   * @param {string} [p.macDir] macOS 透明素材目录
   * @param {string} [p.file]  形象包显式文件路径（animFile[name]）
   * @param {string} [p.dir]   该动作的目录（plusSrc[name]）
   * @param {string} [p.platform] 平台（windows/linux/darwin）
   * @param {string[]|null} [p.macAlpha] macOS 可用 .mov 的动作名
   * @returns {string} 素材 URL
   */
  function animSrc(p) {
    const name = p.name;
    if (p.file) return p.file;
    const isBuiltin = p.animDir === p.baseDir;
    if (isBuiltin && p.platform === 'darwin' && Array.isArray(p.macAlpha) && p.macAlpha.indexOf(name) >= 0) {
      return (p.macDir || p.baseDir) + name + '.mov';
    }
    return (p.dir || p.animDir) + name + '.webm';
  }

  /**
   * 选一个能在当前平台“真透明”播放的动作名：
   * - macOS 上只有 HEVC 名单（macAlpha）里的动作是透明的，其它 webm 会黑底；
   * - 其它平台原样返回。
   * @param {string} name
   * @param {string} platform
   * @param {string[]|null} macAlpha
   * @param {string[]} [fallbackNames] 期望的替代顺序（如 idle 池）
   * @returns {string} 可以透明播放的动作名（找不到就用 firstAvailable 或原名）
   */
  function transparentName(name, platform, macAlpha, fallbackNames) {
    if (platform !== 'darwin' || !Array.isArray(macAlpha) || macAlpha.length === 0) return name;
    if (macAlpha.indexOf(name) >= 0) return name;
    if (Array.isArray(fallbackNames)) {
      for (const f of fallbackNames) {
        if (macAlpha.indexOf(f) >= 0) return f;
      }
    }
    // 名单里任意一个，保证不黑底
    return macAlpha[0];
  }

  /** Linux 的 <video> 读不了 wails:// 自定义协议，需要先 fetch 成 blob:。 */
  function needsBlobMedia(platform) {
    return platform === 'linux';
  }

  /**
   * macOS 的 HEVC-with-Alpha .mov 不能直接由 WKWebView 的 <video> 层合成
   * （暂停时整块不透明灰、播放时不出画），但 drawImage 到 2D canvas 能拿到正确的 alpha。
   * 所以 darwin 上播放 .mov 时改由 canvas 逐帧呈现。
   * @param {string} platform
   * @param {string} [src]
   * @returns {boolean}
   */
  function needsCanvasVideo(platform, src) {
    return platform === 'darwin' && /\.mov(?:[?#]|$)/i.test(String(src || ''));
  }

  const api = { animSrc, needsBlobMedia, transparentName, needsCanvasVideo };
  root.PetLib = root.PetLib || {};
  root.PetLib.mediaSrc = api;
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
})(typeof window !== 'undefined' ? window : globalThis);
