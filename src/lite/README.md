# 量潮课堂 Lite

学员课堂端：微信式外壳——顶部 AppBar「量潮课堂」，底部三页签（课程 / 学习 / 我的）。学员在做，不在看。课程与实训都是任务序列。

**实践页已下线**（v0.6.2-beta.1）：底部不再有「实践」页签，`/practice`、旧任务详情 `/tasks/:slug` 与评语页 `/feedback` 一律重定向回课程页；任务模型与提交物链接核对一并移除，provider 也不再下发众包任务（见 provider CHANGELOG `0.5.0-beta.3`）。

Web 形态（不发小程序），React + Vite + TypeScript，与 `src/site` 同构；部署走 `.github/workflows/deploy-lite.yml`（`lite/*` tag → OSS 桶 `qtclass-lite` + CDN `lite.class.quanttide.com`）。

课程内容全部来自 qtclass-provider：构建注入 `QTCLASS_API_BASE_URL`（repo var `QTCLASS_API_BASE_URL`，值 `https://api.quanttide.com/qtclass`），页面启动拉一次 `GET /content`。环境变量一律不带 `VITE_` 前缀，由 `vite.config.ts` 的 `injectEnv` 映射进 `import.meta.env`。

账号能力接量潮账号（qtcloud-auth，与身份云 Lite 同一账号系统）：「我的」页未登录点登录卡弹登录窗（登录／注册两态，注册即进登录态），已登录展示账号卡进个人信息页；认证服务地址由构建注入 `QTCLOUD_AUTH_BASE_URL`（repo var `QTCLOUD_AUTH_BASE_URL`）。

## 开发

```bash
npm install
npm run dev      # 本地预览
npm run build    # tsc + vite 构建
npm run lint
npm test
```

## 结构

```
src/
├── models/lesson.ts   # 课时契约（Lesson 形状 + 步骤块类型）与按课程取已发布课时
├── pages/             # 页签三页：Classroom（课程清单）/ Learning（报名之后的班与课时）/ Mine（个人页骨架）
│                      # 压入页：LessonDetail（课时分步正文）/ CourseDetail（课程主页）/ MineFeedback（意见反馈）/ Wallet（我的钱包），隐藏页签
├── components/        # AppBar / TabBar 等
└── utils/             # frontmatter 解析与剥离
```

## 数据面

契约静态先行：页面只认 `models/lesson.ts` 等模型的形状，数据源当前由 provider `GET /content` 下发（课程 / 班级 / 示例 / 课时四类）；provider 版本升级时页面不动。提交通道未开放，课时详情只读。

**实践页已下线**：原货架（任务书、两把尺筛选、任务详情、评语页）与任务模型整体移除，`/practice`、`/tasks/:slug`、`/feedback` 重定向回课程页。任务书归 `qtcloud-crowd`，当前不再进入课堂；需要回到课堂时走课程云的课时（如生产实习阶段二）。

课时同理：`data/lessons/` 只放静态载荷，页面只认 `models/lesson.ts` 的 `Lesson` 形状；provider 接通后换数据源，页面不动。课时正文的文字与步骤以教程仓为准，这里只换载体、不改写。

**学习页 = 报名之后的进度看板**：一个学员可能同时报几个班（AI编程 / AI办公 / AI创意 / AI写作 / 生产实习），所以按班逐条列——每个班自己的课程与期次、自己的课时进度（`GET /enrollments/{id}/progress`）、自己的待续课时与「标记学完」，进度按「登录态 + 报名 id」缓存，班与班之间不互相顶替。报名名单来自学习云，班级与课时清单来自 provider，页面不写死任何一条班。

## 意见反馈

「我的」页给「意见反馈」入口：登录后写一段原话，经 `POST https://api.quanttide.com/qtcloud-operation/feedbacks` 存进产品运营云，带 `business=qtclass`、`product=qtclass`。地址默认生产网关，需要指别处时设 `QTCLOUD_OPERATION_API_BASE_URL`。
