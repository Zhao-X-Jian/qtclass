# Changelog

## [Unreleased]

## [0.3.2-alpha.2] - 2026-12-22

### Removed

- 下线「实践」页：provider `GET /tasks` 已随 Lite 实践页下线，工作台不再有实践栏目——删除实践列表页与只读详情页、`TaskApi` 与 `PracticeTask` 模型及其测试；侧栏由五项减为四项（首页 / 课程 / 班级 / 账目，教学组只留课程与班级，账目归运营组）
- 首页对象概览由三张卡减为两张（课程 / 班级），不再拉取任务计数，也不再出现「查看项目 ->」入口

## [0.3.2-alpha.1] - 2026-12-19

### Added

- 新增「账目」导航与页面：按学员 `customer_id` 查询余额、代金券与消费流水（provider 管理端只读代理）
- 运营按实践交付发代金券：填写面值/范围/批次号/奖励类型/来源引用，调用 provider `POST /admin/wallet/vouchers`，批次号幂等
- `WalletApi` 客户端与单测：Bearer 鉴权、401/403 提示、发券请求体契约

## [0.3.1] - 2026-12-18

按 Studio 页面规格 v1 重写教学工作台：统一外壳、页面框架与视觉语言，按课程 / 班级 / 实践三类业务对象组织页面，清理学员原型遗留。

### Added

- 管理员登录入口常驻首页顶栏与侧栏，登录事件在各页面共享，支持退出登录
- 工作台首页：待处理（班级报名聚合与状态机下一步）与课程 / 班级 / 实践数量概览，区域独立加载
- 班级接入 provider：`GET /cohorts` 读取、`PUT /admin/cohorts/{id}` 写回，班级详情展示开班字段并支持下一步、编辑字段、看名单
- 实践接入 provider `GET /tasks`，按任务 id 前缀分为测评项目 / 社区贡献 / 其他，实践详情只读展示任务定义
- 课程列表支持名称搜索与难度筛选；课程详情合并课程概要与模块目录，课时预览独立全屏并增加场景导航与验收
- 课程卡片与详情支持 `online` 字段，未上架时显示「未上架」标签
- 统一工作台视觉令牌与组件：侧栏分组、页面标题区、状态标签、加载 / 错误 / 空状态

### Changed

- 一级导航按业务对象重排：工作台（首页）、教学（课程、班级、实践）
- 课程工作空间改为只读资产视图：模块是内容组织、不展示学习进度；课时预览去学员化
- 实践项目更名为实践
- 移除 `provider` 与 `video_player` 依赖

### Removed

- 删除学员原型遗留：播放器、课程门户宣传区、本地 ManagementStore 种子页及对应旧测试

## [0.3.1-alpha.5] - 2026-12-18

### Changed

- 课程列表卡片与课程详情对未上架课程显示「未上架」标签，读取 provider `/courses` 的 `online` 字段

## [0.3.1-alpha.4] - 2026-12-18

### Added

- 首页新增课程、班级、实践数量概览；对象概览与待处理区域独立加载
- 课程列表支持按课程名称搜索与按难度筛选（本地过滤 `GET /courses`）
- 班级详情页：开班日期、限额、报名窗口、报名条件、报名人数与操作（下一步、编辑字段、看名单）
- 实践详情页：只读展示任务定义 `detail` 字段
- 课时预览新增场景导航、独立全屏阅读布局与固定底部操作栏

### Changed

- 按 Studio 页面规格 v1 统一工作台外壳与页面框架：侧栏分工作台、教学两组，主内容区统一标题/说明/分隔线/主体与最大阅读宽度
- 课程详情合并课程概要与模块目录为单一页面
- 实践页按任务 id 前缀分组（`trial-` 测评项目，`feedback-` / `contribution-` / `proposal-` 社区贡献，其余其他）
- 班级列表改为管理列表，支持名称搜索与状态筛选；报名汇总与班级清单独立处理状态
- 管理员会话经登录事件在各页面共享，侧栏底部展示管理员登录或管理员/退出登录
- 统一 Studio 视觉令牌与组件：浅灰绿背景、白色表面、状态标签、空/错/加载状态

## [0.3.1-alpha.3] - 2026-12-18

### Added

- 工作台首页：待处理（班级报名聚合与状态机下一步）与快捷入口；导航重排为首页 / 课程 / 班级 / 实践项目

### Changed

- 课程工作空间改为只读资产视图：课程概要、模块目录（模块是内容组织，不再用进度步骤条）、课时预览（场景与验收，交互去学员化）
- 班级与实践项目各自独立成页，按业务对象组织
- 移除 `provider` 与 `video_player` 依赖

