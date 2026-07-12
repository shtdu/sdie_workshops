# Test Agent Guidance

This subtree contains Gitea integration, e2e, fuzz, and related test assets.
All root guidance remains in force; this file only adds test-specific rules.

- Prefer focused tests before broader suites.
- Use SQLite as the first integration target:
  `docker compose run --rm dev make 'test-sqlite#TestName'`.
- E2E tests live in `tests/e2e/`, match `*.test.e2e.js`, and run with
  `docker compose run --rm dev make 'test-e2e-sqlite#TestName'`.
- Set `GITEA_URL` only when targeting a non-default server; the default is
  `http://localhost:3000`.
- Reuse existing fixtures and helpers before adding setup code.
- Write repositories, indexes, reports, snapshots, and artifacts only to
  temporary or configured test artifact directories.
- If a test changes tracked or untracked source files unexpectedly, fix the
  setup instead of hiding the files in `.gitignore`.
- These rules do not relax root security, dependency, locale, or container
  constraints.
