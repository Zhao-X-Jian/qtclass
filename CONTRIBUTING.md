# 维护指南 — qtclass

面向在本仓改代码、发版本的人（含 AI）。项目介绍见 [README.md](./README.md)，组件路线图见各 `src/*/ROADMAP.md`。

## 目录

| 路径 | 内容 |
|------|------|
| `src/site/` | 课堂 Site（对外介绍站） |
| `src/lite/` | 课堂 Lite（学员端，微信式外壳） |
| `src/studio/` | 课堂 Studio（导师/管理端，Flutter） |
| `src/provider/` | 内容与身份门面（Go，FC 部署） |
| `manifests/terraform/` | 网关后端的 FC 与镜像配置 |
| `tests/` | 集成验证脚本 |

**内容数据的归属**：课程、课时与示例（含展示与编排投影）归课程云 `qtcloud-course`；班级（含 `signup` / `note` / `sections` 展示投影）与报名归学习云 `qtcloud-learn`；众包任务定义归 `qtcloud-crowd`（**已下线**：qtclass-provider 不再聚合众包任务，`GET /tasks` 与 `/content` 的 `tasks` 已移除，对应 Lite 实践页一并下线）。**qtclass 不设侧车、不自持内容存储**（无自有 OSS 桶、无侧车 JSON、无 `go:embed`）——任何上游数据都从所属云经 API 聚合、下发。`src/lite/` 只留壳——页面、路由、样式、文案；不在 lite 里新增课程内容数据文件。改内容 = 改所属云的写入面（课程云 / 学习云），不改代码、不发版。

## 测试

三档，改动落在哪一档就跑到哪一档：

1. **单元/组件测试**：`cd src/lite && npm test`（vitest + Testing Library）、`cd src/studio && flutter test`、`cd src/provider && go test ./...`。
   **测试不用真实数据**：夹具一律用合成数据（`tests/fixtures/sample-content/` 或测试内联），字段形状照内容契约，不拿线上数据、真实站点或真实链接当夹具。lite 端验的是「provider 载荷形状 → lite 渲染」整条链路。
2. **集成验证**：`./tests/provider-lite-e2e.sh`（可选 `PORT` / `LITE_PORT` 改端口，`--keep-tmp` 留日志与截图）。
   一条命令走完：构建并启动 provider → 校验 `/content`（version、四类集合）、跨域预检（204 + 回显 Origin + 允许 Authorization）→ 以该 provider 为内容源构建 lite → 断言产物不含课程数据 → 无头浏览器渲染课堂页与课程主页，确认出现 provider 给的课程名与课时标题。
   **断言取 `/content` 实际返回值**，不写死条数；e2e 内容源用 `tests/fixtures/sample-content/`。改 provider 端点、改 lite 取数、改 `version` 时必跑。
3. **界面走查**：`./tests/run-tests.sh`（studio 桌面端，需图形环境）。

## 提交与发布

- 提交信息用 Conventional Commits：`feat(provider): …`、`fix(lite): …`、`docs: …`。
- 版本记录在各组件 CHANGELOG（`src/site/`、`src/lite/`、`src/studio/`、`src/provider/`），根 `CHANGELOG.md` 只在跨组件变更时记一笔。
- 发版三处同笔：`package.json`（或 Go 侧对应文件）+ 组件 CHANGELOG 定版 + tag；lite 用 `lite/vX.Y.Z`，provider 用 `provider/vX.Y.Z`。版本号由用户定。
- 每个 tag 必须建 GitHub Release（标题 = tag 名，正文取该版本 CHANGELOG 段；预发布勾 Pre-release）。只有 tag 没有 Release 算没发完。
- lite 的 CHANGELOG 历史上出现过重复的 `## [Unreleased]` 锚点，定版时锚定文件开头的 `# CHANGELOG\n\n## [Unreleased]`。
- lite 部署注入的环境变量（一律不带 `VITE_` 前缀，由 `vite.config.ts` 的 `injectEnv` 映射进产物）：`QTCLOUD_AUTH_BASE_URL`、`QTCLASS_API_BASE_URL`（缺它线上壳找不到内容源）、`QTCLOUD_LEARN_API_BASE_URL`（缺省取内容基址同域名下的 `/qtcloud-learn`）、`QTCLOUD_OPERATION_API_BASE_URL`（意见反馈网关，缺省生产）。
- 网关路由手工配并记录：`api.quanttide.com` 的路由由 `categories/quanttide-platform/scripts/api-gateway/deploy.sh` 维护，新增 provider 端点后要补一行并重跑该脚本。
