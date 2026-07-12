---
name: api-design
description: Design or modify Gitea API v1 routes, request and response structs, Swagger annotations, compatibility behavior, and API integration coverage. Use only when a task changes routers/api, modules/structs, or the public API wire contract.
---

# Gitea API Design

## Read First

- Read the root `AGENTS.md`, `CONTRIBUTING.md` API guidance, and the API section
  of `docs/content/development/hacking-on-gitea.en-us.md`.
- Trace the existing route, handler, service, model, conversion, and integration
  tests before editing.

## Constraints

- Preserve authentication, permission checks, pagination, status codes, error
  shapes, and existing response fields unless an approved change requires it.
- Check GitHub compatibility where the endpoint is compatibility-sensitive.
- Put public wire types in `modules/structs`; keep internal types internal.
- Update Swagger 2.0 annotations and generated output when the public contract
  changes.
- Use `modules/json` rather than adding `encoding/json`.
- Run all generation and verification through the container workflow in the
  root `AGENTS.md`.

## Verification

Add focused integration coverage for changed public behavior, permissions, and
edge cases. Use `verification-loop` to choose the container commands, including
Swagger generation and validation.

## Completion Output

Describe the wire-contract effect, compatibility assessment, tests, generated
output, and any intentionally unchanged behavior.
