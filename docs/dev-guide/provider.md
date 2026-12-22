# qtclass 与课程云、学习云的关联设计

2026-12-21 更新：qtclass **不再有任何侧车存储**（无自有 OSS 桶、无侧车 JSON、无内嵌内容）——课程 / 课时 / 示例归课程云，班级（含展示投影）与报名归学习云。qtclass 只经 API 聚合下发。2026-12-22 更新：众包任务面（`GET /tasks`、`/content` 的 `tasks` / `taskProgress` 与 qtcloud-crowd 上游）已随 Lite 实践页一起下线。

## 一、领域职责

采用三云分工，qtclass 作为应用集成层：

| 系统 | 核心实体 | 职责 |
|---|---|---|
| 课程云 | Course / Lesson / Scene / Criterion | 定义课程内容、展示投影与验收标准 |
| 学习云 | Class / Learner / LearnArtifact | 管理班级、学员与学生作品 |
| 办公云 | Artifact | 管理文档、项目、代码等办公产物 |
| qtclass | 应用集成与聚合 | 组织招生、报名、课程展示及多云集成；**不自持内容** |

qtclass 与课程云是**聚合方与事实源**的关系，不是对等的上下游：qtclass provider 不自持内容、不直读课程云的桶，只经 API 取回后装配下发。内容归课程云，货架归 qtclass。

### 总体关系图

```mermaid
flowchart TD
    subgraph COURSE["课程云 qtcloud-course · 内容唯一事实源"]
        OSS1[("OSS 桶 qtcloud-course-provider")]
        ENT["Course · Lesson · Scene · Criterion（含 examples）"]
        PC["qtcloud-course provider · 读公开 / 写 RequireAdmin"]
        OSS1 --> ENT --> PC
    end

    subgraph LEARN["学习云 qtcloud-learn · 班级与报名唯一事实源"]
        CLS["Class（含 signup / note / sections）· Enrollment"]
        PL["qtcloud-learn provider · 读公开 / 写 RequireAdmin"]
        CLS --> PL
    end

    subgraph QTCLASS["qtclass · 应用集成层，无自有存储"]
        PQ["qtclass provider · 聚合 + 门槛过滤"]
    end

    AUTH["qtcloud-auth · JWT 签发 / role 判定"]

    PC -- "GET /courses · /lessons · /lessons/{id}/scenes · /criteria · 超时 5s · 缓存 60s" --> PQ
    PL -- "GET /classes · /enrollments · 超时 5s · 缓存 60s" --> PQ
    AUTH -- "GET /jwks（验签公钥）· GET /userinfo（资料与角色）" --> PQ

    PQ --> STUDIO["Studio · 目录与编排"]
    PQ --> LITE["Lite · 学员面"]
    PQ --> SITE["Site · 展示"]
```

## 二、课程云：内容唯一事实源

课程内容实体（Course / Lesson / Scene / Criterion）唯一存储于课程云 OSS 桶 `qtcloud-course-provider`，由 qtcloud-course provider 经 API 提供。课程与课时的展示投影（含课程示例 `examples`）直接挂在课程云实体上。

qtclass provider 通过 `<API_BASE>/qtcloud-course` 读取，不直接访问课程云 OSS。

### 读链路

| qtclass 端点 | 课程云来源 | 学习云来源 |
|---|---|---|
| `GET /courses` | `/courses` + `/lessons`（含展示与编排字段） | — |
| `GET /content` | `/courses` + `/lessons`（含展示投影与 `examples`）+ `/lessons/{id}/scenes` + `/lessons/{id}/criteria` | `/classes` |
| `GET /cohorts` | — | `/classes`（原样下发） |

众包上游 `qtcloud-crowd` 不再接入：原 `GET /tasks` 与 `/content` 的 `tasks` / `taskProgress` 随 Lite 实践页一起下线。

内容读取面二选一：生产走 `<API_BASE>/qtcloud-course` 的 HTTP，本地与 e2e 走 `QTCLASS_COURSE_DIR` 目录直读（缺省 `<ContentDir>/cloud`）。学习云始终走 `<API_BASE>/qtcloud-learn`（测试用 mock 上游）。qtclass 不保留任何上游副本。

### 容错与缓存

| 环节 | 策略 |
|------|------|
| 课程云请求 | 超时 5 秒，成功缓存 60 秒 |
| 课程云拉取失败 | 用上一份好的（内存里的陈旧降级）；**从没成功过才 503**，不把上游失联伪装成内容不存在 |
| 学习云读接口 | 超时 5 秒、60 秒缓存、失败陈旧降级（仅内存） |

## 三、学习云：班级与学生作品

学习云管理班级、学员归属及学习成果，不再采用旧 Completion 记账模型。

核心实体：

