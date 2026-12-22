# Provider API 参考

qtclass provider 的 HTTP 接口清单。qtclass 是客户端唯一依赖的服务端：上游聚合课程云（qtcloud-course）的课程/课时/示例、学习云（qtcloud-learn）的班级与报名、身份云（qtcloud-auth）的账号信息，向 Studio / Lite / Site 交付内容契约与报名通道。本服务不设任何独立存储（无侧车）——所有数据以所属云为准。众包任务面（`/tasks` 与 `/content` 的 `tasks` / `taskProgress`）已随 Lite 实践页下线。

实现位于 `src/provider`，路由组装见 `src/provider/cmd/server/main.go`；设计决策见 `docs/dev-guide/provider.md`。

## 通用约定

- 请求与响应均为 JSON；错误响应统一为 `{"error":"..."}`（个别接口附带补充字段，见各接口）；
- 状态码：200 成功、201 新建、400 参数非法、401 未认证、403 无权限、404 资源不存在、409 状态冲突、500 服务端错误、502 身份上游不可用、503 内容不可用；
- 认证：只读接口（`/courses` `/content` `/cohorts`）与 `/healthz` 无需认证。
- 认证：`/me` `/enroll` `/enrollments` `/admin/enrollments` `/admin/cohorts/{id}` 以及支付代理路由（`/wallet*` `/orders` `/pay*` `/admin/wallet/*`）需 Bearer 访问令牌，其中 `/admin/*` 需 `role=admin`。
- 鉴权方式：令牌经本地 RS256 验签（公钥来自身份云 `/jwks`，`QTCLASS_AUTH_JWKS_URL` 或静态 `QTCLASS_AUTH_PUBLIC_KEY` 可覆盖），`sub` 取自令牌；管理端 `role=admin` 由身份云 `/userinfo` 判定（访问令牌当前不带角色 claim）；长期令牌（`qtpat_`）不走本地验签。
- 上游：`QTCLASS_API_BASE_URL` 派生身份云 `<base>/qtcloud-auth`、课程云 `<base>/qtcloud-course`、学习云 `<base>/qtcloud-learn`。
- 内容来源：本地夹具用 `QTCLASS_CONTENT_DIR`（`cloud/` 课程云导出）；生产课程云 / 学习云均经 `QTCLASS_API_BASE_URL` 派生上游读取。qtclass 不存副本、无侧车。
- 学习云读接口：60 秒缓存、超时 5 秒、失败陈旧降级。

## 内容接口（只读，无需认证）

### 课程目录

```http
GET /courses
```

Studio 课程列表的数据源形态。课程与课时实体（含展示字段与阶段编排）均来自课程云，按 `Course.stages` 编排：

```json
{
  "courses": [
    {
      "id": "production-internship",
      "name": "生产实习",
      "online": true,
      "icon": "🏭",
      "badge": "生产实习 · 微型创业",
      "badgeClass": "capstone",
      "desc": "走进真实业务",
      "meta": { "modules": 4 },
      "stages": [
        {
          "id": "weeks",
          "name": "四周任务",
          "lessons": [
            { "id": "production-internship-first-tasks", "title": "第一周：四条业务线各试用一遍" },
            { "id": "production-internship-week2-proposal", "title": "第二周：提案" }
          ]
        }
      ]
    }
  ]
}
```

字段说明：

- `id`：课程键，后续接口的路径参数；
- `name`：显示名（课程云 `title`，缺省回退课程键）；
- `online`：课堂货架上架开关，来自课程云 `Course.online`；目录只返回 `online=true` 的课程；
- `desc`：课程云描述；
- `stages`：阶段编排，来自课程云 `Course.stages`；无编排但有课时时，合成单阶段 `{id:"all", name:"课时"}`；
- `lessons[].duration` / `lessons[].type`：来自课程云 `Lesson` 实体字段，可缺省；
- `icon` / `badge` / `badgeClass` / `meta`：装饰与编排元数据，来自课程云 `Course` 实体，可缺省，由客户端缺省兜底；`meta.modules` 只取可核对的模块数，不存在的时长、在学人数不下发。

