# Routers/Web/Repo 模块指南

## 模块职责

`routers/web/repo/` 负责仓库域 Web 页面，包括代码浏览、分支、Tag、Release、Issue、PR、设置、Wiki、Actions 等。

## 常用入口

- `repo.go`：仓库上下文与基础页面。
- `release.go`：Release 与 Tags 页面。
- `branch.go`：分支页面。
- `issue.go` / `pull.go`：Issue 与 Pull Request 页面。
- `setting/`：仓库设置。

## 修改原则

- 仓库页面通常依赖 `ctx.Repo`，新增行为前先确认当前用户权限、仓库状态和单元开关。
- 页面列表行为要同步处理分页计数、当前筛选条件回显、空结果和错误提示。
- 与模板交互的上下文字段应保持小而明确，例如当前关键字、分页对象、列表数据。
- 不把模板结构细节倒灌进 model 层。

## 验证建议

- 优先通过集成测试访问真实路由。
- 对筛选类需求，覆盖默认列表、筛选命中、筛选无结果。
- 若本地服务占用测试资源，需要在执行记录中说明失败原因和可重跑条件。
