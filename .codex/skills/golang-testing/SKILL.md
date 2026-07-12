---
name: golang-testing
description: Add or update Gitea Go unit, SQLite integration, migration, permission, and repository-state tests. Use when changing Go test files, fixtures, test helpers, or when backend behavior needs focused automated coverage.
---

# Gitea Go Testing

## Read First

- Read the root and `tests/AGENTS.md` when working under `tests/`.
- Read nearby tests, fixtures, and helpers before creating setup code.
- Read `tests/integration/README.md` for integration-specific behavior.

## Constraints

- Prefer focused, deterministic assertions that diagnose the failed behavior.
- Use table-driven cases when they improve clarity rather than hide setup.
- Reuse existing database, repository, user, permission, and request helpers.
- Avoid arbitrary sleeps; wait on deterministic state where possible.
- Write repositories, indexes, and artifacts only to temporary or configured
  test directories.
- Do not hide test-created source-tree files in `.gitignore`.
- Use SQLite as the first integration target, then broaden only for a concrete
  database-specific risk.

## Verification

Use `verification-loop` to select focused unit, integration, or migration
commands. All commands must use the root container workflow.

## Completion Output

Report covered behavior and edge cases, test command results, and database or
environment coverage not exercised.
