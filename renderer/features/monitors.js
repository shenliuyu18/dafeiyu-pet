/*
 * 多显示器选择：拉取显示器列表，切换后把宠物移到目标屏幕。
 */

const setMonitorSelect = document.getElementById('set-monitor-select');

let monitorRefreshing = false;

async function refreshMonitorOptions() {
  if (!setMonitorSelect || !hasApi || typeof api.monitorList !== 'function') return;
  if (monitorRefreshing) return;
  monitorRefreshing = true;
  try {
    const r = await api.monitorList();
    const list = (r && Array.isArray(r.monitors)) ? r.monitors : [];
    const cur = (r && r.selected) || '';
    setMonitorSelect.innerHTML = '';
    for (const m of list) {
      const opt = document.createElement('option');
      opt.value = m.key || '';
      opt.textContent = m.label || m.key;
      if ((m.key || '') === cur || (!cur && m.main)) opt.selected = true;
      setMonitorSelect.appendChild(opt);
    }
    // 只有一块屏时禁用：没得选，避免用户以为可以切换
    setMonitorSelect.disabled = list.length <= 1;
    if (list.length <= 1) setMonitorSelect.title = '只检测到一块显示器';
  } catch (e) {
    // 预览模式 / 旧后端没有该接口：隐藏整块
  } finally {
    monitorRefreshing = false;
  }
}

async function applyMonitor(key) {
  if (!hasApi || typeof api.setMonitor !== 'function') return;
  try {
    const r = await api.setMonitor(key || '');
    if (r && r.ok) {
      // 后端会把窗口铺到目标工作区并夹取位置，前端随后按其回报刷新
      const ev = r;
      if (typeof ev.x === 'number') P.x = ev.x;
      if (typeof ev.y === 'number') P.y = ev.y;
      clampInBounds();
      api.reportPos({ x: Math.round(P.x), y: Math.round(P.y), s: petScale, force: true });
    } else if (r && r.error) {
      say(r.error, 3600);
      await refreshMonitorOptions();
    }
  } catch (e) {
    /* ignore */
  }
}

if (setMonitorSelect) {
  setMonitorSelect.addEventListener('change', (e) => {
    e.stopPropagation();
    applyMonitor(setMonitorSelect.value);
  });
  setMonitorSelect.addEventListener('pointerdown', (e) => e.stopPropagation());
}

// 后端切换显示器后回报新工作区尺寸与宠物坐标：刷新画布并按新尺寸重排。
if (typeof api !== 'undefined' && typeof api.on === 'function') {
  api.on('monitor-changed', (d) => {
    if (!d) return;
    if (Number.isFinite(d.x)) P.x = d.x;
    if (Number.isFinite(d.y)) P.y = d.y;
    clampInBounds();
    api.reportPos({ x: Math.round(P.x), y: Math.round(P.y), s: petScale, force: true });
    if (typeof menuOpen !== 'undefined' && menuOpen && typeof positionMenu === 'function') positionMenu();
    if (typeof settingsOpen !== 'undefined' && settingsOpen && typeof positionSettings === 'function') positionSettings();
  });
}
