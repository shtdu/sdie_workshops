---
name: accessibility
description: Implement or audit accessibility in Gitea Go templates, Vue components, plain JavaScript interactions, and CSS. Use for user-interface changes involving semantics, accessible names, keyboard operation, focus, status messages, contrast, zoom, or responsive behavior.
---

# Gitea Web Accessibility

## Read First

- Read the root and applicable `templates/AGENTS.md` or `web_src/AGENTS.md`.
- Inspect nearby shared components, templates, CSS, tests, and established
  accessibility helpers before adding ARIA.

## Constraints

- Prefer native semantic HTML over custom roles and scripted controls.
- Give controls an accessible name and preserve label relationships.
- Support keyboard operation, visible focus, logical focus order, and focus
  restoration for dialogs and menus.
- Do not communicate state or validation by color alone.
- Use live status messaging only for meaningful dynamic updates.
- Preserve readable contrast, text scaling, zoom, and responsive reflow.
- Avoid redundant ARIA that conflicts with native semantics.
- Keep English source text in `options/locale/locale_en-US.ini`; do not manually
  edit non-English locales.

## Verification

Add the smallest suitable template, frontend, integration, or e2e coverage.
Use `verification-loop` for container commands and manually exercise keyboard
or focus behavior when automation does not cover it.

## Completion Output

Report semantics, keyboard and focus behavior, automated checks, manual checks,
and remaining assistive-technology risk.
