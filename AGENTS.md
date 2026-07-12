# Agent Guidance

This repository is Gitea, a Go 1.22 project with module path
`code.gitea.io/gitea`. This file is a map of durable constraints, not a
replacement for contributor documentation or nearby code.

## Instruction Order

Apply guidance in this order:

1. Explicit user instructions.
2. The nearest applicable nested `AGENTS.md`.
3. This root `AGENTS.md`.
4. The applicable Gitea skill under `.codex/skills/`.
5. General contributor documentation.

Nested guidance may add subtree constraints but must not relax root security,
dependency, locale, or container rules. If sources disagree on product intent,
compatibility, security, or database behavior, stop and ask instead of guessing.

## Sources Of Truth

- Contributor policy: `CONTRIBUTING.md`.
- Supported commands and generated-file rules: `Makefile`.
- Development setup and API generation:
  `docs/content/development/hacking-on-gitea.en-us.md`.
- Backend, frontend, and refactoring guidance:
  `docs/content/contributing/guidelines-*.en-us.md`.
- Architecture and behavior: nearby implementation and tests.
- Durable project decisions: `docs/decisions/`.
- Codex working and retrospective loop: `docs/agent-harness.md`.
- Repeatable Codex workflows: `.codex/skills/`.

## Container-Only Workflow

- Build, test, lint, format, generate, and run commands must use containers.
- Do not use host `go`, `node`, `npm`, or verification-oriented host `make`
  commands unless the user explicitly requests host execution.
- Use `docker compose run --rm dev ...` for development commands.
- Use `docker compose up -d gitea` to run the application.
- If a required service or command is unavailable, report the blocker; do not
  silently fall back to host tooling.
- Host read-only inspection is allowed, including `rg`, `git diff`,
  `git status`, `sed`, `ls`, and file reads.

Common commands:

- Backend unit: `docker compose run --rm dev make test-backend`
- Focused Go: `docker compose run --rm dev make 'test#TestName'`
- Frontend unit: `docker compose run --rm dev make test-frontend`
- SQLite integration:
  `docker compose run --rm dev make 'test-sqlite#TestName'`
- SQLite e2e:
  `docker compose run --rm dev make 'test-e2e-sqlite#TestName'`
- Backend lint/checks: `docker compose run --rm dev make lint-backend` and
  `docker compose run --rm dev make checks-backend`
- Frontend lint/checks: `docker compose run --rm dev make lint-frontend` and
  `docker compose run --rm dev make checks-frontend`
- Format: `docker compose run --rm dev make fmt`

## Core Invariants

- Inspect nearby code and tests before editing; follow established ownership
  and layer boundaries.
- Keep changes scoped. Avoid unrelated refactors, formatting churn, dependency
  updates, or generated-file changes.
- Preserve unrelated dirty-worktree changes.
- Use `modules/json`, not new `encoding/json` imports.
- API changes must consider `routers/api/`, `modules/structs`, Swagger output,
  compatibility, and integration coverage.
- Do not manually edit non-English locales. English source strings belong in
  `options/locale/locale_en-US.ini`.
- Change dependency manifests only when required and explain the reason.
- Update generated files only when their source change requires it.
- New Go files use the standard Gitea copyright header.
- Never print, write, or commit secrets, tokens, private keys, or credentials.

## Completion

- Use the `.codex/skills/verification-loop` workflow to select the smallest
  sufficient validation.
- Review changed filenames and the final diff for unrelated churn.
- Confirm generated files, locales, dependency files, permissions, and
  compatibility were handled where relevant.
- Report commands run, results, skipped checks with reasons, and remaining
  risk.
