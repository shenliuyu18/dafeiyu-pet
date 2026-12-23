'use strict';

// macOS / Linux Wails 构建：按平台准备前端资源 → 临时改写 wails.json 产物名 →
// `wails build`（支持 universal / Lite / 更新公钥注入）→ 恢复 wails.json。
// 用法：
//   node tools/wails-build-platform.js --platform=mac|linux [--arch=universal|amd64] [--lite]
// 环境变量：
//   UPDATE_SIGNING_PUBKEY  发布构建注入的 Ed25519 公钥（base64）；开发构建可缺省
//   WAILS_BIN              指定 wails 可执行文件路径（默认取 PATH 中的 wails）

const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const root = path.join(__dirname, '..');
const wailsDir = path.join(root, 'wails');
const pkg = require(path.join(root, 'package.json'));
const version = pkg.version;
const arg = (name) => {
  const hit = process.argv.find((a) => a.startsWith(name + '='));
  return hit ? hit.slice(name.length + 1) : '';
};
const platform = arg('--platform') || (process.platform === 'darwin' ? 'mac' : 'linux');
if (!['mac', 'linux'].includes(platform)) {
  console.error(`[wails-platform] 不支持的平台: ${platform}（可用 mac | linux）`);
  process.exit(1);
}
const arch = arg('--arch') || (platform === 'mac' ? 'universal' : 'amd64');
const lite = process.argv.includes('--lite');
const outputName = lite ? 'dafeiyu-pet-lite' : 'dafeiyu-pet';
const productName = lite ? '大肥鱼桌宠 Lite' : '大肥鱼桌宠';

const numericVersion = (() => {
  const parts = String(version).split('-')[0].split('.').map((x) => parseInt(x, 10) || 0);
  while (parts.length < 4) parts.push(0);
  return parts.slice(0, 4).join('.');
})();

// 1) 同步 Go 版本（与 tools/wails-build.js 一致）
let mainGo = fs.readFileSync(path.join(wailsDir, 'main.go'), 'utf8');
mainGo = mainGo.replace(/var Version = "[^"]*"/, `var Version = "${version}"`);
fs.writeFileSync(path.join(wailsDir, 'main.go'), mainGo);

// 2) 生成前端资源（按平台过滤素材；lite 使用 assets-lite 并在 mac 上要求 anims-mac 清单）
const prepArgs = [path.join(root, 'tools', 'wails-prepare.js'), `--platform=${platform}`];
if (lite) prepArgs.push('--lite');
const prep = spawnSync(process.execPath, prepArgs, { stdio: 'inherit', cwd: root });
if (prep.status !== 0) {
  console.error('[wails-platform] 生成前端资源失败');
  process.exit(1);
}

// 3) 临时切换 wails.json 的产物名/产品名；构建结束（无论成败）恢复
const cfgPath = path.join(wailsDir, 'wails.json');
const originalCfg = fs.readFileSync(cfgPath, 'utf8');
const cfg = JSON.parse(originalCfg);
cfg.name = outputName;
cfg.outputfilename = outputName;
cfg.info = cfg.info || {};
cfg.info.productName = productName;
cfg.info.productVersion = numericVersion;
cfg.info.comments = lite ? 'Wails Lite 版（素材压缩）' : 'Wails 版';
fs.writeFileSync(cfgPath, JSON.stringify(cfg, null, 2));

function restoreConfig() {
  fs.writeFileSync(cfgPath, originalCfg);
}

try {
  const buildArgs = ['build'];
  if (platform === 'mac') {
    const target = arch === 'universal' ? 'darwin/universal' : 'darwin/amd64';
    buildArgs.push('-platform', target);
  } else {
    buildArgs.push('-platform', 'linux/amd64', '-tags', 'webkit2_41');
  }
  buildArgs.push('-clean');
  const ldParts = [];
  if (lite) ldParts.push('-X main.Variant=lite');
  const updatePubKey = (process.env.UPDATE_SIGNING_PUBKEY || '').trim();
  if (updatePubKey) ldParts.push(`-X main.updateSigningPubKey=${updatePubKey}`);
  if (ldParts.length) buildArgs.push('-ldflags', ldParts.join(' '));

  const cli = process.env.WAILS_BIN || 'wails';
  console.log(`[wails-platform] ${platform}/${arch} · ${productName} · ${version} · lite=${lite}`);
  const env = {
    ...process.env,
    GOFLAGS: process.env.GOFLAGS || '-trimpath -buildvcs=false',
  };
  const build = spawnSync(cli, buildArgs, { stdio: 'inherit', cwd: wailsDir, env });
  if (build.error) {
    console.error(`[wails-platform] 无法启动 ${cli}: ${build.error.message}`);
    process.exit(1);
  }
  if (build.status !== 0) {
    console.error(`[wails-platform] wails build 失败（退出码 ${build.status}）`);
    process.exit(1);
  }
} finally {
  restoreConfig();
}
