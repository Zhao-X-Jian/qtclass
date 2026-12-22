# CHANGELOG

## [Unreleased]

## [0.5.0] - 2026-12-22

### Changed

- 自 `0.5.0-rc.1` 定版为 `0.5.0` 正式版：无代码变更；契约冻结（`/courses` `/cohorts` `/content` version 3 `/healthz` `/me` `/enroll` `/enrollments` `/admin/enrollments` `/admin/cohorts/{id}` 与支付代理），此后对外行为变更按「非破坏性归 `0.5.x`、破坏性归 `0.6.0`」分线
- 未纳入本版的条件项与待上游项改挂 `0.5.x`：支付渠道异步回调白名单（待 qtcloud-pay F3/T5）、报名校验余额/订单、课堂扣费校验学习云状态、价格字段进 `/content`（`version` v4）、支付配置启动必填（见 ROADMAP 版本计划）

## [0.5.0-rc.1] - 2026-12-22

### Changed

- 从 `0.5.0-beta.4` 晋级发布候选（rc）：无代码变更；待线上验收后定 `0.5.0` 正式版

## [0.5.0-beta.4] - 2026-12-22

### Changed

- `POST /orders` 收敛为服务端定价：必须带 `product_id` 并按商品目录取价（拒绝客户端 `amount`，400 `amount not allowed`；`scope` 取商品目录；未知 / 未上架商品 404）；`account_id` / `customer_id` 仍由服务端注入，`order_id` 规则不变
- 消费记录对外契约补入文档：`/wallet/transactions` 与 `/orders/{id}` 返回字段（对齐 Lite 钱包页与已有单测）
- 统一鉴权中间件（`internal/auth`）：非只读接口从逐次回查身份云 `/userinfo` 切换为本地 RS256 验签（公钥缺省取 `<API_BASE>/qtcloud-auth/jwks`，可用 `QTCLASS_AUTH_JWKS_URL` 覆盖或 `QTCLASS_AUTH_PUBLIC_KEY` 静态公钥），验签通过把 `sub` 与 claims 注入请求上下文；`/me`、`/enroll`、`/enrollments`、`/admin/enrollments`、`/admin/cohorts/{id}` 与支付代理路由统一接入，只读契约与 `/healthz` 保持公开；移除各 handler 逐次 `UserInfo` 鉴权
- 管理端 `role=admin`：先看令牌 claims 的 `roles`，缺失时回查 `/userinfo` 取 `role`（身份云访问令牌当前只签 `sub` / `aud` / `exp`，无角色 claim）；`/me` 账号资料仍回查 `/userinfo`
- 认证失败口径调整：缺凭据或无效 401 `authorization_required`，过期 401 `token_expired`（带 RFC 6750 `WWW-Authenticate`）；本地验签不再产生 502 `auth_upstream_unavailable`（仅 `/me` 资料与管理员角色回查时出现）；长期令牌（`qtpat_`）不走本地验签，一律 401
- 新增配置：`QTCLASS_AUTH_JWKS_URL`（缺省 `<API_BASE>/qtcloud-auth/jwks`）与 `QTCLASS_AUTH_PUBLIC_KEY`（静态公钥，优先于 JWKS）
- 依赖收口：`quanttide-core-toolkit/packages/go` `v0.1.0-alpha.4` → `v0.1.0-alpha.6`（本仓用到的 `httpx` / `config` / `server` / `upstream` 包内容无变化）、`quanttide-auth-toolkit/packages/go` `v0.1.1` → `v0.1.3`（新增 `ErrorMapper` / `HTTPErrorWith` / `WriteHTTPErrorWith`，无破坏点）；`go vet` / `go test` 全过
- 文档补齐众包下线残留：`CONTRIBUTING.md`（`Source` 接口去掉 `Tasks`、目录表去掉已不存在的 `internal/middleware/`、夹具去掉 `crowd/`、数据归属去掉众包）、`ROADMAP.md`（版本计划压缩为一组 `0.5.0-beta.N`：`beta.4` 鉴权与订单收口、`beta.5` 条件项，收口后定 `0.5.0` 正式版；`0.4.5` 线并入 `0.5.0`，原实践领券条目挂起）、`docs/dev-guide/auth-pay.md`（角色表）

### Fixed

