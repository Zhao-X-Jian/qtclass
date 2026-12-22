# ROADMAP — qtclass-provider

数据面，应用集成层：下游 Studio / Lite / Site；上游 **qtcloud-course**（课程 / 课时 / 示例，含展示与编排投影；唯一事实源在课程云 OSS，经课程云 API 提供）、**qtcloud-learn**（班级含展示投影与报名）与 **qtcloud-auth**（身份）；**qtcloud-crowd**（众包任务定义）已下线——v0.5.0-beta.3 起不再接入。**qtclass 只做多云聚合，不自持内容、不设侧车**。

**v0.1 里的角色 = 契约的落笔处之一，但接口不超前。** 模型未定不浇筑——本阶段只做两件事：把任务链路的模型定义收敛进一版契约，保持既有骨架运行。契约定型后，下方任务链路照契约施工。

已交付（运行中）：服务骨架、FC 部署管道；beta.1 重写为应用侧内容服务（`GET /courses|/cohorts` 原样下发、`GET /me` 转发 qtcloud-auth，学习云依赖与播放器/回写端点下线）；v0.2.0 内容移出二进制——数据不再编进镜像，provider 运行时读取（改内容只传 OSS，不发版），仓内只留内容同步快照；v0.2.1 桶内按云分组 `course/ learn/ crowd/`（`auth/` 组本仓无对象），键与仓内快照目录同构；测试夹具改为合成数据 `tests/fixtures/sample-content/`，测试不读内容快照；**v0.3.0（2026-12-15）回灌**——内容实体（Course / Lesson）改从课程云 API（`<API_BASE>/qtcloud-course` 的 `/courses` `/lessons`）读取，qtclass OSS 只留应用侧侧车 `course/course-meta.json`、`course/lesson-display.json`、`course/examples.json` 与 `learn/cohorts.json`、`crowd/tasks.json`；旧 `course/{courses,lite-courses,lessons}.json` 退出事实源并从桶清理（备份 `_backup/2026-12-15/`）；课程云桶 `source/` 旧 seed 素材同步归档；v0.4.5-alpha.1 起两个课程展示侧车（`course-meta.json` / `lesson-display.json`）彻底移除，展示元数据与课时展示投影归课程云实体。

## 版本计划

| 版本 | 状态 | 范围 |
|------|------|------|
| `0.5.0-beta.3` | 已发布（2026-12-22） | 侧车彻底移除、众包任务面下线、依赖收口；上游两云对齐正式版（课程云 `provider/v0.2.5`、学习云 `provider/v0.1.0`） |
| `0.5.0-beta.4` | 已发布（2026-12-22） | 统一 `AuthMiddleware`（本地 RS256 验签）、旧鉴权路径清理、`POST /orders` 服务端定价收敛、消费记录契约文档、`sortOrder` 修复与依赖收口 |
| `0.5.0-rc.1` | 已发布（2026-12-22） | 自 `0.5.0-beta.4` 晋级发布候选，无代码变更；待线上验收后定 `0.5.0` |
| `0.5.0-beta.5` | 规划中 · 条件项 | 支付回调白名单（待 qtcloud-pay F3/T5）与业务拍板后立项的条件项：报名校验余额/订单、课堂扣费校验学习云状态、价格进 `/content`（`version` v4）、支付配置启动必填 |
| `0.5.0` | 待定（rc 线验收后定版） | 契约冻结；此后非破坏性归 `0.5.x`、破坏性归 `0.6.0` |

原 `0.4.5` 非破坏性线未单独定版，全部改动并入 `0.5.0` 线；剩余条目压缩为一组 beta（`0.5.0-beta.4` / `beta.5`），不再单开 `0.5.x` / `0.6.0` 版本线；原实践领券条目挂起（见下）。

## v0.1：模型定义进契约（不铺接口）

