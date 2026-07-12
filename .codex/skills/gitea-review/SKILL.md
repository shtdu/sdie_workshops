---
name: gitea-review
description: Review Gitea changes for correctness, security, compatibility, permissions, missing tests, generated outputs, dependency drift, and PR readiness. Use when the user requests a review or before finalizing a broad or risky change.
---

# Gitea Review

## Read First

- Read the root and nearest nested `AGENTS.md`.
- Inspect the complete diff, nearby code, tests, and applicable decisions.
- Load a domain skill only when the diff enters that domain.

## Review Priorities

1. Correctness and regression risk.
2. Authorization, visibility, ownership, secret handling, and input boundaries.
3. API, database, configuration, Git, and user-facing compatibility.
4. Missing or weak tests.
5. Generated files, locales, dependencies, and unrelated churn.

Distinguish defects from preferences. Ground every finding in a concrete
behavior and tight file/line reference. Do not modify code during a review-only
request.

## Verification

Use `verification-loop` if checks are authorized. Review generated output and
dependency drift even when tests are not run.

## Completion Output

Lead with findings ordered by severity, then open questions and test gaps. Say
explicitly when there are no findings and identify residual risk.