组装规则：

- 只返回课程云 `Course.online=true` 的课程；展示元数据不设出门槛，缺省由客户端兜底；
- 课时归属按课程键匹配，只下发属于该课程的课时；没有课程云 `stages` 且无课时的课程 `stages` 为空数组。

### Lite 内容载荷

```http
GET /content
```

Lite 页面的内容载荷——课程、班级、示例、课时四类一次拿全（`cohorts` 来自学习云 `GET /classes`）：

```json
{
  "version": 3,
  "courses": [
    {
      "id": "vibe-coding",
      "sourceCourseId": "<课程云 Course.id>",
      "name": "AI编程",
      "slug": "vibe-coding",
      "track": "通识",
      "level": "入门",
      "audience": "不会写代码、想把想法做成能玩的东西的人",
      "description": "借助 AI 助手的编程方式，零基础也能产出可用代码。",
      "summary": "借助 AI 助手的编程方式，零基础也能产出可用代码。",
      "modules": ["照着做", "换个壳", "自己设计", "拿出去"],
      "online": true
    }
  ],
  "cohorts": [],
  "examples": [],
  "lessons": [
    {
      "id": "production-internship-first-tasks",
      "sourceLessonId": "<课程云 Lesson.id>",
      "name": "production-internship-first-tasks",
      "course": "production-internship",
      "status": "published",
      "sortOrder": 1,
      "kicker": "生产实习 · 第 1 周",
      "phase": "四周任务",
      "lede": "这一周不考技能，只摸底……",
      "content": {
        "id": "<课程云 Lesson.id>",
        "courseId": "<课程云 Course.id>",
        "title": "第一周：四条业务线各试用一遍",
        "description": "四份测评是必做任务……",
        "status": "published",
        "criteria": ["<课时级 Criterion.id>"]
      },
      "scenes": [
        {
          "id": "<Criterion.id>",
          "lessonId": "<课程云 Lesson.id>",
          "title": "领任务：四个测评是必做，不是四选一",
          "slug": "…",
          "body": "Markdown 正文……",
          "choices": [],
          "sortOrder": 1,
          "criteria": ["<场景级 Criterion.id>"]
        }
      ],
      "criteria": [
        {
          "id": "<Criterion.id>",
          "lessonId": "<课程云 Lesson.id>",
          "title": "完成课时",
          "description": "完成本课时全部场景"
        }
      ],
      "steps": [
        {
          "num": 1,
          "title": "领任务：四个测评是必做，不是四选一",
          "do": "从实践页领任务……",
          "blocks": [
            { "kind": "note", "label": "四个站与各自的主路径", "lines": ["……"] }
          ]
        }
      ],
      "tip": "……",
      "foot": "……"
    }
  ]
}
```

字段说明：

- `version`：内容载荷契约版本，当前 `3`；Lite 按它判断能否渲染，版本不认识时页面给提示，不猜字段；
- `courses` / `lessons`：按白名单装配（见下）；课堂课程/课时带自身 `id` 与课程云来源 `sourceCourseId` / `sourceLessonId`；
- `courses[].description`：课程简介，取自课程云 `Course.description`；`courses[].summary` 是兼容旧 Lite 的别名，值相同；
- `cohorts`：学习云 `GET /classes` 的班级实体（核心字段与展示投影 `note` / `sections` 都来自学习云）原样下发；报名入口只有一条——学习云报名（`POST /enroll` → `POST /classes/{id}/enrollments`），外部报名链接 `signup` 已下线，云端班级数据里不再携带；
- `examples`：课程云 `Course.examples` 实体的展示投影（装配时补上 `course` 键，只汇总已上架课程）。
- 众包任务面已下线：载荷不再有 `tasks` / `taskProgress`（两个键均已移除）。

组装规则（课堂货架白名单）：