- [ ] **任务书与任务实例分离**：任务书仓内版本化（修订 = 分叉、合稿 = 裁决），实例 = 派发记录——修订不改实例、回灌不丢轨迹。这是模板 / 实例第一刀在本仓的落点
- [ ] **状态表即流程定义**：五状态迁移逐个接口守卫，不允许绕过
- [ ] **criterion 挂载**：每任务一条判定；判定与反馈是实例侧事件，挂实例不挂任务书
- [x] **内容源与事实源定形**：内容实体与示例归课程云，班级（含展示投影）与报名归学习云 `qtcloud-learn`，任务定义归众包云；qtclass 无自有存储（侧车已彻底移除）
- [ ] **真实业务约束进契约**：任务关联订单来源；交付前经不同机器 / 系统验证；报名为周期性意愿确认；记录行动与其效果的对应关系

## 契约后：任务链路照契约施工

> 挂起（2026-12-22）：众包任务面与 Lite 实践页已下线，任务链路模型待重定后再施工。

「任务下发 → lite 取任务 → 交付 → 回写」经本服务即全部，客户端仍单依赖（studio 已单用户化，不设派发界面）：

- [ ] 任务下发：任务实例 → lite 拉取（按 learner 投影今日任务卡）
- [ ] 交付提交：lite 提交 → studio 批改面收取
- [ ] 任务状态回写：派发 / 提交 / 退回重做 / 通过，落仓内任务模型
- [ ] 单元并入任务：课程 = 任务序列，任务 = 小需求 + 动作 + 判定 + 反馈

## 账号与支付接入（版本规划）

身份统一走 qtcloud-auth（RS256 验签），支付走 qtcloud-pay，形成「身份 → 课程 → 学习 → 付费 → 发券」闭环；身份键 `sub` 同源直连（`auth.sub == learner.user_id == account.customer_id`），不建映射表。设计全文（架构、路由与代理表、概念映射、环境变量、风险与注意点）见 [`docs/dev-guide/auth-pay.md`](docs/dev-guide/auth-pay.md)。

版本归类：**`0.5.0` 定版前，剩余变更（含破坏项）全部压缩进 `0.5.0-beta.N` 一组 beta；`0.5.0` 正式版发布即冻结契约，此后非破坏性更新归 `0.5.x`、破坏性更新归 `0.6.0`**（原「非破坏性归 `0.4.5`、破坏性归 `0.5.0`」的两条线并入 `0.5.0` 线）。qtcloud-pay 侧待办统一归其 `0.1.0`，qtcloud-auth 侧服务身份能力归其 `0.1.5`（patch）。归类口径：新增接口/客户端/配置/文档/测试为非破坏性；替换既有接口鉴权链路、改变既有接口行为/错误码/载荷或提高配置必填为破坏性。

### [0.4.5] — 非破坏性更新（已并入 0.5.0）

本线未单独定正式版：alpha.1 的内容侧车移除、alpha.3 的 qtcloud-auth 服务 JWT、alpha.4 的课堂消费报价/扣费与管理端账目代理全部随 `0.5.0` 发布。下列未完成条目已编入 `0.5.0-beta.4` / `beta.5` 与「待重定（原实践领券，挂起）」。

#### Added

- [x] 新增 `internal/pay` 客户端：超时、JSON 请求、错误映射、mock 单测；钱包读不做陈旧缓存
- [x] 下线静态服务凭据方案：移除 `QTPAY_API_BASE_URL` / `QTPAY_SERVICE_TOKEN`、`Config.PayToken` 与 `X-Service-Token` 发送逻辑；支付云基址改用 `QTCLOUD_PAY_API_BASE`
- [x] 通过 qtcloud-auth 服务账号获取短期服务 JWT：新增 `QTCLOUD_AUTH_CLIENT_ID` / `QTCLOUD_AUTH_CLIENT_SECRET`，以 `client_credentials` 换取并缓存 token，调用 qtcloud-pay 改发 `Authorization: Bearer <service-jwt>`；401 刷新重试一次；未配置时支付路由回 503，既有接口与启动流程不受影响
- [x] 支付只读代理：`GET /wallet`、`GET /wallet/transactions`、`GET /wallet/coupons`、`GET /wallet/vouchers`
- [x] 钱包接口按 `customer_id = sub` 查询或幂等创建账户；使用现有身份查询取得 `sub`，不改既有令牌校验链
- [x] 交易代理：`POST /orders`、`GET /orders/{id}`、`POST /pay`、`GET /pay/query/{id}`
- [x] 按学习扣费、按交付发券的代理端点（`POST /orders` 余额/券结算；运营发券 `POST /admin/wallet/coupons|vouchers`）
- [x] 钱包、订单、扣费、发券的单测与 mock 上游测试
- [x] 服务 token 获取/缓存/过期刷新、401 重试、缺配置 503 与不再发送 `X-Service-Token` 的 mock 测试

