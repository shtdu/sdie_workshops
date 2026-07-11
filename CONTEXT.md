# Gitea Workshop Domain Context

## Purpose

This context covers repository reference discovery for the Issue #31998
workshop. It intentionally describes only the domain slice being changed.

## Bounded Contexts

### Repository References

Owns how users discover and navigate named Git references such as branches and
tags. A **tag name query** narrows the Tags page by a user-provided substring.

### Release Management

Owns releases and the persisted `Release` record. Gitea also uses that record
as the **tag projection** when `Sha1` identifies a real Git tag. A tag-only row
has `IsTag = true`; a release associated with a real tag has `IsTag = false`.
Both belong on the Tags page.

### Repository Web Delivery

Owns HTTP query parsing, pagination data, and rendering. It coordinates the
read model but does not redefine tag matching semantics.

### Localization

Owns user-visible text keys. `locale_en-US.ini` is the repository-maintained
source; other locale files are synchronized from Crowdin.

## Ubiquitous Language

- **Git tag**: the named `refs/tags/*` reference in repository Git data.
- **Tag projection**: a `Release` row with a non-empty `Sha1`, synchronized
  from a real Git tag and used by the Tags page.
- **Tag name query**: the trimmed `q` value supplied to `/tags`.
- **Filtered tag count**: the number of tag projections matching the query,
  used only for result pagination.
- **Repository tag count**: the unfiltered count shown by repository chrome.
- **Query preservation**: carrying `q` into the search field and page links.

## Current Request Flow

```text
GET /{owner}/{repo}/tags?q=<keyword>
  -> routers/web/repo.TagsList
  -> repo_model.FindReleasesOptions
  -> release tag projection in the database
  -> templates/repo/tag/list.tmpl
  -> shared search and pagination templates
```

Branches establish the list-page pattern: parse `q`, pass a keyword through a
query option, return a filtered count, expose `Keyword`, and preserve it with
`Pagination.SetDefaultParams`. Commits establish the same server-rendered GET
search interaction for repository history.

## Invariants

- An empty query preserves the existing Tags page ordering and results.
- Matching is case-insensitive and limited to tag names.
- Search never changes repository data or tag synchronization.
- Filtered pagination uses the filtered count; repository chrome keeps the
  unfiltered count.
- Authorization and visibility remain those of the existing Tags route.
- No JavaScript is required for submitting or applying the search.