- 课程：课程云 `Course.online=true` 才下发；展示与编排字段（`level` → `track`、`difficulty` → `level`、`audience`、`modules`、`description` → `description`/`summary`）直接取自课程实体；
- 课时：课程云 `Lesson.status=published` 才下发——`draft` 课时不下发，列表与深链都取不到；
- `lessons[].content / scenes / criteria` 为课程云课时内容（`LessonContent / Scene / Criterion`），场景与验收随课程云下发；
- `lessons[].steps` 为课堂侧展示步骤（来自课程云 `Lesson.steps`，含 `blocks`），用于课堂 Lite 的分步正文与复制块；空时回退为课件提示；
- `lessons[].status` 取自课程云 `Lesson.status`（能出现在载荷里的都是 `published`）；
- `lessons[].sortOrder` 是课堂课时顺序，直接沿用课程云 `/lessons` 的返回顺序（课程云按课程蓝图摊平：章序 → 章内序）；qtclass 不再按 `Course.stages` 重排（`stages` 只用于 Studio 阶段编排，不承担课时顺序）。课堂 Lite 按它排序，不再按课时短名猜先后；缺 `sortOrder` 的旧载荷退回短名排序。

### 班级

```http
GET /cohorts
```

班级载荷（招生状态、限额、报名窗口）。全部字段（`id` / `course` / `name` / `status` / `start` / `quota` / `window` / `apply` / `note` / `sections` / `created_at` / `updated_at`）直接取自学习云 `GET /classes` 并原样下发。报名入口统一为 `POST /enroll`，载荷不带外部报名链接 `signup`：

```json
[
  {
    "id": "ai-programming-1",
    "course": "vibe-coding",
    "name": "首期",
    "status": "recruiting",
    "quota": "免费 3~5 名",
    "window": "免费班 11 月 23 日起开放",
    "apply": "按第 1 课交成品：自己上线的游戏网址，附一段制作说明"
  }
]
```

- 报名守卫由学习云按 `id` 与 `status` 判定（见 `POST /enroll`），其余字段透传给客户端；
- `status` 为 `recruiting` 的班才可报名；三态取值 `recruiting` / `running` / `closed`。

## 身份与报名（需认证）

### 当前登录人

```http
GET /me
Authorization: Bearer <token>
```

返回身份云 `/userinfo` 的账号对象（字段与身份云一一对应）：

```json
{
  "sub": "user-001",
  "username": "alice",
  "email": "alice@example.com",
  "nickname": "Alice",
  "picture": "https://…",
  "role": "",
  "updated_at": "…"
}
```

- 令牌有效性由鉴权中间件本地 RS256 验签；账号资料仍回查身份云 `/userinfo`，`role` 为平台角色（`admin` 或空）；
- 认证失败见下方「认证失败口径」。

### 报名一个班

```http
POST /enroll
Content-Type: application/json
Authorization: Bearer <token>

{ "cohortId": "ai-programming-1" }
```

- 代理学习云 `POST /classes/{id}/enrollments`，透传调用方 Bearer；报名身份取自身份云 `sub`；
- 只有 `status=recruiting` 的班能报，已开班 / 已结课一律拒绝并回实际状态；
- 幂等：同一人同一班重复提交返回既有记录，`created=false`，不堆积新记录。

新建返回 201：

```json
{
  "enrollment": { "subject": "user-001", "username": "alice", "cohortId": "ai-programming-1", "createdAt": "…" },
  "created": true
}
```

已报过返回 200，`created` 为 `false`。

错误：

| 状态码 | `error` | 说明 |
|--------|---------|------|
| 400 | `invalid body` / `cohortId required` | 请求体非法或缺 `cohortId` |
| 401 | 见「认证失败口径」 | 缺少或无效凭据 |
| 404 | `cohort not found` | 班级表无此班 |
| 409 | `cohort not open for enrollment` | 非招生中，响应附 `status` 为实际状态 |
| 503 | `content unavailable` | 学习云读不到或写入失败（不伪装成「班不存在」） |

### 我的报名

```http
GET /enrollments
Authorization: Bearer <token>
```

当前登录人的全部报名（代理学习云 `GET /enrollments`，按报名先后），判断「已报名」用：

