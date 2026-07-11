## Context

当前 `/owner/repo/tags` 页面由 `routers/web/repo/release.go` 的 `TagsList` 渲染，数据通过 `repo_model.FindReleasesOptions` 查询 `release` 表中带真实 `sha1` 的 tag/release 记录。Branches 页面已经在列表头部使用 `shared/search/combo`，并通过 `ctx.Data["Keyword"]` 让分页组件保留 `q` 参数。

配套制品：

- `domain-model.md`：DDD 领域模型和不变量。
- `bdd.feature`：用户可见行为场景。
- `hld.md`：分层设计和请求流程。
- `apl-contract.yaml`：页面契约。
- `executing-plan.md`：实现切片和执行记录。

## Goals / Non-Goals

**Goals:**

- Tags 页面提供按 tag 名称搜索的表单。
- 查询参数使用现有页面搜索惯例 `q`。
- 搜索结果、总数和分页保持一致。
- 保留现有 tag 列表的 release 详情、源码归档、删除入口和权限判断。

**Non-Goals:**

- 不改变 tag API。
- 不改变 Git tag 读取、排序和同步语义。
- 不实现 commit message、release title 或模糊搜索。

## Decisions

- 在 `FindReleasesOptions` 增加 `Keyword` 字段，并在 `ToConds` 中对 `lower_tag_name` 做 `%keyword%` 的 `LIKE` 过滤。这样列表查询和计数查询能复用同一条件，避免路由层手动过滤后分页总数不准。
- `TagsList` 使用 `ctx.FormTrim("q")` 读取关键词，写入 `ctx.Data["Keyword"]`，并传入模型查询。列表通过 `db.Find` 获取，总数通过同一条件下的 `db.Count` 获取，分页组件的 `SetDefaultParams` 会继续保留 `q`，行为与 Branches 页面一致。
- 模板复用 `shared/search/combo`，placeholder 使用已有 `search.tag_kind` 翻译；搜索无结果时使用新增的仓库域专用翻译 `repo.release.no_matching_tags`，并在英文和简体中文 locale 中提供文案。

## Risks / Trade-offs

- 搜索基于 `lower_tag_name LIKE %strings.ToLower(keyword)%`，非 ASCII 大小写折叠遵循现有数据库字段和查询能力。
- 搜索只覆盖已同步到 `release` 表且带 `sha1` 的 tags；这与当前 Tags 页面数据来源一致，不在本 change 扩展同步模型。

## Test Strategy

- OpenSpec scenarios and `bdd.feature` map to `TestViewTagsList` assertions for the default list, matching keyword, input echo, pagination query retention, and localized empty state.
- Model/router package tests verify that the shared query option compiles and existing package behavior remains intact.
- `git diff --check` and strict OpenSpec validation cover patch and artifact structure.
- Browser visual verification is not required for acceptance because the page reuses the existing shared search component; it remains a documented residual risk.

## Migration / Rollback

- No database migration or persisted data transformation is required.
- Rollback removes the `Keyword` query option wiring, search form, dedicated locale key, and added integration assertions; existing tag data remains unchanged.

## Open Questions

- None for this change. Non-ASCII case folding remains bounded by existing normalized tag-name behavior.
