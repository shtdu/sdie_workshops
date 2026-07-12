---
name: error-handling
description: Implement or review error handling in Gitea Go handlers, services, models, frontend JavaScript, Vue components, and user-visible flows. Use when changing error propagation, typed errors, retries, logging, HTTP responses, or displayed error states.
---

# Gitea Error Handling

## Read First

- Read the root and nearest nested `AGENTS.md`.
- Trace current callers, typed or sentinel errors, logging, response helpers,
  templates, and tests across the changed path.

## Constraints

- Preserve error identity relied on by `errors.Is`, `errors.As`, type checks,
  HTTP mapping, and caller control flow.
- Add context at the layer that can explain the failed operation without
  duplicating noisy logs.
- Do not expose secrets, credentials, filesystem details, SQL, or internal
  implementation data to users.
- Use existing Gitea response and flash-message patterns.
- Retry only transient, idempotent operations with an established cancellation
  and backoff pattern; do not add speculative retries.
- In frontend code, preserve actionable user feedback and existing error-state
  conventions rather than swallowing failures.
- Run all tests and lint through the root container workflow.

## Verification

Cover success, expected error classification, permission-sensitive responses,
and user-visible failure behavior. Use `verification-loop` for command choice.

## Completion Output

Report changed error contracts, user-visible effects, logging or secrecy
considerations, and verification results.
