# qtclass 状态报告

> 更新日期：2026-12-22
> 仓库：quanttide/qtclass
> 最新 commit：见 `git log`
> 版本记录：`src/studio/CHANGELOG.md`、`src/lite/CHANGELOG.md`、`src/site/CHANGELOG.md`、`src/provider/CHANGELOG.md`

## Scope 状态

| Scope | 最新版本 | 状态 |
|------|---------|------|
| Studio (`src/studio`) | v0.3.2-alpha.2 | 已发布（预发布版） |
| Lite (`src/lite`) | v0.6.2-rc.2 | 已发布（发布候选，预发布版） |
| Site (`src/site`) | v0.2.1 | 已发布（正式版） |
| Provider (`src/provider`) | v0.5.0-rc.1 | 已发布（发布候选，预发布版）；`0.5.0` 正式版待验收后定（见 `src/provider/ROADMAP.md` 版本计划） |
| CLI | — | 无 |

### Studio

Flutter 课堂管理 + 互动播放器。数据经 provider（`QTCLASS_API_BASE_URL`）拉取，身份经 qtcloud-auth 登录（`QTCLASS_AUTH_API_URL`，Bearer token）；部署 `studio.class.quanttide.com`。v0.3.2-alpha.2 起下线工作台「实践」栏目（原依赖 provider `GET /tasks`，已随众包任务面移除）。

### Lite

学员面（React + Vite），匿名读课程与课节、登录后报名与学习；v0.6.2-beta.2 起报名入口收敛为学习云报名（下线外部 `signup` 展示），「实践」页与任务面已下线；v0.6.2-rc.1 起课程页分级固定按 通识 → 学科 → 领域 → 职业 铺开；v0.6.2-rc.2 起管理员账号的学习页只显本人报名（不再把学习云全员名单当我的班）；部署 `lite.class.quanttide.com`。

### Site

课程展示站（React + Vite）；v0.2.1 起邮箱入口全部下线，报名指向学习云；部署 `class.quanttide.com`。

### Provider

数据面（Go，FC 部署）：聚合课程云 `qtcloud-course`（课程 / 课时 / 示例）与学习云 `qtcloud-learn`（班级含展示投影与报名），身份转发 `qtcloud-auth`；无自有存储（无侧车），众包任务面已下线；上线 `api.quanttide.com/qtclass`。上游两云已转正式版（课程云 `provider/v0.2.5`、学习云 `provider/v0.1.0`）；本服务 `v0.5.0-rc.1` 契约冻结，`v0.5.0` 正式版待定。