#### Added（众包任务接入）

> 已于 2026-12-22 随 `0.5.0-beta.3` 下线（众包任务面与 `GET /tasks` 移除），以下为历史记录。

- [x] 任务源切到 qtcloud-crowd：生产从 `<API_BASE>/qtcloud-crowd/tasks?status=published` 读取 published 任务（2026-12-19 修复 `/api` 前缀），按 qtclass 任务书契形（`slug/title/description/detail`）校验；旧 `id/content/acceptance_criteria` 形状判无效
- [x] 众包任务客户端超时 5 秒、60 秒缓存、失败陈旧降级；众包不可用/不合约时回退侧车 `crowd/tasks.json`，迁移期不断供
- [x] 任务生命周期 `status` 与学员进度分离：`taskProgress` 默认 `todo`（进度后续归学习云）
- [x] `/tasks` 与 `/content` 统一任务源，外部载荷与 `version=3` 不变
- [x] 上线验证（2026-12-19）：qtclass-provider `alpha.5` 与 qtcloud-crowd-provider `alpha.5` 已部署；众包 `published` 返回 10 本任务书，qtclass `/tasks` 与 `/content` 正常下发（10 本，`version=3`）
- [x] 上线验证（2026-12-19）：qtcloud-crowd-provider `alpha.6`（无 `/api` 前缀）与 qtclass-provider `alpha.2` 已部署；`/qtcloud-crowd/tasks` 与 `/qtclass/tasks`、`/content` 正常（10 本，`version=3`）

#### Added（课堂消费）

- [x] 课堂消费定价读取：新增只读报价端点 `GET /learn/quote`（`product_id` 或 `course+lesson` → `lesson:{course}:{lesson}`，价格读 qtcloud-pay 商品目录）；价格字段不进 `/content`（进入 `/content` 归 0.5.0 version 升级）
- [x] 课堂扣费端点：`POST /learn/consume` 登录学员按课程/课时消费，服务端取价并注入 `account_id` / `customer_id`，不接受客户端金额；订单键按 `sub+商品` 派生（重复请求返回同一订单）；422 余额不足透传
- [x] 课堂消费 mock 单测：服务端定价、幂等重放、余额不足 422、券与代金券抵扣结算透传
- [x] 管理员只读代理：`GET /admin/wallet`、`/admin/wallet/transactions|/coupons|/vouchers?customer_id=`，供 Studio 查看学员余额、流水与代金券

#### Added（实践领券）

- [x] 运营手工发券补齐：`POST /admin/wallet/coupons|vouchers` 未带 `batch_no` 时回退取 `Idempotency-Key`，透传 `note` 与来源字段，管理员鉴权与测试保持

其余实践领券条目（交付触发点、自动发券、发券规则读取、领券 mock 单测）已随众包任务面与 Lite 实践页下线挂起，见「待重定（原实践领券，挂起）」。

#### Changed

