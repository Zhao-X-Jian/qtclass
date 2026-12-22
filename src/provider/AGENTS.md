# AGENTS.md - provider

维护流程见 [CONTRIBUTING.md](./CONTRIBUTING.md)，接口与环境变量见 [README.md](./README.md)。

## 硬约束

- **明令禁止侧车（no sidecar）**。qtclass 只做聚合：不自建、不读取、不写入任何自有内容存储（OSS 桶、侧车 JSON、`go:embed` 内嵌一律禁止），也不保留上游数据的副本或回退兜底。所有数据必须来自所属云：
  - 课程 / 课时 / 示例（含展示与编排投影）→ 课程云 `qtcloud-course`（`<API_BASE>/qtcloud-course`）；
  - 班级（含 `signup` / `note` / `sections` 展示投影）与报名 → 学习云 `qtcloud-learn`（`<API_BASE>/qtcloud-learn`）。
  - 众包任务面（原 `qtcloud-crowd` 任务定义）已于 2026-12-22 下线，不再接入；不要再加回。
  上游缺字段就改上游云与它的契约，不许在 qtclass 另存一份；任何新增「侧车」「本地副本」「缓存落盘」「回退快照」的 PR 直接拒绝。
- **内容不进二进制**。没有 `go:embed`，杠上同一条：要改内容就改对应云，不改代码、不发版。
- **测试不用真实数据**：夹具一律用合成数据（`tests/fixtures/sample-content/` 或测试内联；`cloud/` 是课程云导出、`learn/` 是学习云导出），字段形状照契约，不拿真实站点或真实链接当夹具。
- **别在 provider 里改 lite 的文案、路由、样式**，也别在 lite 里加课程内容数据文件——lite 只留壳。
- **版本号由用户定**。不自行决定号段、不自行发布；预发布也要推 tag。

## 常见改动的连带清单

| 改什么 | 还要一起改 |
|--------|-----------|
| 加/改端点 | `internal/handler/` → `cmd/server/buildRouter`（需登录的用 `protect(...)`）→ README 接口表 → 网关路由 → CHANGELOG → 测试 |
| 载荷结构或 `version` | `internal/content/content.go` 的装配 → lite 侧解析 → e2e 断言 → CHANGELOG |
| 课程 / 课时 / 示例字段 | toolkit `packages/go/pkg` → 课程云 provider 契约（实体字段）→ 本仓 `internal/content/cloud.go` → 夹具 `cloud/courses.json` |
| 班级字段或展示投影 | 学习云 toolkit / provider 契约（`Class`）→ 本仓 `internal/learn/client.go` → 夹具 `learn/classes.json` |
| 鉴权方式或公钥 | `internal/auth/`（`tokenverify` + `jwks`）→ `internal/config`（`QTCLASS_AUTH_JWKS_URL` / `QTCLASS_AUTH_PUBLIC_KEY`）→ README / API 参考 / CONTRIBUTING 失败口径 → 测试（`internal/auth/authtest`） |
| 任务书字段 | 已下线（原 qtcloud-crowd → `internal/content/crowd.go` → 夹具 `crowd/tasks.json`，2026-12-22 移除） |
| 测试夹具 | `tests/fixtures/sample-content/` 与契约同构，按云分目录不强加新文件 |

## 发版

三处同笔，缺一不算发布：CHANGELOG 定版 → annotated tag `provider/vX.Y.Z` → GitHub Release（正文取 CHANGELOG 段，预发布勾 Pre-release）。发完从父仓更新子模块指针。

## 操作经验

- **上游三条线各自的口径**：课程云 / 学习云读不到回 503，写失败回 500，别混成一种错。班不存在是 404，班不在招是 409，状态回退/跳级是 409——几种错不许互相顶替。
- **本地起服务**用 `QTCLASS_CONTENT_DIR` 指本地夹具目录（课程云导出 `cloud/`，改文件立即生效）；学习云仍走上游（`QTCLASS_API_BASE_URL` 指向的 `qtcloud-learn`，测试用 mock）。
- **提交前跑**：`go vet ./...`、`go test ./...`；动了端点或取数再跑仓根 `./tests/provider-lite-e2e.sh`。
- **Dockerfile 与镜像**：多阶段构建，镜像只带二进制，不带内容数据；`GOPRIVATE` 是给自有 toolkit module 走的，别删。
