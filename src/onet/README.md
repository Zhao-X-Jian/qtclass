# qtgame-onet

连连看单页游戏：8×6 的盘面摆着 48 块水果，两块同图之间若能在两次转弯内走通（可以绕到盘外那一圈），就连上一起消掉。一局五关，图案逐关变多、时间逐关收紧，第 2 关起有冰冻块要多敲一下才解封；失败可重试本关、时间到可看广告复活，进度自动存档（TapTap 上另写一份平台云存档）可续玩。零外部依赖，`src/index.html` 一个文件即整局，浏览器直接打开就能玩。

## 当前状态

| 模块 | 状态 |
|------|------|
| 对局（`src/index.html`） | 可玩：一局五关（12/14/16/18/20 种图案、75/66/58/60/65 秒，第 2 关起 3/4/5/6 块冰冻），两折以内连线、提示 3 次、洗牌 3 次、死锁自动洗牌、3 秒连击加分、末段倒计时提醒（阈值随关卡时长收窄）、合成音效与 BGM（各有开关）、最高分本地保存；失败可「重试本关」（回退进关分数/资源）或「再来一局」，时间到还可看广告复活接着打（每关 1 次）；同一关没过多少次都只能在本关重试，不会退回前关；整局存档续玩（盘面/冰冻/时间/分数/资源全存，TapTap 上同时写平台云存档，下次打开选继续或新开） |
| 广告 | 提示/洗牌耗尽后可看广告各 +1（每局每种最多 2 次）；时间不足 15 秒时可看广告 +15 秒续时（每局最多 2 次）；时间到可看广告复活 30 秒（每关 1 次）。按群里「第三关过不去」的反馈加的，零广告仍可通关。TapTap 包走平台激励视频，官网与本地走 3 秒演示位（照 `qtgame-tycoon` 那套）。广告位已审核通过；`selected_space_id` 属账号数据，从 TapTap 后台读取并注入、不入库；本次迁入不含自动化发布流程。 |
| 站点发布 | 原 qtgame-onet 仓库已部署到 onet.game.quanttide.com。本目录迁入 qtclass 后不带站点部署 workflow，qtclass 打 tag 不会部署此游戏。 |
| TapTap 上架 | App 1140579 的已上线版本和素材仍沿用原账号；原仓库的 TapTap 自动提审 workflow 不在本次迁入范围内。本目录可本地检查素材、生成 H5 包；不会上传、绑定或提审。 |

## 目录结构

```
qtgame-onet/
├── src/index.html              整局游戏（单文件，零外部依赖）
├── scripts/intro.mjs           图标/宣传图/实机截图/实机录屏生成与规格核对
├── scripts/pack-taptap.mjs     打 TapTap H5 包（根下只有一个 qtgame-onet/ 文件夹）
├── tests/playtest.mjs          玩法试玩器：三个水平的机器人打真游戏，出难度与阻力数字
├── docs/intro/                 TapTap 上架素材（规格见该目录 README）
├── package.json                独立测试、素材与打包命令
├── tests/ux.mjs                浏览器交互回归
├── AGENTS.md                   AI 协作约定
└── CHANGELOG.md                变更记录
```

广告位 id 属账号数据，不进仓库：本地打包时用 `TAPTAP_REWARDED_AD_UNIT_ID` 传入。官网构建保持 `ads:false`，本地双击打开为 3 秒演示位。站点与 TapTap 发布流水线仍绑定原独立仓库，本目录未迁入部署 workflow；不要在 qtclass 根仓库打 tag 来发布游戏。

## 本地运行

```bash
python3 -m http.server 8080 --directory src
# Windows 上没有 python3 时用：python -m http.server 8080 --directory src
# 打开 http://127.0.0.1:8080/

npm run playtest        # 玩法试玩器：三个水平的机器人打真游戏，详见 tests/README.md
```

## 发布边界

本目录在 qtclass 中没有站点部署或 TapTap 提审 workflow。发布需要另行配置并核验目标仓库、云端凭据和平台状态；不要提交明文 token、密钥或账号数据。

三段连击赞语人声的再分发授权尚未核实；正式对外发行前应替换为已授权素材或取得授权。

## 上架 TapTap（本机自检）

```bash
npm ci
node scripts/intro.mjs                  # 出图标、宣传图、实机截图与录屏到 docs/intro/
node scripts/intro.mjs check            # 只核对规格
TAPTAP_REWARDED_AD_UNIT_ID=<广告位id> node scripts/pack-taptap.mjs v0.3.1
```

包体 zip 根下只有一个 `qtgame-onet/` 文件夹、`index.html` 在第一层——这是平台硬要求，不是随手平铺。
这些命令只生成/检查素材和本地 H5 包，不会上传或提审。上架文案（简介、分类、版本说明）与 `selected_space_id` 同属账号数据，不入库。
