# Changelog

> 组件版本记录在各组件 CHANGELOG：`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/site/CHANGELOG.md`。

## [Unreleased]

### 变更

- 本轮发版：provider/v0.5.0 与 lite/v0.6.2 正式版（自 rc 定版，无代码变更；provider 0.5.0 契约冻结，剩余条件项改挂 0.5.x）
- 本轮发版：lite/v0.6.2-rc.2（修管理员账号学习页把学习云全员名单当「我的班」导致大量重复）
- 本轮发版：provider/v0.5.0-rc.1（自 `0.5.0-beta.4` 晋级发布候选，无代码变更）、lite/v0.6.2-rc.1（课程页分级固定按段位顺序铺开）
- provider/v0.5.0-beta.4：`POST /orders` 收敛为服务端定价（必须带 `product_id`，拒绝客户端 `amount`）；补消费记录契约文档（`/wallet/transactions` 与 `/orders/{id}` 返回字段对齐 Lite 钱包页）
- provider/v0.5.0-beta.4：统一鉴权中间件 `internal/auth`——非只读接口改本地 RS256 验签（公钥缺省取身份云 `/jwks`，`QTCLASS_AUTH_JWKS_URL` / `QTCLASS_AUTH_PUBLIC_KEY` 可覆盖）、`sub` 注入上下文；`/me` 资料与管理员 `role` 仍回查 `/userinfo`；认证口径改为 `authorization_required` / `token_expired`（不再出 502，长期令牌不再接受）
- provider：`/content` 课时 `sortOrder` 改用课程云 `/lessons` 的返回顺序（课程蓝图摊平：章序 → 章内序），不再按 `Course.stages` 重排；修复 AI编程课 `stages` 第二章残留旧课时 ID 导致第二章 4 课时被排到全课最后
- provider：依赖收口（core-toolkit go `v0.1.0-alpha.6`、auth-toolkit go `v0.1.3`）与版本计划（剩余变更压缩为一组 beta：`0.5.0-beta.4` 鉴权与订单收口、`0.5.0-beta.5` 条件项，收口后定 `0.5.0` 正式版；`0.4.5` 线并入 `0.5.0`，原实践领券条目挂起）；文档补齐众包下线残留（CONTRIBUTING / ROADMAP / auth-pay）并刷新 `STATUS.md`
- 本轮发版：lite/v0.6.2-beta.2（报名入口收敛为学习云报名，下线班级卡外部 `signup` 展示）、site/v0.2.1（邮箱入口全部下线，三班报名与 B/G 定制合作改指学习云报名或去掉邮箱）
- studio/v0.3.2-alpha.2：下线工作台「实践」栏目——侧栏四项（首页 / 课程 / 班级 / 账目），删除实践列表与只读详情、`TaskApi` 与 `PracticeTask`，首页概览只留课程 / 班级两张卡（随 provider `/tasks` 下线）
- 内容：学习云补 AI写作班的班级记录（`ai-writing-1` / `vibe-writing` / 首期 / recruiting），五个班现在都能报名
- lite/v0.6.2-beta.1：进入 beta——下线「实践」页与任务面（三页签：课程 / 学习 / 我的；`/practice`、`/tasks/:slug`、`/feedback` 重定向回课程页，任务模型 / 详情 / 评语页 / 链接核对一并移除），学习页去掉「我该做的事」块；`/content` 契约收敛为四类集合（`tasks` / `taskProgress` 移除）；连同学习页重写与去掉 `VITE_` 前缀一并定版
- provider/v0.5.0-beta.3：下线众包任务面——删除 `GET /tasks`（404）与 `internal/content/crowd.go`、`Config.CrowdBase()`，不再接入 qtcloud-crowd；`/content` 不再下发 `tasks` / `taskProgress`（`version` 仍为 3）；随 Lite 实践页同批下线（Studio 实践页原调 `/tasks`，待 Studio 侧处置）
- provider/v0.5.0-beta.2：众包任务改按载荷 `status` 自过滤（qtcloud-crowd 忽略 `?status`，原实现只信查询参数，导致置回 pending 的任务照样下发）；过滤先于载荷校验，未上架任务的畸形载荷不拖成 503
- 内容：生产实习新增阶段二「复盘与改进」——原「实践」货架的两本任务书加工成课时（`反思课程云 Studio 的信息建模`、`改进 AI 编程系列课程：骨架对齐与判据留证`，各 6 步骤 / 7 条验收标准），课程 `modules` 同步补一项；两本任务书已从众包云下线（众包 `?status` 过滤不生效，只能 DELETE，见 provider ROADMAP）
- lite：学习页重写——按班逐条列（每班自己的进度条、待续课时、标记学完），进度走 SWR（key 绑报名 id），标记改为乐观更新 + 失败回滚；待续课时超过 3 个折叠到课程主页
- lite：环境变量统一去掉 `VITE_` 前缀（`QTCLASS_API_BASE_URL` / `QTCLOUD_LEARN_API_BASE_URL` / `QTCLOUD_OPERATION_API_BASE_URL` 与 `QTCLOUD_AUTH_BASE_URL`），部署工作流与文档同步
- lite/v0.6.2-alpha.6：修 iOS Safari 16.1–16.3 白屏——任务详情外链正则去掉负向 lookbehind（Safari 16.4 才支持，更早内核解析即 `SyntaxError` 整包不执行），并加构建守卫：产物再出现 lookbehind 即 build 失败
- lite/v0.6.2-alpha.5：启动兜底改为带诊断信息——按失败类型分开报（内核不支持 ES module / 静态资源没取到 / 脚本抛异常 / 无异常也无内容时 10 秒超时），并输出构建号、入口资源、真实异常（含 `SyntaxError` 文件与行列号）与能力探测表，可一键复制
- provider/v0.5.0-beta.1：`0.5.0-alpha.6` 晋级 beta——侧车移除、示例/班级展示投影归云已上线验证，对外接口与载荷进入冻结期
- lite/v0.6.2-alpha.4：修复手机端白屏——构建目标压到 `es2017`（不再留 `?.` / `??` / `||=` / `catch {}` / 对象展开），`index.html` 加启动兜底（不支持 ES module、资源加载失败、启动异常或 8 秒无内容时给提示与「重新加载」，不再白屏），内容闸门网络失败改中文口径。旧产物只能跑在 Chrome ≥ 85 / iOS Safari ≥ 14，微信 X5 老内核与老安卓 WebView 解析失败后静默不执行，即是白屏
- provider/v0.5.0-alpha.6：众包失败冷却与缓存 TTL 分开（10 秒），传输错误重试一次，冷启动后不再长时间 503
- provider/v0.5.0-alpha.6：彻底移除侧车存储——示例归课程云 `Course.examples`、班级展示投影归学习云 `Class`，qtclass 无自有 OSS 桶与侧车文件；`AGENTS.md` 明令禁止侧车（课程云 `provider/v0.2.5-alpha.3`、学习云 `provider/v0.1.0-alpha.14` 同批提供字段）
- provider/v0.5.0-alpha.5：`/content` 课时载荷带 `sortOrder`，课时顺序取课程云课程阶段编排
- lite/v0.6.2-alpha.2：课时顺序按 `sortOrder` 渲染，不再按课时短名字母序；缺 `sortOrder` 时退回短名