### Removed

- 删除学员原型遗留：播放器、课程门户宣传区、本地 ManagementStore 种子页（课程/题目/脚手架/修订、名册、学习进度、评审、立项）及对应旧测试

## [0.3.1-alpha.2] - 2026-12-18

### Added

- 管理员登录入口常驻首页顶栏与工作台侧栏（原来只在「学习 → 班级」加载失败时才出现），登录后可直接退出
- 班级写回遇到 401 自动拉起登录页，登录成功后重试保存

## [0.3.1-alpha.1] - 2026-12-18

### Added

- 班级接入 provider：`CohortApi` 读 `GET /cohorts`、写 `PUT /admin/cohorts/{id}`（实现 `CohortSink`）；班级页从 provider 加载，编辑字段与状态迁移真实写回，401/403/409 等给明确提示
- 众包实践项目接入 provider `GET /tasks`：新增 `TaskApi` 与 `models/practice_task.dart`，加载失败可重试
- `services/provider_config.dart`：统一 `QTCLASS_API_BASE_URL` 基址与路径拼装（course / enrollment / learn / content / player 共用）

### Changed

- `CohortState` 按 provider `status` 解析（兼容旧 `phase`），`toJson` 输出 `status`；课程键经 `CourseService` 映射显示名
- `ManagementStore` 去掉班级、众包任务种子（已归 provider）；两者加载失败不用本地种子冒充，给错误与重试
- 课时仍以课程云 `LessonContent / Scene / Criterion` 为正本，不接 `/content` 的 `steps[].blocks` 展示投影（属 Lite 展示投影，避免同一课时在 Studio 出现两套内容形态）

## [0.3.0] - 2026-12-15

### Changed

- 引入 `quanttide_course@0.2.0`：课时内容改读 qtclass provider `GET /content`（version 3）的课程云 `LessonContent / Scene / Criterion`，类型与模型来自 Dart 标准库
- 课程详情点击课时进入新的课时内容页（场景步进、步骤、救援、验收；Markdown 正文由 `flutter_markdown_plus` 渲染），不再依赖已下线的 `/courses/{id}/player` 播放数据

## [0.2.4] - 2026-12-15

### Changed

- 课程键统一：`prod` 迁为 `production-internship`（`isProd` 判定、资产清单与测试同步）；`vibe-coding` 显示名统一为「AI编程」（资产清单、首页课程标签与测试同步）

## [0.2.3] - 2026-12-09

### Removed

- **首页「进入学习」学员入口摘除**：该入口指向 v0.1 学员面屏，调的 `/schedules` `/tasks` `/completions` 已在 provider beta.1 下线（线上三端点实测 404），点开恒显示「学习数据加载失败」——真因是端点下线，不是缓存。学员交互按产品定位归 lite；学习管理入口在工作台「学习」页，不受影响。同步删除 `learning_screen.dart` 及其测试，工作台升为首页主按钮

## [0.2.2] - 2026-12-08

### Added

- **学习 → 班级：报名信息展示**（数据来自 provider `GET /admin/enrollments`）——班级页顶部一条状态条说明「报名 N 人 · 学员端提交，本页只读」，各班卡上挂本班报名人数，点「看名单」看报名人与时间；零报名的班显示「0 人」而不是空白，一个人都没报名时状态条说「还没有人报名」
- `models/enrollment.dart`：报名记录与后台视图（明细 + 各班计数分开），按班取明细时早的在前
- `services/enrollment_api.dart`：取报名视图；401 提示登录失效、403 直接说「当前账号不是管理员」并给管理员登录入口，其它错误码原样报 HTTP 状态——客户端不自己认定谁是管理员
- 测试：模型 5 例、服务 5 例、班级页 5 例（人数展示 / 名单弹窗 / 非管理员提示 / 失败重试 / 零报名文案）

### Changed

- 班级页加载态用静态「报名数据加载中…」而不是不定长进度条——进度条一直在动，`pumpAndSettle` 与真机都等不到静止
- 班级页测试窗口调高，容纳新增的报名卡

## [0.2.1] - 2026-11-26

### Changed

- 导航改侧边导航栏，四屏严格按用户旅程：首页（既有 `HomeScreen`）→ 课程 → 学习 → 众包，命名即 `HomeScreen / CourseScreen / LearnScreen / CrowdScreen`
- 课程 = 原创作空间内容；学习 = 原教学管理，页签改「班级 / 名册 / 学习进度 / 评审」，课堂读数并入学习进度
- 众包 = 实践项目（取 lite `data/tasks` 真实任务标题）与任务交付读数；首页入口收敛为一个「工作台」
- 原创作空间 / 教学管理 / 两本账三屏与对应测试清除，四屏测试补齐——`flutter analyze` 零告警、全量 126 测全绿


