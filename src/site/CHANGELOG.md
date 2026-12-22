# CHANGELOG

## [Unreleased]

## [0.2.1] - 2026-12-22

### Changed

- 邮箱入口全部下线，报名统一走学习云：AI 办公班、AI 创意班、AI 编程班的「如何申请 / 报名方式」改为到量潮课堂 Lite 的班级页登录后点「报名这个班」；课堂页 B 端企业定制与 G 端校企合作卡片去掉 `mailto:` 洽谈入口，改为纯信息卡（商务入口待商务云接入）

### Fixed

- AI 办公班招生公告对齐 Lite 现行第 1 课「扒同类的广告怎么放」：申请要交的作品改为广告对照卡，并直接链接到课时页（原写旧版《游戏部门运营简报》）
- 实践页补明入册第一步（到课堂选一个招生中的班级报名）并给出可点的课堂入口，流程与入口口径一致
- AI 编程班时间表已过期：卡片状态改为「本期已结束」，详情页明确标注本期已结束、暂停报名
- AI 编程班详情页的 Lite 链接改指 AI 编程课主页，文案改为第一章前两课「第一个作品」「复用：换个壳」，去掉站点上没有的「标准课程 Phase 1 的课时 1 和 2」说法

## [0.2.0] - 2026-11-30

### Added

- 首页重写：量潮课堂介绍、成长路径与浙江理工大学校企合作专段，正文取自宣传册 `qtclass/index.md`
- 课堂 `/classroom`：AI 编程、AI 创意、AI 办公三个班招生卡片；B 企业定制与 G 校企合作在标准课下方
- 班级详情 `/classroom/:slug`：渲染宣传册招生公告静态副本（`data/classroom/*.md`）
- 实践 `/practice`：实训基地模式介绍，含免费资格、评审、产出标准与激励
- `src/models/classroom.ts`：课堂卡片元数据与班级正文装载

### Changed

- 导航改为 首页 / 课堂 / 实践，移除 Lite / Studio 入口；Lite 改在班级详情正文中引用
- 页头副题改为「从课堂任务到真实工作」
- AI 编程班正文中的 Lite 改为可点击链接，摆摊游戏网址改为「量潮模拟经营游戏」链接
- 正文内链接改为可见样式（主题色 + 下划线）
- 首页与详情正文统一使用文章排版（`.lesson-content` / `.lesson-body`）
- `index.html` 描述改为招生口径

### Removed

- 价格页 `/prices` 与 `Prices.tsx` 下线，B/G 入口并入课堂页；旧地址重定向到 `/classroom`

## [0.1.3] - 2026-11-07

### Added

- 首页 `/` 上线：课程特色（取材宣传册，静态副本 `data/home/index.md`），替原「/ 重定向 /courses」
- 导航连接引用：lite（`lite.class.quanttide.com`）与 studio（`studio.class.quanttide.com`）站外链接

### Removed

- 课程页 `/courses` 下线——课程清单迁 `src/lite` 理论页
- 训练营详情 `/schedules/:slug` 下线，`models/learning.ts` 随详情页移除（`PRICES_TRACKS` 就地化入价格页）

## [0.1.2] - 2026-11-02

### Added

- 价格页 `/prices`：只展示三种服务模式（G 校企合作 / B 企业 / C 个人），询价口径不标价格

### Changed

- 无首页：`/` 重定向到 `/courses`
- 课程页回归单一课程列表，不区分理论 / 实践；训练营移出课程页，详情页 `/schedules/:slug` 保留深链可达

### Removed

- 首页下线（`data/home/` 副本留在仓，不再渲染）
- 学习页 `/learn` 下线：任务板块不再对外路由（内容留在 `data/learning/tasks/`，待迁 lite），价格从学习页析出为独立页

## [0.1.2-rc.3] - 2026-09-21

### Changed

- markdown 渲染改用 `react-markdown` 加 `remark-gfm`（GFM 表格、嵌套列表、自动链接），删除自研渲染器与 `DOMPurify`
- 元数据解析与剥离集中到 `src/utils/frontmatter.ts`，正文在装载层先剥离再交给渲染

## [0.1.2-rc.2] - 2026-09-21

### Fixed

- 元数据不再渲染进正文：渲染前剥离首部 YAML frontmatter，首页与学习详情页此前会显示 `title:`、`description:` 两行及多余分隔线

## [0.1.2-rc.1] - 2026-09-21

### Added

- 首页：量潮课堂介绍，内容源自 `quanttide-tech` 数据仓 `data/brochure/qtclass/`（新增 `data/home/index.md` 与 `src/models/home.ts`）
- 课程页：课程体系从首页独立为 `src/pages/Course.tsx` 与 `/courses` 路由，导航「课程」指向该页
- 测试：引入 Vitest（jsdom + Testing Library），覆盖路由渲染、markdown 渲染与 frontmatter 解析，25 例

### Changed

