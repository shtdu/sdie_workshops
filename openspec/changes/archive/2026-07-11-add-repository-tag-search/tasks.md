## 1. Specification And Constraint Harness

Evidence: generated files in `openspec/`, `.claude/`, `.codex/`, root AI
contracts, and strict change validation.

- [x] 1.1 Initialize OpenSpec 1.6.0 for Claude Code and Codex with the `spec-driven` schema.
- [x] 1.2 Generate the DDD/MECE context, agent contracts, harness guide, and adoption ADR for human review.
- [x] 1.3 Generate proposal, design, and delta scenarios without consulting the Issue #31998 implementation PR; verify with `openspec validate add-repository-tag-search --strict`.

## 2. Tag Query Behavior

Evidence: focused model assertions and the handler's rendered result set.

- [x] 2.1 Add case-insensitive tag-name keyword semantics to `FindReleasesOptions` and cover empty, matching, different-case, and no-match queries with `go test -tags 'sqlite sqlite_unlock_notify' ./models/repo -run TestFindReleasesOptions`.
- [x] 2.2 Update `TagsList` to parse `q`, fetch rows with their filtered count, expose `Keyword`, and preserve it in pagination.

## 3. Search Presentation

Evidence: rendered HTML assertions and `make lint-templates`.

- [x] 3.1 Reuse `shared/search/combo` on the Tags page and add the English `search.tag_kind` locale source key.
- [x] 3.2 Keep the search form and submitted keyword visible for matching and empty result sets without adding JavaScript or CSS.

## 4. Executable BDD And Regression Checks

Evidence: named Given/When/Then integration subtests and successful harness commands.

- [x] 4.1 Add `TestViewTagsListSearch` scenarios for unfiltered, matching, case-insensitive, no-match, and query-preserving pagination behavior.
- [x] 4.2 Run `go test -tags 'sqlite sqlite_unlock_notify' ./models/repo -run TestFindReleasesOptions` and `make test-sqlite#TestViewTagsListSearch`.
- [x] 4.3 Run `make lint-templates`, `make fmt`, and `git diff --check`; inspect the final diff for unrelated changes.
- [x] 4.4 Run `openspec validate --all --strict` and audit every normative scenario against current evidence.

## 5. Specification Lifecycle

Evidence: promoted main spec, archived change, and no incomplete OpenSpec tasks.

- [x] 5.1 Synchronize the validated delta into `openspec/specs/repository-tag-search/spec.md`.
- [x] 5.2 Mark the completion evidence, archive the change, and validate the archived specification state.
