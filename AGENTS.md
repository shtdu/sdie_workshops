# AGENTS.md

## 1. 项目定位

这是一个基于 Gitea 的 SDIE 工作坊源码仓库，用于在成熟软件中练习 Agentic Engineering。它不是从零生成项目，而是在已有约束下改造、验证和沉淀工程资产。

技术栈：Go 后端、Chi 路由、Xorm 数据访问、Go HTML Template、Fomantic-UI/jQuery、Vue 3、htmx、Webpack、Vitest、Playwright。

AGENTS.md 是地图，不是手册。只放 Agent 不知道就容易做错的规则、命令入口和文档导航；细节优先阅读源码、Makefile 和 `docs/` 下专题文档。

## 2. 先读规则

进入本仓库后，先按顺序读取：

1. 上层工作区规则：`/Users/laiqingping/Codex/AGENTS.md`
2. 本文件：`AGENTS.md`
3. 与任务相关的项目文档：
   - 开发入口：`README.md`、`docs/content/development/hacking-on-gitea.en-us.md`
   - 贡献规则：`CONTRIBUTING.md`
   - 后端规则：`docs/content/contributing/guidelines-backend.en-us.md`
   - 前端规则：`docs/content/contributing/guidelines-frontend.en-us.md`
   - 重构规则：`docs/content/contributing/guidelines-refactoring.en-us.md`
   - 集成测试：`tests/integration/README.md`
   - E2E 测试：`tests/e2e/README.md`

只在任务需要时继续深入对应目录，不要把无关文档一次性塞进上下文。

## 3. 关键目录地图

```text
cmd/              Gitea 子命令入口：web、serv、hooks、admin、doctor 等
models/           Xorm 数据模型和数据库访问；数据库结构变更必须有 migration
modules/          可复用基础能力；避免随意引入业务反向依赖
routers/          HTTP/API/private/install/web 路由层；下游包不得依赖 routers
services/         业务编排与路由/命令复用逻辑；可协调 models 和 modules
templates/        Go HTML Template
web_src/css/      前端样式源码
web_src/js/       前端 JS、Vue 组件、工具模块
public/           编译后的前端资产
tests/            测试工具、集成测试、E2E 测试
docs/content/     Gitea 文档源文件
build/            构建与生成脚本
tools/            lint、模板、前端辅助工具
```

## 4. 架构硬规则

- 后端依赖方向优先遵守：`cmd -> routers -> services -> models -> modules`。右侧包不得反向依赖左侧包；同层依赖按 Gitea 现有模式处理。
- `models/` 负责数据结构和数据库访问；`db.GetEngine(ctx)` 只应在 `models/` 内部使用。`services/` 需要事务时用 `db.WithTx`，并调用 `models/` 暴露的以 `context.Context` 为首参的函数。
- 数据库结构变更必须同时补 `models/migrations/`，并说明兼容性、回滚风险和相关测试。
- 禁止无条件 `x.Update(exemplar)`；更新必须带明确 `WHERE`、`ID` 或等价约束。
- Go 顶层包名使用复数，子包名通常用单数；同名包同时导入时使用 snake_case import alias，例如 `user_service`。
- 前端不要把完整后端 model 暴露到页面；复杂数据通过 `ctx.PageData[...]` 传递时只传必要字段。
- 前端选择一个主要框架完成一个模块：推荐 Vue + Vanilla JS、Fomantic-UI/jQuery、htmx 或 Vanilla JS；避免无必要混用。
- 新 HTML id/class 使用 kebab-case；仅 JS 使用的 class 使用 `js-` 前缀；Tailwind class 使用 `tw-` 前缀。
- 新前端代码不要用 `node.dataset`，用 `getAttribute`；不要把用户数据绑定到 DOM 节点。
- 避免 inline script/style；确实需要时说明原因。

## 5. SDIE 工作流

非平凡任务按 SDIE 执行：

1. Specification：明确业务背景、目标、边界、异常分支和验收标准。
2. Design：形成系统结构、模块边界、API/数据契约和任务拆分。
3. Implementation：小步完成代码、测试、构建和局部可运行产物。
4. Evaluation：验证行为、接口、系统质量和交付风险。

