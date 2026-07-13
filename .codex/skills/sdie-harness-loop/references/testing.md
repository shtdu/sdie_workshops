# Testing Reference

## Environment Preflight

- Read `.tool-versions`, `package.json` engines, `Makefile`, and the relevant
  test README before selecting commands.
- Check required tools through the active environment: `go version`,
  `node --version`, `npx --version`, and `git lfs version` as applicable.
- Use tools already resolved by `PATH`. Do not add a user-home directory or a
  version-manager installation path to persistent commands.
- Use repository-supported environment variables such as
  `GITEA_E2E_CHROME_PATH` when an override is necessary. Record the concrete
  value only in the task todo or final evidence.
- Discover authoritative targets with `make help`; prefer them over copied
  machine-specific command variants.

## Test Layers

- UT: package-level Go or JavaScript tests for isolated logic and contracts.
- IT: Go integration tests under `tests/integration` for HTTP routes, database
  fixtures, permissions, templates, and service boundaries.
- E2E: Playwright tests under `tests/e2e` for browser workflows, navigation,
  frontend JavaScript, and DOM-visible outcomes.
- UI smoke: browser inspection that compares the changed surface with the
  nearest existing pattern and captures a screenshot or DOM assertion.
- Architecture gate: static or compile-time checks for package ownership,
  dependency boundaries, generated files, and other design constraints.

## Narrow Command Templates

Replace angle-bracket placeholders with values from the current task. Store the
resolved command in the task todo artifact.

- Focused Go package test:
  `go test ./<package> -run '<TestName>' -count=1` only when that package does
  not require repository build tags.
- Focused repository unit test:
  `make test#<TestName>`
- Focused database integration test:
  `make test-<backend>#<TestName>`
- Focused database E2E test:
  `make test-e2e-<backend>#<FileName>`
- Frontend unit test:
  `npm test -- <test-filter>` when the package script supports filtering;
  otherwise use the nearest documented `make` target.

Do not copy a previous task's package, test name, browser path, or `PATH`
override into a new task without re-discovering it.

## Broader Commands

- Affected Go package:
  `go test ./<package> -count=1` only when no repository build tags are needed.
- Backend unit suite: `make test-backend`
- Frontend unit suite: `make test-frontend`
- Database integration suite: `make test-<backend>`
- Database E2E suite: `make test-e2e-<backend>`
- Backend lint: `make lint-backend`
- Frontend lint: `make lint-frontend`
- Build: `make build`, adding only task-required options discovered from the
  repository documentation or owning target.
- Final integrity: `git diff --check`, focused architecture checks, and
  `git status --short`.

Run checks from narrow to broad. Broaden only after the closest behavioral or
architectural contract passes.

## Browser Discovery

- Prefer the browser configuration already supported by the repository.
- If `GITEA_E2E_CHROME_PATH` is set, verify that it names an executable before
  running E2E tests.
- If no browser override is set, let Playwright use its managed browser path.
- When browser installation or download is blocked, report the exact command
  and failure as an environment blocker; do not encode the local workaround in
  this persistent reference.

## Evidence Policy

- Record the exact resolved command, exit result, and relevant failure or pass
  summary in the task todo.
- Separate product failures from missing tools, unsupported runtime versions,
  browser downloads, credentials, and other environment failures.
- A build proves compilation, not behavior. A passing UT does not imply IT,
  E2E, UI smoke, or architecture gates passed.
- For RED/GREEN work, preserve both the expected RED reason and the GREEN
  result; an environment failure is not valid RED evidence.
- Keep task-specific commands and workstation observations out of this file so
  the reference remains reusable across worktrees and users.

## Common Prerequisites And Caveats

- Integration tests require Git LFS and compile a test binary before execution.
- Database-backed tests can require backend-specific build tags and services;
  use the owning `make` target so the repository supplies those details.
- E2E tests require a supported Node.js version, `npx`, and a usable browser.
- Generated-template or bindata workflows can require additional host tooling;
  use the owning `make` target and inspect generated diffs.
- If the active toolchain fails, report its discovered version and error. Do
  not persist an absolute replacement path in the skill.
