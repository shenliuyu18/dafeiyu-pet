/*
 * 节日自动祝福：当天首次启动时播放节日主题动作，并说一句祝福语（每天一次）。
 * 日期判断在主进程（festival.go）；这里只负责挑动作、出三语文案与触发。
 */

const FESTIVALS = {
  newyear: {
    actions: ['放烟花', '放孔明灯'],
    zh: '元旦快乐～新的一年也要一起加油哦！',
    en: 'Happy New Year~ Let us make the new year wonderful together!',
    ja: 'あけましておめでとう～今年も一緒に頑張ろうね！',
  },
  springfestival: {
    actions: ['放烟花', '舞狮头', '收红包', '吃饺子'],
    zh: '新春快乐，恭喜发财～红包拿来！',
    en: 'Happy Spring Festival! Wishing you a prosperous new year~',
    ja: '旧正月おめでとう！今年もよい一年になりますように～',
  },
  midautumn: {
    actions: ['中秋赏月吃月饼', '放孔明灯'],
    zh: '中秋快乐～一起赏月吃月饼吧！',
    en: 'Happy Mid-Autumn~ Let us watch the moon and share mooncakes!',
    ja: '中秋節おめでとう～一緒にお月見と月餅を楽しもう！',
  },
  national: {
    actions: ['放烟花'],
    zh: '国庆快乐～放假也要好好休息哦！',
    en: 'Happy National Day~ Enjoy the holiday and rest well!',
    ja: '国慶節おめでとう～休みの日はゆっくり休んでね！',
  },
  christmas: {
    actions: ['装点圣诞树', '拆礼物'],
    zh: '圣诞快乐～一起装点圣诞树吧！',
    en: 'Merry Christmas~ Let us decorate the tree together!',
    ja: 'メリークリスマス～一緒にツリーを飾ろう！',
  },
  newyeareve: {
    actions: ['放烟花'],
    zh: '跨年啦～明年也要一直在一起哦！',
    en: 'New Year is coming~ Stay together with me next year too!',
    ja: '大晦日だね～来年もずっと一緒にいようね！',
  },
};

function festivalBlessing(key) {
  const f = FESTIVALS[key];
  if (!f) return '';
  return f[S.lang] || f.zh;
}

// 当前形象可用的节日动作（取第一个可用的；形象包没有同名动作则返回空）
function festivalAction(key) {
  const f = FESTIVALS[key];
  if (!f || typeof usable !== 'function') return '';
  const list = usable(f.actions || []);
  return list.length ? list[0] : '';
}

// 当天首次启动时庆祝一次；多开按槽位错开，避免同一时刻集体播放动作。
async function maybeFestivalCelebrate() {
  if (!hasApi || !api.festivalStatus) return;
  let st;
  try { st = await api.festivalStatus(); } catch (e) { return; }
  if (!st || !st.key || st.celebratedToday) return;
  const key = st.key;
  const slot = (S.instance && S.instance.slot) || 1;
  const delay = 1800 + Math.max(0, slot - 1) * 700;
  setTimeout(() => {
    const line = festivalBlessing(key);
    if (S.pomoRunning) {
      // 专注中不打扰节奏，只冒一句祝福
      if (line) say(line, 6000);
    } else {
      const action = festivalAction(key);
      if (action) playAction(action);
      else playHappy();
      if (line) say(line, 6000);
    }
    try { if (api.markFestival) api.markFestival(); } catch (e) { /* 记录失败不影响 */ }
  }, delay);
}