四个活动域不是严格顺序，可以回环；但不得跳过 Evaluation。做完不等于做好，只有 DoD、测试、交叉验证都成立才算完成。

任务拆分使用 MECE：每个子任务职责单一、边界清楚、互不重叠，并覆盖异常路径。任务过大时先拆小，不要一次性改完整模块。

Spec + Design 前置阶段要把“口头需求”变成“验证网络”，不要直接跳到实现：

- 先按变更影响选择流程深度：
  - 跨模块、影响外部行为、涉及前后端协作：完整流程 `Proposal -> Domain Model -> BDD -> HLD -> API`。
  - 单模块内部逻辑调整且边界清晰：轻量流程 `Proposal -> Domain Model -> BDD`。
  - Bug 修复、文案、配置等极小变更：最小流程 `Proposal -> 直接实现`，但必须说明为什么不需要 BDD/HLD/API。
- `Proposal` 必须回答背景与动机、目标、非目标、影响范围、已知约束与风险；影响范围要沿调用链向下排查，避免只列直接模块。
- `Domain Model` 用来验证业务语义是否映射到设计结构；实体、值对象、聚合、领域事件、Repository 边界要能被业务熟悉者 Review。
- `BDD` 是后续 Evaluation 自动化测试的骨架，不是装饰性文档；至少覆盖正向主流程、边界条件、异常场景和兼容性要求。
- `Design/HLD` 至少覆盖 scope/non-scope、领域模型与统一语言、组件拓扑、数据/存储、API 契约、可测试性与 NFR。API 契约变更必须先更新设计，再同步实现。
- DoD 不是“文档写完”；只有 Proposal、Domain Model、BDD、HLD/API、风险、任务拆分和产品/开发/测试确认共同成立，Spec + Design 才算可进入实现。

## 6. Agentic Engineering 约束

- 产出质量 = 上下文质量 x 任务粒度 x 验证闭环。
- 提示词说明“要做什么”；本文件和 docs 说明“需要知道什么”；Makefile、测试、浏览器验证说明“是否做对”。
- Agent 是任务执行器，不是搜索引擎。回答和修改都必须基于真实代码、真实命令和目标制品。
- 先读上下文，再下结论；不要凭包名或变量名猜测执行路径。
- 边界不清时先澄清。可以合理假设的，只能假设不影响正确性的细节，并在结果中明示。
- 大改动先给方案，经用户确认后再实施。
- AGENTS.md 是推理型前馈，只能提高首次做对概率；关键约束必须尽量落到编译、lint、测试、Hook、CI 或独立 Review 这类反馈环节。
- 信任度优先级：计算型反馈 > 计算型前馈 > 推理型反馈 > 推理型前馈。能用测试、类型、lint、脚本验证的，不要只写成提示词规则。
- 每次 Agent 重复犯错都要进入 Steering Loop：识别是偶发还是系统性；偶发错误加强规则说明，系统性错误补计算型反馈或专门审查 Agent。
- 长任务要把状态落到文件或任务清单，不依赖模型工作记忆；必要时按子任务重置上下文，避免上下文污染和目标漂移。
- 安全按二元法则处理：不可信输入、敏感数据/系统访问、状态修改三者不能同时无审批交给 Agent；确需同时具备时必须引入人工确认。

## 7. 自主边界

以下操作必须先问用户：

- 删除文件、目录、生成物或 git 历史。
- 运行 `make clean`、`make clean-all` 或其他会删除工作区文件的命令。
- 修改 `.env`、`.envrc`、密钥、token、证书、CI/CD 配置或系统配置。
- 数据库 schema 变更、数据迁移、生产数据操作。
- `git push`、`git rebase`、`git reset --hard`、强制推送。
- 安装新的全局依赖、修改系统级 Go/Node/Python 配置。
- 发布、部署、npm publish、公开发文。

遇到已有未跟踪或未提交文件，默认视为用户工作，不要覆盖、删除或回滚。

## 8. 快速命令

优先使用 Makefile 入口，不要手写长命令替代已有目标。

