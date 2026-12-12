# 上架资料（TapTap）

提审要传的东西都在这儿：图标、宣传图、实机截图、实机录屏、1:1 宣传图。
文件直接对应 TapTap 后台字段，改名可以，别改规格。

| 后台字段 | 文件 | 规格 | 什么时候要重做 |
|---|---|---|---|
| `icon` 图标 | `icon.png` | 1024×1024 PNG，无文字、无圆角、不透明底 | 游戏名或主视觉改了 |
| `banner_4` 宣传图 | `banner-4.png` | 1920×1080 PNG，除游戏名外无文字、不放图标 | 同上 |
| `screenshots` 实机截图 ×4 | `screenshot-1..4.png` | 1080×1920 PNG，单张 ≤2MB，四张不重复 | **每次改玩法或界面都要重做** |
| `square_promo_image` 1:1 宣传图 | `square-promo.png` | 1440×1440 PNG，主体与横版一致 | 同上 |
| `gameplay_demo_video` 实机录屏 | `gameplay-demo.mp4` | 720×1280、H.264、15 秒以上、≤500MB、无人声无字幕 | **每次改玩法或界面都要重做** |

四张截图对应：① 开局满盘 ② 消掉几对、一块点中高亮 ③ 提示高亮的两块 ④ 清空结算卡。
录屏走一局：开局 → 连消几对 → 提示 → 洗牌 → 清空 → 结算。

## 重做

```bash
npm ci
node scripts/intro.mjs            # 图标、宣传图、截图、录屏一起出
node scripts/intro.mjs poster     # 只出图标与两张宣传图
node scripts/intro.mjs shots      # 只出 4 张截图
node scripts/intro.mjs video      # 只出录屏
node scripts/intro.mjs check      # 只核对规格，不动文件；本目录不含 CI 发布 workflow
```

要求：系统有 Chrome（`CHROME_PATH` 可指定）与 ffmpeg。

## 红线

截图不得出现手机 UI、水印、下载按钮；宣传图不得拼贴、不得放图标；图标不得白底/黑底/透明底；
录屏不得有配音与字幕、不得露设备 UI。