- 只读页按用户口径改名「课堂与实践」（原「两本账」）：两本 = 课堂账（学习记录提交）与实践账（任务交付情况），首页入口与测试同步

## [0.2.0] - 2026-11-26

### Added

- v0.2.0 管理三模型：Learner（参与度四级）/ LearningRecord（四要素）/ Review（三分记账），孪生规矩不破，全量测试
- v0.2.0 班级状态动作与两道缝：三态只进不退、`CohortSink` 回灌缝；脚手架库 + 修订骨架、`DiffPreFilter` 预筛缝
- v0.2.0 界面：管理四页签（名册 / 记录 / 评审 / 状态台）、两本账只读页、创作空间五页签、首页三入口
- v0.2.0 内存仓 `ManagementStore` 种子对齐 lite 三班现状——`flutter analyze` 零告警、全量 122 测全绿
- 创作空间三模型独立实现：Assignment（题目）/ Solution（参考答案）/ SolutionStep（步骤单元，`after` 边组 DAG）——三字段孪生 id/title/content，单元自足（判断标准与注解进 content）；toolkit 暂不引入，稳定后固定回 `dart/course`；模型与 DAG 测试随附（全量 81 测）
- 学员端新增「学习」入口，展示学习云训练营、任务与完成状态，并支持登录后标记任务完成。

### Changed
- 暂停生产实习旧进度上报与立项入口；对应 `/progress`、`/proposals` 上游已在学习云重构中移除，待产品决策后处理。
- ROADMAP 按 v0.2.0 口径重写：定位改「自己 + B/G 只读」、分解以 lite 为对象正本、三件套归位裁定（命名归用户）、管理三模型与两本账入范围、砍单标注复活面

## [0.1.9] - 2026-08-23

### Fixed
- 登录/进度/立项 API 默认地址：release 构建在 `--dart-define` 缺失时回退生产网关（原回退 localhost 导致 CI 变量缺失时登录失败）

## [0.1.8] - 2026-08-23

### Added
- 学员端登录：接入 qtcloud-auth password token 接口，token 持久化到 `shared_preferences`
- `LearnApi` 请求自动携带 `Authorization: Bearer <token>`，缺 token 时引导登录

### Changed
- 播放器视频源支持 `http(s)` 网络 URL，保留本地 asset 兼容
- studio 部署域名切换为 `studio.class.quanttide.com`，构建注入 `QTCLASS_AUTH_API_URL`

## [0.1.7] - 2026-08-18

### Fixed
- `PathStep.fromJson` 容错：服务端契约 `title` 与旧数据 `label` 兼容

## [0.1.6] - 2026-08-17

### Added
- 学员端播放器接入生产实习内容

### Fixed
- 课程播放数据改为从 `courses` endpoint 加载
- 修复播放已加载课程的片段选择（select loaded course player segment）

## [0.1.5] - 2026-08-16

### Added
- 学员端 MVP 闭环：m5 立项表单（5问+姓名栏）+ 进度上报

### Changed
- CI 构建注入 `QTCLASS_LEARN_API_URL`（学习云进度/立项 API）

## [0.1.4] - 2026-08-14

### Added
- 课程列表页（course-list）：五门课程阶梯导航（知识工作/氛围编程/大数据导论/数据工程/生产实习），难度标签四变体、生产实习 active 高亮
- 课程详情页（course-detail）：Hero（标签/标题/描述/元信息/进度条/继续学习/组队广场占位）+ StepBar 步骤条三态 + 模块面板课时列表，双形态渲染（生产实习 5 模块 / 通用课程按 stages 动态）
- 课程目录数据层：Course/Stage/Lesson 模型 + 5 门课 mock 数据（assets/course_list.json）+ CourseService（本地资产加载，预留 GET /courses API）
- 进度持久化：ProgressService（shared_preferences 读写 `qt-progress-<id>`，max 只增不减，重新打开恢复上次模块）
- 路由：`/` 改为课程列表页，详情页课时条目衔接现有播放器

### Changed
- 修复 course_data.dart 重复 import（pre-existing lint）

## [0.1.3] - 2026-08-14

### Fixed
- API 分支 catch 全捕获（fromJson 抛 Error 未被 on Exception 捕获致初始化崩溃白屏）+ 请求超时 30s

## [0.1.2] - 2026-08-13

