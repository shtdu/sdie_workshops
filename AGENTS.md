# Gitea Agent Harness

本仓库用于在真实 Gitea 代码库上练习 SDIE 交付：先探索，再规格化，再设计，最后用测试和证据完成实现。仓库级规则只放可复用流程，具体需求放到 `openspec/changes/<change-id>/`。

## 工作入口

处理非平凡需求时按下面顺序推进：

1. 读取根目录 `AGENTS.md`，以及最靠近待修改文件的目录级 `AGENTS.md`。
2. 如果 change 不存在，先运行 `openspec new change <change-id>`；再运行 `openspec status --change <change-id>`，按 `sdie-driven` schema 给出的依赖顺序推进。
3. 先消费上下文：
   - `openspec/context/gitea-mental-model.md`
   - `openspec/guides/`
   - `openspec/schemas/sdie-driven/templates/`
4. 为当前需求创建或更新 `openspec/changes/<change-id>/`：
   - `proposal.md`
   - `domain-model.md`
   - `bdd.feature`
   - `design.md`
   - `hld.md`
   - `apl-contract.yaml`
   - `specs/<capability>/spec.md`
   - `executing-plan.md`
   - `tasks.md`
   - `verification.md`
5. 先写测试、BDD 场景或验证清单，再改实现。
6. 完成前运行最小有效验证，并把命令、结果、失败原因和剩余风险写回 `verification.md` 或 `tasks.md`。

`openspec/schemas/sdie-driven/` 是本仓库的 OpenSpec 标准扩展入口，也是资产依赖和模板的唯一来源；不要在 schema 外维护第二套 change 模板或流程 skill。

## SDIE 约定

- Explore：确认用户入口、代码入口、相邻实现、测试入口和未知风险。
- Specify：写清用户目标、可观察行为、验收标准、非目标和兼容性影响。
- Design：写领域模型、调用链、数据流、模板/API 契约、测试策略和失败模式。
- Implement：按 `tasks.md` 小步执行，优先让测试或验证场景先表达行为。
- Evaluate：运行验证，记录通过项、失败项、阻塞原因和剩余风险。

如果实现中发现前置假设错误，先回写 Spec 或 Design，再继续编码。

## Gitea 代码边界

- `cmd/`：命令行入口和服务启动命令。
- `routers/`：Web、API、private 等请求入口。
- `routers/web/repo/`：仓库页面 handler。
- `models/`：数据库实体、查询条件、计数和持久化测试。
- `services/`：跨 model、module 和副作用的业务流程。
- `modules/`：通用能力、配置、Git 操作、模板 helper。
- `templates/`：Go template 页面。
- `web_src/`：前端源码、样式、组件和资源。
- `options/locale/`：i18n 文案。
- `tests/integration/`：Web 路由和页面行为集成测试。
- `tests/e2e/`：端到端测试。

修改时优先查找相邻实现，复用 Gitea 既有模式，不为单个需求引入新的全局风格。

## 并行协作契约

前后端或多角色并行前，先在 `design.md` 冻结最小契约：

- 请求参数、路由或 API 形态。
- handler 提供的模板上下文字段。
- model/service 输入输出。
- 权限、分页、错误和空状态语义。
- 测试入口和验收方式。

契约变化必须同步更新 `design.md` 或 `tasks.md`。

## 测试与验证

本仓库通过 `.tool-versions` 指定 Go 版本。常用命令：

```bash
gofmt -w <changed-go-files>
go test -tags 'sqlite sqlite_unlock_notify' ./tests/integration -run <TestName>
TAGS="bindata sqlite sqlite_unlock_notify" make build
git diff --check
```

如果集成测试因为本地 Gitea 服务占用 `data/queues/common` 失败，停止本地服务，或使用隔离测试配置后重跑。不要把未运行的命令写成已通过证据。

## 修改边界

默认允许：

- 与当前 OpenSpec change 直接相关的代码、模板、测试和文档。
- 为验证当前需求所需的最小测试补充。
- 对目录级 `AGENTS.md` 的可复用经验补充。

默认避免：

- 无关重构。
- 批量格式化未触碰文件。
- 改动与当前需求无关的全局行为。
- 把某个具体需求的实现细节写进项目级 Harness。
- 破坏用户已有改动、本地数据或运行环境。