```json
{ "enrollments": [ { "subject": "user-001", "username": "alice", "cohortId": "ai-programming-1", "createdAt": "…" } ] }
```

### 后台报名视图

```http
GET /admin/enrollments?cohortId=ai-programming-1    # cohortId 可选
Authorization: Bearer <token>
```

全量报名，需身份云 `role=admin`（普通登录账号 403）。代理学习云 `GET /enrollments`（`cohortId` 映射为 `class_id`），并借 `GET /learners` 把 `learner_id` 映射回身份云 `sub`（历史无身份账号的学习者回退为 `learner_id`）；同时回各班报名数：

```json
{
  "enrollments": [ { "subject": "user-001", "username": "alice", "cohortId": "ai-programming-1", "createdAt": "…" } ],
  "counts": { "ai-programming-1": 12 }
}
```

- `counts` 为各班报名数（班级 id → 条数），不受 `cohortId` 过滤影响；
- 管理员判定：先看令牌 claims 的 `roles`，无时回查身份云 `/userinfo` 取 `role`；本服务不维护管理员名单。

### 更新班级

```http
PUT /admin/cohorts/{id}
Content-Type: application/json
Authorization: Bearer <token>

{ "status": "running", "quota": "免费 5 名", "start": "" }
```

管理员局部更新一个班级：透传调用方 Bearer 调用学习云 `PUT /classes/{id}`；只改 body 中出现的字段（`course` / `name` / `status` / `start` / `quota` / `window` / `apply`）；未知字段 400；`start` / `quota` / `window` / `apply` 传空串表示清空；响应即学习云返回的班级实体（`signup` / `note` / `sections` 等展示字段随 Class 返回）。

状态三态只进不退、逐级迁移由服务端守卫：`recruiting → running → closed`，同状态提交（只改字段）合法。返回更新后的班级对象。

错误：

| 状态码 | `error` | 说明 |
|--------|---------|------|
| 400 | `invalid body` / `invalid status` | 请求体非法、未知字段、必填字段为空；状态不在三态内 |
| 401 | 见「认证失败口径」 | 缺少或无效凭据 |
| 403 | `admin required` | 非管理员 |
| 404 | `cohort not found` | 班级表无此班 |
| 409 | `invalid status transition` | 状态回退或跳级，响应附当前 `status` |
| 500 | `cohort not saved` | 学习云写入失败 |
| 503 | `content unavailable` | 上游读不到（不伪装成「班不存在」） |

### 认证失败口径

认证失败统一为 `{"error":"..."}`：

| 状态码 | `error` | 触发 |
|--------|---------|------|
| 401 | `authorization_required` | 缺少凭据、签名不符或令牌格式无效 |
| 401 | `token_expired` | 访问令牌已过期 |
| 502 | `auth_upstream_unavailable` | 身份云故障（仅 `/me` 资料与管理员角色回查 `/userinfo` 时；本地验签不产生 502） |

- 401 / 403 带 RFC 6750 `WWW-Authenticate`（缺凭据 `Bearer`，无效 / 过期按错误类型给 challenge）；
- 令牌撤销（`token_revoked`）本地验签无法识别——访问令牌是无状态 JWT，撤销在过期前不生效；
- 长期令牌（`qtpat_`）不走本地验签，认证一律 401。

## 支付代理（qtcloud-pay）

