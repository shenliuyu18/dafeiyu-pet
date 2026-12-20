[中文](README.md) | **English** | [日本語](README.ja.md)

<div align="center">
  <img src="assets/logo.png" width="120" alt="大肥鱼桌宠 (Dafeiyu Desktop Pet)">
  <h1>大肥鱼桌宠 (Dafeiyu Desktop Pet)</h1>
  <p><strong>A Windows desktop companion who eats plain rice, slacks off, and keeps the books.</strong></p>
  <p>
    <a href="https://github.com/shenliuyu18/dafeiyu-pet/releases">Download</a> ·
    <a href="https://shenliuyu18.github.io/dafeiyu-pet/">Website</a> ·
    <a href="CHANGELOG.en.md">Changelog</a> ·
    <a href="https://github.com/shenliuyu18/dafeiyu-pet/issues">Report an issue</a>
  </p>
  <p>
    <img src="https://img.shields.io/github/v/release/shenliuyu18/dafeiyu-pet" alt="Latest release">
    <img src="https://img.shields.io/github/actions/workflow/status/shenliuyu18/dafeiyu-pet/ci.yml?branch=main" alt="CI">
    <img src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-blue" alt="Platform">
    <img src="https://img.shields.io/badge/code%20license-MIT-green" alt="Code license: MIT">
  </p>
</div>

---

A little "big blue fat fish" desktop pet who swims all over your desktop. She leans toward your cursor, gets flung around when you drag her, wilts when she's hungry, mutters to herself when she's idle — and she keeps the books: **the plain rice she eats is the balance in your AI platform accounts.**

## Features

- **106 frame-by-frame animations**: idling, eating plain rice, writing code, solving a Rubik's cube, setting off fireworks, gazing at the Mid-Autumn moon, decorating the Christmas tree…
- **9 selectable characters**: 大肥鱼 (built in), GPT娘v1, GPT娘v2, plus six AI girls — Claude, Gemini, GLM, Grok, Kimi and Qwen. There's also the "大肥鱼 plus" expansion pack (167 animations folded into 大肥鱼, growing her pool to 268 without taking up an extra character slot).
- **144 memes**: classic meme images + picks from the 蓝色大肥鱼档案馆 (Blue Big Fat Fish Archive) + the dsh-meme library + DSniang1, each with its own caption.
- **Character store**: 8 downloadable characters + the 大肥鱼 plus expansion pack, with online downloads, local zip import and uninstalling whenever you like. Downloads probe direct and mirror speeds, pick the fastest route, and switch automatically if one fails. Packs are provided by [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets).
- **Rice ledger**: check balances or spending on DeepSeek / Kimi / SiliconFlow / OpenAI / Claude (see below).
- **Pomodoro / custom interaction text / fullscreen avoidance / autostart / multiple pets**: launching the app again raises another pet (up to 16), each with its own character, position and Pomodoro timer, while language, ledger and other settings are shared.
- **Days together**: she remembers the day you first met and shows "Day N together", and sends her greetings automatically on holidays.
- **Chinese / English / Japanese**: the interface, right-click menu, 435 character lines and meme captions all switch with the setting, effective immediately.
- **Full and Lite editions**: identical features, different asset quality; they can be installed and run side by side.

Built with **Wails v2 + the system WebView2**: no bundled Chromium, and assets and data stay on your machine. The program code is open source under MIT (for asset licenses, see the end of this document).

> **Platform status**: the release version (`main`, currently 1.5.6) is for Windows 10/11 x64. macOS / Linux support is in development on the `feat/cross-platform-1.6.0` branch and hasn't reached a release yet; see the plan in [docs/1.6.0-跨平台方案.md](docs/1.6.0-跨平台方案.md). The asset repository already has the HEVC transparent packs macOS will need.

## Download and install

