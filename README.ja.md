[中文](README.md) | [English](README.en.md) | **日本語**

<div align="center">
  <img src="assets/logo.png" width="120" alt="大肥鱼桌宠">
  <h1>大肥鱼桌宠</h1>
  <p><strong>白ごはんを食べ、サボり、家計簿までつける Windows デスクトップの相棒。</strong></p>
  <p>
    <a href="https://github.com/shenliuyu18/dafeiyu-pet/releases">ダウンロード</a> ·
    <a href="https://shenliuyu18.github.io/dafeiyu-pet/">公式サイト</a> ·
    <a href="CHANGELOG.ja.md">更新履歴</a> ·
    <a href="https://github.com/shenliuyu18/dafeiyu-pet/issues">不具合報告</a>
  </p>
  <p>
    <img src="https://img.shields.io/github/v/release/shenliuyu18/dafeiyu-pet" alt="最新バージョン">
    <img src="https://img.shields.io/github/actions/workflow/status/shenliuyu18/dafeiyu-pet/ci.yml?branch=main" alt="CI">
    <img src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-blue" alt="プラットフォーム">
    <img src="https://img.shields.io/badge/code%20license-MIT-green" alt="コードライセンス MIT">
  </p>
</div>

---

デスクトップをあちこち泳ぎ回る「青い大肥鱼（大肥魚）」の小さなデスクトップペットです。マウスに向かって身を傾け、掴まれて振り回され、お腹が空くと元気がなくなり、暇になるとぶつぶつ独り言を言い、家計簿までつけます：**彼女が食べた白ごはんは、あなたの各 AI プラットフォーム口座の残高そのものです。**

## 機能

- **106 個のコマ送りアクション**：待機、白ごはんを食べる、コードを書く、ルービックキューブ、花火、中秋の名月鑑賞、クリスマスツリーの飾り付け……
- **9 種類の選択可能なキャラクター**：大肥鱼（内蔵）、GPT娘v1、GPT娘v2、そして Claude、Gemini、GLM、Grok、Kimi、Qwen の 6 体の AI 娘。さらに「大肥鱼 plus」拡張パック（167 個のアクションが大肥鱼に合流し、アクションプールは 268 個に。キャラクター枠は余分に消費しません）もあります。
- **144 枚のミーム画像**：定番ミーム + 青い大肥鱼アーカイブの厳選 + dsh-meme ギャラリー + DSniang1。1 枚ごとにキャプション付きです。
- **キャラクターストア**：ダウンロード可能なキャラクター 8 体 + 大肥鱼 plus 拡張パック。オンラインダウンロード、ローカル zip のインポート、いつでもアンインストールに対応します。ダウンロード時は直結とミラーの速度を自動で測り、最速の回線を選び、失敗したら自動で切り替えます。素材パックは [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) が提供しています。
- **白ごはん家計簿**：DeepSeek / Kimi / SiliconFlow / OpenAI / Claude の残高や利用額を確認できます（後述）。
- **ポモドーロ / カスタムインタラクション文言 / 全画面回避 / 自動起動 / 複数起動**：もう一度起動するともう 1 匹増えます（最大 16 匹）。キャラクター・位置・ポモドーロはそれぞれ独立し、言語や家計簿などの設定は共有されます。
- **一緒にいる日数**：初めて出会った日を覚えていて「一緒にいる N 日目」と表示し、祝日当日には自動でお祝いを送ります。
- **中 / 英 / 日 の 3 言語**：UI、右クリックメニュー、435 条のキャラクターセリフとミームのキャプションを切り替え可能で、設定に追従して即座に反映されます。
- **フル版と Lite 版**：機能は同一で素材の仕様が異なり、同時インストール・同時実行が可能です。

技術スタックは **Wails v2 + システムの WebView2**：Chromium を同梱せず、素材とデータは本機に留まります。プログラムコードは MIT でオープンソース化されています（素材のライセンスは文末参照）。

