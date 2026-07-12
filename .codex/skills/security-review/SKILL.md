---
name: security-review
description: Review or implement security-sensitive Gitea changes involving authentication, authorization, repository visibility, user input, URLs, webhooks, secrets, sessions, API endpoints, file access, or external commands. Use whenever a change crosses a trust or permission boundary.
---

# Gitea Security Review

## Read First

- Read the root and nearest nested `AGENTS.md`.
- Trace authentication, permission, ownership, visibility, CSRF, validation,
  and audit behavior through existing handlers, services, models, and tests.
- Consult existing Gitea security helpers and nearby security-sensitive tests.

## Constraints

- Enforce authorization at the established server-side boundary; UI hiding is
  never authorization.
- Preserve private repository, organization, team, issue, attachment, package,
  and user visibility rules.
- Validate untrusted input at the boundary and use structured APIs for SQL,
  paths, URLs, HTML, templates, JSON, and external commands.
- Protect against traversal, SSRF, open redirects, injection, unsafe archive
  extraction, and confused-deputy behavior where the changed path permits them.
- Never log, render, write, or commit credentials, tokens, private keys,
  session material, or sensitive payloads.
- Preserve CSRF and session protections and use existing secret comparison and
  cryptographic helpers.
- Do not run dependency update or audit-fix commands unless the task explicitly
  authorizes dependency changes.

## Verification

Add negative permission and validation cases as well as the success path. Use
`verification-loop` for container commands and state any threat surface not
exercised.

## Completion Output

Lead with concrete findings or protections changed, then tests, assumptions,
unresolved threats, and required follow-up.