### Fixed
- `load()` 全面捕获异常（asset 404 抛 Error，on Exception 漏捕获致白屏）+ 网关超时 60s

### Docs
- 移除已删原型文档并更新 ROADMAP 引用；新增课程列表与详情页规格文档

## [0.1.1] - 2026-08-12

### Removed
- 移除本地课程资源（course.json/视频）——数据来自课程云 API，清理存储桶旧数据

### Fixed
- pubspec 移除已删资源声明（course.json/videos）

## [0.1.0] - 2026-08-12

### Changed
- 课程数据改为 API 拉取（`QTCLASS_COURSE_API_URL`，本地资产 fallback）
- CI 构建注入 `QTCLASS_COURSE_API_URL`（课程数据来自课程云 API）
- 首页拆分为 widgets/home 组件（对齐 home.md 组件清单）

### Docs
- 文档重构为 docs/dev-guide（产品定位、BRD、架构设计）

## [0.1.0-beta.5] - 2026-08-08

### Changed
- Web 应用品牌信息：PWA manifest 与 `index.html` 占位文案替换为正式品牌——
  - `manifest.json`：name / short_name 改为「量潮课堂」，description 改为「量潮课堂工作台」，theme_color 改为品牌绿 `#2F6B4F`（原 Flutter 默认蓝）
  - `index.html`：浏览器标题 / iOS 主屏标题（apple-mobile-web-app-title）/ meta description 同步更新

## [0.1.0-beta.4] - 2026-08-08

### Refactor
- studio widgets 按粒度分组，对齐 qtdata 组件划分：
  - `widgets/` 拆分为 `cards/`（8 个卡片组件）、`common/`（sidebar/topbar/字幕等通用组件）、`dialogs/`（互动/完成覆盖层）、`stage/`（播放舞台/视频/控制栏）
  - `player_screen.dart` 从 1079 行精简至 ~230 行骨架，内嵌组件全部公开化拆分
  - 测试镜像 lib 结构：`helpers/seed` + `screens/` + `widgets/` 组件级测试（36 项全过）

### Removed
- 移除仓库根目录遗留文件（不属于应用资源）：`assets/videos/studio.mp4`、`assets/articles/refactor-as-first-class-citizen.md`

## [0.1.0-beta.3] - 2026-08-07

### Fixed
- **手机端 / 小窗口布局严重错乱**：窄屏时侧边栏固定占底部 320px，挤压播放器导致标题+控制栏溢出（`RenderFlex overflowed`），横屏手机与小窗口尤甚——
  - 窄屏侧边栏改收进 **Drawer**（顶栏左侧新增菜单入口），播放器占满全屏高度
  - 播放舞台宽/窄布局判断增加高度条件（舞台过矮时回退可滚动窄布局），修复手机横屏溢出
  - 完成覆盖层改为可滚动，小屏不再溢出
- 新增**多尺寸矩阵测试**（`test/widgets/layout_matrix_test.dart`）：7 种尺寸 × 播放页各状态（intro/视频/分支/互动/完成/抽屉）+ 首页，覆盖手机竖屏/横屏、小窗口、平板、桌面

### Changed
- 手机端交互：侧边栏入口从底部常驻改为顶栏抽屉（汉堡菜单）

## [0.1.0-beta.2] - 2026-08-07

### Fixed
- **部署视频失效**：CI checkout 未拉取 LFS 内容，视频以 LFS 指针上传导致无法播放——`actions/checkout` 增加 `lfs: true`
- **发版后仍显示旧版本**：固定名入口文件（`main.dart.js` / `flutter_service_worker.js` / `flutter_bootstrap.js` 等）被一年长缓存，Service Worker 不更新——入口文件改为 `no-cache`，仅哈希资源长缓存

### Changed
- 移除 `deploy-studio` 的手动触发（`workflow_dispatch`）：部署问题一律通过发新版本解决

## [0.1.0-beta.1] - 2026-08-07

### Added
- 播放器支持**课时视频播放**（`video_player`，Web/移动端）：视频片段全区域播放、视频实际时长驱动进度、播放结束自动进入下一流程
- 视频 faststart 优化（moov 移至文件头），浏览器流式播放
- 课程首页数据驱动：标题 / 描述 / 学习目标 / 预计时长 / 节点数均来自课程数据
- 开发脚本：`scripts/serve-web.py`（支持 Range 的本地预览服务器）、`scripts/inspect-web.mjs`（CDP 浏览器调试）

