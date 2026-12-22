# 账号与支付接入设计

> 迁移说明：本文是原路线图篇里的设计全文（接口、路径、字段取自当时三个仓库的真实代码），路线图篇删除后落此存档，开工前须按当前代码重核一遍。
>
> 已作废、未收录的一段：原「现状盘点」写于 provider 重写（beta.1，2026-12-08）之前——那时 provider 还聚合课程云 / 学习云，`internal/upstream/`、`internal/handler/proxy.go`、`docs/api-references/provider.md` 都在重写中删除，据此写的端点与文件清单不成立。
>
> 阶段划分与勾选进度见 [`ROADMAP.md`](../../ROADMAP.md)。
>
> 2026-12-19 实施核对（provider/v0.4.5-alpha.3 ↔ qtcloud-pay/v0.1.0-alpha.18 ↔ qtcloud-auth/v0.1.5-alpha.1）：身份校验仍沿用 `/userinfo` 回查（本地 RS256 `AuthMiddleware` 属破坏性变更，归 `0.5.0`）；支付对接已切换为 qtcloud-auth 服务账号：provider 配置 `QTCLOUD_PAY_API_BASE` 与 `QTCLOUD_AUTH_CLIENT_ID` / `QTCLOUD_AUTH_CLIENT_SECRET`，以 `client_credentials` 换取短期服务 JWT，调 pay 时用 `Authorization: Bearer`，pay 按 `scope=pay:provider` 映射 `provider` 角色；账户查建走幂等 `POST /customers/{customer_id}/account`；订单金额按 pay 当前契约为结构化 `money.Money`（整数分）；支付渠道异步回调（pay F3/T5）尚未接入。
>
> 2026-12-22 实施核对（provider/v0.5.0-beta.4）：本地 RS256 `AuthMiddleware` 落地——`internal/auth` 验签身份云访问令牌（公钥缺省取 `<API_BASE>/qtcloud-auth/jwks`，可用 `QTCLASS_AUTH_JWKS_URL` 覆盖或 `QTCLASS_AUTH_PUBLIC_KEY` 静态公钥），`sub` 注入 context；只读契约与 `/healthz` 公开，其余接口统一接入；`/me` 资料与管理员 `role` 仍回查 `/userinfo`（访问令牌当前只签 `sub` / `aud` / `exp`，无角色 claim）；长期令牌（`qtpat_`）不走本地验签。

## 目标与范围

| 系统 | 仓库 | 在闭环中的角色 |
|:-----|:-----|:---------------|
| 课堂云 | `quanttide/qtclass` | 数据面，客户端唯一依赖的服务端；只做多云聚合、无自有存储（无侧车）：课程/课时/示例读课程云 API，班级/报名读学习云（原众包任务面已下线） |
| 身份云 | `quanttide/qtcloud-auth` | 统一登录、JWT 签发、用户与角色 |
| 支付云 | `quanttide/qtcloud-pay` | 账户账本、下单结算、支付渠道、发券 |

核心原则是 **ID 同源直连**：三系统共享同一个身份键。

```text
auth.userinfo.sub == learn.learner.user_id == pay.account.customer_id
```

不需要映射表或同步作业，学习侧与支付侧面对同一套稳定的 `sub` 身份空间。

## 目标架构

```text
Studio / Site / Lite 客户端
  │ ① 登录 POST /oauth/token（password 模式）
  │      └─▶ qtcloud-auth（身份底座，RS256）签发 access_token
  │ ② 业务请求 Authorization: Bearer <token>，sub 为身份键
  ▼
qtclass provider（校验 JWT，sub 注入 context）
  ├─ 课程/课时/示例 ──▶ qtcloud-course API（`<base>/qtcloud-course`，唯一事实源在课程云 OSS）
  ├─ 班级/报名 ──▶ qtcloud-learn（`<base>/qtcloud-learn`，Class / Enrollment）
  ├─ 身份 ──▶ qtcloud-auth（/userinfo 转发，现已有）
  └─ 钱包 / 订单 / 发券 ──▶ qtcloud-pay（账本、支付、发券）
```

- 客户端只依赖 qtclass provider，auth 与 pay 由 provider 代理聚合
- 身份键 `sub` 在 provider 校验后注入 context，向下游透传，或作为 `customer_id`

## 账号系统接入

### 服务端 JWT 校验

provider 当前对 auth 只做转发（`GET /me` 携带 Bearer 转发 `/userinfo`），业务接口自身不验签，需新增 `AuthMiddleware`：