- `Class`：学习班级，含核心字段（`id` / `course` / `name` / `status` / `start` / `quota` / `window` / `apply` / 时间戳）与展示投影（`signup` / `note` / `sections`）。
- `Learner`：学员，通过 qtcloud-auth 的 `sub` 关联身份。
- `LearnArtifact`：学生作品，描述学员在学习过程中形成的作品及其班级归属、状态和学习语境。

`LearnArtifact` 属于学习领域，关联办公领域的 `Artifact`，但不拥有或复制 Artifact 实体。

建议关系：

`Class / Learner → LearnArtifact → Artifact`

一个学生作品可以关联多个办公产物，如源代码、项目报告、演示文稿和视频。

学习云作品展示契约参考 [量潮学习云 · 学员作品合集](https://lite.learn.cloud.quanttide.com/)。lite 已切换为学习云 `GET /learners` + `GET /artifacts` 数据源，页面契约保持不变。

学习云正式 API 契约以学习云仓库为准，qtclass 不预先自造。

## 四、qtclass：应用侧集成

qtclass provider 聚合课程云与学习云，服务 Studio / Lite / Site，保持客户端单依赖。**qtclass 不设任何自有存储或侧车**。众包任务面已下线（不读 qtcloud-crowd、不设 `/tasks`）。

原应用侧 OSS 桶 `qtclass-provider`（`course/examples.json`、`learn/cohorts.json`）已停用清理：

- 示例 `examples` → 课程云 `Course.examples` 实体字段；
- 班级展示投影（`signup` / `note` / `sections`）→ 学习云 `Class` 实体字段。

### 数据归属

| 数据 | 归属 | 存放 | 谁写 |
|------|------|------|------|
| Course / Lesson / Scene / Criterion | 课程云 | OSS `qtcloud-course-provider` | 课程云写入面，`role=admin` |
| 课程展示与编排元数据（icon / badge / difficulty / audience / modules / stages） | 课程云 | `Course` 实体（`courses.json`） | 课程云写入面，`role=admin` |
| 课程示例（title / action / url / note） | 课程云 | `Course.examples`（`courses.json`） | 课程云写入面，`role=admin` |
| 课时展示投影（liteId / kicker / phase / lede / steps / tip / foot / type / duration） | 课程云 | `Lesson` 实体（`lessons.json`） | 课程云写入面，`role=admin` |
| 课时顺序（课程蓝图摊平 → `/lessons` 返回顺序 → `sortOrder`） | 课程云 | 课程蓝图 `Blueprint` | 课程云写入面（`PUT /courses/{id}/blueprint`），`role=admin` |
| 上架开关（`Course.online` / `Lesson.status`） | 课程云 | `courses.json` / `lessons.json` | 课程云写入面 |
| 班级核心字段与展示投影（signup / note / sections）、报名 | 学习云 | 学习云 Class / Enrollment | 学习云写入面（qtclass 透传管理员接口） |
| 众包任务（已下线） | qtcloud-crowd | 众包云数据（`published` 任务） | 众包 provider API；教师/运营写众包任务（qtclass 已不接入） |

课程与课时的展示投影直接挂在课程云实体上，不存在跨文件外键；课程 `stages[].lessonIds` 必须指向本课程的课时（由 qtclass 一致性守卫与课程云写入面共同约束）。

### 写链路

写入面是分开的，互不越界：

- **课程内容** → 课程云写入面（`POST/PUT/DELETE`，`role=admin`）：外键校验、Criterion 标题唯一（409）、ETag 条件写（412）。
- **上架状态（`Course.online` / `Lesson.status`）** → 课程云写入面（`PUT /courses/{id}` / `PUT /lessons/{id}`，`role=admin`）。
- **课程/课时展示投影与示例（icon / badge / difficulty / modules / stages、liteId / kicker / phase / lede / steps / tip / foot / type / duration、examples）** → 走课程云写入面（`PUT /courses/{id}` / `PUT /lessons/{id}`，`role=admin`）。课时顺序取课程蓝图摊平的 `/lessons` 返回顺序，provider 原样下发为 `sortOrder`；调序改蓝图（`PUT /courses/{id}/blueprint`），`stages` 只是 Studio 阶段编排、不承担顺序。
- **任务** → 已下线：qtclass 不再读 qtcloud-crowd，`GET /tasks` 不再存在，`/content` 也不再带 `tasks` / `taskProgress`。
- **班级状态与字段（含展示投影）** → `PUT /admin/cohorts/{id}`（需 `role=admin`）：透传令牌更新学习云 Class；三态只进不退、逐级迁移由学习云守卫。
- **报名** → qtclass `POST /enroll` 代理学习云报名，落学习云 `Enrollment`（同班同人幂等）。

qtclass 对内容**只读不写**，也不存副本——破坏了就会出现两份事实源。

## 五、身份与关联

跨云关联不建立同步表或映射表：

- 身份：使用 qtcloud-auth 的 `sub`。
- 课程：使用课程 slug。
- 班级：使用学习云班级标识。
- 学生作品：由学习云管理，通过 ID 关联办公领域 Artifact。

班级、课程与作品之间的具体关联字段，以学习云正式 API 契约为准。

## 六、上架门槛与一致性守卫

课程内容不等于课堂货架。上架开关与全部展示投影（含示例）都在课程云（`Course.online` / `Lesson.status` 与展示字段），qtclass 只按上架状态过滤并装配：

```mermaid
flowchart TD
    REQ["GET /content"] --> CLOUD["课程云 /courses + /lessons"]
    CLOUD --> G1{"Course.online = true"}
    G1 -- "未上架" --> DROP1["不进课堂"]
    G1 -- "上架" --> G2{"Lesson.status = published"}
    G2 -- "draft 等" --> DROP2["不下发，深链也取不到"]
    G2 -- "published" --> OUT["/content 载荷 · courses · cohorts · lessons · examples"]
```

- **`/content`（Lite 学员面）**：下发课程云 `Course.online=true` 的课程（及其 `examples`）与 `Lesson.status=published` 的课时；展示投影随课程云实体一起下发，无投影时使用字段缺省值；`cohorts` 取自学习云 `GET /classes`。
- **`/courses`（Studio 目录）**：只下发课程云 `Course.online=true` 的课程，与学员面同一上架口径；`stages` / `icon` / `badge` / `badgeClass` / `meta.modules` 直接取课程云实体字段，缺省时客户端兜底。未上架课程在 Studio 与 Lite 都不展示。

键约束不是靠约定，是有测试拦着的：

- qtclass `internal/content/consistency_test.go`：合成夹具里课程 `stages[].lessonIds` 必须落在本课程课时集内，课时 `courseId`、场景/验收引用与学习云导出 `learn/classes.json` 的 `course` 键必须在课程云键集内。

## 七、边界

- qtclass 不直读课程云的 OSS 桶，只走 API；qtclass 也不再有自有桶或侧车文件（**禁止侧车**，见 `src/provider/AGENTS.md`）。
- qtcloud-course 不依赖 qtclass；上架状态与展示投影（`Course.online` / `Lesson.status` / `icon` / `badge` / `difficulty` / `modules` / `stages` / `examples` / `liteId` / `steps` 等）都由课程云持有，课堂与 Studio 都从这里读取；
- qtcloud-learn 持有班级核心字段与展示投影（`signup` / `note` / `sections`）与报名；qtclass 原样透传。
- 课程简介以课程云 `Course.description` 为准；`/content` 同时下发 `description` 与兼容旧 Lite 的 `summary`（值相同）。
- 课时正文以课程云 `LessonContent / Scene / Criterion` 为正本；课堂展示用的 `steps[].blocks` 随课程云 `Lesson.steps` 下发，空时回退为课件提示。
- Lite 侧课时 `id` 为兼容旧深链使用课程云 `Lesson.liteId` 别名（如 `hello-world`）；跨系统关联一律用 `sourceLessonId` / `content.id`（课程云 `Lesson.id`）。
- 课程云的课程/课时教学层字段（`requirement` / `intent` / `blueprint`）归课程云，qtclass 不自持、当前也不消费；Studio 内容编辑按架构决议暂不落地。
- 本地目录模式（`QTCLASS_CONTENT_DIR`）只替换课程云导出，学习云仍走 `<API_BASE>/qtcloud-learn`（测试用 mock 上游）。

## 八、回归状态

| 能力 | 状态 |
|---|---|
| 课程内容回归课程云 | 已完成 |
| qtclass 通过 API 读取课程内容 | 已完成 |
| 课程展示侧车与货架过滤 | 已完成（侧车在 v0.4.5-alpha.1 移除，归课程云实体） |
| 学习云班级与学生作品接入 | 已完成 |
| 学习云真实数据替换 lite 静态数据 | 已完成 |
| 课程示例与班级展示投影归云（原侧车） | 本仓侧车已移除（示例读课程云 `Course.examples`、班级展示读学习云 `Class`）；上游实体字段已由课程云 `provider/v0.2.5-alpha.3` 与学习云 `provider/v0.1.0-alpha.14` 提供 |
| 播放器 API | 尚未恢复，Studio 暂用本地资产兜底 |

学习云接入按新模型实施，不恢复旧 `Completion`、`criterion_id` 和 `POST /completions` 关联。

## 九、架构原则

1. 课程云定义教学内容、展示投影与标准。
2. 学习云管理班级、学员与学生作品。
3. 办公云管理作品载体 Artifact。
4. qtclass 负责应用集成、招生报名与展示，不自持数据、不设侧车。
5. 各领域拥有自己的事实源，通过稳定 ID 和 API 关联，不重复建设实体与映射表。
