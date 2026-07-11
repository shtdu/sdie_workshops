# Domain Model: Repository Tags Search

## Bounded Context

Repository Tags Search 属于 Gitea 的 Repository Code Browsing 上下文。

- Responsibility: 在当前仓库范围内按用户关键词筛选可见 tag，并保持分页语义一致。
- Outside this context: Git tag 的创建、删除、同步、保护规则，以及 release 生命周期。

## Core Concepts

### Repository

- 表示用户正在浏览的代码仓库。
- 提供 tag 浏览所需的仓库身份、读取权限和功能启用状态。
- 本需求只读取仓库上下文，不改变仓库状态。

### VisibleRepositoryTag

- 表示当前用户在 Repository Tags 页面可见的一个 tag。
- 在同一 Repository 内由 tag 名称标识。
- 必须对应真实 Git tag；草稿状态或内部 release 记录不能扩大页面原有可见范围。

### TagSearchQuery

- 来自 `GET /owner/repo/tags?q=<keyword>` 的 `q` query 参数。
- 进入领域筛选前会移除关键词两端空白。
- 空字符串表示不搜索，展示完整 Tags 列表。
- 非空字符串表示按 tag 名称做包含匹配。

### FilteredTagList

- 在同一个 Repository 范围内，用 `TagSearchQuery` 过滤后的 `VisibleRepositoryTag` 列表。
- 列表查询和总数查询必须使用同一组条件。
- 分页必须基于过滤后的总数，而不是仓库全部 tag 数。

### Pagination

- 表示 Tags 页面当前页、每页数量、总数和页面链接。
- 分页链接必须保留 `q` 参数，避免用户翻页后丢失搜索上下文。

### EmptySearchResult

- 当 `TagSearchQuery` 非空且没有匹配 tag 时出现。
- 页面仍保留搜索输入框，并使用当前 locale 展示 Tags 搜索专用的无结果提示。

## Relationships

- `Repository` has many `VisibleRepositoryTag`。
- `TagSearchQuery` filters `VisibleRepositoryTag` by normalized tag name。
- `FilteredTagList` contains the matching `VisibleRepositoryTag` values。
- `Pagination` is calculated from the count of `FilteredTagList`。
- `EmptySearchResult` occurs when a non-empty `TagSearchQuery` produces an empty `FilteredTagList`。

## Invariants

- 搜索不能绕过仓库权限和当前 Tags 页面已有数据来源。
- 搜索不能返回没有真实 `sha1` 的 draft-only 记录。
- 空关键词必须保持原有 Tags 页面行为。
- 非空关键词必须同时影响列表和分页总数。
- 用户可见链接、下载入口、删除入口和 release/detail 跳转保持原有权限语义。

## State Changes

本需求是只读过滤，不产生持久化状态变化。

- Trigger: 用户访问 `/owner/repo/tags?q=v1`
- Before: Tags 页面按仓库全部可见 tag 分页展示。
- After: Tags 页面只展示名称包含 `v1` 的 tag，并在搜索框和分页链接中保留 `q=v1`。

## Ubiquitous Language

- Tag search: Tags 页面内的名称过滤，不是全站搜索。
- Keyword: 用户输入的 `q`，会 trim 前后空白。
- Match: tag 名称按现有规范化语义进行不区分大小写的包含匹配。
- No results: 搜索有关键词但没有匹配 tag 的页面状态。
