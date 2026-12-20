[**中文**](README.md) | [English](README.en.md) | [日本語](README.ja.md)

<div align="center">
  <img src="assets/logo.png" width="120" alt="大肥鱼桌宠">
  <h1>大肥鱼桌宠</h1>
  <p><strong>会吃白饭、会摸鱼、会记账的 Windows 桌面伙伴。</strong></p>
  <p>
    <a href="https://github.com/shenliuyu18/dafeiyu-pet/releases">下载</a> ·
    <a href="https://shenliuyu18.github.io/dafeiyu-pet/">官网</a> ·
    <a href="CHANGELOG.md">更新日志</a> ·
    <a href="https://github.com/shenliuyu18/dafeiyu-pet/issues">问题反馈</a>
  </p>
  <p>
    <img src="https://img.shields.io/github/v/release/shenliuyu18/dafeiyu-pet" alt="最新版本">
    <img src="https://img.shields.io/github/actions/workflow/status/shenliuyu18/dafeiyu-pet/ci.yml?branch=main" alt="CI">
    <img src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-blue" alt="平台">
    <img src="https://img.shields.io/badge/code%20license-MIT-green" alt="代码许可 MIT">
  </p>
</div>

---

一只在桌面上到处游的「蓝色大肥鱼」小桌宠。她会朝你的鼠标倾身、被你拖着甩来甩去、饿了会蔫、闲下来会碎碎念，还会记账：**她吃掉的白饭，就是你在各家 AI 平台账户里的余额。**

## 功能特性

- **106 个逐帧动作**：待机、吃白饭、写代码、玩魔方、放烟花、中秋赏月、装点圣诞树……
- **9 个可选形象**：大肥鱼（内置）、GPT娘v1、GPT娘v2，以及 Claude、Gemini、GLM、Grok、Kimi、Qwen 六个 AI 娘；另有「大肥鱼 plus」扩充包（167 个动作并入大肥鱼，动作池扩充到 268 个，不额外占用形象位）。
- **144 张表情包**：经典梗图 + 蓝色大肥鱼档案馆精选 + dsh-meme 图库 + DSniang1，逐张配文。
- **形象商店**：8 个可下载形象 + 大肥鱼 plus 扩充包，支持在线下载、本地 zip 导入与随时卸载；下载自动探测直连与镜像速度、选择最快线路，失败自动切换。素材包由 [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) 提供。
- **白饭账本**：查询 DeepSeek / Kimi / SiliconFlow / OpenAI / Claude 的余额或消费（见下文）。
- **番茄钟 / 自定义互动文字 / 全屏避让 / 开机自启 / 多开**：重复启动可再养一只（最多 16 只），每只形象、位置与番茄钟独立，语言与账本等设置共享。
- **陪伴天数**：记下第一次相遇的日期，显示「我们一起的第 N 天」，节日当天还会自动送祝福。
- **中 / 英 / 日三语**：界面、右键菜单、435 条角色台词与梗图配文均可切换，跟随设置即时生效。
- **完整版与 Lite 版**：功能一致，素材规格不同，可同时安装、同时运行。

技术栈为 **Wails v2 + 系统 WebView2**：不打包 Chromium，素材与数据都留在本机。程序代码以 MIT 开源（素材许可见文末）。

> **平台现状**：正式版（`main`，当前 1.5.6）为 Windows 10/11 x64。macOS / Linux 跨平台在 `feat/cross-platform-1.6.0` 分支开发中，尚未进入正式版；方案见 [docs/1.6.0-跨平台方案.md](docs/1.6.0-跨平台方案.md)，素材仓库已备好 macOS 用的 HEVC 透明素材包。

## 下载安装