需登录（`Authorization: Bearer <qtcloud-auth token>`）；provider 用 qtcloud-auth 服务账号（`client_credentials`）换取的短期服务 JWT 以 `Authorization: Bearer` 调用 qtcloud-pay，身份键取自身份云 `sub`（等于 pay `customer_id`）。未配置 `QTCLOUD_PAY_API_BASE` 或 `QTCLOUD_AUTH_CLIENT_ID` / `QTCLOUD_AUTH_CLIENT_SECRET` 时支付路由回 `503` `{"error":"pay unavailable"}`，不影响既有接口。

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/wallet` | 账户与余额；按 `customer_id = sub` 幂等查建账户（pay `POST /customers/{customer_id}/account`） |
| GET | `/wallet/transactions` | 交易流水，透传 `limit` / `offset` |
| GET | `/wallet/coupons` | 优惠券列表 |
| GET | `/wallet/vouchers` | 代金券列表 |
| POST | `/orders` | 下单并结算：必须带 `product_id`，服务端按商品目录取价并拒绝客户端 `amount`（400 `amount not allowed`）；`account_id` / `customer_id` 由服务端注入，`scope` 取商品目录；`order_id` 缺失时取 `Idempotency-Key` 或 `X-Idempotency-Key` 请求头，两者都无回 400 |
| GET | `/orders/{id}` | 订单查询；订单归属不是当前登录人时回 404 `order not found` |
| POST | `/pay` | 透传 qtcloud-pay `POST /pay`（body 含 `order_id` / `amount` / `subject` 等） |
| GET | `/pay/query/{id}` | 映射到 qtcloud-pay `GET /query/{order_id}` |
| POST | `/admin/wallet/coupons` | 按 `customer_id` 给指定学员发优惠券（需 `role=admin`）；其余字段透传 pay `/accounts/{id}/coupons` |
| POST | `/admin/wallet/vouchers` | 按 `customer_id` 给指定学员发代金券（需 `role=admin`）；未带 `batch_no` 时取 `Idempotency-Key` |
| GET | `/admin/wallet` | 管理员按 `customer_id` 查看指定学员账户与余额 |
| GET | `/admin/wallet/transactions` | 管理员按 `customer_id` 查看指定学员交易流水 |
| GET | `/admin/wallet/coupons` | 管理员按 `customer_id` 查看指定学员优惠券 |
| GET | `/admin/wallet/vouchers` | 管理员按 `customer_id` 查看指定学员代金券 |
| GET | `/learn/quote` | 课堂消费报价：`product_id` 或 `course+lesson` 从 qtcloud-pay 商品目录取价（`lesson:{course}:{lesson}`） |
| POST | `/learn/consume` | 课堂消费扣费：登录学员按课程/课时消费，服务端按商品取价并注入账户/客户，忽略客户端金额；订单号缺省按 `sub+商品` 派生幂等 |

- 金额与载荷形状按 qtcloud-pay 当前契约透传（订单 `amount` 为结构化 `money.Money`：`{"amount": 整数分, "currency": "CNY"}`；渠道 `/pay` 的 `amount` 为元）。
- **消费记录契约**（透传 pay，Lite 钱包页按此渲染）：
  - `GET /wallet`：`{id, customer_id, balance: money.Money}`；
  - `GET /wallet/transactions`：`{account_id, transactions: [{id, account_id, type, amount: money.Money, balance_after: money.Money, order_id?, note?, created_at}]}`，`type` 取值 `recharge` / `consume` / `refund` / `issue` / `redeem`（Lite 分别展示为充值 / 消费 / 退款 / 发券 / 核销）；
  - `GET /orders/{id}`：`{id, customer_id, account_id, product_id?, scope?, amount: money.Money, status: created|settled, settle_detail?, created_at, settled_at?}`；订单归属不是当前登录人时回 404。
- 错误口径：pay 的 400 / 404 / 409 / 422 原样透传；pay 401 / 403 统一回 `502` `{"error":"pay authorization failed"}`；其他上游故障回 `502` `{"error":"pay upstream unavailable"}`；网络不可达或未配置回 `503` `{"error":"pay unavailable"}`。
- 支付渠道异步通知回调（pay F3/T5）尚未接入，当前闭环依赖钱包记额度与余额/券结算。

## 健康检查

```http
GET /healthz
```

返回纯文本 `ok`。

## 尚未提供的能力

以下能力当前未接入，勿在客户端依赖：

- **播放器数据**（`GET /courses/{id}/player`、`GET /player-data`）：尚未恢复，Studio 暂用本地资产兜底；
- **学习云接入**（班级 / 学习成果、进度与立项代理）：按新模型（`Class` / `Learner` / `LearnArtifact`）接入，不恢复旧的 `POST /completions`、`criterion_id` 记账。

现状与设计见 `docs/dev-guide/provider.md`。