- 内容数据移出 `src/`：学习资料 markdown 归入包级 `data/`，`src/models/` 只放数据结构与装载
- 学习板块（训练营 / 任务 / 价格）的标题、英文副题与说明合并为单一常量，页面不再各自硬编码
- 站点外框（导航 + 页头）抽为 `src/components/Layout.tsx`；路由路径与链接地址集中到 `src/routes.ts`
- 学习资料索引改为解析路径得到板块与 slug，去掉按路径子串匹配
- frontmatter 解析改用 `js-yaml`，替换手写键值解析（值含「: 」时须加引号）
- markdown 渲染输出经 `DOMPurify` 清洗后再注入
- markdown 表格渲染补 `<table>`、`<thead>`、`<tbody>` 包裹并补 `<th>` 样式——此前只输出裸 `<tr>`，表格样式一直未生效
- 首页课程卡片取消跳转，五门课统一为纯展示卡片
- 站点图标改为 `public/favicon.svg`

### Fixed

- 学习页非法板块参数不再回退到「训练营」，改为渲染「内容未找到」

### Removed

- 移除生产实习课时教案链路：`data/lessons/`、课程结构契约、课程页与课时详情页、课时路由、专属样式与测试——教案数据已过时，不再维护
- 移除 `public/images/course-hero.png`（此前被当作 favicon，体积 2 MB）

## [0.1.2-beta.8] - 2026-09-18

### Added

- 学习任务书新增《摸底 lark-cli 与 wecom-cli》——从学习管理档案同步

## [0.1.2-beta.7] - 2026-09-11

### Added

- 学习任务书新增《试用量潮工作云命令行工具》——从学习管理档案同步


## [0.1.2-beta.6] - 2026-09-02

### Removed

- 移除「超额申请额度」条目——课题申请费用暂不属实训价格

## [0.1.2-beta.5] - 2026-09-02

### Added

- 学习页新增「价格」（Prices）板块：任务参与免费、一对一咨询职级定价（真实价格）

### Removed

- 移除「成长通道」（Careers）板块——数据质量不足，待充实后重新发布

## [0.1.2-beta.4] - 2026-09-02

### Added

- 学习页新增「成长通道」（Careers）板块：成长进度条（负数职级）、成长速度参考、考核环节与限额、甲方思维
- 学习页新增「价格」（Prices）板块：一对一咨询职级定价、超额申请额度与代金券挣取渠道

## [0.1.2-beta.3] - 2026-08-31

### Changed

- 学习页与课程页卡片改为整卡可点击，移除「查看」按钮；课程页统一为宽矮三列卡片格式

## [0.1.2-beta.2] - 2026-08-31

### Changed

- 学习页卡片格式调整：三列更宽、内边距收紧更矮

## [0.1.2-beta.1] - 2026-08-31

### Changed

- 学习页卡片补充描述：优先读取 frontmatter（title / description），无元数据时回退从 markdown 正文提取
- 训练营与任务 markdown 增加 YAML 元数据（title / description）

## [0.1.2-alpha.4] - 2026-08-31

### Changed

- 训练营详情页的任务引用（来源：tasks/*.md）变为可点击链接，跳转到对应任务详情
- 学习页训练营数据同步：数据工程师训练营合并入智能体工程师训练营（两营：智能体工程师 / 产品经理）

## [0.1.2-alpha.3] - 2026-08-31

### Changed

- 学习页训练营（schedules）数据同步：三营 Task 编排与归属调整（源自 data/profile）

## [0.1.2-alpha.2] - 2026-08-31

### Added

- 「学习」一级导航与 `/learn` 页面：列出学习档案的训练营（schedules）与任务（tasks），支持 markdown 详情查看
- markdown 渲染逻辑提取为共享模块（`src/utils/markdown.ts`）

### Changed

- 导航精简为「课程」「学习」两个页面，取消「生产实习」一级导航（课程内容仍可从课程体系进入）

## [0.1.2-alpha.1] - 2026-08-25

### Changed

- 重构为 React 19 + TypeScript + Vite 架构
- 参考 qtcrowd 和 qtrecurit 项目结构
- 添加生产实习课程教案功能（8篇文档）
- 按业务划分章节（量潮数据、量潮课堂、量潮云、量潮招聘）
- 改进 markdown 渲染逻辑，支持表格、引用块、代码块等
- 优化文章排版样式
- 删除学习资料区

### Added

- 课程详情页面路由 `/courses/<slug>/lessons/<lesson>`
- 章节导航和上下课切换
- ESLint 代码检查配置
- TypeScript 类型定义

### Removed

- 移除 Vue 3 相关依赖和文件
- 移除学习资料区模块

## [0.1.1] - 2026-08-23

### Fixed

- 学员端跳转地址改为 `studio.class.quanttide.com`（原误指 `learn.cloud`）

### Changed

- 部署工作流域名对齐（deploy-site / deploy-studio）

## [0.1.0] - 2026-08-23

### Added

- 初始版本，基于 Vue 3 + Vite
- 课程体系展示
- 响应式设计
