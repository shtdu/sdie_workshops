# Tags Search Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add server-side tag-name search to `/{owner}/{repo}/tags` with `q=<keyword>` while preserving existing tag row actions.

**Architecture:** Reuse the existing release-backed tags list: `TagsList` reads `q`, passes it into `FindReleasesOptions`, and renders the existing tag rows with a shared search form above the table. `db.FindAndCount` supplies page rows and filtered total so pagination reflects the search result set and `pager.SetDefaultParams` keeps `q` in page links.

**Tech Stack:** Go, Xorm query builders, Gitea Web integration tests, Go HTML templates, locale `.ini` files.

---

### Task 1: Add Failing Tags Search Integration Tests

**Files:**
- Modify: `tests/integration/release_test.go`

- [ ] **Step 1: Add helper functions near `TestViewTagsList`**

```go
func tagsListNames(htmlDoc *HTMLDoc) []string {
	tags := htmlDoc.Find(".tag-list-row-link")
	tagNames := make([]string, 0, tags.Length())
	tags.Each(func(i int, s *goquery.Selection) {
		tagNames = append(tagNames, s.Text())
	})
	return tagNames
}

func assertTagsSearchInputValue(t *testing.T, htmlDoc *HTMLDoc, value string) {
	t.Helper()
	searchInput := htmlDoc.Find("form.tags-search input[name=\"q\"]")
	actualValue, exists := searchInput.Attr("value")
	assert.True(t, exists)
	assert.Equal(t, value, actualValue)
}
```

- [ ] **Step 2: Replace the inline tag extraction in `TestViewTagsList` with `tagsListNames`**

```go
tagNames := tagsListNames(htmlDoc)
assert.EqualValues(t, []string{"v1.0", "delete-tag", "v1.1"}, tagNames)
```

- [ ] **Step 3: Add `TestViewTagsListSearch`**

```go
func TestViewTagsListSearch(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	link := repo.Link() + "/tags"
	session := loginUser(t, "user1")

	t.Run("matching tags", func(t *testing.T) {
		req := NewRequest(t, "GET", link+"?q=v1")
		rsp := session.MakeRequest(t, req, http.StatusOK)
		htmlDoc := NewHTMLParser(t, rsp.Body)

		assert.EqualValues(t, []string{"v1.0", "v1.1"}, tagsListNames(htmlDoc))
		assertTagsSearchInputValue(t, htmlDoc, "v1")
		assert.Equal(t, 4, htmlDoc.Find(".archive-link").Length())
		assert.Equal(t, 2, htmlDoc.Find("a[href*=\"/releases/tag/\"]").Length())
	})

	t.Run("case insensitive matching", func(t *testing.T) {
		req := NewRequest(t, "GET", link+"?q=V1")
		rsp := session.MakeRequest(t, req, http.StatusOK)
		htmlDoc := NewHTMLParser(t, rsp.Body)

		assert.EqualValues(t, []string{"v1.0", "v1.1"}, tagsListNames(htmlDoc))
		assertTagsSearchInputValue(t, htmlDoc, "V1")
	})

	t.Run("tag management actions", func(t *testing.T) {
		req := NewRequest(t, "GET", link+"?q=delete")
		rsp := session.MakeRequest(t, req, http.StatusOK)
		htmlDoc := NewHTMLParser(t, rsp.Body)

		assert.EqualValues(t, []string{"delete-tag"}, tagsListNames(htmlDoc))
		assert.Equal(t, 1, htmlDoc.Find("a[href*=\"/releases/new?tag=delete-tag\"]").Length())
		assert.Equal(t, 1, htmlDoc.Find(".delete-button[data-url$=\"/tags/delete\"]").Length())
	})

	t.Run("empty keyword keeps full list", func(t *testing.T) {
		req := NewRequest(t, "GET", link+"?q=")
		rsp := session.MakeRequest(t, req, http.StatusOK)
		htmlDoc := NewHTMLParser(t, rsp.Body)

		assert.EqualValues(t, []string{"v1.0", "delete-tag", "v1.1"}, tagsListNames(htmlDoc))
	})

	t.Run("no matched tags", func(t *testing.T) {
		req := NewRequest(t, "GET", link+"?q=not-exist")
		rsp := session.MakeRequest(t, req, http.StatusOK)
		htmlDoc := NewHTMLParser(t, rsp.Body)

		assert.Empty(t, tagsListNames(htmlDoc))
		assertTagsSearchInputValue(t, htmlDoc, "not-exist")
		assert.Contains(t, htmlDoc.Find(".empty-placeholder").Text(), "No results found")
	})
}
```

- [ ] **Step 4: Add `TestViewTagsListSearchPagination`**

