---
name: e2e-testing
description: Add, update, debug, or run Gitea Playwright end-to-end tests for visible browser flows and cross-page interactions under tests/e2e. Use only when unit or integration coverage cannot adequately verify the user journey.
---

# Gitea E2E Testing

## Read First

- Read the root and `tests/AGENTS.md`.
- Read `tests/e2e/README.md`, nearby `*.test.e2e.js` files, Playwright config,
  and existing helpers in `tests/e2e/utils_e2e.js`.

## Constraints

- Assert visible user behavior rather than internal implementation details.
- Prefer stable roles, accessible names, and existing selectors.
- Avoid arbitrary sleeps; wait for a locator, navigation, or response.
- Keep tests independent and order-insensitive.
- Store reports, screenshots, snapshots, and artifacts only in configured e2e
  directories.
- Do not leave focused tests or debug-only output in the diff.
- Set `GITEA_URL` only when intentionally targeting a non-default instance.

## Verification

Use `verification-loop` for focused or full SQLite e2e commands. Run them only
through the container workflow in the root `AGENTS.md`.

## Completion Output

Report the journey covered, browser-level assertions, command results,
artifacts retained intentionally, and remaining cross-browser risk.
