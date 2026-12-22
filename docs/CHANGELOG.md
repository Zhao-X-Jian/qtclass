# CHANGELOG

文档站的版本记录。每次 `docs/*` tag 对应一次发布，条目按站点内容写。首版走预发布（alpha），稳定后再转正式。

## [Unreleased]

### Changed

- API 参考更新支付代理契约：`POST /orders` 服务端定价（必须带 `product_id`、拒绝客户端 `amount`），补 `GET /wallet` / `GET /wallet/transactions` / `GET /orders/{id}` 返回字段
- API 参考与 provider README 更新鉴权方式：本地 RS256 验签（公钥取身份云 `/jwks` 或静态公钥）、认证失败口径（`authorization_required` / `token_expired` / `auth_upstream_unavailable`）与管理端角色回查说明
- API 参考与开发指南更正 `/content` 课时 `sortOrder` 口径：取课程云 `/lessons` 返回顺序（课程蓝图摊平），不再声称取 `stages` 编排

## [0.1.0-alpha.4] - 2026-12-21

### Changed

- 容错口径更正：众包失败冷却与缓存 TTL 分开（缓存 60 秒、失败冷却 10 秒），传输错误重试一次

## [0.1.0-alpha.3] - 2026-12-21

### Changed

- API 参考与开发指南补记 `/content` 课时载荷的 `sortOrder`：课时顺序取课程云课程阶段编排，缺省退回课时短名排序

## [0.1.0-alpha.2] - 2026-12-10

### Changed
- 开发者指南排在 API参考之前：先看仓库结构与一次请求，再查端点字段

## [0.1.0-alpha.1] - 2026-12-10

### Added
- 文档站首版：介绍（课程体系、三个入口、课程云与学习云的分工）、用户指南（入口、学一门课、完成记录、账号）、API参考（沿用既有接口参考）、开发者指南（仓库结构、一次请求走哪几段、内容来源）。