```go
func TestViewTagsListSearchPagination(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	oldDefaultPagingNum := setting.Repository.Release.DefaultPagingNum
	defer func() {
		setting.Repository.Release.DefaultPagingNum = oldDefaultPagingNum
	}()
	setting.Repository.Release.DefaultPagingNum = 1

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	link := repo.Link() + "/tags"
	session := loginUser(t, "user1")

	req := NewRequest(t, "GET", link+"?q=v1")
	rsp := session.MakeRequest(t, req, http.StatusOK)
	htmlDoc := NewHTMLParser(t, rsp.Body)

	assert.EqualValues(t, []string{"v1.0"}, tagsListNames(htmlDoc))
	assert.NotEmpty(t, htmlDoc.Find(".pagination.menu a[href*=\"q=v1\"]"))
	assert.Empty(t, htmlDoc.Find(".pagination.menu a[href*=\"page=3\"]"))

	req = NewRequest(t, "GET", link+"?q=v1&page=2")
	rsp = session.MakeRequest(t, req, http.StatusOK)
	htmlDoc = NewHTMLParser(t, rsp.Body)

	assert.EqualValues(t, []string{"v1.1"}, tagsListNames(htmlDoc))
	assertTagsSearchInputValue(t, htmlDoc, "v1")
}
```

- [ ] **Step 5: Run the new tests to verify RED**

Run: `make test-sqlite#TestViewTagsListSearch`

Expected: FAIL because `form.tags-search` does not exist, filtering is not applied, and empty state is absent.

Run: `make test-sqlite#TestViewTagsListSearchPagination`

Expected: FAIL because pagination uses the unfiltered tag count.

### Task 2: Add Tag Name Keyword Filtering To Release Query Options

**Files:**
- Modify: `models/repo/release.go`

- [ ] **Step 1: Add a field to `FindReleasesOptions`**

```go
	TagNameKeyword string
```

- [ ] **Step 2: Filter on `lower_tag_name` in `ToConds`**

```go
	if opts.TagNameKeyword != "" {
		cond = cond.And(builder.Like{"lower_tag_name", strings.ToLower(opts.TagNameKeyword)})
	}
```

This intentionally searches only tag names and uses the normalized column already maintained by release records.

### Task 3: Wire TagsList To Search And Filtered Pagination

**Files:**
- Modify: `routers/web/repo/release.go`

- [ ] **Step 1: Read and expose the keyword**

```go
	keyword := strings.TrimSpace(ctx.FormString("q"))
	ctx.Data["Keyword"] = keyword
```

- [ ] **Step 2: Pass the keyword into `FindReleasesOptions`**

```go
		TagNameKeyword: keyword,
```

- [ ] **Step 3: Replace `db.Find` plus full `NumTags` pagination with `db.FindAndCount`**

```go
	releases, filteredNumTags, err := db.FindAndCount[repo_model.Release](ctx, opts)
```

Use `filteredNumTags` for `context.NewPagination`.

- [ ] **Step 4: Keep pagination params**

```go
	pager.SetDefaultParams(ctx)
```

This works because `Keyword` is now set before pager creation.

### Task 4: Add Tags Search Form And Empty State

**Files:**
- Modify: `templates/repo/tag/list.tmpl`

- [ ] **Step 1: Always render the tags header and search form**

```gotemplate
<h4 class="ui top attached header">
	<div class="five wide column tw-flex tw-items-center">
		{{svg "octicon-tag" 16 "tw-mr-1"}}{{ctx.Locale.Tr "repo.release.tags"}}
	</div>
</h4>
<div class="ui attached segment">
	<form class="ignore-dirty tags-search" method="get">
		{{template "shared/search/combo" dict "Value" .Keyword "Placeholder" (ctx.Locale.Tr "search.tag_kind")}}
	</form>
</div>
```

- [ ] **Step 2: Keep existing tag row markup unchanged inside `{{if .Releases}}`**

Do not alter release links, archive download links, new release links, delete buttons, or detail links.

- [ ] **Step 3: Add empty result feedback**

```gotemplate
{{else}}
	<div class="ui attached segment empty-placeholder">
		{{ctx.Locale.Tr "no_results_found"}}
	</div>
{{end}}
```

### Task 5: Add Locale Placeholder

**Files:**
- Modify: `options/locale/locale_en-US.ini`
- Modify: `options/locale/locale_zh-CN.ini`
- Modify: `options/locale/locale_zh-TW.ini`

- [ ] **Step 1: Add `tag_kind` in `[search]`**

For `locale_en-US.ini` and `locale_zh-CN.ini`, place it near `branch_kind`. For `locale_zh-TW.ini`, the current `[search]` section is empty, so place this key directly below the section header.

```ini
tag_kind = Search tags...
```

```ini
tag_kind=搜索标签...
```

```ini
tag_kind=搜尋標籤...
```

### Task 6: Verify, Review, And Close PDCA

**Files:**
- Verify changed files only; no planned production file beyond those above.

- [ ] **Step 1: Run focused tests**

Run: `make test-sqlite#TestViewTagsListSearch`

Expected: PASS.

Run: `make test-sqlite#TestViewTagsListSearchPagination`

Expected: PASS.

Run: `make test-sqlite#TestViewTagsList`

Expected: PASS.

- [ ] **Step 2: Run formatting and focused package test if needed**

Run: `gofmt -w routers/web/repo/release.go models/repo/release.go tests/integration/release_test.go`

Run: `make test-sqlite#TestViewTagsList`

Expected: PASS.

- [ ] **Step 3: Request read-only delivery review**

Use `delivery-quality-gate` or an equivalent read-only review to inspect diff, tests, and Spec Gate coverage.

- [ ] **Step 4: Fix blocking findings and rerun the affected tests**

Only fix findings tied to this feature. Do not refactor unrelated release/tag behavior.
