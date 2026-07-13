# Project Agent Guide

## Project Context

This repository is a Gitea fork used for SDIE workshop work. It is a Go web
application with server-rendered templates, a small JavaScript frontend layer,
and integration tests that exercise real HTTP routes.

## Required SDIE Harness Loop

Use the local SDIE harness for any non-trivial change. SDIE means
Specification, Design, Implementation, and Evaluation. It is the controlling
method for changing mature software; TDD is one verification mechanism inside
Implementation and Evaluation.

1. Load `.codex/skills/sdie-harness-loop/SKILL.md`.
2. Load `.codex/skills/sdie-harness-loop/references/sdie.md` and the relevant
   repo reference.
3. Specification: update `tasks/spec.md` with structured requirements, business
   context, acceptance criteria, and BDD-style validation notes.
4. Design: update `tasks/plan.md` with architecture, contracts, task split,
   risks, and the six SDIE cross-checks that apply.
5. Implementation: write the RED test first, prove it fails, then implement the
   smallest GREEN change.
6. Evaluation: run verification and validation checks, record results in
   `tasks/todo.md`, and loop back to Spec or Design when a cross-check fails.
7. Steering loop: when the same issue appears twice, improve the harness before
   continuing the same style of work.

## Commands

- Discover authoritative targets with `make help`.
- Build: `make build`.
- Backend tests: `make test-backend`.
- Frontend tests: `make test-frontend`.
- Focused unit test: `make test#<TestName>`.
- Focused integration test: `make test-<backend>#<TestName>`.
- Focused E2E test: `make test-e2e-<backend>#<FileName>`.
- Dev server: `./gitea web -c custom/conf/app.ini`

Read `.codex/skills/sdie-harness-loop/references/testing.md` before selecting a
test command. Record resolved package names, test names, backend, build options,
and environment overrides in the current task todo rather than this file.
Use tool versions declared by the repository and resolved through the active
`PATH`; never persist a user-home tool path. For E2E, use the repository's
default browser setup or the supported `GITEA_E2E_CHROME_PATH` override.

## Code Conventions

- Follow existing package boundaries: `models` for database query behavior,
  `routers` for HTTP request handling, `templates` for server-rendered UI.
- Prefer existing template partials such as `shared/search/*` over new markup.
- Keep search/filter state in URL query parameters so pages are shareable.
- Keep tests state-based: assert visible page output or returned model rows.
- Classify behavior checks as UT, IT, and E2E before execution; record each
  layer separately in `tasks/todo.md`.
- Split work MECE: each task should have one responsibility, clear ownership,
  and no overlap with neighboring tasks.
- Treat humans as reviewers and AI as producer: AI may draft artifacts and code,
  but the harness must expose assumptions, contracts, and verification evidence
  for human judgment.

## Boundaries

- Always: write a spec and a failing test before behavior changes.
- Always: keep SDIE artifacts current before implementation continues.
- Always: define Done through cross-check evidence, not through code completion
  alone.
- Always: preserve user work and inspect `git status --short` before editing.
- Always: run the narrow test that protects the changed behavior.
- Ask first: database schema changes, new dependencies, CI changes.
- Never: commit secrets, delete fixtures to make tests pass, or skip failing tests.
