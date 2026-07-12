---
name: coding-standards
description: Apply Gitea's cross-cutting repository standards to implementation, refactoring, documentation, and review work. Use for any code change that needs scope control, dependency discipline, generated-file handling, locale policy, or final diff review.
---

# Gitea Coding Standards

## Read First

- Read the root and nearest nested `AGENTS.md`.
- Read nearby implementation and tests.
- Consult `CONTRIBUTING.md` for contributor policy and `Makefile` for command
  and generation behavior.

## Constraints

- Prefer simple changes that match established package and layer ownership.
- Avoid unrelated refactors, formatting churn, dependency changes, and broad
  generated output.
- Preserve unrelated worktree changes.
- Do not manually edit non-English locales.
- Update generated files only when their source changed.
- Keep authorization, visibility, ownership, and compatibility boundaries
  unchanged unless the task explicitly changes them.
- Run every build, test, lint, format, and generation command through
  `docker compose run --rm dev` as required by the root `AGENTS.md`.

## Verification

Use `verification-loop` to select checks. Do not duplicate its command matrix
in this skill.

## Completion Output

Report the behavioral change, changed surfaces, validation results, skipped
checks with reasons, and remaining risk.
