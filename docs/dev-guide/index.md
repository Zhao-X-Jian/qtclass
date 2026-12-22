# 开发者指南

qtclass 是课堂应用的业务仓：provider 组装课程目录与播放器契约、代理完成记录回写，lite 与 studio 都是消费者。

## 仓库结构

```
src/provider/   – Go 服务端（qtclass-provider）
  cmd/server/   – 装配：config / 内容来源 / 路由
  internal/     – api（课程目录、播放器契约、完成记录）、content（内容来源）
src/lite/       – React + Vite 课程站（匿名可读）
src/studio/     – Flutter 课堂客户端（登录、播放器、进度）
src/site/       – 展示站
docs/           – 文档站（本页所在）
manifests/      – 部署 IaC
tests/          – 端到端测试
```

## 一次请求走哪几段

以 `GET /content` 为例：

1. `cmd/server` 装配：读环境变量（`QTCLASS_API_BASE_URL` 派生课程云与学习云上游）→ 建内容来源 → 挂路由。
2. `internal/content` 按上游装配：课程云 HTTP / 本地导出目录读课程与课时（含示例），学习云读班级。
3. handler 把内容装成一次下发的载荷（`{"version":3,"courses":…}`）返回。

写路径走另一条：客户端带 Bearer token → provider 校验 → 原样透传给学习云（班级与报名），课堂端不落库。

## 内容来源

课程目录与查器契约不从代码里来，也不在仓内自存：课程 / 课时 / 示例读课程云（`<API_BASE>/qtcloud-course`），班级与报名读学习云（`<API_BASE>/qtcloud-learn`）。众包任务面（原 `GET /tasks` 与 `/content` 的 `tasks`）已随 Lite 实践页下线，不再接入 `qtcloud-crowd`。qtclass 只聚合，无侧车、无自有存储；本地开发可用 `QTCLASS_CONTENT_DIR` 搭合夹具。

## 与其他仓的分工

- 课程内容与验收标准：课程云（qtcloud-course）
- 完成记录与进度：学习云（qtcloud-learn）
- 身份：量潮身份云（qtcloud-auth）
- 本仓：把三者接成课堂端要的样子，并代理客户端写回

## 测试

```bash
cd src/provider && go vet ./... && go test ./...
cd src/lite && npx vitest run && npx tsc --noEmit
cd src/studio && flutter analyze && flutter test
```
