# Templates/Repo 模块指南

## 模块职责

`templates/repo/` 负责仓库域页面模板，包括代码、分支、Tag、Release、Issue、PR、Wiki、Settings 等。

## 常用入口

- `release/`：Release 页面。
- `tag/`：Tags 页面。
- `branch/`：Branches 页面。
- `issue/` 和 `pulls/`：协作工作流页面。
- `settings/`：仓库设置页面。

## 修改原则

- 仓库页通常已有 tab、header、分页、空状态模式，先找相邻页面复用。
- 新增筛选或搜索表单时，保持 GET 查询参数可分享、可刷新。
- 模板字段要与 `routers/web/repo/` 中设置的上下文一致。
- 不在仓库模板中写项目级实训说明或需求过程记录。

## 验证建议

- 对仓库页面变更，使用真实仓库 URL 做本地联调。
- 同时检查有数据、筛选后有数据、筛选后无数据三种状态。
- 如涉及移动端或复杂布局，再补浏览器截图验证。
