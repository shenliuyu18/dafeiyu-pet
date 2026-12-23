/*
 * 启动/更新/位置等设置开关应用。初始化时由 pet.js 调用。
 */

function applyAutoUpdate(on, save) {
  S.autoUpdate = !!on;
  syncSettingsUI();
  if (save) saveSettings();
}

function applyIncludePrerelease(on, save) {
  const changed = S.includePrerelease !== !!on;
  S.includePrerelease = !!on;
  syncSettingsUI();
  if (changed && typeof resetUpdateChannelUI === 'function') resetUpdateChannelUI();
  if (save) saveSettings();
}

function refreshAutostartHint() {
  if (!setAutoStartHint || typeof api.autostartStatus !== 'function') return;
  Promise.resolve()
    .then(() => api.autostartStatus())
    .then((s) => {
      if (!s || !setAutoStartHint) return;
      const i = window.PetLib && window.PetLib.i18n;
      const T = (z, v) => (i && i.T ? i.T(z, v) : z);
      const plat = window.__petPlatform;
      const os = plat === 'darwin' ? 'macOS' : plat === 'linux' ? 'Linux' : 'Windows';
      if (!s.enabled) setAutoStartHint.textContent = T('已关闭：登录{os}时不会自动启动。', { os });
      else if (s.task) setAutoStartHint.textContent = T('已开启：登录时由系统自启动项拉起，无延迟。');
      else setAutoStartHint.textContent = T('已开启，但系统里没有找到自启动项；请再点一次「开启」重建。');
    })
    .catch(() => {});
}

function applyAutoStart(on, save) {
  S.autoStart = on === true || on === '1' || on === 1;
  syncSettingsUI();
  if (save) {
    saveSettings();
    setTimeout(refreshAutostartHint, 900);
  }
}

function applySafeResume(on, save) {
  S.safeResume = !!on;
  syncSettingsUI();
  if (save) saveSettings();
}

function applyFullscreenHide(on, save) {
  S.fullscreenHide = !!on;
  syncSettingsUI();
  if (save) saveSettings();
}

function applyMemeOrder(mode, save) {
  S.memeOrder = mode === 'random' ? 'random' : 'queue';
  resetMemeQueues();
  syncSettingsUI();
  if (save) saveSettings();
}

function applyPowerSave(mode, save) {
  S.powerSave = window.PetLib.powerSave.normalizeMode(mode);
  applyPowerProfile();
  syncSettingsUI();
  if (save) saveSettings();
}

function updatePowerHint() {
  const hint = document.getElementById('power-hint');
  if (!hint) return;
  const i = window.PetLib && window.PetLib.i18n;
  const T = (z, v) => (i && i.T ? i.T(z, v) : z);
  const ps = window.PetLib.powerSave;
  const saving = ps.isSaving(S.powerSave, S.onAC, S.powerKnown);
  const power = S.powerKnown ? T(S.onAC ? '交流电' : '电池') : T('电源状态未知（按交流电处理）');
  const modeText = S.powerSave === 'on' ? T('始终省电') : S.powerSave === 'off' ? T('已关闭') : T('自动');
  hint.textContent = T('当前：{power} · 省电模式：{mode}{saving}。省电时待机 6fps、漫游 30fps，待机视频暂停；交互时恢复。', {
    power, mode: modeText, saving: saving ? T('（已生效）') : '',
  });
}

function applyLinkedApp(p, save) {
  S.launchApp = typeof p === 'string' ? p : '';
  syncSettingsUI();
  if (save) saveSettings();
}

function applyScale(s, save) {
  const v = Number(s);
  petScale = clamp(Math.round((Number.isFinite(v) && v > 0 ? v : DEFAULT_SCALE) / SIZE_STEP) * SIZE_STEP, SIZE_MIN, SIZE_MAX);
  // 用 zoom 而不是 transform: scale：zoom 在排版阶段按最终字号生成字形，
  // 气泡里的文字不会被「先按 100% 字号画好再缩小」而发虚。
  scaleEl.style.zoom = Math.abs(petScale - 1) < 0.001 ? '' : petScale.toFixed(2);
  syncSettingsUI();
  clampInBounds();
  api.reportPos({ x: Math.round(P.x), y: Math.round(P.y), s: petScale });
  if (save) saveSettings();
}

function applyDock(mode, save) {
  S.dock = mode === 'corner' || mode === 'fixed' ? mode : 'roam';
  P.target = null;
  P.pauseUntil = 0;
  if (S.dock === 'corner') {
    // 直接闪现到右下角（向左让出气泡空间）；之后被拖走仍会自己游回角落
    const b = bounds();
    const c = cornerSpot(b);
    P.x = c.x;
    P.y = c.y;
    P.vx = 0;
    P.vy = 0;
    stage.classList.remove('swim');
  }
  if (S.dock === 'fixed') {
    // 固定不动：停在当前位置（拖到哪待在哪），番茄钟也不再游走
    P.vx = 0;
    P.vy = 0;
    P.swimTo = null;
    stage.classList.remove('swim');
  }
  syncSettingsUI();
  if (save) saveSettings();
}

function applyLedgerSource(src, save) {
  S.ledgerSource = API_SOURCES.includes(src) ? src : 'deepseek';
  S.ledger = null;
  syncSettingsUI();
  if (save) saveSettings();
}

function applyKeysUI() {
  syncSettingsUI();
}

function applyLedger(on, save) {
  S.ledgerOn = !!on;
  applyLedgerUI();
  syncSettingsUI();
  if (save) saveSettings();
}

// 低功耗模式：关闭 WebView2 显卡加速，改用软件渲染，闲置 CPU 明显下降。
// 内存基本不变，文案不得宣称省内存。GPU 策略在进程启动时决定，切换后需重启生效。
function applyLowPower(on) {
  const want = !!on;
  if (!hasApi || typeof api.setLowPower !== 'function') return;
  Promise.resolve(api.setLowPower(want))
    .then((r) => {
      S.lowPower = !!(r && r.enabled);
      // 用统一的 syncSettingsUI 重绘所有段控；单调用 syncSegmentButtons 在
      // 某些加载顺序下作用域里拿不到该函数，按钮会停在旧高亮。
      if (typeof syncSettingsUI === 'function') syncSettingsUI();
      if (r && r.ok === false) {
        const hint = document.getElementById('lowpower-hint');
        if (hint && r.error) hint.textContent = r.error;
        return;
      }
      if (r && r.restartRequired && typeof askConfirm === 'function') {
        askConfirm({ title: '重启生效', message: '低功耗模式需要重启桌宠才能生效，现在重启吗？' })
          .then((yes) => { if (yes && api.restartApp) api.restartApp(); })
          .catch(() => {});
      }
    })
    .catch(() => {});
}
