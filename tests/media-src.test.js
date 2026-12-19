const test = require('node:test');
const assert = require('node:assert/strict');
const { animSrc, needsBlobMedia, transparentName, needsCanvasVideo } = require('../renderer/lib/media-src.js');

const BASE = '../assets/anims/';

test('Windows 内置动画用 .webm', () => {
  assert.equal(
    animSrc({ name: '待机呼吸休闲', animDir: BASE, baseDir: BASE, platform: 'windows', macAlpha: null }),
    '../assets/anims/待机呼吸休闲.webm'
  );
});

test('macOS 有 HEVC 素材时内置动画改用 anims-mac 下的 .mov', () => {
  assert.equal(
    animSrc({ name: '待机呼吸休闲', animDir: BASE, baseDir: BASE, macDir: '../assets/anims-mac/', platform: 'darwin', macAlpha: ['待机呼吸休闲'] }),
    '../assets/anims-mac/待机呼吸休闲.mov'
  );
});

test('macOS 名单里没有的动作仍回落到 .webm', () => {
  assert.equal(
    animSrc({ name: '三球抛接', animDir: BASE, baseDir: BASE, platform: 'darwin', macAlpha: ['待机呼吸休闲'] }),
    '../assets/anims/三球抛接.webm'
  );
});

test('非内置形象（形象包）不受 macOS HEVC 影响', () => {
  assert.equal(
    animSrc({ name: 'idle', animDir: '../characters/my-cat/', baseDir: BASE, file: '../characters/my-cat/a.webm', platform: 'darwin', macAlpha: ['idle'] }),
    '../characters/my-cat/a.webm'
  );
  assert.equal(
    animSrc({ name: '挥手', animDir: '../characters/my-cat/', baseDir: BASE, dir: '../characters/plus/animations/', platform: 'darwin', macAlpha: ['挥手'] }),
    '../characters/plus/animations/挥手.webm'
  );
});

test('macOS 形象包 HEVC .mov 动作走 canvas 呈现', () => {
  const src = animSrc({
    name: '待机', animDir: '../characters/kimi/', baseDir: BASE,
    file: '../characters/kimi/animations/待机.mov', platform: 'darwin', macAlpha: null,
  });
  assert.equal(src, '../characters/kimi/animations/待机.mov');
  assert.equal(needsCanvasVideo('darwin', src), true);
});

test('Linux 需要 blob 兜底，其它平台不需要', () => {
  assert.equal(needsBlobMedia('linux'), true);
  assert.equal(needsBlobMedia('darwin'), false);
  assert.equal(needsBlobMedia('windows'), false);
  assert.equal(needsBlobMedia(''), false);
});

test('macOS 非名单动作回退到名单里的动作', () => {
  assert.equal(transparentName('三球抛接', 'darwin', ['待机呼吸休闲', '东张西望'], ['三球抛接']), '待机呼吸休闲');
});
test('macOS 名单内动作原样返回', () => {
  assert.equal(transparentName('东张西望', 'darwin', ['待机呼吸休闲', '东张西望']), '东张西望');
});
test('其它平台不改动作名', () => {
  assert.equal(transparentName('三球抛接', 'windows', ['x']), '三球抛接');
  assert.equal(transparentName('三球抛接', 'linux', null), '三球抛接');
});
test('macOS 名单为空时不改（旧构建/未生成素材）', () => {
  assert.equal(transparentName('三球抛接', 'darwin', []), '三球抛接');
});

test('macOS 的 .mov 走 canvas 呈现，其它素材/平台不走', () => {
  assert.equal(needsCanvasVideo('darwin', '../assets/anims-mac/待机呼吸休闲.mov'), true);
  assert.equal(needsCanvasVideo('darwin', 'wails://assets/assets/anims-mac/a.mov?v=1'), true);
  assert.equal(needsCanvasVideo('darwin', '../assets/anims/待机呼吸休闲.webm'), false);
  assert.equal(needsCanvasVideo('windows', '../assets/anims-mac/待机呼吸休闲.mov'), false);
  assert.equal(needsCanvasVideo('linux', '../assets/anims-mac/待机呼吸休闲.mov'), false);
  assert.equal(needsCanvasVideo('', '.mov'), false);
  assert.equal(needsCanvasVideo('darwin', ''), false);
});
