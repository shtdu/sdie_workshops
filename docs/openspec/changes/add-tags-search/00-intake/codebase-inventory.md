# 代码事实盘点

## 相关页面与入口

| 页面 | 路由或处理函数 | 模板 | 当前搜索能力 |
| --- | --- | --- | --- |
| Branches | `routers/web/repo/branch.go` 的 `Branches` | `templates/repo/branch/list.tmpl` | 支持 `q` 参数；调用 `repo_service.LoadBranches(..., kw, page, pageSize)` |
| Commits | `routers/web/repo/commit.go` 的 `SearchCommits` | `templates/repo/commits_table.tmpl` | 支持 `/commits/{branch}/search?q=...`，空关键字重定向回 commits |
| Tags | `routers/web/repo/release.go` 的 `TagsList` | `templates/repo/tag/list.tmpl` | 当前不读取搜索关键字，不渲染搜索表单 |

## Tags 当前数据链路

1. `TagsList` 设置页面状态、权限状态和分页参数。
2. `TagsList` 构造 `repo_model.FindReleasesOptions`，固定包含：
   - `IncludeDrafts: true`
   - `IncludeTags: true`
   - `HasSha1: optional.Some(true)`
   - `RepoID: ctx.Repo.Repository.ID`
3. `db.Find[repo_model.Release](ctx, opts)` 返回当前页标签。
4. `ctx.Data["NumTags"]` 来自仓库上下文的全量标签数，并用于分页。
5. `templates/repo/tag/list.tmpl` 只在 `.Releases` 存在时渲染标签表格；没有搜索输入和空结果提示。

## 需要重点关注的实现面

- `FindReleasesOptions` 需要增加标签名称关键字过滤能力，建议基于 `lower_tag_name` 或等价大小写无关字段做模糊匹配。
- `TagsList` 需要读取 `q` 参数、写入 `ctx.Data["Keyword"]`，并在搜索态下使用过滤后的总数构造分页。
- `templates/repo/tag/list.tmpl` 需要增加与 Branches 页面一致的搜索表单。
- Locale 需要补充 `search.tag_kind`，至少覆盖 `locale_en-US.ini` 与 `locale_zh-CN.ini`，其他语言可按项目惯例回退或同步英文。
- 测试应优先覆盖 Web 集成行为，不只测内部条件拼接。
