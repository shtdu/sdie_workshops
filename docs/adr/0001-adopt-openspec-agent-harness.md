# ADR 0001: Adopt OpenSpec With An Agent Constraint Harness

- Status: Accepted
- Date: 2026-07-11

## Context

The workshop requires AI-generated artifacts, human review, domain-driven
reasoning, and proof that implementation follows the agreed behavior. Chat-only
instructions are easy to lose and documentation-only rules are easy to skip.

## Decision

Use OpenSpec 1.6.0 as the versioned behavior and change ledger. Configure it
for Claude Code and Codex. Keep domain language in `CONTEXT.md`, repository-wide
agent constraints in `AGENTS.md`, and tool-specific entry guidance in
`CLAUDE.md`.

Apply DDD by naming bounded contexts and placing behavior with its owner. Apply
MECE by separating intent, architecture, implementation, behavior,
presentation, and delivery evidence. Enforce the result with the commands in
`docs/ai/ENGINEERING_HARNESS.md`.

All artifacts are generated and revised by AI agents. Human participants make
review decisions but are not workflow dependencies for manual document edits.

## Consequences

- Behavior changes begin with a small delta spec rather than a full-codebase
  specification effort.
- Reviewers can trace each scenario to implementation and executable evidence.
- Generated OpenSpec tool files are committed for consistent agent behavior.
- Contributors need Node.js 20.19 or newer and OpenSpec 1.6.0 to refresh or
  validate generated guidance.
- The harness adds process files to this workshop branch that are not intended
  as part of an upstream Gitea feature patch.
