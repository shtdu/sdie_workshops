---
name: verification-loop
description: Select and repeat the smallest sufficient Gitea verification for backend, frontend, API, template, migration, generated-file, and documentation changes. Use before declaring work complete, preparing a PR summary, or assessing readiness.
---

# Gitea Verification Loop

## Read First

- Read the root and nearest nested `AGENTS.md`.
- Inspect the final changed-file list and relevant `Makefile` targets.

## Select Checks

- Go unit behavior: `docker compose run --rm dev make 'test#TestName'`.
- Broad backend behavior: `docker compose run --rm dev make test-backend`.
- API, permissions, repository state, or cross-layer behavior:
  `docker compose run --rm dev make 'test-sqlite#TestName'`.
- Database migrations:
  `docker compose run --rm dev make test-sqlite-migration`.
- Frontend unit behavior:
  `docker compose run --rm dev make test-frontend`.
- User-visible browser flow:
  `docker compose run --rm dev make 'test-e2e-sqlite#TestName'`.
- Backend lint or consistency:
  `docker compose run --rm dev make lint-backend` or
  `docker compose run --rm dev make checks-backend`.
- Frontend lint or generated assets:
  `docker compose run --rm dev make lint-frontend` or
  `docker compose run --rm dev make checks-frontend`.
- Templates: `docker compose run --rm dev make lint-templates`; use
  `docker compose run --rm dev make fmt` only when formatting is required.
- API schema: `docker compose run --rm dev make generate-swagger` followed by
  `docker compose run --rm dev make swagger-validate`.

Start focused and broaden only when the changed surface or failure signal
requires it. Do not substitute host tooling if the container path fails.

## Repeat Until Complete

1. Run the selected check.
2. Diagnose failures from current code and test evidence.
3. Fix only relevant failures.
4. Re-run the failed check, then any checks invalidated by the fix.
5. Review `git diff --stat`, changed filenames, and the final diff.

Stop when relevant checks pass, valid review findings are resolved, no unrelated
diff remains, and every skipped check has a reason.

## Final Review

Check generated outputs, dependency manifests, non-English locales, secrets,
permissions, compatibility, and unrelated user changes.

## Completion Output

List commands and results, checks skipped with reasons, and remaining risk.