- `/content` 课时 `sortOrder` 改按课程云 `/lessons` 的返回顺序（课程蓝图摊平：章序 → 章内序）下发，不再按 `Course.stages` 重排；`stages` 只用于 Studio 阶段编排，不承担课时顺序。失效的 `stages` 引用不再把课时挤到末尾（AI编程 `vibe-coding` 第二章 4 课时曾因此落到全课最后）

## [0.5.0-beta.3] - 2026-12-22

### Removed

- 下线众包任务面：删除 `GET /tasks` 路由（请求回 404）、`internal/content/crowd.go`（`HTTPCrowd` / `DirCrowd`）、`Config.CrowdBase()` 与 `Source.Tasks`，不再接入 qtcloud-crowd；`/content` 载荷移除 `tasks` 与 `taskProgress`（`version` 仍为 3，课程 / 班级 / 示例 / 课时四类不变）
- 同步从本地夹具移除 `tests/fixtures/sample-content/crowd/`，删除众包单测 `crowd_test.go` 与 `Tasks()` 相关断言；e2e 场景 02 与 `tests/provider-lite-e2e.sh` 改为断言四类集合齐全、`tasks` / `taskProgress` 不再下发、`/tasks` 回 404
- 文档与部署注释同步：provider README、API 参考、开发者指南、ROADMAP、terraform / 工作流注释改为上游两项（课程云 + 学习云），并标注众包面已下线

### Changed

- 随 Lite 实践页（`lite/v0.6.2-beta.1`）同批下线；Studio 实践页原调 `GET /tasks`，此后会进入加载失败态（Studio 侧待处置）

## [0.5.0-beta.2] - 2026-12-22

### Fixed

- 众包任务按载荷 `status` 自过滤：qtcloud-crowd 忽略 `GET /tasks?status=published`（published / pending / draft 都回全量），本服务却只凭这个参数判 published，导致置回 pending 的任务照样下发、众包侧实际没有「下线」。现在 `?status` 照旧照打，但只留载荷 `status == published` 的任务，且过滤发生在载荷校验之前——未上架任务的畸形载荷不会把整个货架拖成 503

## [0.5.0-beta.1] - 2026-12-22

### Changed

- 从 `0.5.0-alpha.6` 晋级 beta：侧车移除与上游字段归位已上线验证，`/content`（version 3）、`/courses`、`/cohorts`、`/tasks` 与班级写回进入契约冻结期；无代码变更

## [0.5.0-alpha.6] - 2026-12-21

### Breaking

- **彻底移除侧车存储**：删除 OSS 侧车读写（`internal/content/source.go`）、旧侧车写入路径 `UpdateCohort`（原本地目录模式写回 `learn/cohorts.json`）与 `QTCLASS_CONTENT_BUCKET` / `QTCLASS_OSS_ENDPOINT` / `QTCLASS_STORE_*`、阿里云 OSS SDK 依赖；terraform 删除 `qtclass-provider` 桶与 RAM 策略，FC 不再注入 OSS env
- 示例改从课程云 `Course.examples` 实体读取并装配（只汇总已上架课程，下发时补 `course` 键）；班级展示投影（`signup` / `note` / `sections`）改由学习云 `Class` 实体下发，`/cohorts` 与 `/content.cohorts` 原样透传——上游字段由课程云 `provider/v0.2.5-alpha.3` 与学习云 `provider/v0.1.0-alpha.14` 提供
- `PUT /admin/cohorts/{id}` 只走学习云 Class 且返回学习云班级实体；本地目录模式与生产同一路径，不再有侧车回落

### Changed

- 本地夹具目录只留课程云导出（`cloud/`）与本地众包夹具（`crowd/`）；学习云夹具改名 `learn/classes.json`；删除仓内 `tests/fixtures/content/` 同步快照与 `scripts/migrate-learn-management.py`
- 文档、注释与 ROADMAP 全面清理侧车表述；`AGENTS.md` 明令禁止侧车（禁止自建 OSS 桶 / 侧车 JSON / 上游副本 / `go:embed`）

### Fixed

- 冷启动与上游抖动后 `/tasks` 与 `/content` 长时间 503：众包失败冷却与缓存 TTL 分开，由 60 秒改为 `upstreamFailureCooldown` 10 秒；传输错误（DNS/TLS 冷启动超时）先重试一次再判失败

## [0.5.0-alpha.5] - 2026-12-21

### Changed

