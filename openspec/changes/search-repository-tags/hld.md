# High-Level Design: Repository Tags Search

## Scope

In scope:

- Add a search input to the repository Tags page.
- Use `q` as the query parameter, matching existing repository list search conventions.
- Filter by tag name only.
- Preserve pagination, permissions, existing row actions, and empty result behavior.
- Cover the behavior with an integration test.

Out of scope:

- Tag API changes.
- Git tag creation, deletion, sync, or protection semantics.
- Search by release title, message, author, commit SHA, or regex.
- New frontend framework code.

## Impacted Layers

Router:

- `routers/web/repo/release.go`
- Function: `TagsList`
- Responsibility: read `q`, pass it into query options, set `Keyword`, compute filtered count, render template.

Model:

- `models/repo/release.go`
- Type: `FindReleasesOptions`
- Responsibility: carry `Keyword` and translate it into a tag-name condition.

Template:

- `templates/repo/tag/list.tmpl`
- Responsibility: render search form, keep input value, render no-results state for non-empty search.

Locale:

- `options/locale/locale_en-US.ini`
- `options/locale/locale_zh-CN.ini`
- Responsibility: provide the dedicated empty-search-result message through `repo.release.no_matching_tags`; the placeholder continues to use the existing `search.tag_kind` key.

Test:

- `tests/integration/release_test.go`
- Test: `TestViewTagsList`
- Responsibility: prove default list, keyword filtering, input echo, pagination query retention, and empty state.

## Proposed Flow

1. User opens `/owner/repo/tags?q=<keyword>`.
2. `TagsList` reads `keyword := ctx.FormTrim("q")`.
3. `TagsList` builds `FindReleasesOptions` with:
   - current repo ID
   - `IncludeDrafts: true`
   - `IncludeTags: true`
   - `HasSha1: optional.Some(true)`
   - `Keyword: keyword`
4. `FindReleasesOptions.ToConds()` adds `lower_tag_name LIKE %lower(keyword)%` only when keyword is non-empty.
5. `db.Find` fetches the current filtered page.
6. `db.Count` counts all records matching the same filter.
7. `ctx.Data["Keyword"]` lets the template echo the input and lets pagination preserve `q`.
8. Template renders:
   - search form before the tag table
   - tag rows when results exist
   - `repo.release.no_matching_tags` when `Keyword` is non-empty and no rows exist

## Contract Summary

```http
GET /{owner}/{repo}/tags?q={keyword}&page={page}
```

Template data:

- `Keyword string`
- `Releases []*repo_model.Release`
- `Page *context.Pagination`

## Data And State

- Inputs: 当前仓库上下文、trim 后的 `q`、页码和现有分页大小配置。
- Outputs: 当前页的过滤后 tag 列表、过滤后总数、回显关键词和分页对象。
- Persistence: 本 change 不写入持久化状态，只读取现有 Tags 页面数据源。
- Pagination and ordering: 沿用现有 tag 排序；总数和列表必须使用同一关键词条件，分页链接必须保留 `q`。

## Failure Modes

| Failure | User-visible behavior | Handling |
| --- | --- | --- |
| Tag list query fails | 页面不展示部分结果 | 通过现有 `ServerError` 路径终止请求并记录查询错误 |
| Filtered count query fails | 页面不展示错误分页 | 通过现有 `ServerError` 路径终止请求并记录计数错误 |
| Non-empty keyword has no match | 保留搜索框并显示本地化无结果提示 | 返回正常页面，不视为服务错误 |
| Empty keyword has no tags | 保持原 Tags 页面空列表行为 | 不显示搜索专用无结果提示 |

## Risks And Tradeoffs

- The query uses `lower_tag_name`, so non-ASCII case folding follows the existing stored field and database behavior.
- The page continues to rely on the `release` table as the Tags page read model; it does not resync Git refs.
- `db.FindAndCount` was not used because the current page defaulting path is already proven with `db.Find` + `db.Count` in this handler style.

## Validation Notes

- Package-level test: `go test -tags 'sqlite sqlite_unlock_notify' ./models/repo ./routers/web/repo`
- Page behavior test: `go test -tags 'sqlite sqlite_unlock_notify' ./tests/integration -run TestViewTagsList`
- Static patch check: `git diff --check`
