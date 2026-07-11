# Models/Repo 模块指南

## 模块职责

`models/repo/` 承载仓库、Release、Tag、Topic、Watch、Star、Mirror、Wiki 等仓库域数据访问逻辑。这里通常定义仓库域的查询选项、计数口径和持久化行为。

## 常用入口

- `repo.go`：仓库实体与基础查询。
- `repo_list.go` / `search.go`：仓库列表与搜索。
- `release.go`：Release 与 Tag 列表、计数、发布状态过滤。
- `topic.go`：仓库主题。
- `watch.go` / `star.go`：关注与收藏。

## 修改原则

- 新过滤条件优先加入对应 `Find*Options`，让 `Find` 与 `Count` 共用同一语义。
- Release 和 Tag 共享部分数据结构时，先确认字段是否只影响 Release、只影响 Tag，还是两者都需要。
- 列表查询要同步考虑分页、排序、`IncludeDrafts`、`IncludeTags`、`RepoID` 等既有条件。
- 不在这里拼接 URL 或模板上下文；只返回调用方需要的数据和计数。

## 验证建议

- 查询组合复杂时补 `models/repo/*_test.go`。
- 如果行为由仓库页面触发，补 `tests/integration/` 中对应页面测试。
- 对搜索、分页、空结果这类行为，至少覆盖命中和未命中两个路径。