- `/content` 课时载荷新增 `sortOrder`：顺序取课程云课程实体的阶段编排（`stages.lessonIds` 的先后），未进任何阶段的课时沿用课程云返回顺序排在后面；`lessons` 数组本身也按该顺序排列

## [0.5.0-alpha.4] - 2026-12-19

### Changed

- 上游客户端收口到 `quanttide-core-toolkit/packages/go` `v0.1.0-alpha.4` 的 `upstream`：`internal/learn` 与 `internal/pay` 的 HTTP 请求、超时、查询参数/请求头与错误解析改用 `upstream.Client`（`DoJSON` / `DoRaw` / 原始请求体 `RawBody`）
- `internal/learn` 只保留 DTO、错误映射与 60 秒读缓存；`internal/pay` 只保留 DTO、服务令牌来源（含 401 强制刷新重试）与错误映射；对外路径、载荷与错误码不变

## [0.5.0-alpha.3] - 2026-12-19

### Changed

- 接入 `quanttide-core-toolkit/packages/go` `v0.1.0-alpha.1`：响应/错误体改用 `httpx`（`WriteJSON`/`WriteRaw`），环境变量改用 `config.Env`，CORS 委托 `httpx.CORS`，路由与启停改用 `server.App`（`Healthz` / `Use` / `Run` + SIGINT/SIGTERM 优雅停机）
- 删除本地 `writeJSON` / `writeJSONBytes` / `getEnv` 与 `internal/middleware`；对外路径、载荷与错误体（扁平 `{"error":"..."}`）不变
- 阿里云 OSS SDK 对齐 `v3.0.2`（随 quanttide-core 依赖）

## [0.5.0-alpha.2] - 2026-12-19

### Fixed

- 众包任务上游路径去掉 `/api` 前缀：qtcloud-crowd provider 路由统一为 `/tasks`，qtclass 侧 `HTTPCrowd` 改读 `<API_BASE>/qtcloud-crowd/tasks?status=published`
- 同步 README、AGENTS、ROADMAP、API 文档、开发指南与测试 mock 路径

## [0.5.0-alpha.1] - 2026-12-19

### Removed

- 下线任务侧车 `crowd/tasks.json` 与回退路径：provider 不再读取 OSS 侧车任务，`Source` 的 `tasks` 键移除
- 移除仓库内容同步快照 `tests/fixtures/content/crowd/tasks.json`；线上 OSS 对象 `oss://qtclass-provider/crowd/tasks.json` 已备份至 `_backup/2026-12-19/` 并删除
- 众包任务不可用/数据不合约时不再回退侧车，`/tasks` 与 `/content` 直接回 503（单一事实源 = qtcloud-crowd）

### Changed

- 众包任务读取改为唯一来源 qtcloud-crowd `published` 列表（`internal/content/crowd.go`）；本地开发与测试由 `NewDirCrowd` 读取合成夹具 `tests/fixtures/sample-content/crowd/tasks.json`（仅本地模式，不参与生产）
- 侧车分组收敛为 `course/` `learn/`；同步 README、AGENTS、CONTRIBUTING、API 文档、开发指南、Terraform 注释与 ROADMAP

### 破坏性

- 众包云不可用时，`/tasks` 与 `/content` 由「侧车兜底返回旧任务」改为 503；依赖侧车兜底的部署需确认 qtcloud-crowd 可达

## [0.4.5-alpha.5] - 2026-12-19

### Added

- 任务源接入 qtcloud-crowd provider：生产环境从 `<API_BASE>/qtcloud-crowd/tasks?status=published` 读取众包任务定义（`internal/content/crowd.go`），按 qtclass 任务书契形校验（`slug` / `title` / `description` / `detail`，`detail` 缺字段或仍为旧 `id/content/acceptance_criteria` 形状判为无效）
- 众包任务客户端超时 5 秒、缓存 60 秒、失败陈旧降级与 60 秒失败冷却（避免上游不可用时每请求等满超时）；众包不可用或数据不合约时回退侧车 `crowd/tasks.json`（迁移期兜底，保证线上实践货架不断供）
- 任务定义与学员进度仍分离：众包生命周期 `status` 不进入任务定义，`taskProgress` 默认 `todo`（进度后续归学习云）
- `Config.CrowdBase()` 从 `QTCLASS_API_BASE_URL` 派生 `/qtcloud-crowd`；`GET /tasks` 与 `GET /content` 的 tasks 统一走同一任务源
- 单测覆盖众包任务拉取与字段截取、旧形状拒绝、陈旧降级、主源切换与侧车回退

