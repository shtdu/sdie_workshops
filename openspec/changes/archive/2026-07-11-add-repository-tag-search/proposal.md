## Why

The Repository References bounded context lets users browse tags but not narrow
them by name. Repositories with many tags therefore require manual scanning,
while the neighboring Branches and Commits pages already provide a consistent
server-rendered search interaction.

## What Changes

In scope:

- Add a keyword search form to `/{owner}/{repo}/tags` that filters tag names.
- Match tag names case-insensitively while preserving existing ordering,
  authorization, and empty-query behavior.
- Base pagination on the filtered result count and preserve the query in the
  search field and page links.
- Reuse Gitea's shared search templates and English localization source.
- Cover the behavior with Given/When/Then integration scenarios and focused
  model tests.

Out of scope:

- API, fuzzy, regular-expression, release-title, release-note, or commit search.
- Client-side filtering, new JavaScript, tag mutation, or synchronization
  changes.
- Reading or deriving from the pull request that implements Issue #31998.

## Capabilities

### New Capabilities

- `repository-tag-search`: Server-rendered discovery of repository tags by a
  case-insensitive tag-name keyword, including query-aware pagination.

### Modified Capabilities

None. This repository has no existing OpenSpec capability for repository tag
discovery.

## Impact

The change affects the release/tag query options, the Tags web handler, the
Tags list template, the English locale source, and repository integration
tests. It changes no API contract, database schema, dependency, or write path.
The design is derived only from local Branches and Commits patterns; the
corresponding implementation PR is explicitly excluded as a source.
