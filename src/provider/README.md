# qtclass-provider

qtclass 的数据面，应用侧集成层：**只做聚合，不自持内容、不设侧车存储**。**课程 / 课时 / 示例（含展示与编排投影）来自课程云 API**（`<API_BASE>/qtcloud-course`）；**班级（含 `signup` / `note` / `sections` 展示投影）与报名来自学习云**（`<API_BASE>/qtcloud-learn`）；**众包任务定义唯一来自 qtcloud-crowd 的 `published` 任务**（`<API_BASE>/qtcloud-crowd/tasks?status=published`，不可用时回 503）；身份转发 qtcloud-auth。二进制不带内容数据——改内容与展示投影走对应云，不改代码、不发版。

## 运行

```bash
# 生产形态：三个上游都经 API 网关（<API_BASE>/qtcloud-course、qtcloud-learn、qtcloud-crowd）
LISTEN_ADDR=:8080 \
QTCLASS_API_BASE_URL=https://api.quanttide.com \
go run ./cmd/server

# 开发 / e2e：课程云导出与本地众包夹具走目录（改文件立即生效），学习云仍走上游
QTCLASS_CONTENT_DIR=../../tests/fixtures/sample-content go run ./cmd/server
```

## 环境变量

| 变量 | 默认 | 说明 |
|------|------|------|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLASS_API_BASE_URL` | `https://api.quanttide.com` | 网关基址，派生身份云 `qtcloud-auth`、课程云 `qtcloud-course`、众包云 `qtcloud-crowd` 与学习云 `qtcloud-learn` |
| `QTCLASS_CONTENT_DIR` | 空 | 本地夹具目录（`cloud/` 课程云导出 + `crowd/` 本地众包夹具），配了就用目录、免凭证；只给开发与 e2e |
| `QTCLASS_COURSE_DIR` | 空 | 本地课程云导出目录（`courses.json` / `lessons.json`）；配了 `QTCLASS_CONTENT_DIR` 但未配本项时用 `<ContentDir>/cloud` |
| `QTCLOUD_PAY_API_BASE` | 空 | 支付云基址（如 `https://api.quanttide.com/qtcloud-pay`）；与 qtcloud-auth 服务账号凭据同时配置才启用支付代理 |
| `QTCLOUD_AUTH_CLIENT_ID` / `QTCLOUD_AUTH_CLIENT_SECRET` | 空 | qtcloud-auth 服务账号凭据，以 `client_credentials` 换取短期服务 JWT；与支付云基址同时配置才启用支付代理 |

## 接口

公开只读，不校验令牌：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/courses` | 课程目录契约（`{"courses":[...]}`），Studio 目录与 Lite 共用 |
| GET | `/cohorts` | 班级载荷：学习云 `GET /classes` 的班级实体（核心字段与展示投影 `signup` / `note` / `sections` 都来自学习云），原样下发 |
| GET | `/tasks` | 众包任务定义（`{"tasks":[...]}`）：qtcloud-crowd `published` 任务唯一来源，不可用回 503；与 `/content` 的 tasks 同形、不含学员进度 |
| GET | `/content` | **Lite 内容载荷**：课程、班级、示例、课时、任务一次下发，带 `version`（Lite 按版本判断能否渲染） |
| GET | `/healthz` | 健康检查 |

登录后可用，`Authorization: Bearer <qtcloud-auth 签发的令牌>`：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/me` | 身份转发，回 qtcloud-auth `/userinfo` 的结果 |
| POST | `/enroll` | 报名一个班，body `{"cohortId":"..."}`；新建回 201，此前报过回 200 并带 `created:false` |
| GET | `/enrollments` | 当前登录人的报名列表（lite 判断「已报名」用） |
| GET | `/admin/enrollments` | 全量明细 + 各班计数，可带 `?cohortId=` 过滤；需身份云 `role=admin`，普通账号 403 |
| `PUT` | `/admin/cohorts/{id}` | 局部更新学习云 Class，响应即学习云班级实体；需 `role=admin`；状态只进不退、逐级迁移由学习云守卫 |