### Changed

- `/tasks` 与 `/content` 的 tasks 由「侧车静态快照」改为「众包 published 任务为主、侧车兜底」，外部载荷与 `version=3` 不变（非破坏性）
- 更新 `README.md`、`AGENTS.md`、`docs/api-references/provider.md`、`docs/dev-guide/provider.md`、`manifests/terraform` 注释与 `ROADMAP.md`

## [0.4.5-alpha.4] - 2026-12-19

### Added

- 课堂消费：`GET /learn/quote` 按 `product_id` 或 `course+lesson`（派生 `lesson:{course}:{lesson}`）读取 qtcloud-pay 商品定价
- 课堂扣费：`POST /learn/consume` 由服务端按商品取价并注入账户/客户，忽略客户端金额；订单号缺省按学员+商品派生幂等键，也支持 `order_id` / `Idempotency-Key`
- 管理员只读代理：`GET /admin/wallet`、`/admin/wallet/transactions|/coupons|/vouchers?customer_id=`，供 Studio 查看指定学员账目
- 运营发券幂等：`POST /admin/wallet/coupons|vouchers` 未带 `batch_no` 时回退取 `Idempotency-Key` 请求头

## [0.4.5-alpha.3] - 2026-12-19

### Changed

- 下线静态服务凭据方案：移除 `QTPAY_API_BASE_URL` / `QTPAY_SERVICE_TOKEN`、`Config.PayToken` 与 `X-Service-Token` 发送逻辑；支付云基址改用 `QTCLOUD_PAY_API_BASE`
- 接入 qtcloud-auth 服务账号：新增 `QTCLOUD_AUTH_CLIENT_ID` / `QTCLOUD_AUTH_CLIENT_SECRET`，以 `client_credentials` 换取并缓存短期服务 JWT，调用 qtcloud-pay 改发 `Authorization: Bearer <service-jwt>`；401 刷新重试一次，未配置时支付路由回 503
- `manifests/terraform` 与 `.github/workflows/deploy-provider.yml` 删除 `qtpay_service_token` / `QTPAY_SERVICE_TOKEN`，注入 `QTCLOUD_PAY_API_BASE` 与 auth 服务账号凭据；同步 `README.md`、`docs/api-references/provider.md`、`docs/dev-guide/auth-pay.md`

### Added

- `internal/pay` 服务 token 来源：进程内缓存、过期前刷新、401 强制刷新重试；单测覆盖 token 获取/缓存/过期刷新/401 重试/缺配置 503

## [0.4.5-alpha.2] - 2026-12-19

### Added

- 支付代理（qtcloud-pay 接入）：新增 `internal/pay` 客户端与可选配置 `QTPAY_API_BASE_URL`、`QTPAY_SERVICE_TOKEN`（未配置时支付路由回 503 `pay unavailable`，既有接口与启动不受影响）
- 钱包代理：`GET /wallet`、`GET /wallet/transactions`、`GET /wallet/coupons`、`GET /wallet/vouchers`；按 `customer_id = sub` 经 pay `POST /customers/{customer_id}/account` 幂等查建账户，服务凭据走 `X-Service-Token`
- 交易代理：`POST /orders`（服务端注入 `account_id` / `customer_id`，`order_id` 缺失时取 `Idempotency-Key` 头）、`GET /orders/{id}`（校验订单归属）、`POST /pay`、`GET /pay/query/{id}`
- 运营发券代理：`POST /admin/wallet/coupons`、`POST /admin/wallet/vouchers`（`role=admin`，按 `customer_id` 定位账户）

### Changed

- `docs/dev-guide/auth-pay.md` 按 qtcloud-pay `0.1.0-alpha.17` 当前契约重核；`README.md` 与 `docs/api-references/provider.md` 补支付代理接口与环境变量
- `manifests/terraform/fc.tf` 清理已废弃的 `QTCLASS_STORE_DRIVER` / `QTCLASS_STORE_PATH`，增加 `QTPAY_API_BASE_URL` / `QTPAY_SERVICE_TOKEN` 注入变量

## [0.4.5-alpha.1] - 2026-12-18

### Removed

