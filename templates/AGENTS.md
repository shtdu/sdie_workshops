# Template Agent Guidance

This subtree contains Gitea Go templates. All root guidance remains in force;
this file only adds template-specific rules.

- Keep template changes minimal and avoid whitespace-only churn.
- Follow nearby template structure, shared components, and helper usage before
  adding a new pattern.
- Format through `docker compose run --rm dev make fmt`.
- For broad or risky template changes, run
  `docker compose run --rm dev make lint-templates`.
- For visible behavior, add the smallest suitable frontend, integration, or e2e
  coverage.
- Preserve semantic HTML, keyboard behavior, and accessible names.
- These rules do not relax root security, dependency, locale, or container
  constraints.
