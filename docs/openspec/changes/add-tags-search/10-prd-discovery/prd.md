# PRD：仓库 Tags 页面支持标签名称搜索

## Problem Statement

仓库 Tags 页面当前没有搜索能力。当仓库有大量标签时，用户即使知道目标标签名称或部分关键字，也只能通过分页逐页浏览，查找成本高且容易漏看。与此同时，仓库 Branches 和 Commits 页面已经提供搜索入口，Tags 页面缺少一致的用户体验。

## Solution

在仓库 Tags 页面增加标签名称搜索能力。用户进入 `/{owner}/{repo}/tags` 页面后，可以在标签列表上方输入关键字并提交搜索；页面展示名称匹配关键字的标签，保留现有标签详情、源码包下载、发布入口、删除入口和分页能力。搜索使用可分享的 URL 查询参数，并与 Branches 页面保持同类交互模式。

## User Stories

1. As a repository visitor, I want to search tags by name, so that I can quickly find a specific version tag in a repository with many tags.
2. As a release manager, I want to confirm whether a tag exists by entering part of its name, so that I do not need to browse page by page.
3. As a maintainer, I want the Tags page search to behave like the Branches page search, so that repository reference pages feel consistent.
4. As a user with code read permission, I want search results to keep source archive download links, so that I can download the matched tag directly.
5. As a user with release read permission, I want matched tags to keep their release detail links, so that I can inspect release information without another lookup step.
6. As a user with write permission, I want matched tag rows to keep existing release creation and deletion actions, so that search does not remove management capabilities.
7. As a repository visitor, I want the search keyword to remain visible after submitting, so that I understand why the current list is filtered.
8. As a repository visitor, I want an empty search result to be clearly shown, so that I know the tag does not match the current keyword.
9. As a repository visitor, I want pagination to reflect only the matched tags, so that I do not land on irrelevant or empty pages after searching.
10. As a repository visitor, I want clearing the keyword to return to the full Tags list, so that I can resume normal browsing.
11. As a user sharing a link, I want the search keyword to be represented in the URL, so that another user can open the same filtered Tags view.
12. As a repository owner, I want this change to avoid schema migration, so that rollout risk remains low.

## Implementation Decisions

- Tags search is a Web page behavior change, not a new public API.
- The search target is tag name only; release title, release notes, commit SHA and author are out of scope.
- The query parameter should be `q`, aligned with the Branches page.
- Filtering should happen server side before pagination, because client-only filtering cannot search across all pages.
- The Tags page should set `Keyword` in template data and render a search form above the tags table.
- Release/tag lookup should reuse the existing `release` data model and add keyword filtering to the existing release query path.
- No database schema migration is expected; use existing tag name fields.
- Existing tag row permissions and actions must remain unchanged.

## Testing Decisions

- Primary test should be a Web integration test for the Tags page, because the requirement is user-visible page behavior.
- Tests should verify that `/tags?q=<keyword>` includes matching tags and excludes non-matching tags.
- Tests should verify that the search input preserves the submitted keyword.
- Tests should verify that an empty keyword behaves like the current full Tags list.
- Tests should verify that pagination count is based on filtered results.
- Model-level or query-level tests may supplement the integration test if the filtering condition is extracted into `FindReleasesOptions`.
- Existing Branches and Commits tests are useful prior art for URL parameter and page-level behavior, but assertions should target Tags page output rather than internal implementation details.

## Out of Scope

- Searching release title, release notes, commit SHA, tagger, author or archive content.
- Adding advanced search syntax.
- Adding asynchronous autocomplete.
- Changing REST API tag endpoints.
- Changing tag creation, deletion, protection or release publishing behavior.
- Changing database schema.

## Further Notes

This requirement is suitable for direct Spec convergence. The main product decision has been resolved: adopt server-side tag-name filtering with `q` parameter and Branches-like page placement.
