/*
 * 点击/双击判定。由指针事件调用。
 */

const DOUBLE_CLICK_MS = 500;
let lastClickAt = 0;

function handlePetClick() {
  const now = Date.now();
  clearTimeout(S.quipTimer);
  if (now - lastClickAt < DOUBLE_CLICK_MS) {
    lastClickAt = 0;
    api.action('feed');
    return;
  }
  lastClickAt = now;
  S.quipTimer = setTimeout(() => {
    wake();
    S.mood = clamp(S.mood + 1, 0, 100);
    playOnce(ANIM.clicks);
    sfx('click');
    // 每天第一次互动：优先用「陪伴第 N 天」的问候替代普通点击台词。
    if (maybeCompanionGreet()) {
      api.updateStats({ satiety: S.satiety, mood: S.mood });
      return;
    }
    const custom = usingCustomQuips();
    const line = !custom && Math.random() < 0.3 ? creditsLine() : null;
    if (custom) say(pick(quipsPool()), 3200);
    else if (line) sayScene('ledger', line);
    else sayClickCombo(pick(quipsPool()), 3200);
    api.updateStats({ satiety: S.satiety, mood: S.mood });
  }, 230);
}

// ---------------------------------------------------------------- 陪伴天数
// 首次相遇日期与连续陪伴天数由主进程维护，这里只负责按当前语言组织文案与触发问候。
function companionTr(tpl, vars) {
  const i = window.PetLib && window.PetLib.i18n;
  let s = i && i.translate ? i.translate(tpl, S.lang) : tpl;
  if (vars) for (const k of Object.keys(vars)) s = s.split('{' + k + '}').join(String(vars[k]));
  return s;
}

function companionGreeting(days, streak) {
  if (streak >= 2) {
    return companionTr('这是我们在一起的第 {days} 天，连续陪伴 {streak} 天啦～今天也来陪我，真好！', { days, streak });
  }
  return companionTr('这是我们在一起的第 {days} 天啦～今天也来陪我，真好！', { days });
}

function companionStatusText(c) {
  const days = Number(c && c.days) > 0 ? Number(c.days) : 1;
  const streak = Number(c && c.streak) > 0 ? Number(c.streak) : 1;
  return companionTr('我们一起的第 {days} 天 · 连续陪伴 {streak} 天', { days, streak });
}

function companionAboutText(c) {
  const days = Number(c && c.days) > 0 ? Number(c.days) : 1;
  const streak = Number(c && c.streak) > 0 ? Number(c.streak) : 1;
  return companionTr('我们已经在一起 {days} 天啦（连续陪伴 {streak} 天）', { days, streak });
}

// 每天第一次互动时问候一次；问候成功后向主进程登记，避免同一天重复。
function maybeCompanionGreet() {
  const c = S.companion;
  if (!c || c.greetedToday) return false;
  c.greetedToday = true;
  const days = Number(c.days) > 0 ? Number(c.days) : 1;
  const streak = Number(c.streak) > 0 ? Number(c.streak) : 1;
  say(companionGreeting(days, streak), 4800);
  try {
    if (window.pet && typeof window.pet.markGreeted === 'function') {
      const r = window.pet.markGreeted();
      if (r && typeof r.then === 'function') {
        r.then((res) => { if (res && typeof res === 'object') S.companion = Object.assign({}, S.companion, res); }).catch(() => {});
      } else if (r && typeof r === 'object') {
        S.companion = Object.assign({}, S.companion, r);
      }
    }
  } catch (e) { /* 问候登记失败不影响互动 */ }
  return true;
}
