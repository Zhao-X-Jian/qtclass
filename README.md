# 量潮课堂 (`qtclass`)

课程展示、课堂与实训的端上实现。课程内容实体以课程云为唯一事实源，本仓提供各端客户端与聚合 API；身份走量潮身份云，本仓不自建账号体系。

## 入口

| 入口 | 地址 | 能做什么 |
|:-----|:-----|:---------|
| 展示站 | <https://class.quanttide.com> | 课程展示与对外介绍 |
| 课程站（Lite） | <https://lite.class.quanttide.com> | 匿名读课程目录与课节内容，不用登录 |
| 课堂客户端（Studio） | <https://studio.class.quanttide.com> | 登录后上课、看进度与完成记录 |
| 接口 | <https://api.quanttide.com/qtclass> | 课程目录、内容载荷、班级与报名，见 [API参考](docs/api-references/provider.md) |
| 文档站 | <https://docs.class.quanttide.com> | 介绍、用户指南、API 参考、开发者指南 |

## 各端

| 端 | 路径 | 技术栈 | 角色 |
|:---|:-----|:-------|:-----|
| 展示站 | `src/site` | React + Vite | 招生门面，对外介绍与课程展示 |
| Studio | `src/studio` | Flutter | 教学与管理工作台 + 互动播放器，登录后使用 |
| Lite | `src/lite` | React + Vite | 学员面，匿名读课程、上课 |
| Provider | `src/provider` | Go | 数据面，聚合课程云与学习云；身份令牌本地 RS256 验签，资料与角色回查身份云；客户端唯一依赖的服务端 |
| CLI | `src/cli` | Rust | 骨架，内置 skills 框架（对齐 qtcloud-cli） |

## 仓库结构

```
qtclass/
├── src/                    # 源代码，各端一个包
│   ├── site/               #   展示站 · React + Vite
│   ├── studio/             #   课堂客户端 · Flutter
│   ├── lite/               #   学员面 · React + Vite
│   ├── provider/           #   数据面 · Go
│   └── cli/                #   命令行 · Rust
├── docs/                   # 文档站源（MyST；docs/* tag 构建并部署）
│   ├── intro/              #   简介
│   ├── user-guide/         #   用户指南
│   ├── api-references/     #   Provider API 参考
│   └── dev-guide/          #   开发者指南（架构与设计决策）
├── manifests/
│   ├── terraform/          #   云资源 IaC（OSS、FC 等）
│   └── mcp/                #   WorkBuddy 连接器资产
├── scripts/                # 运维与开发脚本
└── tests/                  # 端到端场景（起真栈跑），见 tests/README.md
```

各端包内另有自己的 `ROADMAP.md`；根目录 `CHANGELOG.md` 记跨端收口，`STATUS.md` 是状态快照。

## 开发与测试

| 层 | 跑法 |
|:---|:-----|
| Provider 单元 | `cd src/provider && go test ./...` |
| Lite 单测 / 组件 | `cd src/lite && npm test` |
| Studio 单测 | `cd src/studio && flutter test` |
| 端到端场景 | `./tests/run-e2e.sh`（起真栈：身份云 → 网关 → provider → lite） |

端到端的场景依赖与栈拓扑见 [tests/README.md](tests/README.md)；改动流程见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 文档

- 在线：<https://docs.class.quanttide.com>
- 源码：`docs/`，推 `docs/*` tag 触发构建与部署
- 接口：[Provider API 参考](docs/api-references/provider.md)
- 设计：[开发者指南](docs/dev-guide/index.md)

## 课程体系

### 理论课

- **微专业**：如量潮大数据微专业
- **班级**：浙理班级、社会招生班级

### 实践课

- **实训基地**：如量潮实训基地
- **训练营**：大数据训练营、CEO助理训练营、VIP训练营

## 学生类型

- **付费学员**：免审核购买课程和实训
- **VIP学员**：免审核任何课程
- **免费学员**：需通过选拔和阶段性考核
