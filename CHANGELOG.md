# Changelog

> 组件版本记录在各组件 CHANGELOG：`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/site/CHANGELOG.md`。

## [Unreleased]

### Added

- 新增独立连连看小游戏 `src/onet/`，保留单页游戏、浏览器回归测试与上架素材；不改变课堂平台组件，也不迁入原仓库的部署/提审流水线
- 文档站上线：`docs/` 按 qtconsult 体例成站（介绍、用户指南、API参考、开发者指南），`docs/*` tag 构建 MyST 站并上传 OSS、刷新 CDN，入口 <https://docs.class.quanttide.com>（首版 docs/v0.1.0-alpha.1）

## [0.1.0] - 2026-12-09

主仓正式版。各 scope 的当前版本：Studio(v0.2.3)、Lite(v0.5.7)、Provider(v0.2.1)、Site(v0.2.0)、MCP(v0.1.0)。

- studio/v0.2.3：首页摘除「进入学习」学员入口并删 v0.1 学员面屏——其调用的 `/schedules` `/tasks` `/completions` 已在 provider beta.1 下线（线上实测 404），按「学员交互归 lite」定位处置，工作台升为主按钮
- lite/v0.5.7：报名状态回流——`EnrollmentProvider` 单一落点，课堂首页班级卡「已报名」徽标、「我的」页「我报的班」、课程详情原样，换页不重新拉名单
- docs：四份 scope 路线图归位——site 篇立 v0.2 核心目标（视觉化代替文字表述）并承接价目源与价格口径；studio 篇补四屏、创作空间定位与 Solution 定框，v0.2.0 范围按 0.2.0–0.2.2 实况标交付（修订回环与回灌两处留缝）；lite 篇现状改 0.5.6、登录收口、补内容与课程两条与部署口径；provider 篇增账号与支付 Phase 0-5，设计全文落 `src/provider/docs/dev-guide/auth-pay.md`；studio 三个模型注释的路线图断链改指仓内 ROADMAP
- docs：路线图归位收尾——cli 篇迁为 `src/cli/ROADMAP.md`，产品总览并入根 ROADMAP（新增模型收敛三条判断与共同原则），分工表 CLI 链接改指包内 ROADMAP，Studio 角色与客户面按 0.2.0 实况改准
- provider/v0.2.1：OSS 桶内按云分组重排——`content/` 平铺改为 `course/`（courses、lite-courses、lessons、examples）、`learn/`（cohorts + 报名 `learn/enrollments/{班}/{sub}`）、`crowd/`（tasks），`auth/` 组本仓无对象（身份事实源在身份云）；对象键 = 本地目录相对路径，仓内测试快照同构分组；API 契约与载荷不变，属内部结构变更
- provider/v0.2.0：**内容数据移出二进制**——删 `go:embed`，六份 JSON 从 `internal/content/data/` 移到 `tests/fixtures/content/`（测试快照，不进镜像）；事实源改 OSS 桶 `qtclass-provider` 的 `content/` 前缀，provider 运行时读取（60 秒缓存、取失败回退上一份、读不到 503 不给半份），本地与 e2e 用 `QTCLASS_CONTENT_DIR` 目录直读；报名守卫的班级表也改从内容源读，内容失联回 503 而不是「班不存在」404。**改内容 = `ossutil cp` 传 OSS，不改代码不发版**；破坏面：需注入 `QTCLASS_CONTENT_BUCKET`（terraform 已加），未配内容源则启动失败
- mcp/v0.1.0：WorkBuddy 连接器资产包入仓 `manifests/mcp/`（connector-meta、mcp、token-schema、icon、skills，包内 version 0.1.0）；已提交 WorkBuddy 开放平台审核（审核中，平台侧资产 ID 不入仓），正本自 profile 仓迁入

- provider/v0.1.5：AI写作课示例分工改回——课时 1 古代（皇城根下面摊 × 落难女帝，0.1.3 误放课时 1 的现代示例撤回）、课时 2 改现代（夜市面摊 × 落难女总裁，给两版一句话与新版扩写段）、课时 3 改设定（换那套规则）、课时 4 阅读（盲评，未动）
- provider/v0.1.4：报名记录持久化到 OSS——store 改 `Config{Driver, Path}` 双驱动（`file`/`oss`，对齐 qtdata 惯例），生产 `QTCLASS_STORE_DRIVER=oss` 落数据桶 `qtclass-provider`（一条报名一个对象 `enrollments/{班}/{sub}`，同人同班同键天然幂等；桶私有 + 阻止公共访问 + 版本控制 + SSE-OSS，FC 角色最小读写权限）；读接口存储失联回 500 而非空列表。现网 /tmp 无存量（切换前经 `/admin/enrollments` 导出核对 0 条），无迁移
- provider/v0.1.3：AI写作课同步课程云 `fced3b7`——示例改「现代夜市摆摊 × 落难女总裁」（示范的一句话与那一段整段取自课程云），课时 1 改照示例走、自己自由组合挪到课时 3，课时 2 点明共用示例；lite 是壳，只发 provider 即生效
- studio/v0.2.2：学习 → 班级加报名信息（各班报名人数 + 名单弹窗，数据来自 provider `/admin/enrollments`，非管理员提示登录）
- provider/v0.1.2：`GET /admin/enrollments` 后台报名视图（全量明细 + 各班计数，管理员判定以身份云 role=admin 为准）

- tests：端到端场景化测试——01 注册（真身份云签发 JWT + sub 自证）、02 内容契约（匿名可读 + 预检）、03 报名（401/假 token/201/幂等/名单/404/409）、04 重启后记录仍在（验落盘非内存）、05 浏览器点报名按钮（含未登录反例）；`tests/run-e2e.sh` 起四层栈并按依赖顺序跑，端口占用即报错，产物落工作目录供场景间衔接

- lite/v0.5.4：「我的」页加注册入口——登录／注册两态，注册即进登录态

- provider/v0.1.0-beta.2：`GET /content` 五类内容一次下发（课程/班级/示例/课时/任务，带 version）+ 跨域支持
- lite/v0.5.3：只留壳——内容全部改由 provider 下发，新增内容闸门与未知块降级（登录态铺开一并发布）

- provider/v0.1.0-beta.1：重写为仓内自持内容服务——上游只依赖 qtcloud-auth，内容数据文件进仓（courses 与 studio 同源、cohorts 自 lite 导出），`GET /courses|/cohorts` 原样下发、`GET /me` 身份转发；播放器/回写端点下线（studio 走本地资产兜底）

- ROADMAP 全系按 v0.1 目标（固定一版数据模型）重写：root 总纲 + site / studio / lite / provider / cli 五份 scope——各端静态探针纪律、模板侧与实践侧分工、服务端等待契约不超前、收口顺序（契约 → 服务端 → 双引擎 → 付费 → 冻结）对齐产品路线

## [0.0.2] - 2026-05-16

- 课时详情页和数据模型

## [0.0.1] - 2026-05-08

- 初始化项目结构和文档
- 实现 qtclass-studio 课堂管理原型
