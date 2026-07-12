# Proposal：仓库 Tags 页面支持标签名称搜索

## 背景与动机

仓库 Tags 页面用于浏览版本标签、进入 release 详情、下载源码包和执行标签管理操作。当前页面没有搜索功能，大量标签仓库只能分页浏览。Branches 和 Commits 页面已经提供搜索入口，Tags 页面缺少一致体验。

## 目标

- 在仓库 Tags 页面提供按标签名称搜索能力。
- 使用与 Branches 页面一致的 `q` 查询参数。
- 搜索结果保留现有标签行的权限、链接、下载和管理动作。
- 搜索分页必须基于匹配结果，而不是全量标签数。

## 非目标

- 不搜索 release 标题、release notes、commit SHA 或作者。
- 不新增 REST API。
- 不引入前端异步搜索或自动补全。
- 不改变标签创建、删除、保护、发布流程。
- 不做数据库 schema 变更。

## 影响范围

- Web 路由：Tags 页面处理函数读取搜索关键字。
- 数据查询：Release 查询条件支持标签名称模糊过滤。
- 模板：Tags 页面新增搜索表单和空结果反馈。
- Locale：新增标签搜索输入提示文案。
- 测试：新增或扩展 Tags 页面 Web 集成测试。

## 约束

- 遵循 Gitea 现有前后端模式。
- 优先复用 `shared/search` 模板片段。
- 不破坏 release unit 与 code unit 权限判断。
- 不修改数据库结构。

## 研发入口

进入研发前应先阅读 `20-spec-convergence/spec-pack/rd-handoff.md`，并按 `tasks.md` 拆分实现。
