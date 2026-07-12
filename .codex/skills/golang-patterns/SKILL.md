---
name: golang-patterns
description: Implement or refactor Gitea Go code using repository package ownership, context, error, configuration, JSON, dependency, and copyright conventions. Use for changes under models, modules, routers, services, cmd, or other Go packages.
---

# Gitea Go Patterns

## Read First

- Read the root and nearest nested `AGENTS.md`.
- Read nearby Go code and tests, then the backend development guideline when a
  package boundary or new pattern is involved.
- Inspect `.golangci.yml` before introducing imports or patterns governed by
  repository linters.

## Constraints

- Keep code in the owning package and preserve router, service, module, and
  model responsibilities.
- Pass `context.Context` through existing boundaries and use repository database
  context helpers.
- Wrap errors only when adding actionable context; preserve typed and sentinel
  error behavior used by callers.
- Use `modules/json`, Gitea configuration helpers, and existing Git wrappers.
- Do not introduce dependencies for behavior already covered by repository
  helpers.
- Add the standard copyright header to new Go files.
- Run all Go formatting, lint, build, and tests through the container workflow.

## Verification

Add focused unit or integration coverage according to the changed boundary.
Use `verification-loop` for command selection.

## Completion Output

Report affected packages, behavior, error or compatibility implications, and
verification results.