- 彻底移除课程侧车 `course/course-meta.json` 与 `course/lesson-display.json`；课程展示元数据与课时展示投影全部改由课程云实体提供（课程云 `provider/v0.2.5-alpha.1`）

### Changed

- `/courses` 与 `/content` 的展示字段直接读取课程云 `Course` / `Lesson` 实体字段（icon / badge / badgeClass / difficulty / audience / modules / stages、liteId / description / kicker / phase / lede / steps / tip / foot / type / duration）
- `/content` 下发口径收敛为课程云上架状态：`Course.online=true` 与 `Lesson.status=published`
- 内容快照与合成夹具移除两个侧车文件，展示字段合并进 `cloud/courses.json` / `cloud/lessons.json`；一致性守卫改为校验课程 `stages[].lessonIds` 外键

## [0.4.4-alpha.3] - 2026-12-18

### Changed

- 班级载荷透传学习云 Class 的 `created_at` / `updated_at`（`/cohorts`、`/content` 的 `cohorts` 与 `PUT /admin/cohorts/{id}` 响应）
- 内容侧车与课程云对齐：`lesson-display` 4 个课时标题同步课程云；`course-meta.summary` 同步课程云简介；补全 5 门已上架课程的 icon / badge / badgeClass / modules 与课时 `lessonMeta.type`，移除失真的时长与虚构在学人数
- 文档同步班级时间戳透传与课程目录示例

## [0.4.4-alpha.2] - 2026-12-18

### Removed

- 删除旧报名本地存储 `internal/store`（`file` / `oss` 驱动与 `learn/enrollments/` 读写）
- 删除旧本地报名 handler 与 `QTCLASS_STORE_DRIVER` / `QTCLASS_STORE_PATH` 配置
- 删除旧班级报名表查询辅助 `NewCohortLookup`

### Changed

- 班级写回在配置学习云时只走学习云 Class，不再先写侧车核心字段；侧车继续只保留展示投影
- README / 开发文档 / 维护指南同步学习云为班级与报名唯一事实源


## [0.4.4-alpha.1] - 2026-12-18

### Changed

- 班级核心字段与报名切换到学习云（`<API_BASE>/qtcloud-learn`）：`GET /cohorts`、`/content` 的 cohorts 由学习云 Class 与侧车展示投影按 id 合并，展示字段（`signup` / `note` / `sections`）仍留侧车
- `PUT /admin/cohorts/{id}` 改为更新学习云 Class（透传管理员 Bearer），响应合并侧车展示字段，不再写侧车核心字段
- `POST /enroll`、`GET /enrollments`、`GET /admin/enrollments` 代理学习云报名与名单，外部字段（`subject` / `username` / `cohortId` / `createdAt` / `created` / `counts`）保持不变
- 学习云读接口 60 秒缓存、超时 5 秒、失败陈旧降级，与课程云一致

### Added

- `internal/learn` 学习云客户端（班级、报名、学习者）
- `scripts/migrate-learn-management.py`：班级核心字段与报名迁移脚本，支持 dry-run、幂等与核对

### Deprecated

- 旧报名本地存储驱动（`QTCLASS_STORE_DRIVER` / `QTCLASS_STORE_PATH`、`learn/enrollments/`）退出写入链路，待收口删除

## [0.4.3] - 2026-12-18

### Added

- `GET /tasks`：众包任务定义（`{"tasks":[...]}`），复用 `/content` 的 tasks 装配、不含学员进度
- `PUT /admin/cohorts/{id}`：管理员局部更新班级并写回侧车 `learn/cohorts.json`；只改请求里出现的字段，状态 `recruiting → running → closed` 只进不退、逐级迁移由服务端守卫
- 侧车写入面：目录驱动临时文件 + rename 原子替换；OSS 驱动 `PutObject` 并同步刷新 60 秒缓存

### Changed

- 上架开关迁回课程云：`/content` 课程过滤改读课程云 `Course.online`，课时过滤改读课程云 `Lesson.status=published`；侧车 `course-meta.online` 与 `lesson-display.status` 退出事实源
- `/courses`（Studio 目录）只下发课程云 `Course.online=true` 的课程，与 Lite 同一上架口径；课程项保留 `online` 字段，移除「有 Studio 展示元数据才进目录」门槛，侧车展示元数据缺省由客户端兜底
- 课时展示投影仍须存在（`lesson-display` 只保留渲染投影，不再决定上架）
- 班级状态/字段写回改走 provider 接口（不再靠直改桶做常规修改）