> **プラットフォームの現状**：正式版（`main`、現在 1.5.6）は Windows 10/11 x64 向けです。macOS / Linux 対応は `feat/cross-platform-1.6.0` ブランチで開発中で、まだ正式版には入っていません。計画は [docs/1.6.0-跨平台方案.md](docs/1.6.0-跨平台方案.md) を参照してください。素材リポジトリには macOS 用の HEVC 透明素材パックがすでに用意されています。

## ダウンロードとインストール

[Releases](https://github.com/shenliuyu18/dafeiyu-pet/releases) からインストーラーをダウンロードしてください（Windows 10/11 x64、ダブルクリックでインストール、インストール先は自由に選択でき、デスクトップ / スタートメニューのショートカットが自動で作成されます）。インストーラーも初回起動時のアプリもシステム言語に従います（中文 / English / 日本語。中国語・日本語以外のシステムでは英語が既定です）。

| バージョン | ファイル | サイズ | 説明 |
| --- | --- | --- | --- |
| フル版 | `dafeiyu-pet-1.5.6-setup.exe` | 96.7 MiB | 高画質の内蔵素材。ダウンロード可能なキャラクターパックは 640×360 CRF 32 |
| Lite 版 | `dafeiyu-pet-lite-1.5.6-setup.exe` | 42.7 MiB | 内蔵素材を圧縮。ダウンロード可能なキャラクターパックは自動で 480×270 を選択 |

代替ダウンロード（同期が遅れる場合があります）：
[蓝奏云网盘](https://wwaql.lanzouu.com/b01i5xmkri)（パスワード **5meo**）；
[夸克网盘](https://pan.quark.cn/s/5014da1a2a54)

### フル版か Lite 版か？

| | フル版 | Lite 版 |
| --- | --- | --- |
| 内蔵アニメーション | 106 個の 640×360 オリジナル VP9-alpha WebM | 480×270 VP9-alpha 圧縮 |
| ダウンロード可能なキャラクターパック | 640×360 VP9、CRF 32 + sharpness 2 | 480×270 VP9、CRF 42（自動選択） |
| 表情イラスト / ミーム | オリジナル画像 | 圧縮 WebP |
| 効果音 / フォント / センシティブワードリスト / ミーム | 保持 | 保持 |
| 機能 | 完全に同一 | 完全に同一 |

キャラクターパックはインストーラーには同梱されず、初めて使うときに必要に応じてダウンロードされます。両バージョンはインストール先（`%LOCALAPPDATA%\Programs\大肥鱼桌宠` / `大肥鱼桌宠 Lite`）、状態フォルダー、シングルインスタンスがそれぞれ独立しているため、同時インストール・同時実行しても干渉しません。

### インストールのヒント

- **WebView2 がない場合**：インストーラーが自動でダウンロードしてインストールします（インターネット接続が必要）。
- **SmartScreen の「不明な発行元」警告**：インストーラーにはコード署名がないため、「詳細情報」→「実行」をクリックしてください。
- **旧 Electron 版（1.3.0 以前）からのアップグレード**：先に「Windows 設定 → アプリ」で旧版をアンインストールしてから新版を入れてください。1.4.0 以降 Electron 版は提供されておらず、リポジトリにも本機にも Electron のコードやランタイムは含まれていません。

## 使い方

### インタラクション

| 操作 | 効果 |
| --- | --- |
| ドラッグ | デスクトップの好きな場所に置けます。「マウスに掴まれて宙吊り」のアニメーションを再生 |
| シングルクリック | なでる：ランダムなクリック応答アニメーション、セリフとミーム付き、機嫌 +1 |
| ダブルクリック | 白ごはんを 1 杯あげる（白ごはん / Token を食べる / おやつを大口で） |
| 右クリック | メニュー：白ごはんをあげる / アクションを選ぶ… / ポモドーロ / 白ごはん家計簿 / 状態 / 眠る / 設定 / 隠れる / 終了 |
| マウスが近づく | カーソルの方向へそっと身を傾け、ときどき好奇心で泳いできます |
| 放っておく | 約 100 秒で居眠りを始めます。暇なときは設定した間隔で自分で楽しみを見つけます |
| アクションを選ぶ | 現在のキャラクターのアクションからリクエスト可能。☆ でピン留めできます（キャラクターごとに最大 10 個、個別に保存） |

暇つぶしの小ネタは重み付き抽選です：小さな動作、遊び、食べ物、季節ものなど。さらに 25% の確率で「ぶつぶつ独り言」になります。満腹度は時間とともに少しずつ減り、32 を下回ると元気がなくなって泳ぎも遅くなります。ごはんをあげると満タンに戻り、機嫌も上がります。ポモドーロが始まると画面の隅に泳いでいってカウントダウンの看板を掲げ、静かに寄り添い、時間が来ると中央に戻って休憩を促します。

### キャラクター

設定 → キャラクターと効果音 でいつでも切り替え・ダウンロード・アンインストールができ、切り替えは即座に反映され、選択は記憶されます。

| キャラクター | 種類 | 内容 |
| --- | --- | --- |
| 大肥鱼 | コマ送りアニメーション | 106 個の 640×360 VP9-alpha 透明 WebM（既定、内蔵） |
| 大肥鱼 plus | 拡張パック | 167 個のアクションが大肥鱼に合流し、プールは 106 → 268。枠は余分に消費しません |
| GPT娘v1 | スプライトシートアニメーション | 73 フレームの透明スプライトシート。待機、走る、手を振る、作業、待つ、祝う、16 方向の視線に対応 |
| GPT娘v2 | コマ送りアニメーション | 92 個のアクション、必要に応じてダウンロード |
| Claude / Gemini / GLM / Grok / Kimi / Qwen | コマ送りアニメーション | 各 92〜166 個のアクション、必要に応じてダウンロード。それぞれ固有の人格セリフあり |

大肥鱼以外のキャラクターは各自の AI 娘人格のインタラクション文言を使い、白ごはんネタやミームはなく、家計簿は「使用量家計簿」と表示されます。

### 白ごはん家計簿

右クリックメニューまたはトレイから開きます。設定で AI プラットフォームを選び API Key を入力すると、その口座の「利用可能残高 / 付与残高 / チャージ残高」が表示されます（OpenAI / Claude は今月の利用額、直近 7 日間と今日の費用）。

- **API プラットフォーム**：DeepSeek、Kimi、SiliconFlow、OpenAI、Claude。Kimi / SiliconFlow は中国サイトで認証に失敗すると自動で国際サイトを照会し、通貨も切り替えます。OpenAI / Claude には Admin Key が必要で、OpenAI は API 費用のみを集計し ChatGPT のサブスクリプションは含みません。
- **環境変数**：UI で Key を入力していない場合は `DEEPSEEK_API_KEY` / `MOONSHOT_API_KEY` / `SILICONFLOW_API_KEY` / `OPENAI_ADMIN_KEY` / `ANTHROPIC_ADMIN_KEY` も読み取ります。
- **Key の安全性**：API Key は Windows DPAPI で暗号化して本機の状態ファイルに保存され、現在の Windows アカウントでしか復号できません。照会時は該当プラットフォームの公式 API にのみ送信されます。共用 PC での入力は避けてください。自己責任です。

**白ごはんネタ小辞典**：白ごはん = あなたの Token をこっそり食べること。残りごはん = キャッシュ。サボりの外注 = 別の Agent に仕事をさせること。定時で帰ってごはん = 推論完了。

### 設定

設定は 8 ページに分類され、変更は即座に反映・保存されます：キャラクターと効果音（キャラクターストア、インポート/アンインストール、効果音、クリックミームの再生順）、サイズとフォント（0.6×〜1.6× の拡大縮小、内蔵/カスタムフォント）、待機と自動アクション（待機位置、全画面時の自動非表示、自動アクション間隔）、ポモドーロ（5〜120 分）、白ごはん家計簿（オン/オフ、ソース、API Key）、起動と更新（自動起動、スリープ復帰時のセルフチェック、一緒に起動するアプリ、自動更新）、カスタムインタラクション文言（最大 20 行 × 40 文字、オフラインのセンシティブワード検査）、情報（言語、バージョン、診断パッケージのエクスポート、素材ライセンス）。

### データの保存場所

`%APPDATA%\dafeiyu-desktop-pet\dafeiyu-state.json`（Lite 版は `%APPDATA%\dafeiyu-desktop-pet-lite`）に満腹度、機嫌、位置、各種設定と、任意の API Key（DPAPI 暗号化）が保存されます。ダウンロードしたキャラクターパックは `characters/` サブフォルダーに展開され、アンインストール時は対応フォルダーを削除します。完全に消すには「Windows 設定 → アプリ」でアンインストールしたうえで、上記のデータフォルダーを削除すれば設定と Key が消えます。

### キャラクターパックと自作

- ストアのカタログは [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) が提供しています（ダウンロード可能なパック 9 個とカバー）。カタログも zip も GitHub にあります。
- 自作パック：[docs/形象包制作标准.md](docs/形象包制作标准.md) に従って `manifest.json` とアニメーションファイルを用意し、`python tools/character-pack/validate.py <フォルダーまたはzip>` で検証してから `make_pack.py` でパッケージングします。アプリ内の「キャラクターパックをインポート」でも id、パス、ファイル、スロット参照が再検証されます。
- 大肥鱼に自作アクションを追加する：[docs/桌面宠物10秒动作提示词.md](docs/桌面宠物10秒动作提示词.md) のテンプレートでアニメーションを生成し、`tools/pipeline/make-anim.sh <動画> <アクション名>` でグリーンスクリーンのキーイング、正規化、エンコードを行い、アクション名を `renderer/pet.js` の対応するアニメーションプールに追加します（文字入りのアクションは `NO_MIRROR` にも追加）。

## よくある質問

**開けない、または白い画面しか出ない？** まず Microsoft Edge WebView2 Runtime がインストールされているか確認してください。インストーラーが自動でダウンロード・インストールしますが、Microsoft の公式サイトから手動で入れてペットを再起動しても構いません。

**キャラクターパックのダウンロードが遅い・失敗する？** アプリは直結と複数のミラーの中から最速の回線を自動で選びます。どれも通らない場合は時間をおいて再試行するか、[dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) から zip を手動でダウンロードし、ストアの「キャラクターパックをインポート」から入れてください。

**Windows 10 でデスクトップ全体がぼやけた？** 1.4.8 で修正済みです。万一黒い背景になってしまったら、**トレイアイコンを右クリック →「Win10 の背景ぼやけを修正」のチェックを外す**と旧来の挙動に戻ります（状態ファイルで `"blurFix"` を `false` にしても同じです）。

**全画面で動画を見ているのに彼女がいる？** 設定 → 待機と自動アクション → 全画面動画 / ゲーム がオンになっているか確認してください。通常のウィンドウや最大化ウィンドウでは非表示になりません。

**カスタム文言が保存できない？** 保存時にオフラインのセンシティブワードリストで検査され、該当する行はブロックされます。1 行最大 40 文字、最大 20 行です。

**更新チェックに失敗する？** GitHub への接続が不安定なときは時間をおいて再試行するか、Releases からインストーラーを直接ダウンロードして上書きインストールしてください。設定は保持されます。

## 開発 / ビルド

前提条件：Node.js、Go 1.26（`wails/go.mod` 参照）、Wails CLI v2（`go.mod` の Wails v2.17.2 に合わせる）、NSIS 3.x（インストーラーのビルド用）、WebView2。プロジェクトに npm のランタイム依存はなく、ビルドスクリプトは Node の組み込みモジュールのみを使い、ユーザーディレクトリ内の Go / Wails / NSIS ツールチェーンを自動で PATH に追加します。

```bash
npm run build              # フル版 → dist/dafeiyu-pet-<バージョン>-setup.exe
npm run build:lite         # Lite 版（圧縮素材を自動生成）→ dist/dafeiyu-pet-lite-<バージョン>-setup.exe
npm run packs:lite         # 素材リポジトリ向け Lite キャラクターパックを生成 → characters-build/lite/
npm run dist-install       # フル版をビルドし、本機にサイレントインストールして起動
npm run test:frontend      # フロントエンドの純ロジック単体テスト（node:test、追加依存なし）
npm run typecheck          # フロントエンドの型チェック
npm run perf:check         # 隔離起動して起動/メモリ/CPU/書き込み予算をサンプリング → perf-report.json
```

日常のデバッグでは `wails/` 内で `wails dev` を実行しても構いません。`--isolated` は独立した状態フォルダーとシングルインスタンスを使うため、インストール済みバージョンと同時に実行でき、本番設定には触れません。

GitHub Actions（`.github/workflows/`：`ci.yml`、`codeql.yml`、`perf.yml`、`release.yml`）：push / PR でバージョン整合性チェック、スクリプト構文、gofmt、`go vet`、`go test`、コンパイル確認を実行します。`v*` タグを打つとフル版と Lite 版を自動でビルドし、`SHA256SUMS.txt` を生成して Release を作成します（タグは `package.json` のバージョンと一致しなければ即座に失敗し、`-` を含むタグは自動でプレリリース扱いになります）。更新パッケージは SHA256 と Ed25519 署名の両方を強制検証し（リポジトリ Secrets の `UPDATE_SIGNING_KEY` / `UPDATE_SIGNING_PUBKEY`、`node tools/update-keys.js` で生成）、署名検証に失敗した更新は拒否されます。

## プロジェクト構成

```
wails/                    Wails v2 + Go バックエンド（唯一の実装）：ウィンドウ/透明化/
                          クリック透過、トレイ、キャラクターパックのダウンロード検証、
                          家計簿照会、状態の永続化、自動更新など
renderer/                 両バージョン共通のフロントエンド DOM/CSS/JS（移動エンジン、
                          アニメーション状態機械、メニュー、家計簿、ストア）
assets/                   内蔵素材：106 個の VP9-alpha アニメーション、ミーム、効果音、
                          フォント、センシティブワードリスト、アイコン
tools/                    ビルドと素材パイプライン（wails-prepare / wails-build、
                          Lite 圧縮、キャラクターパックのパッケージングと検証、
                          アクションのキーイングとエンコードなど）
tests/                    フロントエンドの純ロジック単体テスト
web/                      公式サイトの静的ページ（GitHub Pages にデプロイ）
docs/                     キャラクターパック制作標準、アクションプロンプト集、
                          クロスプラットフォーム計画、ローカライズメモ
.github/workflows/        CI / CodeQL / パフォーマンス / リリース
```

実装のポイント：透明な最前面ウィンドウが作業領域を覆い、キャラクターは CSS `transform` でその中を泳ぎ回ります。動的 Region によってクリック透過と全画面回避を実現しています。フル版の内蔵素材は store-only の `assets.zip` に元のバイト列のままパッケージングされ、Wails の仮想ファイルシステムが動画の Range リクエストに対応しています。

## 更新履歴

[CHANGELOG.ja.md](CHANGELOG.ja.md) を参照してください（中文 / English / 日本語）。

## ライセンス

本リポジトリのプログラムコード（Go、JavaScript、HTML/CSS、ビルドスクリプト）は [MIT](LICENSE) ライセンスでオープンソース化されています。キャラクターアニメーション、イラスト、ミーム、フォント、効果音などの素材は MIT の範囲外で、それぞれの出典のライセンスに従って使用・再配布されます。その相当部分は非商用利用のみで、商用利用には権利者の許可が別途必要です。

### 素材の出典とライセンス

- **大肥鱼 plus、GPT娘v2 / Claude / Gemini / GLM / Grok / Kimi / Qwen のアクションパック**：アニメーションは [hunmer/aboutme-pets](https://github.com/hunmer/aboutme-pets) からトランスコードしたものです。dsh 系素材は商用禁止で、公開の二次創作には上流リポジトリのクレジット表記が必要です。その他のキャラクターパックの基礎イラストは [lokicorvus/crosspet](https://github.com/lokicorvus/crosspet) 由来で、[CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/)（表示・非営利・継承）です。トランスコード済みパックは [dafeiyu-pet-assets](https://github.com/shenliuyu18/dafeiyu-pet-assets) で同じ条件で提供されています。
- **内蔵の 106 個の大肥鱼アクション、定番ミーム、フォント、カーソル、通知アイコン**：[PC2005-cloud/dsh-pet](https://github.com/PC2005-cloud/dsh-pet) 由来（MIT、[THIRD-PARTY-dsh-pet-LICENSE.txt](THIRD-PARTY-dsh-pet-LICENSE.txt) 参照）。ランダムな小ネタの重み、残高の段階分け、`NO_MIRROR` の取り決めはその設定を参考にし、`tools/pipeline/` と `docs/` はその素材生産ライン由来です。本プログラムの実装は完全に独立しています。
- **成功 / 失敗の効果音**：[QCYTSN/dsh-dafeiyu](https://github.com/QCYTSN/dsh-dafeiyu) 由来（MIT）。
- **DSniang1 ミームとクジラの効果音**：[louke6572/dsh-whale-widget-plus](https://github.com/louke6572/dsh-whale-widget-plus) 由来（MIT、[THIRD-PARTY-dsh-whale-widget-plus-LICENSE.txt](THIRD-PARTY-dsh-whale-widget-plus-LICENSE.txt) 参照）。
- **アプリアイコン**（初期の大肥鱼v6 イラスト）：[MeteorNOX/DeepSeek-Balance-Whale-Widget](https://github.com/MeteorNOX/DeepSeek-Balance-Whale-Widget) 由来（MIT、[THIRD-PARTY-DeepSeek-Balance-Whale-Widget-LICENSE.txt](THIRD-PARTY-DeepSeek-Balance-Whale-Widget-LICENSE.txt) 参照）。
- **GPT娘v1**：語録は [T7moris/GPT-Niang](https://github.com/T7moris/GPT-Niang) 由来（MIT、[THIRD-PARTY-GPT-Niang-LICENSE.txt](THIRD-PARTY-GPT-Niang-LICENSE.txt) 参照）。73 フレームの透明スプライトシートは [weit0529/gpt-pet](https://github.com/weit0529/gpt-pet) 由来（MIT、[THIRD-PARTY-gpt-pet-LICENSE.txt](THIRD-PARTY-gpt-pet-LICENSE.txt) 参照）。
- **アーカイブ厳選ミーム**：[EDMOK/blue-fish-archive](https://github.com/EDMOK/blue-fish-archive) / [fisharchive.cc](https://fisharchive.cc/) 由来。キャラクターの再デザインは CC BY-NC-SA 4.0 で、個々のミームの権利は各制作者に帰属します。非商用利用のみで出典を保持してください。詳しくは [THIRD-PARTY-blue-fish-archive-NOTICE.txt](THIRD-PARTY-blue-fish-archive-NOTICE.txt) を参照。
- **dsh-meme 大肥鱼画像ギャラリー**：[yyh-001/dsh-meme](https://github.com/yyh-001/dsh-meme) と [yyh-001/dsh-meme-packs](https://github.com/yyh-001/dsh-meme-packs) 由来。personal ギャラリーの商用利用や再配布には権利者の許可が必要で、pack-mvc2p5cv は CC BY-NC-SA 4.0 です。詳しくは [THIRD-PARTY-dsh-meme-NOTICE.txt](THIRD-PARTY-dsh-meme-NOTICE.txt) を参照。
- **センシティブワードリスト**：[Konsheng/Sensitive-lexicon](https://github.com/Konsheng/Sensitive-lexicon) 由来（MIT、[THIRD-PARTY-Sensitive-lexicon-LICENSE.txt](THIRD-PARTY-Sensitive-lexicon-LICENSE.txt) 参照）。本機でオフライン照合し、採用リストは `assets/sensitive/SOURCES.txt` にあります。
