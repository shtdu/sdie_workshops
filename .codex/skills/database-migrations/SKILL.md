---
name: database-migrations
description: Design, implement, review, or test Gitea XORM database migrations across SQLite, MySQL or MariaDB, and PostgreSQL. Use only for changes under models/migrations, schema evolution, data backfills, indexes, or migration integration tests.
---

# Gitea Database Migrations

## Read First

- Read the root `AGENTS.md`.
- Inspect `models/migrations/migrations.go`, the newest migration package,
  nearby migrations, and `tests/integration/migration-test/`.
- Inspect affected models and queries before choosing schema or data changes.

## Constraints

- Use Gitea's ordered, forward migration mechanism and XORM APIs; do not import
  conventions from unrelated migration frameworks.
- Append migrations in the established version package and registration order.
- Preserve upgrade behavior from every supported database version.
- Account for SQLite, MySQL or MariaDB, and PostgreSQL syntax, identifier,
  collation, index, default-value, and transaction differences.
- Separate expensive data transformation from schema operations when existing
  Gitea patterns require batching or resumability.
- Avoid database-specific SQL unless guarded by the existing dialect pattern
  and covered by relevant tests.
- Do not edit historical migrations casually; follow the repository's no-op or
  retirement mechanism when correction is required.
- Run migration checks only through the root container workflow.

## Verification

Add or update migration fixtures and assertions for schema and transformed data.
Use `verification-loop` to select migration and broader backend checks; broaden
beyond SQLite when the change has dialect-specific risk.

## Completion Output

Report upgrade path, supported databases considered, data-volume or locking
risk, tests run, and databases not exercised.