- auth 已是 RS256 非对称签名，私钥 `JWT_PRIVATE_KEY` 在 auth 侧，公钥需在 qtclass 侧配置
- 配置项建议：`QTCLASS_AUTH_JWKS_URL`（auth 公钥端点）或 `QTCLASS_AUTH_PUBLIC_KEY`（base64(PEM) 单行，与 auth 一致以避免多行 env 问题）
- 校验通过后解析 claims，把 `sub` 注入 `request.Context`，供 handler 作为 `learner_id` 与 `customer_id`
- 行为对齐现有约定：缺失、无效、过期的 token 返回 401；只读契约（`/courses`、`/content`、`/healthz`）放行

### 客户端登录与续期

- `AuthApi` 已直连 qtcloud-auth（`POST /oauth/token`，password 模式），Site 与 Lite 复用同一登录入口即可，不必另写
- 利用 auth 已支持的 `refresh_token`（grant_type=refresh_token）做静默续期，避免学习或支付中途掉登录
- token 存储键尚未跨端统一：lite 已改用 `react-quanttide-auth` 的默认键 `quanttide-auth-jwt`，studio 仍是 `qtclass_token`——接入时按包默认键收敛

### 身份映射

| 下游 | 字段 | 取值 |
|:-----|:-----|:-----|
| 学习侧 learner | `user_id` | `auth.sub`——待 learner × criterion 落地后按 `sub` 建 learner，现 provider 无 learner 端点 |
| 支付云 account | `customer_id` | `auth.sub`（新建账户时传入） |

## 支付系统接入

### 业务闭环

> 学生付费不是买断课程，而是记入账户额度；费用随学习进度逐次扣除；运营按交付发放折扣券与代金券。

对应 pay 内部链路：付费 → 充值登记（recharge）或下单结算（order）→ balance → 按学习写 consume 交易 → 完成发 coupon 与 voucher。

### 新增 PayClient

仿 `internal/handler/me.go` 的上游转发做法，新增 pay 客户端与 handler：

```go
type PayClient struct {
    BaseURL string // 建议独立变量 QTCLOUD_PAY_API_BASE，避免与内容源耦合
    HTTP    *http.Client
}
// 透传 Authorization，封装 GET/POST 到对应路径
```

### 路由与代理

沿用现有 handler 的「客户端路径 → 上游路径」转发模式，新增支付路由：

| qtclass 路径 | 上游 pay 路径 | 说明 |
|:-------------|:-------------|:-----|
| `GET /wallet` | `POST /customers/{customer_id}/account` | 按 `customer_id = sub` 幂等查建账户并返回账户与余额 |
| `GET /wallet/transactions` | `GET /accounts/{id}/transactions` | 流水（透传 `limit` / `offset`） |
| `GET /wallet/coupons` | `GET /accounts/{id}/coupons` | 我的券 |
| `GET /wallet/vouchers` | `GET /accounts/{id}/vouchers` | 我的代金券 |
| `POST /orders` | `POST /orders` | 下单并结算；provider 注入 `account_id` / `customer_id`，`order_id` 缺失时取 `Idempotency-Key` 头 |
| `GET /orders/{id}` | `GET /orders/{id}` | 订单明细，校验归属当前登录人 |
| `POST /pay` | `POST /pay` | 发起支付，返回微信 JSAPI 或支付宝调起参数（body 用 snake_case） |
| `GET /pay/query/{id}` | `GET /query/{order_id}` | 支付状态查询 |
| `POST /admin/wallet/coupons` | `POST /accounts/{id}/coupons` | 运营按 `customer_id` 发优惠券（`role=admin`） |
| `POST /admin/wallet/vouchers` | `POST /accounts/{id}/vouchers` | 运营按 `customer_id` 发代金券（`role=admin`） |

三条接入要点：

- 钱包类路由需身份：provider 校验 JWT 取 `sub`，查建 `account(customer_id=sub)` 后转发
- 按学习扣费：完成回写（契约后的 criterion 回写）落库后，provider 调 pay 写一条 consume 交易，按课时金额分账，对齐 pay 测试中「两节课各扣 10000」的模式
- 按交付发券：学员完成课程或任务时，provider 或 Studio 运营端调 `POST /accounts/{id}/coupons` 或 `/vouchers` 发放

### 概念映射

| 课堂概念 | 支付云实体 | 备注 |
|:---------|:-----------|:-----|
| 课程或课时 | `Product`（订单 `ProductID`） | 付费对象 |
| 学员 | `Account`（`CustomerID = sub`） | 虚拟钱包 |
| 报名付费 | `recharge` 或 `order` 结算 | 记额度 |
| 学习进度 | `consume` 交易 | 逐次扣费，余额投影 |
| 交付完成 | `coupon` 或 `voucher` 发放 | 按交付发券 |
| 余额不足 | HTTP 422 | 拒绝结算，订单不落库 |

