# tests

qtclass 仓的测试。按「验什么」分三层，越往下越慢、越接近真实：

| 位置 | 层 | 跑法 |
|------|----|------|
| `src/provider/**/*_test.go` | 单元 | `cd src/provider && go test ./...` |
| `src/lite/**/*.test.tsx` | 单元 / 组件 | `cd src/lite && npm test` |
| `tests/test_*.py` | 端到端（场景） | `python3 -m pytest` |

## 测试数据

测试与 e2e 一律使用合成夹具 `tests/fixtures/sample-content/`（字段形状照内容契约，不含线上内容、真实站点或真实链接；`cloud/` 课程云导出、`learn/` 学习云导出、`crowd/` 本地众包夹具）。仓内不再有内容同步快照：qtclass 无侧车存储，内容都在所属云。

## 端到端场景

每个场景一个测试文件，只验一件事的完整链路：真身份云 → 真 provider → 真落盘 → 真浏览器。场景之间靠 fixtures 衔接，不靠执行顺序——前置由夹具自备，单跑（`-k`）也不会退化成「缺前置产物」。

```bash
python3 -m pytest                       # 全部场景
python3 -m pytest -m "not browser"     # 跳过浏览器场景（CI 常无 chrome）
python3 -m pytest -k enroll             # 只跑报名相关
python3 -m pytest --collect-only -q     # 看有哪些用例
E2E_KEEP=1 python3 -m pytest            # 失败排查：保留工作目录与在跑的栈
```

| 场景 | 验什么 | 文件 |
|------|--------|------|
| 01 | 注册拿真 RS256 token → 用它取 `/userinfo` 得 `sub` → provider `/me` 认同一 token | `test_01_register.py` |
| 02 | 匿名可取内容；五类齐全且 `version=3`；预检放行 `Authorization` | `test_02_content.py` |
| 03 | 无凭据 401 / 假 token 401 且不落记录 / 真 token 201 / 重复报名 200 幂等 / 名单 / 未知班 404 / 非招生中 409 | `test_03_enroll.py` |
| 04 | 重启 provider 后名单不变（验的是落盘，不是内存） | `test_04_persist.py` |
| 05 | 浏览器里点「报名这个班」→ 页面变「已报名」且 provider 真落了记录；未登录访客只给登录入口 | `test_05_lite_click.py` |
| 06 | 后台报名视图：普通账号 403 / 管理员 200 / 明细与计数自洽 / 按班过滤 | `test_06_admin_enrollments.py` |

场景 05 标了 `browser`：无 chrome 时跳过，不算失败。其余场景不碰浏览器。

依赖工具：`go`、`node`/`npm`、`openssl`、`python3`（`pytest`、`requests`，声明在根 `pyproject.toml`）；**身份云源码**（默认按单仓路径推断 `domains/quanttide-auth/apps/qtcloud-auth/src/provider`，可用 `QTCLOUD_AUTH_SRC` 指定）。

## 栈拓扑

```
lite（静态站 :18096）
   │  GET /content、POST /enroll（Bearer）
   ▼
provider（:18081）── 身份核对 ──► 本地网关（:18080）── /qtcloud-auth/* ──► 身份云（:18090, SQLite 内存）
   │                           └─ /qtcloud-learn/classes ──► 合成夹具回放
```

端口默认 `18090`（身份云）、`18080`（本地网关）、`18081`（provider）、`18096`（lite 静态站），可用 `E2E_*_PORT` 覆盖。**端口被占用直接报错停下**，不会"就着"已有进程跑——否则断言会打到上次残留的进程上，结果看着是绿的，测的却不是刚构建的东西。

- `tools/gateway`：补线上云 API 网关那段 `/qtcloud-auth` 前缀映射。provider 的上游基址是 `<API_BASE>/qtcloud-auth`，少了这层，本地地址口径就跟线上不一致；它顺带处理 CORS 预检，不处理会被前端当成「没登录」。
- `tools/static`：给 lite 产物用的静态站（SPA 回退 `index.html`），不依赖 `node_modules` 里的 vite preview。
- `stack.py`：栈控（起停四层、端口检查、等待）。`conftest.py` 把它包成会话级夹具，场景 04 用 `restart_provider()` 在同一进程里重启 provider。

## 设计取舍

- **不桩替身份云**：注册场景要真签发 JWT、真回 `sub`，桩替不掉这两件事。身份云本地只要 `DB_SQLITE_DSN=:memory:` 和一把现生成的 RSA 私钥，没有外部依赖。
- **断言取实际返回值**：内容条数、班级 id 从 `/content` 现读，不写死。内容改了测试不用跟着改。
- **夹具自备前置**：token、招生中班级、落盘记录都由夹具现取，不靠执行顺序，`-k` 单跑也不会缺前置。
- **反例也断言**：401 不只查状态码，还查「没落记录」；未登录不只查文案，还查「没有报名按钮」。

## 历史脚本

端到端场景已从 shell（`run-e2e.sh` + `0*.sh` + `lib/{assert,stack}.sh`）重构为 pytest，旧脚本已删除。

以下属早期 studio（Flutter）界面验证，靠窗口截图比对，与现在的 provider / lite 链路无关，未移植、未清理：

- `run-tests.sh`、`find-position.sh`、`lib/common.sh`、`screenshots/`、`report.txt`
- `provider-lite-e2e.sh`：较早的集成脚本，验 provider 内容 → lite 壳渲染（不含身份与报名）。栈搭建已收进本目录。
