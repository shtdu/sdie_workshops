# Models 模块指南

## 模块职责

`models/` 负责 Gitea 的数据库实体、查询条件、列表过滤、统计与持久化测试。这里的代码通常被 router、service、background task 和测试共同调用。

## 修改入口

- 按业务域优先进入子目录，例如仓库相关逻辑在 `models/repo/`，议题相关逻辑在 `models/issues/`。
- 查询入参优先落在已有 `*Options` 结构上，保持分页、排序、权限过滤和计数口径一致。
- 新增字段或过滤条件时，先查找相邻方法如何组合 `builder.Cond`、`db.ListOptions`、`Count` 和 `Find`。

## 设计约束

- 不在 model 层读取 HTTP 参数、模板字段或页面状态。
- 不把只属于某个页面的文案、展示状态放进 model。
- 改查询时同时检查列表查询和计数查询，避免分页总数与页面数据不一致。
- 涉及权限、可见性、草稿、归档状态时，优先复用既有条件而不是另开查询路径。

## 验证建议

- 纯 model 行为优先补 `models/<domain>/*_test.go`。
- Web 页面驱动的查询可以通过 `tests/integration/` 验证端到端行为。
- 改 SQL 条件后至少运行相关单测或集成测试，并记录命令与结果。