### 客户端钱包与支付入口

qtcloud-pay 的 lite 已验证做法：登录复用 qtcloud-auth，`customerId` 取 `userinfo.sub`。qtclass 三端新增 `PayApi`，复用 `AuthApi.token` 作为 Bearer，基址走 provider 代理：

```dart
class PayApi {
  final String baseUrl; // QTCLASS_API_BASE_URL（走 qtclass provider 代理）
  Future<Map> wallet() => _get('/wallet');
  Future<Map> createOrder({required String productId, required int amount}) =>
      _post('/orders', {'product_id': productId, 'amount': amount});
  Future<Map> pay(String orderId) => _post('/pay', {'order_id': orderId});
}
```

微信 JSAPI 与支付宝网页支付由 `/pay` 返回前端调起参数，客户端 SDK 拉起；钱包页（余额、流水、券）直接读 `/wallet*` 代理。

## 配置与部署

### 环境变量

- qtclass provider 新增：`QTCLOUD_PAY_API_BASE`（支付云基址）、`QTCLOUD_AUTH_CLIENT_ID` / `QTCLOUD_AUTH_CLIENT_SECRET`（qtcloud-auth 服务账号，`client_credentials` 换取短期服务 JWT）；`QTCLASS_AUTH_JWKS_URL` 或 `QTCLASS_AUTH_PUBLIC_KEY`（auth 公钥，用于 0.5.0 RS256 验签）
- qtclass provider 现有：`QTCLASS_API_BASE_URL`、`QTCLASS_AUTH_JWKS_URL`、`QTCLASS_AUTH_PUBLIC_KEY`、`QTCLASS_CONTENT_DIR`、`LISTEN_ADDR`
- qtcloud-auth 现有：`JWT_PRIVATE_KEY`、`ADMIN_TOKEN`、`DB_*`、`SMS_DRIVER`；服务账号经 `POST /admin/clients` 登记（`grant_types: ["client_credentials"]`、`scopes: ["pay:provider"]`、`audiences: ["qtcloud-pay"]`）
- qtcloud-pay 现有：`SECRET_KEY`、`AUTH_JWT_PUBLIC_JWK`、`AUTH_JWT_SERVICE_ISSUER` / `AUTH_JWT_SERVICE_AUDIENCE`、`DB_*`、渠道凭据（wechat/alipay），Bearer / `X-Admin-Token` 鉴权；服务 token 按 `scope=pay:provider` 映射 `provider` 角色

### 网关路由

统一入口 `api.quanttide.com` 已有 `/qtclass`、`/qtcloud-auth`、`/qtcloud-course`、`/qtcloud-learn`；新增 `/qtcloud-pay`，与 provider 内部 pay 基址保持一致。

### 基础设施

- 复用 `qtclass/manifests/terraform`（FC 或容器 + OSS 或 CDN + 网关），为 qtcloud-pay 增加 Provider、函数与路由资源，参考 pay 的 `Makefile` 与 Docker 部署
- 密钥分发：auth 公钥下发给 qtclass 与 pay，仅验签不可签发；qtclass 用 qtcloud-auth 服务账号换取短期服务 JWT 调 pay，pay 校验 `iss` / `aud` / `scope` / `exp` 并要求 401 与 403 fail-closed

## 风险与注意点

- JWT 算法：auth 已为 RS256，qtclass 校验必须用公钥，不能用共享 secret
- 幂等：pay 所有写接口都有幂等键（充值 `recharge:{voucher_no}`、退款、发券批次号、订单号），provider 调用需带稳定幂等键，避免重试重复入账
- 金额单位：pay 账本内部用整数分，当前 API 账本载荷为结构化 `money.Money`（`{"amount": 整数分, "currency": "CNY"}`）；渠道 `/pay` 金额仍为元，按上游实际契约透传
- 余额不足：pay 返回 422 且订单不落库，客户端需给出余额不足与充值引导
- 跨云一致性：完成回写触发发券属跨服务写，建议完成记录落库后异步或补偿发券，不把发券放进内容侧事务
- 安全：auth 与 pay 运维端点均 fail-closed（缺 token 或不匹配一律 403）；provider 转发只放行白名单路径，禁止把 `X-Admin-Token` 与管理端点透传给客户端

## 参考文件

- qtclass 服务端：`src/provider/README.md`、`cmd/server/main.go`、`internal/config/config.go`、`internal/handler/{me,enrollment,content}.go`、`internal/store/`
- qtclass 客户端：`studio/lib/services/auth_api.dart`、`learn_api.dart`、`course_data.dart`
- qtcloud-auth：README、`src/provider/cmd/server/main.go`
- qtcloud-pay：README、`docs/{index,account,order,billing}.md`
