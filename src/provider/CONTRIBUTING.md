# CONTRIBUTING

qtclass-provider 的目录约定、改动流程与发版口径。项目介绍与接口表见 [README.md](./README.md)，施工顺序见 [ROADMAP.md](./ROADMAP.md)。

## 目录职责

| 路径 | 放什么 |
|------|--------|
| `cmd/server/` | 进程入口与路由组装（`buildRouter`）；新增端点在这里挂一行 |
| `internal/config/` | 环境变量集中读取与派生（`AuthBase`），别处不直接读 `os.Getenv` |
| `internal/auth/` | 本地 RS256 验签中间件与认证主体上下文（`authtest/` 为测试密钥与令牌工具） |
| `internal/content/` | 上游聚合与装配：`Source` 接口（`Courses` / `Cohorts` / `Content` / `UpdateCohort`），课程云与学习云两者装配；无自有存储 |
| `internal/learn/` | 学习云客户端（班级与报名） |
| `internal/handler/` | HTTP 处理器：内容下发、身份转发、班级/报名代理；不存数据、不读盘 |
| `docs/dev-guide/` | 设计取舍留档（云回归、账号与支付），一次决策一篇，带日期 |
| `../../tests/fixtures/sample-content/` | 合成测试夹具，与契约同构；`cloud/` 课程云导出、`learn/` 学习云导出；单测与 e2e 使用，不含线上内容 |

## 数据归属（禁止侧车）

**qtclass 只做聚合，不自持内容，不许有侧车。** 不新建任何自有桶、侧车 JSON、内嵌数据或上游副本；数据全部来自所属云：

- 课程 / 课时 / 示例（含展示与编排投影）→ 课程云 `qtcloud-course`；
- 班级（含 `signup` / `note` / `sections` 展示投影）与报名 → 学习云 `qtcloud-learn`。

- **改内容**：改对应云（走它的写入面 / API），不发版。qtclass 不存副本，也就不需要「同步快照」。
- **上游缺字段**：先改上游实体与契约，再到本仓加解码；不要在 qtclass 建临时侧车或回退副本——形成第二份事实源，一律拒绝。
- **不把内容塞回二进制**：没有 `go:embed`，也不再恢复。二进制里带内容等于「改一个字要发一次版」。

原众包任务面（`qtcloud-crowd` 任务定义、`GET /tasks`）已于 2026-12-22 下线，不再接入。

## 加或改端点

1. 处理器写在 `internal/handler/`，只依赖注入进来的 `content.Source` / 身份客户端；错误信息用固定英文串，前端按串判义。
2. 在 `cmd/server/buildRouter` 挂路由，方法写进 pattern（`GET /x`）；需登录的端点用 `protect(...)` 包住（只读契约与 `/healthz` 保持公开）。
3. 同步 `README.md` 的接口表，并在 `CHANGELOG.md` 记一笔；改了载荷结构或 `version` 要单独说明。
4. 网关路由手工配并记录：新增端点后要补一行并重跑网关脚本，否则外网不可达。
5. 补测试：新增端点至少覆盖未登录、无效入参与正常路径；错误码要与下面口径一致。

### 错误码口径

| 情形 | 状态 | `error` |
|------|------|---------|
| 未带或无效令牌 | 401 | `authorization_required`（签名不符 / 畸形 / 缺凭据） |
| 令牌已过期 | 401 | `token_expired` |
| 身份云故障（`/me` 资料与管理员角色回查） | 502 | `auth_upstream_unavailable` |
| 班不在班级表 | 404 | `cohort not found` |
| 班存在但不在招 | 409 | `cohort not open for enrollment`（带实际 `status`） |
| 上游内容读不到 | 503 | `content unavailable` |
| 上游写失败 | 500 | `cohort not saved` |

上游失联与写失败都不许伪装成「没有数据」：前者 503，后者 500。

## 测试

```bash
go vet ./...
go test ./...
```

**测试不用真实数据**：夹具一律用合成数据（`tests/fixtures/sample-content/` 或测试内联），按云分目录（`cloud/` 课程云导出、`learn/` 学习云导出），字段形状照契约，不拿真实站点或真实链接当夹具。学习云在测试里用 mock/fake，不读真实上游。

集成验证在仓根跑 `./tests/provider-lite-e2e.sh`——起 provider、校验 `/content` 与跨域预检、以其为内容源构建 lite、无头浏览器验渲染。改端点、改 lite 取数、改 `version` 必跑。

## 提交与发版

- 提交信息用 Conventional Commits：`feat(provider): …`、`fix(provider): …`、`docs(provider): …`。
- **发版三处同笔，缺一不算发布**：
  1. `CHANGELOG.md` 定版——把 `## [x.y.z] - 日期` 按倒序加到最上面，写清变更面（破坏性变更单列）。
  2. 打 annotated tag `provider/vX.Y.Z`；预发布（alpha / beta）照打，号里带后缀。
  3. 建 GitHub Release，正文取该版本 CHANGELOG 段；预发布勾 Pre-release，正式版不勾。
- 版本号由用户定，AI 不自行决定号段与是否发布。
- 发布后从父仓更新子模块指针。