## [0.4.3-alpha.2] - 2026-12-18

### Changed

- `/courses`（Studio 目录）改为只下发课程云 `Course.online=true` 的课程，与 Lite 同一上架口径；移除「有 Studio 展示元数据才进目录」门槛，侧车展示元数据缺省时由客户端兜底

## [0.4.3-alpha.1] - 2026-12-18

### Changed

- 上架开关迁回课程云：`/content` 课程过滤改读课程云 `Course.online`，课时过滤改读课程云 `Lesson.status=published`；侧车 `course-meta.online` 与 `lesson-display.status` 退出事实源（缺字段忽略）
- `/courses`（Studio 目录）课程项新增 `online` 字段，透传课程云 `Course.online`；未上架课程仍在目录中可见
- 课时展示投影仍须存在（`lesson-display` 只保留渲染投影，不再决定上架）

## [0.4.2-alpha.1] - 2026-12-18

### Added

- `GET /tasks`：众包任务定义（`{"tasks":[...]}`），复用 `/content` 的 tasks 装配、不含学员进度；给只需任务清单的客户端减负
- `PUT /admin/cohorts/{id}`：管理员局部更新班级并写回侧车 `learn/cohorts.json`；只改请求里出现的字段，`signup` / `note` / `sections` 等原样保留，可选字段空串清空；状态 `recruiting → running → closed` 只进不退、逐级迁移由服务端守卫（400/404/409/500/503）
- 侧车写入面：目录驱动临时文件 + rename 原子替换；OSS 驱动 `PutObject` 并同步刷新 60 秒缓存

### Changed

- 班级状态/字段写回改走 provider 接口（不再靠直改桶做常规修改）；写作口径与错误码见 README 与 `docs/api-references/provider.md`
- Studio 接入 provider 新增能力：能够读写班级数据并获取众包任务清单
- 新增端点需同步网关路由（父仓网关脚本）后外网可达

## [0.4.1] - 2026-12-16

### Changed

- `/content` 课程下发 `description`：取自课程云 `Course.description`（后台课程简介），空值时回退侧车 `course-meta.summary`；`summary` 保留同值作为旧 Lite 兼容别名

## [0.4.0] - 2026-12-15

### Changed （破坏性：/content version 2 → 3）

- 课堂课时内容收敛到课程云模型：每课时新增 `content`（`LessonContent`）、`scenes`（`Scene[]`）、`criteria`（`Criterion[]`）；`steps[].blocks` 课堂展示投影继续随 `/content` 下发（取自 `lesson-display`，无侧车步骤时回退为课件提示）
- 课程云读取面扩展 `LessonContent`：HTTP 调 `/lessons/{id}/scenes` 与 `/lessons/{id}/criteria`（60 秒缓存 + 陈旧降级）；目录直读读取 `cloud/scenes.json` 与 `cloud/criteria.json`
- 合成夹具补 `cloud/scenes.json`、`cloud/criteria.json` 并纳入键一致性守卫

### Changed （破坏性：/content version 1 → 2）

- `/content` 载荷把任务定义与学员进度拆开：`tasks` 不再带 `status`，进度单独下发为 `taskProgress`（`{taskSlug, status}`）；`version` 升 2
- 课堂课程下发来源与自身标识：`id`（课堂课程键）与 `sourceCourseId`（课程云 `Course.id`）；`track` 缺省回退课程云 `Course.level`
- 课堂课时下发 `id`（展示自身标识）与 `sourceLessonId`（课程云 `Lesson.id`）

## [0.3.0] - 2026-12-15

### Changed

- **课堂上架白名单由侧车控制**：`/content` 只下发 `course-meta.online=true` 的课程与 `lesson-display` 存在且 `status=published` 的课时；云上有但无投影或 `draft` 的课时不下发（不再自动兜底生成，深链也取不到）；Studio `/courses` 仍看云全量
- 真实数据迁移后：课堂 5 课 24 条已上架课时（`vibe-coding` 12 条新增档案课时默认 `draft` 不上架）