支付代理（需登录；未配置 `QTCLOUD_PAY_API_BASE` 或 qtcloud-auth 服务账号凭据时回 503 `pay unavailable`）：

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/wallet` | 当前登录人账户与余额；按 `customer_id = sub` 幂等查建 |
| GET | `/wallet/transactions` | 交易流水，透传 `limit` / `offset` |
| GET | `/wallet/coupons` | 优惠券列表 |
| GET | `/wallet/vouchers` | 代金券列表 |
| POST | `/orders` | 下单并结算；服务端注入 `account_id` / `customer_id`，`order_id` 缺失时取 `Idempotency-Key` 头 |
| GET | `/orders/{id}` | 订单查询，校验归属当前登录人 |
| POST | `/pay` | 发起微信 JSAPI / 支付宝网页支付（透传 qtcloud-pay `/pay`） |
| GET | `/pay/query/{id}` | 支付状态查询，映射到 qtcloud-pay `GET /query/{order_id}` |
| POST | `/admin/wallet/coupons` | 运营按 `customer_id` 发优惠券；需 `role=admin` |
| POST | `/admin/wallet/vouchers` | 运营按 `customer_id` 发代金券；需 `role=admin` |

`/enroll` 的拒绝面：班不在班级表里 404；班存在但不是 `recruiting` 回 409 并带实际 `status`；学习云读不到回 503——不把上游失联伪装成「班不存在」。

`PUT /admin/cohorts/{id}` 只改 body 中出现的字段（`course` / `name` / `status` / `start` / `quota` / `window` / `apply`，可选字段传空串清空），写入学习云 Class；`signup` / `note` / `sections` 等展示字段由学习云持有，本服务原样透传；未知班 404，非法状态 400，回退或跳级 409（`invalid status transition`），写失败 500，上游读不到 503。

## 数据来源（无侧车）

**qtclass 本仓不存任何内容数据，也没有自有 OSS 桶/侧车文件。** 所有字段以所属云为准：

| 数据 | 上游 | 取回方式 |
|------|------|---------|
| 课程 / 课时实体及展示投影（`icon` `badge` `difficulty` `audience` `modules` `stages`；`liteId` `kicker` `phase` `lede` `steps` `tip` `foot` `type` `duration`） | 课程云 | `<API_BASE>/qtcloud-course` 的 `/courses`、`/lessons` |
| 课程示例（`examples`：`title` / `action` / `url` / `note`） | 课程云 `Course.examples` | 同上（`/content` 下发时补上 `course` 键） |
| 课时场景与验收标准 | 课程云 | `/lessons/{id}/scenes`、`/lessons/{id}/criteria` |
| 班级（核心字段 + `signup` / `note` / `sections` 展示投影）与报名 | 学习云 | `<API_BASE>/qtcloud-learn`（`/classes`、`/enrollments` 等） |
| 任务定义（`slug` / `title` / `description` / `detail`） | 众包云 | `<API_BASE>/qtcloud-crowd/tasks?status=published`；不可用或不合契约回 503 |

**课堂上架由课程云控制**（课程云是内容库也是货架开关源）：
- 课程级：课程云 `Course.online=true` 才进课堂；
- 课时级：课程云 `Lesson.status=published`；`draft` 课时不会下发到 `/content`（深链也取不到）；
- 上架/下架与全部展示投影走课程云写入面；Studio `/courses` 只下发 `Course.online=true` 的课程（带 `online` 字段）。

课程云请求超时 5 秒、缓存 60 秒，拉取失败时用上一份好的（仅内存），从没成功过才 503；学习云读接口 60 秒缓存、失败陈旧降级（仅内存）。上游缺失或为空整体 503，不给半份载荷。班级状态与字段变更走管理员接口 `PUT /admin/cohorts/{id}`（写学习云 Class）。

测试与 e2e 用合成夹具 `../../tests/fixtures/sample-content/`：`cloud/` 是课程云导出（含示例），`learn/` 是学习云导出（班级），`crowd/` 是本地众包夹具。

## 存储

**本服务无自有持久化存储。** 班级与报名都在学习云 `qtcloud-learn`（provider 透传 Bearer，写接口由学习云校验 `role=admin` 与 `sub`）：

- 班级读：学习云 `GET /classes` 原样下发；
- 班级写：`PUT /admin/cohorts/{id}` 更新学习云 Class；
- 报名：`POST /enroll`、`GET /enrollments`、`GET /admin/enrollments` 代理学习云。

旧的本地报名 store、OSS 侧车桶（`qtclass-provider` 的 `course/examples.json`、`learn/cohorts.json`）与 `QTCLASS_CONTENT_BUCKET` / `QTCLASS_OSS_ENDPOINT` / `QTCLASS_STORE_*` 环境变量都已彻底清理；禁止再加回任何侧车存储。

读接口失败回 503 并带明确错误文案，不把「读不到」伪装成「0 条报名」。

## 路线与维护

施工顺序与未完成项见 `ROADMAP.md`；本包的目录约定、加端点流程、发版口径见 `CONTRIBUTING.md`；云回归与账号支付的取舍见 `docs/dev-guide/`。