### Changed
- 课程内容替换为 **Vibe Coding 课时1（开发环境搭建）**：8 个片段（含 3 个 E1 错误分支）+ 3 个互动节点 + 5 步学习路径
- 播放器流程**完全数据驱动**：片段结束动作（`next` / `interaction` / `finish`）与互动跳转（`option.next`）由 `assets/course.json` 定义
- 侧边栏路径 / 互动节点 / 课程脉络全部数据化（`CourseData.pathSteps` 等）
- 移除播放器与首页中全部 Python 课程硬编码文案

### Fixed
- 手机端布局：顶栏横向溢出、场景区垂直溢出、控制栏与互动弹层溢出（iPhone 尺寸测试覆盖）
- 视频加载失败：修复 Range 服务器支持（206 分片响应）与 moov 位置

## [0.1.0-alpha.4] - 2026-08-07

### Added
- Web 版部署上线：`class.quanttide.com`（CDN + OSS 静态网站托管 + HTTPS 强制跳转）
- 部署 CI 对齐手动流程：index.html no-cache、404 页、CDN 刷新（`deploy-studio.yml`）
- IaC 固化"阻止公共访问"关闭（`block_public_access = false`）

### Changed
- `deploy-studio` workflow 改为仅部署 Web（桌面 Linux 安装包暂缓上线，已从 OSS 移除）

### Fixed
- 修复 Web 版资源缺失（`assets/AssetManifest.bin` 等）导致的白屏

## [0.1.0-alpha.3] - 2026-08-07

> 自 alpha.1 以来的累计变更（alpha.2 未发布，合并计入本版本）。

### Removed
- 移除全部 LMS 能力（迁移至 `qtcloud-learn`，见其 ROADMAP v0.5）：
  - 课表 / 考勤：session 模型、schedule / classroom 页面、sessions.json、AppState 的 sessions 加载
  - 学习记录：learning_record 模型、history_service（localStorage）及播放器内历史记录弹层
  - lecture 页（依赖 session 数据）与对应测试
- 移除 integration_test（原测试课表 / 考勤流程）
- 删除遗留 result 页面文档（`doc/screens/result.html` / `result.md`）
- 删除未使用的 `assets/lectures.json`

### Changed
- 播放器不再本地保存学习记录（改为 `qtcloud-learn` 服务端进度数据）

### Added
- CI：`deploy-studio` workflow（推送 `studio/*` tag 触发，构建 Linux bundle 并上传 OSS 发布桶）
- IaC：OSS 发布桶 `qtclass-studio`（`manifests/terraform/`）
- `scripts/configure-class-cdn.sh`：`class.quanttide.com` CDN 证书与 DNS 配置

## [0.1.0-alpha.2] - 2026-08-01

### Removed
- 移除全部 LMS 能力（迁移至 `qtcloud-learn`，见其 ROADMAP v0.5）：
  - 课表 / 考勤：session 模型、schedule / classroom 页面、sessions.json、AppState 的 sessions 加载
  - 学习记录：learning_record 模型、history_service（localStorage）及播放器内历史记录弹层
  - lecture 页（依赖 session 数据）与对应测试
- 移除 integration_test（原测试课表 / 考勤流程）

### Changed
- 播放器不再本地保存学习记录（改为 `qtcloud-learn` 服务端进度数据）

## [0.1.0-alpha.1] - 2026-07-31

### Added
- 互动式课程播放器核心（PlayerScreen + PlayerState）
- 4 场景（intro → environment → first-program → run-state）依次切换
- 互动节点弹层（环境选择 + 运行状态选择）
- 课程完成覆盖层
- 侧边栏：学习路径、演示控制、互动节点、课程脉络
- 历史记录弹层（保存/恢复/删除）
- 演示控制：跳至下一节点、重置全部状态
- 倍速切换（1×/1.25×/1.5×/2×）

### Fixed
- seek(1.0) 未触发片段结束事件，跳转后场景不切换
- 跳至下一节点按钮仅对 intro/first-program 生效
- 测试完成后 PlayerState 定时器未暂停导致 pending timer 异常

### Docs
- player.md 页面结构图：course-heading 文案同步 HTML，player-stage 展开为 4 场景

## [0.0.2] - 2026-05-16

### Added

- 新增 LectureScreen 课时详情页
- 新增 Lecture 课时数据模型
- 新增 Lecture DRD 文档

### Changed

- Lecture 模型移除 duration、sessionId、format；字段重命名
- 移除本地 Lecture 模型，改用 `quanttide_course` 包

## [0.0.1] - 2026-05-08

### Added

- 初始化 qtclass-studio Flutter 项目
- 实现课程和学生管理原型
- 添加单元测试、集成测试和测试脚本

### Changed

- 重构为以课程会话（Session）为核心的教学流程