Grab the installer from [Releases](https://github.com/shenliuyu18/dafeiyu-pet/releases) (Windows 10/11 x64; double-click to install, choose your own folder, and desktop / Start menu shortcuts are created for you). Both the installer and the app on first launch follow your system language (中文 / English / 日本語; systems in other languages default to English).

| Edition | File | Size | Notes |
| --- | --- | --- | --- |
| Full | `dafeiyu-pet-1.5.6-setup.exe` | 96.7 MiB | High-quality built-in assets; downloadable character packs use 640×360 CRF 32 |
| Lite | `dafeiyu-pet-lite-1.5.6-setup.exe` | 42.7 MiB | Compressed built-in assets; downloadable character packs automatically use 480×270 |

Mirror downloads (may lag behind):
[Lanzou cloud drive](https://wwaql.lanzouu.com/b01i5xmkri) (password **5meo**);
[Quark cloud drive](https://pan.quark.cn/s/5014da1a2a54)

### Full or Lite?

| | Full | Lite |
| --- | --- | --- |
| Built-in animations | 106 original 640×360 VP9-alpha WebM | 480×270 VP9-alpha, compressed |
| Downloadable character packs | 640×360 VP9, CRF 32 + sharpness 2 | 480×270 VP9, CRF 42 (chosen automatically) |
| Expression art / memes | Original images | Compressed WebP |
| Sound effects / fonts / sensitive-word list / memes | Kept | Kept |
| Features | Identical | Identical |

Character packs aren't shipped with the installer; they're downloaded on demand when first used. The two editions use separate install folders (`%LOCALAPPDATA%\Programs\大肥鱼桌宠` / `大肥鱼桌宠 Lite`), state folders and single-instance locks, so they can be installed and run at the same time without interfering with each other.

### Installation notes

- **Missing WebView2**: the installer downloads and installs it automatically (internet required).
- **SmartScreen says "unknown publisher"**: the installer isn't code-signed; click "More info" → "Run anyway".
- **Upgrading from the old Electron version (1.3.0 and earlier)**: uninstall the old version first under "Windows Settings → Apps", then install the new one. Since 1.4.0 there's no Electron edition anymore, and neither the repository nor your machine contains any Electron code or runtime.

## How to use

### Interactions

| Action | What happens |
| --- | --- |
| Drag | Drop her anywhere on the desktop; she plays her "dangling from the cursor" animation |
| Single click | A pat: a random click-response animation, a spoken line with a meme, mood +1 |
| Double click | Feed her a bowl of plain rice (eating rice / eating tokens / snacking big) |
| Right click | Menu: feed rice / pick an action… / Pomodoro / rice ledger / status / sleep / settings / hide / quit |
| Cursor nearby | She leans gently toward the cursor, and occasionally swims over out of curiosity |
| Left alone | She starts dozing off after about 100 seconds; when idle she entertains herself at the interval you set |
| Pick an action | Request a performance from the current character's animations; tap ☆ to pin favorites (up to 10 per character, saved separately for each) |

Idle antics are drawn by weight — little actions, playing, eating something, seasonal bits and more — with a 25% chance of turning into muttering instead. Her fullness slowly drains over time; below 32 she wilts and swims more slowly, and feeding her refills it and lifts her mood. When a Pomodoro starts she swims to a corner of the screen and holds up a countdown sign to keep you company quietly, then swims back to the center to remind you to take a break when time's up.

### Characters

Under Settings → Character & sound you can switch, download or uninstall characters at any time; switching takes effect immediately and your choice is remembered.

| Character | Type | Contents |
| --- | --- | --- |
| 大肥鱼 | Frame-by-frame animation | 106 transparent 640×360 VP9-alpha WebM (default, built in) |
| 大肥鱼 plus | Expansion pack | 167 animations folded into 大肥鱼, pool 106 → 268, no extra character slot |
| GPT娘v1 | Spritesheet animation | 73-frame transparent spritesheet: idle, running, waving, working, waiting, celebrating, and 16-direction gaze |
| GPT娘v2 | Frame-by-frame animation | 92 animations, downloaded on demand |
| Claude / Gemini / GLM / Grok / Kimi / Qwen | Frame-by-frame animation | 92–166 animations each, downloaded on demand; each with her own persona lines |

Characters other than 大肥鱼 use interaction text written for their own AI-girl personas — no rice jokes, no memes — and their ledger is called the "usage ledger".

### Rice ledger

Open it from the right-click menu or the tray. Pick an AI platform in Settings and enter its API key, and the ledger shows that account's available / granted / topped-up balance (for OpenAI / Claude it shows this month's spending plus the last 7 days and today).

- **API platforms**: DeepSeek, Kimi, SiliconFlow, OpenAI, Claude. If Kimi / SiliconFlow authentication fails on the China site, it automatically checks the international site instead and switches currency; OpenAI / Claude need an Admin Key, and OpenAI only counts API costs, not ChatGPT subscriptions.
- **Environment variables**: if you haven't entered a key in the UI, it also reads `DEEPSEEK_API_KEY` / `MOONSHOT_API_KEY` / `SILICONFLOW_API_KEY` / `OPENAI_ADMIN_KEY` / `ANTHROPIC_ADMIN_KEY`.
- **Key safety**: API keys are encrypted with Windows DPAPI and stored in the local state file, decryptable only by your Windows account; when queried, a key is sent only to that platform's official API. Don't enter keys on a shared computer — at your own risk.

**A tiny glossary of the rice jokes**: plain rice = secretly eating your tokens; leftovers = cache; outsourcing her slacking = making another agent do the work; clocking out for dinner = inference finished.

### Settings

Settings are organized into 8 pages; changes take effect immediately and are saved: Character & sound (character store, import/uninstall, sound effects, click-meme play order), Size & font (0.6×–1.6× scaling, built-in/custom fonts), Idle & auto actions (idle position, auto-hide in fullscreen, auto-action interval), Pomodoro (5–120 minutes), Rice ledger (on/off, source, API key), Startup & updates (autostart, wake-from-sleep self-check, apps to launch together, auto-update), Custom interaction text (up to 20 lines × 40 characters, offline sensitive-word check), and About (language, version, diagnostic bundle export, asset licenses).

### Where data lives

`%APPDATA%\dafeiyu-desktop-pet\dafeiyu-state.json` (Lite: `%APPDATA%\dafeiyu-desktop-pet-lite`) stores fullness, mood, position, all settings, and the optional API key (DPAPI-encrypted). Downloaded character packs are extracted into the `characters/` subfolder; uninstalling one deletes its folder. To remove everything: uninstall under "Windows Settings → Apps", then delete that data folder to clear settings and keys.

### Character packs and DIY

- The store catalog is provided by [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) (9 downloadable packs and their covers); both the catalog and the zips live on GitHub.
- Making your own pack: prepare `manifest.json` and the animation files following [docs/形象包制作标准.md](docs/形象包制作标准.md), validate with `python tools/character-pack/validate.py <folder-or-zip>`, then package with `make_pack.py`; "Import character pack" in the app re-checks the id, paths, files and slot references.
- Adding your own animations to 大肥鱼: generate an animation using the template in [docs/桌面宠物10秒动作提示词.md](docs/桌面宠物10秒动作提示词.md), run `tools/pipeline/make-anim.sh <video> <action-name>` to key out the green screen, normalize and encode it, then add the action name to the matching animation pool in `renderer/pet.js` (actions containing text also go into `NO_MIRROR`).

## FAQ

**It won't open, or only shows a white screen?** First check that the Microsoft Edge WebView2 Runtime is installed. The installer downloads and installs it automatically; you can also install it manually from Microsoft's website and restart the pet.

**Character pack downloads are slow or failing?** The app automatically picks the fastest route among direct connections and several mirrors; if none of them work, try again later, or download the zip manually from [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) and use "Import character pack" in the store.

**Did your whole desktop go blurry on Windows 10?** Fixed in 1.4.8. If your machine shows a black background instead, **right-click the tray icon and uncheck "Fix blurry Win10 background"** to return to the old behavior (you can also set `"blurFix"` to `false` in the state file).

**She's still there while you watch fullscreen video?** Go to Settings → Idle & auto actions → Fullscreen video / games and make sure it's on. Regular and maximized windows don't trigger hiding.

**Custom text won't save?** Saving runs an offline sensitive-word check, and lines containing flagged words are blocked; each line is at most 40 characters, 20 lines max.

**Update check failed?** When GitHub is unreachable, try again later, or download the installer from Releases and install over the top — your settings are kept.

## Development / building

Prerequisites: Node.js, Go 1.26 (see `wails/go.mod`), Wails CLI v2 (aligned with Wails v2.17.2 in `go.mod`), NSIS 3.x (for building installers), and WebView2. The project has no npm runtime dependencies; the build scripts use only Node built-in modules and automatically add the Go / Wails / NSIS toolchains from your user directory to PATH.

```bash
npm run build              # Full edition → dist/dafeiyu-pet-<version>-setup.exe
npm run build:lite         # Lite edition (generates compressed assets) → dist/dafeiyu-pet-lite-<version>-setup.exe
npm run packs:lite         # Generate Lite character packs for the asset repo → characters-build/lite/
npm run dist-install       # Build the Full edition, silently install it locally and launch
npm run test:frontend      # Frontend pure-logic unit tests (node:test, no extra dependencies)
npm run typecheck          # Frontend type checking
npm run perf:check         # Isolated launch; samples startup/memory/CPU/write budgets → perf-report.json
```

For day-to-day debugging you can also run `wails dev` inside `wails/`; `--isolated` uses a separate state folder and single-instance lock, so it can run alongside the installed version without touching your real settings.

GitHub Actions (`.github/workflows/`: `ci.yml`, `codeql.yml`, `perf.yml`, `release.yml`): pushes and PRs run version-consistency checks, script syntax checks, gofmt, `go vet`, `go test` and compile checks; pushing a `v*` tag automatically builds the Full and Lite editions, generates `SHA256SUMS.txt` and creates a Release (the tag must match the version in `package.json` or it fails outright; tags containing `-` are automatically marked as prereleases). Update packages are verified against both SHA256 and an Ed25519 signature (repository secrets `UPDATE_SIGNING_KEY` / `UPDATE_SIGNING_PUBKEY`, generated with `node tools/update-keys.js`); if signature verification fails, the update is refused.

## Project structure

```
wails/                    Wails v2 + Go backend (the only implementation): window/transparency/
                          click-through, tray, character pack download & validation, ledger
                          queries, state persistence, auto-update, etc.
renderer/                 Frontend DOM/CSS/JS shared by both editions (movement engine,
                          animation state machine, menus, ledger, store)
assets/                   Built-in assets: 106 VP9-alpha animations, memes, sound effects,
                          fonts, sensitive-word list, icons
tools/                    Build and asset pipeline (wails-prepare / wails-build, Lite
                          compression, character pack packaging & validation,
                          green-screen keying & encoding for actions, etc.)
tests/                    Frontend pure-logic unit tests
web/                      Official website static pages (deployed to GitHub Pages)
docs/                     Character pack standard, action prompt library, cross-platform
                          plan, localization notes
.github/workflows/        CI / CodeQL / performance / release
```

Implementation highlights: a transparent always-on-top window covers the work area and the character swims inside it via CSS `transform`, with a dynamic Region providing click-through and fullscreen avoidance; the Full edition's built-in assets are packed byte-for-byte into a store-only `assets.zip`, and Wails' virtual filesystem supports video Range requests.

## Changelog

See [CHANGELOG.en.md](CHANGELOG.en.md) (中文 / English / 日本語).

## License

This repository's program code (Go, JavaScript, HTML/CSS and build scripts) is open source under the [MIT](LICENSE) license. Character animations, artwork, memes, fonts, sound effects and other assets are not covered by MIT; they are used and redistributed under their respective sources' licenses, a good portion of them for non-commercial use only — commercial use requires separate permission from the rights holders.

### Asset sources and licenses

- **大肥鱼 plus and the GPT娘v2 / Claude / Gemini / GLM / Grok / Kimi / Qwen action packs**: animations transcoded from [hunmer/aboutme-pets](https://github.com/hunmer/aboutme-pets). The dsh-series assets must not be used commercially, and public derivative works must credit the upstream repository; the base artwork for the other character packs comes from [lokicorvus/crosspet](https://github.com/lokicorvus/crosspet) under [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/) — attribution, non-commercial, share-alike. The transcoded packs are offered in [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) under the same terms.
- **The 106 built-in 大肥鱼 animations, classic memes, fonts, cursor and notification icons**: from [PC2005-cloud/dsh-pet](https://github.com/PC2005-cloud/dsh-pet) (MIT, see [THIRD-PARTY-dsh-pet-LICENSE.txt](THIRD-PARTY-dsh-pet-LICENSE.txt)); the random idle-performance weights, balance tiers and the `NO_MIRROR` convention follow its configuration, and `tools/pipeline/` and `docs/` come from its asset production line. This program's implementation is entirely independent.
- **Success / failure sound effects**: from [QCYTSN/dsh-dafeiyu](https://github.com/QCYTSN/dsh-dafeiyu) (MIT).
- **DSniang1 memes and whale sound effects**: from [louke6572/dsh-whale-widget-plus](https://github.com/louke6572/dsh-whale-widget-plus) (MIT, see [THIRD-PARTY-dsh-whale-widget-plus-LICENSE.txt](THIRD-PARTY-dsh-whale-widget-plus-LICENSE.txt)).
- **App icon** (the early 大肥鱼v6 artwork): from [MeteorNOX/DeepSeek-Balance-Whale-Widget](https://github.com/MeteorNOX/DeepSeek-Balance-Whale-Widget) (MIT, see [THIRD-PARTY-DeepSeek-Balance-Whale-Widget-LICENSE.txt](THIRD-PARTY-DeepSeek-Balance-Whale-Widget-LICENSE.txt)).
- **GPT娘v1**: quotes from [T7moris/GPT-Niang](https://github.com/T7moris/GPT-Niang) (MIT, see [THIRD-PARTY-GPT-Niang-LICENSE.txt](THIRD-PARTY-GPT-Niang-LICENSE.txt)); the 73-frame transparent spritesheet from [weit0529/gpt-pet](https://github.com/weit0529/gpt-pet) (MIT, see [THIRD-PARTY-gpt-pet-LICENSE.txt](THIRD-PARTY-gpt-pet-LICENSE.txt)).
- **Archive-selected memes**: from [EDMOK/blue-fish-archive](https://github.com/EDMOK/blue-fish-archive) / [fisharchive.cc](https://fisharchive.cc/); the character's redesign is under CC BY-NC-SA 4.0 and individual memes belong to their respective creators; non-commercial use only, keep the attribution — see [THIRD-PARTY-blue-fish-archive-NOTICE.txt](THIRD-PARTY-blue-fish-archive-NOTICE.txt).
- **dsh-meme 大肥鱼 image library**: from [yyh-001/dsh-meme](https://github.com/yyh-001/dsh-meme) and [yyh-001/dsh-meme-packs](https://github.com/yyh-001/dsh-meme-packs); commercial use or redistribution of the personal library requires the rights holders' permission, and pack-mvc2p5cv is CC BY-NC-SA 4.0 — see [THIRD-PARTY-dsh-meme-NOTICE.txt](THIRD-PARTY-dsh-meme-NOTICE.txt).
- **Sensitive-word list**: from [Konsheng/Sensitive-lexicon](https://github.com/Konsheng/Sensitive-lexicon) (MIT, see [THIRD-PARTY-Sensitive-lexicon-LICENSE.txt](THIRD-PARTY-Sensitive-lexicon-LICENSE.txt)), matched offline on your machine; the selected lists are in `assets/sensitive/SOURCES.txt`.
