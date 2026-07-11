# Gitea 心智模型：Tags 搜索上下文

## 一句话理解

Gitea 是一个 Go 后端 + 模板渲染 + 前端资源混合的代码托管系统。仓库页面通常由 `routers/web/repo` 中的 handler 读取请求参数、准备 `ctx.Data`，再渲染 `templates/repo` 下的模板。

## 请求到页面的大致链路

1. Web 路由匹配仓库页面路径。
2. `routers/web/repo/...` 中的 handler 读取 query/form 参数。
3. handler 调用 model/service/db 查询数据。
4. handler 把页面状态放入 `ctx.Data`。
5. Go template 渲染页面。
6. 分页、搜索输入、提示文案尽量复用共享模板和 i18n。

## Tags 页面候选路径

- 后端入口：`routers/web/repo/release.go`
- 关键函数：`TagsList`
- 页面模板：`templates/repo/tag/list.tmpl`
- 查询条件：`models/repo/release.go` 中的 `FindReleasesOptions`
- 现有集成测试：`tests/integration/release_test.go` 中的 `TestViewTagsList`

## Branches 搜索可复用点

Branches 页面已经使用 `q` 参数做搜索：

- `routers/web/repo/branch.go` 中 `Branches` 读取 `ctx.FormString("q")`
- handler 设置 `ctx.Data["Keyword"]`
- 分页使用 `pager.SetDefaultParams(ctx)` 保留 query 参数
- 模板 `templates/repo/branch/list.tmpl` 复用 `shared/search/combo`

Tags 搜索应优先沿用这些习惯，降低 UI 和行为差异。

## Commits 搜索可参考点

Commits 页面提供独立搜索路径和搜索结果状态：

- `routers/web/repo/commit.go` 中 `SearchCommits`
- 设置 `ctx.Data["Keyword"]`
- 模板围绕搜索状态展示结果

Tags 搜索不需要复制 Commits 的高级语法，只需要参考页面体验和数据状态表达。

## i18n 落点

- 英文：`options/locale/locale_en-US.ini`
- 中文：`options/locale/locale_zh-CN.ini`
- 已有通用搜索键：`search.branch_kind`、`search.commit_kind`、`search.no_results`
- 搜索框 placeholder 复用已有 `search.tag_kind`；Tags 搜索无结果状态新增仓库域专用 locale key，避免使用过于宽泛的通用提示。

## 编码前需要验证的未知点

- `FindReleasesOptions` 是否应直接扩展 `Keyword` 字段，还是在 handler 层先过滤 tag 名称。
- Tags 列表数量 `NumTags` 是否会随新增查询条件自动变化。
- 无结果状态在 Tags 模板中应复用通用 `search.no_results`，还是新增 repo/release 专属文案。