到 [Releases](https://github.com/shenliuyu18/dafeiyu-pet/releases) 下载安装包（Windows 10/11 x64，双击安装，可自选目录，自动创建桌面 / 开始菜单快捷方式）。安装程序与应用首次启动均跟随系统语言（中文 / English / 日本語，中文、日语之外的系统默认英语）。

| 版本 | 文件 | 体积 | 说明 |
| --- | --- | --- | --- |
| 完整版 | `dafeiyu-pet-1.5.6-setup.exe` | 96.7 MiB | 高画质内置素材；可下载形象包使用 640×360 CRF 32 |
| Lite 版 | `dafeiyu-pet-lite-1.5.6-setup.exe` | 42.7 MiB | 内置素材压缩；可下载形象包自动选择 480×270 |

备用下载（同步可能延迟）：
[蓝奏云网盘](https://wwaql.lanzouu.com/b01i5xmkri)（密码 **5meo**）;
[夸克网盘](https://pan.quark.cn/s/5014da1a2a54)

### 完整版还是 Lite？

| | 完整版 | Lite 版 |
| --- | --- | --- |
| 内置动画 | 106 个 640×360 原始 VP9-alpha WebM | 480×270 VP9-alpha 压缩 |
| 可下载形象包 | 640×360 VP9，CRF 32 + sharpness 2 | 480×270 VP9，CRF 42（自动选择） |
| 表情立绘 / 表情包 | 原始图片 | 压缩 WebP |
| 音效 / 字体 / 敏感词库 / 梗图 | 保留 | 保留 |
| 功能 | 完全一致 | 完全一致 |

形象包不随安装包分发，首次使用时按需下载。两版使用独立安装目录（`%LOCALAPPDATA%\Programs\大肥鱼桌宠` / `大肥鱼桌宠 Lite`）、状态目录与单实例，可以同时安装、同时运行，互不影响。

### 安装提示

- **缺少 WebView2**：安装器会自动下载并安装（需要联网）。
- **SmartScreen 提示「未知发布者」**：安装包未做代码签名，点「更多信息」→「仍要运行」即可。
- **从 Electron 旧版（1.3.0 及更早）升级**：请先在「Windows 设置 → 应用」卸载旧版，再安装新版。1.4.0 起不再提供 Electron 版本，仓库与本机都不再包含 Electron 代码和运行时。

## 使用说明

### 互动

| 操作 | 效果 |
| --- | --- |
| 拖拽 | 放到桌面任意位置，播放「被鼠标拖拽悬空」动画 |
| 单击 | 摸一下：随机播点击回应动画，冒一句台词并配表情包，心情 +1 |
| 双击 | 喂一碗白饭（吃白饭 / 吃 Token / 大口吃零食） |
| 右键 | 菜单：喂白饭 / 选个动作… / 番茄钟 / 白饭账本 / 状态 / 睡觉 / 设置 / 躲起来 / 退出 |
| 鼠标靠近 | 朝光标方向轻轻倾身；偶尔好奇地游过来 |
| 放置不管 | 约 100 秒后开始打瞌睡；闲下来按设定间隔自己找乐子 |
| 选个动作 | 从当前形象的动作里点播节目，点 ☆ 可置顶（每个形象最多 10 个，按形象分别保存） |

闲时小节目按权重抽取：小动作、玩耍、吃什么、时节等，另有 25% 概率变成「碎碎念」。饱食度随时间缓慢下降，低于 32 时她会变蔫、游得更慢；喂饭回满并提升心情。番茄钟开始后她会游到屏幕角落挂倒计时牌安静陪你，时间到游回中央提醒休息。

### 形象

设置 → 形象与音效里可以随时切换、下载或卸载形象，切换后立即生效并记住选择。

| 形象 | 类型 | 内容 |
| --- | --- | --- |
| 大肥鱼 | 逐帧动画 | 106 个 640×360 VP9-alpha 透明 WebM（默认，内置） |
| 大肥鱼 plus | 扩充包 | 167 个动作并入大肥鱼，动作池 106 → 268，不额外占用形象位 |
| GPT娘v1 | 图集动画 | 73 帧透明图集，支持待机、奔跑、挥手、工作、等待、庆祝与 16 方向视线 |
| GPT娘v2 | 逐帧动画 | 92 个动作，按需下载 |
| Claude / Gemini / GLM / Grok / Kimi / Qwen | 逐帧动画 | 各自 92~166 个动作，按需下载；各有独立人设台词 |

非大肥鱼形象使用各自 AI 娘人设的互动文案，不带白饭梗和表情包，账本显示为「用量账本」。

### 白饭账本

右键菜单或托盘打开。在设置里选择一个 AI 平台并配置它的 API Key，账本会显示该账户的「可用余额 / 赠送余额 / 充值余额」（OpenAI / Claude 显示本月消费、近 7 天与今日费用）。

- **API 平台**：DeepSeek、Kimi、SiliconFlow、OpenAI、Claude。Kimi / SiliconFlow 在国内站鉴权失败时会自动改查国际站并切换币种；OpenAI / Claude 需要 Admin Key，OpenAI 只统计 API 费用，不含 ChatGPT 订阅。
- **环境变量**：没有在界面里填 Key 时，也会读取 `DEEPSEEK_API_KEY` / `MOONSHOT_API_KEY` / `SILICONFLOW_API_KEY` / `OPENAI_ADMIN_KEY` / `ANTHROPIC_ADMIN_KEY`。
- **Key 安全**：API Key 用 Windows DPAPI 加密后保存在本机状态文件里，只有当前 Windows 账户能解密；查询时只发送给对应平台的官方接口。请勿在共用电脑上填写，风险自负。

**白饭梗小词典**：白饭 = 偷吃你的 Token；剩饭 = 缓存；外包摸鱼 = 调别的 Agent 干活；到点下班吃饭 = 推理完成。

### 设置

设置按 8 个页面分类，修改后立即生效并持久化：形象与音效（形象商店、导入/卸载、音效、点击表情播放顺序）、尺寸与字体（0.6×–1.6× 缩放、内置/自定义字体）、待机与自动动作（待机位置、全屏自动隐藏、自动动作间隔）、番茄钟（5–120 分钟）、白饭账本（开关、来源、API Key）、启动与更新（开机自启、休眠唤醒自检、一起启动的应用、自动更新）、自定义互动文字（最多 20 行 × 40 字，离线敏感词检查）、关于（语言、版本、诊断包导出、素材许可）。

### 数据存放

`%APPDATA%\dafeiyu-desktop-pet\dafeiyu-state.json`（Lite 版为 `%APPDATA%\dafeiyu-desktop-pet-lite`）保存饱食度、心情、位置与各项设置，以及可选的 API Key（DPAPI 加密）。下载的形象包解压在 `characters/` 子目录，卸载时直接删除对应目录。彻底卸载：在「Windows 设置 → 应用」卸载后，再删除上述数据目录即可清除设置和 Key。

### 形象包与自制

- 商店目录由 [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) 提供（9 个可下载包和封面），目录与 zip 都存在 GitHub。
- 自制包：按 [docs/形象包制作标准.md](docs/形象包制作标准.md) 准备 `manifest.json` 与动画文件，用 `python tools/character-pack/validate.py <目录或zip>` 校验，再用 `make_pack.py` 打包；应用内「导入形象包」会再次校验 id、路径、文件与槽位引用。
- 给大肥鱼加自己的动作：照 [docs/桌面宠物10秒动作提示词.md](docs/桌面宠物10秒动作提示词.md) 的模板生成动画，跑 `tools/pipeline/make-anim.sh <视频> <动作名>` 完成抠绿、归一化与编码，再把动作名加进 `renderer/pet.js` 的对应动画池（带文字的动作同时加进 `NO_MIRROR`）。

## 常见问题

**打不开或只显示白屏？** 先确认系统已安装 Microsoft Edge WebView2 Runtime。安装包会自动下载安装；也可以从微软官网手动安装后重启桌宠。

**形象包下载很慢或失败？** 应用会自动在直连与多个镜像之间选最快线路；如果都不通，可以稍后重试，或从 [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) 手动下载 zip 后从商店「导入形象包」。

**Windows 10 上整个桌面变模糊了？** 1.4.8 已修复。万一你的机器出现了黑底，**右键托盘图标 → 取消「修复 Win10 背景发虚」**即可退回旧行为（也可以在状态文件里把 `"blurFix"` 改成 `false`）。

**全屏看视频时她还在？** 设置 → 待机与自动动作 → 全屏视频 / 游戏，确认已开启。普通窗口和最大化窗口不会触发隐藏。

**自定义文字保存不了？** 保存时会用离线敏感词库检查，含敏感词的行会被拦截；每行最多 40 字，最多 20 行。

**检查更新失败？** GitHub 访问不稳定时可以稍后重试，或直接从 Releases 手动下载安装包覆盖安装，设置会保留。

## 开发 / 构建

前置：Node.js、Go 1.26（见 `wails/go.mod`）、Wails CLI v2（与 `go.mod` 中的 Wails v2.17.2 对齐）、NSIS 3.x（打安装包）、WebView2。项目没有 npm 运行时依赖，构建脚本只使用 Node 内置模块，并会自动把本机用户目录里的 Go / Wails / NSIS 工具链加入 PATH。

```bash
npm run build              # 完整版 → dist/dafeiyu-pet-<版本>-setup.exe
npm run build:lite         # Lite 版（自动生成压缩素材）→ dist/dafeiyu-pet-lite-<版本>-setup.exe
npm run packs:lite         # 为素材仓库生成 Lite 形象包 → characters-build/lite/
npm run dist-install       # 构建完整版、静默安装到本机并启动
npm run test:frontend      # 前端纯逻辑单元测试（node:test，无额外依赖）
npm run typecheck          # 前端类型检查
npm run perf:check         # 隔离启动并采样启动/内存/CPU/落盘预算 → perf-report.json
```

日常调试也可以直接进入 `wails/` 运行 `wails dev`；`--isolated` 使用独立状态目录与单实例，可与已安装版本同时运行，不改动正式设置。

GitHub Actions（`.github/workflows/`：`ci.yml`、`codeql.yml`、`perf.yml`、`release.yml`）：push / PR 跑版本号一致性检查、脚本语法、gofmt、`go vet`、`go test` 与编译校验；打 `v*` tag 自动构建完整版与 Lite 版、生成 `SHA256SUMS.txt` 并创建 Release（tag 须与 `package.json` 版本一致，否则直接失败；带 `-` 的 tag 自动标记为预发布）。更新包强制校验 SHA256 与 Ed25519 签名（仓库 Secrets `UPDATE_SIGNING_KEY` / `UPDATE_SIGNING_PUBKEY`，用 `node tools/update-keys.js` 生成），验签失败拒绝更新。

## 项目结构

```
wails/                    Wails v2 + Go 后端（唯一实现）：窗口/透明/点击穿透、托盘、
                          形象包下载校验、账本查询、状态持久化、自动更新等
renderer/                 两版共用的前端 DOM/CSS/JS（移动引擎、动画状态机、菜单、账本、商店）
assets/                   内置素材：106 个 VP9-alpha 动画、表情包、音效、字体、敏感词库、图标
tools/                    构建与素材流水线（wails-prepare / wails-build、Lite 压缩、
                          形象包打包与校验、动作抠绿编码等）
tests/                    前端纯逻辑单元测试
web/                      官网静态页（部署到 GitHub Pages）
docs/                     形象包制作标准、动作提示词库、跨平台方案、本地化说明
.github/workflows/        CI / CodeQL / 性能 / 发布
```

实现要点：透明置顶窗口铺满工作区、角色在窗口内用 CSS `transform` 游动，动态 Region 实现点击穿透与全屏避让；完整版内置素材以 store-only `assets.zip` 原字节打包，Wails 虚拟文件系统支持视频 Range 请求。

## 更新日志

见 [CHANGELOG.md](CHANGELOG.md)（中 / 英 / 日三语）。

## 许可证

本仓库的程序代码（Go、JavaScript、HTML/CSS 与构建脚本）以 [MIT](LICENSE) 许可开源。角色动画、立绘、表情包、字体与音效等素材不在 MIT 许可范围内，按各自来源的许可使用与再分发；其中相当一部分仅限非商业使用，商业使用需另行取得权利人许可。

### 素材来源与许可

- **大肥鱼 plus、GPT娘v2 / Claude / Gemini / GLM / Grok / Kimi / Qwen 动作包**：动画转码自 [hunmer/aboutme-pets](https://github.com/hunmer/aboutme-pets)。dsh 系列素材禁止商用，公开二创须署名上游仓库；其余角色包基础立绘来自 [lokicorvus/crosspet](https://github.com/lokicorvus/crosspet)，按 [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/) 署名、非商业、相同方式共享。转码包在 [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) 以相同条件提供。
- **内置 106 个大肥鱼动作、经典表情、字体、光标与通知图标**：来自 [PC2005-cloud/dsh-pet](https://github.com/PC2005-cloud/dsh-pet)（MIT，见 [THIRD-PARTY-dsh-pet-LICENSE.txt](THIRD-PARTY-dsh-pet-LICENSE.txt)）；随机小节目权重、余额分档、`NO_MIRROR` 约定参考其配置，`tools/pipeline/` 与 `docs/` 来自其素材生产线。本程序实现完全独立。
- **成功 / 失败提示音**：来自 [QCYTSN/dsh-dafeiyu](https://github.com/QCYTSN/dsh-dafeiyu)（MIT）。
- **DSniang1 表情与鲸鱼音效**：来自 [louke6572/dsh-whale-widget-plus](https://github.com/louke6572/dsh-whale-widget-plus)（MIT，见 [THIRD-PARTY-dsh-whale-widget-plus-LICENSE.txt](THIRD-PARTY-dsh-whale-widget-plus-LICENSE.txt)）。
- **应用图标**（早期大肥鱼v6 立绘）：来自 [MeteorNOX/DeepSeek-Balance-Whale-Widget](https://github.com/MeteorNOX/DeepSeek-Balance-Whale-Widget)（MIT，见 [THIRD-PARTY-DeepSeek-Balance-Whale-Widget-LICENSE.txt](THIRD-PARTY-DeepSeek-Balance-Whale-Widget-LICENSE.txt)）。
- **GPT娘v1**：语录来自 [T7moris/GPT-Niang](https://github.com/T7moris/GPT-Niang)（MIT，见 [THIRD-PARTY-GPT-Niang-LICENSE.txt](THIRD-PARTY-GPT-Niang-LICENSE.txt)）；73 帧透明图集来自 [weit0529/gpt-pet](https://github.com/weit0529/gpt-pet)（MIT，见 [THIRD-PARTY-gpt-pet-LICENSE.txt](THIRD-PARTY-gpt-pet-LICENSE.txt)）。
- **档案馆精选表情**：来自 [EDMOK/blue-fish-archive](https://github.com/EDMOK/blue-fish-archive) / [fisharchive.cc](https://fisharchive.cc/)，角色二次设计依 CC BY-NC-SA 4.0，单张表情权利归各自创作者；仅非商业使用并保留出处，详见 [THIRD-PARTY-blue-fish-archive-NOTICE.txt](THIRD-PARTY-blue-fish-archive-NOTICE.txt)。
- **dsh-meme 大肥鱼图库**：来自 [yyh-001/dsh-meme](https://github.com/yyh-001/dsh-meme) 与 [yyh-001/dsh-meme-packs](https://github.com/yyh-001/dsh-meme-packs)；personal 图库商业使用或再分发前需取得权利人许可，pack-mvc2p5cv 为 CC BY-NC-SA 4.0，详见 [THIRD-PARTY-dsh-meme-NOTICE.txt](THIRD-PARTY-dsh-meme-NOTICE.txt)。
- **敏感词库**：来自 [Konsheng/Sensitive-lexicon](https://github.com/Konsheng/Sensitive-lexicon)（MIT，见 [THIRD-PARTY-Sensitive-lexicon-LICENSE.txt](THIRD-PARTY-Sensitive-lexicon-LICENSE.txt)），在本机离线匹配，选用清单见 `assets/sensitive/SOURCES.txt`。