- 修复 qtcloud-crowd 任务源路径：provider 路由去掉 `/api` 前缀，qtclass 众包客户端改读 `<API_BASE>/qtcloud-crowd/tasks?status=published`（provider/v0.5.0-alpha.2）
- 课堂消费与实践领券 alpha：provider/v0.4.5-alpha.4（课堂报价/扣费、管理员只读账目、发券幂等）、lite/v0.6.2-alpha.1（钱包、代金券、课时消费）、studio/v0.3.2-alpha.1（学员账目、实践发券）
- provider/v0.4.5-alpha.1：彻底移除 `course-meta.json` 与 `lesson-display.json` 侧车，课程展示元数据与课时展示投影全部归课程云实体；`/content` 上架口径收敛为 `Course.online` + `Lesson.status`
- provider/v0.4.4-alpha.3：班级载荷透传学习云 Class 时间戳；内容侧车与课程云对齐（课时标题、课程简介、图标/徽章与课时类型元数据），移除失真的时长与虚构在学人数
- provider/v0.4.4-alpha.2：清理旧报名本地 store 与班级侧车核心写入逻辑，班级与报名统一以学习云为唯一事实源；更新文档与测试

- 本轮发版：provider/v0.4.3（`/tasks`、班级写回、上架开关迁回课程云、Studio 课程目录只下发已上架课程）、studio/v0.3.1（按 Studio 页面规格 v1 重写教学工作台）
- 本轮发版：provider/v0.4.1（`/content` 课程简介改由课程云 `description` 下发，`summary` 保留兼容）、lite/v0.6.1（课程卡与课程页简介改用 `description` 字段）
- 部署：lite / site / docs 的 OSS 静态托管配置 `ErrorDocument.HttpStatus = 200`（`manifests/oss/website-spa.xml`），深链直接打开返回 200 而非 404；三个部署工作流都会自动应用该配置
- 本轮发版：provider/v0.4.0（`/content` 升 v3：课时内容来自课程云 `LessonContent / Scene / Criterion`，并继续下发课堂展示 `steps`）、lite/v0.6.0（课时页恢复课堂侧分步块与 `CopyBox`）、studio/v0.3.0（课时内容接入课程云模型）
- 课堂课时内容收敛到课程云模型：provider `/content` 升 version 3（`content` / `scenes` / `criteria`），并继续下发课堂展示 `steps`；lite 课时页回退为课堂侧分步块结构与 CopyBox
- 测试夹具与文档收口：`tests/fixtures/sample-content/course/` 移除旧内容契约文件（只留 `course-meta` / `lesson-display` / `examples` + `cloud/` 课程云导出），Lite 合成载荷移到 `src/lite/src/test/fixtures/`；provider 键一致性守卫改按「课程云导出 + 侧车」校验；文档统一「课程云 OSS 是内容唯一事实源、qtcloud-course 通过 API 提供给 qtclass」

- 本轮发版：provider/v0.3.0（回灌聚合课程云实体 + 课堂侧车上架白名单）、lite/v0.5.9（课程键统一，按 slug 认亲）、studio/v0.2.4（prod 迁 production-internship、显示名统一）
- 内容快照按真实 OSS 迁移后刷新：侧车 `course-meta.json` 12 课、`lesson-display.json` 36 条（Lite 5 课全绑定 "lessonId"），cohorts/examples 外键为课程键；旧 `course/{courses,lite-courses,lessons}.json` 退出事实源（OSS 旧对象保留待回滚）
- qtclass-provider 回灌：内容实体（课程/课时）改从课程云聚合（toolkit `go/v0.1.0`），应用侧只留侧车 `course/course-meta.json` 与 `course/lesson-display.json`；旧 `course/courses.json`、`lite-courses.json`、`lessons.json` 退出事实源；快照与合成夹具同步迁移

### Added

- cli：引入课程云 Rust 标准库 `quanttide-course@0.1.0`，新增 `qtclass content validate`（读取 provider `GET /content`，按 `LessonContent / Scene / Criterion` 校验版本、集合、字段与引用关系；失败退出码 1）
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
