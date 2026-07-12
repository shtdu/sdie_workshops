---
name: vue-patterns
description: Implement or review Gitea frontend behavior in Vue 3, plain JavaScript modules, htmx interactions, CSS, Vitest, and related templates under web_src. Use for frontend source changes or frontend unit-test work, not for backend-only tasks.
---

# Gitea Frontend Patterns

## Read First

- Read the root and `web_src/AGENTS.md`.
- Read nearby JavaScript, Vue, CSS, templates, and tests before selecting an
  implementation pattern.
- Consult the frontend development guideline for new or cross-cutting patterns.

## Constraints

- Use Vue only where the surrounding feature already uses Vue; preserve plain
  JavaScript or htmx patterns elsewhere.
- Reuse existing components, utilities, CSS variables, and localization paths.
- Keep server-rendered behavior and progressive enhancement intact.
- Preserve semantic HTML, accessible names, keyboard behavior, focus, and
  responsive layout.
- Do not add a frontend dependency unless the task explicitly requires it.
- Do not rebuild public assets unless the source change requires it.
- Run all frontend build, lint, and test commands through the container
  workflow.

## Verification

Prefer Vitest for module and component behavior; use e2e only for cross-page or
browser-only risk. Use `verification-loop` for command selection.

## Completion Output

Report affected UI behavior, accessibility and compatibility considerations,
tests, and any generated assets intentionally changed.
