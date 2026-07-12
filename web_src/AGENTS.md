# Frontend Agent Guidance

This subtree uses Vue 3 where present, plain JavaScript modules, htmx, CSS,
Vitest with happy-dom, and Playwright. All root guidance remains in force.

- Follow nearby `web_src/js` and `web_src/css` patterns; do not introduce a new
  frontend architecture for a local change.
- Do not add dependencies unless the task explicitly requires one.
- Run frontend unit tests with
  `docker compose run --rm dev make test-frontend`.
- Run frontend lint with
  `docker compose run --rm dev make lint-frontend` when JavaScript, Vue, or CSS
  style risk is present.
- Use Playwright e2e only for visible flows or cross-page behavior that unit
  tests cannot cover.
- Keep text, accessibility labels, keyboard behavior, and responsive behavior
  consistent with nearby components.
- Rebuild generated assets only when the source change requires it.
- These rules do not relax root security, dependency, locale, or container
  constraints.