- **回灌：内容实体改从课程云聚合**——`/courses`、`/content` 的课程/课时实体来自课程云（`<API_BASE>/qtcloud-course` 的 `/courses`、`/lessons`，toolkit `go/v0.1.0`），qtclass 侧只留展示侧车：`course/course-meta.json`（展示/编排元数据）与 `course/lesson-display.json`（课时展示投影）；旧 `course/courses.json` / `lite-courses.json` / `lessons.json` 退出事实源
- 上游与缓存口径：课程云请求 5 秒超时、60 秒缓存，失败时陈旧降级；侧车保持 60 秒缓存 + 陈旧降级；无缓存才 503（不把上游失联伪装成内容不存在）；本地/e2e 新增 `QTCLASS_COURSE_DIR`（缺省 `ContentDir/cloud`）

### Added

- 合成夹具键一致性测试（`internal/content/consistency_test.go`）：同键必同名、`course` 外键必在册
- 课程模型统一决策文档 `docs/dev-guide/course-model-unification-2026-12-15.md`（键、显示名、`level` 映射、元数据侧车、课时正文形态、下发路径）

### Changed

- 测试夹具改为合成数据（`tests/fixtures/sample-content/`），单测与 e2e 不再读取 `tests/fixtures/content/` 内容同步快照

## [0.2.2] - 2026-12-10

### Changed

- **三份文档重写**：README 接口表补齐报名三个端点、环境变量单列、内容与存储分节；新增 CONTRIBUTING（目录职责、加端点连带清单、错误码口径、三处同笔发版）与 AGENTS（硬约束、连带清单、操作经验）
- README 删去会过期的内容快照描述（课程数、课时数、班级规模）——这些归 OSS，不写在文档里

## [0.2.1] - 2026-12-09

### Changed

- **OSS 桶内按云分组**：`content/` 平铺重排为 `course/`（courses、lite-courses、lessons、examples）、`learn/`（cohorts + 报名 `learn/enrollments/{班}/{sub}`）、`crowd/`（tasks），`auth/` 组本仓无对象（身份事实源在身份云）
- 对象键 = 本地目录相对路径，仓内测试快照同构分组
- API 契约与载荷不变，属内部结构变更

## [0.2.0] - 2026-12-09

### Changed

- **内容数据移出二进制**：删 `go:embed`，六份 JSON 从 `internal/content/data/` 移到 `tests/fixtures/content/`（测试快照，不进镜像、不被服务读取）
- 事实源改 OSS 桶 `qtclass-provider` 的 `content/` 前缀，运行时读取——60 秒缓存、取失败回退上一份、从没读到过才报错；任何一份缺失或为空整体 503，不给半份载荷
- 本地与 e2e 用 `QTCLASS_CONTENT_DIR` 目录直读，改文件立刻生效
- 报名守卫的班级表改从内容源读，内容失联回 503 而不是「班不存在」404

### Breaking

- 需注入 `QTCLASS_CONTENT_BUCKET`（terraform 已加）；内容源与 `QTCLASS_CONTENT_DIR` 都没配则启动失败

## [0.1.5] - 2026-12-09

### Fixed

- AI写作课示例分工改回：课时 1 古代（皇城根下面摊 × 落难女帝，撤回 0.1.3 误放课时 1 的现代示例）、课时 2 改现代（夜市面摊 × 落难女总裁，给两版一句话与新版扩写段）、课时 3 改设定（换那套规则）、课时 4 阅读（盲评，未动）

## [0.1.4] - 2026-12-09

### Changed

- **报名记录持久化到 OSS**：store 改 `Config{Driver, Path}` 双驱动（`file`/`oss`），生产 `QTCLASS_STORE_DRIVER=oss` 落数据桶 `qtclass-provider`
- 一条报名一个对象 `enrollments/{班}/{sub}`，同人同班同键天然幂等，无整份 JSON 读改写；列表只拿键
- 桶私有 + 阻止公共访问 + 版本控制 + SSE-OSS，FC 角色限本桶最小读写权限；凭证本地走 `OSS_ACCESS_KEY_*`、FC 角色注入 `ALIBABA_CLOUD_*`，无凭证启动即失败
- 读接口存储失联回 500 而非空列表。现网 /tmp 无存量（切换前经 `/admin/enrollments` 导出核对 0 条），无迁移

## [0.1.3] - 2026-12-09

### Changed

- AI写作课同步课程云 `fced3b7`：示例改「现代夜市摆摊 × 落难女总裁」（示范的一句话与那一段整段取自课程云），课时 1 改照示例走、自由组合挪到课时 3，课时 2 点明共用示例