- [x] 按 qtcloud-pay `0.1.0` 当前代码重核并更新 `docs/dev-guide/auth-pay.md`
- [x] 同步 `README.md` 接口表与 `docs/api-references/provider.md`
- [x] 清理 `manifests/terraform/fc.tf` 中已废弃的 `QTCLASS_STORE_DRIVER` / `QTCLASS_STORE_PATH`
- [x] pay 服务保持独立实例、独立数据库与独立部署，补所需环境变量注入说明
- [x] 更新 `docs/dev-guide/auth-pay.md`、`README.md`、`docs/api-references/provider.md`，删除静态服务凭据及 `SECRET_KEY` 作 Bearer 的过时描述
- [x] `manifests/terraform` 与 `.github/workflows/deploy-provider.yml` 删除 `qtpay_service_token` / `QTPAY_SERVICE_TOKEN`，注入 `QTCLOUD_PAY_API_BASE` 与 auth 服务账号凭据

#### Notes

- 依赖顺序：qtcloud-auth `0.1.5`（服务账号 + `client_credentials`）→ qtcloud-pay `0.1.0`（auth 服务 token 验签并下线 `SERVICE_TOKEN`）→ 本仓切换；依赖未就绪时支付代理保持未启用（503）。
- 不改变 `POST /enroll`、`GET /content`、`/me`、`/admin/*` 等既有接口的行为与错误口径。
- 前置条件未满足的条目保持未完成；本线改动随 `0.5.0` 发布。
- 客户端支付入口归各自版本线：Lite 课堂消费与实践领券（继续 `lite/v0.6` 线，首版 `lite/v0.6.2`）、Studio 运营发券与消费视图（继续 `studio/v0.3` 线，首版 `studio/v0.3.2`）、Site 仅同步展示价目（不加入消费与领券入口）。
- 管理端只读缺口：现有 `/wallet*` 只读当前登录人；Studio 需要按学员查看余额/流水/代金券/订单，provider 需补管理员只读代理（见 Studio 版本线）。

### [0.5.0] — beta 线（收口中，待定正式版）

当前已发布 `provider/v0.5.0-rc.1`（alpha.1 移除任务侧车与回退路径；alpha.3 接入 quanttide-core 核心框架：httpx / config / server；alpha.6 彻底移除侧车；beta.1 晋级 beta、契约冻结；beta.2 众包任务改按载荷 `status` 自过滤；beta.3 下线众包任务面；beta.4 统一鉴权中间件与 `POST /orders` 服务端定价收敛；rc.1 晋级发布候选，无代码变更）。上游两项已转正式版：课程云 `provider/v0.2.5`、学习云 `provider/v0.1.0`。

契约面（`0.5.0` 定版时冻结）：`GET /courses`、`GET /cohorts`、`GET /content`（`version: 3`，四类集合：课程 / 班级 / 示例 / 课时）、`GET /healthz`、`GET /me`、`POST /enroll`、`GET /enrollments`、`GET /admin/enrollments`、`PUT /admin/cohorts/{id}`、支付代理（`/wallet*`、`/orders`、`/pay*`、`/admin/wallet/*`）。

- [x] 彻底移除侧车（2026-12-21）：删除 OSS 侧车读写与 `QTCLASS_CONTENT_BUCKET` / `QTCLASS_OSS_ENDPOINT` / `QTCLASS_STORE_*`、terraform 侧车桶与 RAM 策略、仓内内容同步快照；示例归课程云 `Course.examples`，班级展示投影归学习云 `Class`；qtclass 不再有自有存储
- [x] 下线众包任务面（2026-12-22，v0.5.0-beta.3）：删除 `HTTPCrowd` / `DirCrowd` / `CrowdBase` 与 `GET /tasks` 路由；`/content` 不再带 `tasks` / `taskProgress`（`version` 仍为 3）；随 Lite 实践页（`lite/v0.6.2-beta.1`）同批下线。Studio 实践页原依赖 `/tasks`，现会报加载失败（待 Studio 侧处置）
- [x] 下线任务侧车 `crowd/tasks.json` 与回退路径：OSS 对象备份后删除、仓库快照删除、`Source` 移除 `tasks` 键；众包不可用时 `/tasks` 与 `/content` 回 503
- [x] 依赖收口（2026-12-22）：`quanttide-core-toolkit/packages/go` 升 `v0.1.0-alpha.6`（本仓用到的 `httpx` / `config` / `server` / `upstream` 包内容无变化）、`quanttide-auth-toolkit/packages/go` 升 `v0.1.3`（新增 `ErrorMapper` / `HTTPErrorWith` / `WriteHTTPErrorWith`，无破坏点）；`go vet` / `go test` 全过
- [x] 上游正式版对齐（2026-12-22）：课程云 `provider/v0.2.5`、学习云 `provider/v0.1.0`（契约冻结）；线上 `/content` 回 200（`version: 3`）
- [x] 文档收口：众包下线残留清理（`CONTRIBUTING.md` 的 `Source` 接口 / 目录表 / 夹具 / 数据归属，`ROADMAP.md` 版本计划与当前版本，`docs/dev-guide/auth-pay.md` 角色表）