| 场景 | 命令 |
| --- | --- |
| 查看可用命令 | `make help` |
| 完整构建 | `TAGS="bindata sqlite sqlite_unlock_notify" make build` |
| 后端构建 | `make backend` |
| 前端构建 | `make frontend` |
| 开发监听 | `make watch` |
| 前端监听 | `make watch-frontend` |
| 后端监听 | `make watch-backend` |
| 格式化 | `make fmt` |
| 全量 lint | `make lint` |
| 后端 lint | `make lint-backend` |
| 前端 lint | `make lint-frontend` |
| 后端单元测试 | `make test-backend` |
| 前端单元测试 | `make test-frontend` |
| 全量单元测试 | `make test` |
| SQLite 集成测试 | `make test-sqlite` |
| SQLite 指定集成测试 | `make test-sqlite#TestName` |
| SQLite E2E | `make test-e2e-sqlite` |
| SQLite 指定 E2E | `make test-e2e-sqlite#example` |

本仓库 `.tool-versions` 当前标注 Go `1.22.12`；Node 要求见 `package.json` 的 `engines.node`。

## 9. 验证策略

按变更面选择最小但真实的验证：

- Go 业务逻辑：优先 `make test-backend` 或 `make test#SpecificTestName`。
- 后端包结构、vet、格式：`make lint-backend`，必要时 `make fmt`。
- 前端 JS/CSS/Vue：`make test-frontend`、`make lint-frontend`、`make frontend`。
- API、数据库、路由行为：`make test-sqlite` 或指定 `make test-sqlite#...`。
- UI/前后端联动：`make test-e2e-sqlite`，必要时用 `agent-browser` 打开本地页面做截图/交互验证。
- 文档或 AGENTS 变更：至少做内容级 readback，并检查链接、命令、路径是否真实存在。

测试失败时不要用“环境问题”直接收口。先定位是缺依赖、沙箱限制、命令过重、数据前置条件缺失，还是代码/文档确实错误。

## 10. 实现纪律

- 改动前用 `rg`、`git grep` 或真实调用链确认入口，不要只看同名文件。
- 遵循现有模式，小步修改；不做与目标无关的重构。
- 不通过注释掉代码、跳过测试、降低断言来制造通过。
- 依赖文件只在任务确实需要时修改：Go 为 `go.mod`/`go.sum`，前端为 `package.json`/`package-lock.json`。
- 新文件需要版权头时遵守 Gitea 贡献规则。
- 面向 PR 的说明应描述问题和用户影响，不只描述实现手段。

## 11. 文档导航

| 文档 | 用途 |
| --- | --- |
| `README.md` | 项目定位、构建和使用入口 |
| `CONTRIBUTING.md` | 贡献、测试、PR、API、DCO 和发布规则 |
| `docs/content/development/hacking-on-gitea.en-us.md` | 本地开发、构建、监听、lint |
| `docs/content/contributing/guidelines-backend.en-us.md` | 后端包结构、依赖方向、数据库注意事项 |
| `docs/content/contributing/guidelines-frontend.en-us.md` | 前端框架、HTML/CSS/JS、可访问性规则 |
| `docs/content/contributing/guidelines-refactoring.en-us.md` | 重构边界、分阶段策略、测试要求 |
| `tests/integration/README.md` | 集成测试环境和数据库矩阵 |
| `tests/e2e/README.md` | E2E、Playwright、视觉测试 |
| `docs/单元 1：Agentic Engineering 基础概念 与 Claude Code 最佳实践 - Slidev.pdf` | Agentic Engineering、上下文工程、验证闭环课程资料 |
| `docs/单元 2：SDIE 体系概览 与工具链标准导入 - Slidev.pdf` | SDIE、Harness Engineering、MECE 与四阶段协同课程资料 |
| `docs/U1.1.slidev-export.pdf` | Harness Engineering 深度：前馈/反馈、计算型/推理型约束、Steering Loop |
| `docs/单元 3：SDIE 前置阶段 从需求规约到设计 - Slidev.pdf` | Spec + Design 前置阶段：Proposal、Domain Model、BDD、HLD/API 与 DoD |

## 12. AGENTS.md 维护规则

- 本文件保持“地图”定位，目标控制在约 200 行内。
- 只有全局规则、硬约束、命令入口和高频 bad case 写入本文件。
- 模块细节写入相邻 docs 或模块级 `AGENTS.md`；新增模块级规则前先确认目录边界。
- 每次因为 Agent bad case 修改规则时，写清对应问题、影响和可执行约束。
