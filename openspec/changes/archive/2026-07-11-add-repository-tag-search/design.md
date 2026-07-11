## Context

The Tags route is part of Repository References but renders from Release
Management's persisted tag projection. `TagsList` currently builds
`FindReleasesOptions`, reads one page of `Release` rows with real SHA values,
and paginates with the repository-wide tag count. The Branches handler already
establishes the local list-search pattern: parse `q`, pass it to query options,
return a filtered count, expose `Keyword`, and preserve it through
`Pagination.SetDefaultParams`. Commits confirms the server-rendered GET-form
interaction.

The implementation spans route coordination, model query semantics, template,
English localization, and tests. It must not use the Issue #31998
implementation PR as a source.

## Goals / Non-Goals

**Goals:**

- Add case-insensitive tag-name filtering without changing the Tags URL or
  authorization boundary.
- Keep result ordering and unfiltered behavior backward compatible.
- Use the filtered count for pagination and preserve the active query.
- Reuse existing Gitea search components and verify behavior at the rendered
  HTTP boundary.

**Non-Goals:**

- Search APIs, fuzzy matching, regular expressions, release content, commits,
  or other tag metadata.
- Client-side filtering, new JavaScript, schema migrations, or changes to tag
  synchronization and mutation.
- Refactoring Branches, Commits, or the broader Release model.

## Decisions

### Query the existing tag projection

Add a keyword field to `repo_model.FindReleasesOptions` and match the normalized
keyword against `lower_tag_name` with the project's existing `builder.Like`
pattern. `TagsList` will use `db.FindAndCount` so the rows and filtered total
share one condition.

This keeps query semantics with the read-model owner and preserves release
metadata needed by the template. Iterating `refs/tags` directly was rejected
because it would create a second Tags-page source of truth and lose persisted
release information. Client-side filtering was rejected because it cannot
filter tags outside the current page.

### Coordinate search in the existing handler

`TagsList` will normalize page defaults, read `q`, set `Keyword`, and pass the
keyword into `FindReleasesOptions`. The repository tag count in shared page
chrome remains unfiltered; only the result paginator uses the filtered count.

A new service was rejected because parsing the request and preparing template
data are existing handler responsibilities, while the only reusable domain
behavior is already represented by the model query option.

### Reuse the Branches search presentation

The Tags template will always render a GET form using
`shared/search/combo`. A new English `search.tag_kind` key supplies the
placeholder. `Pagination.SetDefaultParams` carries `q` into navigation links.
No JavaScript or new CSS is required.

### Use executable BDD scenarios

Model tests will prove tag-name query semantics independently of HTTP
rendering. A SQLite integration test will use Given/When/Then subtest names to
cover unfiltered, matching, case-insensitive, no-match, and pagination state.
Those scenarios map directly to the delta spec.

## Request Trace

```text
/tags?q=keyword
  -> TagsList parses query and page
  -> FindReleasesOptions owns tag-name matching
  -> release table returns tag projections and filtered count
  -> tag/list.tmpl renders shared search plus rows
  -> pagination retains q
  -> integration test observes rendered HTML
```

## Risks / Trade-offs

- [Substring `LIKE` scans matching rows] -> Keep the established Branches
  semantics and avoid a schema change for a bounded page query.
- [Database collation differs by backend] -> Query the existing normalized
  `lower_tag_name` column with a lower-cased keyword.
- [SQL wildcard characters retain existing `builder.Like` behavior] -> Match
  the local Branches convention rather than inventing divergent syntax.
- [Unfiltered results could regress] -> Retain the empty-keyword condition and
  assert the existing three-tag fixture order.
- [Pagination could use the global count] -> Obtain rows and count from the
  same filtered options and test query-carrying links.
- [Authorization could drift] -> Keep the existing route and middleware
  unchanged; add only read conditions inside the handler.

## Migration Plan

No data migration is required. Deploy the model, handler, template, locale, and
tests together. Rollback is the reverse code change; persisted data remains
compatible.

## Open Questions

None. The issue statement and local Branches/Commits patterns determine the
interaction and scope.