剩余变更压缩为同一组 beta（`0.5.0-beta.4` / `beta.5`），不再另开版本线；`0.5.0` 正式版定版即冻结契约，此后对外行为变更（鉴权链、错误码、载荷、权限）才按「破坏性归 `0.6.0`」分线。

业务口径：付费不是买断课程，是记入账户额度、随学习进度逐次扣除、按交付发券；G、B 端维持询价洽谈，不走在线支付。

#### `0.5.0-beta.4` — 鉴权与订单收口（已发布 2026-12-22）

随本版带上 `/content` 课时 `sortOrder` 改按课程云 `/lessons` 返回顺序、依赖收口与消费记录契约文档。

- [x] 统一 `AuthMiddleware`（2026-12-22）：`internal/auth` 本地 RS256 验签身份云访问令牌（公钥缺省取 `<API_BASE>/qtcloud-auth/jwks`，`QTCLASS_AUTH_JWKS_URL` / `QTCLASS_AUTH_PUBLIC_KEY` 可覆盖），验签通过把 `sub` 与 claims 注入请求上下文；缺凭据 / 无效 401 `authorization_required`，过期 401 `token_expired`，本地验签不再出 502；长期令牌（`qtpat_`）不走本地验签
- [x] 既有 `/me`、`/enroll`、`/enrollments`、`/admin/enrollments`、`/admin/cohorts/{id}` 与支付代理路由统一接入新鉴权中间件（只读契约与 `/healthz` 公开）；管理员 `role=admin` 先看 claims `roles`，无时回查 `/userinfo`（访问令牌当前只签 `sub` / `aud` / `exp`）
- [x] 清理旧鉴权路径：移除各 handler 逐次 `UserInfo` 鉴权，失败口径收敛到 `internal/auth`；`/me` 资料与管理员角色回查保留 `writeAuthError` 映射
- [x] 既有 `POST /orders` 收敛为服务端定价并拒绝客户端任意 `amount`（2026-12-22）：必须带 `product_id`，按商品目录取价（`scope` 取商品目录，未知 / 未上架商品 404）；客户端传 `amount` 回 400 `amount not allowed`；`account_id` / `customer_id` 仍由服务端注入
- [x] 我的消费记录：`GET /wallet/transactions` 与 `GET /orders/{id}` 对外契约已在 API 参考补全返回字段（对齐 Lite 钱包页类型与单测）；provider 单测覆盖流水、订单归属与课堂消费，Lite 钱包页 / `pay` 服务测试覆盖消费流水展示

#### `0.5.0-beta.5` — 条件项（业务拍板后立项）

- [ ] 支付渠道异步回调白名单路由（自 beta.4 移入）：不走用户 JWT 鉴权，不暴露 `X-Admin-Token`（依赖 qtcloud-pay F3/T5；pay 尚无回调端点，待上游交付）
- [ ] 若报名需校验余额或订单：`POST /enroll` 增加付费/额度门槛，改变既有免费报名语义
- [ ] 若课堂扣费改为校验报名 / 班级进行中 / 课时进度：接入学习云状态校验，未满足条件的课时访问语义调整
- [ ] 若价格或支付字段进入 `/content`：载荷升级 `version`（如 v3 → v4），Lite 版本闸门同步升级
- [ ] 若部分支付配置改为启动必填（未配置即失败）：既有部署补环境变量