## [0.1.2] - 2026-12-08

### Added

- **`GET /admin/enrollments` 后台报名视图**：全量明细 + 各班计数，管理员判定以身份云 `role=admin` 为准，普通登录账号 403

## [0.1.1] - 2026-12-08

### Added

- **班级报名 `POST /enroll` + 报名列表 `GET /enrollments`**：身份转 qtcloud-auth，记录落仓内单文件存储

## [0.1.0] - 2026-12-08

### Changed

- **正式定版**：内容与 `0.1.0-beta.2` 相同，仅时序转正；0.1.1 起进入功能增量（报名、后台视图）

## [0.1.0-beta.2] - 2026-12-08

### Added

- **`GET /content` 内容载荷**：课程、班级、示例、课时、任务一次下发，带 `version`（当前 1）；Lite 只留壳，五类数据全部由本服务提供
- 数据文件进仓：`lite-courses.json`、`examples.json`、`lessons.json`、`tasks.json`（`cohorts.json` 复用），各自成文件便于逐条改
- **跨域支持**：回显 Origin、允许 Authorization 头、OPTIONS 预检 204——浏览器 Web 客户端（课堂 Lite）直连的前提

## [0.1.0-beta.1] - 2026-12-08

### Changed

- **重写为仓内自持内容服务**：上游依赖收敛为 qtcloud-auth（唯一允许的上游），不再依赖课程云 / 学习云
- 内容数据文件进仓（`internal/content/data/`）：`courses.json` 与 studio 课程目录同源（契约逐字节兼容，Studio 无感），`cohorts.json` 自 lite 班级载荷导出
- `GET /courses`、`GET /cohorts` 原样下发仓内数据；新增 `GET /me`（Bearer 转发 qtcloud-auth `/userinfo`）；`GET /healthz` 保留

### Removed

- 课程云聚合与播放器端点（`/player-data`、`/courses/{id}/player`）：Studio 走本地资产兜底
- 学习云代理与完成回写（`/schedules|tasks|completions|learners`、`POST /progress`、`POST /proposals`）：本来就上游已断
- course-toolkit 领域模型依赖：构建不再拉外部 Go module

## [0.1.0-alpha.5] - 2026-08-27

### Changed

- 内容实体复用 course-toolkit（packages/go alpha.3）：type alias 替代 upstream 重复定义；课程域 URL 改引 Route* 常量与路径构造函数
- Dockerfile 构建首次引入外部 Go module（toolkit 公开仓库拉取）

## [0.1.0-alpha.4] - 2026-08-27

### Fixed

- 部署管线：qtclass-studio 桶为历史手动创建、不在 terraform 状态——追加 import 块纳管，消除 apply 时「桶名已被占用」冲突

## [0.1.0-alpha.3] - 2026-08-27

### Changed

- 客户端单依赖契约落地：学习云调用改经本服务代理（`POST /progress`、`POST /proposals`），Studio 环境变量收敛为 `QTCLASS_API_BASE_URL`；上游派生 `/qtcloud-course` 与 `/qtcloud-learn`
- **修复**：部署管线 studio.tf 的 `block_public_access` 参数不被 alicloud provider 支持——validate 挂起的根因

## [0.1.0-alpha.2] - 2026-08-27

### Added

- FC 部署管道：deploy-provider 工作流（质量门禁前置 → ACR 镜像构建 → Terraform Apply）+ manifests/terraform 统一基础设施栈新增 FC 资源（函数、HTTP 触发器、上游基址注入）——与 site/studio 静态托管同栈管理
- 移除独立 test-provider.yml——质量门禁并入部署工作流作为前置 job

## [0.1.0-alpha.1] - 2026-08-27

### Added

- 服务骨架：Go 标准库 + `/healthz`，FC 部署管道待配
- 播放器数据组装：聚合课程云 Course/Lesson/Scene/Criterion 四资源，输出 Studio 契约（segments 按 ID 数值排序串联、末段 finish、pathSteps 定位课时入口片段；随路径下发 criteria 关联组）
- 课程目录契约：`GET /courses` 输出 Studio course_service 形态
- 完成回写代理：`POST /completions` 透传认证至学习云；criterion_id 白名单校验 + learner × criterion 幂等（已有记录 PUT 翻状态）
- 质量门禁 CI（vet + 全量测试）