### 待重定（原实践领券，挂起）

众包任务面与 Lite 实践页已于 `0.5.0-beta.3` 下线；以下原挂在 `0.4.5` 线的条目挂起，待学习云 / 课程侧口径重定后再立项：

- [ ] 实践交付提交/验收写回经 qtclass-provider 转发 qtcloud-crowd（原众包链路已下线）
- [ ] 实践交付触发点：补齐或接入任务交付提交与验收状态回写（依赖任务模型与学习云对齐）；未接通前由运营在 Studio 手工验收并发券兜底
- [ ] 实践交付验收后自动发券：服务端以 qtcloud-auth 服务账号调用 qtcloud-pay `POST /accounts/{id}/vouchers`（`provider` 角色已具 `voucher:write`），批次号幂等 `practice:{taskSlug}:{sub}:{deliveryId}`；金额/scope/有效期来自发放规则，记录批次号 ↔ 交付记录
- [ ] 实践发券规则读取：从 qtcloud-pay `/admin/voucher-pricing-rules` 或 qtclass 配置读取「课堂实训任务」发行参数（当前档案：100 元、`scope=all`、奖励类型/渠道），接口化后供服务端发券使用
- [ ] 实践领券 mock 单测：验收通过发券幂等（重复验收不重发）、未通过不发、发放失败不阻断交付状态并记录可重试，钱包查券可见

## 云回归（回灌）

- **已回归（2026-12-15）**：课程内容实体（Course / Lesson / Scene / Criterion）以课程云 OSS 为唯一事实源，由 qtcloud-course API 提供给本服务（qtclass 不直读课程云桶）；回归缝 = 客户端契约不变，应用侧零改动（`provider/v0.3.0` + `lite/v0.5.9` + `studio/v0.2.4` 同批上线）。
- **待回归**：学习云按新设计接入——学习云管理**班级**与**学习成果**（学员作品，参考 lite.learn.cloud.quanttide.com），旧的 `Learner × Criterion → Completion` 记账模型废止；qtclass 经 `<API_BASE>/qtcloud-learn` 聚合班级与成果。
- **已回归（2026-12-19）**：任务模型对齐 qtclass 契约——qtcloud-crowd provider 改用 `slug/title/description/detail` 任务书契形，qtclass-provider 以众包 `published` 任务为唯一来源（副本与兜底已移除，0.5.0-alpha.1）。
- **已清理（2026-12-21）**：qtclass 侧车彻底退役（原 OSS 桶 `qtclass-provider` 的 `course/examples.json`、`learn/cohorts.json`）——示例归课程云 `Course.examples`，班级展示投影（`signup` / `note` / `sections`）归学习云 `Class`，qtclass 无自有存储。
- **待回归（续）**：实践交付提交/验收写回与学员进度归学习云。
- **已下线（2026-12-22）众包任务面**：`GET /tasks` 与 `/content` 的 `tasks` / `taskProgress` 移除，provider 不再读 qtcloud-crowd。此前（beta.2）发现 qtcloud-crowd 忽略 `?status`、置回 `pending` 照样下发，已改为按载荷 `status` 自过滤；随任务面下线，该过滤逻辑一并删除，众包 `?status` 过滤缺口不再是 qtclass 面的事。
- **禁令**：禁止侧车、禁止上游副本、禁止 `go:embed` 内嵌内容（见 `AGENTS.md`）；改内容与上架状态走课程云写入面，改班级与展示投影走学习云写入面。
- 学习云起步路径（回归后）：整合内容生产工具链 → HTML 教学原型试效果 → 蓝图试效果 → 基础数据就绪后链路跑通

## 远期

三端上游调用收敛至本服务，缓存视流量引入；先有真实痛点再立项。
